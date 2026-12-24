package knowledge

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	yaml "go.yaml.in/yaml/v3"
)

func sampleEntry() *Entry {
	return &Entry{
		Schema:  SchemaVersion,
		ID:      "modules/core",
		Kind:    KindModule,
		Title:   "Core module",
		Summary: "The core module owns state.",
		Tags:    []string{"core", "state"},
		Scope:   []string{"/internal/core/", "*.go"},
		Sources: []Source{
			{Path: "internal/core/core.go", Lines: Lines{From: 12, To: 30}, Hash: "abcdef0123456789", Anchor: "00000000000000ff"},
			{URL: "https://example.com/design", Note: ""},
			{Note: "maintainer statement"},
		},
		Related:    []string{"architecture"},
		Basis:      BasisSource,
		Managed:    true,
		Origin:     &Origin{By: "agent:test", Run: "run-1", Commit: "deadbeef", At: "2024-01-01T00:00:00Z"},
		ScopeState: &ScopeState{Files: 3, Hash: "0123456789abcdef"},
		Body:       "# Heading\n\nSome text.\n\n## Sub\n\nMore text with `internal/core/core.go:12-30`.",
	}
}

func TestParseRenderRoundTrip(t *testing.T) {
	cases := []struct {
		name  string
		input []byte
	}{
		{"minimal", []byte("---\nid: overview\nkind: overview\ntitle: Overview\nsummary: What it is.\nbasis: inferred\n---\n\nBody.\n")},
		{"full", func() []byte {
			e := sampleEntry()
			b, err := Render(e)
			if err != nil {
				t.Fatal(err)
			}
			return b
		}()},
		{"empty-body", []byte("---\nid: overview\nkind: overview\ntitle: Overview\nsummary: What it is.\nbasis: inferred\n---\n\n")},
		{"body-with-separator", []byte("---\nid: overview\nkind: overview\ntitle: Overview\nsummary: What it is.\nbasis: inferred\n---\n\nTop\n\n---\n\nBottom\n")},
		{"bom-and-crlf", []byte("\xef\xbb\xbf---\r\nid: overview\r\nkind: overview\r\ntitle: Overview\r\nsummary: What it is.\r\nbasis: inferred\r\n---\r\n\r\nBody\r\n")},
		{"no-trailing-newline", []byte("---\nid: overview\nkind: overview\ntitle: Overview\nsummary: What it is.\nbasis: inferred\n---\n\nBody")},
	}
	for _, c := range cases {
		e, err := Parse(c.input)
		if err != nil {
			t.Errorf("%s: Parse: %v", c.name, err)
			continue
		}
		first, err := Render(e)
		if err != nil {
			t.Errorf("%s: Render: %v", c.name, err)
			continue
		}
		e2, err := Parse(first)
		if err != nil {
			t.Errorf("%s: Parse(Render): %v\n%s", c.name, err, first)
			continue
		}
		second, err := Render(e2)
		if err != nil {
			t.Errorf("%s: Render(Parse(Render)): %v", c.name, err)
			continue
		}
		if !bytes.Equal(first, second) {
			t.Errorf("%s: render is not stable:\n%s\n--- second ---\n%s", c.name, first, second)
		}
	}
}

func TestParseNormalizesInput(t *testing.T) {
	crlf := []byte("---\r\nid: overview\r\nkind: overview\r\ntitle: Overview\r\nsummary: S.\r\nbasis: inferred\r\n---\r\n\r\nLine1\r\nLine2\r\n")
	e, err := Parse(crlf)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if e.Body != "Line1\nLine2\n" {
		t.Errorf("Body = %q, want normalised LF lines", e.Body)
	}
	if e.Schema != 0 {
		t.Errorf("Schema = %d, want 0 when absent from the header", e.Schema)
	}
}

