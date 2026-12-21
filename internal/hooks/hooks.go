// Package hooks installs, inspects and removes RepoWiki's git hook blocks
// and keeps the per-work-tree event journal the hooks write.
//
// Hooks are triggers, not the source of truth: knowledge freshness is
// computed from file contents at query time, so a hook that never ran (or a
// change made without git) is still detected. A hook only records that
// something happened and, in auto mode, starts a detached bounded update.
package hooks

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"github.com/edynasty/RepoWiki/internal/atomicfs"
	"github.com/edynasty/RepoWiki/internal/gitx"
)

// Events are the git hooks RepoWiki installs. All run after the operation
// completed and cannot abort it.
var Events = []string{"post-commit", "post-merge", "post-checkout", "post-rewrite"}

// Modes.
const (
	// ModeLazy records events; knowledge is updated when someone asks.
	ModeLazy = "lazy"
	// ModeAuto also starts a detached 'rwiki update' after a short delay.
	ModeAuto = "auto"
)

const (
	beginMarker = "# >>> rwiki >>>"
	endMarker   = "# <<< rwiki <<<"
)

// ErrForeignHook reports a hook file RepoWiki cannot safely extend.
var ErrForeignHook = errors.New("existing hook is not a shell script")

// ErrSharedHooksDir reports a hooks directory inside the work tree (shared
// through version control or owned by a hook manager).
var ErrSharedHooksDir = errors.New("the hooks directory is inside the work tree")

// ErrAutoSharedHooksDir reports auto mode requested for a hooks directory
// other than the repository's own (<common git dir>/hooks). Such a directory
// is shared with other repositories, and auto mode spends model quota.
var ErrAutoSharedHooksDir = errors.New("auto mode is allowed only in the repository's own hooks directory")

// AutoUpdateKey is the local git configuration key that authorises auto
// mode. It is repository-local state (never committed), and it is the only
// authority the runtime hook honours: the --mode argument in a hook file is
// repository content and cannot switch auto updates on. Install and
// Uninstall maintain it; 'hooks status' reports the effective mode.
const AutoUpdateKey = "rwiki.autoupdate"

// BranchesKey is the local git configuration key storing a comma-separated
// allowlist of branch names or glob patterns (e.g. "main,master,release/*").
// Empty / unset means all branches are allowed.
const BranchesKey = "rwiki.hooks.branches"

// Hook is the state of one hook file.
type Hook struct {
	Event string `json:"event"`
	Path  string `json:"path"`
	// Installed is true when the file carries a RepoWiki block.
	Installed bool   `json:"installed"`
	Mode      string `json:"mode,omitempty"`
	// Projects are the project roots (relative to the work tree top) the
	// block records events for.
	Projects []string `json:"projects,omitempty"`
	// Other is true when the file has content besides RepoWiki's block.
	Other bool `json:"otherContent,omitempty"`
	// Executable is false when git would not run the file.
	Executable bool `json:"executable"`
}

// State is the hook installation of a repository.
type State struct {
	Dir string `json:"dir"`
	// InWorkTree is true when core.hooksPath points inside the work tree.
	InWorkTree bool `json:"inWorkTree,omitempty"`
	// Branches is the configured local branch allowlist (empty = all branches).
	Branches []string `json:"branches,omitempty"`
	Hooks    []Hook   `json:"hooks"`
}

// Mode returns the common mode of installed hooks: "" when none is
// installed, "mixed" when they disagree.
func (s *State) Mode() string {
	mode := ""
	for _, h := range s.Hooks {
		if !h.Installed {
			continue
		}
		if mode != "" && mode != h.Mode {
			return "mixed"
		}
		mode = h.Mode
	}
	return mode
}

// Complete reports whether every event's hook is installed and executable.
func (s *State) Complete() bool {
	for _, h := range s.Hooks {
		if !h.Installed || !h.Executable {
			return false
		}
	}
	return len(s.Hooks) > 0
}

// Covers reports whether the installed hooks record events for project rel.
func (s *State) Covers(rel string) bool {
	for _, h := range s.Hooks {
		if h.Installed && slices.Contains(h.Projects, rel) {
			return true
		}
	}
	return false
}

