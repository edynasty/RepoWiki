// Package plan decides, deterministically and without a model, which
// knowledge entries a project should have: one per discovered module plus
// overview, architecture, testing and one decision per architecture decision
// record. Generation and agents work from this plan, so the knowledge base
// has predictable ids, bounded size and measurable coverage.
package plan

import (
	"path"
	"sort"
	"strings"

	"github.com/edynasty/RepoWiki/internal/fsx"
)

// File is one project file with its size.
type File struct {
	Path string
	Size int64
}

var codeExt = map[string]bool{
	".go": true, ".rs": true, ".c": true, ".h": true, ".cc": true, ".cpp": true, ".hpp": true, ".cxx": true,
	".java": true, ".kt": true, ".kts": true, ".scala": true, ".groovy": true, ".clj": true,
	".py": true, ".rb": true, ".php": true, ".pl": true, ".lua": true, ".r": true, ".jl": true,
	".js": true, ".jsx": true, ".ts": true, ".tsx": true, ".mjs": true, ".cjs": true, ".vue": true, ".svelte": true,
	".cs": true, ".fs": true, ".vb": true, ".swift": true, ".m": true, ".mm": true, ".dart": true,
	".ex": true, ".exs": true, ".erl": true, ".hs": true, ".ml": true, ".elm": true, ".zig": true, ".nim": true,
	".sh": true, ".bash": true, ".ps1": true, ".sql": true, ".proto": true, ".graphql": true, ".tf": true,
	".sol": true, ".cue": true,
}

// manifests mark a package or project root.
var manifests = map[string]bool{
	"go.mod": true, "package.json": true, "Cargo.toml": true, "pom.xml": true, "build.gradle": true,
	"build.gradle.kts": true, "pyproject.toml": true, "setup.py": true, "composer.json": true, "Gemfile": true,
	"mix.exs": true, "Package.swift": true, "CMakeLists.txt": true, "pubspec.yaml": true, "deno.json": true,
}

// IsCode reports whether a path is source code by extension.
func IsCode(p string) bool { return codeExt[strings.ToLower(path.Ext(p))] }

// IsManifest reports whether a path is a build manifest.
func IsManifest(p string) bool {
	b := path.Base(p)
	return manifests[b] || strings.HasSuffix(b, ".csproj") || strings.HasSuffix(b, ".gemspec")
}

var testDirs = map[string]bool{"test": true, "tests": true, "__tests__": true, "spec": true, "specs": true, "testdata": true, "e2e": true, "fixtures": true, "__mocks__": true}

// IsTest reports whether a path is a test or test fixture.
func IsTest(p string) bool {
	for _, seg := range strings.Split(path.Dir(p), "/") {
		if testDirs[strings.ToLower(seg)] {
			return true
		}
	}
	b := strings.ToLower(path.Base(p))
	return strings.HasSuffix(b, "_test.go") || strings.HasPrefix(b, "test_") || strings.HasSuffix(b, "_test.py") ||
		strings.Contains(b, ".test.") || strings.Contains(b, ".spec.") || strings.HasSuffix(b, "test.java") ||
		strings.HasSuffix(b, "tests.cs") || strings.HasSuffix(b, "_spec.rb")
}

var nonModuleDirs = map[string]bool{"docs": true, "doc": true, "documentation": true, "examples": true, "example": true, "samples": true, "benchmarks": true, "bench": true, "scripts": true, ".github": true, "assets": true, "static": true, "public": true, "migrations": true}

// Module is a discovered module: a directory subtree (or a directory's own
// files when its subdirectories are separate modules).
type Module struct {
	ID    string   `json:"id"`
	Dir   string   `json:"dir"`
	Title string   `json:"title"`
	Scope []string `json:"scope"`
	// Shallow is true when the module is only the files directly in Dir
	// (its subdirectories are modules of their own).
	Shallow bool  `json:"shallow,omitempty"`
	Files   int   `json:"files"`
	Bytes   int64 `json:"bytes"`
}

type dirNode struct {
	path     string
	children map[string]*dirNode
	files    []File // code files directly here (non-test)
	bytes    int64  // code bytes in the subtree
	count    int
}

func (d *dirNode) child(name string) *dirNode {
	if d.children == nil {
		d.children = map[string]*dirNode{}
	}
	c := d.children[name]
	if c == nil {
		p := name
		if d.path != "" {
			p = d.path + "/" + name
		}
		c = &dirNode{path: p}
		d.children[name] = c
	}
	return c
}

func (d *dirNode) sortedChildren() []*dirNode {
	out := make([]*dirNode, 0, len(d.children))
	for _, c := range d.children {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].path < out[j].path })
	return out
}

// Options tunes module discovery.
type Options struct {
	// MaxModules caps the number of modules (default 30).
	MaxModules int
	// Explicit module directory globs from the project configuration; when
	// set they replace automatic discovery.
	Explicit []string
}

