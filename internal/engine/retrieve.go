package engine

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/index"
	"github.com/edynasty/RepoWiki/internal/knowledge"
)

// Default output budgets in estimated tokens. They keep each progressive
// loading step small; callers raise them explicitly.
const (
	DefaultOverviewBudget = 1500
	DefaultSearchBudget   = 2000
	DefaultReadBudget     = 4000
	DefaultSourcesBudget  = 3000
	DefaultSearchLimit    = 8
)

// EntryRef identifies an entry in results.
type EntryRef struct {
	ID        string          `json:"id"`
	Kind      knowledge.Kind  `json:"kind"`
	Title     string          `json:"title"`
	Summary   string          `json:"summary,omitempty"`
	Basis     knowledge.Basis `json:"basis,omitempty"`
	Freshness evidence.State  `json:"freshness"`
	Preview   bool            `json:"preview,omitempty"`
}

func (e *Engine) ref(_ context.Context, it *Item, withSummary bool) EntryRef {
	r := EntryRef{ID: it.ID, Kind: it.Entry.Kind, Title: it.Entry.Title, Basis: it.Entry.Basis, Freshness: e.FreshnessSources(it).State, Preview: it.Preview}
	if withSummary {
		r.Summary = it.Entry.Summary
	}
	return r
}

// ProjectInfo describes the project in results.
type ProjectInfo struct {
	Name        string `json:"name"`
	Root        string `json:"root"`
	Language    string `json:"language"`
	Initialized bool   `json:"initialized"`
	Branch      string `json:"branch,omitempty"`
	Head        string `json:"head,omitempty"`
}

// Info returns the project description.
func (e *Engine) Info(ctx context.Context) ProjectInfo {
	pi := ProjectInfo{Name: e.P.Name(), Root: e.P.Root, Language: e.P.Config.Language, Initialized: e.P.Initialized}
	if e.P.Git != nil {
		pi.Branch = e.P.EffectiveBranch(ctx)
		if h := e.P.Git.Head(ctx); len(h) >= 12 {
			pi.Head = h[:12]
		}
	}
	return pi
}

// Counts tallies entries by freshness.
type Counts struct {
	Total   int `json:"total"`
	Fresh   int `json:"fresh"`
	Stale   int `json:"stale"`
	Unknown int `json:"unknown"`
	Invalid int `json:"invalid"`
}

func (e *Engine) counts(_ context.Context) Counts {
	var c Counts
	for _, it := range e.items {
		c.Total++
		if it.Err != nil {
			c.Invalid++
			continue
		}
		switch e.FreshnessSources(it).State {
		case evidence.Fresh:
			c.Fresh++
		case evidence.Stale:
			c.Stale++
		default:
			c.Unknown++
		}
	}
	c.Invalid += len(e.invalid)
	c.Total += len(e.invalid)
	return c
}

// CatalogGroup lists the entries of one kind.
type CatalogGroup struct {
	Kind    knowledge.Kind `json:"kind"`
	Entries []EntryRef     `json:"entries"`
}

// OverviewResult is the L1 project view.
type OverviewResult struct {
	Project   ProjectInfo    `json:"project"`
	Knowledge Counts         `json:"knowledge"`
	Intro     []EntryRef     `json:"intro,omitempty"`
	Catalog   []CatalogGroup `json:"catalog"`
	Omitted   int            `json:"omitted,omitempty"`
}

// Overview returns the project summary and a compact catalog: overview and
// architecture entries with summaries, every other entry as id and title,
// until the budget is spent.
func (e *Engine) Overview(ctx context.Context, budget int) (*OverviewResult, error) {
	if err := e.load(); err != nil {
		return nil, err
	}
	if budget == 0 {
		budget = DefaultOverviewBudget
	}
	res := &OverviewResult{Project: e.Info(ctx), Knowledge: e.counts(ctx)}
	used := 120
	var rest []*Item
	for _, it := range e.items {
		if it.Err != nil {
			continue
		}
		if it.Entry.Kind == knowledge.KindOverview || it.Entry.Kind == knowledge.KindArchitecture {
			r := e.ref(ctx, it, true)
			used += index.EstimateTokens(r.Title+r.Summary) + 12
			res.Intro = append(res.Intro, r)
			continue
		}
		rest = append(rest, it)
	}
	groups := map[knowledge.Kind]*CatalogGroup{}
	for _, k := range knowledge.Kinds {
		if k.Kind == knowledge.KindOverview || k.Kind == knowledge.KindArchitecture {
			continue
		}
		for _, it := range rest {
			if it.Entry.Kind != k.Kind {
				continue
			}
			cost := index.EstimateTokens(it.ID+it.Entry.Title) + 6
			if budget > 0 && used+cost > budget {
				res.Omitted++
				continue
			}
			used += cost
			g := groups[k.Kind]
			if g == nil {
				res.Catalog = append(res.Catalog, CatalogGroup{Kind: k.Kind})
				g = &res.Catalog[len(res.Catalog)-1]
				groups[k.Kind] = g
			}
			g.Entries = append(g.Entries, e.ref(ctx, it, false))
		}
	}
	return res, nil
}

