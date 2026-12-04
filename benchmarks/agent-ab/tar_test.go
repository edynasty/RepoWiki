package main

import (
	"archive/tar"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTarArchive(t *testing.T, entries []struct {
	hdr  tar.Header
	body string
}) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "test.tar")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	tw := tar.NewWriter(f)
	for _, e := range entries {
		hdr := e.hdr
		if hdr.Typeflag == tar.TypeReg && hdr.Size == 0 {
			hdr.Size = int64(len(e.body))
		}
		if hdr.Mode == 0 {
			hdr.Mode = 0o644
		}
		if err := tw.WriteHeader(&hdr); err != nil {
			t.Fatal(err)
		}
		if hdr.Typeflag == tar.TypeReg {
			if _, err := tw.Write([]byte(e.body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestExtractTarSafeAndRejectsUnsafeEntries(t *testing.T) {
	t.Run("normal archive", func(t *testing.T) {
		arc := writeTarArchive(t, []struct {
			hdr  tar.Header
			body string
		}{
			{hdr: tar.Header{Name: "./", Typeflag: tar.TypeDir, Mode: 0o755}},
			{hdr: tar.Header{Name: "sub/", Typeflag: tar.TypeDir, Mode: 0o755}},
			{hdr: tar.Header{Name: "sub/hello.txt", Typeflag: tar.TypeReg}, body: "hello\n"},
			{hdr: tar.Header{Name: "deep/nested/file.txt", Typeflag: tar.TypeReg}, body: "nested\n"},
		})
		dest := filepath.Join(t.TempDir(), "out")
		if err := extractTar(arc, dest); err != nil {
			t.Fatalf("extractTar: %v", err)
		}
		for rel, want := range map[string]string{
			"sub/hello.txt":        "hello\n",
			"deep/nested/file.txt": "nested\n",
		} {
			got, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(rel)))
			if err != nil {
				t.Fatalf("read %s: %v", rel, err)
			}
			if string(got) != want {
				t.Fatalf("%s = %q, want %q", rel, got, want)
			}
		}
	})

	for _, tc := range []struct {
		name    string
		hdr     tar.Header
		wantErr string
	}{
		{
			name:    "parent traversal",
			hdr:     tar.Header{Name: "../escape.txt", Typeflag: tar.TypeReg},
			wantErr: "escaping tar path",
		},
		{
			name:    "absolute path",
			hdr:     tar.Header{Name: "/etc/passwd", Typeflag: tar.TypeReg},
			wantErr: "absolute tar path",
		},
		{
			name:    "backslash path",
			hdr:     tar.Header{Name: `a\b.txt`, Typeflag: tar.TypeReg},
			wantErr: "unsafe tar path",
		},
		{
			name:    "symlink rejected",
			hdr:     tar.Header{Name: "link", Linkname: "../outside", Typeflag: tar.TypeSymlink},
			wantErr: "unsupported link type",
		},
		{
			name:    "dot symlink rejected",
			hdr:     tar.Header{Name: ".", Linkname: "../outside", Typeflag: tar.TypeSymlink},
			wantErr: "unsupported link type",
		},
		{
			name:    "dot regular file rejected",
			hdr:     tar.Header{Name: ".", Typeflag: tar.TypeReg},
			wantErr: "resolves to root directory",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			arc := writeTarArchive(t, []struct {
				hdr  tar.Header
				body string
			}{{hdr: tc.hdr, body: "x"}})
			err := extractTar(arc, filepath.Join(t.TempDir(), "out"))
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("extractTar(%s) = %v, want error containing %q", tc.name, err, tc.wantErr)
			}
		})
	}

	t.Run("non-empty destination rejected", func(t *testing.T) {
		arc := writeTarArchive(t, []struct {
			hdr  tar.Header
			body string
		}{{hdr: tar.Header{Name: "a.txt", Typeflag: tar.TypeReg}, body: "a"}})
		dest := filepath.Join(t.TempDir(), "out")
		if err := os.MkdirAll(dest, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dest, "existing.txt"), []byte("keep"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := extractTar(arc, dest); err == nil || !strings.Contains(err.Error(), "not empty") {
			t.Fatalf("extractTar(non-empty) = %v, want not empty error", err)
		}
	})

	t.Run("duplicate leaf entry rejected via O_EXCL", func(t *testing.T) {
		arc := writeTarArchive(t, []struct {
			hdr  tar.Header
			body string
		}{
			{hdr: tar.Header{Name: "dup.txt", Typeflag: tar.TypeReg}, body: "first"},
			{hdr: tar.Header{Name: "dup.txt", Typeflag: tar.TypeReg}, body: "second"},
		})
		dest := filepath.Join(t.TempDir(), "out")
		if err := extractTar(arc, dest); err == nil {
			t.Fatal("extractTar allowed duplicate leaf overwrite")
		}
		got, err := os.ReadFile(filepath.Join(dest, "dup.txt"))
		if err != nil || string(got) != "first" {
			t.Fatalf("dup.txt = %q, %v; want original untouched", got, err)
		}
	})

	t.Run("total byte limit enforced before writing", func(t *testing.T) {
		arc := writeTarArchive(t, []struct {
			hdr  tar.Header
			body string
		}{
			{hdr: tar.Header{Name: "a.txt", Typeflag: tar.TypeReg}, body: strings.Repeat("a", 60)},
			{hdr: tar.Header{Name: "b.txt", Typeflag: tar.TypeReg}, body: strings.Repeat("b", 60)},
		})
		dest := filepath.Join(t.TempDir(), "out")
		if err := extractTarWithLimits(arc, dest, 100, 100, 100); err == nil || !strings.Contains(err.Error(), "remaining archive budget") {
			t.Fatalf("extractTarWithLimits = %v, want remaining archive budget error", err)
		}
		if _, err := os.Stat(filepath.Join(dest, "b.txt")); !os.IsNotExist(err) {
			t.Fatalf("b.txt must not be created when header exceeds remaining budget")
		}
	})

	t.Run("entry count limit enforced", func(t *testing.T) {
		arc := writeTarArchive(t, []struct {
			hdr  tar.Header
			body string
		}{
			{hdr: tar.Header{Name: "a.txt", Typeflag: tar.TypeReg}, body: "a"},
			{hdr: tar.Header{Name: "b.txt", Typeflag: tar.TypeReg}, body: "b"},
			{hdr: tar.Header{Name: "c.txt", Typeflag: tar.TypeReg}, body: "c"},
		})
		dest := filepath.Join(t.TempDir(), "out")
		if err := extractTarWithLimits(arc, dest, 100, 1000, 2); err == nil || !strings.Contains(err.Error(), "entry limit") {
			t.Fatalf("extractTarWithLimits(entry limit) = %v, want entry limit error", err)
		}
	})
}
