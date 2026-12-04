//go:build windows

package atomicfs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	// Win32 FILE_INFO_BY_HANDLE_CLASS FileRenameInfoEx (Windows 10 1809+).
	fileRenameInfoEx = 22
	// FILE_RENAME_FLAG_REPLACE_IF_EXISTS | FILE_RENAME_FLAG_POSIX_SEMANTICS.
	fileRenameFlagReplaceIfExists = 0x00000001
	fileRenameFlagPOSIXSemantics  = 0x00000002

	windowsReplaceMaxAttempts = 12
)

// fileRenameInfo mirrors the Win32 FILE_RENAME_INFO header used by
// SetFileInformationByHandle(FileRenameInfoEx). On 64-bit Windows, Go aligns
// RootDirectory (windows.Handle = uintptr) to an 8-byte boundary after Flags,
// matching the C union { BOOLEAN ReplaceIfExists; DWORD Flags; } layout.
type fileRenameInfo struct {
	Flags          uint32
	RootDirectory  windows.Handle
	FileNameLength uint32
	FileName       [1]uint16
}

// syncDir validates that dir exists and is a directory on Windows. Windows
// does not provide POSIX directory fsync semantics; callers must not rely on
// SyncDir for crash-proof directory-entry durability on Windows.
func syncDir(dir string) error {
	if dir == "" {
		return fs.ErrInvalid
	}
	info, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s: not a directory", dir)
	}
	return nil
}

// replaceFile atomically replaces path with tmp on Windows without ever
// deleting path first or overwriting path in place.
//
// It prefers Win32 FileRenameInfoEx with FILE_RENAME_FLAG_POSIX_SEMANTICS so
// concurrent readers that opened path with FILE_SHARE_DELETE (including Go's
// os.OpenRoot / root.ReadFile used across RepoWiki) continue reading the
// complete old file with zero sharing errors while new readers immediately see
// the complete new file. When POSIX rename is unsupported by the underlying
// filesystem or a transient sharing conflict occurs (for example, an antivirus
// scanner or a raw os.ReadFile / external reader holding path briefly without
// FILE_SHARE_DELETE), it retries with bounded backoff and leaves the original
// target untouched if retries are exhausted.
//
// Limitation: an external process that keeps path open indefinitely without
// FILE_SHARE_DELETE will still cause replacement to fail after bounded retries
// are exhausted; the existing target remains intact and tmp is cleaned up.
func replaceFile(tmp, path string) error {
	absDst, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	wait := time.Millisecond
	var lastErr error
	for attempt := range windowsReplaceMaxAttempts {
		err := posixRenameWindows(tmp, absDst)
		if err == nil {
			return nil
		}
		if isUnsupportedPOSIXRename(err) {
			err = os.Rename(tmp, path)
			if err == nil {
				return nil
			}
		}
		lastErr = err
		if attempt == windowsReplaceMaxAttempts-1 || !isTransientReplaceErr(err, path) {
			return lastErr
		}
		time.Sleep(wait)
		wait = min(wait*2, 25*time.Millisecond)
	}
	return lastErr
}

// replaceFileInRoot atomically replaces base with tmp inside a pinned *os.Root
// with bounded retry on transient Windows sharing conflicts. Permanent errors
// (directory, symlink, non-regular target, read-only target, missing parent)
// fail immediately without retrying.
func replaceFileInRoot(root *os.Root, tmp, base string) error {
	wait := time.Millisecond
	var lastErr error
	for attempt := range windowsReplaceMaxAttempts {
		err := root.Rename(tmp, base)
		if err == nil {
			return nil
		}
		lastErr = err
		if attempt == windowsReplaceMaxAttempts-1 || !isTransientRootReplaceErr(err, root, base) {
			return lastErr
		}
		time.Sleep(wait)
		wait = min(wait*2, 25*time.Millisecond)
	}
	return lastErr
}

func posixRenameWindows(src, absDst string) error {
	srcPtr, err := windows.UTF16PtrFromString(src)
	if err != nil {
		return err
	}
	h, err := windows.CreateFile(
		srcPtr,
		windows.DELETE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if err != nil {
		return &os.LinkError{Op: "rename", Old: src, New: absDst, Err: err}
	}

	dstUTF16, err := windows.UTF16FromString(absDst)
	if err != nil {
		_ = windows.CloseHandle(h)
		return &os.LinkError{Op: "rename", Old: src, New: absDst, Err: err}
	}
	if len(dstUTF16) == 0 {
		_ = windows.CloseHandle(h)
		return &os.LinkError{Op: "rename", Old: src, New: absDst, Err: fs.ErrInvalid}
	}
	// FileNameLength is the byte length of the destination path excluding the
	// trailing NUL terminator, while the buffer carries the NUL-terminated UTF-16.
	headerBytes := unsafe.Offsetof(fileRenameInfo{}.FileName)
	bufLen := int(headerBytes) + len(dstUTF16)*2
	buf := make([]byte, bufLen)
	hdr := (*fileRenameInfo)(unsafe.Pointer(&buf[0]))
	hdr.Flags = fileRenameFlagReplaceIfExists | fileRenameFlagPOSIXSemantics
	hdr.RootDirectory = 0
	hdr.FileNameLength = uint32((len(dstUTF16) - 1) * 2)
	dstSlice := unsafe.Slice((*uint16)(unsafe.Pointer(&buf[headerBytes])), len(dstUTF16))
	copy(dstSlice, dstUTF16)

	err = windows.SetFileInformationByHandle(h, fileRenameInfoEx, &buf[0], uint32(len(buf)))
	_ = windows.CloseHandle(h)
	if err != nil {
		return &os.LinkError{Op: "rename", Old: src, New: absDst, Err: err}
	}
	return nil
}

func isUnsupportedPOSIXRename(err error) bool {
	return errors.Is(err, windows.ERROR_INVALID_PARAMETER) ||
		errors.Is(err, windows.ERROR_NOT_SUPPORTED) ||
		errors.Is(err, windows.ERROR_INVALID_FUNCTION) ||
		errors.Is(err, windows.ERROR_CALL_NOT_IMPLEMENTED)
}

func isSharingOrAccessErr(err error) bool {
	return errors.Is(err, windows.ERROR_SHARING_VIOLATION) ||
		errors.Is(err, windows.ERROR_LOCK_VIOLATION) ||
		errors.Is(err, windows.ERROR_ACCESS_DENIED)
}

func isTransientReplaceErr(err error, dst string) bool {
	if !isSharingOrAccessErr(err) {
		return false
	}
	info, statErr := os.Lstat(dst)
	if statErr != nil {
		// Sharing violation can still occur transiently even if dst disappeared,
		// whereas ACCESS_DENIED on a missing target indicates parent ACL denial.
		return errors.Is(err, windows.ERROR_SHARING_VIOLATION)
	}
	// Permanent errors: target is a directory, symlink, irregular entry, or read-only.
	if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 || !info.Mode().IsRegular() {
		return false
	}
	if info.Mode().Perm()&0o200 == 0 {
		return false
	}
	return true
}

func isTransientRootReplaceErr(err error, root *os.Root, base string) bool {
	if !isSharingOrAccessErr(err) {
		return false
	}
	info, statErr := root.Lstat(base)
	if statErr != nil {
		return errors.Is(err, windows.ERROR_SHARING_VIOLATION)
	}
	if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 || !info.Mode().IsRegular() {
		return false
	}
	if info.Mode().Perm()&0o200 == 0 {
		return false
	}
	return true
}
