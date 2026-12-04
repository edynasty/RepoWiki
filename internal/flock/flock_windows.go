//go:build windows

package flock

import (
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

// Windows LockFileEx applies mandatory byte-range locking: locking byte 0
// prevents read-only observers from reading lock-holder metadata stored at the
// start of the file (e.g. "pid ... run ... started ...\n"). Lock a single
// sentinel byte well past the metadata header instead. Win32 LockFileEx permits
// locking regions beyond EOF without extending the file, and the kernel
// releases the range automatically when the holding process exits or crashes.
//
// Compatibility note: on Windows, two builds that lock different byte ranges
// (for example, a pre-v0.1.0 build locking offset 0 alongside a v0.1.0+ build
// locking windowsLockOffsetLow) will not mutually exclude each other. v0.1.0 is
// the first public release, so all released binaries agree on this byte range.
const (
	windowsLockOffsetLow  uint32 = 0x7FFFFFFF
	windowsLockOffsetHigh uint32 = 0
	windowsLockLenLow     uint32 = 1
	windowsLockLenHigh    uint32 = 0
)

func lockOverlapped() *windows.Overlapped {
	return &windows.Overlapped{
		Offset:     windowsLockOffsetLow,
		OffsetHigh: windowsLockOffsetHigh,
	}
}

func openLockInRoot(root *os.Root, name string) (*os.File, error) {
	return root.OpenFile(name, os.O_RDWR|os.O_CREATE, 0o644)
}

func tryLock(f *os.File) (bool, error) {
	err := windows.LockFileEx(
		windows.Handle(f.Fd()),
		windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
		0,
		windowsLockLenLow,
		windowsLockLenHigh,
		lockOverlapped(),
	)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) || errors.Is(err, windows.ERROR_IO_PENDING) {
		return false, nil
	}
	return false, err
}

func unlock(f *os.File) error {
	return windows.UnlockFileEx(
		windows.Handle(f.Fd()),
		0,
		windowsLockLenLow,
		windowsLockLenHigh,
		lockOverlapped(),
	)
}

func openProbeInRoot(root *os.Root, name string) (*os.File, error) {
	return root.Open(name)
}

func probeHeld(f *os.File) (bool, error) {
	err := windows.LockFileEx(
		windows.Handle(f.Fd()),
		windows.LOCKFILE_FAIL_IMMEDIATELY,
		0,
		windowsLockLenLow,
		windowsLockLenHigh,
		lockOverlapped(),
	)
	if err == nil {
		return false, unlock(f)
	}
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return true, nil
	}
	return false, err
}
