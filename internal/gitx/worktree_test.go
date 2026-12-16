package gitx

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDetachedWorktreeSkipsHooksAndCleansUp(t *testing.T) {
	if !Available() {
		t.Skip("git not available")
	}
	dir := t.TempDir()
	if r, err := filepath.EvalSymlinks(dir); err == nil {
		dir = r
	}
	gitCmd := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_CONFIG_GLOBAL="+os.DevNull,
			"GIT_CONFIG_SYSTEM="+os.DevNull,
			"GIT_AUTHOR_NAME=test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}

	gitCmd("init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCmd("add", "a.txt")
	gitCmd("commit", "-q", "-m", "init")

	// Plant a post-checkout hook that creates a marker file if executed.
	marker := filepath.Join(t.TempDir(), "hook-ran")
	if runtime.GOOS != "windows" {
		hookPath := filepath.Join(dir, ".git", "hooks", "post-checkout")
		if err := os.MkdirAll(filepath.Dir(hookPath), 0o755); err != nil {
			t.Fatal(err)
		}
		script := "#!/bin/sh\necho ran > " + marker + "\n"
		if err := os.WriteFile(hookPath, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	ctx := context.Background()
	repo, err := Find(ctx, dir)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	head := repo.Head(ctx)

	base := filepath.Join(t.TempDir(), "auto-worktrees")
	slot := filepath.Join(base, "wt-1")
	tree := filepath.Join(slot, "tree")

	wt, err := repo.AddDetachedWorktree(ctx, tree, head)
	if err != nil {
		t.Fatalf("AddDetachedWorktree: %v", err)
	}
	if wt.Head(ctx) != head {
		t.Fatalf("wt head = %q, want %q", wt.Head(ctx), head)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("post-checkout hook ran during AddDetachedWorktree; expected hooks disabled")
	}

	// PruneDetachedWorktrees should remove both the worktree and its slot dir.
	repo.PruneDetachedWorktrees(ctx, base)
	if _, err := os.Stat(slot); !os.IsNotExist(err) {
		t.Fatalf("expected slot dir removed, stat err=%v", err)
	}
	if list := gitCmd("worktree", "list", "--porcelain"); strings.Count(list, "worktree ") != 1 {
		t.Fatalf("expected only main worktree after prune, got:\n%s", list)
	}
}
