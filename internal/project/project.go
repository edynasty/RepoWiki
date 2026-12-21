// Package project locates a project, its RepoWiki directories and its
// configuration. A project is a directory whose knowledge lives in
// <root>/.rwiki/knowledge; derived state (index, caches, run records) lives
// in the per-user RepoWiki home, keyed by the work tree path.
package project

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/gitx"
)

// DirName is the per-project directory.
const DirName = ".rwiki"

// ErrNotInitialized reports a project without .rwiki/config.yaml.
var ErrNotInitialized = errors.New("project is not initialised (run: rwiki init)")

// Project is a discovered project.
type Project struct {
	// Root is the absolute project root.
	Root string
	// Git is the enclosing work tree, nil for a non-git project.
	Git *gitx.Repo
	// Config is the project configuration (defaults when not initialised).
	Config *Config
	// Initialized is true when .rwiki/config.yaml exists.
	Initialized bool
	// Home is the RepoWiki home (per-user state).
	Home string
	// StateDirOverride, when set, pins StateDir() to a canonical project's
	// state directory (used when running against an isolated git worktree).
	StateDirOverride string
	// StoreDirOverride, when set, pins StoreDir() to a canonical project's
	// .rwiki directory so knowledge reads and publishes target the real repo.
	StoreDirOverride string
	// CacheKeyRoot, when set, provides the stable project root identity for
	// prompt cache keys when Root points to a temporary detached worktree.
	CacheKeyRoot string
	// BranchOverride, when set, provides the logical branch name for detached
	// worktrees where git symbolic-ref HEAD is empty.
	BranchOverride string
}

// Dir returns <root>/.rwiki.
func (p *Project) Dir() string { return filepath.Join(p.Root, DirName) }

// StoreDir returns the .rwiki directory that holds knowledge entries for this
// project (usually Dir(), or StoreDirOverride when running from a detached
// worktree).
func (p *Project) StoreDir() string {
	if p.StoreDirOverride != "" {
		return p.StoreDirOverride
	}
	return p.Dir()
}

// PromptCacheRoot returns the canonical project root path used to derive
// prompt cache keys.
func (p *Project) PromptCacheRoot() string {
	if p.CacheKeyRoot != "" {
		return p.CacheKeyRoot
	}
	return p.Root
}

// EffectiveBranch returns the branch name for display/metadata, honoring
// BranchOverride for detached worktrees.
func (p *Project) EffectiveBranch(ctx context.Context) string {
	if p.BranchOverride != "" {
		return p.BranchOverride
	}
	if p.Git != nil {
		return p.Git.Branch(ctx)
	}
	return ""
}

// KnowledgeDir returns the directory holding entry files.
func (p *Project) KnowledgeDir() string { return filepath.Join(p.Dir(), "knowledge") }

// ConfigPath returns the project configuration file.
func (p *Project) ConfigPath() string { return filepath.Join(p.Dir(), "config.yaml") }

// Name is the configured name or the root directory's base name.
func (p *Project) Name() string {
	if p.Config != nil && p.Config.Name != "" {
		return p.Config.Name
	}
	return filepath.Base(p.Root)
}

// StateDir is the per-work-tree state directory inside the home. It is keyed
// by the absolute root path: a moved checkout gets a fresh (rebuildable)
// state, never another checkout's.
func (p *Project) StateDir() string {
	if p.StateDirOverride != "" {
		return p.StateDirOverride
	}
	sum := sha256.Sum256([]byte(p.Root))
	return filepath.Join(p.Home, "worktrees", sanitize(filepath.Base(p.Root))+"-"+hex.EncodeToString(sum[:6]))
}

// PreviewDir returns the isolated local incremental preview directory for branch
// under stateDir (never inside the repository working tree).
func PreviewDir(stateDir, branch string) string {
	b := strings.TrimSpace(branch)
	if stateDir == "" || b == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(b))
	slug := sanitize(strings.ReplaceAll(b, "/", "-"))
	if len(slug) > 32 {
		slug = slug[:32]
	}
	return filepath.Join(stateDir, "previews", slug+"-"+hex.EncodeToString(sum[:4]))
}

// PreviewKnowledgeDir returns the knowledge subdirectory for branch previews.
func PreviewKnowledgeDir(stateDir, branch string) string {
	d := PreviewDir(stateDir, branch)
	if d == "" {
		return ""
	}
	return filepath.Join(d, "knowledge")
}

// RelRoot is the project root relative to the git top ("" when they match
// or there is no git).
func (p *Project) RelRoot() string {
	if p.Git == nil {
		return ""
	}
	rel, err := filepath.Rel(p.Git.Top, p.Root)
	if err != nil || rel == "." {
		return ""
	}
	return filepath.ToSlash(rel)
}

