package generate

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

// Workpack B1 (C-02): Inherited evidence only authorizes citations whose
// enclosing prose block is unmodified and free of changed sibling dependencies.
// Rewriting a factual claim ("zero" -> "nine") while keeping the same citation
// must be rejected with CodeSourceUnread.
func TestWorkpackBCarriedEvidenceRequiresUnmodifiedProseBlock(t *testing.T) {
	testenv.Isolate(t)
	const id = "modules/alpha"
	const alpha = "internal/alpha/alpha.go"
	const beta = "internal/beta/beta.go"
	dir := sampleProject(t)
	e := testenv.Open(t, dir)
	ctx := context.Background()

	body := fmt.Sprintf("## Changed\n\nAlpha fixture `%s:3-4`.\n\n## Retained\n\nF0 returns zero `%s:3-4`.\n", alpha, beta)
	seed := &knowledge.Entry{
		ID: id, Kind: knowledge.KindModule, Title: "Alpha", Summary: "Fixture.",
		Basis: knowledge.BasisSource, Scope: []string{"/internal/alpha/"}, Body: body,
	}
	res, err := e.Submit(ctx, []*knowledge.Entry{seed}, engine.SubmitOptions{By: "agent"})
	if err != nil || res == nil || !res.Published {
		t.Fatalf("seed submit: %v %+v", err, res)
	}
	testenv.Write(t, dir, map[string]string{
		alpha: strings.Replace(goFile("alpha", 260), "// F0 returns 0.", "// F0 returns a fixed 0.", 1),
	})

	t.Run("rewritten claim reusing unchanged citation is rejected", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.ReadAll(r.Body)
			switch calls.Add(1) {
			case 1:
				args := fmt.Sprintf(`{"path":%q,"start_line":3,"end_line":4}`, alpha)
				writeCompletion(w, "", fmt.Sprintf(`[{"id":"read","type":"function","function":{"name":"read_file","arguments":%q}}]`, args))
			case 2:
				entry := "---\nid: modules/alpha\nkind: module\ntitle: Alpha\nsummary: Fixture.\nbasis: source\n---\n\n" +
					strings.Replace(body, "F0 returns zero", "F0 returns nine", 1)
				writeCompletion(w, BeginMarker+"\n"+entry+EndMarker, "")
			default:
				t.Errorf("unexpected extra call %d", calls.Load())
				w.WriteHeader(400)
			}
		}))
		defer srv.Close()

		m := modelExecutor(t, e, srv.URL, llm.Budget{})
		rep, err := Run(ctx, e, Options{
			Executor: m, Operation: "update", Actions: map[string]bool{plan.ActionRefresh: true},
			Only: []string{id}, Repairs: -1, Concurrency: 1,
		})
		if err != nil || len(rep.Tasks) != 1 || calls.Load() != 2 {
			t.Fatalf("unexpected run: err=%v rep=%+v calls=%d", err, rep, calls.Load())
		}
		if rep.Tasks[0].Status != StatusRejected || !hasIssue(rep.Tasks[0].Issues, CodeSourceUnread) {
			t.Fatalf("rewritten claim must be rejected with source_unread: %+v", rep.Tasks[0])
		}
		e.Reset()
		it, err := e.Item(id)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(it.Entry.Body, "F0 returns nine") {
			t.Fatal("false claim was persisted")
		}
	})

	t.Run("second occurrence of carried citation in a new paragraph is rejected", func(t *testing.T) {
		e.Reset()
		it, err := e.Item(id)
		if err != nil {
			t.Fatal(err)
		}
		carried := buildCarriedEvidence(ctx, e.Root, it.Entry)
		draft, err := knowledge.Parse([]byte("---\nid: modules/alpha\nkind: module\ntitle: Alpha\nsummary: Fixture.\nbasis: source\n---\n\n" +
			"## Retained\n\nF0 returns zero `" + beta + ":3-4`.\n\n## Extra\n\nFabricated claim `" + beta + ":3-4`.\n"))
		if err != nil {
			t.Fatal(err)
		}
		if issues := unreadSources(ctx, e.Root, draft, &ReadLog{}, carried); !hasIssue(issues, CodeSourceUnread) {
			t.Fatalf("new occurrence of carried citation in new paragraph must be rejected: %+v", issues)
		}
	})

	t.Run("paragraph with a stale sibling dependency cannot carry unchanged citation", func(t *testing.T) {
		dir2 := sampleProject(t)
		e2 := testenv.Open(t, dir2)
		combinedBody := fmt.Sprintf("## Combined\n\nAlpha `%s:3-4` interacts with Beta `%s:3-4`.\n", alpha, beta)
		seed2 := &knowledge.Entry{
			ID: id, Kind: knowledge.KindModule, Title: "Alpha", Summary: "Fixture.",
			Basis: knowledge.BasisSource, Scope: []string{"/internal/alpha/"}, Body: combinedBody,
		}
		if _, err := e2.Submit(ctx, []*knowledge.Entry{seed2}, engine.SubmitOptions{By: "agent"}); err != nil {
			t.Fatal(err)
		}
		testenv.Write(t, dir2, map[string]string{
			alpha: strings.Replace(goFile("alpha", 260), "// F0 returns 0.", "// F0 changed.", 1),
		})
		e2.Reset()
		it2, err := e2.Item(id)
		if err != nil {
			t.Fatal(err)
		}
		carried := buildCarriedEvidence(ctx, e2.Root, it2.Entry)
		draft, _ := knowledge.Parse([]byte("---\nid: modules/alpha\nkind: module\ntitle: Alpha\nsummary: Fixture.\nbasis: source\n---\n\n" + combinedBody))
		// Even if alpha is read, beta sits in the same paragraph whose dependency changed!
		log := &ReadLog{}
		alphaData, _ := e2.Root.ReadFile(alpha, e2.Root.MaxReadBytes)
		log.Note(alpha, alphaData)
		if issues := unreadSources(ctx, e2.Root, draft, log, carried); !hasIssue(issues, CodeSourceUnread) {
			t.Fatalf("unchanged citation in a paragraph with a changed sibling dependency must require re-read: %+v", issues)
		}
	})
}

