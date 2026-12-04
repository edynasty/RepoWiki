package engine_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/project"
	"github.com/edynasty/RepoWiki/internal/store"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func isolateGit(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
}

// newEngine opens an initialized engine over a throwaway git project.
func newEngine(t *testing.T, files map[string]string) (*engine.Engine, string) {
	t.Helper()
	testenv.Isolate(t)
	isolateGit(t)
	dir := testenv.GitProject(t, files)
	return testenv.Open(t, dir), dir
}

// newPlainEngine is newEngine for tests that do not need git history. It is
// much cheaper than creating a repository per test.
func newPlainEngine(t *testing.T, files map[string]string) (*engine.Engine, string) {
	t.Helper()
	testenv.Isolate(t)
	isolateGit(t)
	dir := testenv.PlainProject(t, files)
	return testenv.Open(t, dir), dir
}

func submit(t *testing.T, e *engine.Engine, o engine.SubmitOptions, entries ...*knowledge.Entry) *engine.SubmitResult {
	t.Helper()
	res, err := e.Submit(context.Background(), entries, o)
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	return res
}

func issueCodes(res *engine.SubmitResult) map[string]knowledge.Severity {
	codes := map[string]knowledge.Severity{}
	if res == nil {
		return codes
	}
	for _, item := range res.Items {
		for _, is := range item.Issues {
			codes[is.Code] = is.Severity
		}
	}
	return codes
}

func entryWith(id string, kind knowledge.Kind, title, summary, body string, sources ...knowledge.Source) *knowledge.Entry {
	return &knowledge.Entry{
		ID: id, Kind: kind, Title: title, Summary: summary, Body: body,
		Basis: knowledge.BasisSource, Sources: sources,
	}
}

var projectFiles = map[string]string{
	"README.md":               "# Project\n\nA small project.\n",
	"go.mod":                  "module example.com/sample\n\ngo 1.21\n",
	"docs/adr/0001-choice.md": "# ADR 1\n\nWe chose Go.\n",
	"src/parser.go":           "package src\n\n// Lexer tokenises.\nfunc Lexer() {}\n\n// Parser parses.\nfunc Parser() {}\n\nfunc helper() {}\n",
	"src/store.go":            "package src\n\nfunc Store() {}\n",
	"src/parser_test.go":      "package src\n\nimport \"testing\"\n\nfunc TestParser(t *testing.T) {}\n",
}

