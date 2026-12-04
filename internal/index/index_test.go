package index

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/edynasty/RepoWiki/internal/knowledge"
)

func mkDoc(id, title, summary, body string) *Doc {
	e := &knowledge.Entry{
		ID: id, Kind: knowledge.KindModule, Title: title, Summary: summary,
		Basis: knowledge.BasisInferred, Body: body,
	}
	return &Doc{Entry: e, Sections: knowledge.Sections(body)}
}

func idsOf(hits []Hit) []string {
	var out []string
	for _, h := range hits {
		out = append(out, h.Doc.Entry.ID)
	}
	return out
}

func TestSearchRanksTitleAndIDAboveBody(t *testing.T) {
	docs := []*Doc{
		mkDoc("modules/alpha", "Alpha module", "Unrelated summary.", "One sentence mentions the parser."),
		mkDoc("modules/beta", "Parser", "Unrelated summary.", "No mention here."),
		mkDoc("modules/parser", "Beta", "Unrelated summary.", "No mention here."),
	}
	ix := Build(docs)
	if ix.Len() != 3 {
		t.Fatalf("Len = %d", ix.Len())
	}
	hits := ix.Search("parser", nil)
	if len(hits) != 3 {
		t.Fatalf("hits = %v, want all three", idsOf(hits))
	}
	if got := idsOf(hits); got[0] != "modules/beta" || got[1] != "modules/parser" || got[2] != "modules/alpha" {
		t.Errorf("rank order = %v, want title, id, then body", got)
	}
}

func TestSearchKeepFilter(t *testing.T) {
	module := mkDoc("modules/alpha", "Alpha", "s", "parser parser parser")
	arch := mkDoc("architecture", "Architecture", "s", "parser")
	arch.Entry.Kind = knowledge.KindArchitecture
	ix := Build([]*Doc{module, arch})
	hits := ix.Search("parser", func(d *Doc) bool { return d.Entry.Kind == knowledge.KindModule })
	if len(hits) != 1 || hits[0].Doc.Entry.ID != "modules/alpha" {
		t.Errorf("filtered hits = %v", idsOf(hits))
	}
	if got := ix.Search("parser", func(*Doc) bool { return false }); len(got) != 0 {
		t.Errorf("a rejecting filter returned %v", idsOf(got))
	}
}

func TestSearchEmptyAndUnknownQueries(t *testing.T) {
	ix := Build([]*Doc{mkDoc("overview", "Overview", "s", "body")})
	if hits := ix.Search("", nil); hits != nil {
		t.Errorf("empty query returned hits: %v", idsOf(hits))
	}
	if hits := ix.Search("   \t\n", nil); hits != nil {
		t.Errorf("blank query returned hits: %v", idsOf(hits))
	}
	if hits := ix.Search("nonexistentterm", nil); len(hits) != 0 {
		t.Errorf("unknown term matched %v", idsOf(hits))
	}
	if ix2 := Build(nil); ix2.Len() != 0 || ix2.Search("x", nil) != nil {
		t.Errorf("empty index misbehaved: len=%d", ix2.Len())
	}
}

func TestSearchDeterministicTies(t *testing.T) {
	docs := []*Doc{
		mkDoc("modules/zeta", "Parser", "s", "b"),
		mkDoc("modules/alpha", "Parser", "s", "b"),
		mkDoc("modules/mid", "Parser", "s", "b"),
	}
	ix := Build(docs)
	first := idsOf(ix.Search("parser", nil))
	want := []string{"modules/alpha", "modules/mid", "modules/zeta"}
	if strings.Join(first, ",") != strings.Join(want, ",") {
		t.Errorf("tie order = %v, want %v (stable by id)", first, want)
	}
	// Shuffled input order yields the same order.
	ix2 := Build([]*Doc{docs[1], docs[0], docs[2]})
	if got := idsOf(ix2.Search("parser", nil)); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("order depended on input order: %v", got)
	}
}

