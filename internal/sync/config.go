package sync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/edynasty/RepoWiki/internal/atomicfs"
	"github.com/edynasty/RepoWiki/internal/gitx"
	"github.com/edynasty/RepoWiki/internal/hooks"
	"github.com/edynasty/RepoWiki/internal/project"
)

// Storage / sync modes.
const (
	ModeLocal     = "local"
	ModeInRepo    = "in-repo"
	ModeGitBranch = "git-branch"
)

// Mode 2 target types.
const (
	TargetSameRepoBranch = "same-repo-branch"
	TargetExternalRepo   = "external-repo"
)

// Per-machine synchronization roles.
const (
	RoleReader     = "reader"
	RoleMaintainer = "maintainer"
	RolePublisher  = "publisher"
)

const (
	DefaultWikiBranch = "rwiki-docs"
	DefaultRemote     = "origin"

	localConfigFile    = "sync-local.json"
	excludeBeginMarker = "# >>> rwiki-exclude >>>"
	excludeEndMarker   = "# <<< rwiki-exclude <<<"
)

// LocalConfig stores per-machine sync authorization and behavior in StateDir().
// It is never committed into Git so each team member chooses their own role
// (reader / maintainer / publisher) and explicitly authorizes auto-push.
type LocalConfig struct {
	Role             string `json:"role,omitempty"`
	AutoPull         bool   `json:"autoPull"`
	AutoUpdate       bool   `json:"autoUpdate"`
	AutoEvolve       *bool  `json:"autoEvolve,omitempty"`
	AutoPush         bool   `json:"autoPush"`
	AutoCheckRemote  bool   `json:"autoCheckRemote"`
	AutoCommitInRepo bool   `json:"autoCommitInRepo"`
	ExcludeLocally   *bool  `json:"excludeLocally,omitempty"`
	// Optional local override when .rwiki/config.yaml hasn't been materialized yet
	// (e.g. fresh clone before first pull in git-branch mode).
	ModeOverride         string   `json:"modeOverride,omitempty"`
	TargetTypeOverride   string   `json:"targetTypeOverride,omitempty"`
	RemoteOverride       string   `json:"remoteOverride,omitempty"`
	RemoteURLOverride    string   `json:"remoteUrlOverride,omitempty"`
	BranchOverride       string   `json:"branchOverride,omitempty"`
	SourceBranchOverride string   `json:"sourceBranchOverride,omitempty"`
	HookBranchesOverride []string `json:"hookBranchesOverride,omitempty"`
}

// EffectiveConfig combines team-shared topology (.rwiki/config.yaml) with
// machine-local settings (StateDir()/sync-local.json) and Git defaults.
type EffectiveConfig struct {
	Mode             string   `json:"mode"`
	TargetType       string   `json:"targetType"`
	Remote           string   `json:"remote"`
	RemoteURL        string   `json:"remoteUrl"`
	Branch           string   `json:"branch"`
	SourceBranch     string   `json:"sourceBranch"`
	HookBranches     []string `json:"hookBranches"`
	Role             string   `json:"role"`
	AutoPull         bool     `json:"autoPull"`
	AutoUpdate       bool     `json:"autoUpdate"`
	AutoEvolve       bool     `json:"autoEvolve"`
	AutoPush         bool     `json:"autoPush"`
	AutoCheckRemote  bool     `json:"autoCheckRemote"`
	AutoCommitInRepo bool     `json:"autoCommitInRepo"`
	ExcludeLocally   bool     `json:"excludeLocally"`
}

// MigrationCheck reports safety diagnostics before switching storage modes.
type MigrationCheck struct {
	CurrentMode       string   `json:"currentMode"`
	TargetMode        string   `json:"targetMode"`
	TrackedWikiFiles  []string `json:"trackedWikiFiles,omitempty"`
	DirtyWikiFiles    []string `json:"dirtyWikiFiles,omitempty"`
	SuggestedCommands []string `json:"suggestedCommands,omitempty"`
	Warnings          []string `json:"warnings,omitempty"`
	Safe              bool     `json:"safe"`
}

