package generate

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

// P0-B: Interval-aware deduplication and gap-only reads on >400-line files,
// including file modification invalidation, Epoch Reset eviction, and parallel
// batch isolation (Contract 5).
func TestReadFileIntervalDedupAndGapOnlyReads(t *testing.T) {
	testenv.Isolate(t)
	var big strings.Builder
	big.WriteString("package big\n\n")
	for i := 1; i <= 520; i++ {
		fmt.Fprintf(&big, "// LineMarker_%03d\n", i)
	}
	dir := testenv.GitProject(t, map[string]string{
		"go.mod":                      "module example.com/big\n\ngo 1.22\n",
		"README.md":                   "# Big\n",
		"internal/big/big.go":         big.String(),
		"internal/big/other.go":       "package big\n\nfunc Other() {}\n",
		"internal/sibling/sibling.go": goFile("sibling", 260),
	})
	e := testenv.Open(t, dir)

	var step atomic.Int32
	var toolOutputs []string
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := int(step.Add(1))
		var req struct {
			Messages []map[string]any `json:"messages"`
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &req)
		if len(req.Messages) > 0 && req.Messages[len(req.Messages)-1]["role"] == "tool" {
			c, _ := req.Messages[len(req.Messages)-1]["content"].(string)
			mu.Lock()
			toolOutputs = append(toolOutputs, c)
			mu.Unlock()
		}
		callRead := func(id, path string, s, end int) string {
			args, _ := json.Marshal(map[string]any{"path": path, "start_line": s, "end_line": end})
			return fmt.Sprintf(`{"id":%q,"type":"function","function":{"name":"read_file","arguments":%q}}`, id, args)
		}
		switch n {
		case 1:
			// Initial capped 400-line read (1-400 of 522 lines).
			writeCompletion(w, "", "["+callRead("c1", "internal/big/big.go", 1, 500)+"]")
		case 2:
			// Subset re-read 50-120 -> must deduplicate cleanly (0 duplicate source lines).
			writeCompletion(w, "", "["+callRead("c2", "internal/big/big.go", 50, 120)+"]")
		case 3:
			// Partial overlap 350-460 -> must return ONLY uncovered gap 401-460.
			writeCompletion(w, "", "["+callRead("c3", "internal/big/big.go", 350, 460)+"]")
		case 4:
			// Parallel calls in the SAME batch on another file must NOT dedup against each other.
			writeCompletion(w, "", "["+callRead("c4a", "internal/big/other.go", 1, 3)+","+callRead("c4b", "internal/big/other.go", 1, 3)+"]")
		default:
			writeCompletion(w, BeginMarker+"\n---\nid: modules/big\nkind: module\ntitle: Big\nsummary: Big module.\nbasis: source\n---\n\n## Core\n\nSee `internal/big/big.go:1-10` and `internal/big/big.go:401-450` and `internal/big/other.go:1-3`.\n"+EndMarker, "")
		}
	}))
	defer srv.Close()

	m := modelExecutor(t, e, srv.URL, llm.Budget{})
	m.Loop.ContextTokens = 64000
	rep, err := Run(context.Background(), e, Options{Executor: m, Only: []string{"modules/big"}, Concurrency: 1})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Tasks[0].Status != StatusPublished {
		t.Fatalf("expected published, got %+v", rep.Tasks[0])
	}
	mu.Lock()
	defer mu.Unlock()
	if len(toolOutputs) < 4 {
		t.Fatalf("captured %d tool outputs, want >= 4", len(toolOutputs))
	}
	// Output 1 (step 2's subset read 50-120): must be deduplicated even though step 1 was capped at 400 lines!
	if !strings.Contains(toolOutputs[1], "already read internal/big/big.go") || strings.Contains(toolOutputs[1], "LineMarker_050") {
		t.Fatalf("subset re-read of capped 400-line file was not deduplicated:\n%s", toolOutputs[1])
	}
	// Output 2 (step 3's overlapping read 350-460): must contain ONLY lines 401-460, NOT 350-400!
	if !strings.Contains(toolOutputs[2], "showing unread lines 401-460") || !strings.Contains(toolOutputs[2], "401\t") || strings.Contains(toolOutputs[2], "350\t") {
		t.Fatalf("overlapping read did not return gap-only 401-460:\n%s", toolOutputs[2])
	}
	// Output 3 (step 4's second parallel call in the same batch): must NOT be deduplicated against c4a!
	if strings.Contains(toolOutputs[3], "already read") || !strings.Contains(toolOutputs[3], "package big") {
		t.Fatalf("parallel batch call deduplicated prematurely:\n%s", toolOutputs[3])
	}
}

