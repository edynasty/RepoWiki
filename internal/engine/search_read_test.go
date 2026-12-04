package engine_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/knowledge"
)

func knowledgeFixture() []*knowledge.Entry {
	doc := func(id string, kind knowledge.Kind, title, summary, body string, sources ...knowledge.Source) *knowledge.Entry {
		e := entryWith(id, kind, title, summary, body, sources...)
		e.Basis = knowledge.BasisDocumented
		return e
	}
	return []*knowledge.Entry{
		doc("overview", knowledge.KindOverview, "Project overview", "What the project is.", "# Overview\nA small project.\n## Layout\n- src\n", knowledge.Source{Path: "README.md"}),
		doc("architecture", knowledge.KindArchitecture, "Architecture", "How the parts fit.", "# Architecture\nThe parser drives everything. See `src/parser.go:1-7`.", knowledge.Source{Path: "README.md"}),
		entryWith("modules/parser", knowledge.KindModule, "Parser", "Parsing pipeline", "# Lexing\nTokenises input.\n## Parsing\nUses `src/parser.go:3-7` to parse.\n## Errors\nReports problems.", knowledge.Source{Path: "src/parser.go", Lines: knowledge.Lines{From: 6, To: 7}}),
		entryWith("modules/store", knowledge.KindModule, "Store", "Knowledge storage", "# Persistence\nEntries live on disk.", knowledge.Source{Path: "src/store.go"}),
		entryWith("testing", knowledge.KindTesting, "Testing", "How to test.", "# Tests\nRun `go test ./...`.", knowledge.Source{Path: "src/parser_test.go"}),
		func() *knowledge.Entry {
			e := entryWith("troubleshooting/slow", knowledge.KindTroubleshooting, "Slow parse", "Performance issue.", "# Cause\nThe lexer is naive.", knowledge.Source{Path: "src/parser.go", Lines: knowledge.Lines{From: 1, To: 2}})
			e.Basis = knowledge.BasisInferred
			return e
		}(),
		doc("decisions/0001-choice", knowledge.KindDecision, "Decision: choose Go", "Why Go.", "# Context\nWe chose Go.", knowledge.Source{Path: "docs/adr/0001-choice.md"}),
	}
}

func fixtureEngine(t *testing.T) *engine.Engine {
	t.Helper()
	e, _ := newPlainEngine(t, projectFiles)
	res := submit(t, e, engine.SubmitOptions{}, knowledgeFixture()...)
	if !res.Published {
		t.Fatalf("fixture publication = %+v", res)
	}
	return e
}

