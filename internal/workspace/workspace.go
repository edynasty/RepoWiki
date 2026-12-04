// Package workspace groups several projects (usually separate git
// repositories under one directory) so they can be inspected and searched
// together.
//
// A workspace is only a list of member directories in
// <root>/.rwiki/workspace.yaml. Each member keeps its own knowledge base;
// knowledge that spans members lives in an optional project at the
// workspace root, which may cite files of any member.
package workspace

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	yaml "go.yaml.in/yaml/v3"

	"github.com/edynasty/RepoWiki/internal/atomicfs"
	"github.com/edynasty/RepoWiki/internal/fsx"
)

// FileName is the workspace file, relative to the workspace root.
const FileName = ".rwiki/workspace.yaml"

const (
	rwikiDirName      = ".rwiki"
	workspaceBaseName = "workspace.yaml"
	maxWorkspaceBytes = 1 << 20
)

// ErrNoWorkspace reports that no enclosing workspace exists.
var ErrNoWorkspace = errors.New("no RepoWiki workspace here (create one with: rwiki workspace init)")

// Member is one project of the workspace.
type Member struct {
	// Name is the short name used in output (default: the directory name).
	Name string `yaml:"name,omitempty" json:"name"`
	// Path is relative to the workspace root, slash-separated.
	Path string `yaml:"path" json:"path"`
}

// Workspace is a loaded workspace file.
type Workspace struct {
	Version int      `yaml:"version"`
	Name    string   `yaml:"name,omitempty"`
	Members []Member `yaml:"members"`
	// Root is the absolute workspace directory.
	Root string `yaml:"-"`
}

// openRwikiDir opens <root>/.rwiki through a confined handle on root, refusing
// symbolic links and non-directories. When create is false and .rwiki does not
// exist, it returns (nil, false, nil).
func openRwikiDir(root string, create bool) (*os.Root, bool, error) {
	if !create {
		return fsx.OpenRealDir(filepath.Join(root, rwikiDirName))
	}
	base, err := os.OpenRoot(root)
	if err != nil {
		return nil, false, err
	}
	defer base.Close()
	rwikiRoot, err := fsx.EnsureRealDir(base, rwikiDirName, 0o755)
	if err != nil {
		return nil, false, fmt.Errorf("%s: %w", filepath.Join(root, rwikiDirName), err)
	}
	return rwikiRoot, true, nil
}

// Exists checks whether root already holds a workspace file without following
// symbolic links. A symlinked or non-directory .rwiki, or a non-regular
// workspace.yaml, returns an error rather than succeeding.
func Exists(root string) (bool, error) {
	rwikiRoot, exists, err := openRwikiDir(root, false)
	if err != nil || !exists {
		return false, err
	}
	defer rwikiRoot.Close()
	info, err := rwikiRoot.Lstat(workspaceBaseName)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("%s: not a regular file (symbolic links are refused)", FileName)
	}
	return true, nil
}

// Find returns the workspace whose root is dir or its nearest ancestor.
// Unlike project discovery it crosses git work tree boundaries: members are
// usually separate repositories. A linked or non-directory .rwiki along the
// search path is refused rather than followed.
func Find(dir string) (*Workspace, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if r, err := filepath.EvalSymlinks(abs); err == nil {
		abs = r
	}
	for d := abs; ; d = filepath.Dir(d) {
		rwikiRoot, exists, err := openRwikiDir(d, false)
		if err != nil {
			return nil, err
		}
		if exists {
			_, lerr := rwikiRoot.Lstat(workspaceBaseName)
			if lerr == nil {
				w, err := loadFromRwikiRoot(d, rwikiRoot)
				rwikiRoot.Close()
				return w, err
			}
			rwikiRoot.Close()
			if !errors.Is(lerr, fs.ErrNotExist) {
				return nil, lerr
			}
		}
		if filepath.Dir(d) == d {
			return nil, ErrNoWorkspace
		}
	}
}

// sanitizeWorkspaceYAMLError keeps line numbers and ordinary unknown field
// names while discarding raw scalar values from untrusted YAML parse failures.
func sanitizeWorkspaceYAMLError(err error) error {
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
		return fmt.Errorf("%s: invalid YAML configuration (%s)", FileName, strings.Join(details, "; "))
	}
	return fmt.Errorf("%s: invalid YAML configuration", FileName)
}

// Load reads the workspace rooted at root through a confined handle on .rwiki.
func Load(root string) (*Workspace, error) {
	rwikiRoot, exists, err := openRwikiDir(root, false)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, &fs.PathError{Op: "open", Path: filepath.Join(root, filepath.FromSlash(FileName)), Err: fs.ErrNotExist}
	}
	defer rwikiRoot.Close()
	return loadFromRwikiRoot(root, rwikiRoot)
}

func loadFromRwikiRoot(root string, rwikiRoot *os.Root) (*Workspace, error) {
	// A workspace file can come from a cloned repository: a link could make
	// a parse error quote a file outside it, or a special file could block.
	data, err := fsx.ReadRegularInRoot(rwikiRoot, workspaceBaseName, maxWorkspaceBytes)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", FileName, err)
	}
	w := &Workspace{}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(w); err != nil {
		return nil, sanitizeWorkspaceYAMLError(err)
	}
	if err := dec.Decode(new(any)); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: workspace file must contain only one YAML document", FileName)
	}
	w.Root = root
	seen := map[string]bool{}
	for i, m := range w.Members {
		clean, err := cleanMember(m.Path)
		if err != nil {
			return nil, fmt.Errorf("%s: member %d: %w", FileName, i+1, err)
		}
		w.Members[i].Path = clean
		name := w.MemberName(w.Members[i])
		if seen[name] {
			return nil, fmt.Errorf("%s: duplicate member name %q (set 'name' to tell them apart)", FileName, name)
		}
		seen[name] = true
	}
	return w, nil
}

