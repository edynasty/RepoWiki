package main

import (
	"archive/tar"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const (
	maxTarFileBytes  int64 = 32 << 20
	maxTarTotalBytes int64 = 256 << 20
)

// extractTar unpacks a git-archive tar file into dest using Go's archive/tar
// and os.OpenRoot confinement, avoiding GNU vs BSD tar CLI differences (such as
// GNU tar misparsing Windows drive letters like C:\ as remote hosts).
func extractTar(archivePath, dest string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()

	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	root, err := os.OpenRoot(dest)
	if err != nil {
		return err
	}
	defer root.Close()

	tr := tar.NewReader(f)
	var total int64
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		switch hdr.Typeflag {
		case tar.TypeXGlobalHeader, tar.TypeXHeader:
			continue
		}

		clean, err := cleanTarEntryPath(hdr.Name)
		if err != nil {
			return err
		}
		if clean == "." {
			continue
		}

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := mkdirAllInRoot(root, clean); err != nil {
				return err
			}
		case tar.TypeReg:
			if hdr.Size < 0 || hdr.Size > maxTarFileBytes {
				return fmt.Errorf("tar entry %q exceeds file size limit (%d bytes)", hdr.Name, hdr.Size)
			}
			if parent := path.Dir(clean); parent != "." {
				if err := mkdirAllInRoot(root, parent); err != nil {
					return err
				}
			}
			mode := os.FileMode(hdr.Mode) & 0o777
			if mode == 0 {
				mode = 0o644
			}
			out, err := root.OpenFile(filepath.FromSlash(clean), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
			if err != nil {
				return err
			}
			n, copyErr := io.Copy(out, io.LimitReader(tr, maxTarFileBytes+1))
			closeErr := out.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
			if n > maxTarFileBytes {
				return fmt.Errorf("tar entry %q exceeded read limit", hdr.Name)
			}
			total += n
			if total > maxTarTotalBytes {
				return fmt.Errorf("tar archive exceeded total extraction limit (%d bytes)", maxTarTotalBytes)
			}
		case tar.TypeSymlink, tar.TypeLink:
			return fmt.Errorf("tar entry %q uses unsupported link type %q", hdr.Name, hdr.Typeflag)
		default:
			return fmt.Errorf("tar entry %q uses unsupported type %q", hdr.Name, hdr.Typeflag)
		}
	}
}

func cleanTarEntryPath(name string) (string, error) {
	if strings.ContainsRune(name, 0) || strings.ContainsRune(name, '\\') {
		return "", fmt.Errorf("unsafe tar path %q", name)
	}
	if strings.HasPrefix(name, "/") || filepath.IsAbs(name) || filepath.VolumeName(name) != "" {
		return "", fmt.Errorf("absolute tar path %q", name)
	}
	c := path.Clean(name)
	if c == ".." || strings.HasPrefix(c, "../") {
		return "", fmt.Errorf("escaping tar path %q", name)
	}
	return c, nil
}

func mkdirAllInRoot(root *os.Root, rel string) error {
	parts := strings.Split(rel, "/")
	cur := ""
	for _, p := range parts {
		if p == "" || p == "." {
			continue
		}
		if cur == "" {
			cur = p
		} else {
			cur = cur + "/" + p
		}
		if err := root.Mkdir(filepath.FromSlash(cur), 0o755); err != nil && !errors.Is(err, os.ErrExist) {
			info, statErr := root.Lstat(filepath.FromSlash(cur))
			if statErr != nil || !info.IsDir() {
				return err
			}
		}
	}
	return nil
}
