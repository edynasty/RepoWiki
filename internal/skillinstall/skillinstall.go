// Package skillinstall installs the embedded RepoWiki Agent Skill into the
// directories coding agents load skills from.
//
// One skill, many locations: the content is identical everywhere (Agent
// Skills format, spec-only frontmatter) and only the directory differs per
// agent. Installs are plain copies with a manifest, so RepoWiki can tell its
// own files from a user's edits or another tool's skill of the same name and
// never overwrites or deletes those without --force.
package skillinstall

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/edynasty/RepoWiki/internal/atomicfs"
	"github.com/edynasty/RepoWiki/skills"
)

// ManifestName is the file recording what RepoWiki installed.
const ManifestName = ".rwiki-skill.json"

// Target is one skills directory.
type Target struct {
	// Name identifies the target: "agents" (the shared .agents/skills
	// directory), "claude" or "antigravity".
	Name string `json:"name"`
	// Agents lists the agents known to load skills from Dir.
	Agents []string `json:"agents"`
	// Dir is the skill directory (…/skills/rwiki).
	Dir string `json:"dir"`
	// Detected is true when the agent appears to be installed.
	Detected bool `json:"detected"`
}

// States of an installation.
const (
	StateMissing  = "missing"
	StateCurrent  = "current"
	StateOutdated = "outdated" // installed by RepoWiki, older content
	StateModified = "modified" // installed by RepoWiki, edited since
	StateForeign  = "foreign"  // a skill of the same name RepoWiki did not install
	StateLinked   = "linked"   // a symlink (e.g. to a development checkout)
)

// Status is a target with its installation state.
type Status struct {
	Target
	State   string `json:"state"`
	Version string `json:"version,omitempty"`
	Changed string `json:"changed,omitempty"`
}

type manifest struct {
	Version string            `json:"version"`
	Content string            `json:"contentHash"`
	Files   map[string]string `json:"files"`
}

// Env locates home directories; tests replace it.
type Env struct {
	Home string
	// ClaudeDir is Claude Code's configuration directory (~/.claude or
	// $CLAUDE_CONFIG_DIR).
	ClaudeDir string
	// LookPath reports whether a command is on PATH.
	LookPath func(string) bool
}

// DefaultEnv reads the user's environment.
func DefaultEnv(lookPath func(string) bool) (Env, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Env{}, err
	}
	claude := os.Getenv("CLAUDE_CONFIG_DIR")
	if claude == "" {
		claude = filepath.Join(home, ".claude")
	}
	return Env{Home: home, ClaudeDir: claude, LookPath: lookPath}, nil
}

// GlobalTargets are the per-user skill directories. The shared
// ~/.agents/skills directory serves Codex, OpenCode, OMP, Cursor and Gemini
// CLI; Claude Code and Antigravity need their own.
func GlobalTargets(e Env) []Target {
	exists := func(p string) bool { _, err := os.Stat(p); return err == nil }
	return []Target{
		{Name: "agents", Agents: []string{"codex", "opencode", "omp", "cursor", "gemini"},
			Dir: filepath.Join(e.Home, ".agents", "skills", skills.Name), Detected: true},
		{Name: "claude", Agents: []string{"claude"}, Dir: filepath.Join(e.ClaudeDir, "skills", skills.Name),
			Detected: exists(e.ClaudeDir) || e.LookPath("claude")},
		{Name: "antigravity", Agents: []string{"agy"}, Dir: filepath.Join(e.Home, ".gemini", "config", "skills", skills.Name),
			Detected: exists(filepath.Join(e.Home, ".gemini")) || e.LookPath("agy")},
	}
}

// ProjectTargets are the skill directories inside a project, for teams that
// commit the skill with the repository.
func ProjectTargets(root string) []Target {
	return []Target{
		{Name: "agents", Agents: []string{"codex", "opencode", "omp", "cursor", "agy", "gemini"},
			Dir: filepath.Join(root, ".agents", "skills", skills.Name), Detected: true},
		{Name: "claude", Agents: []string{"claude"}, Dir: filepath.Join(root, ".claude", "skills", skills.Name), Detected: true},
	}
}