// Inspect reads the hook files of repo.
func Inspect(ctx context.Context, repo *gitx.Repo) (*State, error) {
	dir, err := repo.HooksDir(ctx)
	if err != nil {
		return nil, err
	}
	st := &State{
		Dir:        dir,
		InWorkTree: within(repo.Top, dir) && !within(repo.GitDir, dir) && !within(repo.CommonDir, dir),
		Branches:   ConfiguredBranches(ctx, repo),
	}
	autoOn := AutoUpdateConfigured(ctx, repo)
	for _, ev := range Events {
		h := Hook{Event: ev, Path: filepath.Join(dir, ev)}
		data, err := os.ReadFile(h.Path)
		if err == nil {
			h.Executable = isExecutable(h.Path)
			if blk, rest, ok := cutBlock(string(data)); ok {
				h.Installed = true
				h.Mode, h.Projects = parseBlock(blk)
				// The block's mode is only what Install recorded. The local
				// git config decides whether auto updates actually run, so
				// report that instead of a stale committed-in-a-shared-file
				// mode.
				if h.Mode == ModeAuto && !autoOn {
					h.Mode = ModeLazy
				}
				h.Other = hasContent(rest)
			} else {
				h.Other = hasContent(string(data))
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		st.Hooks = append(st.Hooks, h)
	}
	return st, nil
}

// AutoUpdateConfigured reports whether the repository's local git config
// authorises auto mode. Only the local scope counts: local config is never
// committed, so repository content cannot turn auto updates on, and a
// user-wide setting cannot silently enable them in every repository.
func AutoUpdateConfigured(ctx context.Context, repo *gitx.Repo) bool {
	return localConfig(ctx, repo, AutoUpdateKey) == ModeAuto
}

func localConfig(ctx context.Context, repo *gitx.Repo, key string) string {
	out, err := repo.Run(ctx, "config", "--local", "--get", key)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// SetAutoUpdate records the authoritative auto mode in the repository's
// local git config. Unset is idempotent.
func SetAutoUpdate(ctx context.Context, repo *gitx.Repo, on bool) error {
	if !on {
		if localConfig(ctx, repo, AutoUpdateKey) == "" {
			return nil
		}
		_, err := repo.Run(ctx, "config", "--local", "--unset", AutoUpdateKey)
		return err
	}
	_, err := repo.Run(ctx, "config", "--local", AutoUpdateKey, ModeAuto)
	return err
}

// ParseBranches splits and cleans a comma-separated branch pattern list.
func ParseBranches(raw string) []string {
	var out []string
	seen := map[string]bool{}
	for _, part := range strings.Split(raw, ",") {
		p := strings.TrimSpace(part)
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out
}

// ConfiguredBranches returns the repository-local hook branch allowlist.
// An empty slice means hooks apply to all branches.
func ConfiguredBranches(ctx context.Context, repo *gitx.Repo) []string {
	if repo == nil {
		return nil
	}
	return ParseBranches(localConfig(ctx, repo, BranchesKey))
}

// SetBranches writes or clears the repository-local hook branch allowlist.
func SetBranches(ctx context.Context, repo *gitx.Repo, branches []string) error {
	clean := ParseBranches(strings.Join(branches, ","))
	if len(clean) == 0 {
		if localConfig(ctx, repo, BranchesKey) == "" {
			return nil
		}
		_, err := repo.Run(ctx, "config", "--local", "--unset", BranchesKey)
		return err
	}
	_, err := repo.Run(ctx, "config", "--local", BranchesKey, strings.Join(clean, ","))
	return err
}

// MatchBranch reports whether branch satisfies patterns. An empty pattern list
// matches every branch (including detached HEAD). Detached HEAD ("") matches
// a non-empty list only if "HEAD" is explicitly included.
func MatchBranch(branch string, patterns []string) bool {
	if len(patterns) == 0 {
		return true
	}
	b := strings.TrimSpace(branch)
	for _, pat := range patterns {
		pat = strings.TrimSpace(pat)
		if pat == "" {
			continue
		}
		if b == "" {
			if pat == "HEAD" {
				return true
			}
			continue
		}
		if pat == b {
			return true
		}
		if ok, err := path.Match(pat, b); err == nil && ok {
			return true
		}
	}
	return false
}

// ownHooksDir is the repository's own hooks directory (the common git
// directory's hooks), resolved for comparison.
func ownHooksDir(repo *gitx.Repo) string {
	p := filepath.Join(repo.CommonDir, "hooks")
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return filepath.Clean(p)
}

func samePath(a, b string) bool {
	if r, err := filepath.EvalSymlinks(a); err == nil {
		a = r
	}
	if r, err := filepath.EvalSymlinks(b); err == nil {
		b = r
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// InstallOptions controls Install.
type InstallOptions struct {
	Mode string
	// Project is the project root relative to the work tree top ("." for
	// the top). It is added to the projects an existing block covers.
	Project string
	// Binary is the rwiki executable the hook runs; the hook falls back
	// to 'rwiki' on PATH when it is gone.
	Binary string
	// Force installs into a hooks directory inside the work tree.
	Force bool
	// Branches sets the repository-local branch allowlist when SetBranches is true.
	Branches    []string
	SetBranches bool
}

// Install adds or refreshes RepoWiki's block in every event's hook. Other
// content is preserved; the block goes right after the interpreter line so
// an 'exit' or 'exec' later in the file cannot skip it.
func Install(ctx context.Context, repo *gitx.Repo, o InstallOptions) (*State, error) {
	if o.Mode != ModeLazy && o.Mode != ModeAuto {
		return nil, fmt.Errorf("unknown hook mode %q (want lazy or auto)", o.Mode)
	}
	st, err := Inspect(ctx, repo)
	if err != nil {
		return nil, err
	}
	if st.InWorkTree {
		if !o.Force {
			return nil, fmt.Errorf("%w (%s, from core.hooksPath): it is shared through version control or managed by a hook tool", ErrSharedHooksDir, st.Dir)
		}
	}
	if o.Mode == ModeAuto && !samePath(st.Dir, ownHooksDir(repo)) {
		// Auto mode is per repository: a hooks directory shared through
		// core.hooksPath (global dotfiles hooks, another repository's hooks)
		// runs for other repositories too, and a committed hook file must
		// never make someone else spend model quota.
		return nil, fmt.Errorf("%w: %s, not %s; a shared hook directory runs in other repositories", ErrAutoSharedHooksDir, st.Dir, ownHooksDir(repo))
	}
	// Check every file before changing any, so a refusal leaves no partial
	// installation.
	for _, h := range st.Hooks {
		if data, err := os.ReadFile(h.Path); err == nil && !h.Installed && hasContent(string(data)) && !isShellScript(string(data)) {
			return nil, fmt.Errorf("%w: %s; add this line to it yourself:\n  rwiki hook %s --mode %s --project %s \"$@\" </dev/null >/dev/null 2>&1 || true", ErrForeignHook, h.Path, h.Event, o.Mode, o.Project)
		}
	}
	if err := os.MkdirAll(st.Dir, 0o755); err != nil {
		return nil, err
	}
	for _, h := range st.Hooks {
		projects := []string{o.Project}
		for _, p := range h.Projects {
			if !slices.Contains(projects, p) {
				projects = append(projects, p)
			}
		}
		slices.Sort(projects)
		block := renderBlock(h.Event, o.Mode, o.Binary, projects)
		data, err := os.ReadFile(h.Path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		content := string(data)
		if _, _, ok := cutBlock(content); ok {
			content = replaceBlock(content, block)
		} else if isShellScript(content) {
			// Insert right after the interpreter line, keeping every other
			// byte (including user comments) as it was.
			first, rest, _ := strings.Cut(content, "\n")
			content = first + "\n" + block + rest
		} else if strings.TrimSpace(content) == "" {
			content = "#!/bin/sh\n" + block
		} else {
			// Comment-only content (a shebang and comments, no commands):
			// preserve it byte for byte and add a shell interpreter line
			// ahead of it, so git can run the block and the user's text
			// survives install and uninstall.
			content = "#!/bin/sh\n" + content
			if !strings.HasSuffix(content, "\n") {
				content += "\n"
			}
			content += block
		}
		if err := atomicfs.WriteFile(h.Path, []byte(content), 0o755); err != nil {
			return nil, err
		}
		// atomicfs honours the mode for new files; make an existing file
		// executable as well.
		if err := os.Chmod(h.Path, 0o755); err != nil {
			return nil, err
		}
	}
	if err := SetAutoUpdate(ctx, repo, o.Mode == ModeAuto); err != nil {
		return nil, fmt.Errorf("recording the auto update mode in local git config: %w", err)
	}
	if o.SetBranches {
		if err := SetBranches(ctx, repo, o.Branches); err != nil {
			return nil, fmt.Errorf("recording hook branch filter in local git config: %w", err)
		}
	}
	return Inspect(ctx, repo)
}

// Uninstall removes RepoWiki's block from every hook. A file left with
// nothing but shell interpreter lines is deleted; any user text, including
// comments, is kept as it was.
func Uninstall(ctx context.Context, repo *gitx.Repo) (*State, error) {
	st, err := Inspect(ctx, repo)
	if err != nil {
		return nil, err
	}
	for _, h := range st.Hooks {
		if !h.Installed {
			continue
		}
		data, err := os.ReadFile(h.Path)
		if err != nil {
			return nil, err
		}
		_, rest, _ := cutBlock(string(data))
		if !hasUserText(rest) {
			if err := os.Remove(h.Path); err != nil {
				return nil, err
			}
			continue
		}
		info, err := os.Stat(h.Path)
		if err != nil {
			return nil, err
		}
		if err := atomicfs.WriteFile(h.Path, []byte(rest), info.Mode().Perm()); err != nil {
			return nil, err
		}
	}
	if err := SetAutoUpdate(ctx, repo, false); err != nil {
		return nil, fmt.Errorf("clearing the auto update mode in local git config: %w", err)
	}
	return Inspect(ctx, repo)
}

// renderBlock is the shell snippet. It must work under 'set -e', never read
// the hook's stdin (another part of the file may need it), never print and
// never fail.
func renderBlock(event, mode, binary string, projects []string) string {
	var args strings.Builder
	for _, p := range projects {
		args.WriteString(" --project " + shQuote(p))
	}
	return beginMarker + "\n" +
		"# Added by 'rwiki hooks install'; 'rwiki hooks uninstall' removes it.\n" +
		"# Records the change for RepoWiki and returns at once; it never blocks git.\n" +
		"if [ -z \"${RWIKI_HOOK_ACTIVE:-}\" ]; then\n" +
		"  rw=" + shQuote(filepath.ToSlash(binary)) + "\n" +
		"  [ -x \"$rw\" ] || rw=$(command -v rwiki 2>/dev/null) || rw=\n" +
		"  if [ -n \"$rw\" ]; then RWIKI_HOOK_ACTIVE=1 \"$rw\" hook " + event + " --mode " + mode + args.String() + " -- \"$@\" </dev/null >/dev/null 2>&1 || :; fi\n" +
		"fi\n" +
		endMarker + "\n"
}

var (
	modeRe    = regexp.MustCompile(`--mode (\w+)`)
	projectRe = regexp.MustCompile(`--project '((?:[^']|'\\'')*)'`)
)

func parseBlock(block string) (mode string, projects []string) {
	if m := modeRe.FindStringSubmatch(block); m != nil {
		mode = m[1]
	}
	for _, m := range projectRe.FindAllStringSubmatch(block, -1) {
		projects = append(projects, strings.ReplaceAll(m[1], `'\''`, `'`))
	}
	return mode, projects
}

// cutBlock splits content into RepoWiki's block and everything else.
func cutBlock(content string) (block, rest string, ok bool) {
	i := strings.Index(content, beginMarker)
	if i < 0 {
		return "", content, false
	}
	j := strings.Index(content[i:], endMarker)
	if j < 0 {
		return "", content, false
	}
	end := i + j + len(endMarker)
	if end < len(content) && content[end] == '\n' {
		end++
	}
	return content[i:end], content[:i] + content[end:], true
}

func replaceBlock(content, block string) string {
	i := strings.Index(content, beginMarker)
	_, rest, _ := cutBlock(content)
	return rest[:i] + block + rest[i:]
}

// hasContent reports whether a hook has anything besides an interpreter
// line, blank lines and comments.
func hasContent(s string) bool {
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, "#") {
			return true
		}
	}
	return false
}

// hasUserText reports whether s holds something the user wrote: any line
// that is not blank and not a shell interpreter line, comments included.
// Uninstall keeps such a file; only a file holding nothing but interpreter
// lines (the shape Install creates when the hook did not exist) is deleted.
func hasUserText(s string) bool {
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || shellRe.MatchString(l) {
			continue
		}
		return true
	}
	return false
}

var shellRe = regexp.MustCompile(`^#!\s*(\S*/)?(env\s+(-\S+\s+)*)?(sh|bash|dash|zsh|ksh|ash)\b`)

func isShellScript(s string) bool {
	first, _, _ := strings.Cut(s, "\n")
	return shellRe.MatchString(strings.TrimSpace(first))
}

func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func within(dir, p string) bool {
	rel, err := filepath.Rel(dir, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// Binary returns the path the hooks should run: the rwiki found on PATH
// when it is this executable (a stable path that survives package-manager
// upgrades), else this executable.
func Binary() string {
	self, err := os.Executable()
	if err != nil {
		return "rwiki"
	}
	if onPath, err := exec.LookPath("rwiki"); err == nil {
		if a, err1 := os.Stat(onPath); err1 == nil {
			if b, err2 := os.Stat(self); err2 == nil && os.SameFile(a, b) {
				if abs, err := filepath.Abs(onPath); err == nil {
					return abs
				}
			}
		}
	}
	return self
}

// isExecutable reports whether git would run the file. Git for Windows
// runs hook files regardless of permission bits.
func isExecutable(p string) bool {
	if runtime.GOOS == "windows" {
		return true
	}
	info, err := os.Stat(p)
	return err == nil && info.Mode()&0o111 != 0
}
