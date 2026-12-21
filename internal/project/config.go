package project

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	yaml "go.yaml.in/yaml/v3"

	"github.com/edynasty/RepoWiki/internal/atomicfs"
	"github.com/edynasty/RepoWiki/internal/fsx"
)

// ConfigVersion is the project configuration format version.
const ConfigVersion = 1

// maxConfigBytes bounds a committed project configuration file.
const maxConfigBytes = 1 << 20

// Config is the committed project configuration (.rwiki/config.yaml).
//
// It is repository content and therefore untrusted: it can narrow what
// RepoWiki reads (or opt into additional project ignore files) but can never
// choose a model endpoint, an agent command, an update mode that spends model
// quota, or re-admit secret files. Those live in the user configuration and in
// local git config only.
type Config struct {
	Version int `yaml:"version"`
	// Name overrides the directory name in output.
	Name string `yaml:"name,omitempty"`
	// Language is the natural language generated knowledge is written in
	// (a BCP 47 tag such as "en" or "zh-CN").
	Language string `yaml:"language,omitempty"`
	// Exclude adds path globs RepoWiki must never read or cite.
	Exclude []string `yaml:"exclude,omitempty"`
	// Include re-admits paths under default generated directories or ignore
	// files. It can never override security hard limits (secrets, internal dirs,
	// symlinks, path traversal).
	Include []string `yaml:"include,omitempty"`
	// IgnoreFiles selectively loads additional ecosystem or custom ignore files
	// inside the project (for example .cursorignore, .cursorindexingignore,
	// .aiderignore, .geminiignore, .codeiumignore, .dockerignore, .npmignore,
	// or a confined project-relative file path).
	IgnoreFiles []string `yaml:"ignore_files,omitempty"`
	// Modules overrides automatic module discovery with explicit path globs
	// (one module per glob match directory).
	Modules []string `yaml:"modules,omitempty"`
	// Sync holds team-shared Wiki storage topology (storage mode, target
	// branch/remote, source branch). Per-machine authorization (role, auto-push,
	// auto-update) lives strictly in local state/git config, never here.
	Sync *SyncConfig `yaml:"sync,omitempty"`
}

// SyncConfig holds team-shared Git Wiki synchronization topology stored in
// .rwiki/config.yaml.
type SyncConfig struct {
	// Mode is "local", "in-repo", or "git-branch".
	Mode string `yaml:"mode,omitempty" json:"mode,omitempty"`
	// TargetType is "same-repo-branch" or "external-repo" (for git-branch mode).
	TargetType string `yaml:"target_type,omitempty" json:"targetType,omitempty"`
	// Remote is the Git remote name for same-repo-branch (default "origin").
	Remote string `yaml:"remote,omitempty" json:"remote,omitempty"`
	// RemoteURL is the external Git repository URL for external-repo mode.
	RemoteURL string `yaml:"remote_url,omitempty" json:"remoteUrl,omitempty"`
	// Branch is the dedicated Wiki branch name (default "rwiki-docs").
	Branch string `yaml:"branch,omitempty" json:"branch,omitempty"`
	// SourceBranch is the primary code branch the Wiki tracks (default "main").
	SourceBranch string `yaml:"source_branch,omitempty" json:"sourceBranch,omitempty"`
	// HookBranches lists recommended branch patterns for auto-updates.
	HookBranches []string `yaml:"hook_branches,omitempty" json:"hookBranches,omitempty"`
}

// SyncEnabled reports whether this project has shared Git sync configured.
func (c *Config) SyncEnabled() bool {
	if c == nil || c.Sync == nil {
		return false
	}
	return c.Sync.Mode == "in-repo" || c.Sync.Mode == "git-branch"
}

// DefaultConfig is used for an uninitialised project.
func DefaultConfig() *Config {
	return &Config{Version: ConfigVersion, Language: "en"}
}

