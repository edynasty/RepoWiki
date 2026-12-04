package e2e

import (
	"os"
	"path/filepath"
	"testing"
)

// TestExportPrunesOnlyItsOwnOutput: --force into a foreign directory and a
// re-export into a previous export keep files RepoWiki did not write.
func TestExportPrunesOnlyItsOwnOutput(t *testing.T) {
	x := newH(t)
	dir := x.repo()
	x.ok(dir, "init")
	if r := x.runIn(dir, entry("modules/alpha", "Alpha", "The alpha functions.", "internal/alpha/alpha.go:3-4"), "submit", "-"); r.code != 0 {
		t.Fatalf("submit: %s %s", r.out, r.err)
	}
	out := filepath.Join(tempDir(t), "out")
	x.ok(dir, "export", "--to", out)
	notes := filepath.Join(out, "notes.md")
	if err := os.WriteFile(notes, []byte("user notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	x.ok(dir, "export", "--to", out)
	if _, err := os.Stat(notes); err != nil {
		t.Fatalf("re-export deleted a user file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "modules", "alpha.md")); err != nil {
		t.Fatalf("re-export lost the entry page: %v", err)
	}

	foreignDir := t.TempDir()
	foreign := filepath.Join(foreignDir, "foreign.md")
	if err := os.WriteFile(foreign, []byte("someone else's page\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	x.ok(dir, "export", "--to", foreignDir, "--force")
	if _, err := os.Stat(foreign); err != nil {
		t.Fatalf("forced export deleted a foreign file: %v", err)
	}
}

// TestExportListsEveryInvalidEntry: export uses the same acceptance policy
// as verify. A header id that does not match its file and a file whose name
// is not a valid id are skipped and listed in invalid.
func TestExportListsEveryInvalidEntry(t *testing.T) {
	x := newH(t)
	dir := x.repo()
	x.ok(dir, "init")
	write(t, dir, map[string]string{
		".rwiki/knowledge/wrong.md": `---
id: other
kind: module
title: Wrong
summary: Header id does not match the file.
basis: source
sources:
  - path: internal/alpha/alpha.go
    lines: 3-4
---

## Details
`,
		".rwiki/knowledge/Bad_NAME.md": `---
id: bad-name
kind: module
title: Bad file name
summary: The file name is not a valid id.
basis: source
sources:
  - path: internal/alpha/alpha.go
    lines: 3-4
---

## Details
`,
	})
	out := filepath.Join(tempDir(t), "out")
	var res struct {
		Dir     string
		Format  string
		Entries int
		Files   []string
		Invalid []string
	}
	x.json(dir, &res, "export", "--to", out)
	if res.Entries != 0 {
		t.Errorf("entries = %d, want 0", res.Entries)
	}
	for _, want := range []string{"wrong", "Bad_NAME.md"} {
		if !has(res.Invalid, want) {
			t.Errorf("invalid = %v, want %s", res.Invalid, want)
		}
	}
	for _, not := range []string{"other.md", "wrong.md", "Bad_NAME.md"} {
		if _, err := os.Stat(filepath.Join(out, not)); err == nil {
			t.Errorf("invalid entry exported as %s", not)
		}
	}
}
