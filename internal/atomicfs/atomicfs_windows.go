//go:build windows

package atomicfs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

const (
	windowsReplaceMaxAttempts = 12
	// windowsClearedRecheckMax caps zero-sleep immediate re-attempts when
	// Rename failed with ERROR_ACCESS_DENIED and subsequent DELETE probes on
	// both source and destination succeeded (i.e. a short-lived
	// non-FILE_SHARE_DELETE reader closed between NtSetInformationFile and
	// CreateFile). Capping at 2 with no sleep prevents any unconfirmed denial
	// from entering the exponential backoff retry loop.
	windowsClearedRecheckMax = 2
)

type deleteProbeResult uint8

const (
	probeDenied deleteProbeResult = iota
	probeContended
	probeCleared
)

type contentionClass uint8

const (
	contentionNone contentionClass = iota
	contentionConfirmed
	contentionProbeCleared
)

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
// It pins the parent directory with os.OpenRoot (which preserves Go's
// extended-length DOS/UNC long-path handling) and delegates to root.Rename
// (Go's NtSetInformationFile FileRenameInformationEx with
// FILE_RENAME_REPLACE_IF_EXISTS | FILE_RENAME_POSIX_SEMANTICS and automatic
// fallback to FileRenameInformation). Concurrent readers that open path with
// FILE_SHARE_DELETE (including Go's os.OpenRoot / root.ReadFile used across
// RepoWiki) experience zero sharing errors. When a transient sharing conflict
// occurs (for example, an antivirus scanner or a raw os.ReadFile reader holding
// path briefly without FILE_SHARE_DELETE), replaceFile retries with bounded
// backoff ONLY when contention is positively identified (never retrying
// permanent ACL denials, read-only attributes, or non-regular targets).
func replaceFile(tmp, path string) error {
	dir := filepath.Dir(path)
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	return replaceLeafInRoot(root, dir, filepath.Base(tmp), filepath.Base(path), false)
}

// replaceFileInRoot atomically replaces base with tmp inside a pinned *os.Root
// with bounded retry on positively identified Windows sharing conflicts.
// Before each retry attempt, the leaf target is revalidated via root.Lstat so a
// target that became a symlink or non-regular entry is never replaced.
func replaceFileInRoot(root *os.Root, tmp, base string) error {
	return replaceLeafInRoot(root, root.Name(), tmp, base, true)
}

func replaceLeafInRoot(root *os.Root, dirPath, tmp, base string, enforceRegularLeaf bool) error {
	wait := time.Millisecond
	clearedRechecks := 0
	var lastErr error
	for attempt := range windowsReplaceMaxAttempts {
		if attempt > 0 && enforceRegularLeaf {
			cur, lerr := root.Lstat(base)
			if lerr == nil {
				if cur.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 || !cur.Mode().IsRegular() {
					return fmt.Errorf("%s: target changed to a non-regular file during replace", base)
				}
			} else if !errors.Is(lerr, fs.ErrNotExist) {
				return lerr
			}
		}
		err := root.Rename(tmp, base)
		if err == nil {
			return nil
		}
		lastErr = err
		if attempt == windowsReplaceMaxAttempts-1 {
			return lastErr
		}
		switch classifyContention(err, root, dirPath, tmp, base, enforceRegularLeaf) {
		case contentionConfirmed:
			time.Sleep(wait)
			wait = min(wait*2, 25*time.Millisecond)
		case contentionProbeCleared:
			if clearedRechecks >= windowsClearedRecheckMax {
				return lastErr
			}
			clearedRechecks++
		default:
			return lastErr
		}
	}
	return lastErr
}

// classifyContention distinguishes active Windows handle contention from
// permanent failures (directory/symlink target, read-only attribute, or
// permanent source/destination ACL denial).
func classifyContention(err error, root *os.Root, dirPath, tmp, base string, enforceRegularLeaf bool) contentionClass {
	if errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		if !targetAllowsRetry(root, base, enforceRegularLeaf) {
			return contentionNone
		}
		return contentionConfirmed
	}
	if !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		return contentionNone
	}
	// On Windows, NtSetInformationFile(FileRenameInformation[Ex]) returns
	// ERROR_ACCESS_DENIED both for permanent ACL/read-only denials AND when an
	// existing reader holds the target open without FILE_SHARE_DELETE (such as
	// Go's raw os.ReadFile). Reject non-regular/read-only targets first, then
	// probe DELETE access on BOTH source (tmp) and destination (base):
	// - Any DELETE denial on source or destination -> contentionNone (0 retries).
	// - ERROR_SHARING_VIOLATION / ERROR_LOCK_VIOLATION on source or destination
	//   -> contentionConfirmed (bounded exponential backoff retry).
	// - Both probes succeed -> contentionProbeCleared (bounded zero-sleep
	//   immediate re-check only, for readers that closed between Rename and
	//   CreateFile; never enters the backoff loop).
	if !targetAllowsRetry(root, base, enforceRegularLeaf) {
		return contentionNone
	}
	srcProbe := probeDeleteAccess(dirPath, tmp)
	if srcProbe == probeDenied {
		return contentionNone
	}
	dstProbe := probeDeleteAccess(dirPath, base)
	if dstProbe == probeDenied {
		return contentionNone
	}
	if srcProbe == probeContended || dstProbe == probeContended {
		return contentionConfirmed
	}
	return contentionProbeCleared
}

func targetAllowsRetry(root *os.Root, base string, enforceRegularLeaf bool) bool {
	info, statErr := root.Lstat(base)
	if statErr != nil {
		return false
	}
	if info.IsDir() {
		return false
	}
	if enforceRegularLeaf && (info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 || !info.Mode().IsRegular()) {
		return false
	}
	if !enforceRegularLeaf && info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
		return false
	}
	// FILE_ATTRIBUTE_READONLY maps to cleared owner-write bit (0o200 == 0).
	if info.Mode().Perm()&0o200 == 0 {
		return false
	}
	return true
}

func probeDeleteAccess(dirPath, leaf string) deleteProbeResult {
	if dirPath == "" || leaf == "" {
		return probeDenied
	}
	abs, err := filepath.Abs(filepath.Join(dirPath, leaf))
	if err != nil {
		return probeDenied
	}
	ptr, err := windows.UTF16PtrFromString(windowsExtendedPath(abs))
	if err != nil {
		return probeDenied
	}
	h, err := windows.CreateFile(
		ptr,
		windows.DELETE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_FLAG_OPEN_REPARSE_POINT,
		0,
	)
	if err == nil {
		_ = windows.CloseHandle(h)
		return probeCleared
	}
	if errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return probeContended
	}
	return probeDenied
}

// windowsExtendedPath converts a cleaned absolute DOS or UNC path to Win32
// extended-length form so CreateFileW works beyond MAX_PATH (260 chars).
func windowsExtendedPath(abs string) string {
	if strings.HasPrefix(abs, `\\?\`) || strings.HasPrefix(abs, `\\.\`) {
		return abs
	}
	if len(abs) < 248 {
		return abs
	}
	if strings.HasPrefix(abs, `\\`) {
		return `\\?\UNC\` + strings.TrimPrefix(abs, `\\`)
	}
	return `\\?\` + abs
}