// SearchOptions controls Search.
type SearchOptions struct {
	Query string
	Kinds []knowledge.Kind
	// Path restricts results to entries that cite or cover this file or
	// directory. With an empty query it lists them by relevance to the path.
	Path     string
	Limit    int
	Budget   int
	Sections int
}

// SearchHit is one ranked entry.
type SearchHit struct {
	EntryRef
	Score        float64            `json:"score"`
	Sections     []index.SectionHit `json:"sections,omitempty"`
	StaleSources []string           `json:"staleSources,omitempty"`
}

// SearchResult lists hits.
type SearchResult struct {
	Query     string      `json:"query,omitempty"`
	Path      string      `json:"path,omitempty"`
	Hits      []SearchHit `json:"hits"`
	Total     int         `json:"total"`
	Truncated bool        `json:"truncated,omitempty"`
}

// Search ranks entries for a query and/or a path.
func (e *Engine) Search(ctx context.Context, o SearchOptions) (*SearchResult, error) {
	if err := e.load(); err != nil {
		return nil, err
	}
	o.Query = strings.TrimSpace(o.Query)
	if o.Query == "" && o.Path == "" {
		return nil, &Error{Code: CodeInvalidInput, Msg: "give a query, --path, or both"}
	}
	if o.Limit <= 0 {
		o.Limit = DefaultSearchLimit
	}
	if o.Budget == 0 {
		o.Budget = DefaultSearchBudget
	}
	if o.Sections == 0 {
		o.Sections = 2
	}
	var p string
	if o.Path != "" {
		c, err := fsx.Clean(o.Path)
		if err != nil {
			return nil, &Error{Code: CodeInvalidInput, Msg: err.Error()}
		}
		p = c
	}
	kinds := map[knowledge.Kind]bool{}
	for _, k := range o.Kinds {
		if !k.Valid() {
			return nil, &Error{Code: CodeInvalidInput, Msg: fmt.Sprintf("unknown kind %q", k)}
		}
		kinds[k] = true
	}
	keep := func(d *index.Doc) bool {
		if len(kinds) > 0 && !kinds[d.Entry.Kind] {
			return false
		}
		return p == "" || coverage(d.Entry, p) > 0
	}
	var hits []index.Hit
	if o.Query != "" {
		hits = e.searchIndex().Search(o.Query, keep)
	} else {
		for _, it := range e.items {
			if it.Err == nil {
				d := &index.Doc{Entry: it.Entry, Sections: it.Sections}
				if keep(d) {
					hits = append(hits, index.Hit{Doc: d, Score: float64(coverage(it.Entry, p))})
				}
			}
		}
		sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	}
	res := &SearchResult{Query: o.Query, Path: p, Total: len(hits), Hits: []SearchHit{}}
	used := 40
	for _, h := range hits {
		if len(res.Hits) >= o.Limit {
			res.Truncated = true
			break
		}
		it := e.byID[h.Doc.Entry.ID]
		sh := SearchHit{EntryRef: e.ref(ctx, it, true), Score: round(h.Score)}
		if o.Query != "" {
			sh.Sections = index.MatchSections(h.Doc, o.Query, o.Sections)
		}
		if sh.Freshness == evidence.Stale {
			sh.StaleSources = e.Freshness(ctx, it).StaleSources()
		}
		cost := sh.Cost()
		if o.Budget > 0 && used+cost > o.Budget {
			// A search always returns at least the first hit, but the output
			// is still cut: its snippets are dropped and `truncated` reports
			// it, so a caller can tell that the budget changed the answer.
			res.Truncated = true
			if len(res.Hits) > 0 {
				break
			}
			sh.Sections = nil
			cost = sh.Cost()
		}
		used += cost
		res.Hits = append(res.Hits, sh)
	}
	return res, nil
}