// hasProjectConfig reports whether d contains a real .rwiki directory with a
// config.yaml entry. A symlinked or non-directory .rwiki is rejected rather
// than followed or silently skipped.
func hasProjectConfig(d string) (bool, error) {
	root, exists, err := fsx.OpenRealDir(filepath.Join(d, DirName))
	if err != nil || !exists {
		return false, err
	}
	defer root.Close()
	info, err := root.Lstat("config.yaml")
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return !info.IsDir(), nil
}

// sanitizeConfigYAMLError keeps line numbers and ordinary unknown field names
// while discarding raw scalar values from untrusted YAML parse failures.
func sanitizeConfigYAMLError(path string, err error) error {
	var details []string
	var te *yaml.TypeError
	if errors.As(err, &te) {
		for _, detail := range te.Errors {
			location, rest, _ := strings.Cut(detail, ": ")
			number, ok := strings.CutPrefix(location, "line ")
			if !ok || number == "" || strings.ContainsFunc(number, func(r rune) bool { return r < '0' || r > '9' }) {
				continue
			}
			if field, ok := strings.CutPrefix(rest, "field "); ok {
				field, _, _ = strings.Cut(field, " not found in type ")
				if field != "" && !strings.ContainsFunc(field, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' }) {
					details = append(details, location+": unknown field "+field)
					continue
				}
			}
			details = append(details, location+": incompatible value or duplicate field")
		}
	}
	if len(details) > 0 {
		return fmt.Errorf("%s: invalid YAML configuration (%s)", path, strings.Join(details, "; "))
	}
	return fmt.Errorf("%s: invalid YAML configuration", path)
}