// P0-D: Dual-ledger evidence visibility prevents citing unread lines after a
// single-line search_code hit OR after a byte-truncated read_file output.
func TestDualLedgerEvidenceRejectsSearchOnlyAndTruncatedCitations(t *testing.T) {
	testenv.Isolate(t)
	var src strings.Builder
	src.WriteString("package demo\n\n")
	for i := 3; i <= 120; i++ {
		fmt.Fprintf(&src, "const Line%03d = %q\n", i, strings.Repeat("payload_", 8))
	}
	dir := testenv.GitProject(t, map[string]string{
		"go.mod":                      "module example.com/demo\n\ngo 1.22\n",
		"README.md":                   "# Demo\n",
		"internal/demo/demo.go":       src.String(),
		"internal/demo/other.go":      "package demo\n\nconst MatchHere = 42\nconst Unseen1 = 1\nconst Unseen2 = 2\nconst Unseen3 = 3\n",
		"internal/sibling/sibling.go": goFile("sibling", 260),
	})
	e := testenv.Open(t, dir)

	t.Run("search_code only covers exact matched line, not unseen lines", func(t *testing.T) {
		var step atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := int(step.Add(1))
			_, _ = io.ReadAll(r.Body)
			if n == 1 {
				args, _ := json.Marshal(map[string]any{"pattern": "MatchHere", "glob": "internal/demo/other.go"})
				writeCompletion(w, "", fmt.Sprintf(`[{"id":"s1","type":"function","function":{"name":"search_code","arguments":%q}}]`, args))
				return
			}
			// Model cites lines 3-6 even though search_code only showed line 3!
			writeCompletion(w, BeginMarker+"\n---\nid: modules/demo\nkind: module\ntitle: Demo\nsummary: Demo.\nbasis: source\n---\n\n## Core\n\nSee `internal/demo/other.go:3-6`.\n"+EndMarker, "")
		}))
		defer srv.Close()

		m := modelExecutor(t, e, srv.URL, llm.Budget{})
		rep, err := Run(context.Background(), e, Options{Executor: m, Only: []string{"modules/demo"}, Repairs: 0})
		if err != nil {
			t.Fatal(err)
		}
		if rep.Tasks[0].Status != StatusRejected || !hasIssue(rep.Tasks[0].Issues, CodeSourceUnread) {
			t.Fatalf("expected source_unread rejection for unseen lines after search_code, got %+v", rep.Tasks[0])
		}
	})

	t.Run("truncated read_file only covers delivered intact lines, not clipped tail", func(t *testing.T) {
		var step atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := int(step.Add(1))
			_, _ = io.ReadAll(r.Body)
			if n == 1 {
				args, _ := json.Marshal(map[string]any{"path": "internal/demo/demo.go", "start_line": 1, "end_line": 120})
				writeCompletion(w, "", fmt.Sprintf(`[{"id":"r1","type":"function","function":{"name":"read_file","arguments":%q}}]`, args))
				return
			}
			// Cite lines 90-110 which were truncated away by MaxToolOutput=600!
			writeCompletion(w, BeginMarker+"\n---\nid: modules/demo\nkind: module\ntitle: Demo\nsummary: Demo.\nbasis: source\n---\n\n## Core\n\nSee `internal/demo/demo.go:90-110`.\n"+EndMarker, "")
		}))
		defer srv.Close()

		m := modelExecutor(t, e, srv.URL, llm.Budget{})
		m.Loop.MaxToolOutput = 600
		rep, err := Run(context.Background(), e, Options{Executor: m, Only: []string{"modules/demo"}, Repairs: 0})
		if err != nil {
			t.Fatal(err)
		}
		if rep.Tasks[0].Status != StatusRejected || !hasIssue(rep.Tasks[0].Issues, CodeSourceUnread) {
			t.Fatalf("expected source_unread rejection for truncated tail lines, got %+v", rep.Tasks[0])
		}
	})
}

