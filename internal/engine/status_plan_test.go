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
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func TestResetClearsFreshnessCache(t *testing.T) {
	e, dir := newPlainEngine(t, projectFiles)
	ctx := context.Background()
	submit(t, e, engine.SubmitOptions{}, entryWith("modules/cache", knowledge.KindModule, "Cache", "S", "Body.", knowledge.Source{Path: "src/store.go"}))
	it1, err := e.Item("modules/cache")
	if err != nil {
		t.Fatal(err)
	}
	if f := e.Freshness(ctx, it1); f.State != evidence.Fresh {
		t.Fatalf("initial freshness = %+v", f)
	}
	if err := os.WriteFile(filepath.Join(dir, "src", "store.go"), []byte("package src\n\nfunc Changed() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The same Item keeps its cached result for the checker's lifetime.
	if f := e.Freshness(ctx, it1); f.State != evidence.Fresh {
		t.Error("the cached item was re-evaluated")
	}
	e.Reset()
	it2, err := e.Item("modules/cache")
	if err != nil {
		t.Fatal(err)
	}
	if f := e.Freshness(ctx, it2); f.State != evidence.Stale {
		t.Errorf("after Reset freshness = %+v, want stale", f)
	}
}

func TestStatusReportsUncommittedChanges(t *testing.T) {
	files := map[string]string{"src/a.go": "one\ntwo\nthree\n"}
	e, dir := newEngine(t, files)
	ctx := context.Background()
	submit(t, e, engine.SubmitOptions{}, entryWith("modules/a", knowledge.KindModule, "A", "S", "Uses `src/a.go:1-3`.", knowledge.Source{Path: "src/a.go", Lines: knowledge.Lines{From: 1, To: 3}}))
	st, err := e.Status(ctx)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if len(st.Stale) != 0 || len(st.Uncommitted) != 0 || st.Dirty != 0 {
		t.Errorf("clean status = %+v", st)
	}
	if st.Knowledge.Fresh != 1 || st.Knowledge.Total != 1 {
		t.Errorf("counts = %+v", st.Knowledge)
	}

	if err := os.WriteFile(filepath.Join(dir, "src", "a.go"), []byte("one\nTWO\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.Reset()
	st, err = e.Status(ctx)
	if err != nil {
		t.Fatalf("Status after edit: %v", err)
	}
	if len(st.Stale) != 1 || st.Stale[0].ID != "modules/a" {
		t.Errorf("stale = %+v", st.Stale)
	}
	if !contains(st.Uncommitted, "modules/a") {
		t.Errorf("uncommitted = %v, want modules/a", st.Uncommitted)
	}
	if st.Dirty < 1 {
		t.Errorf("dirty = %d", st.Dirty)
	}
	if !strings.Contains(strings.Join(st.Next, " "), "rwiki update") {
		t.Errorf("next = %v", st.Next)
	}

	// Committing the change clears the uncommitted signal but not staleness:
	// freshness is content-based, not history-based.
	testenv.Git(t, dir, "commit", "-qam", "change")
	e.Reset()
	st, err = e.Status(ctx)
	if err != nil {
		t.Fatalf("Status after commit: %v", err)
	}
	if len(st.Stale) != 1 {
		t.Errorf("stale after commit = %+v", st.Stale)
	}
	if len(st.Uncommitted) != 0 || st.Dirty != 0 {
		t.Errorf("committed status still reports dirty work: %+v", st)
	}
}

func TestStatusInvalidAndUnknown(t *testing.T) {
	e, _ := newPlainEngine(t, projectFiles)
	ctx := context.Background()
	submit(t, e, engine.SubmitOptions{}, entryWith("modules/ok", knowledge.KindModule, "OK", "S", "Body.", knowledge.Source{Path: "src/store.go"}))

	unhashed := &knowledge.Entry{
		ID: "modules/unhashed", Kind: knowledge.KindModule, Title: "Unhashed", Summary: "S",
		Basis: knowledge.BasisInferred, Body: "Body.", Sources: []knowledge.Source{{Path: "src/store.go"}},
	}
	raw, err := knowledge.Render(unhashed)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []struct{ name, content string }{
		{"modules/unhashed.md", string(raw)},
		{"modules/broken.md", "this is not an entry"},
		{"Bad Name.md", "also not an entry"},
	} {
		if err := os.WriteFile(filepath.Join(e.P.KnowledgeDir(), f.name), []byte(f.content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	e.Reset()
	st, err := e.Status(ctx)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if !contains(st.Unknown, "modules/unhashed") {
		t.Errorf("unknown = %v", st.Unknown)
	}
	var invalidIDs []string
	for _, inv := range st.Invalid {
		invalidIDs = append(invalidIDs, inv.ID)
	}
	if !contains(invalidIDs, "modules/broken") || !contains(invalidIDs, "Bad Name.md") {
		t.Errorf("invalid = %v", invalidIDs)
	}
	if st.Knowledge.Invalid != 2 {
		t.Errorf("invalid count = %d, want a parse failure plus a bad file name", st.Knowledge.Invalid)
	}
	if _, err := e.Item("modules/broken"); engine.CodeOf(err) != engine.CodeInvalidEntry {
		t.Errorf("Item(broken) = %v", err)
	}
}

func TestVerify(t *testing.T) {
	e := fixtureEngine(t)
	ctx := context.Background()
	res, err := e.Verify(ctx, nil)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if res.Checked != len(knowledgeFixture()) || res.Errors != 0 || res.Warnings != 0 {
		t.Errorf("clean verify = %+v", res)
	}
	if res.Counts.Total != len(knowledgeFixture()) {
		t.Errorf("counts = %+v", res.Counts)
	}

	// Corrupt and unhashed files are integrity problems; a bad file name too.
	unhashed := &knowledge.Entry{
		ID: "modules/unhashed", Kind: knowledge.KindModule, Title: "U", Summary: "S",
		Basis: knowledge.BasisInferred, Body: "Body.", Sources: []knowledge.Source{{Path: "src/store.go"}},
	}
	raw, err := knowledge.Render(unhashed)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []struct{ name, content string }{
		{"modules/unhashed.md", string(raw)},
		{"modules/broken.md", "garbage"},
		{"Bad Name.md", "garbage"},
	} {
		if err := os.WriteFile(filepath.Join(e.P.KnowledgeDir(), f.name), []byte(f.content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	e.Reset()
	res, err = e.Verify(ctx, nil)
	if err != nil {
		t.Fatalf("Verify after damage: %v", err)
	}
	codes := map[string]bool{}
	for _, is := range res.Issues {
		codes[is.Code] = true
	}
	for _, want := range []string{knowledge.CodeParse, knowledge.CodeIDPath, knowledge.CodeUnhashed} {
		if !codes[want] {
			t.Errorf("issues missing %s: %+v", want, res.Issues)
		}
	}
	if res.Errors < 2 || res.Warnings < 1 {
		t.Errorf("errors=%d warnings=%d", res.Errors, res.Warnings)
	}
	if !contains(unknownIDs(res.Unknown), "modules/unhashed") {
		t.Errorf("unknown = %+v", res.Unknown)
	}
	if got, err := e.Verify(ctx, []string{"modules/parser"}); err != nil || got.Checked != 1 || got.Errors != 0 {
		t.Errorf("Verify(one) = %+v, %v", got, err)
	}
	if _, err := e.Verify(ctx, []string{"modules/none"}); engine.CodeOf(err) != engine.CodeNotFound {
		t.Errorf("Verify(missing id) = %v", err)
	}

	// Staleness is reported separately and is not an integrity error.
	e2 := fixtureEngine(t)
	if err := os.WriteFile(filepath.Join(e2.P.Root, "src", "parser.go"), []byte("package src\n\n// Changed comment.\nfunc Lexer() {}\n\n// Parser parses.\nfunc Parser2() {}\n\nfunc helper() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e2.Reset()
	res, err = e2.Verify(ctx, nil)
	if err != nil {
		t.Fatalf("Verify stale: %v", err)
	}
	if res.Errors != 0 {
		t.Errorf("staleness counted as integrity errors: %+v", res.Issues)
	}
	var stale []string
	for _, s := range res.Stale {
		stale = append(stale, s.ID)
	}
	if !contains(stale, "modules/parser") {
		t.Errorf("stale = %v, want modules/parser", stale)
	}
}

func unknownIDs(states []engine.EntryState) []string {
	var out []string
	for _, s := range states {
		out = append(out, s.ID)
	}
	return out
}

func TestPlanAndSummary(t *testing.T) {
	e, dir := newPlainEngine(t, projectFiles)
	ctx := context.Background()
	submit(t, e, engine.SubmitOptions{},
		entryWith("modules/tracked", knowledge.KindModule, "Tracked", "S", "Body.", knowledge.Source{Path: "src/store.go"}))
	submit(t, e, engine.SubmitOptions{Curated: true},
		entryWith("lessons/curated", knowledge.KindLesson, "Curated", "S", "Body.", knowledge.Source{Path: "src/parser.go"}))

	files, err := e.ProjectFiles(ctx)
	if err != nil {
		t.Fatalf("ProjectFiles: %v", err)
	}
	found := false
	for _, f := range files {
		if f.Path == "src/parser.go" && f.Size > 0 {
			found = true
		}
	}
	if !found {
		t.Errorf("ProjectFiles = %v", files)
	}

	// The curated entry is stale after src/parser.go changes, but without
	// --all it is not planned.
	if err := os.WriteFile(filepath.Join(dir, "src", "parser.go"), []byte("package src\n\nfunc Lexer() {}\n\nfunc Lexer2() {}\n\nfunc Parser() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.Reset()
	res, err := e.Plan(ctx, false)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	for _, task := range res.Tasks {
		if task.ID == "lessons/curated" {
			t.Errorf("curated entry planned without --all: %+v", task)
		}
	}
	if s := engine.Summary(res); s.Stale != 0 {
		t.Errorf("summary stale = %d, want 0 (only create tasks)", s.Stale)
	}

	res, err = e.Plan(ctx, true)
	if err != nil {
		t.Fatalf("Plan all: %v", err)
	}
	var refresh *int
	for i, task := range res.Tasks {
		if task.ID == "lessons/curated" {
			if task.Action != "refresh" || len(task.Stale) == 0 {
				t.Errorf("curated task = %+v", task)
			}
			refresh = &i
		}
	}
	if refresh == nil {
		t.Fatalf("curated refresh missing: %+v", res.Tasks)
	}
	if s := engine.Summary(res); s.Stale < 1 || s.Missing < 1 {
		t.Errorf("summary = %+v", s)
	}
	if res.Coverage.CodeFiles == 0 {
		t.Errorf("coverage = %+v", res.Coverage)
	}
}

// TestVerifyResolvesRelocatedCitations is review C05: a cited block that
// only moved is fresh for retrieval, so verify must resolve it at its
// anchor-found lines instead of failing the stale recorded range.
func TestVerifyResolvesRelocatedCitations(t *testing.T) {
	e, dir := newPlainEngine(t, map[string]string{"src/move.go": "one\ntwo\nthree\nfour\nFIVE\n"})
	ctx := context.Background()
	submit(t, e, engine.SubmitOptions{},
		entryWith("lessons/move", knowledge.KindLesson, "Move", "A moved block.",
			"See `src/move.go:5`.",
			knowledge.Source{Path: "src/move.go", Lines: knowledge.Lines{From: 5, To: 5}}))

	// Lines are removed above the cited line; its text and anchor stay.
	if err := os.WriteFile(filepath.Join(dir, "src", "move.go"), []byte("one\nFIVE\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.Reset()
	ctx = context.Background()
	src, err := e.Sources(ctx, "lessons/move", engine.SourcesOptions{})
	if err != nil {
		t.Fatalf("Sources: %v", err)
	}
	if src.Freshness != evidence.Fresh || len(src.Sources) != 1 || src.Sources[0].State != evidence.SourceMoved {
		t.Fatalf("freshness = %q sources = %+v, want fresh/moved", src.Freshness, src.Sources)
	}
	if src.Sources[0].Current.String() != "2" {
		t.Errorf("current = %q, want 2", src.Sources[0].Current.String())
	}
	res, err := e.Verify(ctx, nil)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if res.Errors != 0 || len(res.Stale) != 0 {
		t.Errorf("relocation is an integrity error: errors=%d stale=%+v issues=%+v", res.Errors, res.Stale, res.Issues)
	}
	for _, is := range res.Issues {
		if is.Code == knowledge.CodeSourceLines || is.Code == knowledge.CodeCitation {
			t.Errorf("relocated citation rejected: %+v", is)
		}
	}
}

// TestVerifyMissingEvidenceIsStale is review C06: evidence that resolved
// once and then disappeared is staleness, not an integrity error, whether
// it was recorded as a header source or as a folded body citation.
func TestVerifyMissingEvidenceIsStale(t *testing.T) {
	e, dir := newPlainEngine(t, map[string]string{
		"src/head.go": "a\nb\nc\n",
		"src/line.go": "x\ny\n",
	})
	ctx := context.Background()
	submit(t, e, engine.SubmitOptions{},
		entryWith("modules/head", knowledge.KindModule, "Head", "Whole-file source.",
			"Body.", knowledge.Source{Path: "src/head.go"}),
		entryWith("modules/line", knowledge.KindModule, "Line", "Inline range.",
			"Uses `src/line.go:1-2`.", knowledge.Source{Path: "src/line.go", Lines: knowledge.Lines{From: 1, To: 2}}))
	for _, p := range []string{"src/head.go", "src/line.go"} {
		if err := os.Remove(filepath.Join(dir, p)); err != nil {
			t.Fatal(err)
		}
	}
	e.Reset()
	res, err := e.Verify(ctx, nil)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	var stale []string
	for _, s := range res.Stale {
		stale = append(stale, s.ID)
	}
	if res.Errors != 0 || !contains(stale, "modules/head") || !contains(stale, "modules/line") {
		t.Errorf("errors=%d stale=%v issues=%+v, want both stale and no errors", res.Errors, stale, res.Issues)
	}
	for _, is := range res.Issues {
		if is.Code == knowledge.CodeCitation || is.Code == knowledge.CodeSourceLines || is.Code == knowledge.CodeSourceMissing {
			t.Errorf("missing evidence reported as an integrity error: %+v", is)
		}
	}
}

func TestRelatedResolverAcceptsProgressiveCatalogIDs(t *testing.T) {
	testenv.Isolate(t)
	e, _ := newPlainEngine(t, projectFiles)
	ctx := context.Background()
	st := observe.NewWorktreeStore(e.P.Home, filepath.Base(e.P.StateDir()))
	if err := st.WriteCatalog(observe.CatalogPlan{
		Language: "zh-CN",
		Complete: true,
		Nodes: []observe.CatalogNode{
			{ID: "overview", Level: 0, Order: 1, Title: "项目总览", Kind: "overview"},
			{ID: "core-runtime", Level: 0, Order: 2, Title: "核心运行时", Kind: "module", Scope: []string{"/src/"}},
		},
	}); err != nil {
		t.Fatalf("WriteCatalog: %v", err)
	}
	ov := entryWith("overview", knowledge.KindOverview, "项目总览", "Summary.", "See `src/store.go`.", knowledge.Source{Path: "src/store.go"})
	ov.Related = []string{"core-runtime"}
	res, err := e.Submit(ctx, []*knowledge.Entry{ov}, engine.SubmitOptions{})
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	for _, it := range res.Items {
		for _, is := range it.Issues {
			if is.Code == knowledge.CodeRelated {
				t.Fatalf("unexpected CodeRelated warning for catalog node: %+v", is)
			}
		}
	}
}
