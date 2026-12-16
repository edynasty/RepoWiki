package fsx

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/bmatcuk/doublestar/v4"
)

// IgnoreTier orders layered ignore sources from lowest to highest precedence.
// Security hard limits (outside, symlink, internal, secret) always run before
// these tiers and cannot be overridden by any negation or include rule.
type IgnoreTier int

const (
	TierGenerated      IgnoreTier = 1  // built-in DefaultGeneratedDirs
	TierGitGlobal      IgnoreTier = 2  // git core.excludesFile / XDG git/ignore
	TierGitLocal       IgnoreTier = 3  // <git-common-dir>/info/exclude
	TierGitignore      IgnoreTier = 4  // .gitignore (parent repo + project + nested)
	TierOptionalFile   IgnoreTier = 5  // project-configured ignore_files (e.g. .cursorignore)
	TierDotIgnore      IgnoreTier = 6  // .ignore (ripgrep/ag standard)
	TierRgIgnore       IgnoreTier = 7  // .rgignore (ripgrep standard)
	TierRepowikiIgnore IgnoreTier = 8  // .repowikiignore (RepoWiki dedicated ignore)
	TierRwikiIgnore    IgnoreTier = 9  // .rwikiignore (rwiki dedicated ignore)
	TierConfig         IgnoreTier = 10 // .rwiki/config.yaml exclude & include
)

func (t IgnoreTier) String() string {
	switch t {
	case TierGenerated:
		return "generated"
	case TierGitGlobal:
		return "git_global"
	case TierGitLocal:
		return "git_local"
	case TierGitignore:
		return "gitignore"
	case TierOptionalFile:
		return "ignore_file"
	case TierDotIgnore:
		return "dot_ignore"
	case TierRgIgnore:
		return "rgignore"
	case TierRepowikiIgnore:
		return "repowikiignore"
	case TierRwikiIgnore:
		return "rwikiignore"
	case TierConfig:
		return "configured"
	default:
		return "unknown"
	}
}

// isGitOnlyTier reports whether t represents Git's own ignore rules (which in
// a Git repository apply only to untracked files, whereas RepoWiki knowledge
// exclusion tiers apply even to Git-tracked files).
func (t IgnoreTier) isGitOnlyTier() bool {
	return t == TierGitGlobal || t == TierGitLocal || t == TierGitignore
}

// RuleMatch identifies the specific policy rule that matched a path.
type RuleMatch struct {
	Tier    string `json:"tier"`
	Source  string `json:"source"`
	Line    int    `json:"line,omitempty"`
	Pattern string `json:"pattern"`
	Negated bool   `json:"negated,omitempty"`
	DirOnly bool   `json:"dirOnly,omitempty"`
	BaseDir string `json:"baseDir,omitempty"`
}

// RefusedIgnoreSource records an intentional security refusal of an ignore rule
// file (for example core.excludesFile resolving to a credential-like path or
// non-regular file). Only the tier and sanitized reason are recorded — never
// file content or resolved secret targets.
type RefusedIgnoreSource struct {
	Tier   string `json:"tier"`
	Reason string `json:"reason"`
}

// PathExplanation is the structured diagnostic returned by Root.Explain and
// 'rwiki explain-path <path>'.
type PathExplanation struct {
	Path           string                `json:"path"`
	Allowed        bool                  `json:"allowed"`
	Reason         string                `json:"reason,omitempty"`
	HardLimit      bool                  `json:"hardLimit,omitempty"`
	IsDir          bool                  `json:"isDir,omitempty"`
	GitTracked     bool                  `json:"gitTracked,omitempty"`
	ParentExcluded string                `json:"parentExcluded,omitempty"`
	MatchedRule    *RuleMatch            `json:"matchedRule,omitempty"`
	Note           string                `json:"note,omitempty"`
	ActiveSources  []string              `json:"activeSources,omitempty"`
	RefusedSources []RefusedIgnoreSource `json:"refusedSources,omitempty"`
}

