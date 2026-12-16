package gitx

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// AddDetachedWorktree checks out commit into a new detached linked worktree at
// dir without running repository hooks.
func (r *Repo) AddDetachedWorktree(ctx context.Context, dir, commit string) (*Repo, error) {
	if commit == "" {
		return nil, fmt.Errorf("cannot create detached worktree for empty commit")
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return nil, err
	}
	// Point core.hooksPath at an empty directory so post-checkout hooks (both
	// RepoWiki's and third-party managers) never fire for an internal snapshot.
	emptyHooks, err := os.MkdirTemp("", "rwiki-nohooks-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(emptyHooks)

	if _, err := r.Run(ctx, "-c", "core.hooksPath="+emptyHooks, "worktree", "add", "--detach", "--quiet", dir, commit); err != nil {
		return nil, err
	}
	wt, err := Find(ctx, dir)
	if err != nil {
		_ = r.RemoveWorktree(ctx, dir)
		return nil, err
	}
	if top, err := filepath.EvalSymlinks(wt.Top); err == nil {
		wt.Top = top
	}
	return wt, nil
}

// RemoveWorktree removes a detached worktree created by AddDetachedWorktree,
// falling back to directory removal plus `git worktree prune`. It uses a fresh
// non-canceled context so cancellation still cleans up the checkout.
func (r *Repo) RemoveWorktree(ctx context.Context, dir string) error {
	cleanCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()

	_, err := r.Run(cleanCtx, "worktree", "remove", "--force", dir)
	if _, statErr := os.Lstat(dir); statErr == nil {
		_ = os.RemoveAll(dir)
		_, _ = r.Run(cleanCtx, "worktree", "prune")
	} else if err != nil {
		_, _ = r.Run(cleanCtx, "worktree", "prune")
	}
	return err
}

// PruneDetachedWorktrees removes any leftover worktree slots under baseDir
// (e.g. from a previously killed auto-update process) and prunes git metadata.
func (r *Repo) PruneDetachedWorktrees(ctx context.Context, baseDir string) {
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		slot := filepath.Join(baseDir, entry.Name())
		tree := filepath.Join(slot, "tree")
		if _, err := os.Lstat(tree); err == nil {
			_ = r.RemoveWorktree(ctx, tree)
		} else {
			_ = r.RemoveWorktree(ctx, slot)
		}
		_ = os.RemoveAll(slot)
	}
	cleanCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	_, _ = r.Run(cleanCtx, "worktree", "prune")
}