func TestSubmitLifecycle(t *testing.T) {
	e, dir := newEngine(t, projectFiles)
	first := entryWith("modules/core", knowledge.KindModule, "Core", "Core module.", "See `src/parser.go:6-7`.")
	res := submit(t, e, engine.SubmitOptions{By: "agent"}, first)
	if !res.Published || res.Publication == "" {
		t.Fatalf("result = %+v, want a publication", res)
	}
	if item := res.Items[0]; item.Action != "created" || item.Sources != 1 || item.Freshness != evidence.Fresh {
		t.Errorf("item = %+v", res.Items[0])
	}
	it, err := e.Item("modules/core")
	if err != nil {
		t.Fatalf("Item: %v", err)
	}
	if !it.Entry.Managed {
		t.Error("a default submission must be managed")
	}
	if it.Entry.Origin == nil || it.Entry.Origin.By != "agent" || it.Entry.Origin.Commit == "" || it.Entry.Origin.At == "" {
		t.Errorf("origin = %+v", it.Entry.Origin)
	}
	if it.Entry.Sources[0].Hash == "" || it.Entry.Sources[0].Anchor == "" {
		t.Errorf("source not stamped: %+v", it.Entry.Sources)
	}

	again := entryWith("modules/core", knowledge.KindModule, "Core", "Core module.", "See `src/parser.go:6-7`.")
	res = submit(t, e, engine.SubmitOptions{By: "agent"}, again)
	if res.Published || res.Items[0].Action != "unchanged" {
		t.Errorf("identical resubmission = %+v published=%v", res.Items, res.Published)
	}

	updated := entryWith("modules/core", knowledge.KindModule, "Core", "A better summary.", "See `src/parser.go:6-7`.")
	res = submit(t, e, engine.SubmitOptions{By: "agent"}, updated)
	if !res.Published || res.Items[0].Action != "updated" {
		t.Errorf("update = %+v", res.Items)
	}
	if it, _ := e.Item("modules/core"); it.Entry.Summary != "A better summary." || it.Entry.Origin.By != "agent" {
		t.Errorf("stored entry = %+v", it.Entry)
	}

	res = submit(t, e, engine.SubmitOptions{DryRun: true},
		entryWith("modules/dry", knowledge.KindModule, "Dry", "Dry run.", "Body.", knowledge.Source{Path: "src/store.go"}))
	if res.Published || res.Items[0].Action != "created" {
		t.Errorf("dry run = %+v", res)
	}
	if _, err := e.Item("modules/dry"); engine.CodeOf(err) != engine.CodeNotFound {
		t.Errorf("dry run published an entry: %v", err)
	}

	tampered := entryWith("modules/hash", knowledge.KindModule, "Hash", "Hash check.", "Body.",
		knowledge.Source{Path: "src/store.go", Hash: "deadbeef", Anchor: "bogus"})
	submit(t, e, engine.SubmitOptions{}, tampered)
	it, _ = e.Item("modules/hash")
	if it.Entry.Sources[0].Hash != fsx.HashBytes([]byte(projectFiles["src/store.go"])) || it.Entry.Sources[0].Anchor != "" {
		t.Errorf("submitted hash/anchor were retained: %+v", it.Entry.Sources)
	}

	info := e.Info(context.Background())
	if info.Root != dir || !info.Initialized || info.Language != "en" || info.Branch != "main" || info.Head == "" {
		t.Errorf("Info = %+v", info)
	}
}

func TestSubmitRejectsInvalidEntries(t *testing.T) {
	e, _ := newPlainEngine(t, projectFiles)
	cases := []struct {
		name   string
		entry  *knowledge.Entry
		wanted string
	}{
		{"bad-kind", entryWith("modules/x", "bogus", "X", "S", "Body."), knowledge.CodeKind},
		{"bad-id", entryWith("Bad", knowledge.KindModule, "X", "S", "Body."), knowledge.CodeID},
		{"no-summary", entryWith("modules/x", knowledge.KindModule, "X", "", "Body."), knowledge.CodeSummary},
		{"empty-body", entryWith("modules/x", knowledge.KindModule, "X", "S", " "), knowledge.CodeBody},
		{"no-source", entryWith("modules/x", knowledge.KindModule, "X", "S", "Body."), knowledge.CodeSourceRequired},
	}
	badBasis := entryWith("modules/x", knowledge.KindModule, "X", "S", "Body.")
	badBasis.Basis = "guess"
	cases = append(cases, struct {
		name   string
		entry  *knowledge.Entry
		wanted string
	}{"bad-basis", badBasis, knowledge.CodeBasis})

	for _, c := range cases {
		res, err := e.Submit(context.Background(), []*knowledge.Entry{c.entry}, engine.SubmitOptions{})
		if err == nil || engine.CodeOf(err) != engine.CodeValidation || res.Published {
			t.Errorf("%s: result = %+v, err = %v", c.name, res, err)
			continue
		}
		if _, ok := issueCodes(res)[c.wanted]; !ok {
			t.Errorf("%s: issues = %v, want %s", c.name, res.Items[0].Issues, c.wanted)
		}
	}
	good := entryWith("modules/good", knowledge.KindModule, "Good", "S", "Body.", knowledge.Source{Path: "src/store.go"})
	bad := entryWith("modules/bad", knowledge.KindModule, "", "S", "Body.")
	if res, err := e.Submit(context.Background(), []*knowledge.Entry{good, bad}, engine.SubmitOptions{}); err == nil || res.Published {
		t.Fatalf("mixed submission = %v, %+v", err, res)
	}
	if e.Store.Exists("modules/good") {
		t.Error("a valid entry was published alongside a rejected one")
	}
}