// IgnoreOptions configures automatic and project-configured ignore discovery
// for a Policy attached to a project directory.
type IgnoreOptions struct {
	// ProjectRoot is the absolute project directory.
	ProjectRoot string
	// GitTop is the enclosing git work-tree top (empty outside git). When
	// ProjectRoot is nested inside GitTop (monorepo), ignore files in ancestor
	// directories up to GitTop are inherited.
	GitTop string
	// GitCommonDir is the repository's common git directory (honours linked
	// worktrees) used to load <GitCommonDir>/info/exclude.
	GitCommonDir string
	// GitGlobalIgnore is the resolved core.excludesFile path (empty when unset
	// or isolated).
	GitGlobalIgnore string
	// GitGlobalConfigError reports a failed Git path lookup without exposing its value.
	GitGlobalConfigError bool
	// TrackedFiles lists paths tracked by Git relative to ProjectRoot
	// (slash-separated). Nil outside a Git repository.
	TrackedFiles []string
	// IgnoreFiles are optional project-configured ignore files (from
	// .rwiki/config.yaml ignore_files:). Bare names (e.g. ".cursorignore") are
	// discovered at root and nested directories; slash paths (e.g.
	// "config/custom.ignore") load that single confined file relative to
	// ProjectRoot.
	IgnoreFiles []string
	// CaseInsensitive folds pattern comparisons for case-insensitive filesystems.
	CaseInsensitive bool
}

type ignoreRule struct {
	tier        IgnoreTier
	source      string // display source (e.g. ".gitignore", "sub/.rgignore", "<git-global>")
	line        int    // 1-based line number (0 for config entries)
	raw         string // original rule text
	glob        string // normalized doublestar glob
	negated     bool
	dirOnly     bool
	anchored    bool
	baseDir     string // directory under project root where rule lives ("" for root/ancestor)
	matchPrefix string // for monorepo ancestor ignore files: prefix prepended to rel path
	depth       int    // directory depth for sorting shallowest -> deepest
	order       int    // secondary order within same tier/depth
}

type dirCacheKey struct {
	dir     string
	tracked bool
}

type dirEvalResult struct {
	excluded bool
	reason   string
	matched  *RuleMatch
}

type ignoreEngine struct {
	rules          []ignoreRule // sorted in ascending evaluation order (last match wins)
	nonGitRules    []ignoreRule // subset of rules where !tier.isGitOnlyTier()
	activeSources  []string
	refusedSources []RefusedIgnoreSource
	inGit          bool
	tracked        map[string]bool
	trackedDirs    map[string]bool // ancestor dirs containing at least one tracked file
	hasNegations   bool

	dirCacheMu sync.RWMutex
	dirCache   map[dirCacheKey]dirEvalResult
}

type autoIgnoreSpec struct {
	name string
	tier IgnoreTier
}

var defaultAutoIgnoreFiles = []autoIgnoreSpec{
	{name: ".gitignore", tier: TierGitignore},
	{name: ".ignore", tier: TierDotIgnore},
	{name: ".rgignore", tier: TierRgIgnore},
	{name: ".repowikiignore", tier: TierRepowikiIgnore},
	{name: ".rwikiignore", tier: TierRwikiIgnore},
}

// DefaultOptionalIgnoreNames lists common ecosystem ignore filenames users can
// opt into via ignore_files in .rwiki/config.yaml. Any confined relative path
// is also accepted.
var DefaultOptionalIgnoreNames = []string{
	".cursorignore",
	".cursorindexingignore",
	".aiderignore",
	".geminiignore",
	".codeiumignore",
	".dockerignore",
	".npmignore",
}