func TestParseErrors(t *testing.T) {
	cases := []struct {
		name string
		data string
	}{
		{"empty", ""},
		{"plain-text", "hello world"},
		{"no-closing", "---\nid: overview\nkind: overview\n"},
		{"unknown-field", "---\nid: overview\nkind: overview\ntitle: T\nsummary: S\nbasis: inferred\nbogus: 1\n---\n\nBody\n"},
		{"bad-yaml", "---\nid: [unclosed\n---\n"},
	}
	for _, c := range cases {
		_, err := Parse([]byte(c.data))
		if err == nil {
			t.Errorf("%s: Parse succeeded, want an error", c.name)
		}
	}
	if _, err := Parse([]byte("plain")); err != ErrNoHeader {
		t.Errorf("Parse(plain) error = %v, want ErrNoHeader", err)
	}
	// An unquoted ": " in a value is the usual header mistake; the error
	// names the file line and the field to quote, and every line number in
	// it counts lines of the file (YAML itself counts from the header).
	_, err := Parse([]byte("---\nid: a\nkind: module\nsummary: Decision: use Go\n---\n"))
	if err == nil || !strings.Contains(err.Error(), "file line 4") || !strings.Contains(err.Error(), `summary: "Decision: use Go"`) || strings.Contains(err.Error(), "yaml: line") {
		t.Errorf("unquoted colon error = %v", err)
	}
	_, err = Parse([]byte("---\nid: a\nkind: module\nsurprise: x\n---\n"))
	if err == nil || !strings.Contains(err.Error(), "file line 4: field surprise not found") {
		t.Errorf("unknown field error = %v", err)
	}
}

func TestLines(t *testing.T) {
	cases := []struct {
		in       string
		from, to int
		err      bool
	}{
		{"", 0, 0, false},
		{"12", 12, 12, false},
		{"12-30", 12, 30, false},
		{"L12", 12, 12, false},
		{"L12-L30", 12, 30, false},
		{" 12 - 30 ", 12, 30, false},
		{"0", 0, 0, true},
		{"5-3", 0, 0, true},
		{"-5", 0, 0, true},
		{"abc", 0, 0, true},
	}
	for _, c := range cases {
		l, err := ParseLines(c.in)
		if c.err {
			if err == nil {
				t.Errorf("ParseLines(%q) succeeded, want error", c.in)
			}
			continue
		}
		if err != nil || l.From != c.from || l.To != c.to {
			t.Errorf("ParseLines(%q) = %v, %v; want %d-%d", c.in, l, err, c.from, c.to)
		}
	}
	if got := (Lines{12, 12}).String(); got != "12" {
		t.Errorf("Lines{12,12}.String() = %q", got)
	}
	if got := (Lines{12, 30}).String(); got != "12-30" {
		t.Errorf("Lines{12,30}.String() = %q", got)
	}
	if got := (Lines{}).String(); got != "" {
		t.Errorf("zero Lines.String() = %q", got)
	}
	// YAML and JSON round trips accept the same forms.
	var y struct {
		L Lines `yaml:"l"`
	}
	if err := yaml.Unmarshal([]byte("l: 12-30\n"), &y); err != nil || y.L != (Lines{12, 30}) {
		t.Errorf("YAML lines = %v, %v", y.L, err)
	}
	out, err := yaml.Marshal(Lines{12, 30})
	if err != nil || strings.TrimSpace(string(out)) != "12-30" {
		t.Errorf("YAML marshal = %q, %v", out, err)
	}
	var j Lines
	if err := json.Unmarshal([]byte(`"12-30"`), &j); err != nil || j != (Lines{12, 30}) {
		t.Errorf("JSON lines = %v, %v", j, err)
	}
	jb, err := json.Marshal(Lines{12, 30})
	if err != nil || string(jb) != `"12-30"` {
		t.Errorf("JSON marshal = %q, %v", jb, err)
	}
	src := Source{Path: "a.go", Lines: Lines{}}
	sb, err := json.Marshal(src)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sb, []byte(`"lines"`)) {
		t.Errorf("a zero line range was serialised: %s", sb)
	}
}