// LoadConfig reads path through a confined handle on its parent directory so a
// symlinked .rwiki directory or config.yaml file is refused before reading; a
// missing directory or file yields the defaults.
func LoadConfig(path string) (*Config, error) {
	parentDir, base := filepath.Dir(path), filepath.Base(path)
	root, exists, err := fsx.OpenRealDir(parentDir)
	if err != nil {
		return nil, err
	}
	if !exists {
		return DefaultConfig(), nil
	}
	defer root.Close()

	data, err := fsx.ReadRegularInRoot(root, base, maxConfigBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return DefaultConfig(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	cfg := DefaultConfig()
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(cfg); err != nil && !errors.Is(err, io.EOF) {
		return nil, sanitizeConfigYAMLError(path, err)
	}
	if err := dec.Decode(new(any)); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: configuration must contain only one YAML document", path)
	}
	if cfg.Version > ConfigVersion {
		return nil, fmt.Errorf("%s: config version %d is newer than this build supports (%d); upgrade rwiki", path, cfg.Version, ConfigVersion)
	}
	if cfg.Language == "" {
		cfg.Language = "en"
	}
	for _, g := range append(append(append([]string{}, cfg.Exclude...), cfg.Include...), cfg.Modules...) {
		if _, err := fsx.CompileGlob(g); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	for _, ig := range cfg.IgnoreFiles {
		c, err := fsx.Clean(ig)
		if err != nil || c == "." {
			return nil, fmt.Errorf("%s: ignore_files entry %q must be a project-relative path", path, ig)
		}
	}
	return cfg, nil
}

// SaveConfig writes the configuration atomically through a confined handle on
// its parent directory, refusing linked parent directories and linked targets.
func SaveConfig(path string, cfg *Config) error {
	var buf bytes.Buffer
	buf.WriteString("# RepoWiki project configuration. Committed with the project; see\n")
	buf.WriteString("# https://github.com/edynasty/RepoWiki/blob/main/docs/CLI.md#configuration\n")
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(cfg); err != nil {
		return err
	}
	if err := enc.Close(); err != nil {
		return err
	}
	parentDir, base := filepath.Dir(path), filepath.Base(path)
	root, exists, err := fsx.OpenRealDir(parentDir)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("%s: parent directory does not exist", parentDir)
	}
	defer root.Close()
	if err := atomicfs.WriteFileInRoot(root, base, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// gitignoreBody keeps RepoWiki's transient files out of version control.
const gitignoreBody = "# RepoWiki transient files\n.txn/\n.tmp-*\n"

// InitOptions controls Init.
type InitOptions struct {
	Language string
	// Private keeps .rwiki out of version control via .git/info/exclude.
	Private bool
}

// InitResult reports what Init created.
type InitResult struct {
	Created []string `json:"created"`
	Private bool     `json:"private"`
}

// Init creates .rwiki/{config.yaml,knowledge/,.gitignore} strictly through
// confined directory handles so a symlinked .rwiki or child cannot redirect
// writes outside the project. Existing regular files are kept (idempotent).
func (p *Project) Init(opts InitOptions) (*InitResult, error) {
	res := &InitResult{Private: opts.Private}
	if opts.Private && p.Git == nil {
		return nil, errors.New("--private needs a git repository")
	}
	if err := p.checkDirs(); err != nil {
		return nil, err
	}
	projRoot, err := os.OpenRoot(p.Root)
	if err != nil {
		return nil, err
	}
	defer projRoot.Close()
	rwikiRoot, err := fsx.EnsureRealDir(projRoot, DirName, 0o755)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p.Dir(), err)
	}
	defer rwikiRoot.Close()
	knowRoot, err := fsx.EnsureRealDir(rwikiRoot, "knowledge", 0o755)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p.KnowledgeDir(), err)
	}
	defer knowRoot.Close()

	if _, err := knowRoot.Lstat(".gitkeep"); errors.Is(err, fs.ErrNotExist) {
		if err := atomicfs.WriteFileInRoot(knowRoot, ".gitkeep", nil, 0o644); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	if _, err := rwikiRoot.Lstat("config.yaml"); errors.Is(err, fs.ErrNotExist) {
		cfg := DefaultConfig()
		if opts.Language != "" {
			cfg.Language = opts.Language
		}
		var buf bytes.Buffer
		buf.WriteString("# RepoWiki project configuration. Committed with the project; see\n")
		buf.WriteString("# https://github.com/edynasty/RepoWiki/blob/main/docs/CLI.md#configuration\n")
		enc := yaml.NewEncoder(&buf)
		enc.SetIndent(2)
		if err := enc.Encode(cfg); err != nil {
			return nil, err
		}
		if err := enc.Close(); err != nil {
			return nil, err
		}
		if err := atomicfs.WriteFileInRoot(rwikiRoot, "config.yaml", buf.Bytes(), 0o644); err != nil {
			return nil, err
		}
		p.Config = cfg
		res.Created = append(res.Created, rel(p.Root, p.ConfigPath()))
	} else if err != nil {
		return nil, err
	}
	if _, err := rwikiRoot.Lstat(".gitignore"); errors.Is(err, fs.ErrNotExist) {
		if err := atomicfs.WriteFileInRoot(rwikiRoot, ".gitignore", []byte(gitignoreBody), 0o644); err != nil {
			return nil, err
		}
		res.Created = append(res.Created, rel(p.Root, filepath.Join(p.Dir(), ".gitignore")))
	} else if err != nil {
		return nil, err
	}
	if opts.Private {
		if err := addExclude(filepath.Join(p.Git.CommonDir, "info", "exclude"), "/"+strings.TrimPrefix(p.RelRoot()+"/"+DirName+"/", "/")); err != nil {
			return nil, err
		}
	}
	p.Initialized = true
	return res, nil
}

func addExclude(path, pattern string) error {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for _, l := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(l) == pattern {
			return nil
		}
	}
	if len(data) > 0 && !bytes.HasSuffix(data, []byte("\n")) {
		data = append(data, '\n')
	}
	data = append(data, []byte(pattern+"\n")...)
	return atomicfs.WriteFile(path, data, 0o644)
}

func rel(root, p string) string {
	r, err := filepath.Rel(root, p)
	if err != nil {
		return p
	}
	return filepath.ToSlash(r)
}
