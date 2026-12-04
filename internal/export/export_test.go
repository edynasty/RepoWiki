package export_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/edynasty/RepoWiki/internal/export"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

const goodEntry = `---
id: modules/x
kind: module
title: X
summary: The x module.
basis: source
sources:
  - path: a.go
    lines: 1-2
---

## Details

See ` + "`a.go:1-2`" + `.
`

func project(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	testenv.Write(t, dir, map[string]string{
		"a.go":                          "package a\n\nvar X = 1\n",
		".rwiki/knowledge/modules/x.md": goodEntry,
	})
	return dir
}

// Export prunes only files a previous export recorded as its own output:
// a file a user added to the directory survives even after --force.
func TestExportPrunesOnlyOwnedFiles(t *testing.T) {
	ctx := context.Background()
	eng := testenv.Open(t, project(t))
	out := filepath.Join(t.TempDir(), "out")

	if _, err := export.Export(ctx, eng, export.Options{Dir: out}); err != nil {
		t.Fatalf("first export: %v", err)
	}
	if err := os.WriteFile(filepath.Join(out, "notes.md"), []byte("user notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := export.Export(ctx, eng, export.Options{Dir: out})
	if err != nil {
		t.Fatalf("re-export: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "notes.md")); err != nil {
		t.Fatalf("re-export deleted a user file: %v", err)
	}
	for _, want := range []string{"modules/x.md", "index.md", export.MarkerName} {
		if !hasFile(res.Files, want) {
			t.Errorf("files = %v, want %s", res.Files, want)
		}
		if _, err := os.Stat(filepath.Join(out, want)); err != nil {
			t.Errorf("%s missing: %v", want, err)
		}
	}

	// --force into a directory with foreign content and no marker cannot
	// know what RepoWiki wrote, so it must not prune anything there.
	foreignDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(foreignDir, "foreign.md"), []byte("foreign\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := export.Export(ctx, eng, export.Options{Dir: foreignDir, Force: true}); err != nil {
		t.Fatalf("forced export: %v", err)
	}
	if _, err := os.Stat(filepath.Join(foreignDir, "foreign.md")); err != nil {
		t.Fatalf("forced export deleted foreign content: %v", err)
	}
}

// Export applies the same acceptance test as verify: an entry whose header
// id does not match its file, and a file whose name is not a valid id, are
// skipped and both are listed in invalid.
func TestExportReportsEveryInvalidEntry(t *testing.T) {
	ctx := context.Background()
	dir := project(t)
	testenv.Write(t, dir, map[string]string{
		".rwiki/knowledge/wrong.md": `---
id: other
kind: module
title: Wrong
summary: Header id does not match the path.
basis: source
---

See ` + "`a.go:1-2`" + `.
`,
		".rwiki/knowledge/Bad_NAME.md": `---
id: bad-name
kind: module
title: Bad file name
summary: The file name is not a valid id.
basis: source
---

See ` + "`a.go:1-2`" + `.
`,
	})
	eng := testenv.Open(t, dir)
	out := filepath.Join(t.TempDir(), "out")
	res, err := export.Export(ctx, eng, export.Options{Dir: out})
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	for _, want := range []string{"wrong", "Bad_NAME.md"} {
		if !hasID(res.Invalid, want) {
			t.Errorf("invalid = %v, want %s", res.Invalid, want)
		}
	}
	if res.Entries != 1 {
		t.Errorf("entries = %d, want the one valid entry", res.Entries)
	}
	for _, not := range []string{"other.md", "wrong.md", "Bad_NAME.md"} {
		if _, err := os.Stat(filepath.Join(out, not)); err == nil {
			t.Errorf("invalid entry exported as %s", not)
		}
	}
}

func hasFile(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func hasID(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
