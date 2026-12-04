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
}
