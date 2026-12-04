// Package gitx runs the git plumbing RepoWiki needs. Every call shells out to
// the user's git with optional locks disabled, so RepoWiki never contends with
// a concurrent git operation for the index lock.
package gitx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

// locationVars are the variables git exports to hooks to pin the repository.
// RepoWiki always locates the repository from a directory instead: inherited
// from a hook in a linked worktree, GIT_DIR would make git treat a project
// subdirectory as the work tree top and stop applying the top-level
// .gitignore.
var locationVars = []string{
	"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_PREFIX", "GIT_COMMON_DIR",
	"GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_NAMESPACE",
	"GIT_LITERAL_PATHSPECS", "GIT_GLOB_PATHSPECS", "GIT_NOGLOB_PATHSPECS", "GIT_ICASE_PATHSPECS",
}

// StripLocation returns env without git's location and pathspec variables.
// Use it for processes started from a hook, so they find the repository
// from their directory like a user's shell would.
func StripLocation(env []string) []string {
	out := make([]string, 0, len(env)+4)
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		if !slices.Contains(locationVars, k) {
			out = append(out, kv)
		}
	}
	return out
}

// gitEnv is the environment for git itself: literal pathspecs (paths from
// entry files must not be read as wildcards or ":(magic)"), no optional
// locks, no prompts, untranslated messages.
func gitEnv() []string {
	return append(StripLocation(os.Environ()), "GIT_OPTIONAL_LOCKS=0", "LC_ALL=C", "GIT_TERMINAL_PROMPT=0", "GIT_LITERAL_PATHSPECS=1")
}

// ErrNotRepository reports a directory that is not inside a git work tree.
var ErrNotRepository = errors.New("not a git repository")

// Repo is one git work tree.
type Repo struct {
	// Top is the absolute work tree root.
	Top string
	// GitDir is this work tree's git directory (differs from CommonDir in a
	// linked worktree).
	GitDir string
	// CommonDir is the repository's shared git directory.
	CommonDir string
}

// Available reports whether a git executable is on PATH.
func Available() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

// Find returns the work tree containing dir.
func Find(ctx context.Context, dir string) (*Repo, error) {
	if !Available() {
		return nil, ErrNotRepository
	}
	out, err := run(ctx, dir, "rev-parse", "--show-toplevel", "--absolute-git-dir", "--git-common-dir")
	if err != nil {
		return nil, ErrNotRepository
	}
	rawLines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(rawLines) != 3 {
		return nil, ErrNotRepository
	}
	lines := make([]string, 3)
	for i, l := range rawLines {
		lines[i] = trimGitPathLine(l, runtime.GOOS == "windows")
	}
	if lines[0] == "" {
		return nil, ErrNotRepository
	}
	common := lines[2]
	if !filepath.IsAbs(common) {
		common = filepath.Join(dir, common)
	}
	r := &Repo{
		Top:       filepath.Clean(lines[0]),
		GitDir:    filepath.Clean(lines[1]),
		CommonDir: filepath.Clean(common),
	}
	if abs, err := filepath.EvalSymlinks(r.CommonDir); err == nil {
		r.CommonDir = abs
	}
	return r, nil
}

// LinkedWorktree reports whether this is a secondary worktree.
func (r *Repo) LinkedWorktree() bool {
	a, _ := filepath.EvalSymlinks(r.GitDir)
	b, _ := filepath.EvalSymlinks(r.CommonDir)
	return a != b
}

// Run runs git in the work tree and returns stdout.
func (r *Repo) Run(ctx context.Context, args ...string) (string, error) {
	return run(ctx, r.Top, args...)
}

type gitError struct {
	args string
	msg  string
	err  error
}

func (e *gitError) Error() string {
	return fmt.Sprintf("git %s: %s", e.args, e.msg)
}

func (e *gitError) Unwrap() error { return e.err }

func run(ctx context.Context, dir string, args ...string) (string, error) {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
	}
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = gitEnv()
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return stdout.String(), &gitError{args: strings.Join(args, " "), msg: msg, err: err}
	}
	return stdout.String(), nil
}