// buildIgnoreEngine loads all active ignore sources in deterministic precedence
// order. Unreadable or missing ignore files are skipped silently; symlinks
// inside the project are never followed.
func buildIgnoreEngine(p *Policy, opts IgnoreOptions) *ignoreEngine {
	eng := &ignoreEngine{}
	if opts.GitTop != "" || opts.GitCommonDir != "" || opts.TrackedFiles != nil {
		eng.inGit = true
		eng.tracked = make(map[string]bool, len(opts.TrackedFiles))
		eng.trackedDirs = make(map[string]bool)
		for _, f := range opts.TrackedFiles {
			c, err := Clean(f)
			if err != nil || c == "." {
				continue
			}
			eng.tracked[c] = true
			for dir := path.Dir(c); dir != "." && dir != ""; dir = path.Dir(dir) {
				eng.trackedDirs[dir] = true
			}
		}
	}

	seenSource := map[string]bool{}
	addSource := func(s string) {
		if s != "" && !seenSource[s] {
			seenSource[s] = true
			eng.activeSources = append(eng.activeSources, s)
		}
	}

	addBytes := func(data []byte, tier IgnoreTier, source, baseDir, matchPrefix string, depth, order int) {
		rules := parseIgnoreBytes(data, tier, source, baseDir, matchPrefix, depth, order)
		if len(rules) > 0 {
			addSource(source)
			for _, r := range rules {
				if r.negated {
					eng.hasNegations = true
				}
			}
			eng.rules = append(eng.rules, rules...)
		}
	}

	// Project-controlled rule files are repository content: explicit
	// ignore_files entries, nested discovered files, and inherited Monorepo
	// ancestor files all go through the same Phase 1 hard limits as ordinary
	// reads (see readConfinedIgnoreFile). Otherwise a rule file could carry
	// internal or credential content into policy attribution (explain-path,
	// prompt summaries) even though the referenced path is never readable.
	var projectRoot *os.Root
	if opts.ProjectRoot != "" {
		if root, err := os.OpenRoot(opts.ProjectRoot); err == nil {
			projectRoot = root
			defer root.Close()
		}
	}
	readProjectFile := func(rel string) ([]byte, bool) {
		return readConfinedIgnoreFile(projectRoot, rel)
	}

	gitRelPrefix := ""
	if opts.GitTop != "" && opts.ProjectRoot != "" {
		if rel, err := filepath.Rel(opts.GitTop, opts.ProjectRoot); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
			gitRelPrefix = filepath.ToSlash(rel)
		}
	}

	// Tier 2: Git global ignore (arbitrary core.excludesFile; trusted as user
	// configuration, with its resolved target classified).
	if opts.GitGlobalConfigError {
		eng.refusedSources = append(eng.refusedSources, RefusedIgnoreSource{Tier: TierGitGlobal.String(), Reason: "git_config_path_error"})
	} else if opts.GitGlobalIgnore != "" {
		if data, ok, refused := readGitGlobalIgnoreFile(opts.GitGlobalIgnore); ok {
			addBytes(data, TierGitGlobal, opts.GitGlobalIgnore, "", gitRelPrefix, -1000, 0)
		} else if refused != "" {
			eng.refusedSources = append(eng.refusedSources, RefusedIgnoreSource{
				Tier:   TierGitGlobal.String(),
				Reason: refused,
			})
		}
	}

	// Tier 3: Git local exclude (<common-git-dir>/info/exclude; fixed Git
	// metadata, so its own location inside the Git directory is allowed).
	if opts.GitCommonDir != "" {
		if data, ok, refused := readGitLocalExcludeFile(opts.GitCommonDir); ok {
			addBytes(data, TierGitLocal, ".git/info/exclude", "", gitRelPrefix, -999, 0)
		} else if refused != "" {
			eng.refusedSources = append(eng.refusedSources, RefusedIgnoreSource{
				Tier:   TierGitLocal.String(),
				Reason: refused,
			})
		}
	}

	// Classify optional ignore_files into bare names (discovered recursively)
	// and explicit relative file paths (loaded once at project root).
	bareOptional := map[string]int{}
	var explicitOptional []struct {
		rel   string
		order int
	}
	for i, raw := range opts.IgnoreFiles {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		c, err := Clean(raw)
		if err != nil || c == "." {
			continue
		}
		if !strings.Contains(c, "/") {
			if _, exists := bareOptional[c]; !exists {
				bareOptional[c] = i + 1
			}
		} else {
			explicitOptional = append(explicitOptional, struct {
				rel   string
				order int
			}{rel: c, order: i + 1})
		}
	}

	// Monorepo ancestor directories: from GitTop down to (but not including)
	// ProjectRoot. Ancestor rule files are repository content too, so they are
	// read through a root opened at GitTop, by their path relative to GitTop,
	// with the same Phase 1 hard limits (a plain os.Stat/os.ReadFile here
	// would follow symlinks and could read a hard-limited file).
	if opts.GitTop != "" && opts.ProjectRoot != "" {
		if rel, err := filepath.Rel(opts.GitTop, opts.ProjectRoot); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
			segs := strings.Split(filepath.ToSlash(rel), "/")
			var topRoot *os.Root
			if root, err := os.OpenRoot(opts.GitTop); err == nil {
				topRoot = root
				defer root.Close()
			}
			for i := range segs {
				ancBase := strings.Join(segs[:i], "/")
				ancPrefix := ""
				if ancBase != "" {
					ancPrefix = ancBase + "/"
				}
				matchPrefix := strings.Join(segs[i:], "/")
				depth := -(len(segs) - i)
				for _, spec := range defaultAutoIgnoreFiles {
					if data, ok := readConfinedIgnoreFile(topRoot, ancPrefix+spec.name); ok {
						disp := strings.Repeat("../", len(segs)-i) + spec.name
						addBytes(data, spec.tier, disp, "", matchPrefix, depth, 0)
					}
				}
				for name, ord := range bareOptional {
					if data, ok := readConfinedIgnoreFile(topRoot, ancPrefix+name); ok {
						disp := strings.Repeat("../", len(segs)-i) + name
						addBytes(data, TierOptionalFile, disp, "", matchPrefix, depth, ord)
					}
				}
			}
		}
	}

	// Project tree discovery for root + nested ignore files.
	if opts.ProjectRoot != "" {
		for _, exp := range explicitOptional {
			if data, ok := readProjectFile(exp.rel); ok {
				addBytes(data, TierOptionalFile, exp.rel, "", "", 0, exp.order)
			}
		}
		_ = filepath.WalkDir(opts.ProjectRoot, func(abs string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if abs == opts.ProjectRoot {
				return nil
			}
			if d.Type()&fs.ModeSymlink != 0 {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			rel, err := filepath.Rel(opts.ProjectRoot, abs)
			if err != nil {
				return nil
			}
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				low := strings.ToLower(d.Name())
				if isInternalSegment(low) || low == ".aws" || low == ".ssh" || low == ".gnupg" {
					return fs.SkipDir
				}
				// Skip built-in generated dirs unless config includes something under them.
				for _, g := range DefaultGeneratedDirs {
					if d.Name() == g && (p == nil || !hasIncludeUnder(p.Include, rel)) {
						return fs.SkipDir
					}
				}
				return nil
			}
			base := d.Name()
			dir := path.Dir(rel)
			if dir == "." {
				dir = ""
			}
			depth := 0
			if dir != "" {
				depth = strings.Count(dir, "/") + 1
			}
			for _, spec := range defaultAutoIgnoreFiles {
				if base == spec.name {
					if data, ok := readProjectFile(rel); ok {
						addBytes(data, spec.tier, rel, dir, "", depth, 0)
					}
					return nil
				}
			}
			if ord, ok := bareOptional[base]; ok {
				if data, ok := readProjectFile(rel); ok {
					addBytes(data, TierOptionalFile, rel, dir, "", depth, ord)
				}
			}
			return nil
		})
	}

	// Tier 10: Project config exclude and include patterns.
	if p != nil {
		if len(p.Exclude) > 0 || len(p.Include) > 0 {
			addSource(".rwiki/config.yaml")
		}
		for i, pat := range p.Exclude {
			r, ok := parseSingleRule(pat, TierConfig, ".rwiki/config.yaml (exclude)", 0, "", "", 0, i+1)
			if ok {
				if r.negated {
					eng.hasNegations = true
				}
				eng.rules = append(eng.rules, r)
			}
		}
		for i, pat := range p.Include {
			raw := pat
			if !strings.HasPrefix(raw, "!") {
				raw = "!" + raw
			}
			r, ok := parseSingleRule(raw, TierConfig, ".rwiki/config.yaml (include)", 0, "", "", 0, 10000+i+1)
			if ok {
				r.negated = true
				eng.hasNegations = true
				eng.rules = append(eng.rules, r)
			}
		}
	}

	// Stable ascending sort: lower tier first; within a tier, shallower dir
	// before deeper dir; within same dir/tier, explicit order then file line.
	sort.SliceStable(eng.rules, func(i, j int) bool {
		a, b := eng.rules[i], eng.rules[j]
		if a.tier != b.tier {
			return a.tier < b.tier
		}
		if a.depth != b.depth {
			return a.depth < b.depth
		}
		if a.order != b.order {
			return a.order < b.order
		}
		if a.source != b.source {
			return a.source < b.source
		}
		return a.line < b.line
	})

	for _, r := range eng.rules {
		if !r.tier.isGitOnlyTier() {
			eng.nonGitRules = append(eng.nonGitRules, r)
		}
	}
	eng.dirCache = make(map[dirCacheKey]dirEvalResult, 64)

	return eng
}