// Policy returns the read policy for the project's files, loaded with the
// Universal Ignore Policy Engine (Git global/local excludes, .gitignore,
// .ignore, .rgignore, .repowikiignore, .rwikiignore, configured ignore_files,
// and config exclude/include).
func (p *Project) Policy() *fsx.Policy {
	base := &fsx.Policy{
		Exclude:     p.Config.Exclude,
		Include:     p.Config.Include,
		IgnoreFiles: p.Config.IgnoreFiles,
	}
	opts := fsx.IgnoreOptions{
		ProjectRoot: p.Root,
		IgnoreFiles: p.Config.IgnoreFiles,
	}
	if p.Git != nil {
		ctx := context.Background()
		opts.GitTop = p.Git.Top
		opts.GitCommonDir = p.Git.CommonDir
		opts.GitGlobalIgnore, opts.GitGlobalConfigError = resolveGitGlobalIgnore(ctx, p.Git)
		if tracked, err := p.Git.TrackedFiles(ctx, p.Root); err == nil {
			opts.TrackedFiles = tracked
		}
	} else {
		// Git setup itself can fail on an invalid path value; Find returns no
		// work tree in that case. A path lookup still distinguishes that error
		// from an ordinary non-Git directory before choosing a default source.
		if gitx.Available() {
			_, _, err := (&gitx.Repo{Top: p.Root}).GlobalExcludesFile(context.Background())
			opts.GitGlobalConfigError = err != nil
		}
		if !opts.GitGlobalConfigError {
			opts.GitGlobalIgnore, _ = resolveGitGlobalIgnore(context.Background(), nil)
		}
	}
	return base.LoadIgnore(opts)
}

func resolveGitGlobalIgnore(ctx context.Context, g *gitx.Repo) (string, bool) {
	if g != nil {
		p, configured, err := g.GlobalExcludesFile(ctx)
		if err != nil {
			return "", true // report a sanitized refusal, never fall back on failure
		}
		if configured {
			return p, false
		}
	}
	// Honor test isolation (GIT_CONFIG_GLOBAL=/dev/null).
	if os.Getenv("GIT_CONFIG_GLOBAL") == os.DevNull {
		return "", false
	}
	// Git selects one base directory, not the first existing ignore file.
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" && filepath.IsAbs(xdg) {
		return filepath.Join(xdg, "git", "ignore"), false
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".config", "git", "ignore"), false
	}
	return "", false
}

// OpenRoot opens the confined, policy-checked view of the project files.
// Listing walks through the unified ignore engine directly (rather than
// delegating to git ls-files --exclude-standard) so .rwikiignore/.repowikiignore/
// .ignore/.rgignore negations and Git tracked semantics apply identically across
// discovery, reads, citations and verification.
func (p *Project) OpenRoot() (*fsx.Root, error) {
	return fsx.Open(p.Root, p.Policy(), nil)
}

// Discover finds the project containing dir. The nearest ancestor with
// .rwiki/config.yaml wins (so a monorepo can hold several projects) as long
// as it is inside the git work tree; otherwise the work tree top is the root;
// outside git, dir itself is the (uninitialised) root.
func Discover(ctx context.Context, dir string) (*Project, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		abs = filepath.Dir(abs)
	}
	home, err := Home()
	if err != nil {
		return nil, err
	}
	p := &Project{Home: home}
	repo, gerr := gitx.Find(ctx, abs)
	if gerr == nil {
		p.Git = repo
		if top, err := filepath.EvalSymlinks(repo.Top); err == nil {
			repo.Top = top
		}
	}
	stop := ""
	if p.Git != nil {
		stop = p.Git.Top
	}
	for d := abs; ; d = filepath.Dir(d) {
		found, err := hasProjectConfig(d)
		if err != nil {
			return nil, err
		}
		if found {
			p.Root = d
			p.Initialized = true
			break
		}
		if d == stop || filepath.Dir(d) == d {
			break
		}
	}
	if p.Root == "" {
		if p.Git != nil {
			p.Root = p.Git.Top
		} else {
			p.Root = abs
		}
	}
	if p.Git != nil && !within(p.Git.Top, p.Root) {
		p.Git = nil
	}
	cfg, err := LoadConfig(p.ConfigPath())
	if err != nil {
		return nil, err
	}
	p.Config = cfg
	return p, nil
}

// Require returns ErrNotInitialized for an uninitialised project.
func (p *Project) Require() error {
	if !p.Initialized {
		return ErrNotInitialized
	}
	return nil
}

// Home returns the RepoWiki state home: $RWIKI_HOME, else $XDG_STATE_HOME/rwiki,
// else ~/.local/state/rwiki (%LocalAppData%\rwiki on Windows).
func Home() (string, error) {
	if h := os.Getenv("RWIKI_HOME"); h != "" {
		return filepath.Abs(h)
	}
	if runtime.GOOS == "windows" {
		if d := os.Getenv("LocalAppData"); d != "" {
			return filepath.Join(d, "rwiki"), nil
		}
	}
	if x := os.Getenv("XDG_STATE_HOME"); x != "" && filepath.IsAbs(x) {
		return filepath.Join(x, "rwiki"), nil
	}
	u, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot locate the home directory (set RWIKI_HOME): %w", err)
	}
	return filepath.Join(u, ".local", "state", "rwiki"), nil
}

// checkDirs refuses a .rwiki or knowledge directory that is a symbolic
// link or not a directory, before anything is created below it.
func (p *Project) checkDirs() error {
	for _, d := range []string{p.Dir(), p.KnowledgeDir()} {
		info, err := os.Lstat(d)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("%s is not a directory (symbolic links are refused)", d)
		}
	}
	return nil
}

func within(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func sanitize(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "project"
	}
	return b.String()
}
