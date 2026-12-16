package evidence

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"sort"
	"strconv"
	"strings"

	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/knowledge"
)

// State is an entry's freshness.
type State string

// Freshness states. They are part of the CLI contract.
const (
	// Fresh: every file source still has the content the entry was written
	// against (a cited block may have moved; its text is unchanged).
	Fresh State = "fresh"
	// Stale: at least one file source changed or disappeared.
	Stale State = "stale"
	// Unknown: no file source can be checked (none recorded, never hashed,
	// or now excluded), so RepoWiki cannot tell.
	Unknown State = "unknown"
)

// Source states.
const (
	SourceOK       = "ok"       // content identical
	SourceMoved    = "moved"    // cited block unchanged, now at other lines
	SourceInPlace  = "in_place" // file changed elsewhere, cited block unchanged
	SourceChanged  = "changed"  // content (or cited block) changed
	SourceMissing  = "missing"  // file no longer exists
	SourceExcluded = "excluded" // file is now off limits by policy
	SourceUnhashed = "unhashed" // no recorded version to compare with
	SourceExternal = "external" // url or note; not checkable
)

// SourceStatus is the check result for one source.
type SourceStatus struct {
	Ref     string          `json:"ref"`
	Path    string          `json:"path,omitempty"`
	State   string          `json:"state"`
	Lines   knowledge.Lines `json:"lines,omitzero"`
	Current knowledge.Lines `json:"current,omitzero"`
}

// Drift reports that the set of files under an entry's scope changed. It does
// not make an entry stale (cited evidence decides that) but it signals that
// the entry may no longer cover its area.
type Drift struct {
	FilesBefore int `json:"filesBefore"`
	FilesNow    int `json:"filesNow"`
}

// Freshness is the result of checking one entry.
type Freshness struct {
	State   State          `json:"state"`
	Sources []SourceStatus `json:"sources,omitempty"`
	Drift   *Drift         `json:"drift,omitempty"`
}

// StaleSources lists the refs that made an entry stale (changed, missing, or
// newly excluded by ignore/security policy).
func (f Freshness) StaleSources() []string {
	var out []string
	for _, s := range f.Sources {
		if s.State == SourceChanged || s.State == SourceMissing || s.State == SourceExcluded {
			out = append(out, s.Ref)
		}
	}
	return out
}

// Checker evaluates entries against the current files. It caches file reads
// for its lifetime; create one per command.
type Checker struct {
	Root *fsx.Root
	// Inventory lists the project's files for scope checks; nil disables them.
	Inventory func(ctx context.Context) ([]string, error)

	files map[string]*fileState
	inv   []string
	invOK bool
}

type fileState struct {
	err   error
	hash  string
	lines *fileLines
	text  string
}

// maxLineBytes bounds the files freshness splits into lines for anchor
// matching; larger files are still hashed in full.
const maxLineBytes = 8 << 20

func (c *Checker) file(path string) *fileState {
	if c.files == nil {
		c.files = map[string]*fileState{}
	}
	if fs, ok := c.files[path]; ok {
		return fs
	}
	st := &fileState{}
	data, err := c.Root.ReadFile(path, 0)
	if err != nil {
		st.err = err
	} else {
		st.hash = fsx.HashBytes(data)
		if len(data) <= maxLineBytes && fsx.IsText(data) {
			st.text = string(fsx.Normalize(data))
		}
	}
	c.files[path] = st
	return st
}

// SourceHash returns the same file snapshot used by this checker for freshness.
func (c *Checker) SourceHash(path string) (string, error) {
	st := c.file(path)
	return st.hash, st.err
}

func (st *fileState) split() *fileLines {
	if st.lines == nil {
		fl := splitLines(st.text)
		st.lines = &fl
	}
	return st.lines
}

// Check evaluates one entry, including scope drift.
func (c *Checker) Check(ctx context.Context, e *knowledge.Entry) Freshness {
	f := c.CheckSources(e)
	if d := c.drift(ctx, e); d != nil {
		f.Drift = d
	}
	return f
}

// CheckSources evaluates an entry's cited file sources without scanning the
// full repository inventory for scope drift.
func (c *Checker) CheckSources(e *knowledge.Entry) Freshness {
	f := Freshness{State: Fresh}
	files, unknown := 0, 0
	for _, s := range e.Sources {
		if s.Path == "" {
			f.Sources = append(f.Sources, SourceStatus{Ref: s.Ref(), State: SourceExternal})
			continue
		}
		files++
		st := c.checkSource(s)
		f.Sources = append(f.Sources, st)
		switch st.State {
		case SourceChanged, SourceMissing, SourceExcluded:
			f.State = Stale
		case SourceUnhashed:
			unknown++
		}
	}
	if f.State != Stale && (files == 0 || unknown > 0) {
		f.State = Unknown
	}
	return f
}

