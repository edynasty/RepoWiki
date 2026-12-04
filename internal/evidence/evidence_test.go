package evidence

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/knowledge"
)

func newChecker(t *testing.T, dir string, policy *fsx.Policy) *Checker {
	t.Helper()
	root, err := fsx.Open(dir, policy, nil)
	if err != nil {
		t.Fatalf("fsx.Open(%q): %v", dir, err)
	}
	t.Cleanup(func() { root.Close() })
	return &Checker{Root: root, Inventory: root.Files}
}

func entryWith(body string, sources ...knowledge.Source) *knowledge.Entry {
	return &knowledge.Entry{
		ID: "modules/core", Kind: knowledge.KindModule, Title: "Core", Summary: "S.",
		Basis: knowledge.BasisSource, Body: body, Sources: sources,
	}
}

func hasCode(is []knowledge.Issue, code string) bool {
	for _, i := range is {
		if i.Code == code {
			return true
		}
	}
	return false
}

func stateOf(s Freshness, path string) string {
	for _, st := range s.Sources {
		if st.Path == path {
			return st.State
		}
	}
	return ""
}

func lines(n int) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "line%d\n", i)
	}
	return b.String()
}

func TestFreshnessStates(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "src", "a.go")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(lines(10)), 0o644); err != nil {
		t.Fatal(err)
	}
	e := entryWith("Body `src/a.go:3-5`.", knowledge.Source{Path: "src/a.go", Lines: knowledge.Lines{From: 3, To: 5}})
	c := newChecker(t, dir, nil)
	if is := c.Stamp(context.Background(), e); len(is) != 0 {
		t.Fatalf("Stamp issues: %v", is)
	}
	if len(e.Sources) != 1 || e.Sources[0].Hash == "" || e.Sources[0].Anchor == "" {
		t.Fatalf("Stamp did not record hash/anchor: %+v", e.Sources)
	}

	type step struct {
		name    string
		mutate  func()
		state   string
		overall State
	}
	steps := []step{
		{"fresh", func() {}, SourceOK, Fresh},
		{"in_place", func() { appendLine(t, path, "line11\n") }, SourceInPlace, Fresh},
		{"moved", func() { prependLines(t, path, "zero\nzero2\n") }, SourceMoved, Fresh},
		{"stale", func() { replaceLine(t, path, "line4", "line4 CHANGED") }, SourceChanged, Stale},
		{"missing", func() { os.Remove(path) }, SourceMissing, Stale},
	}
	for _, s := range steps {
		s.mutate()
		st := newChecker(t, dir, nil).Check(context.Background(), e)
		if got := stateOf(st, "src/a.go"); got != s.state {
			t.Errorf("%s: source state = %q, want %q", s.name, got, s.state)
		}
		if st.State != s.overall {
			t.Errorf("%s: overall state = %q, want %q (%+v)", s.name, st.State, s.overall, st.Sources)
		}
	}
	missing := newChecker(t, dir, nil).Check(context.Background(), e)
	if got := missing.StaleSources(); len(got) != 1 || got[0] != "src/a.go:3-5" {
		t.Errorf("StaleSources = %v", got)
	}
}