func TestSubmitConfirmedNeedsFlag(t *testing.T) {
	e, _ := newPlainEngine(t, projectFiles)
	for _, allow := range []bool{false, true} {
		confirmed := entryWith("modules/confirmed", knowledge.KindModule, "Confirmed", "S", "Body.",
			knowledge.Source{Path: "src/store.go"})
		confirmed.Basis = knowledge.BasisConfirmed
		res, err := e.Submit(context.Background(), []*knowledge.Entry{confirmed}, engine.SubmitOptions{AllowConfirmed: allow})
		if !allow {
			if err == nil || engine.CodeOf(err) != engine.CodeValidation {
				t.Fatalf("confirmed without the flag: err=%v", err)
			}
			if _, ok := issueCodes(res)[knowledge.CodeBasis]; !ok {
				t.Errorf("issues = %v, want basis_invalid", res.Items[0].Issues)
			}
			continue
		}
		if err != nil || !res.Published {
			t.Fatalf("confirmed with the flag: %v, %+v", err, res)
		}
	}
}

func TestSubmitReadHashes(t *testing.T) {
	e, _ := newPlainEngine(t, projectFiles)
	ctx := context.Background()
	read := fsx.HashBytes([]byte(projectFiles["src/parser.go"]))
	entry := func() *knowledge.Entry {
		return entryWith("modules/readhash", knowledge.KindModule, "Read hash", "S", "Body.",
			knowledge.Source{Path: "src/parser.go", Lines: knowledge.Lines{From: 1, To: 2}})
	}
	res, err := e.Submit(ctx, []*knowledge.Entry{entry()}, engine.SubmitOptions{ReadHashes: map[string]string{"src/parser.go": read}})
	if err != nil || !res.Published {
		t.Fatalf("matching read hash: %v, %+v", err, res)
	}
	// The file changed after it was read: the submission would claim a
	// freshness its author never saw.
	res, err = e.Submit(ctx, []*knowledge.Entry{entry()}, engine.SubmitOptions{ReadHashes: map[string]string{"src/parser.go": "0000"}})
	if err == nil || engine.CodeOf(err) != engine.CodeValidation {
		t.Fatalf("stale read hash: %v", err)
	}
	if _, ok := issueCodes(res)[engine.CodeSourceChanged]; !ok {
		t.Errorf("issues = %v, want source_changed", res.Items[0].Issues)
	}
}

func TestSubmitIfMatch(t *testing.T) {
	e, _ := newPlainEngine(t, projectFiles)
	ctx := context.Background()
	id := "modules/ifmatch"
	submit(t, e, engine.SubmitOptions{}, entryWith(id, knowledge.KindModule, "Match", "v1", "Body.", knowledge.Source{Path: "src/store.go"}))
	rev := e.Store.CurrentRevision(id)
	if rev == "" {
		t.Fatal("no current revision")
	}
	// A write based on the current revision wins.
	res, err := e.Submit(ctx, []*knowledge.Entry{
		entryWith(id, knowledge.KindModule, "Match", "v2", "Body.", knowledge.Source{Path: "src/store.go"}),
	}, engine.SubmitOptions{IfMatch: map[string]string{id: rev}})
	if err != nil || !res.Published {
		t.Fatalf("matching IfMatch: %v, %+v", err, res)
	}
	// Another write based on the same (now old) revision loses.
	res, err = e.Submit(ctx, []*knowledge.Entry{
		entryWith(id, knowledge.KindModule, "Match", "v3", "Body.", knowledge.Source{Path: "src/store.go"}),
	}, engine.SubmitOptions{IfMatch: map[string]string{id: rev}})
	if !errors.Is(err, store.ErrConflict) || res.Published {
		t.Fatalf("stale IfMatch = %v, %+v", err, res)
	}
	if engine.CodeOf(err) != engine.CodeConflict {
		t.Errorf("code = %q, want conflict", engine.CodeOf(err))
	}
	if it, _ := e.Item(id); it.Entry.Summary != "v2" {
		t.Errorf("summary = %q, want the winning v2", it.Entry.Summary)
	}
	// A conditional create requires absence.
	newID := "modules/new"
	res, err = e.Submit(ctx, []*knowledge.Entry{
		entryWith(newID, knowledge.KindModule, "New", "S", "Body.", knowledge.Source{Path: "src/store.go"}),
	}, engine.SubmitOptions{IfMatch: map[string]string{newID: ""}})
	if err != nil || !res.Published {
		t.Fatalf("conditional create: %v, %+v", err, res)
	}
	_, err = e.Submit(ctx, []*knowledge.Entry{
		entryWith(newID, knowledge.KindModule, "New", "Other", "Body.", knowledge.Source{Path: "src/store.go"}),
	}, engine.SubmitOptions{IfMatch: map[string]string{newID: ""}})
	if !errors.Is(err, store.ErrConflict) {
		t.Errorf("conditional create over an existing entry = %v", err)
	}
}

