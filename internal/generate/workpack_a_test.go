package generate

import (
	"context"
	"encoding/json"
	"errors"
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
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

// Workpack A1 (C-01): search_code is strictly a localization summary and never
// grants whole-line or whole-file citation authority—whether column-clipped at
// 240 bytes or short/unclipped.
func TestWorkpackASearchCodeNeverGrantsLineOrFileEvidence(t *testing.T) {
	testenv.Isolate(t)
	const id = "modules/alpha"
	const path = "internal/alpha/alpha.go"
	const tail = "PUBLISHED_VALUE_FALSE"

	t.Run("column clipped search row rejected end-to-end", func(t *testing.T) {
		dir := sampleProject(t)
		testenv.Write(t, dir, map[string]string{
			path: "package alpha\n\n// PublicFlag " + strings.Repeat("a", 300) + " " + tail + "\n" +
				strings.TrimPrefix(goFile("alpha", 260), "package alpha\n\n"),
		})
		e := testenv.Open(t, dir)
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			switch calls.Add(1) {
			case 1:
				args := fmt.Sprintf(`{"pattern":"PublicFlag","glob":%q}`, path)
				writeCompletion(w, "", fmt.Sprintf(`[{"id":"search","type":"function","function":{"name":"search_code","arguments":%q}}]`, args))
			case 2:
				if !strings.Contains(string(body), "PublicFlag aaaa") || strings.Contains(string(body), tail) {
					t.Errorf("fixture expected clipped search row without hidden suffix")
				}
				writeCompletion(w, strings.Replace(entryFor(id, "module", path), path+":1-3", path+":3", 1), "")
			default:
				t.Errorf("unexpected extra call %d", calls.Load())
				w.WriteHeader(400)
			}
		}))
		defer srv.Close()

		m := modelExecutor(t, e, srv.URL, llm.Budget{})
		rep, err := Run(context.Background(), e, Options{Executor: m, Only: []string{id}, Concurrency: 1, Repairs: -1})
		if err != nil || len(rep.Tasks) != 1 || calls.Load() != 2 {
			t.Fatalf("unexpected run: err=%v rep=%+v calls=%d", err, rep, calls.Load())
		}
		if rep.Tasks[0].Status != StatusRejected || !hasIssue(rep.Tasks[0].Issues, CodeSourceUnread) {
			t.Fatalf("column-clipped search row must be rejected with source_unread: %+v", rep.Tasks[0])
		}
		if e.Store.Exists(id) {
			t.Fatal("entry resting on clipped search row must not be published")
		}
	})

	t.Run("unclipped short search row also does not grant citation evidence", func(t *testing.T) {
		dir := sampleProject(t)
		testenv.Write(t, dir, map[string]string{
			path: "package alpha\n\nconst ShortFlag = true\n" + strings.TrimPrefix(goFile("alpha", 260), "package alpha\n\n"),
		})
		e := testenv.Open(t, dir)
		log := &ReadLog{}
		var search llm.Tool
		for _, tl := range Tools(e.Root, log, nil) {
			if tl.Name == "search_code" {
				search = tl
			}
		}
		out, err := search.Run(context.Background(), json.RawMessage(fmt.Sprintf(`{"pattern":"ShortFlag","glob":%q}`, path)))
		if err != nil || !strings.Contains(out, path+":3: const ShortFlag = true") {
			t.Fatalf("search output = (%q, %v)", out, err)
		}
		// File snapshot hash is still recorded for TOCTOU tracking...
		if log.Hashes()[path] == "" {
			t.Fatal("expected TOCTOU file hash to be recorded for search match")
		}
		// ...but citing line 3 without read_file must still be rejected!
		draft, err := knowledge.Parse([]byte("---\nid: modules/alpha\nkind: module\ntitle: Alpha\nsummary: Alpha.\nbasis: source\n---\n\nSee `" + path + ":3`.\n"))
		if err != nil {
			t.Fatal(err)
		}
		if issues := unreadSources(context.Background(), e.Root, draft, log, nil); !hasIssue(issues, CodeSourceUnread) {
			t.Fatalf("search_code must never grant whole-line citation authority: %+v", issues)
		}
	})
}

