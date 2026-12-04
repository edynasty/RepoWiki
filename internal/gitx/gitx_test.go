package gitx_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/gitx"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

// isolateGit keeps the user's git configuration out of these tests.
func isolateGit(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
}

func repo(t *testing.T, files map[string]string) (string, *gitx.Repo) {
	t.Helper()
	isolateGit(t)
	dir := testenv.GitProject(t, files)
	r, err := gitx.Find(context.Background(), dir)
	if err != nil {
		t.Fatalf("Find(%q): %v", dir, err)
	}
	return dir, r
}

func TestFind(t *testing.T) {
	if testing.Short() {
		t.Skip("shells out to git")
	}
	isolateGit(t)
	plain := t.TempDir()
	if _, err := gitx.Find(context.Background(), plain); !errors.Is(err, gitx.ErrNotRepository) {
		t.Fatalf("Find(plain) error = %v, want ErrNotRepository", err)
	}
	dir, r := repo(t, map[string]string{
		"README.md":      "readme",
		"sub/deep/a.txt": "a",
	})
	if r.Top != dir {
		t.Errorf("Top = %q, want %q", r.Top, dir)
	}
	if r.GitDir != r.CommonDir {
		t.Errorf("GitDir %q != CommonDir %q in a normal checkout", r.GitDir, r.CommonDir)
	}
	if !strings.HasPrefix(r.GitDir, dir) {
		t.Errorf("GitDir = %q, want it under %q", r.GitDir, dir)
	}
	if r.LinkedWorktree() {
		t.Error("a normal checkout reported as a linked worktree")
	}
	sub, err := gitx.Find(context.Background(), filepath.Join(dir, "sub", "deep"))
	if err != nil {
		t.Fatalf("Find(subdir): %v", err)
	}
	if sub.Top != dir {
		t.Errorf("Top from a subdirectory = %q, want %q", sub.Top, dir)
	}
}

func TestHeadBranchAndCommits(t *testing.T) {
	dir, r := repo(t, map[string]string{"a.txt": "one\n"})
	ctx := context.Background()
	first := r.Head(ctx)
	if len(first) != 40 {
		t.Fatalf("Head = %q", first)
	}
	if got := r.Branch(ctx); got != "main" {
		t.Errorf("Branch = %q, want main", got)
	}
	if got := r.RootCommit(ctx); got != first {
		t.Errorf("RootCommit = %q, want %q", got, first)
	}
	if !r.CommitExists(ctx, first) {
		t.Error("Head reported as not existing")
	}
	if r.CommitExists(ctx, "") {
		t.Error("an empty sha exists")
	}
	if r.CommitExists(ctx, strings.Repeat("0", 40)) {
		t.Error("a bogus sha exists")
	}
	testenv.Write(t, dir, map[string]string{"a.txt": "two\n"})
	testenv.Git(t, dir, "commit", "-q", "-am", "second")
	second := r.Head(ctx)
	if second == first {
		t.Fatal("HEAD did not move")
	}
	if got := r.RootCommit(ctx); got != first {
		t.Errorf("RootCommit after a second commit = %q, want the first %q", got, first)
	}
	if subject := r.CommitSubject(ctx, second); subject != "second" {
		t.Errorf("CommitSubject = %q", subject)
	}
	if got := r.CommitSubject(ctx, "not-a-commit"); got != "" {
		t.Errorf("CommitSubject(bogus) = %q, want empty", got)
	}
	testenv.Git(t, dir, "checkout", "-q", "--detach")
	if got := r.Branch(ctx); got != "" {
		t.Errorf("Branch detached = %q, want empty", got)
	}
	if r.Head(ctx) == "" {
		t.Error("Head detached = empty")
	}
	testenv.Git(t, dir, "checkout", "-q", "main")
}