// DiscoverModules groups code files into modules of comparable size.
//
// The tree is split top-down: a directory whose code is larger than the
// target size and that has several substantial subdirectories is split into
// them (its own files become a shallow module when substantial); anything
// else becomes one module. Test, documentation and example trees are not
// modules (tests feed the testing entry).
func DiscoverModules(files []File, o Options) []Module {
	if o.MaxModules <= 0 {
		o.MaxModules = 30
	}
	root := &dirNode{}
	var total int64
	for _, f := range files {
		if !IsCode(f.Path) || IsTest(f.Path) {
			continue
		}
		dir := path.Dir(f.Path)
		top := strings.SplitN(f.Path, "/", 2)[0]
		if dir != "." && nonModuleDirs[strings.ToLower(top)] {
			continue
		}
		n := root
		n.bytes += f.Size
		n.count++
		if dir != "." {
			for _, seg := range strings.Split(dir, "/") {
				n = n.child(seg)
				n.bytes += f.Size
				n.count++
			}
		}
		n.files = append(n.files, f)
		total += f.Size
	}
	if total == 0 {
		return nil
	}
	if len(o.Explicit) > 0 {
		return explicitModules(root, o.Explicit)
	}
	target := total / int64(min(o.MaxModules, 15))
	target = max(target, 8<<10)
	minSize := max(target/8, 2<<10)

	var mods []Module
	var walk func(n *dirNode)
	walk = func(n *dirNode) {
		var big []*dirNode
		for _, c := range n.sortedChildren() {
			if c.bytes >= minSize {
				big = append(big, c)
			}
		}
		split := n.bytes > target*5/2 && len(big) >= 2
		// Pass through wrapper directories (src/, internal/ with one child).
		if !split && len(big) == 1 && own(n) < minSize && big[0].bytes > target*5/2 {
			walk(big[0])
			return
		}
		if !split {
			if n.path != "" || n.bytes >= minSize {
				mods = append(mods, makeModule(n, false))
			}
			return
		}
		if own(n) >= minSize {
			mods = append(mods, makeModule(n, true))
		}
		for _, c := range big {
			walk(c)
		}
	}
	walk(root)
	if len(mods) > o.MaxModules {
		sort.SliceStable(mods, func(i, j int) bool { return mods[i].Bytes > mods[j].Bytes })
		mods = mods[:o.MaxModules]
	}
	assignIDs(mods)
	sort.Slice(mods, func(i, j int) bool { return mods[i].Dir < mods[j].Dir })
	return mods
}

func own(n *dirNode) int64 {
	var s int64
	for _, f := range n.files {
		s += f.Size
	}
	return s
}

func makeModule(n *dirNode, shallow bool) Module {
	m := Module{Dir: n.path, Shallow: shallow}
	switch {
	case n.path == "" && shallow:
		m.Scope = []string{"/*"}
	case n.path == "":
		m.Scope = []string{"**"}
	case shallow:
		m.Scope = []string{"/" + n.path + "/*"}
	default:
		m.Scope = []string{"/" + n.path + "/"}
	}
	if shallow {
		for _, f := range n.files {
			m.Files++
			m.Bytes += f.Size
		}
	} else {
		m.Files, m.Bytes = n.count, n.bytes
	}
	return m
}

func explicitModules(root *dirNode, globs []string) []Module {
	var mods []Module
	var walk func(n *dirNode)
	walk = func(n *dirNode) {
		for _, c := range n.sortedChildren() {
			matched := false
			for _, g := range globs {
				if globMatchDir(g, c.path) {
					matched = true
					break
				}
			}
			if matched {
				mods = append(mods, makeModule(c, false))
				continue
			}
			walk(c)
		}
	}
	walk(root)
	assignIDs(mods)
	return mods
}

// assignIDs derives stable ids from directories: the last path segment when
// unique, otherwise more segments; common wrapper segments are dropped.
func assignIDs(mods []Module) {
	wrappers := map[string]bool{"src": true, "internal": true, "pkg": true, "lib": true, "app": true, "source": true, "main": true, "packages": true, "crates": true, "modules": true, "apps": true, "libs": true, "services": true, "java": true, "com": true, "org": true}
	rawSegsOf := func(m Module) []string {
		if m.Dir == "" {
			return []string{"root"}
		}
		return strings.Split(m.Dir, "/")
	}
	segsOf := func(m Module) []string {
		if m.Dir == "" {
			return []string{"root"}
		}
		var segs []string
		for _, s := range rawSegsOf(m) {
			if !wrappers[strings.ToLower(s)] {
				segs = append(segs, s)
			}
		}
		if len(segs) == 0 {
			segs = rawSegsOf(m)
		}
		return segs
	}
	for depth := 1; ; depth++ {
		names := map[string]int{}
		for i := range mods {
			segs := segsOf(mods[i])
			// Wrapper segments are dropped for short, readable ids, but
			// they are part of the path: when two directories share a
			// suffix (app/foo and lib/foo) the raw path must disambiguate.
			if depth > len(segs) {
				segs = rawSegsOf(mods[i])
			}
			from := max(len(segs)-depth, 0)
			name := slug(strings.Join(segs[from:], "-"))
			if mods[i].Shallow {
				name += "-core"
			}
			mods[i].ID = "modules/" + name
			names[mods[i].ID]++
		}
		dup := false
		for _, n := range names {
			if n > 1 {
				dup = true
			}
		}
		if !dup || depth > 8 {
			break
		}
	}
	for i := range mods {
		t := mods[i].Dir
		if t == "" {
			t = "project root"
		}
		if mods[i].Shallow {
			t += " (top-level files)"
		}
		mods[i].Title = t
	}
}

func slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "module"
	}
	return out
}

// globMatchDir matches a module glob against a directory path.
func globMatchDir(g, dir string) bool {
	cg, err := fsx.CompileGlob(strings.TrimSuffix(g, "/"))
	return err == nil && cg.Match(dir)
}