// Select filters targets: "auto" keeps the shared target and detected
// agents, "all" keeps everything, otherwise a comma-separated list of
// target names or agent names.
func Select(targets []Target, which string) ([]Target, error) {
	if which == "" || which == "auto" {
		var out []Target
		for _, t := range targets {
			if t.Detected {
				out = append(out, t)
			}
		}
		return out, nil
	}
	if which == "all" {
		return targets, nil
	}
	var out []Target
	for _, w := range strings.Split(which, ",") {
		w = strings.TrimSpace(w)
		found := false
		for _, t := range targets {
			if t.Name == w || slices.Contains(t.Agents, w) {
				found = true
				if !slices.ContainsFunc(out, func(o Target) bool { return o.Name == t.Name }) {
					out = append(out, t)
				}
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown agent or target %q", w)
		}
	}
	return out, nil
}

// ContentHash identifies the embedded skill content.
func ContentHash() string {
	files, _ := embedded()
	h := sha256.New()
	for _, f := range slices.Sorted(maps.Keys(files)) {
		fmt.Fprintf(h, "%s\x00%s\x00", f, hashBytes(files[f]))
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// Inspect reports the state of each target.
func Inspect(targets []Target) []Status {
	content := ContentHash()
	out := make([]Status, 0, len(targets))
	for _, t := range targets {
		out = append(out, inspect(t, content))
	}
	return out
}

func inspect(t Target, content string) Status {
	st := Status{Target: t, State: StateMissing}
	info, err := os.Lstat(t.Dir)
	if err != nil {
		return st
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		st.State = StateLinked
		return st
	}
	m, err := readManifest(t.Dir)
	if err != nil {
		st.State = StateForeign
		return st
	}
	st.Version = m.Version
	if changed := modifiedFile(t.Dir, m); changed != "" {
		st.State, st.Changed = StateModified, changed
		return st
	}
	if m.Content == content {
		st.State = StateCurrent
	} else {
		st.State = StateOutdated
	}
	return st
}

// Install writes the skill to each target. Foreign, linked and modified
// installations are left alone unless force is set.
func Install(targets []Target, version string, force bool) ([]Status, error) {
	files, err := embedded()
	if err != nil {
		return nil, err
	}
	content := ContentHash()
	var errs []error
	for _, t := range targets {
		st := inspect(t, content)
		switch st.State {
		case StateCurrent:
			continue
		case StateForeign, StateLinked, StateModified:
			if !force {
				errs = append(errs, fmt.Errorf("%s: %s skill directory left alone (--force replaces it)", t.Dir, st.State))
				continue
			}
			if err := os.RemoveAll(t.Dir); err != nil {
				errs = append(errs, err)
				continue
			}
		case StateOutdated:
			if err := removeOwned(t.Dir); err != nil {
				errs = append(errs, err)
				continue
			}
		}
		if err := write(t.Dir, files, version, content); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", t.Dir, err))
		}
	}
	return Inspect(targets), errors.Join(errs...)
}

// Uninstall removes RepoWiki's installations. Foreign, linked and modified
// directories are kept unless force is set; a RepoWiki installation loses
// only files its manifest lists (and only when their content is unedited),
// so files a user added stay.
func Uninstall(targets []Target, force bool) ([]Status, error) {
	content := ContentHash()
	var errs []error
	for _, t := range targets {
		st := inspect(t, content)
		switch st.State {
		case StateMissing:
			continue
		case StateCurrent, StateOutdated:
			if err := removeOwned(t.Dir); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", t.Dir, err))
			}
			continue
		case StateForeign, StateLinked, StateModified:
			if !force {
				errs = append(errs, fmt.Errorf("%s: %s skill directory left alone (--force removes it)", t.Dir, st.State))
				continue
			}
			if st.State == StateLinked {
				errs = append(errs, os.Remove(t.Dir))
				continue
			}
		}
		if err := os.RemoveAll(t.Dir); err != nil {
			errs = append(errs, err)
		}
	}
	return Inspect(targets), errors.Join(errs...)
}

func write(dir string, files map[string][]byte, version, content string) error {
	m := manifest{Version: version, Content: content, Files: map[string]string{}}
	for name, data := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if strings.HasPrefix(name, "scripts/") {
			mode = 0o755
		}
		if err := atomicfs.WriteFile(p, data, mode); err != nil {
			return err
		}
		m.Files[name] = hashBytes(data)
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return atomicfs.WriteFile(filepath.Join(dir, ManifestName), append(data, '\n'), 0o644)
}

// removeOwned deletes the files a manifest lists (only clean, relative
// names inside dir whose content still matches the recorded hash), then
// empty directories. Files a user added next to them are kept, and a
// manifest that names a path outside the skill directory cannot make this
// remove anything outside it.
func removeOwned(dir string) error {
	m, err := readManifest(dir)
	if err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(m.Files)) {
		p, ok := ownedPath(dir, name)
		if !ok {
			continue // not a name RepoWiki could have written; leave it alone
		}
		data, err := os.ReadFile(p)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return err
		}
		if hashBytes(data) != m.Files[name] {
			continue // edited since install; not ours to delete
		}
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	removeEmptyDirs(dir)
	if err := os.Remove(filepath.Join(dir, ManifestName)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// removeEmptyDirs deletes empty directories below dir, deepest first. A
// directory holding user files is left in place.
func removeEmptyDirs(dir string) {
	var dirs []string
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			dirs = append(dirs, p)
		}
		return nil
	})
	for i := len(dirs) - 1; i >= 0; i-- {
		if entries, err := os.ReadDir(dirs[i]); err == nil && len(entries) == 0 {
			_ = os.Remove(dirs[i])
		}
	}
}