func TestListFiles(t *testing.T) {
	fixture := map[string]string{
		"README.md":      "readme",
		"with space.txt": "space",
		"unicode-é.txt":  "unicode",
		"sub/deep/x.txt": "deep",
		"build/out.bin":  "ignored?",
		".gitignore":     "build/\n",
	}
	wantFiles := []string{"README.md", "with space.txt", "unicode-é.txt", "sub/deep/x.txt", "new.txt"}
	// NTFS forbids ASCII control characters (0x00-0x1F, including LF) in
	// filenames; keep the on-disk newline-filename integration test on Unix
	// and verify NUL-delimited parser handling on all OSes in parse_test.go.
	if runtime.GOOS != "windows" {
		fixture["line\nbreak.txt"] = "newline"
		wantFiles = append(wantFiles, "line\nbreak.txt")
	}
	dir, r := repo(t, fixture)
	if err := os.WriteFile(filepath.Join(dir, "new.txt"), []byte("untracked"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	files, err := r.ListFiles(ctx, dir)
	if err != nil {
		t.Fatalf("ListFiles: %v", err)
	}
	seen := map[string]bool{}
	for _, f := range files {
		if seen[f] {
			t.Errorf("duplicate path %q", f)
		}
		seen[f] = true
	}
	for _, want := range wantFiles {
		if !seen[want] {
			t.Errorf("ListFiles missing %q (got %q)", want, files)
		}
	}
	if seen["build/out.bin"] {
		t.Errorf("ListFiles listed an ignored file: %q", files)
	}
	if !seen[".gitignore"] {
		t.Errorf("ListFiles omitted a tracked dotfile: %q", files)
	}
	// From a subdirectory the paths are relative to that directory.
	sub := filepath.Join(dir, "sub")
	subFiles, err := r.ListFiles(ctx, sub)
	if err != nil {
		t.Fatalf("ListFiles(sub): %v", err)
	}
	if len(subFiles) != 1 || subFiles[0] != "deep/x.txt" {
		t.Errorf("ListFiles(sub) = %q, want [deep/x.txt]", subFiles)
	}
}

func TestDiffNamesAndCommitChanges(t *testing.T) {
	dir, r := repo(t, map[string]string{
		"modify.txt":   "one\n",
		"delete.txt":   "gone\n",
		"old name.txt": "renamed\n",
	})
	ctx := context.Background()
	first := r.Head(ctx)
	root, err := r.CommitChanges(ctx, first)
	if err != nil {
		t.Fatalf("CommitChanges(root): %v", err)
	}
	if len(root) != 3 {
		t.Errorf("root commit changes = %+v, want all three files", root)
	}
	for _, c := range root {
		if c.Status != 'A' {
			t.Errorf("root commit status for %q = %c, want A", c.Path, c.Status)
		}
	}

	testenv.Write(t, dir, map[string]string{"modify.txt": "two\n"})
	if err := os.Remove(filepath.Join(dir, "delete.txt")); err != nil {
		t.Fatal(err)
	}
	testenv.Git(t, dir, "mv", "old name.txt", "new name-é.txt")
	testenv.Write(t, dir, map[string]string{"added.txt": "new\n"})
	testenv.Git(t, dir, "add", "-A")
	testenv.Git(t, dir, "commit", "-q", "-m", "second")
	second := r.Head(ctx)

	changes, err := r.DiffNames(ctx, first, second)
	if err != nil {
		t.Fatalf("DiffNames: %v", err)
	}
	byPath := map[string]gitx.Change{}
	for _, c := range changes {
		byPath[c.Path] = c
	}
	if c := byPath["modify.txt"]; c.Status != 'M' {
		t.Errorf("modify = %+v, want M", c)
	}
	if c := byPath["delete.txt"]; c.Status != 'D' {
		t.Errorf("delete = %+v, want D", c)
	}
	if c := byPath["added.txt"]; c.Status != 'A' {
		t.Errorf("add = %+v, want A", c)
	}
	rename := byPath["new name-é.txt"]
	if rename.Status != 'R' || rename.OldPath != "old name.txt" {
		t.Errorf("rename = %+v, want R from 'old name.txt'", rename)
	}
	if _, ok := byPath["old name.txt"]; ok {
		t.Errorf("rename was not detected: %+v", changes)
	}

	commitChanges, err := r.CommitChanges(ctx, second)
	if err != nil {
		t.Fatalf("CommitChanges: %v", err)
	}
	statuses := map[string]byte{}
	for _, c := range commitChanges {
		statuses[c.Path] = c.Status
	}
	if statuses["modify.txt"] != 'M' || statuses["delete.txt"] != 'D' || statuses["added.txt"] != 'A' || statuses["new name-é.txt"] != 'R' {
		t.Errorf("second commit changes = %+v", commitChanges)
	}
}

func TestCommitChangesOnMergeCommit(t *testing.T) {
	dir, r := repo(t, map[string]string{"base.txt": "base\n"})
	ctx := context.Background()
	testenv.Git(t, dir, "checkout", "-q", "-b", "side")
	testenv.Write(t, dir, map[string]string{"side.txt": "side\n"})
	testenv.Git(t, dir, "add", "-A")
	testenv.Git(t, dir, "commit", "-q", "-m", "side")
	testenv.Git(t, dir, "checkout", "-q", "main")
	testenv.Write(t, dir, map[string]string{"main.txt": "main\n"})
	testenv.Git(t, dir, "add", "-A")
	testenv.Git(t, dir, "commit", "-q", "-m", "main")
	testenv.Git(t, dir, "merge", "-q", "--no-ff", "side", "-m", "merge side")

	// A merge commit has two parents; its changes are those against the
	// first one. diff-tree prints nothing for a merge without this.
	changes, err := r.CommitChanges(ctx, r.Head(ctx))
	if err != nil {
		t.Fatalf("CommitChanges(merge): %v", err)
	}
	if len(changes) != 1 || changes[0].Path != "side.txt" || changes[0].Status != 'A' {
		t.Errorf("merge changes = %+v, want only the merged side.txt", changes)
	}
}

func TestStatusPorcelain(t *testing.T) {
	dir, r := repo(t, map[string]string{
		"clean.txt":     "clean\n",
		"modified.txt":  "one\n",
		"deleted.txt":   "bye\n",
		"unicode-é.txt": "unicode\n",
	})
	ctx := context.Background()
	testenv.Write(t, dir, map[string]string{"modified.txt": "two\n"})
	if err := os.Remove(filepath.Join(dir, "deleted.txt")); err != nil {
		t.Fatal(err)
	}
	untracked := map[string]string{
		"untracked file.txt":    "u",
		"unicode-é changed.txt": "x",
	}
	wantStatus := []string{"modified.txt", "deleted.txt", "untracked file.txt", "unicode-é changed.txt"}
	// NTFS forbids LF in filenames; NUL-delimited porcelain parsing for
	// control characters is also verified cross-platform in parse_test.go.
	if runtime.GOOS != "windows" {
		untracked["line\nbreak.txt"] = "n"
		wantStatus = append(wantStatus, "line\nbreak.txt")
	}
	testenv.Write(t, dir, untracked)
	changes, err := r.Status(ctx)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	got := map[string]byte{}
	for _, c := range changes {
		got[c.Path] = c.Status
	}
	for _, want := range wantStatus {
		if _, ok := got[want]; !ok {
			t.Errorf("Status missing %q (got %+v)", want, changes)
		}
	}
	if got["modified.txt"] != 'M' {
		t.Errorf("modified status = %c, want M", got["modified.txt"])
	}
	if got["deleted.txt"] != 'D' {
		t.Errorf("deleted status = %c, want D", got["deleted.txt"])
	}
	if got["untracked file.txt"] != '?' {
		t.Errorf("untracked status = %c, want ?", got["untracked file.txt"])
	}
	if _, ok := got["clean.txt"]; ok {
		t.Errorf("Status reported a clean file: %+v", changes)
	}
	// Staged additions and modifications are reported too.
	testenv.Git(t, dir, "add", "untracked file.txt")
	changes, err = r.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range changes {
		if c.Path == "untracked file.txt" && c.Status != 'A' {
			t.Errorf("staged add status = %c, want A", c.Status)
		}
	}
}

func TestShowFileAndDiff(t *testing.T) {
	dir, r := repo(t, map[string]string{"a.txt": "old\n", "b.txt": "b\n"})
	ctx := context.Background()
	head := r.Head(ctx)
	content, err := r.ShowFile(ctx, head, "a.txt")
	if err != nil || string(content) != "old\n" {
		t.Errorf("ShowFile = %q, %v", content, err)
	}
	if _, err := r.ShowFile(ctx, head, "missing.txt"); err == nil {
		t.Error("ShowFile of a missing path succeeded")
	}
	testenv.Write(t, dir, map[string]string{"a.txt": "new\n"})
	diff, err := r.Diff(ctx, head, 0, "a.txt")
	if err != nil {
		t.Fatalf("Diff: %v", err)
	}
	if !strings.Contains(diff, "-old") || !strings.Contains(diff, "+new") {
		t.Errorf("Diff = %q", diff)
	}
	if strings.Contains(diff, "b.txt") {
		t.Errorf("Diff ignored the path filter: %q", diff)
	}
	truncated, err := r.Diff(ctx, head, 20, "a.txt")
	if err != nil || !strings.Contains(truncated, "[diff truncated]") {
		t.Errorf("truncated diff = %q, %v", truncated, err)
	}
}

func TestConfigRemoteAndHooks(t *testing.T) {
	dir, r := repo(t, map[string]string{"a.txt": "x\n"})
	ctx := context.Background()
	if got := r.ConfigGet(ctx, "core.bare"); got != "false" {
		t.Errorf("core.bare = %q", got)
	}
	if got := r.ConfigGet(ctx, "no.such.key"); got != "" {
		t.Errorf("unset config = %q, want empty", got)
	}
	testenv.Git(t, dir, "remote", "add", "origin", "https://example.com/repo.git")
	if got := r.RemoteURL(ctx); got != "https://example.com/repo.git" {
		t.Errorf("RemoteURL = %q", got)
	}
	hooks, err := r.HooksDir(ctx)
	if err != nil {
		t.Fatalf("HooksDir: %v", err)
	}
	if hooks != filepath.Join(dir, ".git", "hooks") {
		t.Errorf("HooksDir = %q, want %q", hooks, filepath.Join(dir, ".git", "hooks"))
	}
	custom := filepath.Join(t.TempDir(), "my-hooks")
	testenv.Git(t, dir, "config", "core.hooksPath", custom)
	if got, err := r.HooksDir(ctx); err != nil || got != custom {
		t.Errorf("HooksDir(core.hooksPath) = %q, %v; want %q", got, err, custom)
	}
}

func TestLinkedWorktree(t *testing.T) {
	dir, r := repo(t, map[string]string{"a.txt": "x\n"})
	if !gitx.Available() {
		t.Skip("git not available")
	}
	wt := filepath.Join(t.TempDir(), "wt")
	cmd := exec.Command("git", "worktree", "add", "-q", wt, "-b", "wt")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("git worktree add is unavailable here: %v\n%s", err, out)
	}
	w, err := gitx.Find(context.Background(), wt)
	if err != nil {
		t.Fatalf("Find(worktree): %v", err)
	}
	if !w.LinkedWorktree() {
		t.Error("a linked worktree was not recognised")
	}
	if w.CommonDir != r.CommonDir {
		t.Errorf("CommonDir = %q, want the main %q", w.CommonDir, r.CommonDir)
	}
	if w.GitDir == w.CommonDir {
		t.Errorf("GitDir = CommonDir in a linked worktree (%q)", w.GitDir)
	}
	if !strings.HasPrefix(w.GitDir, w.CommonDir) {
		t.Errorf("GitDir %q is not inside CommonDir %q", w.GitDir, w.CommonDir)
	}
}

func TestRunErrorIncludesStderr(t *testing.T) {
	_, r := repo(t, map[string]string{"a.txt": "x\n"})
	_, err := r.Run(context.Background(), "not-a-git-command")
	if err == nil {
		t.Fatal("Run of an invalid command succeeded")
	}
	if !strings.Contains(err.Error(), "git not-a-git-command") {
		t.Errorf("error = %v, want it to name the command", err)
	}
}