// Cost estimates the tokens a hit adds to search output.
func (h SearchHit) Cost() int {
	n := index.EstimateTokens(h.ID+h.Title+h.Summary) + 16
	for _, s := range h.Sections {
		n += index.EstimateTokens(s.Heading+s.Snippet) + 8
	}
	return n + 4*len(h.StaleSources)
}

func round(f float64) float64 {
	v, _ := strconv.ParseFloat(strconv.FormatFloat(f, 'f', 3, 64), 64)
	return v
}

// coverage scores how directly an entry concerns path p (file or
// directory): 3 cites it, 2 its scope covers it, 1 it cites something under
// it, 0 unrelated.
func coverage(e *knowledge.Entry, p string) int {
	best := 0
	for _, sp := range e.SourcePaths() {
		switch {
		case sp == p:
			return 3
		case strings.HasPrefix(sp, p+"/") || p == ".":
			best = max(best, 1)
		}
	}
	if len(e.Scope) > 0 && (fsx.MatchAny(e.Scope, p) || fsx.MatchAny(e.Scope, p+"/x")) {
		best = max(best, 2)
	}
	for _, g := range e.Scope {
		if strings.HasPrefix(staticPrefix(g), p+"/") {
			best = max(best, 1)
		}
	}
	return best
}

// staticPrefix returns the part of a glob before its first wildcard.
func staticPrefix(g string) string {
	g = strings.TrimPrefix(g, "/")
	i := strings.IndexAny(g, "*?[{")
	if i < 0 {
		return g
	}
	return path.Dir(g[:i] + "x")
}

// SectionInfo is a table-of-contents line.
type SectionInfo struct {
	Anchor  string `json:"anchor"`
	Heading string `json:"heading"`
	Level   int    `json:"level"`
	Tokens  int    `json:"tokens"`
}

// ReadOptions controls Read.
type ReadOptions struct {
	// Section is a heading anchor; "" reads the whole body.
	Section string
	// Budget caps the content in estimated tokens (0 = default, <0 = none).
	Budget int
	// NoDrift skips scanning the full repository file inventory for scope
	// drift (freshness and cited sources are still verified).
	NoDrift bool
}

// ReadResult is an entry or one of its sections.
type ReadResult struct {
	EntryRef
	Managed      bool                    `json:"managed"`
	Tags         []string                `json:"tags,omitempty"`
	Scope        []string                `json:"scope,omitempty"`
	Related      []string                `json:"related,omitempty"`
	Origin       *knowledge.Origin       `json:"origin,omitempty"`
	StaleSources []string                `json:"staleSources,omitempty"`
	Sources      []evidence.SourceStatus `json:"sources,omitempty"`
	Drift        *evidence.Drift         `json:"drift,omitempty"`
	Sections     []SectionInfo           `json:"sections"`
	Section      string                  `json:"section,omitempty"`
	Content      string                  `json:"content"`
	Truncated    bool                    `json:"truncated,omitempty"`
	Next         string                  `json:"next,omitempty"`
}

// SplitRef splits "id#anchor".
func SplitRef(ref string) (id, anchor string) {
	id, anchor, _ = strings.Cut(strings.TrimSpace(ref), "#")
	return id, anchor
}

// EditableResult is an entry in the form its author submits.
type EditableResult struct {
	ID        string         `json:"id"`
	Freshness evidence.State `json:"freshness"`
	Managed   bool           `json:"managed"`
	// Entry is the complete entry file (header and body) without the stamps
	// submit computes; edit it and submit it again.
	Entry string `json:"entry"`
}

// Editable returns an entry ready to be edited and resubmitted (see
// evidence.Editable).
func (e *Engine) Editable(ctx context.Context, id string) (*EditableResult, error) {
	it, err := e.Item(id)
	if err != nil {
		return nil, err
	}
	data, err := knowledge.Render(evidence.Editable(it.Entry))
	if err != nil {
		return nil, err
	}
	return &EditableResult{ID: id, Freshness: e.Freshness(ctx, it).State, Managed: it.Entry.Managed, Entry: string(data)}, nil
}