// maxIgnoreRuleFileBytes bounds one ignore/exclude rule file. The limit is
// enforced on the opened handle, so a file that grows after the check is still
// read bounded.
const maxIgnoreRuleFileBytes = 2 << 20

// readBoundedRegular reads at most maxIgnoreRuleFileBytes from an opened
// regular file and reports whether the content stayed within the bound.
func readBoundedRegular(f *os.File) ([]byte, bool) {
	data, err := io.ReadAll(io.LimitReader(f, maxIgnoreRuleFileBytes+1))
	if err != nil || int64(len(data)) > maxIgnoreRuleFileBytes {
		return nil, false
	}
	return data, true
}

// readConfinedIgnoreFile reads one project-controlled ignore rule file (an
// explicit ignore_files entry, a discovered nested file, or an inherited
// Monorepo ancestor file) through a root opened at the directory that confines
// it. Rule files are repository content, so they obey the same Phase 1 hard
// limits as any other read: a cleaned, confined relative path; internal and
// credential-like paths refused; no symbolic link on any path component; a
// regular file only; and a bounded read.
func readConfinedIgnoreFile(root *os.Root, rel string) ([]byte, bool) {
	if root == nil {
		return nil, false
	}
	c, err := Clean(rel)
	if err != nil || c == "." {
		return nil, false
	}
	if reason, _, _ := hardLimit(strings.ToLower(c)); reason != "" {
		return nil, false
	}
	// Refuse a symbolic link on every component: a link inside the confined
	// directory would let an allowed rule-file name read an excluded or outside
	// file, and os.Root alone only rejects links that leave the root.
	for i := range len(c) {
		if c[i] != '/' {
			continue
		}
		info, err := root.Lstat(filepath.FromSlash(c[:i]))
		if err != nil || !info.IsDir() {
			return nil, false
		}
	}
	// Check before open: a FIFO or device can block on open.
	name := filepath.FromSlash(c)
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxIgnoreRuleFileBytes {
		return nil, false
	}
	f, err := openRootNoBlock(root, name)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	// Confirm the opened handle is the checked regular file (guards against
	// the path being replaced between the checks and the open).
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) ||
		opened.Size() > maxIgnoreRuleFileBytes {
		return nil, false
	}
	return readBoundedRegular(f)
}