func TestIDs(t *testing.T) {
	valid := []string{"overview", "modules/core", "a/b/c", "decisions/adr-1", "v1.2_3", "x-y"}
	invalid := []string{"", "Overview", "modules/", "/modules", "a//b", "a..b", "-a", "a-", "a b", strings.Repeat("a", 121)}
	for _, id := range valid {
		if !ValidID(id) {
			t.Errorf("ValidID(%q) = false, want true", id)
		}
	}
	for _, id := range invalid {
		if ValidID(id) {
			t.Errorf("ValidID(%q) = true, want false", id)
		}
	}
	if ValidID(strings.Repeat("a", 120)) != true {
		t.Error("a 120-character id was rejected")
	}
	if got := FileName("modules/core"); got != "modules/core.md" {
		t.Errorf("FileName = %q", got)
	}
	for _, c := range []struct {
		rel string
		id  string
		ok  bool
	}{
		{"modules/core.md", "modules/core", true},
		{"overview.md", "overview", true},
		{"modules/Bad.md", "", false},
		{"modules/core.txt", "", false},
		{"modules/core.MD", "", false},
	} {
		id, ok := IDFromFile(c.rel)
		if ok != c.ok || (ok && id != c.id) {
			t.Errorf("IDFromFile(%q) = %q, %v; want %q, %v", c.rel, id, ok, c.id, c.ok)
		}
	}
	for _, c := range []struct{ in, want string }{
		{"Hello, World!", "hello-world"},
		{"internal/store", "internal-store"},
		{"  spaced  out  ", "spaced-out"},
		{"café", "caf"},
		{"", ""},
		{strings.Repeat("very long title ", 10), strings.TrimSuffix(strings.Repeat("very-long-title-", 10)[:60], "-")},
	} {
		if got := Slugify(c.in); got != c.want {
			t.Errorf("Slugify(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func codeSet(is Issues) map[string]Severity {
	out := map[string]Severity{}
	for _, i := range is {
		out[i.Code] = i.Severity
	}
	return out
}

func wantCodes(t *testing.T, name string, is Issues, want map[string]Severity) {
	t.Helper()
	got := codeSet(is)
	for code, sev := range want {
		if got[code] != sev {
			t.Errorf("%s: issue %s = %q (issues %v), want %q", name, code, got[code], is, sev)
		}
	}
}

func baseEntry(mut func(*Entry)) *Entry {
	e := &Entry{
		Schema:  SchemaVersion,
		ID:      "modules/core",
		Kind:    KindModule,
		Title:   "Core",
		Summary: "Summary.",
		Sources: []Source{{Path: "main.go", Lines: Lines{From: 1, To: 2}}},
		Basis:   BasisSource,
		Body:    "Body text.",
	}
	if mut != nil {
		mut(e)
	}
	return e
}

func TestValidateStructure(t *testing.T) {
	longTag := strings.Repeat("t", 41)
	cases := []struct {
		name  string
		entry *Entry
		// reject: any error issue, warn: any warning issue
		wantError bool
		wantCodes []string
	}{
		{"valid", baseEntry(nil), false, nil},
		{"schema-too-new", baseEntry(func(e *Entry) { e.Schema = 2 }), true, []string{CodeSchema}},
		{"id-invalid", baseEntry(func(e *Entry) { e.ID = "Bad" }), true, []string{CodeID}},
		{"kind-unknown", baseEntry(func(e *Entry) { e.Kind = "bogus" }), true, []string{CodeKind}},
		{"title-empty", baseEntry(func(e *Entry) { e.Title = "  " }), true, []string{CodeTitle}},
		{"title-newline", baseEntry(func(e *Entry) { e.Title = "one\ntwo" }), true, []string{CodeTitle}},
		{"summary-empty", baseEntry(func(e *Entry) { e.Summary = "" }), true, []string{CodeSummary}},
		{"summary-paragraph-warning", baseEntry(func(e *Entry) { e.Summary = "first\n\nsecond" }), false, []string{CodeSummary}},
		{"body-empty", baseEntry(func(e *Entry) { e.Body = " \n " }), true, []string{CodeBody}},
		{"body-too-large", baseEntry(func(e *Entry) { e.Body = strings.Repeat("x", MaxBodyBytes+1) }), true, []string{CodeBodyLarge}},
		{"body-warning", baseEntry(func(e *Entry) { e.Body = strings.Repeat("x", WarnBodyBytes+1) }), false, []string{CodeBodyLarge}},
		{"conflict-markers", baseEntry(func(e *Entry) {
			e.Body = "<<<<<<< HEAD\ntheirs\n=======\nours\n>>>>>>> branch\n"
		}), true, []string{CodeConflict}},
		{"setext-not-a-conflict", baseEntry(func(e *Entry) { e.Body = "Title\n=======\n" }), false, nil},
		{"unclosed-fence", baseEntry(func(e *Entry) { e.Body = "## A\n\n```go\nx := 1\n\n## B\n`main.go:1-2`\n" }), true, []string{CodeBody}},
		{"closed-fences", baseEntry(func(e *Entry) { e.Body = "```\na\n```\n~~~\n```\n~~~\n" }), false, nil},
		{"basis-invalid", baseEntry(func(e *Entry) { e.Basis = "guess" }), true, []string{CodeBasis}},
		{"decision-source", baseEntry(func(e *Entry) { e.Kind = KindDecision }), true, []string{CodeDecisionBasis}},
		{"decision-documented", baseEntry(func(e *Entry) {
			e.Kind = KindDecision
			e.Basis = BasisDocumented
			e.Sources = []Source{{Path: "docs/adr/1.md"}}
		}), false, nil},
		{"decision-confirmed", baseEntry(func(e *Entry) { e.Kind = KindDecision; e.Basis = BasisConfirmed }), false, nil},
		{"source-without-files", baseEntry(func(e *Entry) { e.Sources = []Source{{URL: "https://x"}} }), true, []string{CodeSourceRequired}},
		{"source-no-sources", baseEntry(func(e *Entry) { e.Sources = nil }), true, []string{CodeSourceRequired}},
		{"documented-with-url", baseEntry(func(e *Entry) { e.Basis = BasisDocumented; e.Sources = []Source{{URL: "https://x"}} }), false, nil},
		{"documented-no-sources", baseEntry(func(e *Entry) { e.Basis = BasisDocumented; e.Sources = nil }), true, []string{CodeSourceRequired}},
		{"inferred-no-sources", baseEntry(func(e *Entry) { e.Basis = BasisInferred; e.Sources = nil }), false, []string{CodeSourceRequired}},
		{"source-two-forms", baseEntry(func(e *Entry) { e.Sources = []Source{{Path: "a.go", URL: "https://x"}} }), true, []string{CodeSourceInvalid}},
		{"source-empty", baseEntry(func(e *Entry) { e.Sources = []Source{{}} }), true, []string{CodeSourceInvalid}},
		{"source-unclean-path", baseEntry(func(e *Entry) { e.Sources = []Source{{Path: "a/../b.go"}} }), true, []string{CodeSourceInvalid}},
		{"source-absolute-path", baseEntry(func(e *Entry) { e.Sources = []Source{{Path: "/etc/passwd"}} }), true, []string{CodeSourceInvalid}},
		{"source-lines-on-url", baseEntry(func(e *Entry) { e.Sources = []Source{{URL: "https://x", Lines: Lines{From: 1, To: 2}}} }), true, []string{CodeSourceInvalid}},
		{"source-bad-url", baseEntry(func(e *Entry) { e.Sources = []Source{{URL: "ftp://x"}} }), true, []string{CodeSourceInvalid}},
		{"sources-at-65-allowed", baseEntry(func(e *Entry) {
			e.Sources = make([]Source, 65)
			e.Sources[0] = Source{Path: "a.go"}
			for i := 1; i < len(e.Sources); i++ {
				e.Sources[i] = Source{Note: "n"}
			}
		}), false, nil},
		{"sources-at-limit-allowed", baseEntry(func(e *Entry) {
			e.Sources = make([]Source, MaxSources)
			e.Sources[0] = Source{Path: "a.go"}
			for i := 1; i < len(e.Sources); i++ {
				e.Sources[i] = Source{Note: "n"}
			}
		}), false, nil},
		{"too-many-sources", baseEntry(func(e *Entry) {
			e.Sources = make([]Source, MaxSources+1)
			for i := range e.Sources {
				e.Sources[i] = Source{Note: "n"}
			}
		}), true, []string{CodeSourceInvalid}},
		{"bad-scope", baseEntry(func(e *Entry) { e.Scope = []string{"[bad"} }), true, []string{CodeScope}},
		{"related-self", baseEntry(func(e *Entry) { e.Related = []string{"modules/core"} }), true, []string{CodeRelated}},
		{"related-invalid", baseEntry(func(e *Entry) { e.Related = []string{"Not An Id"} }), true, []string{CodeRelated}},
		{"too-many-tags", baseEntry(func(e *Entry) {
			e.Tags = make([]string, MaxTags+1)
			for i := range e.Tags {
				e.Tags[i] = "t"
			}
		}), true, []string{CodeTags}},
		{"tag-with-space", baseEntry(func(e *Entry) { e.Tags = []string{"two words"} }), true, []string{CodeTags}},
		{"tag-too-long", baseEntry(func(e *Entry) { e.Tags = []string{longTag} }), true, []string{CodeTags}},
	}
	for _, c := range cases {
		is := ValidateStructure(c.entry, "")
		if is.HasErrors() != c.wantError {
			t.Errorf("%s: HasErrors = %v, want %v (%v)", c.name, is.HasErrors(), c.wantError, is)
		}
		for _, code := range c.wantCodes {
			if _, ok := codeSet(is)[code]; !ok {
				t.Errorf("%s: missing issue %s (%v)", c.name, code, is)
			}
		}
	}
	// The id/path check runs only when wantID is set.
	if is := ValidateStructure(baseEntry(func(e *Entry) { e.ID = "modules/core" }), "modules/core"); is.HasErrors() {
		t.Errorf("matching id/path reported %v", is)
	}
	if is := ValidateStructure(baseEntry(func(e *Entry) { e.ID = "modules/other" }), "modules/core"); !is.HasErrors() {
		t.Errorf("id/path mismatch was not reported: %v", is)
	}
}

func TestValidateRejectsSecrets(t *testing.T) {
	// Built by concatenation so the literal pattern never appears here.
	key := "AKIA" + "IOSFODNN7EXAMPL7"
	cases := []struct {
		name string
		mut  func(*Entry)
	}{
		{"body", func(e *Entry) { e.Body += "\nkey " + key }},
		{"summary", func(e *Entry) { e.Summary = "uses " + key }},
		{"title", func(e *Entry) { e.Title = "key " + key }},
		// Review S8: every header field is scanned, not just title/summary/body.
		{"source-note", func(e *Entry) { e.Sources = []Source{{Note: "credential " + key}} }},
		{"source-url", func(e *Entry) { e.Sources = []Source{{URL: "https://example.com/callback?k=" + key}} }},
		{"tag", func(e *Entry) { e.Tags = []string{key} }},
		{"scope", func(e *Entry) { e.Scope = []string{"docs/" + key} }},
		{"related", func(e *Entry) { e.Related = []string{"modules/xoxb-abcdefghijkl"} }},
		{"origin", func(e *Entry) { e.Origin = &Origin{By: key} }},
	}
	for _, c := range cases {
		entry := baseEntry(c.mut)
		is := ValidateStructure(entry, "")
		if _, ok := codeSet(is)[CodeSecret]; !ok {
			t.Errorf("%s: secret not detected (%v)", c.name, is)
		}
	}
}

func TestIssueString(t *testing.T) {
	if got := (Issue{Code: "x", Severity: Warning, Field: "f", Message: "m"}).String(); got != "warning x (f): m" {
		t.Errorf("String = %q", got)
	}
	if got := (Issue{Code: "x", Severity: Error, Message: "m"}).String(); got != "error x: m" {
		t.Errorf("String = %q", got)
	}
}

func TestSections(t *testing.T) {
	body := strings.Join([]string{
		"Preamble line",
		"",
		"# Title",
		"intro",
		"## Sub",
		"sub text",
		"### Deep",
		"deep",
		"# Second",
		"second text",
	}, "\n")
	secs := Sections(body)
	if len(secs) != 5 {
		t.Fatalf("got %d sections, want 5: %+v", len(secs), secs)
	}
	checks := []struct {
		anchor, heading string
		level           int
		start, end      int
	}{
		{"", "", 0, 1, 2},
		{"title", "Title", 1, 3, 8},
		{"sub", "Sub", 2, 5, 8},
		{"deep", "Deep", 3, 7, 8},
		{"second", "Second", 1, 9, 10},
	}
	for i, c := range checks {
		s := secs[i]
		if s.Anchor != c.anchor || s.Heading != c.heading || s.Level != c.level {
			t.Errorf("section %d = %+v, want anchor=%q heading=%q level=%d", i, s, c.anchor, c.heading, c.level)
		}
		if s.StartLine != c.start || s.EndLine != c.end {
			t.Errorf("section %d lines = %d-%d, want %d-%d", i, s.StartLine, s.EndLine, c.start, c.end)
		}
	}
}

func TestSectionsFenceAndDuplicates(t *testing.T) {
	body := strings.Join([]string{
		"# Real",
		"```",
		"# Fake",
		"```",
		"# Real",
		"## Title ##",
		"```go",
		"// # not a heading",
		"```",
		"# Real",
	}, "\n")
	secs := Sections(body)
	var anchors []string
	for _, s := range secs {
		anchors = append(anchors, s.Anchor)
	}
	want := []string{"real", "real-1", "title", "real-2"}
	if strings.Join(anchors, ",") != strings.Join(want, ",") {
		t.Errorf("anchors = %v, want %v", anchors, want)
	}
	for _, s := range secs {
		if s.Heading == "Fake" || strings.Contains(s.Heading, "not a heading") {
			t.Errorf("a heading inside a code fence was parsed: %+v", s)
		}
	}
	if secs[0].EndLine != 4 {
		t.Errorf("Real ends at %d, want 4 (it includes the fenced lines)", secs[0].EndLine)
	}
}

func TestAnchor(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Hello, World!", "hello-world"},
		{"C++ / API", "c--api"},
		{"世界 API", "世界-api"},
		{"under_score", "under_score"},
		{"#hashtag", "hashtag"},
	}
	for _, c := range cases {
		if got := Anchor(c.in); got != c.want {
			t.Errorf("Anchor(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func citationList(cs []Citation) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.Path+"|"+c.Lines.String())
	}
	return out
}

func TestCitations(t *testing.T) {
	body := strings.Join([]string{
		"The store is `internal/store/store.go:40-88`.",
		"Config lives in `go.mod` and calls `time.Now()`.",
		"See [store](internal/store/store.go#L40-L88) and [site](https://example.com/x).",
		"Relative [readme](../README.md#L1) and [section](#top).",
		"Binary `binary.dat:3`.",
		"```",
		"`ignored/path.go:1`",
		"```",
		"Symbols like `a.b` and `not a path`.",
	}, "\n")
	got := Citations(body)
	list := citationList(got)
	want := []string{
		"internal/store/store.go|40-88",
		"go.mod|",
		"internal/store/store.go|40-88",
		"../README.md|1",
		"binary.dat|3",
		"a.b|",
	}
	if strings.Join(list, ",") != strings.Join(want, ",") {
		t.Errorf("citations = %v, want %v", list, want)
	}
	// Line numbers are body-relative and 1-based.
	if got[0].Line != 1 || got[1].Line != 2 || got[2].Line != 3 || got[4].Line != 5 || got[5].Line != 9 {
		t.Errorf("citation lines = %d %d %d %d %d", got[0].Line, got[1].Line, got[2].Line, got[4].Line, got[5].Line)
	}
	// Explicit citations carry lines or are Markdown links.
	explicit := []bool{true, false, true, true, true, false}
	for i, e := range explicit {
		if got[i].Explicit != e {
			t.Errorf("citation %d (%s) Explicit = %v, want %v", i, got[i].Path, got[i].Explicit, e)
		}
	}
}

func TestCitationsEdges(t *testing.T) {
	cases := []struct {
		body string
		want []string
	}{
		{"`` `nested` ``", nil},
		{"`a b.go`", nil},
		{"`../escape.go`", nil},
		{"`trailing.go.`", nil},
		{"`.`", nil},
		{"`file.go:12-`", nil},
		{"`file.go:0`", []string{"file.go|"}},
		{"[mail](mailto:x@y)", nil},
		{"[rel](docs/adr/1.md)", []string{"docs/adr/1.md|"}},
		{"[rel](a.go?x=1)", nil},
		// F4: inline code spans mask Markdown links and template placeholders.
		{"Renders `[%s](%s.md)` links in export.", nil},
		{"Example `[publish](internal/store/store.go#L1-L5)` in docs.", nil},
		{"Multi-backtick `` `[%s](%s.md)` `` literal.", nil},
		{"Template [%s](%s.md) and [id](<id>.md) and [x]({name}.go) and [g](docs/*.md).", nil},
		// F4: bare single-segment dotfiles are prose mentions, not automatic citations.
		{"Respects `.rwikiignore`, `.gitignore`, `.env`, and `.dockerignore`.", nil},
		// Explicit dotfiles (line range, link, or nested path) remain citations.
		{"Explicit `.rwikiignore:1-3`, `.env:1`, [ignore](.rwikiignore), and `.github/workflows/ci.yml`.", []string{
			".rwikiignore|",
			".rwikiignore|1-3",
			".env|1",
			".github/workflows/ci.yml|",
		}},
		// Network IP:port and host:port spans are service endpoints, not source citations.
		{"Endpoints `127.0.0.1:8080`, `0.0.0.0:9000`, `nacos.internal:8848`, `redis.svc:6379`, and `api.example.com:443`.", nil},
		// Real file citations with line numbers still resolve normally.
		{"Real file `src/app.ts:42` and `docker-compose.yml:10-25`.", []string{"src/app.ts|42", "docker-compose.yml|10-25"}},
	}
	for _, c := range cases {
		got := citationList(Citations(c.body))
		if strings.Join(got, ",") != strings.Join(c.want, ",") {
			t.Errorf("Citations(%q) = %v, want %v", c.body, got, c.want)
		}
	}
}

func TestSourceRefAndPaths(t *testing.T) {
	cases := []struct {
		s    Source
		want string
	}{
		{Source{Path: "a.go"}, "a.go"},
		{Source{Path: "a.go", Lines: Lines{1, 3}}, "a.go:1-3"},
		{Source{Path: "a.go", Lines: Lines{2, 2}}, "a.go:2"},
		{Source{URL: "https://x"}, "https://x"},
		{Source{Note: "n"}, "n"},
	}
	for _, c := range cases {
		if got := c.s.Ref(); got != c.want {
			t.Errorf("Ref(%+v) = %q, want %q", c.s, got, c.want)
		}
	}
	e := &Entry{Sources: []Source{{Path: "b.go"}, {Path: "a.go"}, {URL: "https://x"}, {Path: "a.go", Lines: Lines{1, 2}}}}
	if got := e.SourcePaths(); strings.Join(got, ",") != "a.go,b.go" {
		t.Errorf("SourcePaths = %v, want [a.go b.go]", got)
	}
}

func TestKindAndBasisValidation(t *testing.T) {
	for _, k := range Kinds {
		if !k.Kind.Valid() {
			t.Errorf("kind %q from Kinds is not valid", k.Kind)
		}
	}
	for _, k := range []Kind{"", "Overview", "bogus"} {
		if k.Valid() {
			t.Errorf("kind %q considered valid", k)
		}
	}
	for _, b := range []Basis{BasisSource, BasisDocumented, BasisConfirmed, BasisInferred} {
		if !b.Valid() {
			t.Errorf("basis %q is not valid", b)
		}
	}
	for _, b := range []Basis{"", "infered"} {
		if b.Valid() {
			t.Errorf("basis %q considered valid", b)
		}
	}
}

// FuzzParseRender checks that any file Parse accepts renders to a canonical
// form that parses again and renders identically: a published entry never
// changes when it is read and resubmitted unchanged.
func FuzzParseRender(f *testing.F) {
	f.Add([]byte("---\nid: overview\nkind: overview\ntitle: Overview\nsummary: What it is.\nbasis: inferred\n---\n\nBody.\n"))
	f.Add([]byte("\xef\xbb\xbf---\r\nid: a/b\r\nkind: module\r\ntitle: \"T: x\"\r\nsummary: s\r\nbasis: source\r\ntags: [a, b]\r\nsources:\r\n  - path: a.go\r\n    lines: 1-2\r\n---\r\n\r\n## H\r\n\r\n`a.go:1-2`\r\n"))
	f.Add([]byte("---\nid: x\nkind: lesson\ntitle: X\nsummary: s\nbasis: confirmed\nrelated: [overview]\n---\n\nTop\n\n---\n\n```\n---\n```\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		e, err := Parse(data)
		if err != nil {
			return
		}
		first, err := Render(e)
		if err != nil {
			return
		}
		e2, err := Parse(first)
		if err != nil {
			t.Fatalf("Parse(Render(Parse(x))) failed: %v\n%s", err, first)
		}
		second, err := Render(e2)
		if err != nil {
			t.Fatalf("Render(Parse(Render(Parse(x)))) failed: %v", err)
		}
		if !bytes.Equal(first, second) {
			t.Fatalf("render is not stable:\n%q\n--- second ---\n%q", first, second)
		}
	})
}