func (c *Checker) checkSource(s knowledge.Source) SourceStatus {
	out := SourceStatus{Ref: s.Ref(), Path: s.Path, Lines: s.Lines}
	st := c.file(s.Path)
	if st.err != nil {
		switch {
		case errors.Is(st.err, fsx.ErrExcluded), errors.Is(st.err, fsx.ErrOutside):
			out.State = SourceExcluded
		case errors.Is(st.err, fs.ErrNotExist):
			out.State = SourceMissing
		default:
			// Unreadable (a directory, permissions): it no longer is the
			// file the entry cited.
			out.State = SourceMissing
		}
		return out
	}
	if s.Hash == "" {
		out.State = SourceUnhashed
		return out
	}
	if s.Hash == st.hash {
		out.State = SourceOK
		out.Current = s.Lines
		return out
	}
	if s.Lines.IsZero() || s.Anchor == "" || st.text == "" {
		out.State = SourceChanged
		return out
	}
	fl := st.split()
	if a, ok := fl.anchor(s.Lines.From, s.Lines.To); ok && a == s.Anchor {
		out.State = SourceInPlace
		out.Current = s.Lines
		return out
	}
	n := s.Lines.To - s.Lines.From + 1
	if start, ok := fl.locate(s.Anchor, n, s.Lines.From); ok {
		out.State = SourceMoved
		out.Current = knowledge.Lines{From: start, To: start + n - 1}
		return out
	}
	out.State = SourceChanged
	return out
}

func (c *Checker) inventory(ctx context.Context) []string {
	if !c.invOK && c.Inventory != nil {
		c.inv, _ = c.Inventory(ctx)
		c.invOK = true
	}
	return c.inv
}

// ScopeState computes the membership record for scope globs.
func (c *Checker) ScopeState(ctx context.Context, scope []string) *knowledge.ScopeState {
	if len(scope) == 0 || c.Inventory == nil {
		return nil
	}
	members := ScopeMembers(c.inventory(ctx), scope)
	h := sha256.New()
	for _, m := range members {
		h.Write([]byte(m))
		h.Write([]byte{0})
	}
	return &knowledge.ScopeState{Files: len(members), Hash: hex.EncodeToString(h.Sum(nil))[:16]}
}

// ScopeMembers returns the files matching any scope glob, sorted.
func ScopeMembers(files, scope []string) []string {
	var out []string
	for _, f := range files {
		if fsx.MatchAny(scope, f) {
			out = append(out, f)
		}
	}
	sort.Strings(out)
	return out
}

func (c *Checker) drift(ctx context.Context, e *knowledge.Entry) *Drift {
	if e.ScopeState == nil || len(e.Scope) == 0 || c.Inventory == nil {
		return nil
	}
	now := c.ScopeState(ctx, e.Scope)
	if now == nil || now.Hash == e.ScopeState.Hash {
		return nil
	}
	return &Drift{FilesBefore: e.ScopeState.Files, FilesNow: now.Files}
}

// Stamp records the current version of every file source (hash, and an
// anchor for line ranges) and the scope membership. It also folds body
// citations into the sources. Sources that cannot be stamped are reported;
// the entry is left unchanged for them.
func (c *Checker) Stamp(ctx context.Context, e *knowledge.Entry) []knowledge.Issue {
	var issues []knowledge.Issue
	srcs, bodyLine := mergeCitations(e, c, &issues)
	e.Sources = srcs
	for i := range e.Sources {
		s := &e.Sources[i]
		if s.Path == "" {
			s.Hash, s.Anchor = "", ""
			continue
		}
		// A folded body citation is reported on the body line it is on.
		field, at := "sources["+strconv.Itoa(i)+"]", ""
		if l, ok := bodyLine[i]; ok {
			field, at = "body", "line "+strconv.Itoa(l)+": citation "
		}
		add := func(code, msg string) {
			issues = append(issues, knowledge.Issue{Code: code, Severity: knowledge.Error, Field: field, Message: at + msg})
		}
		st := c.file(s.Path)
		if st.err != nil {
			switch {
			case errors.Is(st.err, fsx.ErrExcluded), errors.Is(st.err, fsx.ErrOutside):
				add(knowledge.CodeSourceExcluded, s.Path+" may not be cited: "+st.err.Error())
			default:
				add(knowledge.CodeSourceMissing, s.Path+" does not exist in the project")
			}
			continue
		}
		s.Hash = st.hash
		s.Anchor = ""
		if s.Lines.IsZero() {
			continue
		}
		if st.text == "" {
			add(knowledge.CodeSourceLines, s.Path+" is not a text file; cite it without lines")
			continue
		}
		a, ok := st.split().anchor(s.Lines.From, s.Lines.To)
		if !ok {
			add(knowledge.CodeSourceLines, s.Path+":"+s.Lines.String()+" is outside the file ("+strconv.Itoa(len(st.split().lines))+" lines)")
			continue
		}
		s.Anchor = a
	}
	e.ScopeState = c.ScopeState(ctx, e.Scope)
	if e.ScopeState != nil && e.ScopeState.Files == 0 {
		issues = append(issues, knowledge.Issue{Code: knowledge.CodeScopeEmpty, Severity: knowledge.Warning, Field: "scope",
			Message: "scope matches no project files"})
	}
	return issues
}

