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
	maxTarEntries          = 10000
)

// extractTar unpacks a git-archive tar file into a fresh or empty dest using
// Go's archive/tar and os.OpenRoot confinement, avoiding GNU vs BSD tar CLI
// differences (such as GNU tar misparsing Windows drive letters like C:\ as
// remote hosts).
func extractTar(archivePath, dest string) error {
	return extractTarWithLimits(archivePath, dest, maxTarFileBytes, maxTarTotalBytes, maxTarEntries)
}

func extractTarWithLimits(archivePath, dest string, fileLimit, totalLimit int64, entryLimit int) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()

	if err := prepareFreshDest(dest); err != nil {
		return err
	}
	root, err := os.OpenRoot(dest)
	if err != nil {
		return err
	}
	defer root.Close()

	tr := tar.NewReader(f)
	var total int64
	entries := 0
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
		entries++
		if entries > entryLimit {
			return fmt.Errorf("tar archive exceeded entry limit (%d entries)", entryLimit)
		}

		clean, err := cleanTarEntryPath(hdr.Name)
		if err != nil {
			return err
		}

		switch hdr.Typeflag {
		case tar.TypeDir:
			if clean == "." {
				continue
			}
			if err := mkdirAllInRoot(root, clean); err != nil {
				return err
			}
		case tar.TypeReg:
			if clean == "." {
				return fmt.Errorf("tar regular entry %q resolves to root directory", hdr.Name)
			}
			remaining := totalLimit - total
			if hdr.Size < 0 || hdr.Size > fileLimit {
				return fmt.Errorf("tar entry %q exceeds file size limit (%d bytes)", hdr.Name, hdr.Size)
			}
			if hdr.Size > remaining {
				return fmt.Errorf("tar entry %q exceeds remaining archive budget (%d > %d bytes)", hdr.Name, hdr.Size, remaining)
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
			out, err := root.OpenFile(filepath.FromSlash(clean), os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
			if err != nil {
				return err
			}
			readCap := min(fileLimit, remaining)
			n, copyErr := io.Copy(out, io.LimitReader(tr, readCap+1))
			closeErr := out.Close()
			if copyErr != nil {
				_ = root.Remove(filepath.FromSlash(clean))
				return copyErr
			}
			if closeErr != nil {
				_ = root.Remove(filepath.FromSlash(clean))
				return closeErr
			}
			if n > readCap {
				_ = root.Remove(filepath.FromSlash(clean))
				return fmt.Errorf("tar entry %q exceeded byte limit (%d bytes)", hdr.Name, readCap)
			}
			total += n
		case tar.TypeSymlink, tar.TypeLink:
			return fmt.Errorf("tar entry %q uses unsupported link type %q", hdr.Name, hdr.Typeflag)
		default:
			return fmt.Errorf("tar entry %q uses unsupported type %q", hdr.Name, hdr.Typeflag)
		}
	}
}

func prepareFreshDest(dest string) error {
	info, err := os.Lstat(dest)
	if errors.Is(err, os.ErrNotExist) {
		return os.MkdirAll(dest, 0o755)
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("tar destination %q is not a directory", dest)
	}
	entries, err := os.ReadDir(dest)
	if err != nil {
		return err
	}
	if len(entries) != 0 {
		return fmt.Errorf("tar destination %q is not empty", dest)
	}
	return nil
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