// Workpack B2 (C-04): All carried evidence paths (including out-of-scope files
// never re-read by the model) must be version-checked at submit time so post-
// prepare edits cannot slip through publication.
func TestWorkpackBCarriedOutOfScopeVersionVerifiedAtSubmit(t *testing.T) {
	testenv.Isolate(t)
	dir := testenv.GitProject(t, map[string]string{
		"go.mod":              "module example.com/b2\n\ngo 1.22\n",
		"internal/a/a.go":     "package a\n\nfunc A() {}\n",
		"internal/other/o.go": "package other\n\nfunc O1() {}\nfunc O2() {}\nfunc O3() {}\n",
	})
	e := testenv.Open(t, dir)
	ctx := context.Background()

	seed := &knowledge.Entry{
		ID: "modules/a", Kind: knowledge.KindModule, Title: "A", Summary: "Out-of-scope test.",
		Scope: []string{"internal/a/"}, Basis: knowledge.BasisSource,
		Body: "## Out\n\nStable out-of-scope claim `internal/other/o.go:1-3`.\n",
	}
	if sr, err := e.Submit(ctx, []*knowledge.Entry{seed}, engine.SubmitOptions{By: "agent"}); err != nil {
		t.Fatalf("seed submit failed: %v res=%+v", err, sr)
	}
	it, err := e.Item("modules/a")
	if err != nil {
		t.Fatal(err)
	}
	carried := buildCarriedEvidence(ctx, e.Root, it.Entry)
	if carried == nil || carried.Hashes()["internal/other/o.go"] == "" {
		t.Fatalf("expected prepare-time hash for out-of-scope carried path, got %+v", carried)
	}

	// Mutate the out-of-scope file after prepare (never read by model, outside snapshot).
	if err := os.WriteFile(filepath.Join(dir, "internal/other/o.go"),
		[]byte("package other\n\nfunc O1() { panic(\"mutated\") }\nfunc O2() {}\nfunc O3() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	task := plan.Task{ID: "modules/a", Kind: knowledge.KindModule, Action: plan.ActionRefresh, Scope: []string{"internal/a/"}}
	exec := &ModelExecutor{Client: llm.NewClient(llm.Config{Model: "fixture"}, llm.NewMeter(llm.Budget{}))}
	r := &runner{eng: e, o: Options{Executor: exec}, rep: &Report{}, writes: newRunWrites(e, []plan.Task{task})}
	reply := BeginMarker + "\n---\nid: modules/a\nkind: module\ntitle: A\nsummary: Out-of-scope test.\nscope:\n  - internal/a/\nbasis: source\n---\n\n## Out\n\nStable out-of-scope claim `internal/other/o.go:1-3`.\n" + EndMarker

	res, _, issues, err := r.submitAttempt(ctx, task, reply, e.Store.CurrentRevision("modules/a"), map[string]string{}, &ReadLog{}, carried, nil)
	if err == nil || (res != nil && res.Published) {
		t.Fatalf("post-prepare mutation of out-of-scope carried file must fail: res=%+v issues=%+v err=%v", res, issues, err)
	}
	if !hasIssue(issues, CodeSourceUnread) && !hasIssue(issues, engine.CodeSourceChanged) {
		t.Fatalf("expected source_unread or source_changed, got %+v", issues)
	}

	// Also verify editing an UN-CITED line of the out-of-scope file triggers CodeSourceChanged via ReadHashes!
	e.Reset()
	if err := os.WriteFile(filepath.Join(dir, "internal/other/o.go"),
		[]byte("package other\n\nfunc O1() {}\nfunc O2() {}\nfunc O3() {}\n// appended after prepare\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res2, _, issues2, err2 := r.submitAttempt(ctx, task, reply, e.Store.CurrentRevision("modules/a"), map[string]string{}, &ReadLog{}, carried, nil)
	if err2 == nil || (res2 != nil && res2.Published) {
		t.Fatalf("out-of-scope file hash change after prepare must be caught by Submit ReadHashes: res=%+v issues=%+v err=%v", res2, issues2, err2)
	}
}

// Workpack B3 (E-03): SourceMoved is NEVER auto-inherited—content-only anchor
// matching cannot distinguish deleted+duplicate blocks, renames, or re-adds.
func TestWorkpackBSourceMovedNeverAutoInherited(t *testing.T) {
	testenv.Isolate(t)
	ctx := context.Background()

	t.Run("deleted original block matching pre-existing duplicate", func(t *testing.T) {
		orig := "package p\n\nfunc A() {\n\t_ = 1\n}\n\nfunc B() {\n\t_ = 2\n}\n\nfunc A() {\n\t_ = 1\n}\n"
		dir := testenv.GitProject(t, map[string]string{"go.mod": "module example.com/b3\n\ngo 1.22\n", "dup.go": orig})
		e := testenv.Open(t, dir)
		entry := &knowledge.Entry{
			ID: "m/x", Kind: knowledge.KindModule, Title: "x", Summary: "s", Basis: knowledge.BasisSource,
			Body: "## A\n\nSee `dup.go:3-5`.\n",
		}
		ck := &evidence.Checker{Root: e.Root, Inventory: e.Root.Files}
		if issues := ck.Stamp(ctx, entry); len(issues) != 0 {
			t.Fatal(issues)
		}
		edited := "package p\n\nfunc C() {\n\t_ = 3\n}\n\nfunc B() {\n\t_ = 2\n}\n\nfunc A() {\n\t_ = 1\n}\n"
		if err := os.WriteFile(filepath.Join(dir, "dup.go"), []byte(edited), 0o644); err != nil {
			t.Fatal(err)
		}
		ce := buildCarriedEvidence(ctx, e.Root, entry)
		if ce != nil && (ce.Contains("dup.go", knowledge.Lines{From: 11, To: 13}) || ce.Contains("dup.go", knowledge.Lines{From: 3, To: 5})) {
			t.Fatalf("deleted block retargeted to duplicate must never be carried: %+v", ce)
		}
		draft := &knowledge.Entry{Body: "## A\n\nSee `dup.go:11-13`.\n"}
		if issues := unreadSources(ctx, e.Root, draft, &ReadLog{}, ce); !hasIssue(issues, CodeSourceUnread) {
			t.Fatalf("retargeted moved citation must require re-read: %+v", issues)
		}
	})

	t.Run("normal shifted block also requires re-read rather than blind carry", func(t *testing.T) {
		orig := "package p\n\nfunc One() {}\nfunc Two() {}\n"
		dir := testenv.GitProject(t, map[string]string{"go.mod": "module example.com/b3b\n\ngo 1.22\n", "p.go": orig})
		e := testenv.Open(t, dir)
		entry := &knowledge.Entry{
			ID: "m/x", Kind: knowledge.KindModule, Title: "x", Summary: "s", Basis: knowledge.BasisSource,
			Body: "## One\n\nSee `p.go:3-4`.\n",
		}
		ck := &evidence.Checker{Root: e.Root, Inventory: e.Root.Files}
		if issues := ck.Stamp(ctx, entry); len(issues) != 0 {
			t.Fatal(issues)
		}
		if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte("// inserted\n"+orig), 0o644); err != nil {
			t.Fatal(err)
		}
		ce := buildCarriedEvidence(ctx, e.Root, entry)
		if ce == nil || len(ce.movedHints) != 1 || !strings.Contains(ce.movedHints[0], "re-read to verify") {
			t.Fatalf("expected re-read moved hint, got %+v", ce)
		}
		if ce.Contains("p.go", knowledge.Lines{From: 4, To: 5}) {
			t.Fatal("SourceMoved must not grant automatic carried authorization")
		}
		draft := &knowledge.Entry{Body: "## One\n\nSee `p.go:4-5`.\n"}
		if issues := unreadSources(ctx, e.Root, draft, &ReadLog{}, ce); !hasIssue(issues, CodeSourceUnread) {
			t.Fatalf("shifted citation without re-read must be rejected: %+v", issues)
		}
	})
}

// Workpack B4 (C-05): An unranged whole-file source requires complete 1..N
// full-file coverage via read_file; reading a single line cannot authorize a
// whole-file citation.
func TestWorkpackBWholeFileCitationRequiresFullCoverage(t *testing.T) {
	testenv.Isolate(t)
	dir := testenv.GitProject(t, map[string]string{
		"go.mod":           "module example.com/b4\n\ngo 1.22\n",
		"internal/ev/f.go": "package ev\n\nfunc A() {}\nfunc B() {}\nfunc C() {}\n",
	})
	e := testenv.Open(t, dir)
	ctx := context.Background()
	h, err := e.Root.HashFile("internal/ev/f.go")
	if err != nil {
		t.Fatal(err)
	}
	en, err := knowledge.Parse([]byte(`---
id: modules/f
kind: module
title: f
summary: Whole file source.
sources:
  - path: internal/ev/f.go
basis: source
---

## Body

Whole-file description.
`))
	if err != nil {
		t.Fatal(err)
	}

	// Reading only line 1 of a 5-line file MUST be rejected!
	partial := &ReadLog{}
	partial.noteVisibleRanges("internal/ev/f.go", h, []lineRange{{1, 1}}, true)
	issues := unreadSources(ctx, e.Root, en, partial, nil)
	if !hasIssue(issues, CodeSourceUnread) {
		t.Fatalf("1-line read must NOT authorize whole-file source: %+v", issues)
	}

	// Reading all 5 lines (even across two chunks 1-2 and 3-5) MUST be accepted!
	full := &ReadLog{}
	full.noteVisibleRanges("internal/ev/f.go", h, []lineRange{{1, 2}}, true)
	full.noteVisibleRanges("internal/ev/f.go", h, []lineRange{{3, 5}}, true)
	if issues2 := unreadSources(ctx, e.Root, en, full, nil); hasIssue(issues2, CodeSourceUnread) {
		t.Fatalf("complete 1-5 read_file coverage must authorize whole-file source: %+v", issues2)
	}
}