// Resolve validates an entry's references without rewriting it, for verify.
// It reports integrity problems only:
//
//   - a file source that is now off limits by policy;
//   - a source that never resolved (no recorded hash) and whose recorded
//     line range cannot be used, or a citation that never resolved;
//   - a body citation that resolves to a file but was never recorded as a
//     source, so its version cannot be tracked.
//
// Evidence that resolved once (it has a recorded hash) and has since
// changed, moved or disappeared is staleness: Check reports it (a relocated
// block is fresh at its new lines), verify lists the entry as stale, and
// --strict decides whether that fails. The same policy therefore applies to
// header sources and to body citations folded into them.
func (c *Checker) Resolve(e *knowledge.Entry) []knowledge.Issue {
	var issues []knowledge.Issue
	add := func(code string, sev knowledge.Severity, field, msg string) {
		issues = append(issues, knowledge.Issue{Code: code, Severity: sev, Field: field, Message: msg})
	}
	recorded := map[citationScope]bool{}
	for i, s := range e.Sources {
		if s.Path == "" {
			continue
		}
		recorded[citationScope{s.Path, s.Lines}] = true
		field := "sources[" + strconv.Itoa(i) + "]"
		st := c.file(s.Path)
		if st.err != nil {
			if errors.Is(st.err, fsx.ErrExcluded) || errors.Is(st.err, fsx.ErrOutside) {
				add(knowledge.CodeSourceExcluded, knowledge.Error, field, s.Path+" may not be cited: "+st.err.Error())
			}
			continue // disappeared or unreadable: staleness, not invalidity
		}
		if s.Hash != "" {
			continue // resolved once; a later change is reported as freshness
		}
		if s.Lines.IsZero() {
			continue
		}
		if st.text == "" {
			add(knowledge.CodeSourceLines, knowledge.Error, field, s.Path+" is not a text file; cite it without lines")
			continue
		}
		if _, ok := st.split().anchor(s.Lines.From, s.Lines.To); !ok {
			add(knowledge.CodeSourceLines, knowledge.Error, field, s.Path+":"+s.Lines.String()+" is outside the file ("+strconv.Itoa(len(st.split().lines))+" lines)")
		}
	}
	unrecorded := map[citationScope]bool{}
	for _, ct := range knowledge.Citations(e.Body) {
		p, err := fsx.Clean(ct.Path)
		if err != nil || p == "." {
			if ct.Explicit {
				add(knowledge.CodeCitation, knowledge.Error, "body", "line "+strconv.Itoa(ct.Line)+": citation "+ct.Path+" is not a project-relative path")
			}
			continue
		}
		key := citationScope{p, ct.Lines}
		if recorded[key] {
			continue // this exact source scope is recorded, independent of other scopes
		}
		if !ct.Explicit {
			// Bare code spans (without line ranges or Markdown links) are
			// opportunistically folded at submit time only when they already
			// exist on disk. During later verify passes, a newly created file
			// matching an unrecorded bare prose mention must not retroactively
			// produce source_unhashed warnings.
			continue
		}
		st := c.file(p)
		if st.err != nil {
			if ct.Lines.IsZero() && errors.Is(st.err, fs.ErrNotExist) && knowledge.IsEntryIDLink(p) {
				// Markdown cross-link to another knowledge entry id (e.g.
				// `[modules/fsx](modules/fsx)`) rather than a missing source file.
				continue
			}
			add(knowledge.CodeCitation, knowledge.Error, "body", "line "+strconv.Itoa(ct.Line)+": citation "+p+" does not resolve ("+shortErr(st.err)+")")
			continue
		}
		if !unrecorded[key] {
			unrecorded[key] = true
			ref := (knowledge.Source{Path: p, Lines: ct.Lines}).Ref()
			add(knowledge.CodeUnhashed, knowledge.Warning, "body", "the body cites "+ref+", which is not a recorded source; resubmit the entry to track it")
		}
	}
	return issues
}