func loadLocalConfig(stateDir string) LocalConfig {
	var lc LocalConfig
	if strings.TrimSpace(stateDir) == "" {
		return lc
	}
	data, err := os.ReadFile(filepath.Join(stateDir, localConfigFile))
	if err != nil {
		return lc
	}
	_ = json.Unmarshal(data, &lc)
	return lc
}

func saveLocalConfig(stateDir string, lc LocalConfig) error {
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(lc, "", "  ")
	if err != nil {
		return err
	}
	return atomicfs.WriteFile(filepath.Join(stateDir, localConfigFile), append(data, '\n'), 0o600)
}

// LoadEffectiveConfig resolves the effective sync configuration for p.
func LoadEffectiveConfig(ctx context.Context, p *project.Project) EffectiveConfig {
	lc := loadLocalConfig(p.StateDir())
	defaultSrc := "main"
	if p.Git != nil {
		defaultSrc = p.Git.DefaultBranch(ctx)
	}
	cfg := EffectiveConfig{
		Mode:           ModeLocal,
		TargetType:     TargetSameRepoBranch,
		Remote:         DefaultRemote,
		Branch:         DefaultWikiBranch,
		SourceBranch:   defaultSrc,
		Role:           RoleMaintainer,
		AutoEvolve:     true,
		ExcludeLocally: true,
	}

	if p.Config != nil && p.Config.Sync != nil {
		sc := p.Config.Sync
		if isValidMode(sc.Mode) {
			cfg.Mode = sc.Mode
		}
		if isValidTargetType(sc.TargetType) {
			cfg.TargetType = sc.TargetType
		}
		if s := strings.TrimSpace(sc.Remote); s != "" {
			cfg.Remote = s
		}
		if s := strings.TrimSpace(sc.RemoteURL); s != "" {
			cfg.RemoteURL = s
		}
		if s := strings.TrimSpace(sc.Branch); s != "" {
			cfg.Branch = s
		}
		if s := strings.TrimSpace(sc.SourceBranch); s != "" {
			cfg.SourceBranch = s
		}
		if len(sc.HookBranches) > 0 {
			cfg.HookBranches = slices.Clone(sc.HookBranches)
		}
	}

	// Local overrides apply when .rwiki/config.yaml does not specify sync yet
	// (for example on a fresh clone before first pull).
	if cfg.Mode == ModeLocal && isValidMode(lc.ModeOverride) {
		cfg.Mode = lc.ModeOverride
	}
	if isValidTargetType(lc.TargetTypeOverride) && (p.Config == nil || p.Config.Sync == nil) {
		cfg.TargetType = lc.TargetTypeOverride
	}
	if lc.RemoteOverride != "" && (p.Config == nil || p.Config.Sync == nil) {
		cfg.Remote = lc.RemoteOverride
	}
	if lc.RemoteURLOverride != "" && (p.Config == nil || p.Config.Sync == nil) {
		cfg.RemoteURL = lc.RemoteURLOverride
	}
	if lc.BranchOverride != "" && (p.Config == nil || p.Config.Sync == nil) {
		cfg.Branch = lc.BranchOverride
	}
	if lc.SourceBranchOverride != "" && (p.Config == nil || p.Config.Sync == nil) {
		cfg.SourceBranch = lc.SourceBranchOverride
	}

	if isValidRole(lc.Role) {
		cfg.Role = lc.Role
	}
	cfg.AutoPull = lc.AutoPull
	cfg.AutoUpdate = lc.AutoUpdate
	if lc.AutoEvolve != nil {
		cfg.AutoEvolve = *lc.AutoEvolve
	}
	cfg.AutoPush = lc.AutoPush
	cfg.AutoCheckRemote = lc.AutoCheckRemote
	cfg.AutoCommitInRepo = lc.AutoCommitInRepo
	if lc.ExcludeLocally != nil {
		cfg.ExcludeLocally = *lc.ExcludeLocally
	}
	if p.Git != nil {
		if configured := hooks.ConfiguredBranches(ctx, p.Git); len(configured) > 0 {
			cfg.HookBranches = configured
		} else if len(cfg.HookBranches) == 0 && len(lc.HookBranchesOverride) > 0 {
			cfg.HookBranches = slices.Clone(lc.HookBranchesOverride)
		}
	}
	if len(cfg.HookBranches) == 0 && cfg.SourceBranch != "" {
		cfg.HookBranches = []string{cfg.SourceBranch}
	}
	return cfg
}