// Read returns an entry body or one section, within the budget. When the
// content does not fit, whole sections are returned in order and Next names
// the first section left out.
func (e *Engine) Read(ctx context.Context, id string, o ReadOptions) (*ReadResult, error) {
	it, err := e.Item(id)
	if err != nil {
		return nil, err
	}
	if o.Budget == 0 {
		o.Budget = DefaultReadBudget
	}
	var f evidence.Freshness
	if o.NoDrift {
		f = e.FreshnessSources(it)
	} else {
		f = e.Freshness(ctx, it)
	}
	en := it.Entry
	res := &ReadResult{
		EntryRef: e.ref(ctx, it, true),
		Managed:  en.Managed, Tags: en.Tags, Scope: en.Scope, Related: en.Related, Origin: en.Origin,
		StaleSources: f.StaleSources(), Sources: f.Sources, Drift: f.Drift, Section: o.Section,
		Sections: []SectionInfo{},
	}
	for _, s := range it.Sections {
		if s.Anchor == "" {
			continue
		}
		res.Sections = append(res.Sections, SectionInfo{Anchor: s.Anchor, Heading: s.Heading, Level: s.Level, Tokens: index.EstimateTokens(s.Text)})
	}
	var parts []knowledge.Section
	if o.Section != "" {
		var found *knowledge.Section
		for i := range it.Sections {
			if it.Sections[i].Anchor == o.Section {
				found = &it.Sections[i]
				break
			}
		}
		if found == nil {
			return nil, &Error{Code: CodeNotFound, Msg: fmt.Sprintf("entry %s has no section %q", id, o.Section), Hint: "see the sections list: rwiki read " + id + " --toc"}
		}
		// The section plus its subsections, split so the budget can stop
		// between them.
		for _, s := range it.Sections {
			if s.StartLine >= found.StartLine && s.StartLine <= found.EndLine {
				parts = append(parts, s)
			}
		}
	} else {
		parts = it.Sections
	}
	res.Content, res.Truncated, res.Next = fit(parts, o.Budget)
	return res, nil
}