// Workpack A2 (B/C-02 + C-03): Each tool call binds its own CallID, path, and
// exact source content hash at read time. Mid-batch version changes never merge
// or cross-attribute lines across versions, and zero-line clipped reads never
// advance the TOCTOU ledger or allow old visible lines to authenticate a newer
// file version.
func TestWorkpackAPerCallVersionBindingAndMidBatchIsolation(t *testing.T) {
	testenv.Isolate(t)
	dir := testenv.GitProject(t, map[string]string{
		"go.mod":          "module example.com/a2\n\ngo 1.22\n",
		"internal/a/a.go": "package a\n\nvar A = 1\nvar B = 2\n",
	})
	e := testenv.Open(t, dir)
	const p = "internal/a/a.go"

	t.Run("mid-batch version change stays isolated per call", func(t *testing.T) {
		log := &ReadLog{}
		var rf llm.Tool
		for _, tl := range Tools(e.Root, log, nil) {
			if tl.Name == "read_file" {
				rf = tl
			}
		}
		hOld, err := e.Root.HashFile(p)
		if err != nil {
			t.Fatal(err)
		}
		ctx1 := llm.WithToolCallID(llm.WithDeliveryTracking(context.Background()), "call-v1")
		args1 := json.RawMessage(`{"path":"internal/a/a.go","start_line":1,"end_line":3}`)
		out1, st1, err := rf.ContextAware(ctx1, args1, nil)
		if err != nil {
			t.Fatal(err)
		}

		// File edits between call 1 and call 2 within the same batch!
		edited := "// inserted\npackage a\n\nvar A = 1\nvar B = 2\n"
		if err := os.WriteFile(filepath.Join(dir, p), []byte(edited), 0o644); err != nil {
			t.Fatal(err)
		}
		hNew, err := e.Root.HashFile(p)
		if err != nil || hNew == hOld {
			t.Fatalf("hash did not change: old=%q new=%q err=%v", hOld, hNew, err)
		}
		ctx2 := llm.WithToolCallID(llm.WithDeliveryTracking(context.Background()), "call-v2")
		args2 := json.RawMessage(`{"path":"internal/a/a.go","start_line":4,"end_line":5}`)
		out2, st2, err := rf.ContextAware(ctx2, args2, nil)
		if err != nil {
			t.Fatal(err)
		}

		// Confirm deliveries in order via OnDelivery (exact CallID binding).
		rf.OnDelivery(llm.ToolDelivery{CallID: "call-v1", ToolName: "read_file", Args: args1, State: st1, Delivered: out1, Epoch: 0, Status: llm.DeliveryConfirmed})
		rf.OnDelivery(llm.ToolDelivery{CallID: "call-v2", ToolName: "read_file", Args: args2, State: st2, Delivered: out2, Epoch: 0, Status: llm.DeliveryConfirmed})

		// Version 1 keeps 1-3; version 2 keeps ONLY 4-5 (never inherits 1-3!).
		if !log.CoversVersion(p, hOld, lineRange{1, 3}) {
			t.Fatal("expected hOld to cover lines 1-3")
		}
		if miss, saw := log.MissingRanges(p, hNew, lineRange{1, 3}); !saw || fmt.Sprint(miss) != "[1-3]" {
			t.Fatalf("hNew must NOT inherit hOld lines 1-3: saw=%v miss=%v", saw, miss)
		}
		if !log.CoversVersion(p, hNew, lineRange{4, 5}) {
			t.Fatal("expected hNew to cover lines 4-5")
		}
		// Entry citing 1-3 against post-edit file (whose effective ReadHashes now holds hNew)
		// must be rejected with source_unread!
		en, err := knowledge.Parse([]byte("---\nid: modules/a\nkind: module\ntitle: A\nsummary: A.\nbasis: source\n---\n\nSee `internal/a/a.go:1-3`.\n"))
		if err != nil {
			t.Fatal(err)
		}
		if issues := unreadSources(context.Background(), e.Root, en, log, nil); !hasIssue(issues, CodeSourceUnread) {
			t.Fatalf("citing hOld lines 1-3 against hNew must be rejected: %+v", issues)
		}
	})

	t.Run("zero-line clipped read neither advances TOCTOU nor authorizes new version", func(t *testing.T) {
		dir2 := sampleProject(t)
		e2 := testenv.Open(t, dir2)
		const ap = "internal/alpha/alpha.go"
		log := &ReadLog{}
		var rf llm.Tool
		for _, tl := range Tools(e2.Root, log, nil) {
			if tl.Name == "read_file" {
				rf = tl
			}
		}
		ctx := llm.WithDeliveryTracking(context.Background())
		args := json.RawMessage(`{"path":"internal/alpha/alpha.go","start_line":1,"end_line":3}`)
		out1, st1, err := rf.ContextAware(llm.WithToolCallID(ctx, "c1"), args, nil)
		if err != nil {
			t.Fatal(err)
		}
		rf.OnDelivery(llm.ToolDelivery{CallID: "c1", ToolName: "read_file", Args: args, State: st1, Delivered: out1, Status: llm.DeliveryConfirmed})
		hOld := log.Hashes()[ap]
		snapshot := log.Hashes()

		testenv.Write(t, dir2, map[string]string{ap: "package alpha\n\n// replacement unread\n" + goFile("alpha", 260)})
		_, st2, err := rf.ContextAware(llm.WithToolCallID(ctx, "c2"), args, nil)
		if err != nil {
			t.Fatal(err)
		}
		// Second call clipped down to marker only (0 complete lines).
		rf.OnDelivery(llm.ToolDelivery{CallID: "c2", ToolName: "read_file", Args: args, State: st2, Delivered: "\n[output truncated; narrow the request]", Truncated: true, Status: llm.DeliveryConfirmed})

		if got := log.Hashes()[ap]; got != hOld {
			t.Fatalf("0-line clipped delivery advanced TOCTOU hash from %q to %q", hOld, got)
		}
		task := plan.Task{ID: "modules/alpha", Kind: knowledge.KindModule, Action: plan.ActionCreate}
		exec := &ModelExecutor{Client: llm.NewClient(llm.Config{Model: "fixture"}, llm.NewMeter(llm.Budget{}))}
		r := &runner{eng: e2, o: Options{Executor: exec}, rep: &Report{}, writes: newRunWrites(e2, []plan.Task{task})}
		res, issues, err := r.submit(context.Background(), task, entryFor("modules/alpha", "module", ap), "", snapshot, log)
		if err == nil || (res != nil && res.Published) {
			t.Fatalf("0-line clipped read of new version must not publish: res=%+v issues=%+v err=%v", res, issues, err)
		}
		if !hasIssue(issues, engine.CodeSourceChanged) && !hasIssue(issues, CodeSourceUnread) {
			t.Fatalf("expected source_changed or source_unread, got %+v", issues)
		}
	})
}