// readTrustedGitIgnoreFile reads a Git-designated ignore file. Git
// configuration picks these paths, not repository content, so they are the
// narrow trusted exception to project confinement. Symlinks are allowed as
// Git allows them, but BOTH the raw path and resolved target are classified
// through the unified security path normalization before any read:
//   - a fixed metadata file (info/exclude at its canonical location inside the
//     Git common directory) is exempt from the internal-metadata check only at
//     that canonical location and still must never resolve to a credential-like
//     or other internal target;
//   - an arbitrary core.excludesFile must pass full hardLimit (both internal
//     metadata and credential patterns) on both raw and resolved paths.
//
// Either way the target must be a regular, bounded file, and the opened handle
// is confirmed to be the same file that was checked so a designated path
// cannot make policy attribution quote credential text or a device.
func readTrustedGitIgnoreFile(abs, allowedInternalTarget string) (data []byte, ok bool, refusedReason string) {
	if abs == "" {
		return nil, false, ""
	}
	// Classify the raw path before following any symlink so a secret-named link
	// pointing to an innocent filename is still refused.
	if allowedInternalTarget != "" {
		if matchedSecretPattern(abs) != "" {
			return nil, false, "security_hard_limit:" + ReasonSecret
		}
	} else if reason, _, _ := hardLimit(abs); reason != "" {
		return nil, false, "security_hard_limit:" + reason
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, ""
		}
		return nil, false, "unresolvable_ignore_source"
	}
	// Only the canonical <resolved-git-common-dir>/info/exclude path receives
	// the internal-metadata exemption; any symlink redirecting elsewhere must
	// pass the full hardLimit check.
	if allowedInternalTarget != "" && filepath.Clean(resolved) == filepath.Clean(allowedInternalTarget) {
		if matchedSecretPattern(resolved) != "" {
			return nil, false, "security_hard_limit:" + ReasonSecret
		}
	} else if reason, _, _ := hardLimit(resolved); reason != "" {
		return nil, false, "security_hard_limit:" + reason
	}
	// Use Lstat on the already-resolved path so a concurrent symlink swap is
	// rejected before open, and non-regular files (e.g. FIFO) never block.
	info, err := os.Lstat(resolved)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, ""
		}
		return nil, false, "unreadable_ignore_source"
	}
	if !info.Mode().IsRegular() {
		return nil, false, "non_regular_file"
	}
	if info.Size() > maxIgnoreRuleFileBytes {
		return nil, false, "exceeds_size_limit"
	}
	f, err := openFileNoBlock(resolved)
	if err != nil {
		return nil, false, "unreadable_ignore_source"
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return nil, false, "unreadable_ignore_source"
	}
	if !opened.Mode().IsRegular() {
		return nil, false, "non_regular_file"
	}
	if !os.SameFile(info, opened) {
		return nil, false, "file_changed_during_open"
	}
	if opened.Size() > maxIgnoreRuleFileBytes {
		return nil, false, "exceeds_size_limit"
	}
	buf, ok := readBoundedRegular(f)
	if !ok {
		return nil, false, "exceeds_size_limit"
	}
	return buf, true, ""
}

// readGitGlobalIgnoreFile reads the user's core.excludesFile: an arbitrary
// Git-designated path outside project control, trusted as configuration.
func readGitGlobalIgnoreFile(abs string) ([]byte, bool, string) {
	return readTrustedGitIgnoreFile(abs, "")
}

