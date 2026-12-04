//go:build unix

package atomicfs

import "os"

func replaceFile(tmp, path string) error {
	return os.Rename(tmp, path)
}

func replaceFileInRoot(root *os.Root, tmp, base string) error {
	return root.Rename(tmp, base)
}

func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	_ = d.Sync() // some filesystems reject fsync on directories
	return nil
}
