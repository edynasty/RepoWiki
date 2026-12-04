// Package flock provides exclusive inter-process locks backed by the
// operating system (flock on Unix, LockFileEx on Windows). The kernel
// releases a lock when its holder exits or crashes, so there is no stale-lock
// detection and no window in which two processes both believe they hold it.
package flock

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ErrTimeout reports that the lock stayed held by another process.
var ErrTimeout = errors.New("lock is held by another process")

// Lock is a held lock.
type Lock struct{ f *os.File }

// TryLock acquires the lock at path without waiting. ok is false when another
// process holds it.
func TryLock(path string) (l *Lock, ok bool, err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, false, err
	}
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, false, err
	}
	held, err := tryLock(f)
	if err != nil || !held {
		f.Close()
		return nil, false, err
	}
	return &Lock{f: f}, true, nil
}

// Acquire waits up to timeout for the lock at path.
func Acquire(path string, timeout time.Duration) (*Lock, error) {
	deadline := time.Now().Add(timeout)
	wait := 5 * time.Millisecond
	for {
		l, ok, err := TryLock(path)
		if err != nil {
			return nil, err
		}
		if ok {
			return l, nil
		}
		if time.Now().After(deadline) {
			return nil, ErrTimeout
		}
		time.Sleep(wait)
		wait = min(wait*2, 100*time.Millisecond)
	}
}

// TryLockInRoot acquires a lock on a single regular file name strictly inside
// an already-pinned *os.Root directory, refusing symbolic links and non-regular
// targets.
func TryLockInRoot(root *os.Root, name string) (l *Lock, ok bool, err error) {
	if root == nil || name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return nil, false, fmt.Errorf("invalid lock name %q", name)
	}
	info, err := root.Lstat(name)
	if err == nil {
		if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 || !info.Mode().IsRegular() {
			return nil, false, fmt.Errorf("%s: lock path is not a regular file (symbolic links are refused)", name)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, false, err
	}
	var f *os.File
	// On macOS, concurrent openat(..., O_NOFOLLOW|O_CREAT) calls for a brand-new
	// lock file can transiently return ENOENT while another thread creates it.
	for range 8 {
		f, err = openLockInRoot(root, name)
		if err == nil || !errors.Is(err, fs.ErrNotExist) {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if err != nil {
		return nil, false, err
	}
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || (info != nil && !os.SameFile(info, opened)) {
		f.Close()
		if err != nil {
			return nil, false, err
		}
		return nil, false, fmt.Errorf("%s: lock target changed or is not a regular file", name)
	}
	held, err := tryLock(f)
	if err != nil || !held {
		f.Close()
		return nil, false, err
	}
	current, err := root.Lstat(name)
	if err != nil || !current.Mode().IsRegular() || !os.SameFile(current, opened) {
		_ = unlock(f)
		_ = f.Close()
		return nil, false, fmt.Errorf("%s: lock path changed during acquisition", name)
	}
	return &Lock{f: f}, true, nil
}

// HeldInRoot checks a regular lock file with a nonblocking shared probe. It
// opens read-only, never creates a file, and does not acquire a writer lock.
func HeldInRoot(root *os.Root, name string) (bool, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("lock is not a regular file")
	}
	f, err := openProbeInRoot(root, name)
	if err != nil {
		return false, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return false, err
	}
	if !os.SameFile(info, opened) {
		return false, fmt.Errorf("lock file changed while opening")
	}
	return probeHeld(f)
}

// AcquireInRoot waits up to timeout for a confined lock inside root.
func AcquireInRoot(root *os.Root, name string, timeout time.Duration) (*Lock, error) {
	deadline := time.Now().Add(timeout)
	wait := 5 * time.Millisecond
	for {
		l, ok, err := TryLockInRoot(root, name)
		if err != nil {
			return nil, err
		}
		if ok {
			return l, nil
		}
		if time.Now().After(deadline) {
			return nil, ErrTimeout
		}
		time.Sleep(wait)
		wait = min(wait*2, 100*time.Millisecond)
	}
}

// File returns the locked file (for writing holder information).
func (l *Lock) File() *os.File { return l.f }

// Unlock releases the lock. The lock file stays: removing it would let a
// waiter lock an unlinked inode while a newcomer locks a fresh one.
func (l *Lock) Unlock() error {
	if l == nil || l.f == nil {
		return nil
	}
	err := unlock(l.f)
	if cerr := l.f.Close(); err == nil {
		err = cerr
	}
	l.f = nil
	return err
}