// SaveEffectiveConfig validates and persists both shared (.rwiki/config.yaml)
// and machine-local (StateDir()/sync-local.json) sync configuration, and
// applies .git/info/exclude and local hook branch settings.
func SaveEffectiveConfig(ctx context.Context, p *project.Project, cfg EffectiveConfig) error {
	cfg = normalizeEffectiveConfig(ctx, p, cfg)
	if err := ValidateConfig(ctx, p, cfg); err != nil {
		return err
	}

	// Persist team-shared topology into .rwiki/config.yaml if project is initialized.
	if p.Initialized {
		if p.Config == nil {
			p.Config = project.DefaultConfig()
		}
		if cfg.Mode == ModeLocal {
			p.Config.Sync = &project.SyncConfig{
				Mode:         ModeLocal,
				SourceBranch: cfg.SourceBranch,
				HookBranches: slices.Clone(cfg.HookBranches),
			}
		} else {
			p.Config.Sync = &project.SyncConfig{
				Mode:         cfg.Mode,
				TargetType:   cfg.TargetType,
				Remote:       cfg.Remote,
				RemoteURL:    cfg.RemoteURL,
				Branch:       cfg.Branch,
				SourceBranch: cfg.SourceBranch,
				HookBranches: slices.Clone(cfg.HookBranches),
			}
		}
		if err := project.SaveConfig(p.ConfigPath(), p.Config); err != nil {
			return err
		}
	}

	excl := cfg.ExcludeLocally
	autoEvolve := cfg.AutoEvolve
	lc := LocalConfig{
		Role:                 cfg.Role,
		AutoPull:             cfg.AutoPull,
		AutoUpdate:           cfg.AutoUpdate,
		AutoEvolve:           &autoEvolve,
		AutoPush:             cfg.AutoPush,
		AutoCheckRemote:      cfg.AutoCheckRemote,
		AutoCommitInRepo:     cfg.AutoCommitInRepo,
		ExcludeLocally:       &excl,
		ModeOverride:         cfg.Mode,
		TargetTypeOverride:   cfg.TargetType,
		RemoteOverride:       cfg.Remote,
		RemoteURLOverride:    cfg.RemoteURL,
		BranchOverride:       cfg.Branch,
		SourceBranchOverride: cfg.SourceBranch,
		HookBranchesOverride: slices.Clone(cfg.HookBranches),
	}
	if err := saveLocalConfig(p.StateDir(), lc); err != nil {
		return err
	}

	if p.Git != nil {
		if err := hooks.SetBranches(ctx, p.Git, cfg.HookBranches); err != nil {
			return err
		}
		excludePath := filepath.Join(p.Git.CommonDir, "info", "exclude")
		if cfg.Mode == ModeGitBranch && cfg.ExcludeLocally {
			pattern := "/" + strings.TrimPrefix(strings.Trim(p.RelRoot(), "/")+"/"+project.DirName+"/", "/")
			if err := upsertExcludeBlock(excludePath, pattern); err != nil {
				return err
			}
		} else {
			if err := removeExcludeBlock(excludePath); err != nil {
				return err
			}
		}
	}
	return nil
}