type citationScope struct {
	path  string
	lines knowledge.Lines
}

// mergeCitations adds body citations that resolve to project files to the
// declared sources. An explicit citation (with lines, or a Markdown link)
// that does not resolve is an error; a bare code span that is not a file is
// ordinary prose. It also returns, for each source it added, the body line
// the citation is on.
func mergeCitations(e *knowledge.Entry, c *Checker, issues *[]knowledge.Issue) ([]knowledge.Source, map[int]int) {
	seen := map[citationScope]bool{}
	ranged := map[string]bool{}
	out := make([]knowledge.Source, 0, len(e.Sources))
	bodyLine := map[int]int{}
	for _, s := range e.Sources {
		k := citationScope{s.Path, s.Lines}
		if s.Path != "" && seen[k] {
			continue
		}
		seen[k] = true
		if s.Path != "" && !s.Lines.IsZero() {
			ranged[s.Path] = true
		}
		out = append(out, s)
	}
	cites := knowledge.Citations(e.Body)
	for _, ct := range cites {
		if !ct.Lines.IsZero() {
			if p, err := fsx.Clean(ct.Path); err == nil {
				ranged[p] = true
			}
		}
	}
	for _, ct := range cites {
		p, err := fsx.Clean(ct.Path)
		if err != nil || p == "." {
			if ct.Explicit {
				*issues = append(*issues, knowledge.Issue{Code: knowledge.CodeCitation, Severity: knowledge.Error, Field: "body",
					Message: "line " + strconv.Itoa(ct.Line) + ": citation " + ct.Path + " is not a project-relative path"})
			}
			continue
		}
		st := c.file(p)
		if st.err != nil {
			if ct.Explicit {
				if ct.Lines.IsZero() && errors.Is(st.err, fs.ErrNotExist) && knowledge.IsEntryIDLink(p) {
					continue
				}
				*issues = append(*issues, knowledge.Issue{Code: knowledge.CodeCitation, Severity: knowledge.Error, Field: "body",
					Message: "line " + strconv.Itoa(ct.Line) + ": citation " + p + " does not resolve (" + shortErr(st.err) + ")"})
			}
			continue
		}
		// A bare filename here is a mention if the same file has specific
		// evidence. An explicit whole-file link always has its own scope.
		if !ct.Explicit && ct.Lines.IsZero() && ranged[p] {
			continue
		}
		k := citationScope{p, ct.Lines}
		if seen[k] {
			continue
		}
		seen[k] = true
		bodyLine[len(out)] = ct.Line
		out = append(out, knowledge.Source{Path: p, Lines: ct.Lines})
	}
	return out, bodyLine
}

// Editable returns the entry as its author writes it, the form to edit and
// submit again: without what submit computes (hashes, anchors, scope state,
// origin) and without the header sources that only repeat a body citation,
// which submit folds in again from the body. Editing the body therefore
// edits the evidence: a citation removed or re-ranged in the body does not
// survive as a stale header source.
func Editable(e *knowledge.Entry) *knowledge.Entry {
	c := *e
	c.Origin, c.ScopeState = nil, nil
	cited := map[citationScope]bool{}
	ranged := map[string]bool{}
	for _, s := range e.Sources {
		if s.Path != "" && !s.Lines.IsZero() {
			ranged[s.Path] = true
		}
	}
	for _, ct := range knowledge.Citations(e.Body) {
		if p, err := fsx.Clean(ct.Path); err == nil && p != "." {
			if !ct.Lines.IsZero() {
				ranged[p] = true
			}
			if ct.Explicit || !ct.Lines.IsZero() {
				cited[citationScope{p, ct.Lines}] = true
			}
		}
	}
	for _, ct := range knowledge.Citations(e.Body) {
		if !ct.Explicit && ct.Lines.IsZero() {
			if p, err := fsx.Clean(ct.Path); err == nil && p != "." && !ranged[p] {
				cited[citationScope{p, ct.Lines}] = true
			}
		}
	}
	c.Sources = nil
	for _, s := range e.Sources {
		s.Hash, s.Anchor = "", ""
		if s.Path != "" && cited[citationScope{s.Path, s.Lines}] {
			continue
		}
		c.Sources = append(c.Sources, s)
	}
	return &c
}

func shortErr(err error) string {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "no such file"
	case errors.Is(err, fsx.ErrExcluded):
		return "excluded by policy"
	}
	s := err.Error()
	if i := strings.LastIndex(s, ": "); i >= 0 && len(s)-i < 60 {
		return s[i+2:]
	}
	return s
}