func TestSubmitCuratedSemantics(t *testing.T) {
	e, _ := newPlainEngine(t, projectFiles)
	ctx := context.Background()
	id := "lessons/x"
	res := submit(t, e, engine.SubmitOptions{Curated: true},
		entryWith(id, knowledge.KindLesson, "Lesson", "S", "Body.", knowledge.Source{Path: "src/store.go"}))
	if !res.Published {
		t.Fatalf("curated create = %+v", res)
	}
	if it, _ := e.Item(id); it.Entry.Managed {
		t.Error("a curated submission was stored as managed")
	}
	// Replacing a curated entry needs --force.
	_, err := e.Submit(ctx, []*knowledge.Entry{
		entryWith(id, knowledge.KindLesson, "Lesson", "new", "Body.", knowledge.Source{Path: "src/store.go"}),
	}, engine.SubmitOptions{})
	if err == nil || engine.CodeOf(err) != engine.CodeValidation {
		t.Fatalf("overwriting curated without force = %v", err)
	}
	res, err = e.Submit(ctx, []*knowledge.Entry{
		entryWith(id, knowledge.KindLesson, "Lesson", "new", "Body.", knowledge.Source{Path: "src/store.go"}),
	}, engine.SubmitOptions{Force: true})
	if err != nil || !res.Published {
		t.Fatalf("forced overwrite = %v, %+v", err, res)
	}
	if it, _ := e.Item(id); it.Entry.Managed || it.Entry.Summary != "new" {
		t.Errorf("forced overwrite changed management: %+v", it.Entry)
	}
	// A managed entry can be rewritten without force; opting into Curated on
	// an update does not turn it unmanaged.
	managed := entryWith("modules/managed", knowledge.KindModule, "Managed", "S", "Body.", knowledge.Source{Path: "src/store.go"})
	submit(t, e, engine.SubmitOptions{}, managed)
	res = submit(t, e, engine.SubmitOptions{Curated: true},
		entryWith("modules/managed", knowledge.KindModule, "Managed", "new", "Body.", knowledge.Source{Path: "src/store.go"}))
	if !res.Published {
		t.Fatalf("managed update = %+v", res)
	}
	if it, _ := e.Item("modules/managed"); !it.Entry.Managed {
		t.Error("an update flipped a managed entry to curated")
	}

	// A person's submission is curated (attribution is not permission to
	// rewrite): --by human protects the entry like --curated does.
	humanID := "lessons/human"
	res = submit(t, e, engine.SubmitOptions{By: "human"},
		entryWith(humanID, knowledge.KindLesson, "Human lesson", "S", "Body.", knowledge.Source{Path: "src/store.go"}))
	if !res.Published {
		t.Fatalf("human create = %+v", res)
	}
	if it, _ := e.Item(humanID); it.Entry.Managed || it.Entry.Origin.By != "human" {
		t.Errorf("human submission: managed=%v origin=%+v", it.Entry.Managed, it.Entry.Origin)
	}
	// An identical resubmission changes nothing, so it needs no --force.
	res = submit(t, e, engine.SubmitOptions{By: "human"},
		entryWith(humanID, knowledge.KindLesson, "Human lesson", "S", "Body.", knowledge.Source{Path: "src/store.go"}))
	if res.Published || res.Items[0].Action != "unchanged" {
		t.Errorf("identical human resubmission = %+v", res.Items[0])
	}
	_, err = e.Submit(ctx, []*knowledge.Entry{
		entryWith(humanID, knowledge.KindLesson, "Human lesson", "new", "Body.", knowledge.Source{Path: "src/store.go"}),
	}, engine.SubmitOptions{By: "human"})
	if err == nil || engine.CodeOf(err) != engine.CodeValidation {
		t.Fatalf("overwriting a human entry = %v", err)
	}
}