// readGitLocalExcludeFile reads <common-git-dir>/info/exclude: fixed Git
// metadata, so the internal-metadata hard limit does not apply to its own
// canonical location inside the Git common directory.
func readGitLocalExcludeFile(gitCommonDir string) ([]byte, bool, string) {
	if gitCommonDir == "" {
		return nil, false, ""
	}
	raw := filepath.Join(gitCommonDir, "info", "exclude")
	canonicalCommon := gitCommonDir
	if resolvedCommon, err := filepath.EvalSymlinks(gitCommonDir); err == nil {
		canonicalCommon = resolvedCommon
	}
	return readTrustedGitIgnoreFile(raw, filepath.Join(canonicalCommon, "info", "exclude"))
}

// parseIgnoreBytes parses a gitignore/ripgrep-syntax file into compiled rules.
func parseIgnoreBytes(data []byte, tier IgnoreTier, source, baseDir, matchPrefix string, depth, order int) []ignoreRule {
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	lines := strings.Split(string(data), "\n")
	var out []ignoreRule
	for i, line := range lines {
		if r, ok := parseSingleRule(line, tier, source, i+1, baseDir, matchPrefix, depth, order); ok {
			out = append(out, r)
		}
	}
	return out
}

// parseSingleRule implements gitignore(5) line parsing:
//   - strips unescaped trailing spaces (preserving "\ ")
//   - ignores blank lines and unescaped "#" comments
//   - handles leading "!" negation and escaped "\!" / "\#"
//   - handles trailing "/" directory-only flag
//   - handles anchoring (leading "/" or interior "/" anchors to baseDir)
func parseSingleRule(line string, tier IgnoreTier, source string, lineNo int, baseDir, matchPrefix string, depth, order int) (ignoreRule, bool) {
	raw := stripTrailingUnescapedSpaces(line)
	if raw == "" {
		return ignoreRule{}, false
	}
	if strings.HasPrefix(raw, "#") {
		return ignoreRule{}, false
	}
	pat := raw
	negated := false
	switch {
	case strings.HasPrefix(pat, `\!`):
		pat = pat[1:] // literal leading '!'
	case strings.HasPrefix(pat, `\#`):
		pat = pat[1:] // literal leading '#'
	case strings.HasPrefix(pat, "!"):
		negated = true
		pat = pat[1:]
	}
	if pat == "" {
		return ignoreRule{}, false
	}

	// Unescape "\ " trailing space escape (doublestar treats "\ " as escaped
	// space too, so keeping standard backslash escapes works directly).
	dirOnly := false
	if hasUnescapedTrailingSlash(pat) {
		dirOnly = true
		pat = strings.TrimRight(pat, "/")
		if pat == "" {
			return ignoreRule{}, false
		}
	}

	anchored := false
	if strings.HasPrefix(pat, "/") {
		anchored = true
		pat = strings.TrimPrefix(pat, "/")
	} else if strings.Contains(pat, "/") {
		// gitignore(5): a separator at the beginning or middle of the pattern
		// anchors it relative to the directory containing the ignore file.
		anchored = true
	}
	if pat == "" {
		return ignoreRule{}, false
	}

	// Normalize redundant slashes and verify the glob compiles cleanly.
	for strings.Contains(pat, "//") {
		pat = strings.ReplaceAll(pat, "//", "/")
	}
	if !doublestar.ValidatePattern(pat) {
		return ignoreRule{}, false
	}

	return ignoreRule{
		tier:        tier,
		source:      source,
		line:        lineNo,
		raw:         raw,
		glob:        pat,
		negated:     negated,
		dirOnly:     dirOnly,
		anchored:    anchored,
		baseDir:     baseDir,
		matchPrefix: matchPrefix,
		depth:       depth,
		order:       order,
	}, true
}

func stripTrailingUnescapedSpaces(s string) string {
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t') {
		// Count consecutive backslashes immediately before the space.
		bs := 0
		for i := len(s) - 2; i >= 0 && s[i] == '\\'; i-- {
			bs++
		}
		if bs%2 == 1 {
			// Escaped space ("\ "): keep the space, drop the escaping backslash
			// when it's not a glob metacharacter so doublestar matches literal space.
			s = s[:len(s)-2] + s[len(s)-1:]
			break
		}
		s = s[:len(s)-1]
	}
	return s
}

func hasUnescapedTrailingSlash(s string) bool {
	if !strings.HasSuffix(s, "/") {
		return false
	}
	bs := 0
	for i := len(s) - 2; i >= 0 && s[i] == '\\'; i-- {
		bs++
	}
	return bs%2 == 0
}