// Head returns the commit HEAD points at, or "" for an unborn branch.
func (r *Repo) Head(ctx context.Context) string {
	out, err := r.Run(ctx, "rev-parse", "--verify", "-q", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// Branch returns the checked-out branch name, or "" when HEAD is detached.
func (r *Repo) Branch(ctx context.Context) string {
	out, err := r.Run(ctx, "symbolic-ref", "--short", "-q", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// RootCommit returns the oldest root commit reachable from HEAD. It identifies
// the project across clones and moves; "" when there is no commit.
func (r *Repo) RootCommit(ctx context.Context) string {
	out, err := r.Run(ctx, "rev-list", "--max-parents=0", "HEAD")
	if err != nil {
		return ""
	}
	fields := strings.Fields(out)
	if len(fields) == 0 {
		return ""
	}
	return fields[len(fields)-1]
}

// CommitExists reports whether sha names a commit in this repository. Only
// hexadecimal object names are accepted: the value comes from entry files,
// which are untrusted, and is later passed to git as an argument.
func (r *Repo) CommitExists(ctx context.Context, sha string) bool {
	if !isObjectName(sha) {
		return false
	}
	_, err := r.Run(ctx, "cat-file", "-e", sha+"^{commit}")
	return err == nil
}

func isObjectName(s string) bool {
	if len(s) < 4 || len(s) > 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// TypeAt returns the object type of path in commit: "blob" for a file (or
// symbolic link), "tree" for a directory, "commit" for a submodule and ""
// when the path does not exist there or cannot be read.
func (r *Repo) TypeAt(ctx context.Context, commit, path string) string {
	if !isObjectName(commit) {
		return ""
	}
	out, err := r.Run(ctx, "ls-tree", "-z", commit, "--", path)
	if err != nil {
		return ""
	}
	// "<mode> <type> <object>\t<path>\x00"; exactly one entry for a path.
	recs := splitZ(out)
	if len(recs) != 1 {
		return ""
	}
	meta, p, ok := strings.Cut(recs[0], "\t")
	f := strings.Fields(meta)
	if !ok || p != path || len(f) != 3 {
		return ""
	}
	return f[1]
}

// trimGitPathLine removes a single line terminator from git path output without
// stripping intentional trailing spaces. On Unix, git terminates paths with LF
// only and a trailing CR is a legal filename byte; on Windows, CRLF is also a
// line terminator and CR is not a valid filename character.
func trimGitPathLine(out string, windows bool) string {
	out = strings.TrimSuffix(out, "\n")
	if windows {
		out = strings.TrimSuffix(out, "\r")
	}
	return out
}

// configGetPath queries one git path-typed config key using NUL termination
// (--path --null --get), preserving trailing spaces, Unix trailing CRs, and
// native tilde/prefix expansion. ok reports whether the key was configured
// (distinguishing unset from explicitly empty "").
func (r *Repo) configGetPath(ctx context.Context, key string) (val string, ok bool, err error) {
	out, runErr := r.Run(ctx, "config", "--path", "--null", "--get", key)
	if runErr != nil {
		var ee *exec.ExitError
		if errors.As(runErr, &ee) && ee.ExitCode() == 1 {
			return "", false, nil
		}
		return "", false, runErr
	}
	return strings.TrimSuffix(out, "\x00"), true, nil
}

// workTreePath anchors a Git path without cleaning components before the
// filesystem sees them: alias/../file can resolve differently from file.
func (r *Repo) workTreePath(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	if p == "" {
		return r.Top
	}
	return r.Top + string(filepath.Separator) + p
}

// HooksDir returns the directory git runs hooks from. Git resolves
// core.hooksPath from global, local and worktree config; a relative value is
// taken from the work tree root, and a linked worktree keeps its own value.
// Uses NUL-terminated config lookup when core.hooksPath is set so trailing
// spaces and Unix legal trailing CRs survive intact, falling back to
// `git rev-parse --git-path hooks` when unset.
func (r *Repo) HooksDir(ctx context.Context) (string, error) {
	p, set, err := r.configGetPath(ctx, "core.hooksPath")
	if err != nil {
		return "", err
	}
	if set {
		return resolveHooksParent(r.workTreePath(p))
	}
	// rev-parse runs in r.Top and prints a relative --git-path relative to
	// that directory, so joining with r.Top is the work tree root git means.
	out, err := r.Run(ctx, "rev-parse", "--git-path", "hooks")
	if err != nil {
		return "", err
	}
	p = trimGitPathLine(out, runtime.GOOS == "windows")
	if p == "" {
		return "", fmt.Errorf("git rev-parse --git-path hooks returned no path")
	}
	return resolveHooksParent(r.workTreePath(p))
}

// Resolve parent traversal before a caller joins a hook filename. For ordinary
// paths lexical cleaning cannot select a file on the other side of a symlink.
// Leave the final component unresolved so fingerprinting can refuse a link.
func resolveHooksParent(p string) (string, error) {
	if !slices.Contains(strings.Split(filepath.ToSlash(p), "/"), "..") {
		return filepath.Clean(p), nil
	}
	parent, leaf := filepath.Split(strings.TrimRightFunc(p, func(r rune) bool {
		return r == '/' || runtime.GOOS == "windows" && r == '\\'
	}))
	if leaf == "." || leaf == ".." {
		return filepath.EvalSymlinks(p)
	}
	real, err := filepath.EvalSymlinks(parent)
	if err != nil {
		return "", fmt.Errorf("resolve configured hooks directory: %w", err)
	}
	return filepath.Join(real, leaf), nil
}

// DefaultHooksDir returns the repository's default hooks directory, the one
// git uses when core.hooksPath is unset. Git shares this directory between
// the worktrees of one repository.
func (r *Repo) DefaultHooksDir() string {
	return filepath.Join(r.CommonDir, "hooks")
}

// ConfigGet returns a git config value, "" when unset.
func (r *Repo) ConfigGet(ctx context.Context, key string) string {
	out, err := r.Run(ctx, "config", "--get", key)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// ListFiles returns tracked and untracked-but-not-ignored paths under dir
// (relative to dir, slash-separated). Deleted tracked files may be listed; the
// caller checks existence.
func (r *Repo) ListFiles(ctx context.Context, dir string) ([]string, error) {
	out, err := run(ctx, dir, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--deduplicate")
	if err != nil {
		return nil, err
	}
	return splitZ(out), nil
}

// TrackedFiles returns paths tracked in the git index under dir (relative to
// dir, slash-separated). Used by the ignore policy to distinguish Git tracking
// semantics (a tracked file stays tracked despite .gitignore) from RepoWiki
// knowledge exclusions (.rwikiignore, .repowikiignore, .ignore, .rgignore,
// configured ignore_files, config.exclude and security hard limits).
func (r *Repo) TrackedFiles(ctx context.Context, dir string) ([]string, error) {
	out, err := run(ctx, dir, "ls-files", "-z", "--cached")
	if err != nil {
		return nil, err
	}
	return splitZ(out), nil
}

// GlobalExcludesFile returns the configured path, whether it was set, and
// any Git config error. The pathname is not lexically cleaned before opening.
func (r *Repo) GlobalExcludesFile(ctx context.Context) (path string, configured bool, err error) {
	p, set, err := r.configGetPath(ctx, "core.excludesFile")
	if err != nil || !set || p == "" {
		return "", set, err
	}
	return r.workTreePath(p), true, nil
}

// Change is one changed path.
type Change struct {
	// Status is A (added), M (modified), D (deleted), R (renamed), C (copied),
	// T (type change), U (unmerged) or ? (untracked).
	Status  byte   `json:"status"`
	Path    string `json:"path"`
	OldPath string `json:"oldPath,omitempty"`
}

// DiffNames lists paths changed between two commits, with rename detection.
func (r *Repo) DiffNames(ctx context.Context, from, to string) ([]Change, error) {
	out, err := r.Run(ctx, "diff", "--name-status", "-z", "-M", "--no-ext-diff", from, to, "--")
	if err != nil {
		return nil, err
	}
	return parseNameStatus(out), nil
}

// CommitChanges lists the paths one commit changed relative to its first
// parent (all paths for a root commit).
func (r *Repo) CommitChanges(ctx context.Context, sha string) ([]Change, error) {
	// diff-tree prints nothing for a merge commit unless told which parent
	// to compare with, so compare against the first parent explicitly when
	// there is one.
	if _, err := r.Run(ctx, "rev-parse", "--verify", "-q", sha+"^1"); err == nil {
		out, err := r.Run(ctx, "diff-tree", "--no-commit-id", "-r", "-z", "-M", "--name-status", sha+"^1", sha)
		if err != nil {
			return nil, err
		}
		return parseNameStatus(out), nil
	}
	out, err := r.Run(ctx, "diff-tree", "--root", "--no-commit-id", "-r", "-z", "-M", "--name-status", sha)
	if err != nil {
		return nil, err
	}
	return parseNameStatus(out), nil
}

func parseNameStatus(out string) []Change {
	parts := splitZ(out)
	var changes []Change
	for i := 0; i < len(parts); i++ {
		code := parts[i]
		if code == "" {
			continue
		}
		c := Change{Status: code[0]}
		switch c.Status {
		case 'R', 'C':
			if i+2 >= len(parts) {
				return changes
			}
			c.OldPath, c.Path = parts[i+1], parts[i+2]
			i += 2
		default:
			if i+1 >= len(parts) {
				return changes
			}
			c.Path = parts[i+1]
			i++
		}
		changes = append(changes, c)
	}
	return changes
}

// Status lists uncommitted changes in the work tree (staged, unstaged and
// untracked-but-not-ignored).
func (r *Repo) Status(ctx context.Context) ([]Change, error) {
	out, err := r.Run(ctx, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--no-renames")
	if err != nil {
		return nil, err
	}
	return parsePorcelainStatus(out), nil
}

func parsePorcelainStatus(out string) []Change {
	parts := splitZ(out)
	var changes []Change
	for _, p := range parts {
		if len(p) < 4 {
			continue
		}
		x, y := p[0], p[1]
		c := Change{Path: p[3:]}
		switch {
		case x == '?' && y == '?':
			c.Status = '?'
		case x == 'U' || y == 'U' || (x == 'A' && y == 'A') || (x == 'D' && y == 'D'):
			c.Status = 'U'
		case x == 'D' || y == 'D':
			c.Status = 'D'
		case x == 'A':
			c.Status = 'A'
		default:
			c.Status = 'M'
		}
		changes = append(changes, c)
	}
	return changes
}

// ShowFile returns a file's content at a commit.
func (r *Repo) ShowFile(ctx context.Context, commit, path string) ([]byte, error) {
	out, err := r.Run(ctx, "show", commit+":"+path)
	if err != nil {
		return nil, err
	}
	return []byte(out), nil
}

// Diff returns a unified diff from commit to the work tree for paths, capped at
// maxBytes (a truncation marker is appended).
func (r *Repo) Diff(ctx context.Context, commit string, maxBytes int, paths ...string) (string, error) {
	args := []string{"diff", "--no-color", "--no-ext-diff", "-U3", commit, "--"}
	args = append(args, paths...)
	out, err := r.Run(ctx, args...)
	if err != nil {
		return "", err
	}
	if maxBytes > 0 && len(out) > maxBytes {
		out = out[:maxBytes] + "\n[diff truncated]\n"
	}
	return out, nil
}

// CommitSubject returns the first line of a commit message.
func (r *Repo) CommitSubject(ctx context.Context, sha string) string {
	out, err := r.Run(ctx, "log", "-1", "--format=%s", sha)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// RemoteURL returns the URL of the "origin" remote, or "".
func (r *Repo) RemoteURL(ctx context.Context) string {
	return r.ConfigGet(ctx, "remote.origin.url")
}

func splitZ(out string) []string {
	out = strings.TrimRight(out, "\x00")
	if out == "" {
		return nil
	}
	return strings.Split(out, "\x00")
}
