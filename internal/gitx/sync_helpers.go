package gitx

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// RunInDir runs a git command inside an arbitrary directory using RepoWiki's
// safe, non-interactive git environment.
func RunInDir(ctx context.Context, dir string, args ...string) (string, error) {
	return run(ctx, dir, args...)
}

// SourceTreeHash computes a deterministic SHA-256 fingerprint of tracked files
// at rev under relRoot while excluding .rwiki/ and .gitattributes. Commits
// that only modify Wiki artifacts produce the same SourceTreeHash.
func (r *Repo) SourceTreeHash(ctx context.Context, rev, relRoot string) (string, error) {
	if strings.TrimSpace(rev) == "" {
		rev = "HEAD"
	}
	args := []string{"ls-tree", "-r", "-z", rev}
	cleanRel := strings.Trim(filepath.ToSlash(strings.TrimSpace(relRoot)), "/")
	if cleanRel == "." {
		cleanRel = ""
	}
	if cleanRel != "" {
		args = append(args, "--", cleanRel)
	}
	out, err := r.Run(ctx, args...)
	if err != nil {
		return "", err
	}
	recs := splitZ(out)
	type entry struct {
		path string
		meta string
	}
	var filtered []entry
	for _, rec := range recs {
		meta, p, ok := strings.Cut(rec, "\t")
		if !ok {
			continue
		}
		if isWikiArtifactPath(p, cleanRel) {
			continue
		}
		filtered = append(filtered, entry{path: p, meta: meta})
	}
	sort.Slice(filtered, func(i, j int) bool { return filtered[i].path < filtered[j].path })
	h := sha256.New()
	for _, e := range filtered {
		h.Write([]byte(e.meta))
		h.Write([]byte{'\t'})
		h.Write([]byte(e.path))
		h.Write([]byte{'\n'})
	}
	return hex.EncodeToString(h.Sum(nil))[:16], nil
}

// CommitOnlyTouchesWiki reports whether sha modified only RepoWiki artifacts
// (.rwiki/** or .gitattributes) and no source files.
func (r *Repo) CommitOnlyTouchesWiki(ctx context.Context, sha, relRoot string) bool {
	if strings.TrimSpace(sha) == "" {
		return false
	}
	changes, err := r.CommitChanges(ctx, sha)
	if err != nil || len(changes) == 0 {
		return false
	}
	cleanRel := strings.Trim(filepath.ToSlash(strings.TrimSpace(relRoot)), "/")
	if cleanRel == "." {
		cleanRel = ""
	}
	for _, ch := range changes {
		if !isWikiArtifactPath(ch.Path, cleanRel) {
			return false
		}
		if ch.OldPath != "" && !isWikiArtifactPath(ch.OldPath, cleanRel) {
			return false
		}
	}
	return true
}

func isWikiArtifactPath(p, relRoot string) bool {
	p = strings.TrimPrefix(filepath.ToSlash(p), "./")
	wikiPrefix := ".rwiki/"
	if relRoot != "" {
		wikiPrefix = relRoot + "/.rwiki/"
	}
	if strings.HasPrefix(p, wikiPrefix) || p == strings.TrimSuffix(wikiPrefix, "/") {
		return true
	}
	if p == ".gitattributes" || (relRoot != "" && p == relRoot+"/.gitattributes") {
		return true
	}
	return false
}

// RemoteURLByName returns the configured URL for remote (e.g. "origin").
func (r *Repo) RemoteURLByName(ctx context.Context, remote string) string {
	remote = strings.TrimSpace(remote)
	if remote == "" {
		remote = "origin"
	}
	out, err := r.Run(ctx, "remote", "get-url", "--", remote)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// RemoteNames returns all configured remote names.
func (r *Repo) RemoteNames(ctx context.Context) ([]string, error) {
	out, err := r.Run(ctx, "remote")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, line := range strings.Split(out, "\n") {
		if s := strings.TrimSpace(line); s != "" {
			names = append(names, s)
		}
	}
	return names, nil
}

// DefaultBranch detects the repository's primary branch (remote HEAD -> main -> master -> current).
func (r *Repo) DefaultBranch(ctx context.Context) string {
	if out, err := r.Run(ctx, "symbolic-ref", "--short", "-q", "refs/remotes/origin/HEAD"); err == nil {
		ref := strings.TrimSpace(out)
		if b, ok := strings.CutPrefix(ref, "origin/"); ok && b != "" {
			return b
		}
	}
	for _, cand := range []string{"main", "master"} {
		if _, err := r.Run(ctx, "show-ref", "--verify", "--quiet", "refs/heads/"+cand); err == nil {
			return cand
		}
		if _, err := r.Run(ctx, "show-ref", "--verify", "--quiet", "refs/remotes/origin/"+cand); err == nil {
			return cand
		}
	}
	if b := r.Branch(ctx); b != "" {
		return b
	}
	return "main"
}

// ResolveRef resolves a branch, ref, or commit to its full SHA, or "" if absent.
func (r *Repo) ResolveRef(ctx context.Context, ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" || strings.HasPrefix(ref, "-") {
		return ""
	}
	out, err := r.Run(ctx, "rev-parse", "--verify", "-q", ref+"^{commit}")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// RevListCount returns the number of commits in revRange (e.g. "main..HEAD").
func (r *Repo) RevListCount(ctx context.Context, revRange string) (int, error) {
	out, err := r.Run(ctx, "rev-list", "--count", revRange)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(out))
}

// MergeBase returns the common ancestor commit of a and b, or "" if none.
func (r *Repo) MergeBase(ctx context.Context, a, b string) string {
	out, err := r.Run(ctx, "merge-base", a, b)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// IsAncestor reports whether ancestor is an ancestor of descendant.
func (r *Repo) IsAncestor(ctx context.Context, ancestor, descendant string) bool {
	if !isObjectName(ancestor) || !isObjectName(descendant) {
		return false
	}
	_, err := r.Run(ctx, "merge-base", "--is-ancestor", ancestor, descendant)
	return err == nil
}

// MergeInProgress reports whether a merge, rebase, cherry-pick, or revert is active.
func (r *Repo) MergeInProgress() bool {
	for _, name := range []string{"MERGE_HEAD", "REBASE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "rebase-merge", "rebase-apply"} {
		if _, err := os.Stat(filepath.Join(r.GitDir, name)); err == nil {
			return true
		}
	}
	return false
}

// UnmergedPaths returns unmerged paths under pathspec (empty = entire repo).
func (r *Repo) UnmergedPaths(ctx context.Context, pathspec string) ([]string, error) {
	args := []string{"diff", "--name-only", "--diff-filter=U", "-z"}
	if pathspec != "" {
		args = append(args, "--", pathspec)
	}
	out, err := r.Run(ctx, args...)
	if err != nil {
		return nil, err
	}
	return splitZ(out), nil
}

// StagedPaths returns paths currently staged in the Git index.
func (r *Repo) StagedPaths(ctx context.Context) ([]string, error) {
	out, err := r.Run(ctx, "diff", "--cached", "--name-only", "-z")
	if err != nil {
		return nil, err
	}
	return splitZ(out), nil
}

// ShowStageBlob returns the blob bytes for index stage (1=base, 2=ours, 3=theirs).
func (r *Repo) ShowStageBlob(ctx context.Context, stage int, relPath string) ([]byte, error) {
	out, err := r.Run(ctx, "show", ":"+strconv.Itoa(stage)+":"+filepath.ToSlash(relPath))
	if err != nil {
		return nil, err
	}
	return []byte(out), nil
}