// cleanMember validates a member path: relative, inside the workspace.
// Members are read with the same confinement as any project path, so a
// workspace file cannot point RepoWiki at arbitrary directories.
func cleanMember(p string) (string, error) {
	c, err := fsx.Clean(p)
	if err != nil {
		return "", err
	}
	if c == "." || c == "" {
		return "", errors.New("the workspace root itself cannot be a member")
	}
	return c, nil
}

// Save writes the workspace file atomically through a confined handle on
// .rwiki, refusing symbolic links and non-directories.
func (w *Workspace) Save() error {
	if w.Version == 0 {
		w.Version = 1
	}
	var buf bytes.Buffer
	buf.WriteString("# RepoWiki workspace: the projects searched and reported together.\n")
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(w); err != nil {
		return err
	}
	if err := enc.Close(); err != nil {
		return err
	}
	rwikiRoot, _, err := openRwikiDir(w.Root, true)
	if err != nil {
		return err
	}
	defer rwikiRoot.Close()

	if err := atomicfs.WriteFileInRoot(rwikiRoot, workspaceBaseName, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("%s: %w", FileName, err)
	}
	return nil
}

// MemberName returns the member's display name.
func (w *Workspace) MemberName(m Member) string {
	if m.Name != "" {
		return m.Name
	}
	return filepath.Base(filepath.FromSlash(m.Path))
}

// Abs returns the member's absolute directory.
func (w *Workspace) Abs(m Member) string {
	return filepath.Join(w.Root, filepath.FromSlash(m.Path))
}

// Member finds a member by name or path.
func (w *Workspace) Member(nameOrPath string) (Member, bool) {
	for _, m := range w.Members {
		if w.MemberName(m) == nameOrPath || m.Path == strings.TrimSuffix(filepath.ToSlash(nameOrPath), "/") {
			return m, true
		}
	}
	return Member{}, false
}

// Add adds directories (absolute or relative to the workspace root, or to
// cwd when given) as members; existing members are skipped.
func (w *Workspace) Add(cwd string, dirs ...string) ([]Member, error) {
	var added []Member
	for _, d := range dirs {
		abs := d
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(cwd, d)
		}
		if r, err := filepath.EvalSymlinks(abs); err == nil {
			abs = r
		}
		info, err := os.Stat(abs)
		if err != nil {
			return added, err
		}
		if !info.IsDir() {
			return added, fmt.Errorf("%s is not a directory", d)
		}
		rel, err := filepath.Rel(w.Root, abs)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return added, fmt.Errorf("%s is outside the workspace %s", d, w.Root)
		}
		p, err := cleanMember(filepath.ToSlash(rel))
		if err != nil {
			return added, err
		}
		if slices.ContainsFunc(w.Members, func(m Member) bool { return m.Path == p }) {
			continue
		}
		m := Member{Path: p}
		if _, clash := w.Member(w.MemberName(m)); clash {
			m.Name = strings.ReplaceAll(p, "/", "-")
		}
		w.Members = append(w.Members, m)
		added = append(added, m)
	}
	slices.SortFunc(w.Members, func(a, b Member) int { return strings.Compare(a.Path, b.Path) })
	return added, nil
}

// Remove drops members by name or path.
func (w *Workspace) Remove(names ...string) ([]Member, error) {
	var removed []Member
	for _, n := range names {
		m, ok := w.Member(n)
		if !ok {
			return removed, fmt.Errorf("no member %q", n)
		}
		w.Members = slices.DeleteFunc(w.Members, func(x Member) bool { return x.Path == m.Path })
		removed = append(removed, m)
	}
	return removed, nil
}

// skipScan are directories never searched for member repositories.
var skipScan = map[string]bool{"node_modules": true, "vendor": true, "target": true, "build": true, "dist": true, "out": true}

// Scan finds candidate members under root: git work trees (directories
// with a .git entry) up to depth levels down. It does not descend into a
// repository it found, hidden directories or dependency directories.
func Scan(root string, depth int) ([]string, error) {
	var found []string
	var walk func(dir string, level int) error
	walk = func(dir string, level int) error {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, e := range entries {
			name := e.Name()
			if !e.IsDir() || strings.HasPrefix(name, ".") || skipScan[name] {
				continue
			}
			if e.Type()&fs.ModeSymlink != 0 {
				continue
			}
			sub := filepath.Join(dir, name)
			if _, err := os.Lstat(filepath.Join(sub, ".git")); err == nil {
				rel, _ := filepath.Rel(root, sub)
				found = append(found, filepath.ToSlash(rel))
				continue
			}
			if level < depth {
				if err := walk(sub, level+1); err != nil && !errors.Is(err, fs.ErrPermission) {
					return err
				}
			}
		}
		return nil
	}
	if err := walk(root, 1); err != nil {
		return nil, err
	}
	slices.Sort(found)
	return found, nil
}

// Resolve returns the member's directory after following symlinks, and
// fails when it leaves the workspace: a workspace file (which may come from
// a repository) cannot point RepoWiki at arbitrary directories.
func (w *Workspace) Resolve(m Member) (string, error) {
	abs, err := filepath.EvalSymlinks(w.Abs(m))
	if err != nil {
		return "", err
	}
	root, err := filepath.EvalSymlinks(w.Root)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("member %s resolves outside the workspace", m.Path)
	}
	return abs, nil
}