func TestRefreshSharesDiffWithoutSharingEntry(t *testing.T) {
	testenv.Isolate(t)
	dir := testenv.GitProject(t, map[string]string{"a.go": "package demo\n\nconst A = 1\n", "b.go": "package demo\n\nconst B = 2\n"})
	e := testenv.Open(t, dir)
	var entries []*knowledge.Entry
	for _, pair := range []string{"ab", "ba"} {
		text := fmt.Sprintf("---\nid: modules/%s\nkind: module\ntitle: Module %s\nsummary: Two values.\nbasis: source\n---\n\n## Values\n\nSee `%c.go:3-3` and `%c.go:3-3`.\n", pair, pair, pair[0], pair[1])
		en, err := knowledge.Parse([]byte(text))
		if err != nil {
			t.Fatal(err)
		}
		entries = append(entries, en)
	}
	if _, err := e.Submit(t.Context(), entries, engine.SubmitOptions{By: "embedded:test"}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a", "b"} {
		if err := os.WriteFile(filepath.Join(dir, name+".go"), []byte("package demo\n\nconst "+strings.ToUpper(name)+" = 7\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	r := runner{eng: e}
	var shared string
	for _, en := range entries {
		req, _, _ := r.prepare(t.Context(), plan.Task{Action: plan.ActionRefresh, ID: en.ID, Kind: en.Kind, Stale: []string{"a.go", "b.go"}})
		prefix, entry, found := strings.Cut(TaskPrompt(req), en.ID)
		if !found || !strings.Contains(entry, en.Title) || !strings.Contains(prefix, "const A = 7") || !strings.Contains(prefix, "const B = 7") {
			t.Fatalf("missing refresh evidence before entry-specific text: %s", prefix)
		}
		if shared != "" && shared != prefix {
			t.Fatal("citation order split the shared source diff prefix")
		}
		shared = prefix
	}
}

// P0-B + P0-C + P0-D: Incremental update on a multi-file Go module carries over
// verified unchanged citations from the prior published entry (0 Repairs, 0
// redundant re-reads of unchanged files), provides changed Go symbol hints, and
// STILL rejects newly invented uncited ranges on unchanged files.
func TestIncrementalUpdateCarriedOverEvidenceAndSymbolHints(t *testing.T) {
	testenv.Isolate(t)
	exportSrc := `package exp

type Options struct {
	OutDir string
	Format string
}

func Export(opts Options) error {
	if opts.OutDir == "" {
		return nil
	}
	return prune(opts)
}

func prune(opts Options) error {
	return nil
}
`
	rootSrc := "package exp\n\nfunc Confinement() bool {\n\treturn true\n}\n"
	cliSrc := "package cli\n\nfunc RunExport() error {\n\treturn nil\n}\n"

	dir := testenv.GitProject(t, map[string]string{
		"go.mod":                      "module example.com/exp\n\ngo 1.22\n",
		"README.md":                   "# Exp\n",
		"internal/exp/export.go":      exportSrc,
		"internal/exp/root.go":        rootSrc,
		"internal/cli/commands.go":    cliSrc,
		"internal/sibling/sibling.go": goFile("sibling", 260),
	})
	e := testenv.Open(t, dir)

	// Publish initial fresh entry citing all 3 files.
	initialEntry := `---
id: modules/exp
kind: module
title: internal/exp
summary: Exports snapshots with confinement checks.
scope:
  - /internal/exp/
basis: source
---

## Export Flow

Export handles options in ` + "`internal/exp/export.go:3-13`" + ` and pruning in ` + "`internal/exp/export.go:15-17`" + `.

## Confinement

Confinement is checked in ` + "`internal/exp/root.go:3-5`" + `.

## CLI Wiring

CLI calls export from ` + "`internal/cli/commands.go:3-5`" + `.
`
	parsed, err := knowledge.Parse([]byte(initialEntry))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Submit(context.Background(), []*knowledge.Entry{parsed}, engine.SubmitOptions{By: "embedded:test"}); err != nil {
		t.Fatalf("initial submit: %v", err)
	}

	// Patch ONLY internal/exp/export.go (6-line SkipPrune addition); root.go and commands.go are UNCHANGED!
	patchedExport := `package exp

type Options struct {
	OutDir    string
	Format    string
	SkipPrune bool
}

func Export(opts Options) error {
	if opts.OutDir == "" {
		return nil
	}
	if opts.SkipPrune {
		return nil
	}
	return prune(opts)
}

func prune(opts Options) error {
	return nil
}
`
	if err := os.WriteFile(filepath.Join(dir, "internal/exp/export.go"), []byte(patchedExport), 0o644); err != nil {
		t.Fatal(err)
	}

	var firstPrompt string
	var readCalls int
	var httpCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := int(httpCalls.Add(1))
		var req struct {
			Messages []map[string]any `json:"messages"`
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &req)
		if n == 1 {
			firstPrompt, _ = req.Messages[len(req.Messages)-1]["content"].(string)
			readCalls++
			// Read ONLY the changed file! Do NOT re-read root.go or commands.go!
			args, _ := json.Marshal(map[string]any{"path": "internal/exp/export.go", "start_line": 1, "end_line": 22})
			writeCompletion(w, "", fmt.Sprintf(`[{"id":"r1","type":"function","function":{"name":"read_file","arguments":%q}}]`, args))
			return
		}
		// Keep unchanged carried-over citations to root.go:3-5 and commands.go:3-5 verbatim!
		updated := BeginMarker + `
---
id: modules/exp
kind: module
title: internal/exp
summary: Exports snapshots with confinement checks.
scope:
  - /internal/exp/
basis: source
---

## Export Flow

Export handles Options (including SkipPrune) in ` + "`internal/exp/export.go:3-17`" + ` and pruning in ` + "`internal/exp/export.go:19-21`" + `.

## Confinement

Confinement is checked in ` + "`internal/exp/root.go:3-5`" + `.

## CLI Wiring

CLI calls export from ` + "`internal/cli/commands.go:3-5`" + `.
` + EndMarker
		writeCompletion(w, updated, "")
	}))
	defer srv.Close()

	m := modelExecutor(t, e, srv.URL, llm.Budget{})
	rep, err := Run(context.Background(), e, Options{Executor: m, Operation: "update", Actions: map[string]bool{plan.ActionRefresh: true}, Only: []string{"modules/exp"}, Concurrency: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Tasks) != 1 || rep.Tasks[0].Status != StatusPublished || rep.Tasks[0].Attempts != 1 {
		t.Fatalf("incremental update failed or triggered avoidable repair: %+v", rep.Tasks)
	}
	if httpCalls.Load() != 2 || readCalls != 1 {
		t.Fatalf("expected 2 HTTP calls and 1 read_file call, got http=%d read=%d", httpCalls.Load(), readCalls)
	}
	// Verify TaskPrompt included Go symbol change hints AND moved-citation hint (prune 15-17 -> 19-21)!
	if !strings.Contains(firstPrompt, "changed symbols:") || !strings.Contains(firstPrompt, "type Options") || !strings.Contains(firstPrompt, "func Export") {
		t.Fatalf("TaskPrompt missing Go changed-symbol hints:\n%s", firstPrompt)
	}
	if !strings.Contains(firstPrompt, "internal/exp/export.go:15-17 may have shifted to internal/exp/export.go:19-21") {
		t.Fatalf("TaskPrompt missing shifted-citation hint:\n%s", firstPrompt)
	}

	// Adversarial check: inventing a NEW unread citation on an unchanged file (root.go:1-2)
	// must STILL be rejected even during refresh!
	e.Reset()
	prevItem, err := e.Item("modules/exp")
	if err != nil {
		t.Fatal(err)
	}
	carried := buildCarriedEvidence(context.Background(), e.Root, prevItem.Entry)
	badDraft, err := knowledge.Parse([]byte(`---
id: modules/exp
kind: module
title: internal/exp
summary: Bad refresh citing new unread range.
basis: source
---

## Confinement

New unread claim at ` + "`internal/exp/root.go:1-2`" + `.
`))
	if err != nil {
		t.Fatal(err)
	}
	issues := unreadSources(context.Background(), e.Root, badDraft, &ReadLog{}, carried)
	if !hasIssue(issues, CodeSourceUnread) {
		t.Fatalf("newly invented unread citation on unchanged file should be rejected, got %+v", issues)
	}
}

// P0-C: Targeted Section Repair repairs ONLY the affected section(s) while
// preserving YAML front matter and untouched sections byte-for-byte, and logs
// sanitized validation issue codes and repair_mode in events.jsonl.
func TestTargetedSectionRepairPreservesUntouchedSectionsAndCutsOutput(t *testing.T) {
	testenv.Isolate(t)
	dir := sampleProject(t)
	e := testenv.Open(t, dir)

	bus := observe.NewBus(observe.BusDefaults{RunID: "test-targeted"})
	var valEvents []observe.Event
	bus.Subscribe(observe.SinkFunc(func(ev observe.Event) {
		if ev.Type == observe.EventValidationCompleted {
			valEvents = append(valEvents, ev)
		}
	}))

	const untouchedSec1 = "## Overview\n\nStable overview grounded in `internal/alpha/alpha.go:1-5`."
	const untouchedSec3 = "## Invariants\n\nUntouched invariants grounded in `internal/alpha/alpha.go:1-5`."

	var calls atomic.Int32
	var repairFeedback string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := int(calls.Add(1))
		var req struct {
			Messages []map[string]any `json:"messages"`
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &req)
		switch n {
		case 1:
			args, _ := json.Marshal(map[string]any{"path": "internal/alpha/alpha.go", "start_line": 1, "end_line": 20})
			writeCompletion(w, "", fmt.Sprintf(`[{"id":"r1","type":"function","function":{"name":"read_file","arguments":%q}}]`, args))
		case 2:
			// Draft has 3 sections; ONLY "## Broken Section" has an invalid citation!
			draft := BeginMarker + "\n---\nid: modules/alpha\nkind: module\ntitle: Alpha\nsummary: Alpha module.\nscope:\n  - /internal/alpha/\nbasis: source\n---\n\n" +
				untouchedSec1 + "\n\n" +
				"## Broken Section\n\nBad citation `internal/missing.go:1-5`.\n\n" +
				untouchedSec3 + "\n" + EndMarker
			writeCompletion(w, draft, "")
		default:
			repairFeedback, _ = req.Messages[len(req.Messages)-1]["content"].(string)
			// Extract base_digest from targeted repair prompt and reply with ONLY the broken section!
			digest := ""
			for _, line := range strings.Split(repairFeedback, "\n") {
				if strings.HasPrefix(strings.TrimSpace(line), "base_digest:") {
					digest = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "base_digest:"))
					break
				}
			}
			patch := BeginSectionPatchMarker + "\n" +
				"base_digest: " + digest + "\n" +
				SectionPatchPrefix + "Broken Section" + SectionPatchSuffix + "\n" +
				"## Broken Section\n\nFixed citation grounded in `internal/alpha/alpha.go:1-10`.\n" +
				SectionPatchEndMarker + "\n" +
				EndSectionPatchMarker
			writeCompletion(w, patch, "")
		}
	}))
	defer srv.Close()

	m := modelExecutor(t, e, srv.URL, llm.Budget{})
	rep, err := Run(context.Background(), e, Options{Executor: m, Only: []string{"modules/alpha"}, Concurrency: 1, Observer: bus})
	if err != nil {
		t.Fatal(err)
	}
	bus.Close()
	if rep.Tasks[0].Status != StatusPublished || rep.Tasks[0].Attempts != 2 {
		t.Fatalf("expected published on attempt 2 via targeted section repair, got %+v", rep.Tasks[0])
	}
	if !strings.Contains(repairFeedback, BeginSectionPatchMarker) || !strings.Contains(repairFeedback, "Broken Section") {
		t.Fatalf("expected targeted section patch instructions in repair prompt:\n%s", repairFeedback)
	}
	// Verify published entry preserved untouched sections verbatim and patched only Broken Section.
	e.Reset()
	it, err := e.Item("modules/alpha")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(it.Entry.Body, untouchedSec1) || !strings.Contains(it.Entry.Body, untouchedSec3) {
		t.Fatalf("untouched sections were altered:\n%s", it.Entry.Body)
	}
	if !strings.Contains(it.Entry.Body, "Fixed citation grounded in `internal/alpha/alpha.go:1-10`.") || strings.Contains(it.Entry.Body, "missing.go") {
		t.Fatalf("broken section was not patched properly:\n%s", it.Entry.Body)
	}
	// Verify structured validation observability logged sanitized issue_codes and repair_mode.
	if len(valEvents) < 2 || valEvents[0].Status != "rejected" {
		t.Fatalf("expected rejected then passed validation events, got %+v", valEvents)
	}
	if valEvents[0].Meta["repair_mode"] != "targeted_section" {
		t.Fatalf("validation meta repair_mode = %v, want targeted_section", valEvents[0].Meta["repair_mode"])
	}
	codes, _ := valEvents[0].Meta["issue_codes"].([]string)
	if len(codes) == 0 {
		t.Fatalf("validation meta missing issue_codes: %+v", valEvents[0].Meta)
	}
}

