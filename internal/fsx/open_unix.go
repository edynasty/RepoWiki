//go:build unix

package fsx

import (
	"os"
	"syscall"
)

// openRootNoBlock opens name inside root with O_NONBLOCK so a file swapped for
// a FIFO or blocking device between pre-open Lstat and openat fails or returns
// immediately without hanging the caller.
func openRootNoBlock(root *os.Root, name string) (*os.File, error) {
	return root.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
}

// openRootDirNoBlock opens a directory inside root with O_DIRECTORY|O_NONBLOCK
// so a directory swapped for a FIFO or non-directory between pre-open Lstat and
// openat never blocks.
func openRootDirNoBlock(root *os.Root, name string) (*os.File, error) {
	return root.OpenFile(name, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NONBLOCK, 0)
}

// openFileNoBlock opens an absolute path outside an os.Root with O_NONBLOCK so
// a FIFO swapped in after Lstat cannot hang the caller.
func openFileNoBlock(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
}