func TestSearchRankingFiltersAndBudget(t *testing.T) {
	e := fixtureEngine(t)
	ctx := context.Background()
	res, err := e.Search(ctx, engine.SearchOptions{Query: "parser"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Hits) == 0 || res.Hits[0].ID != "modules/parser" {
		t.Fatalf("hits = %+v, want modules/parser first", res.Hits)
	}
	if res.Hits[0].Freshness != evidence.Fresh {
		t.Errorf("freshness = %q", res.Hits[0].Freshness)
	}
	found := false
	for _, s := range res.Hits[0].Sections {
		if s.Anchor == "parsing" {
			found = true
		}
	}
	if !found {
		t.Errorf("sections = %+v, want the parsing section", res.Hits[0].Sections)
	}
	if res.Total != len(res.Hits) {
		t.Errorf("Total = %d, want %d", res.Total, len(res.Hits))
	}

	res, err = e.Search(ctx, engine.SearchOptions{Query: "parser", Limit: 1})
	if err != nil {
		t.Fatalf("Search limit: %v", err)
	}
	if len(res.Hits) != 1 || !res.Truncated {
		t.Errorf("limit = %d truncated=%v, want 1/true", len(res.Hits), res.Truncated)
	}

	res, err = e.Search(ctx, engine.SearchOptions{Query: "parser", Kinds: []knowledge.Kind{knowledge.KindModule}})
	if err != nil {
		t.Fatalf("Search kinds: %v", err)
	}
	for _, h := range res.Hits {
		if h.Kind != knowledge.KindModule {
			t.Errorf("hit %s kind = %s", h.ID, h.Kind)
		}
	}
	if _, err := e.Search(ctx, engine.SearchOptions{Query: "parser", Kinds: []knowledge.Kind{"bogus"}}); engine.CodeOf(err) != engine.CodeInvalidInput {
		t.Errorf("invalid kind error = %v", err)
	}

	res, err = e.Search(ctx, engine.SearchOptions{Query: "parser", Budget: 40})
	if err != nil {
		t.Fatalf("Search budget: %v", err)
	}
	if !res.Truncated || len(res.Hits) == 0 {
		t.Errorf("budget = %d truncated=%v", len(res.Hits), res.Truncated)
	}

	if _, err := e.Search(ctx, engine.SearchOptions{}); engine.CodeOf(err) != engine.CodeInvalidInput {
		t.Errorf("empty search error = %v", err)
	}
	if _, err := e.Search(ctx, engine.SearchOptions{Path: "../x"}); engine.CodeOf(err) != engine.CodeInvalidInput {
		t.Errorf("traversal path error = %v", err)
	}
}

func TestSearchByPath(t *testing.T) {
	e := fixtureEngine(t)
	ctx := context.Background()
	res, err := e.Search(ctx, engine.SearchOptions{Path: "src/parser.go"})
	if err != nil {
		t.Fatalf("Search path: %v", err)
	}
	if len(res.Hits) == 0 {
		t.Fatal("no hits for a cited path")
	}
	var ids []string
	for _, h := range res.Hits {
		ids = append(ids, h.ID)
		if h.Score < 3 {
			t.Errorf("hit %s score = %v, want a direct citation to rank 3", h.ID, h.Score)
		}
	}
	if !contains(ids, "modules/parser") || !contains(ids, "architecture") {
		t.Errorf("hits = %v", ids)
	}
	// A directory covered by scope ranks entries that cover it.
	res, err = e.Search(ctx, engine.SearchOptions{Path: "src"})
	if err != nil {
		t.Fatalf("Search dir: %v", err)
	}
	if len(res.Hits) == 0 {
		t.Fatal("no hits for a directory containing cited files")
	}
	// A query plus path keeps only entries that concern the path.
	res, err = e.Search(ctx, engine.SearchOptions{Query: "parser", Path: "src/store.go"})
	if err != nil {
		t.Fatalf("Search path+query: %v", err)
	}
	for _, h := range res.Hits {
		if h.ID != "modules/store" {
			t.Errorf("hit %s does not concern src/store.go", h.ID)
		}
	}
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func TestReadWholeSectionAndBudget(t *testing.T) {
	e := fixtureEngine(t)
	ctx := context.Background()
	res, err := e.Read(ctx, "modules/parser", engine.ReadOptions{Budget: -1})
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if res.Truncated {
		t.Errorf("budget -1 truncated: %+v", res)
	}
	if !strings.Contains(res.Content, "Tokenises input.") || !strings.Contains(res.Content, "src/parser.go:3-7") || !strings.Contains(res.Content, "Reports problems.") {
		t.Errorf("content = %q", res.Content)
	}
	if len(res.Sections) != 3 {
		t.Errorf("sections = %+v, want 3", res.Sections)
	}

	res, err = e.Read(ctx, "modules/parser", engine.ReadOptions{Section: "parsing"})
	if err != nil {
		t.Fatalf("Read section: %v", err)
	}
	if !strings.Contains(res.Content, "Parsing") || !strings.Contains(res.Content, "src/parser.go:3-7") {
		t.Errorf("section content = %q", res.Content)
	}
	if strings.Contains(res.Content, "Tokenises input.") || strings.Contains(res.Content, "Reports problems.") {
		t.Errorf("section read leaked sibling text: %q", res.Content)
	}

	res, err = e.Read(ctx, "modules/parser", engine.ReadOptions{Section: "lexing"})
	if err != nil {
		t.Fatalf("Read parent section: %v", err)
	}
	if !strings.Contains(res.Content, "Tokenises input.") || !strings.Contains(res.Content, "Reports problems.") {
		t.Errorf("parent section did not include subsections: %q", res.Content)
	}

	if _, err := e.Read(ctx, "modules/parser", engine.ReadOptions{Section: "nope"}); engine.CodeOf(err) != engine.CodeNotFound {
		t.Errorf("missing section error = %v", err)
	}

	res, err = e.Read(ctx, "modules/parser", engine.ReadOptions{Budget: 1})
	if err != nil {
		t.Fatalf("Read tiny budget: %v", err)
	}
	if !res.Truncated || res.Next != "parsing" {
		t.Errorf("tiny budget: truncated=%v next=%q content=%q", res.Truncated, res.Next, res.Content)
	}
	if !strings.Contains(res.Content, "truncated") {
		t.Errorf("tiny budget content = %q, want a truncation marker", res.Content)
	}

	if _, err := e.Read(ctx, "modules/missing", engine.ReadOptions{}); engine.CodeOf(err) != engine.CodeNotFound {
		t.Errorf("missing entry error = %v", err)
	}
}

func TestItemSuggestions(t *testing.T) {
	e := fixtureEngine(t)
	_, err := e.Item("modules/parsr")
	if engine.CodeOf(err) != engine.CodeNotFound {
		t.Fatalf("Item error = %v", err)
	}
	var ee *engine.Error
	if asError(err, &ee); ee.Hint == "" || !strings.Contains(ee.Hint, "modules/parser") {
		t.Errorf("hint = %q, want a suggestion", ee.Hint)
	}
	_, err = e.Item("zzzzzzzzzzzzzz")
	if asError(err, &ee); !strings.Contains(ee.Hint, "rwiki overview") {
		t.Errorf("far-miss hint = %q", ee.Hint)
	}
}

func asError(err error, target **engine.Error) bool {
	for err != nil {
		if e, ok := err.(*engine.Error); ok {
			*target = e
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

func TestSourcesExcerptDiffAndBudget(t *testing.T) {
	files := map[string]string{
		"README.md": "# Readme\n",
		"src/a.go":  "one\ntwo\nthree\nfour\nfive\n",
		"src/b.go":  "b1\nb2\n",
	}
	e, dir := newEngine(t, files)
	entry := entryWith("modules/evidence", knowledge.KindModule, "Evidence", "Sources.", "Body.",
		knowledge.Source{Path: "src/a.go", Lines: knowledge.Lines{From: 2, To: 3}},
		knowledge.Source{Path: "src/b.go"})
	submit(t, e, engine.SubmitOptions{}, entry)
	ctx := context.Background()

	res, err := e.Sources(ctx, "modules/evidence", engine.SourcesOptions{Show: true})
	if err != nil {
		t.Fatalf("Sources: %v", err)
	}
	if res.Freshness != evidence.Fresh {
		t.Errorf("freshness = %q", res.Freshness)
	}
	if len(res.Sources) != 2 {
		t.Fatalf("sources = %+v", res.Sources)
	}
	if !strings.Contains(res.Sources[0].Excerpt, "2\ttwo") || !strings.Contains(res.Sources[0].Excerpt, "3\tthree") {
		t.Errorf("excerpt = %q", res.Sources[0].Excerpt)
	}
	if !strings.Contains(res.Sources[1].Excerpt, "1\tb1") {
		t.Errorf("whole-file excerpt = %q", res.Sources[1].Excerpt)
	}

	// An uncommitted edit makes the entry stale and shows up as a diff.
	if err := os.WriteFile(filepath.Join(dir, "src", "a.go"), []byte("one\ntwo\nTHREE\nfour\nfive\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.Reset()
	res, err = e.Sources(ctx, "modules/evidence", engine.SourcesOptions{Show: true, Diff: true})
	if err != nil {
		t.Fatalf("Sources after edit: %v", err)
	}
	if res.Freshness != evidence.Stale || res.Sources[0].State != evidence.SourceChanged {
		t.Errorf("state = %q source = %+v", res.Freshness, res.Sources[0])
	}
	if res.Sources[0].Diff == "" || !strings.Contains(res.Sources[0].Diff, "THREE") {
		t.Errorf("diff = %q", res.Sources[0].Diff)
	}
	if res.Sources[0].Excerpt == "" {
		t.Errorf("no excerpt for a changed source")
	}

	// A tight budget drops excerpts and marks the result truncated.
	res, err = e.Sources(ctx, "modules/evidence", engine.SourcesOptions{Show: true, Diff: true, Budget: 20})
	if err != nil {
		t.Fatalf("Sources budget: %v", err)
	}
	if !res.Truncated {
		t.Errorf("budget did not truncate: %+v", res)
	}
	if res.Sources[0].Excerpt != "" || res.Sources[0].Diff != "" {
		t.Errorf("first source was not truncated: %+v", res.Sources[0])
	}
	if !contains(res.Omitted, "src/a.go:2-3") {
		t.Errorf("omitted = %v, want the dropped source named", res.Omitted)
	}

	// A deleted source is missing and has no excerpt; the diff shows the loss.
	if err := os.Remove(filepath.Join(dir, "src", "b.go")); err != nil {
		t.Fatal(err)
	}
	e.Reset()
	res, err = e.Sources(ctx, "modules/evidence", engine.SourcesOptions{Show: true, Diff: true})
	if err != nil {
		t.Fatalf("Sources after delete: %v", err)
	}
	if res.Freshness != evidence.Stale {
		t.Errorf("freshness = %q, want stale", res.Freshness)
	}
	if res.Sources[1].State != evidence.SourceMissing || res.Sources[1].Excerpt != "" {
		t.Errorf("deleted source = %+v", res.Sources[1])
	}
	if res.Sources[1].Diff == "" {
		t.Errorf("no diff for a deleted source")
	}

	if _, err := e.Sources(ctx, "modules/missing", engine.SourcesOptions{}); engine.CodeOf(err) != engine.CodeNotFound {
		t.Errorf("missing entry error = %v", err)
	}
}

// A file cited several times is diffed once: the same hunks repeated for every
// changed citation would spend the budget on copies.
func TestSourcesDiffOncePerFile(t *testing.T) {
	e, dir := newEngine(t, map[string]string{"src/a.go": "a1\na2\na3\na4\na5\na6\n"})
	submit(t, e, engine.SubmitOptions{}, entryWith("modules/a", knowledge.KindModule, "A", "A.",
		"Starts at `src/a.go:1-2` and ends at `src/a.go:5-6`."))
	if err := os.WriteFile(filepath.Join(dir, "src", "a.go"), []byte("A1\na2\na3\na4\na5\nA6\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.Reset()
	res, err := e.Sources(context.Background(), "modules/a", engine.SourcesOptions{Diff: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Sources) != 2 || res.Sources[0].State != evidence.SourceChanged || res.Sources[1].State != evidence.SourceChanged {
		t.Fatalf("sources = %+v", res.Sources)
	}
	if !strings.Contains(res.Sources[0].Diff, "+A1") || !strings.Contains(res.Sources[0].Diff, "+A6") {
		t.Errorf("first diff = %q", res.Sources[0].Diff)
	}
	if res.Sources[1].Diff != "" || res.Truncated {
		t.Errorf("second citation of the same file repeats the diff: %+v", res)
	}
}

// The editable form is what an author submits: editing a body citation edits
// the evidence, and submitting it unedited changes nothing.
func TestEditableRoundTrip(t *testing.T) {
	e, _ := newPlainEngine(t, map[string]string{
		"src/a.go": "a1\na2\na3\na4\na5\na6\n",
		"src/b.go": "b\n",
	})
	ctx := context.Background()
	submit(t, e, engine.SubmitOptions{}, entryWith("modules/a", knowledge.KindModule, "A", "A.",
		"Reads `src/a.go:2-3`, then `src/a.go:5-6`.", knowledge.Source{Path: "src/b.go"}))

	ed, err := e.Editable(ctx, "modules/a")
	if err != nil {
		t.Fatal(err)
	}
	for _, stamp := range []string{"hash:", "anchor:", "origin:", "scope_state:"} {
		if strings.Contains(ed.Entry, stamp) {
			t.Errorf("editable entry contains %s:\n%s", stamp, ed.Entry)
		}
	}
	parsed, err := knowledge.Parse([]byte(ed.Entry))
	if err != nil {
		t.Fatalf("editable entry does not parse: %v", err)
	}
	if len(parsed.Sources) != 1 || parsed.Sources[0].Path != "src/b.go" {
		t.Errorf("header sources = %+v, want only the one the body does not cite", parsed.Sources)
	}

	if res := submit(t, e, engine.SubmitOptions{}, parsed); res.Items[0].Action != "unchanged" {
		t.Errorf("unedited resubmission: %+v", res.Items[0])
	}

	// Submit stamps the entry it is given; edit a fresh copy as a file would be.
	if parsed, err = knowledge.Parse([]byte(ed.Entry)); err != nil {
		t.Fatal(err)
	}
	parsed.Body = "Reads `src/a.go:2-4`."
	if res := submit(t, e, engine.SubmitOptions{}, parsed); res.Items[0].Action != "updated" {
		t.Fatalf("edited resubmission: %+v", res.Items[0])
	}
	src, err := e.Sources(ctx, "modules/a", engine.SourcesOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var refs []string
	for _, s := range src.Sources {
		refs = append(refs, s.Ref)
	}
	if strings.Join(refs, " ") != "src/b.go src/a.go:2-4" {
		t.Errorf("sources after editing the body = %v, want the header source and the new citation only", refs)
	}
}

// A body citation that cannot be stamped is reported on its body line, not
// as an index into sources the author never wrote.
func TestBodyCitationIssuesNameTheLine(t *testing.T) {
	e, _ := newPlainEngine(t, map[string]string{"src/a.go": "a1\na2\n"})
	res, err := e.Submit(context.Background(), []*knowledge.Entry{entryWith("modules/a", knowledge.KindModule, "A", "A.",
		"First line.\n\nSee `src/a.go:1-2` and `src/a.go:7-9`.")}, engine.SubmitOptions{})
	if err != nil && engine.CodeOf(err) != engine.CodeValidation {
		t.Fatal(err)
	}
	if res == nil || len(res.Items) != 1 || res.Items[0].Action != "rejected" {
		t.Fatalf("result = %+v", res)
	}
	var found bool
	for _, is := range res.Items[0].Issues {
		if is.Code == knowledge.CodeSourceLines {
			found = true
			if is.Field != "body" || !strings.HasPrefix(is.Message, "line 3: citation src/a.go:7-9") {
				t.Errorf("issue = %+v", is)
			}
		}
	}
	if !found {
		t.Errorf("no %s issue: %+v", knowledge.CodeSourceLines, res.Items[0].Issues)
	}
}

func TestSearchReportsStaleSources(t *testing.T) {
	files := map[string]string{"src/a.go": "one\ntwo\nthree\n"}
	e, dir := newPlainEngine(t, files)
	submit(t, e, engine.SubmitOptions{}, entryWith("modules/stale", knowledge.KindModule, "Stale", "S", "Uses `src/a.go:1-3`.", knowledge.Source{Path: "src/a.go", Lines: knowledge.Lines{From: 1, To: 3}}))
	if err := os.WriteFile(filepath.Join(dir, "src", "a.go"), []byte("one\nTWO\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.Reset()
	res, err := e.Search(context.Background(), engine.SearchOptions{Query: "stale"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Hits) == 0 {
		t.Fatal("no hits")
	}
	hit := res.Hits[0]
	if hit.Freshness != evidence.Stale || len(hit.StaleSources) != 1 || hit.StaleSources[0] != "src/a.go:1-3" {
		t.Errorf("hit = %+v", hit)
	}
}

func TestOverview(t *testing.T) {
	e := fixtureEngine(t)
	ctx := context.Background()
	res, err := e.Overview(ctx, 0)
	if err != nil {
		t.Fatalf("Overview: %v", err)
	}
	if res.Knowledge.Total != len(knowledgeFixture()) || res.Knowledge.Fresh != res.Knowledge.Total {
		t.Errorf("counts = %+v", res.Knowledge)
	}
	var intro []string
	for _, r := range res.Intro {
		intro = append(intro, r.ID)
		if r.Summary == "" {
			t.Errorf("intro %s has no summary", r.ID)
		}
	}
	if !contains(intro, "overview") || !contains(intro, "architecture") {
		t.Errorf("intro = %v", intro)
	}
	var kinds []knowledge.Kind
	for _, g := range res.Catalog {
		kinds = append(kinds, g.Kind)
		if len(g.Entries) == 0 {
			t.Errorf("empty catalog group %s", g.Kind)
		}
	}
	if strings.Join(kindStrings(kinds), ",") != "module,decision,testing,troubleshooting" {
		t.Errorf("catalog kinds = %v", kinds)
	}
	if res.Omitted != 0 {
		t.Errorf("omitted = %d with no budget", res.Omitted)
	}

	res, err = e.Overview(ctx, 60)
	if err != nil {
		t.Fatalf("Overview small budget: %v", err)
	}
	if res.Omitted == 0 {
		t.Errorf("small budget omitted nothing: %+v", res)
	}
	if len(res.Intro) == 0 {
		t.Errorf("intro entries were dropped with a small budget")
	}
}

func kindStrings(kinds []knowledge.Kind) []string {
	out := make([]string, len(kinds))
	for i, k := range kinds {
		out[i] = string(k)
	}
	return out
}

// TestSearchTinyBudgetReportsTruncation is review C26: a budget too small
// for the first hit still returns it, but the cut must be visible.
func TestSearchTinyBudgetReportsTruncation(t *testing.T) {
	e, _ := newPlainEngine(t, map[string]string{"src/widget.go": "one\ntwo\nthree\n"})
	ctx := context.Background()
	submit(t, e, engine.SubmitOptions{},
		entryWith("modules/widget", knowledge.KindModule, "Widget", "Widget jobs.",
			"## Widget\nWidgets work.\n## Other\nMore.", knowledge.Source{Path: "src/widget.go", Lines: knowledge.Lines{From: 1, To: 3}}))
	res, err := e.Search(ctx, engine.SearchOptions{Query: "widget", Budget: 1})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Hits) != 1 || !res.Truncated {
		t.Fatalf("tiny budget: hits=%d truncated=%v", len(res.Hits), res.Truncated)
	}
	if len(res.Hits[0].Sections) != 0 {
		t.Errorf("budget-cut hit kept sections: %+v", res.Hits[0].Sections)
	}
}