func TestSubmitDuplicateIDsAndRelatedWarning(t *testing.T) {
	e, _ := newPlainEngine(t, projectFiles)
	ctx := context.Background()
	a := entryWith("modules/dup", knowledge.KindModule, "A", "S", "Body.", knowledge.Source{Path: "src/store.go"})
	b := entryWith("modules/dup", knowledge.KindModule, "B", "S", "Body.", knowledge.Source{Path: "src/store.go"})
	c := entryWith("modules/other", knowledge.KindModule, "C", "S", "Body.", knowledge.Source{Path: "src/store.go"})
	res, err := e.Submit(ctx, []*knowledge.Entry{a, b, c}, engine.SubmitOptions{})
	if err == nil || engine.CodeOf(err) != engine.CodeValidation {
		t.Fatalf("duplicate submission = %v", err)
	}
	if _, ok := issueCodes(res)[knowledge.CodeDuplicate]; !ok {
		t.Errorf("issues = %v, want id_duplicate", res.Items)
	}
	if e.Store.Exists("modules/other") {
		t.Error("nothing should be published with duplicate ids")
	}

	related := entryWith("modules/related", knowledge.KindModule, "Rel", "S", "Body.", knowledge.Source{Path: "src/store.go"})
	related.Related = []string{"modules/does-not-exist"}
	res = submit(t, e, engine.SubmitOptions{}, related)
	if !res.Published {
		t.Fatalf("a related warning must not reject: %+v", res)
	}
	if sev := issueCodes(res)[knowledge.CodeRelated]; sev != knowledge.Warning {
		t.Errorf("related issues = %+v, want a warning", res.Items[0].Issues)
	}

	// Links to entries the plan will create are expected while a knowledge
	// base is being built: no warning at submit or verify time.
	planned := entryWith("modules/planned-link", knowledge.KindModule, "Planned", "S", "Body.", knowledge.Source{Path: "src/store.go"})
	planned.Related = []string{"overview", "architecture"}
	res = submit(t, e, engine.SubmitOptions{}, planned)
	if _, ok := issueCodes(res)[knowledge.CodeRelated]; ok {
		t.Errorf("links to planned entries warned: %+v", res.Items[0].Issues)
	}
	v, err := e.Verify(ctx, []string{"modules/planned-link"})
	if err != nil {
		t.Fatal(err)
	}
	for _, is := range v.Issues {
		if is.Code == knowledge.CodeRelated {
			t.Errorf("verify warned about a planned link: %+v", is)
		}
	}
}