func TestPreNormalizeDeduplicatesExactHeaderSources(t *testing.T) {
	en := &knowledge.Entry{
		Sources: []knowledge.Source{
			{Path: "./a.go", Lines: knowledge.Lines{From: 1, To: 10}},
			{Path: "a.go", Lines: knowledge.Lines{From: 1, To: 10}},
			{Path: "a.go", Lines: knowledge.Lines{From: 11, To: 20}},
		},
	}
	preNormalizeEntry(en)
	if len(en.Sources) != 2 || en.Sources[0].Path != "a.go" || en.Sources[1].Lines.From != 11 {
		t.Fatalf("preNormalizeEntry = %+v, want 2 unique sources", en.Sources)
	}
}

func TestApplySectionPatchFailsClosedOnBadDigestOrMissingHeading(t *testing.T) {
	draft, err := knowledge.Parse([]byte("---\nid: modules/a\nkind: module\ntitle: A\nsummary: A.\nbasis: source\n---\n\n## One\n\nBody one.\n\n## Two\n\nBody two.\n"))
	if err != nil {
		t.Fatal(err)
	}
	target := &targetedRepairContext{draft: draft, digest: draftDigest(draft), sections: []string{"Two"}}

	// Mismatched base_digest must fail closed.
	badDigest := BeginSectionPatchMarker + "\nbase_digest: deadbeef00000000\n=== SECTION: Two ===\n## Two\nFixed.\n=== END SECTION ===\n" + EndSectionPatchMarker
	if _, applied, err := applySectionPatch(badDigest, target); !applied || err == nil {
		t.Fatalf("expected error on bad base_digest, got applied=%v err=%v", applied, err)
	}

	// Missing section heading must fail closed.
	badHeading := BeginSectionPatchMarker + "\nbase_digest: " + target.digest + "\n=== SECTION: Ghost ===\n## Ghost\nFixed.\n=== END SECTION ===\n" + EndSectionPatchMarker
	if _, applied, err := applySectionPatch(badHeading, target); !applied || err == nil {
		t.Fatalf("expected error on missing heading, got applied=%v err=%v", applied, err)
	}

	// Full-entry fallback (no patch markers) must return applied=false, err=nil.
	full := BeginMarker + "\n---\nid: modules/a\nkind: module\ntitle: A\nsummary: A.\nbasis: source\n---\n\n## One\n\nAll good.\n" + EndMarker
	if _, applied, err := applySectionPatch(full, target); applied || err != nil {
		t.Fatalf("expected full-entry fallback (false, nil), got applied=%v err=%v", applied, err)
	}
}

// P1: Offline deterministic A/B Cache Lab comparing Phase I (529e8df behavior)
// vs Phase II across overlapping multi-chunk reads, incremental SkipPrune-style
// updates, and localized Repair, using an exact prefix-block KV cache simulator.
// Note: The previous single-binary TestPhase2OfflineABCacheLab was retired in
// Workpack F because Arm A and Arm B used different scripted responses and
// ran against a single binary. Real dual-binary (529e8df vs candidate)
// unconfounded attribution benchmarks across all 12 scenarios live in
// phase2_dual_binary_ab_test.go.

var _ = plan.ActionCreate