func TestQueryTerms(t *testing.T) {
	got := QueryTerms("Store store STORE parser, the")
	if strings.Join(got, ",") != "store,parser" {
		t.Errorf("QueryTerms = %v, want [store parser]", got)
	}
	if got := QueryTerms("the and of"); got != nil {
		t.Errorf("QueryTerms of stop words = %v, want nil", got)
	}
}

func TestTokenize(t *testing.T) {
	cases := []struct {
		text string
		want []string
	}{
		{"parseHTTPRequest", []string{"parsehttprequest", "parse", "http", "request"}},
		{"snake_case", []string{"snake_case", "snake", "case"}},
		{"internal/store/store.go", []string{"internal", "store", "store", "go"}},
		{"The quick brown fox", []string{"quick", "brown", "fox"}},
		{"v2 API", []string{"v2", "api"}},
		{"仓库知识", []string{"仓库", "库知", "知识"}},
		{"中", []string{"中"}},
	}
	for _, c := range cases {
		got := Tokenize(c.text)
		if strings.Join(got, ",") != strings.Join(c.want, ",") {
			t.Errorf("Tokenize(%q) = %v, want %v", c.text, got, c.want)
		}
	}
	// Words are lower-cased.
	for _, tok := range Tokenize("HELLO") {
		if strings.ToLower(tok) != tok {
			t.Errorf("token %q is not lower case", tok)
		}
	}
}

func TestEstimateTokens(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"abcd", 1},
		{"abcde", 2},
		{"中文", 2},
		{"中abc", 2},
	}
	for _, c := range cases {
		if got := EstimateTokens(c.in); got != c.want {
			t.Errorf("EstimateTokens(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestMatchSections(t *testing.T) {
	body := strings.Join([]string{
		"# Intro",
		"nothing relevant",
		"## Storage",
		"The store keeps entries.",
		"store store again",
		"## Other",
		"unrelated",
	}, "\n")
	d := mkDoc("modules/store", "Store", "s", body)
	hits := MatchSections(d, "store", 2)
	if len(hits) != 1 {
		t.Fatalf("sections = %+v, want only Storage", hits)
	}
	h := hits[0]
	if h.Anchor != "storage" || h.Heading != "Storage" {
		t.Errorf("section = %+v", h)
	}
	// bestLine is the densest line: "store store again" (two hits).
	if h.Line != 5 {
		t.Errorf("Line = %d, want 5", h.Line)
	}
	if h.Snippet != "store store again" {
		t.Errorf("Snippet = %q", h.Snippet)
	}
}

func TestMatchSectionsHeadingWeightedAndCapped(t *testing.T) {
	body := strings.Join([]string{
		"# Store overview",
		"one mention of the store below",
		"## Detail",
		"the store",
	}, "\n")
	d := mkDoc("modules/store", "Store", "s", body)
	hits := MatchSections(d, "store", 1)
	if len(hits) != 1 {
		t.Fatalf("max not respected: %+v", hits)
	}
	if hits[0].Anchor != "store-overview" {
		t.Errorf("first hit = %+v; a heading match should rank first", hits[0])
	}
	if got := MatchSections(d, "store", 0); got != nil {
		t.Errorf("max 0 returned %+v", got)
	}
	if got := MatchSections(d, "", 2); got != nil {
		t.Errorf("empty query returned %+v", got)
	}
}

func TestClip(t *testing.T) {
	ascii := strings.Repeat("a", 300)
	got := clip(ascii, 160)
	if !strings.HasPrefix(got, strings.Repeat("a", 160)) || !strings.HasSuffix(got, "…") {
		t.Errorf("clip ascii = %d bytes %q", len(got), got)
	}
	if got := clip("short", 10); got != "short" {
		t.Errorf("clip kept short text: %q", got)
	}
	cjk := strings.Repeat("中", 100)
	got = clip(cjk, 10)
	if !utf8.ValidString(got) {
		t.Errorf("clip cut a UTF-8 rune: %q", got)
	}
	if !strings.HasSuffix(got, "…") {
		t.Errorf("clip did not mark truncation: %q", got)
	}
}