func TestDelete(t *testing.T) {
	e, _ := newPlainEngine(t, projectFiles)
	ctx := context.Background()
	submit(t, e, engine.SubmitOptions{}, entryWith("modules/a", knowledge.KindModule, "A", "S", "Body.", knowledge.Source{Path: "src/store.go"}))
	submit(t, e, engine.SubmitOptions{Curated: true}, entryWith("lessons/b", knowledge.KindLesson, "B", "S", "Body.", knowledge.Source{Path: "src/store.go"}))

	if _, err := e.Delete(ctx, []string{"modules/never"}, false); engine.CodeOf(err) != engine.CodeNotFound {
		t.Errorf("delete missing = %v", err)
	}
	if _, err := e.Delete(ctx, []string{"lessons/b"}, false); engine.CodeOf(err) != engine.CodeConflict {
		t.Errorf("delete curated without force = %v", err)
	}
	if _, err := e.Delete(ctx, []string{"lessons/b"}, true); err != nil {
		t.Errorf("forced delete curated = %v", err)
	}
	if _, err := e.Item("lessons/b"); engine.CodeOf(err) != engine.CodeNotFound {
		t.Errorf("curated entry survived: %v", err)
	}
	if _, err := e.Delete(ctx, []string{"modules/a"}, false); err != nil {
		t.Errorf("delete managed = %v", err)
	}
	if _, err := e.Item("modules/a"); engine.CodeOf(err) != engine.CodeNotFound {
		t.Errorf("managed entry survived: %v", err)
	}
	if _, err := e.Delete(ctx, nil, false); err != nil {
		t.Errorf("delete nothing = %v", err)
	}
}

