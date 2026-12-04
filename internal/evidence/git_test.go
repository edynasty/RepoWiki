package evidence_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func checkerFor(t *testing.T, dir string) *evidence.Checker {
	t.Helper()
	root, err := fsx.Open(dir, nil, nil)
	if err != nil {
		t.Fatalf("fsx.Open(%q): %v", dir, err)
	}
	t.Cleanup(func() { root.Close() })
	return &evidence.Checker{Root: root, Inventory: root.Files}
}

func entry(path string, lines knowledge.Lines) *knowledge.Entry {
	return &knowledge.Entry{
		ID: "modules/core", Kind: knowledge.KindModule, Title: "Core", Summary: "S.",
		Basis: knowledge.BasisSource, Body: "see `" + path + "`",
		Sources: []knowledge.Source{{Path: path, Lines: lines}},
	}
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for p, c := range files {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGitLifecycleKeepsFreshnessContentBased(t *testing.T) {
	dir := testenv.GitProject(t, map[string]string{
		"README.md":    "# Project\n",
		"src/value.go": "package src\n\nfunc Value() int { return 1 }\n",
	})
	e := entry("src/value.go", knowledge.Lines{From: 3, To: 3})
	checkerFor(t, dir).Stamp(context.Background(), e)

	// Same content on another branch is still fresh.
	testenv.Git(t, dir, "checkout", "-q", "-b", "other")
	writeFiles(t, dir, map[string]string{"src/value.go": "package src\n\nfunc Value() int { return 2 }\n"})
	testenv.Git(t, dir, "commit", "-q", "-am", "change")
	if st := checkerFor(t, dir).Check(context.Background(), e); st.State != evidence.Stale {
		t.Errorf("after branch switch with different content: %+v, want stale", st)
	}
	testenv.Git(t, dir, "checkout", "-q", "main")
	if st := checkerFor(t, dir).Check(context.Background(), e); st.State != evidence.Fresh {
		t.Errorf("back on main the same content is stale: %+v", st)
	}

	// A rewrite of history does not affect content-based freshness.
	testenv.Git(t, dir, "commit", "-q", "--amend", "--allow-empty", "-m", "rewritten")
	if st := checkerFor(t, dir).Check(context.Background(), e); st.State != evidence.Fresh {
		t.Errorf("amending history changed freshness: %+v", st)
	}

	// A rename removes the cited path: the entry must be updated.
	testenv.Git(t, dir, "mv", "src/value.go", "src/renamed.go")
	testenv.Git(t, dir, "commit", "-q", "-m", "rename")
	st := checkerFor(t, dir).Check(context.Background(), e)
	if st.State != evidence.Stale {
		t.Errorf("after rename = %+v, want stale", st)
	}
	for _, s := range st.Sources {
		if s.Path == "src/value.go" && s.State != evidence.SourceMissing {
			t.Errorf("rename source state = %q, want missing", s.State)
		}
	}
	// The entry can be stamped against the new path and is fresh again.
	e2 := entry("src/renamed.go", knowledge.Lines{From: 3, To: 3})
	if is := checkerFor(t, dir).Stamp(context.Background(), e2); len(is) != 0 {
		t.Fatalf("stamp after rename: %v", is)
	}
	if st := checkerFor(t, dir).Check(context.Background(), e2); st.State != evidence.Fresh {
		t.Errorf("renamed file is stale: %+v", st)
	}

	// Uncommitted edits are seen: freshness does not require a commit.
	writeFiles(t, dir, map[string]string{"src/renamed.go": "package src\n\nfunc Value() int { return 3 }\n"})
	if st := checkerFor(t, dir).Check(context.Background(), e2); st.State != evidence.Stale {
		t.Errorf("uncommitted change not seen: %+v", st)
	}
}

func TestGitLinkedWorktreeFreshness(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	dir := testenv.GitProject(t, map[string]string{"src/a.go": "one\ntwo\n"})
	e := entry("src/a.go", knowledge.Lines{From: 1, To: 2})
	checkerFor(t, dir).Stamp(context.Background(), e)
	wt := filepath.Join(t.TempDir(), "wt")
	cmd := exec.Command("git", "worktree", "add", "-q", wt, "-b", "wt-branch")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("git worktree add is unavailable here: %v\n%s", err, out)
	}
	if st := checkerFor(t, wt).Check(context.Background(), e); st.State != evidence.Fresh {
		t.Errorf("same content in a linked worktree = %+v, want fresh", st)
	}
	// The worktree is a separate checkout: edits there do not affect the
	// entry's freshness in the main work tree.
	writeFiles(t, wt, map[string]string{"src/a.go": "one\ntwo changed\n"})
	if st := checkerFor(t, wt).Check(context.Background(), e); st.State != evidence.Stale {
		t.Errorf("worktree edit not seen in that worktree: %+v", st)
	}
	if st := checkerFor(t, dir).Check(context.Background(), e); st.State != evidence.Fresh {
		t.Errorf("worktree edit leaked into the main checkout: %+v", st)
	}
}

func TestFreshnessNonGitProject(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"a.go": "one\ntwo\n"})
	e := entry("a.go", knowledge.Lines{From: 2, To: 2})
	checkerFor(t, dir).Stamp(context.Background(), e)
	if st := checkerFor(t, dir).Check(context.Background(), e); st.State != evidence.Fresh {
		t.Errorf("non-git project = %+v", st)
	}
}