// fit concatenates non-overlapping section heads in order until the budget
// is reached. Sections overlap (a section includes its subsections), so each
// part contributes only the lines up to the next part's start.
func fit(parts []knowledge.Section, budget int) (string, bool, string) {
	var b strings.Builder
	used := 0
	for i, s := range parts {
		text := s.Text
		if i+1 < len(parts) && parts[i+1].StartLine <= s.EndLine {
			n := parts[i+1].StartLine - s.StartLine
			lines := strings.SplitN(text, "\n", n+1)
			if len(lines) > n {
				lines = lines[:n]
			}
			text = strings.Join(lines, "\n")
		}
		cost := index.EstimateTokens(text)
		if budget > 0 && used+cost > budget {
			if i == 0 {
				// Even the first part is too big: cut it at a line.
				cut := cutToBudget(text, budget)
				b.WriteString(cut)
				next := ""
				if i+1 < len(parts) {
					next = parts[i+1].Anchor
				}
				return b.String(), true, next
			}
			return strings.TrimRight(b.String(), "\n"), true, s.Anchor
		}
		used += cost
		b.WriteString(text)
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n"), false, ""
}

func cutToBudget(text string, budget int) string {
	var b strings.Builder
	used := 0
	for _, l := range strings.Split(text, "\n") {
		c := index.EstimateTokens(l) + 1
		if used+c > budget {
			break
		}
		used += c
		b.WriteString(l)
		b.WriteString("\n")
	}
	return b.String() + "[… truncated; raise --budget to read more]"
}

// SourcesOptions controls Sources.
type SourcesOptions struct {
	// Show includes the cited text at its current location.
	Show bool
	// Diff includes the change since the entry was written for changed
	// sources (git only).
	Diff   bool
	Budget int
}

// SourceInfo is one source with optional evidence text.
type SourceInfo struct {
	evidence.SourceStatus
	Excerpt string `json:"excerpt,omitempty"`
	Diff    string `json:"diff,omitempty"`
}

// SourcesResult lists an entry's evidence.
type SourcesResult struct {
	ID        string            `json:"id"`
	Freshness evidence.State    `json:"freshness"`
	Basis     knowledge.Basis   `json:"basis"`
	Origin    *knowledge.Origin `json:"origin,omitempty"`
	Sources   []SourceInfo      `json:"sources"`
	Drift     *evidence.Drift   `json:"drift,omitempty"`
	Truncated bool              `json:"truncated,omitempty"`
	// Omitted lists the sources whose excerpt or diff did not fit the budget.
	Omitted []string `json:"omitted,omitempty"`
}

// Sources reports where an entry's claims come from and whether each source
// is unchanged, optionally with the cited text and the diff since writing.
// A file's diff is attached once, to its first changed source.
func (e *Engine) Sources(ctx context.Context, id string, o SourcesOptions) (*SourcesResult, error) {
	it, err := e.Item(id)
	if err != nil {
		return nil, err
	}
	if o.Budget == 0 {
		o.Budget = DefaultSourcesBudget
	}
	f := e.Freshness(ctx, it)
	res := &SourcesResult{ID: id, Freshness: f.State, Basis: it.Entry.Basis, Origin: it.Entry.Origin, Drift: f.Drift, Sources: []SourceInfo{}}
	used := 0
	diffs := map[string]string{} // computed once per file
	shown := map[string]bool{}   // files whose diff is already in the result
	for _, st := range f.Sources {
		si := SourceInfo{SourceStatus: st}
		if o.Show && st.Path != "" && st.State != evidence.SourceMissing && st.State != evidence.SourceExcluded {
			si.Excerpt = e.excerpt(st)
		}
		if o.Diff && (st.State == evidence.SourceChanged || st.State == evidence.SourceMissing) && !shown[st.Path] {
			d, ok := diffs[st.Path]
			if !ok {
				d = e.sourceDiff(ctx, it.Entry, st.Path)
				diffs[st.Path] = d
			}
			si.Diff = d
		}
		cost := index.EstimateTokens(si.Excerpt+si.Diff) + 10
		if o.Budget > 0 && used+cost > o.Budget && (si.Excerpt != "" || si.Diff != "") {
			si.Excerpt, si.Diff = "", ""
			res.Truncated = true
			res.Omitted = append(res.Omitted, st.Ref)
			cost = 10
		}
		if si.Diff != "" {
			shown[st.Path] = true
		}
		used += cost
		res.Sources = append(res.Sources, si)
	}
	return res, nil
}

// excerpt returns the cited lines at their current position, numbered;
// whole-file sources return the first 40 lines.
func (e *Engine) excerpt(st evidence.SourceStatus) string {
	text, err := e.Root.ReadText(st.Path)
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimSuffix(string(fsx.Normalize([]byte(text))), "\n"), "\n")
	from, to := 1, min(len(lines), 40)
	if !st.Current.IsZero() {
		from, to = st.Current.From, min(st.Current.To, len(lines))
	} else if !st.Lines.IsZero() {
		from, to = st.Lines.From, min(st.Lines.To, len(lines))
	}
	if from < 1 || from > len(lines) {
		return ""
	}
	var b strings.Builder
	for i := from; i <= to; i++ {
		fmt.Fprintf(&b, "%d\t%s\n", i, lines[i-1])
	}
	if st.Lines.IsZero() && to < len(lines) {
		fmt.Fprintf(&b, "… (%d more lines)\n", len(lines)-to)
	}
	return b.String()
}

// sourceDiff is the diff of one cited file since the entry was written. The
// path comes from an untrusted entry, so it must name a policy-allowed
// regular file (or nothing) on both sides: a directory, or a path that was a
// directory at the commit, would pull every file below it, excluded ones
// included, into the diff.
func (e *Engine) sourceDiff(ctx context.Context, en *knowledge.Entry, p string) string {
	if e.P.Git == nil || en.Origin == nil || en.Origin.Commit == "" || !e.P.Git.CommitExists(ctx, en.Origin.Commit) {
		return ""
	}
	if _, err := e.Root.Check(p); err != nil {
		return ""
	}
	gp := p
	if rr := e.P.RelRoot(); rr != "" {
		gp = rr + "/" + p
	}
	exists := false
	if info, err := e.Root.Stat(p); err == nil {
		if !info.Mode().IsRegular() {
			return ""
		}
		exists = true
	} else if !errors.Is(err, fs.ErrNotExist) {
		return ""
	}
	switch e.P.Git.TypeAt(ctx, en.Origin.Commit, gp) {
	case "blob":
	case "":
		if !exists {
			return ""
		}
	default:
		return ""
	}
	d, err := e.P.Git.Diff(ctx, en.Origin.Commit, 12000, gp)
	if err != nil {
		return ""
	}
	return d
}