func TestCodeOf(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"nil", nil, ""},
		{"engine", &engine.Error{Code: engine.CodeInvalidInput}, engine.CodeInvalidInput},
		{"project", project.ErrNotInitialized, engine.CodeNotInitialized},
		{"wrapped-project", errors.Join(project.ErrNotInitialized), engine.CodeNotInitialized},
		{"store-missing", store.ErrNotFound, engine.CodeNotFound},
		{"store-busy", store.ErrBusy, engine.CodeBusy},
		{"store-conflict", store.ErrConflict, engine.CodeConflict},
		{"unknown", errors.New("boom"), engine.CodeInternal},
	}
	for _, c := range cases {
		if got := engine.CodeOf(c.err); got != c.want {
			t.Errorf("%s: CodeOf = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestOpenUninitializedProject(t *testing.T) {
	testenv.Isolate(t)
	dir := testenv.PlainProject(t, map[string]string{"a.txt": "a"})
	p, err := project.Discover(context.Background(), dir)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	e, err := engine.OpenProject(p)
	if err != nil {
		t.Fatalf("OpenProject: %v", err)
	}
	defer e.Close()
	ctx := context.Background()
	st, err := e.Status(ctx)
	if err != nil || st.Project.Initialized {
		t.Fatalf("Status = %+v, %v", st, err)
	}
	if len(st.Next) == 0 || !strings.Contains(strings.Join(st.Next, " "), "rwiki init") {
		t.Errorf("Status.Next = %v", st.Next)
	}
	if _, err := e.Overview(ctx, 0); engine.CodeOf(err) != engine.CodeNotInitialized {
		t.Errorf("Overview error = %v", err)
	}
	if _, err := e.Search(ctx, engine.SearchOptions{Query: "x"}); engine.CodeOf(err) != engine.CodeNotInitialized {
		t.Errorf("Search error = %v", err)
	}
}

func TestParseSubmission(t *testing.T) {
	e, _ := newPlainEngine(t, projectFiles)
	_ = e
	markdown, err := knowledge.Render(entryWith("overview", knowledge.KindOverview, "Overview", "S", "Body.", knowledge.Source{Path: "README.md"}))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := engine.ParseSubmission(markdown)
	if err != nil || len(entries) != 1 || entries[0].ID != "overview" {
		t.Fatalf("markdown = %+v, %v", entries, err)
	}
	obj := `{"id":"modules/j","kind":"module","title":"J","summary":"S","basis":"inferred","body":"Body"}`
	entries, err = engine.ParseSubmission([]byte(obj))
	if err != nil || len(entries) != 1 || entries[0].Body != "Body" {
		t.Fatalf("object = %+v, %v", entries, err)
	}
	entries, err = engine.ParseSubmission([]byte("[" + obj + "]"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("array = %+v, %v", entries, err)
	}
	entries, err = engine.ParseSubmission([]byte(`{"entries":[` + obj + `]}`))
	if err != nil || len(entries) != 1 {
		t.Fatalf("wrapper = %+v, %v", entries, err)
	}
	// Review C13: whitespace after the brace used to defeat the key scan.
	spaced := "{" + strings.Repeat(" ", 65) + `"entries":[` + obj + `]}`
	entries, err = engine.ParseSubmission([]byte(spaced))
	if err != nil || len(entries) != 1 || entries[0].ID != "modules/j" {
		t.Fatalf("spaced wrapper = %+v, %v", entries, err)
	}
	entries, err = engine.ParseSubmission([]byte(" \n\t" + `{"entries":[` + obj + `]}` + "\n "))
	if err != nil || len(entries) != 1 {
		t.Fatalf("surrounding whitespace wrapper = %+v, %v", entries, err)
	}
	for _, bad := range []string{"", "not an entry", `{"id":`, `{"id":"x","bogus":1}`, `{"entries":[{"id":1}]}`,
		// Exactly one complete JSON value: trailing text is not ignored.
		obj + "\nnot json", obj + ` {"id":"second"}`,
		// A null element is not an entry; it used to be skipped silently.
		`[null]`, `[` + obj + `,null]`, `{"entries":[null]}`} {
		if _, err := engine.ParseSubmission([]byte(bad)); err == nil || engine.CodeOf(err) != engine.CodeInvalidInput {
			t.Errorf("ParseSubmission(%q) = %v, want invalid input", bad, err)
		}
	}
}

func TestDefaultID(t *testing.T) {
	cases := []struct {
		kind  knowledge.Kind
		title string
		want  string
	}{
		{knowledge.KindOverview, "Project overview", "overview"},
		{knowledge.KindArchitecture, "System architecture", "architecture"},
		{knowledge.KindTesting, "Testing", "testing"},
		{knowledge.KindTesting, "Test strategy", "testing/test-strategy"},
		{knowledge.KindTroubleshooting, "Slow startup", "troubleshooting/slow-startup"},
		{knowledge.KindModule, "Parser core", "modules/parser-core"},
		{knowledge.KindLesson, "Gofmt wins", "lessons/gofmt-wins"},
		{knowledge.KindDecision, "Use Go", "decisions/use-go"},
	}
	for _, c := range cases {
		if got := engine.DefaultID(c.kind, c.title); got != c.want {
			t.Errorf("DefaultID(%s, %q) = %q, want %q", c.kind, c.title, got, c.want)
		}
	}
}

func TestDerivedIDOnSubmit(t *testing.T) {
	e, _ := newPlainEngine(t, projectFiles)
	noID := entryWith("", knowledge.KindModule, "Parser core", "S", "Body.", knowledge.Source{Path: "src/store.go"})
	res := submit(t, e, engine.SubmitOptions{}, noID)
	if res.Items[0].ID != "modules/parser-core" || !res.Published {
		t.Fatalf("derived id = %+v", res.Items[0])
	}
}

func TestSplitRefAndFormatIssues(t *testing.T) {
	if id, anchor := engine.SplitRef(" modules/core#parsing "); id != "modules/core" || anchor != "parsing" {
		t.Errorf("SplitRef = %q, %q", id, anchor)
	}
	if id, anchor := engine.SplitRef("modules/core"); id != "modules/core" || anchor != "" {
		t.Errorf("SplitRef = %q, %q", id, anchor)
	}
	if id, anchor := engine.SplitRef("modules/core#"); id != "modules/core" || anchor != "" {
		t.Errorf("SplitRef = %q, %q", id, anchor)
	}
	got := engine.FormatIssues([]knowledge.Issue{
		{Code: "a", Severity: knowledge.Error, Message: "m"},
	})
	if !strings.Contains(got, "error a: m") {
		t.Errorf("FormatIssues = %q", got)
	}
}