// Workpack A3 (A/C-02): Tool results whose next model request is cancelled or
// rejected before HTTP dispatch/confirmation must NEVER grant confirmed visible
// evidence in ReadLog.
func TestWorkpackAUnconfirmedToolDeliveryGrantsZeroEvidence(t *testing.T) {
	testenv.Isolate(t)
	dir := sampleProject(t)
	e := testenv.Open(t, dir)
	const ap = "internal/alpha/alpha.go"

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		if calls.Add(1) == 1 {
			// Cancel context as soon as tool call 1 is returned so the next
			// request carrying the tool result is NEVER dispatched!
			args := fmt.Sprintf(`{"path":%q,"start_line":1,"end_line":10}`, ap)
			writeCompletion(w, "", fmt.Sprintf(`[{"id":"r1","type":"function","function":{"name":"read_file","arguments":%q}}]`, args))
			cancel()
			return
		}
		t.Error("second HTTP request should never have been dispatched after cancellation")
		w.WriteHeader(500)
	}))
	defer srv.Close()

	log := &ReadLog{}
	c := llm.NewClient(llm.Config{BaseURL: srv.URL, Protocol: llm.ProtocolOpenAIChat, Model: "fixture"}, llm.NewMeter(llm.Budget{}))
	tools := Tools(e.Root, log, nil)
	_, err := c.Run(ctx, []llm.Message{
		llm.StaticMessage("system", "rules"),
		llm.StaticMessage("user", "read alpha"),
	}, tools, llm.LoopOptions{MaxSteps: 4, ContextTokens: 16000})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("expected exactly 1 HTTP call, got %d", calls.Load())
	}
	h, _ := e.Root.HashFile(ap)
	if log.HasReadFile(ap, h) {
		t.Fatal("unconfirmed tool output from cancelled next turn must not grant visible evidence")
	}
	if log.Hashes()[ap] != "" {
		t.Fatalf("unconfirmed tool output must not populate TOCTOU hashes: %v", log.Hashes())
	}
}

// Workpack A1: Byte-exact full-line verification under CRLF, missing EOF
// newline, and mid-UTF-8 truncation drops partial lines cleanly.
func TestWorkpackAFullLineVerificationUnderCRLFUTF8NoEOF(t *testing.T) {
	orig := []string{"package u", "const Msg = \"你好世界\"", "const Tail = 3"}
	// Truncated mid-UTF-8 on line 2 (no trailing newline).
	clipped := "u.go (lines 1-3 of 3)\r\n1\tpackage u\r\n2\tconst Msg = \"你好" + "\n[output truncated; narrow the request]"
	got := parseVerifiedReadRanges(clipped, true, orig)
	if fmt.Sprint(got) != "[1]" {
		t.Fatalf("expected only complete line 1, got %v", got)
	}
	// Truncated right AFTER newline of line 2 (line 2 complete, line 3 missing).
	exactBoundary := "u.go (lines 1-3 of 3)\n1\tpackage u\n2\tconst Msg = \"你好世界\"\n\n[output truncated; narrow the request]"
	got2 := parseVerifiedReadRanges(exactBoundary, true, orig)
	if fmt.Sprint(got2) != "[1-2]" {
		t.Fatalf("expected complete lines 1-2, got %v", got2)
	}
	// Corrupted line text (even with trailing newline) must not match orig.
	corrupted := "u.go (lines 1-2 of 3)\n1\tpackage u\n2\tconst Msg = \"你好\"\n"
	got3 := parseVerifiedReadRanges(corrupted, false, orig)
	if fmt.Sprint(got3) != "[1]" {
		t.Fatalf("line 2 with missing suffix must be rejected, got %v", got3)
	}
}