func (r ignoreRule) matches(rel string, isDir bool) bool {
	if r.dirOnly && !isDir {
		return false
	}
	target := rel
	if r.matchPrefix != "" {
		target = r.matchPrefix + "/" + rel
	} else if r.baseDir != "" {
		prefix := r.baseDir + "/"
		if !strings.HasPrefix(target, prefix) {
			return false
		}
		target = target[len(prefix):]
	}
	if target == "" {
		return false
	}
	if r.anchored {
		ok, _ := doublestar.Match(r.glob, target)
		return ok
	}
	// Unanchored pattern (no '/'): matches the basename at any depth under baseDir.
	ok, _ := doublestar.Match(r.glob, path.Base(target))
	return ok
}

func (r ignoreRule) toMatch() *RuleMatch {
	base := r.baseDir
	if base == "" {
		base = "."
	}
	return &RuleMatch{
		Tier:    r.tier.String(),
		Source:  r.source,
		Line:    r.line,
		Pattern: r.raw,
		Negated: r.negated,
		DirOnly: r.dirOnly,
		BaseDir: base,
	}
}

// evaluateLayered runs Phase 2 (layered rules: Tier 1 generated dirs through
// Tier 10 config exclude/include) for a cleaned relative path.
//
// Precedence:
//   - Ancestor directories are checked first (shallowest -> deepest). An
//     excluded ancestor excludes all descendants unless a higher-precedence
//     re-inclusion applies to the directory (or, for Tier 1 generated dirs, a
//     config include targets paths beneath it).
//   - For Git-tracked files, Git-only tiers (git_global, git_local, gitignore)
//     do not exclude the file; RepoWiki knowledge tiers (ignore_file,
//     dot_ignore, rgignore, repowikiignore, rwikiignore, configured) and built-in
//     generated dirs still apply.
func (e *ignoreEngine) evaluate(rel string, isDir bool, p *Policy, wantNote bool) (excluded bool, reason string, matched *RuleMatch, parentExcluded string, note string) {
	tracked := e != nil && e.inGit && !isDir && e.tracked[rel]

	// Step 1: Check ancestor directories (shallowest -> deepest).
	for i := 0; i < len(rel); i++ {
		if rel[i] != '/' {
			continue
		}
		anc := rel[:i]
		ancExcl, ancReason, ancMatch := e.evalDirCached(anc, tracked, p)
		if ancExcl {
			// Backward compatibility: config include ("vendor/**") re-admits
			// files inside a Tier 1 DefaultGeneratedDirs directory.
			if ancReason == ReasonGenerated && p != nil && MatchAny(p.Include, rel) {
				continue
			}
			// Check if a strictly higher-tier negation/include explicitly
			// re-includes this exact descendant path (e.g. .rwikiignore has
			// "!build/keep.go" while .gitignore has "build/").
			if ancMatch != nil && e != nil {
				if reMatch := e.higherTierInclude(rel, isDir, tierFromString(ancMatch.Tier)); reMatch != nil {
					continue
				}
			}
			var parentNote string
			if wantNote {
				parentNote = fmt.Sprintf("parent directory %s is excluded", anc)
			}
			return true, ancReason, ancMatch, anc, parentNote
		}
	}

	// Step 2: Evaluate the path itself.
	excl, rsn, m := e.evalSingle(rel, isDir, tracked, p)
	if wantNote && !excl && tracked && e != nil {
		// Record an informative note when a tracked file matches a .gitignore
		// rule but stays readable because Git tracks it.
		if gm := e.lastGitIgnoreMatch(rel, isDir); gm != nil && !gm.Negated {
			note = fmt.Sprintf("matches %s rule %q (line %d), but file is tracked by Git; add to .rwikiignore, .repowikiignore, or .rwiki/config.yaml exclude to exclude from RepoWiki knowledge", gm.Source, gm.Pattern, gm.Line)
		}
	}
	return excl, rsn, m, "", note
}

func (e *ignoreEngine) evalDirCached(anc string, tracked bool, p *Policy) (bool, string, *RuleMatch) {
	if e == nil || e.dirCache == nil {
		return e.evalSingle(anc, true, tracked, p)
	}
	key := dirCacheKey{dir: anc, tracked: tracked}
	e.dirCacheMu.RLock()
	cached, ok := e.dirCache[key]
	e.dirCacheMu.RUnlock()
	if ok {
		return cached.excluded, cached.reason, cached.matched
	}
	excl, rsn, m := e.evalSingle(anc, true, tracked, p)
	e.dirCacheMu.Lock()
	e.dirCache[key] = dirEvalResult{excluded: excl, reason: rsn, matched: m}
	e.dirCacheMu.Unlock()
	return excl, rsn, m
}