func normalizeEffectiveConfig(ctx context.Context, p *project.Project, cfg EffectiveConfig) EffectiveConfig {
	cfg.Mode = strings.TrimSpace(cfg.Mode)
	if !isValidMode(cfg.Mode) {
		cfg.Mode = ModeLocal
	}
	cfg.TargetType = strings.TrimSpace(cfg.TargetType)
	if !isValidTargetType(cfg.TargetType) {
		cfg.TargetType = TargetSameRepoBranch
	}
	cfg.Remote = strings.TrimSpace(cfg.Remote)
	if cfg.Remote == "" {
		cfg.Remote = DefaultRemote
	}
	cfg.RemoteURL = strings.TrimSpace(cfg.RemoteURL)
	cfg.Branch = strings.TrimSpace(cfg.Branch)
	if cfg.Branch == "" {
		if cfg.TargetType == TargetExternalRepo {
			cfg.Branch = "main"
		} else {
			cfg.Branch = DefaultWikiBranch
		}
	}
	cfg.SourceBranch = strings.TrimSpace(cfg.SourceBranch)
	if cfg.SourceBranch == "" && p.Git != nil {
		cfg.SourceBranch = p.Git.DefaultBranch(ctx)
	}
	if cfg.SourceBranch == "" {
		cfg.SourceBranch = "main"
	}
	cfg.Role = strings.TrimSpace(cfg.Role)
	if !isValidRole(cfg.Role) {
		cfg.Role = RoleMaintainer
	}
	cfg.HookBranches = hooks.ParseBranches(strings.Join(cfg.HookBranches, ","))
	// Enforce role guardrails: readers cannot auto-update or auto-push.
	if cfg.Role == RoleReader {
		cfg.AutoUpdate = false
		cfg.AutoPush = false
		cfg.AutoCheckRemote = false
		cfg.AutoCommitInRepo = false
	}
	return cfg
}

// ValidateConfig checks configuration fields and target safety guards.
func ValidateConfig(ctx context.Context, p *project.Project, cfg EffectiveConfig) error {
	if !isValidMode(cfg.Mode) {
		return fmt.Errorf("invalid sync mode %q (want local, in-repo, or git-branch)", cfg.Mode)
	}
	if !isValidRole(cfg.Role) {
		return fmt.Errorf("invalid sync role %q (want reader, maintainer, or publisher)", cfg.Role)
	}
	if cfg.Mode == ModeGitBranch {
		return ValidateTarget(ctx, p, cfg)
	}
	return nil
}

// ValidateTarget enforces strict safety guards for git-branch targets:
//   - Never allow pushing to code branches (main/master/dev/develop/release/*/HEAD/current)
//     in same-repo-branch mode.
//   - Reject option injection, control chars, file://, and ext:: in remote URLs.
func ValidateTarget(ctx context.Context, p *project.Project, cfg EffectiveConfig) error {
	if cfg.Mode != ModeGitBranch {
		return nil
	}
	if err := validateBranchName(cfg.Branch); err != nil {
		return err
	}
	switch cfg.TargetType {
	case TargetSameRepoBranch, "":
		if err := validateRemoteName(cfg.Remote); err != nil {
			return err
		}
		lower := strings.ToLower(cfg.Branch)
		if lower == "main" || lower == "master" || lower == "dev" || lower == "develop" || lower == "head" || strings.HasPrefix(lower, "release/") {
			return fmt.Errorf("refusing to use code branch %q as Wiki branch in same-repo mode; use a dedicated branch such as %q", cfg.Branch, DefaultWikiBranch)
		}
		if p != nil && p.Git != nil {
			if cur := p.Git.Branch(ctx); cur != "" && cur == cfg.Branch {
				return fmt.Errorf("refusing to use currently checked-out branch %q as dedicated Wiki branch", cfg.Branch)
			}
			if def := p.Git.DefaultBranch(ctx); def != "" && def == cfg.Branch {
				return fmt.Errorf("refusing to use default code branch %q as dedicated Wiki branch", cfg.Branch)
			}
		}
		return nil
	case TargetExternalRepo:
		return ValidateRemoteURL(cfg.RemoteURL)
	default:
		return fmt.Errorf("invalid target type %q (want same-repo-branch or external-repo)", cfg.TargetType)
	}
}