// ownedPath maps a manifest file name to the path inside dir RepoWiki may
// act on. Names come from an installed project target, which may itself be
// committed repository content, so anything that is not a clean relative
// path inside the skill directory is refused.
func ownedPath(dir, name string) (string, bool) {
	if !validName(name) {
		return "", false
	}
	p := filepath.Join(dir, filepath.FromSlash(name))
	rel, err := filepath.Rel(dir, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return p, true
}

// validName reports a manifest name RepoWiki could have written: a clean,
// slash-separated relative path without hidden segments or traversal.
func validName(name string) bool {
	if name == "" || name == ManifestName || path.IsAbs(name) || strings.Contains(name, `\`) || path.Clean(name) != name {
		return false
	}
	for _, seg := range strings.Split(name, "/") {
		if seg == "." || seg == ".." || strings.HasPrefix(seg, ".") {
			return false
		}
	}
	return true
}

func modifiedFile(dir string, m *manifest) string {
	for _, name := range slices.Sorted(maps.Keys(m.Files)) {
		p, ok := ownedPath(dir, name)
		if !ok {
			// A manifest with an unusable name is treated as modified:
			// uninstall and install then require --force and never act on
			// paths outside the directory.
			return name
		}
		data, err := os.ReadFile(p)
		if err != nil || hashBytes(data) != m.Files[name] {
			return name
		}
	}
	return ""
}

func readManifest(dir string) (*manifest, error) {
	data, err := os.ReadFile(filepath.Join(dir, ManifestName))
	if err != nil {
		return nil, err
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil || m.Files == nil {
		return nil, fmt.Errorf("invalid %s", ManifestName)
	}
	return &m, nil
}

func embedded() (map[string][]byte, error) {
	out := map[string][]byte{}
	err := fs.WalkDir(skills.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(skills.FS(), p)
		if err != nil {
			return err
		}
		out[path.Clean(p)] = data
		return nil
	})
	return out, err
}

func hashBytes(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
