//go:build !unix

package fsx

import "os"

func openRootNoBlock(root *os.Root, name string) (*os.File, error) {
	return root.Open(name)
}

func openRootDirNoBlock(root *os.Root, name string) (*os.File, error) {
	return root.Open(name)
}

func openFileNoBlock(path string) (*os.File, error) {
	return os.Open(path)
}