var (
	validRemoteNameRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
	scpURLRe          = regexp.MustCompile(`^[A-Za-z0-9._-]+@[A-Za-z0-9._-]+:[A-Za-z0-9._/~-]+$`)
)

func validateRemoteName(name string) error {
	if name == "" || strings.HasPrefix(name, "-") || !validRemoteNameRe.MatchString(name) {
		return fmt.Errorf("invalid git remote name %q", name)
	}
	return nil
}

func validateBranchName(branch string) error {
	if branch == "" || strings.HasPrefix(branch, "-") || strings.HasPrefix(branch, "/") || strings.HasSuffix(branch, "/") || strings.HasSuffix(branch, ".lock") {
		return fmt.Errorf("invalid git branch name %q", branch)
	}
	if strings.Contains(branch, "..") || strings.Contains(branch, "@{") || strings.ContainsAny(branch, " \t\r\n~^:?*[\\") {
		return fmt.Errorf("invalid git branch name %q", branch)
	}
	return nil
}

// ValidateRemoteURL validates an external Git repository URL against option
// injection and dangerous schemes (file://, ext::).
func ValidateRemoteURL(raw string) error {
	u := strings.TrimSpace(raw)
	if u == "" {
		return errors.New("external repository URL is required")
	}
	if strings.HasPrefix(u, "-") || strings.ContainsAny(u, "\r\n\x00") {
		return fmt.Errorf("unsafe git remote URL %q", raw)
	}
	lower := strings.ToLower(u)
	if strings.HasPrefix(lower, "ext::") || strings.HasPrefix(lower, "file://") {
		return fmt.Errorf("remote URL scheme is not allowed: %q", raw)
	}
	if scpURLRe.MatchString(u) {
		return nil
	}
	parsed, err := url.Parse(u)
	if err != nil {
		return fmt.Errorf("invalid git remote URL %q: %w", raw, err)
	}
	switch strings.ToLower(parsed.Scheme) {
	case "https", "http", "ssh":
		if parsed.Host == "" {
			return fmt.Errorf("git remote URL missing host: %q", raw)
		}
		return nil
	default:
		return fmt.Errorf("unsupported git remote URL scheme %q (use https://, http://, ssh://, or git@host:path)", parsed.Scheme)
	}
}

// CheckMigration inspects safety considerations before switching storage mode.
// It never deletes or untracks files automatically.
func CheckMigration(ctx context.Context, p *project.Project, targetMode string) (*MigrationCheck, error) {
	cur := LoadEffectiveConfig(ctx, p)
	mc := &MigrationCheck{
		CurrentMode: cur.Mode,
		TargetMode:  targetMode,
		Safe:        true,
	}
	if p.Git == nil {
		mc.Warnings = append(mc.Warnings, "当前目录不是 Git 仓库，仅支持本地模式。")
		mc.Safe = targetMode == ModeLocal
		return mc, nil
	}
	if tracked, err := p.Git.TrackedFiles(ctx, p.Root); err == nil {
		for _, f := range tracked {
			nf := filepath.ToSlash(f)
			if strings.HasPrefix(nf, ".rwiki/") {
				mc.TrackedWikiFiles = append(mc.TrackedWikiFiles, nf)
			}
		}
	}
	if changes, err := p.Git.Status(ctx); err == nil {
		for _, ch := range changes {
			nf := filepath.ToSlash(ch.Path)
			if strings.HasPrefix(nf, ".rwiki/") || strings.Contains(nf, "/.rwiki/") {
				mc.DirtyWikiFiles = append(mc.DirtyWikiFiles, nf)
			}
		}
	}
	if targetMode == ModeGitBranch && len(mc.TrackedWikiFiles) > 0 {
		mc.Warnings = append(mc.Warnings,
			fmt.Sprintf("当前代码分支已跟踪 %d 个 .rwiki 文件。切换为独立分支模式后，建议先推送一份到目标 Wiki 分支并验证，再按需在代码分支执行取消跟踪（不会删除本地文件）。", len(mc.TrackedWikiFiles)),
		)
		mc.SuggestedCommands = append(mc.SuggestedCommands,
			"rwiki sync push",
			"git rm -r --cached .rwiki && git commit -m \"chore(wiki): untrack .rwiki after migrating to dedicated wiki branch\"",
		)
	}
	if len(mc.DirtyWikiFiles) > 0 {
		mc.Warnings = append(mc.Warnings,
			fmt.Sprintf("本地存在 %d 个未提交的 Wiki 修改，切换模式前建议先完成推送或备份。", len(mc.DirtyWikiFiles)),
		)
	}
	return mc, nil
}