func (e *ignoreEngine) evalSingle(rel string, isDir bool, tracked bool, p *Policy) (excluded bool, reason string, matched *RuleMatch) {
	// Tier 1: Built-in generated directories (exact segment match, case-sensitive
	// for dirs like "Build/" vs "build/").
	if isDir {
		base := path.Base(rel)
		for _, d := range DefaultGeneratedDirs {
			if base == d {
				excluded = true
				reason = ReasonGenerated
				matched = &RuleMatch{
					Tier:    TierGenerated.String(),
					Source:  "built-in (DefaultGeneratedDirs)",
					Pattern: d + "/",
					DirOnly: true,
					BaseDir: ".",
				}
				break
			}
		}
	}

	// Evaluate compiled rules in ascending tier/depth/line order: last match wins.
	if e != nil {
		rules := e.rules
		if tracked {
			rules = e.nonGitRules
		}
		for i := range rules {
			r := &rules[i]
			if !r.matches(rel, isDir) {
				continue
			}
			if r.negated {
				excluded = false
				reason = ""
				matched = r.toMatch()
			} else {
				excluded = true
				if r.tier == TierConfig {
					reason = ReasonConfig
				} else {
					reason = ReasonIgnored
				}
				matched = r.toMatch()
			}
		}
	}
	return excluded, reason, matched
}

func (e *ignoreEngine) higherTierInclude(rel string, isDir bool, excludedTier IgnoreTier) *RuleMatch {
	var best *RuleMatch
	for _, r := range e.rules {
		if r.tier <= excludedTier {
			continue
		}
		if !r.matches(rel, isDir) {
			continue
		}
		if r.negated {
			best = r.toMatch()
		} else {
			best = nil
		}
	}
	return best
}

func (e *ignoreEngine) lastGitIgnoreMatch(rel string, isDir bool) *RuleMatch {
	var last *RuleMatch
	for _, r := range e.rules {
		if !r.tier.isGitOnlyTier() {
			continue
		}
		if r.matches(rel, isDir) {
			last = r.toMatch()
		}
	}
	return last
}

func tierFromString(s string) IgnoreTier {
	switch s {
	case "generated":
		return TierGenerated
	case "git_global":
		return TierGitGlobal
	case "git_local":
		return TierGitLocal
	case "gitignore":
		return TierGitignore
	case "ignore_file":
		return TierOptionalFile
	case "dot_ignore":
		return TierDotIgnore
	case "rgignore":
		return TierRgIgnore
	case "repowikiignore":
		return TierRepowikiIgnore
	case "rwikiignore":
		return TierRwikiIgnore
	case "configured":
		return TierConfig
	default:
		return 0
	}
}

// shouldPruneDir decides whether Files() can safely skip descending into dir.
// It is intentionally conservative: if a Git-tracked file or a higher-tier
// negation could live beneath dir, we descend and check each child.
func (e *ignoreEngine) shouldPruneDir(dir string, p *Policy) bool {
	if e == nil {
		return false
	}
	excl, reason, matched := e.evalSingle(dir, true, false, p)
	if !excl {
		return false
	}
	// If excluded by a Git-only tier and any tracked file sits below dir, do not prune.
	if matched != nil && tierFromString(matched.Tier).isGitOnlyTier() && e.trackedDirs[dir] {
		return false
	}
	// If excluded by Tier 1 generated dir and config has an include under dir, do not prune.
	if reason == ReasonGenerated && p != nil && hasIncludeUnder(p.Include, dir) {
		return false
	}
	// If any rule at a strictly higher tier is a negation, stay conservative
	// unless no negation can possibly apply under dir.
	if matched != nil && e.hasNegations {
		t := tierFromString(matched.Tier)
		for _, r := range e.rules {
			if r.negated && r.tier > t {
				return false
			}
		}
	}
	return true
}

// PromptSummary renders a concise, bounded summary of active exclusion sources
// for external coding agents. Prompts are guidance only — RepoWiki enforces
// the policy itself during validation and never relies on prompt compliance.
func (p *Policy) PromptSummary() string {
	if p == nil {
		return ""
	}
	var parts []string
	if p.ignore != nil && len(p.ignore.activeSources) > 0 {
		parts = append(parts, "active ignore sources: "+strings.Join(p.ignore.activeSources, ", "))
	}
	if len(p.Exclude) > 0 {
		shown := p.Exclude
		if len(shown) > 12 {
			shown = shown[:12]
		}
		parts = append(parts, "project excludes: "+strings.Join(shown, ", "))
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, "; ")
}

func isInternalSegment(lower string) bool {
	return lower == ".git" || lower == ".hg" || lower == ".svn" || lower == ".jj" || lower == ".rwiki" || lower == ".repowiki"
}