func TestFreshnessTrailingWhitespaceIsInPlace(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(path, []byte("one\ntwo\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := entryWith("", knowledge.Source{Path: "a.txt", Lines: knowledge.Lines{From: 2, To: 2}})
	c := newChecker(t, dir, nil)
	c.Stamp(context.Background(), e)
	// A trailing space changes the file hash but not the anchor.
	if err := os.WriteFile(path, []byte("one\ntwo   \nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	st := newChecker(t, dir, nil).Check(context.Background(), e)
	if got := stateOf(st, "a.txt"); got != SourceInPlace || st.State != Fresh {
		t.Errorf("trailing whitespace: %q %q, want in_place/fresh", got, st.State)
	}
}

func TestFreshnessWholeFileSource(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(path, []byte("same"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := entryWith("", knowledge.Source{Path: "a.txt"})
	newChecker(t, dir, nil).Stamp(context.Background(), e)
	if st := newChecker(t, dir, nil).Check(context.Background(), e); st.State != Fresh {
		t.Errorf("unchanged whole-file source: %+v", st)
	}
	if err := os.WriteFile(path, []byte("different"), 0o644); err != nil {
		t.Fatal(err)
	}
	st := newChecker(t, dir, nil).Check(context.Background(), e)
	if got := stateOf(st, "a.txt"); got != SourceChanged || st.State != Stale {
		t.Errorf("changed whole-file source = %q/%q", got, st.State)
	}
}

func TestFreshnessUnhashedExcludedExternal(t *testing.T) {
	dir := t.TempDir()
	content := []byte("secret contents")
	if err := os.WriteFile(filepath.Join(dir, ".env"), content, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	hash := fsx.HashBytes(content)
	chk := newChecker(t, dir, nil)

	cases := []struct {
		name  string
		e     *knowledge.Entry
		want  State
		state string // source state of the first file source, when set
	}{
		{"no-sources", entryWith("body"), Unknown, ""},
		{"external-only", entryWith("body", knowledge.Source{URL: "https://example.com/x"}), Unknown, SourceExternal},
		{"note-only", entryWith("body", knowledge.Source{Note: "spoken"}), Unknown, SourceExternal},
		{"unhashed", entryWith("body", knowledge.Source{Path: "a.txt"}), Unknown, SourceUnhashed},
		{"excluded-with-hash", entryWith("body", knowledge.Source{Path: ".env", Hash: hash}), Stale, SourceExcluded},
		{"external-plus-fresh", entryWith("body",
			knowledge.Source{Path: "a.txt", Hash: fsx.HashBytes([]byte("a"))},
			knowledge.Source{URL: "https://example.com/x"}), Fresh, ""},
	}
	for _, tc := range cases {
		f := chk.Check(context.Background(), tc.e)
		if f.State != tc.want {
			t.Errorf("%s: state = %q, want %q (%+v)", tc.name, f.State, tc.want, f.Sources)
		}
		if tc.state != "" {
			if f.Sources[0].State != tc.state {
				t.Errorf("%s: first source state = %q, want %q (%+v)", tc.name, f.Sources[0].State, tc.state, f.Sources)
			}
		}
	}
}

func TestFreshnessHashMatchesWithoutAnchor(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(path, []byte("one\ntwo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A source recorded by an older version: hash, lines, but no anchor.
	e := entryWith("", knowledge.Source{Path: "a.txt", Lines: knowledge.Lines{From: 1, To: 2}, Hash: fsx.HashBytes([]byte("one\ntwo\n"))})
	if st := newChecker(t, dir, nil).Check(context.Background(), e); st.State != Fresh {
		t.Errorf("matching hash without anchor = %+v", st)
	}
	// The file changes but nothing recorded an anchor, so the block cannot be
	// relocated: it counts as changed.
	if err := os.WriteFile(path, []byte("one\nTWO\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	st := newChecker(t, dir, nil).Check(context.Background(), e)
	if st.State != Stale {
		t.Errorf("changed content without anchor = %+v, want stale", st)
	}
}

func TestCheckerCachesReads(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(path, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := entryWith("", knowledge.Source{Path: "a.txt"})
	c := newChecker(t, dir, nil)
	c.Stamp(context.Background(), e)
	if st := c.Check(context.Background(), e); st.State != Fresh {
		t.Fatalf("initial = %+v", st)
	}
	if err := os.WriteFile(path, []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	if st := c.Check(context.Background(), e); st.State != Fresh {
		t.Error("a temporary checker re-read a file; it is documented to cache for its lifetime")
	}
	if st := newChecker(t, dir, nil).Check(context.Background(), e); st.State != Stale {
		t.Errorf("a fresh checker did not see the change: %+v", st)
	}
}

func TestCheckDirectoryAndBinarySources(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bin.dat"), []byte("a\x00b"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := newChecker(t, dir, nil)
	dirSource := entryWith("", knowledge.Source{Path: "src", Hash: "x"})
	if st := c.Check(context.Background(), dirSource); st.State != Stale || stateOf(st, "src") != SourceMissing {
		t.Errorf("directory source = %+v, want missing/stale", st)
	}
	binSource := entryWith("", knowledge.Source{Path: "bin.dat", Lines: knowledge.Lines{From: 1, To: 1}, Hash: "x"})
	if st := c.Check(context.Background(), binSource); st.State != Stale || stateOf(st, "bin.dat") != SourceChanged {
		t.Errorf("binary source with lines = %+v, want changed/stale", st)
	}
}

func TestStampRecordsHashesAndChecksRanges(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte(lines(5)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bin.dat"), []byte("a\x00b"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "blocked"), 0o755); err != nil {
		t.Fatal(err)
	}
	e := entryWith("", []knowledge.Source{
		{Path: "a.txt", Lines: knowledge.Lines{From: 1, To: 3}},
		{Path: "a.txt", Lines: knowledge.Lines{From: 2, To: 2}}, // overlapping the range is fine
		{Path: "a.txt", Lines: knowledge.Lines{From: 9, To: 12}},
		{Path: "bin.dat", Lines: knowledge.Lines{From: 1, To: 1}},
		{Path: "missing.txt"},
		{Path: ".env"},
	}...)
	is := newChecker(t, dir, nil).Stamp(context.Background(), e)
	if e.Sources[0].Hash == "" || e.Sources[0].Anchor == "" {
		t.Errorf("valid ranged source not stamped: %+v", e.Sources[0])
	}
	if !hasCode(is, knowledge.CodeSourceLines) {
		t.Errorf("out-of-range lines not reported: %v", is)
	}
	if !hasCode(is, knowledge.CodeSourceMissing) {
		t.Errorf("missing file not reported: %v", is)
	}

	// .env is excluded by the default policy.
	if !hasCode(is, knowledge.CodeSourceExcluded) {
		t.Errorf("excluded .env not reported: %v", is)
	}
}

func TestStampMergesBodyCitations(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"src/a.go", "src/b.go"} {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("one\ntwo\nthree\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	body := strings.Join([]string{
		"Uses `src/a.go:1-2` and `src/b.go`.",
		"Also `src/a.go:1-2` again and `time.Now()`.",
		"Missing [doc](docs/missing.md#L1) and `not/there.go:9`.",
	}, "\n")
	e := entryWith(body, knowledge.Source{Path: "src/a.go", Lines: knowledge.Lines{From: 1, To: 2}})
	is := newChecker(t, dir, nil).Stamp(context.Background(), e)
	if hasCode(is, knowledge.CodeSourceMissing) {
		t.Errorf("unexpected missing-source issue: %v", is)
	}
	var got []string
	for _, s := range e.Sources {
		got = append(got, s.Ref())
	}
	want := "src/a.go:1-2,src/b.go"
	if strings.Join(got, ",") != want {
		t.Errorf("sources = %v, want %v", got, want)
	}
	if len(e.Sources) != 2 || e.Sources[1].Hash == "" {
		t.Errorf("citation source not stamped: %+v", e.Sources)
	}
	if !hasCode(is, knowledge.CodeCitation) {
		t.Errorf("unresolved explicit citation not reported: %v", is)
	}
}

func TestStampDedupesAndRespectsRanged(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("one\ntwo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A declared ranged source suppresses a bare citation for the same path.
	e := entryWith("See `a.go` and `a.go` again.", knowledge.Source{Path: "a.go", Lines: knowledge.Lines{From: 1, To: 2}})
	newChecker(t, dir, nil).Stamp(context.Background(), e)
	if len(e.Sources) != 1 {
		t.Errorf("sources = %+v, want just the declared ranged source", e.Sources)
	}
	// Without a ranged declaration, a bare citation becomes a source once.
	e2 := entryWith("See `a.go` and `a.go` again.")
	newChecker(t, dir, nil).Stamp(context.Background(), e2)
	if len(e2.Sources) != 1 || e2.Sources[0].Hash == "" {
		t.Errorf("bare citation sources = %+v", e2.Sources)
	}
}

func TestStampScopeStateAndDrift(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"src/a.go": "package a", "other/b.go": "package b"})
	e := entryWith("body")
	e.Scope = []string{"/src/"}
	c := newChecker(t, dir, nil)
	is := c.Stamp(context.Background(), e)
	if hasCode(is, knowledge.CodeScopeEmpty) {
		t.Errorf("scope matched files but was reported empty: %v", is)
	}
	if e.ScopeState == nil || e.ScopeState.Files != 1 || e.ScopeState.Hash == "" {
		t.Fatalf("ScopeState = %+v, want 1 file", e.ScopeState)
	}
	if f := c.Check(context.Background(), e); f.Drift != nil {
		t.Errorf("unexpected drift with no change: %+v", f.Drift)
	}
	if err := os.WriteFile(filepath.Join(dir, "src", "b.go"), []byte("package b"), 0o644); err != nil {
		t.Fatal(err)
	}
	f := newChecker(t, dir, nil).Check(context.Background(), e)
	if f.Drift == nil || f.Drift.FilesBefore != 1 || f.Drift.FilesNow != 2 {
		t.Errorf("drift = %+v, want 1 -> 2", f.Drift)
	}
	// Removing the file again clears the drift.
	os.Remove(filepath.Join(dir, "src", "b.go"))
	if f := newChecker(t, dir, nil).Check(context.Background(), e); f.Drift != nil {
		t.Errorf("drift did not clear: %+v", f.Drift)
	}
	// An empty scope is reported at stamp time.
	e2 := entryWith("body")
	e2.Scope = []string{"/nothing/"}
	if is := newChecker(t, dir, nil).Stamp(context.Background(), e2); !hasCode(is, knowledge.CodeScopeEmpty) {
		t.Errorf("empty scope not reported: %v", is)
	}
	// No inventory means no drift and no scope state.
	cNoInv := &Checker{Root: c.Root}
	if st := cNoInv.ScopeState(context.Background(), []string{"/src/"}); st != nil {
		t.Errorf("ScopeState without inventory = %+v", st)
	}
	e3 := entryWith("body")
	e3.Scope = []string{"/src/"}
	cNoInv.Stamp(context.Background(), e3)
	if e3.ScopeState != nil {
		t.Errorf("stamp without inventory set a scope state: %+v", e3.ScopeState)
	}
	if f := cNoInv.Check(context.Background(), e3); f.Drift != nil {
		t.Errorf("drift without inventory: %+v", f.Drift)
	}
}

func TestScopeMembersAndHash(t *testing.T) {
	files := []string{"src/z.go", "src/a.go", "docs/x.md", "internal/b.go"}
	got := ScopeMembers(files, []string{"/src/"})
	if strings.Join(got, ",") != "src/a.go,src/z.go" {
		t.Errorf("ScopeMembers = %v", got)
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"src/a.go": "a", "src/z.go": "z", "docs/x.md": "x"})
	c := newChecker(t, dir, nil)
	s1 := c.ScopeState(context.Background(), []string{"/src/"})
	s2 := c.ScopeState(context.Background(), []string{"/src/"})
	if s1 == nil || s2 == nil || *s1 != *s2 {
		t.Errorf("ScopeState is not deterministic: %+v %+v", s1, s2)
	}
	s3 := c.ScopeState(context.Background(), []string{"/src/", "/docs/"})
	if s3.Files != 3 || s3.Hash == s1.Hash {
		t.Errorf("ScopeState for a wider scope = %+v", s3)
	}
}

func TestLineHashesAndLocate(t *testing.T) {
	fl := splitLines("a\nb\nc\nd\ne\nb\nc\n")
	if len(fl.lines) != 7 {
		t.Fatalf("split = %v", fl.lines)
	}
	a, ok := fl.anchor(2, 3)
	if !ok {
		t.Fatal("anchor(2,3) failed")
	}
	if got, ok := fl.locate(a, 2, 2); !ok || got != 2 {
		t.Errorf("locate near the original = %d, %v", got, ok)
	}
	// Two identical blocks: the nearest one wins.
	if got, ok := fl.locate(a, 2, 6); !ok || got != 6 {
		t.Errorf("locate with duplicates = %d, %v, want 6", got, ok)
	}
	for n := 1; n <= 3; n++ {
		start := 2
		anc, ok := fl.anchor(start, start+n-1)
		if !ok {
			continue
		}
		if got, ok := fl.locate(anc, n, start); !ok || got != start {
			t.Errorf("locate(n=%d) = %d, %v, want %d", n, got, ok, start)
		}
	}
	if _, ok := fl.anchor(0, 1); ok {
		t.Error("anchor(0,1) succeeded")
	}
	if _, ok := fl.anchor(3, 2); ok {
		t.Error("anchor with to < from succeeded")
	}
	if _, ok := fl.anchor(1, 8); ok {
		t.Error("anchor beyond the file succeeded")
	}
	if got, ok := fl.locate("not-an-anchor", 1, 1); ok {
		t.Errorf("locate of an unknown anchor = %d, %v", got, ok)
	}
	// Trailing whitespace does not change a line's hash.
	fl1 := splitLines("a \na\t\na\r\n")
	h1, _ := fl1.anchor(1, 1)
	h2, _ := fl1.anchor(2, 2)
	h3, _ := fl1.anchor(3, 3)
	if h1 != h2 || h2 != h3 {
		t.Errorf("normLine did not ignore trailing whitespace: %s %s %s", h1, h2, h3)
	}
	if _, ok := (fileLines{}).anchor(1, 1); ok {
		t.Error("an empty file has an anchor")
	}
}

func TestHitIsIdempotentAcrossChecks(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"a.txt": "one\ntwo\nthree\n"})
	e := entryWith("", knowledge.Source{Path: "a.txt", Lines: knowledge.Lines{From: 2, To: 2}})
	if is := newChecker(t, dir, nil).Stamp(context.Background(), e); len(is) != 0 {
		t.Fatalf("stamp: %v", is)
	}
	c := newChecker(t, dir, nil)
	for range 3 {
		c.Check(context.Background(), e)
	}
	if len(e.Sources) != 1 {
		t.Errorf("Check mutated sources: %+v", e.Sources)
	}
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for p, c := range files {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func appendLine(t *testing.T, path, line string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, []byte(line)...), 0o644); err != nil {
		t.Fatal(err)
	}
}

func prependLines(t *testing.T, path, prefix string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append([]byte(prefix), data...), 0o644); err != nil {
		t.Fatal(err)
	}
}

func replaceLine(t *testing.T, path, old, repl string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(data), old, repl, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// FuzzAnchorSurvivesInsertions checks the property freshness relies on: when
// lines are added before and after a cited block, the block's anchor is found
// again and the lines found are exactly the cited text.
func FuzzAnchorSurvivesInsertions(f *testing.F) {
	f.Add("a\nb\nc\nd\ne\n", uint8(2), uint8(2), "x\ny", "z")
	f.Add("func f() {\n\treturn 1\n}\n\nfunc g() {}\n", uint8(1), uint8(3), "", "// end")
	f.Add("same\nsame\nsame\n", uint8(1), uint8(2), "same", "same\r")
	f.Fuzz(func(t *testing.T, text string, from, n uint8, before, after string) {
		old := splitLines(text)
		start, size := int(from)+1, int(n)+1
		a, ok := old.anchor(start, start+size-1)
		if !ok {
			return
		}
		next := splitLines(before + "\n" + text + "\n" + after)
		shift := strings.Count(before, "\n") + 1
		got, ok := next.locate(a, size, start+shift)
		if !ok {
			t.Fatalf("block %d-%d not found after inserting %d lines before it", start, start+size-1, shift)
		}
		for i := range size {
			if next.lines[got-1+i] != old.lines[start-1+i] {
				t.Fatalf("located block at %d differs from the cited block at %d: line %d is %q, want %q",
					got, start, i, next.lines[got-1+i], old.lines[start-1+i])
			}
		}
	})
}

// TestResolvePolicy is review C05/C06: Resolve accepts a relocated range,
// treats a recorded source that disappeared as staleness (no issue), and
// reports only citations that never resolved or are unrecorded.
func TestResolvePolicy(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "move.txt"), []byte(lines(5)), 0o644); err != nil {
		t.Fatal(err)
	}
	c := newChecker(t, dir, nil)
	e := entryWith("See `move.txt:5`.", knowledge.Source{Path: "move.txt", Lines: knowledge.Lines{From: 5, To: 5}})
	c.Stamp(context.Background(), e)
	// The block moves to line 2, and a second recorded file disappears.
	if err := os.WriteFile(filepath.Join(dir, "move.txt"), []byte("line1\nline5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.Sources = append(e.Sources, knowledge.Source{Path: "gone.txt", Hash: "deadbeef"})
	if is := c.Resolve(e); len(is) != 0 {
		t.Errorf("relocated and missing recorded evidence reported as issues: %v", is)
	}

	// A citation that never resolved is an integrity error; one that
	// resolves but was never recorded is a tracking warning.
	e2 := entryWith("Uses [missing](docs/none.md#L1).")
	if is := c.Resolve(e2); !hasCode(is, knowledge.CodeCitation) {
		t.Errorf("unresolved citation not reported: %v", is)
	}
	e3 := entryWith("Uses `move.txt:2`.")
	if is := c.Resolve(e3); !hasCode(is, knowledge.CodeUnhashed) {
		t.Errorf("unrecorded citation not reported: %v", is)
	}
}

// TestResolveIgnoresNewlyCreatedBareProseMentions verifies F4: ordinary prose
// mentions (`config.yaml`, `.rwikiignore`) and template code examples
// (`[%s](%s.md)`) must not fail validation or trigger retroactive
// source_unhashed warnings when files with those names are created later.
func TestResolveIgnoresNewlyCreatedBareProseMentions(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "src", "export.go"), []byte("package src\n\nfunc Export() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := newChecker(t, dir, nil)
	body := strings.Join([]string{
		"Exports links using `[%s](%s.md)` and `[%s](<id>.md)` (`src/export.go:1-3`).",
		"Ignore rules load `.rwikiignore` and optional `config.yaml` when present.",
	}, "\n")
	e := entryWith(body)
	if is := c.Stamp(context.Background(), e); len(is) != 0 {
		t.Fatalf("Stamp issues = %v, want 0", is)
	}
	if len(e.Sources) != 1 || e.Sources[0].Path != "src/export.go" {
		t.Fatalf("stamped sources = %+v, want only src/export.go:1-3", e.Sources)
	}

	// Create `.rwikiignore` and `config.yaml` after the entry was stamped.
	if err := os.WriteFile(filepath.Join(dir, ".rwikiignore"), []byte("*.tmp\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("version: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c2 := newChecker(t, dir, nil)
	if is := c2.Resolve(e); len(is) != 0 {
		t.Fatalf("Resolve after creating .rwikiignore and config.yaml = %v, want 0 issues", is)
	}

	// Explicit unrecorded citations (line range or Markdown link) are still flagged.
	explicitDot := entryWith("Explicit `.rwikiignore:1`.")
	if is := c2.Resolve(explicitDot); !hasCode(is, knowledge.CodeUnhashed) {
		t.Errorf("explicit unrecorded dotfile citation not reported: %v", is)
	}
	explicitLink := entryWith("Explicit [cfg](config.yaml).")
	if is := c2.Resolve(explicitLink); !hasCode(is, knowledge.CodeUnhashed) {
		t.Errorf("explicit unrecorded Markdown link not reported: %v", is)
	}

	// E2b-1 deterministic fix: Markdown cross-links to sibling knowledge entry
	// ids (without line ranges or file extensions) must not fail as unresolved
	// source file citations, while ranged or file-like missing links still fail.
	cross := entryWith("Depends on [fsx](modules/fsx), [knowledge](modules/knowledge), and [arch](architecture) (`src/export.go:1-3`).")
	if is := c2.Stamp(context.Background(), cross); len(is) != 0 {
		t.Errorf("Stamp rejected sibling knowledge entry links: %v", is)
	}
	if is := c2.Resolve(cross); len(is) != 0 {
		t.Errorf("Resolve rejected sibling knowledge entry links: %v", is)
	}
	badRanged := entryWith("Bad link [fsx](modules/fsx#L1) (`src/export.go:1-3`).")
	if is := c2.Stamp(context.Background(), badRanged); !hasCode(is, knowledge.CodeCitation) {
		t.Errorf("ranged missing link modules/fsx#L1 should still fail: %v", is)
	}
	badFile := entryWith("Bad file [x](modules/fsx.go) (`src/export.go:1-3`).")
	if is := c2.Stamp(context.Background(), badFile); !hasCode(is, knowledge.CodeCitation) {
		t.Errorf("missing file link modules/fsx.go should still fail: %v", is)
	}
}