func resolveRemoteURL(ctx context.Context, repo *gitx.Repo, cfg EffectiveConfig) (string, error) {
	if cfg.TargetType == TargetExternalRepo {
		if err := ValidateRemoteURL(cfg.RemoteURL); err != nil {
			return "", err
		}
		return cfg.RemoteURL, nil
	}
	if repo == nil {
		return "", gitx.ErrNotRepository
	}
	u := repo.RemoteURLByName(ctx, cfg.Remote)
	if u == "" {
		return "", fmt.Errorf("git remote %q is not configured", cfg.Remote)
	}
	return u, nil
}

func upsertExcludeBlock(excludePath, pattern string) error {
	if err := os.MkdirAll(filepath.Dir(excludePath), 0o755); err != nil {
		return err
	}
	data, err := os.ReadFile(excludePath)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	block := excludeBeginMarker + "\n" + pattern + "\n" + excludeEndMarker + "\n"
	content := string(data)
	if i := strings.Index(content, excludeBeginMarker); i >= 0 {
		if j := strings.Index(content[i:], excludeEndMarker); j >= 0 {
			end := i + j + len(excludeEndMarker)
			if end < len(content) && content[end] == '\n' {
				end++
			}
			content = content[:i] + block + content[end:]
			return atomicfs.WriteFile(excludePath, []byte(content), 0o644)
		}
	}
	if len(content) > 0 && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	content += block
	return atomicfs.WriteFile(excludePath, []byte(content), 0o644)
}

func removeExcludeBlock(excludePath string) error {
	data, err := os.ReadFile(excludePath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	content := string(data)
	i := strings.Index(content, excludeBeginMarker)
	if i < 0 {
		return nil
	}
	j := strings.Index(content[i:], excludeEndMarker)
	if j < 0 {
		return nil
	}
	end := i + j + len(excludeEndMarker)
	if end < len(content) && content[end] == '\n' {
		end++
	}
	rest := content[:i] + content[end:]
	return atomicfs.WriteFile(excludePath, []byte(rest), 0o644)
}

func isValidMode(m string) bool {
	return m == ModeLocal || m == ModeInRepo || m == ModeGitBranch
}

func isValidTargetType(t string) bool {
	return t == TargetSameRepoBranch || t == TargetExternalRepo
}

func isValidRole(r string) bool {
	return r == RoleReader || r == RoleMaintainer || r == RolePublisher
}

func isManagedMarkdownBytes(data []byte) bool {
	text := string(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
	if !strings.HasPrefix(text, "---\n") {
		return false
	}
	header := text[4:]
	if end := strings.Index(header, "\n---"); end >= 0 {
		header = header[:end]
	} else if len(header) > 16384 {
		header = header[:16384]
	}
	for _, line := range strings.Split(header, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "managed:") {
			val := strings.Trim(strings.TrimSpace(strings.TrimPrefix(trimmed, "managed:")), `"'`)
			return strings.EqualFold(val, "true")
		}
	}
	return false
}

func targetKeyOf(remoteURL, branch string) string {
	return strings.TrimSpace(remoteURL) + "::" + strings.TrimSpace(branch)
}

func cleanRelSlash(p string) (string, error) {
	c := path.Clean("/" + filepath.ToSlash(p))
	c = strings.TrimPrefix(c, "/")
	if c == "" || c == "." || strings.HasPrefix(c, "..") {
		return "", fmt.Errorf("invalid relative path %q", p)
	}
	return c, nil
}
