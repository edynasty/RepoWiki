// Package atomicfs writes files so a reader never observes a partial file and
// a crash leaves either the old or the new content.
package atomicfs

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// WriteFile writes data to a temporary file in the target directory, syncs
// it and renames it over path. Parent directories are created.
func WriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".tmp-"+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	ok := false
	defer func() {
		if !ok {
			f.Close()
			os.Remove(tmp)
		}
	}()
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp, perm); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	ok = true
	return SyncDir(dir)
}

// SyncDir flushes a directory entry change (a rename) to disk. It is a no-op
// on Windows, where directories cannot be opened for sync.
func SyncDir(dir string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	_ = d.Sync() // some filesystems reject fsync on directories
	return nil
}

// SyncRoot flushes a pinned *os.Root directory handle (best-effort; no-op on
// Windows where directory handles cannot be synced).
func SyncRoot(root *os.Root) {
	if runtime.GOOS == "windows" || root == nil {
		return
	}
	d, err := root.Open(".")
	if err != nil {
		return
	}
	defer d.Close()
	_ = d.Sync()
}

// WriteFileInRoot atomically writes data to a single leaf filename base inside
// a pinned *os.Root directory, refusing symbolic links, irregular entries, and
// non-regular existing targets.
func WriteFileInRoot(root *os.Root, base string, data []byte, perm os.FileMode) error {
	if base == "" || base == "." || base == ".." || strings.ContainsAny(base, `/\`) {
		return fmt.Errorf("invalid file name %q", base)
	}
	old, err := root.Lstat(base)
	if err == nil && (old.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 || !old.Mode().IsRegular()) {
		return fmt.Errorf("%s: not a regular file (symbolic links are refused)", base)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	var tmp string
	var f *os.File
	for range 10 {
		var buf [8]byte
		if _, err := rand.Read(buf[:]); err != nil {
			return err
		}
		cand := ".tmp-" + base + "-" + hex.EncodeToString(buf[:])
		f, err = root.OpenFile(cand, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return err
		}
		tmp = cand
		break
	}
	if f == nil {
		return fmt.Errorf("cannot allocate temporary file for %q", base)
	}
	ok := false
	defer func() {
		if !ok {
			_ = f.Close()
			_ = root.Remove(tmp)
		}
	}()
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := root.Chmod(tmp, perm); err != nil {
		return err
	}
	cur, err := root.Lstat(base)
	if err == nil {
		if cur.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 || !cur.Mode().IsRegular() {
			return fmt.Errorf("%s: target changed to a non-regular file during write", base)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := root.Rename(tmp, base); err != nil {
		return err
	}
	ok = true
	SyncRoot(root)
	return nil
}
