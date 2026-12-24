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
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/flock"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/testenv"
	"github.com/edynasty/RepoWiki/internal/userconfig"
)

func TestMain(m *testing.M) {
	if mode := os.Getenv("RWIKI_FAKE_AGENT"); mode != "" {
		os.Exit(fakeAgent(mode))
	}
	os.Exit(m.Run())
}

func goFile(pkg string, n int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "package %s\n\n", pkg)
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "// F%d returns %d.\nfunc F%d() int { return %d }\n\n", i, i, i, i)
	}
	return b.String()
}

// sampleProject has two modules large enough to be planned separately.
func sampleProject(t *testing.T) string {
	return testenv.GitProject(t, map[string]string{
		"go.mod":                  "module example.com/sample\n\ngo 1.22\n",
		"README.md":               "# Sample\n\nA sample project.\n",
		"cmd/tool/main.go":        "package main\n\nfunc main() {}\n",
		"internal/alpha/alpha.go": goFile("alpha", 260),
		"internal/beta/beta.go":   goFile("beta", 260),
	})
}

var (
	taskRe = regexp.MustCompile(`the entry id: (\S+), kind: (\S+)`)
	readRe = regexp.MustCompile(`(?m)^Read first:\n- (\S+)`)
)

// entryFor writes a valid entry citing path:1-3.
func entryFor(id, kind, path string) string {
	return BeginMarker + "\n---\nid: " + id + "\nkind: " + kind + "\ntitle: Entry " + id +
		"\nsummary: Test entry for " + id + ".\nbasis: source\n---\n\n## Purpose\n\nSee `" + path + ":1-3`.\n" + EndMarker
}

// fakeModel is a strict OpenAI-compatible server that reads the first listed
// file and answers with an entry citing it. hook (optional) runs before each
// answer and may override it.
type fakeModel struct {
	t        *testing.T
	srv      *httptest.Server
	requests atomic.Int32
	mu       sync.Mutex
	hook     func(n int, id, path string, msgs []map[string]any) (string, bool)
}

func newFakeModel(t *testing.T) *fakeModel {
	f := &fakeModel{t: t}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeModel) serve(w http.ResponseWriter, r *http.Request) {
	n := int(f.requests.Add(1))
	var req struct {
		Messages []map[string]any `json:"messages"`
		Tools    []any            `json:"tools"`
	}
	body, _ := io.ReadAll(r.Body)
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	var id, kind, path string
	tools := 0
	for _, m := range req.Messages {
		c, _ := m["content"].(string)
		if mm := taskRe.FindStringSubmatch(c); mm != nil && id == "" {
			id, kind = mm[1], mm[2]
			if rm := readRe.FindStringSubmatch(c); rm != nil {
				path = rm[1]
			}
		}
		if m["role"] == "tool" {
			tools++
		}
	}
	if path == "" {
		path = "go.mod"
	}
	f.mu.Lock()
	hook := f.hook
	f.mu.Unlock()
	if hook != nil {
		if content, ok := hook(n, id, path, req.Messages); ok {
			writeCompletion(w, content, "")
			return
		}
	}
	if tools == 0 && len(req.Tools) > 0 {
		args, _ := json.Marshal(map[string]any{"path": path})
		writeCompletion(w, "", fmt.Sprintf(`[{"id":"call_%d","type":"function","function":{"name":"read_file","arguments":%q}}]`, n, args))
		return
	}
	writeCompletion(w, entryFor(id, kind, path), "")
}

func writeCompletion(w http.ResponseWriter, content, calls string) {
	msg := fmt.Sprintf(`{"role":"assistant","content":%s}`, mustJSON(content))
	if calls != "" {
		msg = `{"role":"assistant","content":null,"tool_calls":` + calls + `}`
	}
	fmt.Fprintf(w, `{"choices":[{"message":%s,"finish_reason":"stop"}],"usage":{"prompt_tokens":1000,"completion_tokens":100}}`, msg)
}

func mustJSON(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func modelExecutor(t *testing.T, e *engine.Engine, url string, b llm.Budget) *ModelExecutor {
	t.Helper()
	cfg := &userconfig.Config{Model: userconfig.Model{BaseURL: url, Name: "test-model"}}
	kr := func(ctx context.Context, id string) (string, error) {
		d, err := e.Store.Read(id)
		return string(d), err
	}
	m, err := NewModelExecutor(cfg, llm.NewMeter(b), e.Root, kr, "en")
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func statuses(rep *Report) map[string]string {
	out := map[string]string{}
	for _, t := range rep.Tasks {
		out[t.ID] = t.Status
	}
	return out
}

func TestEmbeddedGenerateUpdateCycle(t *testing.T) {
	testenv.Isolate(t)
	dir := sampleProject(t)
	e := testenv.Open(t, dir)
	fm := newFakeModel(t)
	ctx := context.Background()

	rep, err := Run(ctx, e, Options{Executor: modelExecutor(t, e, fm.srv.URL, llm.Budget{}), Operation: "generate"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"modules/alpha": StatusPublished, "modules/beta": StatusPublished, "architecture": StatusPublished, "overview": StatusPublished}
	if got := statuses(rep); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("statuses %v, want %v", got, want)
	}
	if int(fm.requests.Load()) != rep.Stats.Requests || rep.Stats.Requests != 8 || rep.Stats.ToolCalls != 4 {
		t.Fatalf("server saw %d requests; report %+v", fm.requests.Load(), rep.Stats)
	}
	e.Reset()
	it, err := e.Item("modules/alpha")
	if err != nil {
		t.Fatal(err)
	}
	if it.Entry.Origin.By != "embedded:test-model" || it.Entry.Origin.Run != rep.Run || !it.Entry.Managed {
		t.Fatalf("origin %+v managed %v", it.Entry.Origin, it.Entry.Managed)
	}
	if got := fmt.Sprint(it.Entry.Scope); got != "[/internal/alpha/]" {
		t.Fatalf("scope %s", got)
	}
	if st := e.Freshness(ctx, it).State; st != evidence.Fresh {
		t.Fatalf("freshness %s", st)
	}

	// Nothing changed: nothing to do, no requests.
	before := fm.requests.Load()
	rep, err = Run(ctx, e, Options{Executor: modelExecutor(t, e, fm.srv.URL, llm.Budget{}), Operation: "update",
		Actions: map[string]bool{"refresh": true, "extend": true}})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Tasks) != 0 || fm.requests.Load() != before {
		t.Fatalf("no-op update ran %d tasks, %d requests", len(rep.Tasks), fm.requests.Load()-before)
	}

	// Change a cited line in alpha: only that entry is refreshed.
	testenv.Write(t, dir, map[string]string{"internal/alpha/alpha.go": "package alpha\n\n// changed\n" + goFile("alpha", 260)[len("package alpha\n\n"):]})
	e.Reset()
	rep, err = Run(ctx, e, Options{Executor: modelExecutor(t, e, fm.srv.URL, llm.Budget{}), Operation: "update",
		Actions: map[string]bool{"refresh": true, "extend": true}})
	if err != nil {
		t.Fatal(err)
	}
	if got := statuses(rep); fmt.Sprint(got) != fmt.Sprint(map[string]string{"modules/alpha": StatusPublished}) {
		t.Fatalf("update statuses %v", got)
	}
	e.Reset()
	it, _ = e.Item("modules/alpha")
	if st := e.Freshness(ctx, it).State; st != evidence.Fresh {
		t.Fatalf("after update: %s", st)
	}
}

func TestRejectedEntryIsRepairedOnce(t *testing.T) {
	testenv.Isolate(t)
	e := testenv.Open(t, sampleProject(t))
	fm := newFakeModel(t)
	var repairs atomic.Int32
	fm.hook = func(n int, id, path string, msgs []map[string]any) (string, bool) {
		last, _ := msgs[len(msgs)-1]["content"].(string)
		if strings.Contains(last, "RepoWiki rejected the entry") {
			repairs.Add(1)
			if !strings.Contains(last, "missing.go") {
				t.Errorf("repair prompt lacks the issue: %s", last)
			}
			return entryFor(id, "module", path), true
		}
		if msgs[len(msgs)-1]["role"] == "tool" { // cite a missing file after reading the real source
			return strings.Replace(entryFor(id, "module", path), path+":1-3", "internal/missing.go:1-3", 1), true
		}
		return "", false
	}
	rep, err := Run(context.Background(), e, Options{Executor: modelExecutor(t, e, fm.srv.URL, llm.Budget{}), Only: []string{"modules/alpha"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Tasks) != 1 || rep.Tasks[0].Status != StatusPublished || rep.Tasks[0].Attempts != 2 || repairs.Load() != 1 {
		t.Fatalf("report %+v repairs %d", rep.Tasks, repairs.Load())
	}
}

func TestSourceChangedWhileWritingIsNotPublished(t *testing.T) {
	testenv.Isolate(t)
	dir := sampleProject(t)
	e := testenv.Open(t, dir)
	fm := newFakeModel(t)
	var once sync.Once
	fm.hook = func(n int, id, path string, msgs []map[string]any) (string, bool) {
		if msgs[len(msgs)-1]["role"] == "tool" {
			// The file changes after the model read it, before it answers.
			once.Do(func() {
				testenv.Write(t, dir, map[string]string{path: "package alpha\n\n// rewritten while generating\n"})
			})
		}
		return "", false
	}
	rep, err := Run(context.Background(), e, Options{Executor: modelExecutor(t, e, fm.srv.URL, llm.Budget{}), Only: []string{"modules/alpha"}})
	if err != nil {
		t.Fatal(err)
	}
	tr := rep.Tasks[0]
	if tr.Status != StatusRejected || !hasIssue(tr.Issues, engine.CodeSourceChanged) {
		t.Fatalf("task %+v", tr)
	}
	if e.Store.Exists("modules/alpha") {
		t.Fatal("an entry describing a superseded file version was published")
	}
}

func hasIssue(is []knowledge.Issue, code string) bool {
	for _, i := range is {
		if i.Code == code {
			return true
		}
	}
	return false
}

func TestConcurrentEditWins(t *testing.T) {
	testenv.Isolate(t)
	dir := sampleProject(t)
	e := testenv.Open(t, dir)
	fm := newFakeModel(t)
	other := testenv.Open(t, dir) // another process, e.g. an agent's submit
	var once sync.Once
	fm.hook = func(n int, id, path string, msgs []map[string]any) (string, bool) {
		once.Do(func() {
			en, err := knowledge.Parse([]byte("---\nid: modules/alpha\nkind: module\ntitle: Human\nsummary: Written by a person meanwhile.\nbasis: source\n---\nSee `internal/alpha/alpha.go:1-3`.\n"))
			if err != nil {
				t.Error(err)
				return
			}
			if _, err := other.Submit(context.Background(), []*knowledge.Entry{en}, engine.SubmitOptions{By: "human"}); err != nil {
				t.Error(err)
			}
		})
		return "", false
	}
	rep, err := Run(context.Background(), e, Options{Executor: modelExecutor(t, e, fm.srv.URL, llm.Budget{}), Only: []string{"modules/alpha"}})
	if err != nil {
		t.Fatal(err)
	}
	// The create task was planned when the id was free; the concurrent entry
	// then makes publication impossible. A curated entry is rejected by
	// validation, a managed one fails the conditional store check.
	tr := rep.Tasks[0]
	if tr.Status == StatusPublished || tr.Status == StatusUnchanged {
		t.Fatalf("the concurrent edit was overwritten: %+v", tr)
	}
	if tr.Status == StatusFailed && !strings.Contains(tr.Error, "changed by someone else") {
		t.Fatalf("task %+v", tr)
	}
	if tr.Status == StatusRejected && !hasIssue(tr.Issues, engine.CodeConflict) {
		t.Fatalf("task %+v", tr)
	}
	e.Reset()
	it, err := e.Item("modules/alpha")
	if err != nil || it.Entry.Title != "Human" {
		t.Fatalf("the concurrent edit was overwritten: %v %+v", err, it)
	}
}

func TestBudgetStopsAndRerunResumes(t *testing.T) {
	testenv.Isolate(t)
	e := testenv.Open(t, sampleProject(t))
	fm := newFakeModel(t)
	ctx := context.Background()
	rep, err := Run(ctx, e, Options{Executor: modelExecutor(t, e, fm.srv.URL, llm.Budget{MaxRequests: 3}), Concurrency: 1})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Stopped != "budget exhausted" || rep.Published != 1 || rep.Stats.Requests != 3 || fm.requests.Load() != 3 {
		t.Fatalf("stopped %q published %d stats %+v server %d", rep.Stopped, rep.Published, rep.Stats, fm.requests.Load())
	}
	rep, err = Run(ctx, e, Options{Executor: modelExecutor(t, e, fm.srv.URL, llm.Budget{})})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Published != 3 || rep.Failed != 0 {
		t.Fatalf("resume: %+v", rep.Tasks)
	}
}

func TestOneRunAtATime(t *testing.T) {
	testenv.Isolate(t)
	e := testenv.Open(t, sampleProject(t))
	l, ok, err := flock.TryLock(filepath.Join(e.P.StateDir(), "run.lock"))
	if err != nil || !ok {
		t.Fatal(err)
	}
	defer l.Unlock()
	_, err = Run(context.Background(), e, Options{Executor: modelExecutor(t, e, "http://127.0.0.1:1", llm.Budget{})})
	if !errors.Is(err, ErrRunActive) {
		t.Fatalf("err = %v", err)
	}
}

func TestExtractEntry(t *testing.T) {
	entry := "---\nid: a\nkind: module\n---\nbody"
	entryQuotingMarkers := "---\nid: decisions/0008\nkind: decision\n---\n\n## Decision\n\nExternal markers are `" + BeginMarker + "` / `" + EndMarker + "`."
	entryWithFencedMarkers := "---\nid: decisions/0008\nkind: decision\n---\n\n## Format\n\n```text\n" + BeginMarker + "\nhello\n" + EndMarker + "\n```\n\nDone."
	invalidYAML := "---\nid: a\nkind: [unclosed\n---\nbody"

	cases := map[string]struct {
		in   string
		want string
	}{
		"marked":                    {"noise\n" + BeginMarker + "\n" + entry + "\n" + EndMarker + "\ntrailer", entry},
		"marked fenced":             {BeginMarker + "\n```markdown\n" + entry + "\n```\n" + EndMarker, entry},
		"outer fenced with markers": {"```markdown\n" + BeginMarker + "\n" + entry + "\n" + EndMarker + "\n```", entry},
		"bare":                      {"Here it is:\n" + entry, entry},
		"fenced":                    {"Here:\n```markdown\n" + entry + "\n```\n", entry},
		"last block wins":           {BeginMarker + "\nold\n" + EndMarker + "\n" + BeginMarker + "\n" + entry + "\n" + EndMarker, entry},
		"duplicate valid blocks":    {BeginMarker + "\n---\nid: old\nkind: module\n---\nold\n" + EndMarker + "\n" + BeginMarker + "\n" + entry + "\n" + EndMarker, entry},
		"inline quoted markers":     {BeginMarker + "\n" + entryQuotingMarkers + "\n" + EndMarker, entryQuotingMarkers},
		"fenced markers in body":    {BeginMarker + "\n" + entryWithFencedMarkers + "\n" + EndMarker, entryWithFencedMarkers},
		"crlf":                      {BeginMarker + "\r\n---\r\nid: a\r\nkind: module\r\n---\r\nbody\r\n" + EndMarker + "\r\n", entry},
		"invalid yaml forwarded":    {BeginMarker + "\n" + invalidYAML + "\n" + EndMarker, invalidYAML},
		"abandoned begin before ok": {BeginMarker + "\npartial\n" + BeginMarker + "\n" + entry + "\n" + EndMarker, entry},
		"prose markers before real": {"Remember to wrap in:\n```text\n" + BeginMarker + "\n```\n\n" + BeginMarker + "\n" + entry + "\n" + EndMarker, entry},
	}
	for name, tc := range cases {
		got, ok := ExtractEntry(tc.in)
		if !ok || got != tc.want {
			t.Errorf("%s: ok=%v got=%q want=%q", name, ok, got, tc.want)
		}
	}

	reject := map[string]string{
		"bare without kind":         "no entry here\n---\nnot: a header\n---\n",
		"truncated marked block":    "Here:\n" + BeginMarker + "\n" + entry + "\n## Half a sec",
		"truncated second block":    BeginMarker + "\n" + entry + "\n" + EndMarker + "\n" + BeginMarker + "\n" + entry,
		"marked prose no yaml":      BeginMarker + "\njust some prose without front matter\n" + EndMarker,
		"empty marked block":        BeginMarker + "\n\n" + EndMarker,
		"only end marker":           "hello\n" + EndMarker,
		"unclosed yaml header only": BeginMarker + "\n---\nid: a\nkind: module\n" + EndMarker,
	}
	for name, in := range reject {
		if got, ok := ExtractEntry(in); ok {
			t.Errorf("%s: unexpectedly accepted %q", name, got)
		}
	}
}

// ---- external agent executor ----

// fakeAgent is the test binary acting as a headless agent. It answers with
// an entry for the task in its prompt.
func fakeAgent(mode string) int {
	if mode == "omp-stream" {
		return fakeOMPStream()
	}
	if mode == "agy-repair" {
		return fakeAGYRepair()
	}
	prompt := ""
	if len(os.Args) > 1 && os.Args[len(os.Args)-1] != "-" {
		prompt = os.Args[len(os.Args)-1]
	} else {
		b, _ := io.ReadAll(os.Stdin)
		prompt = string(b)
	}
	m := taskRe.FindStringSubmatch(prompt)
	if m == nil {
		fmt.Fprintln(os.Stderr, "no task in prompt")
		return 2
	}
	path := "go.mod"
	if rm := readRe.FindStringSubmatch(prompt); rm != nil {
		path = rm[1]
	}
	switch mode {
	case "eval-codex":
		fmt.Println(`{"type":"thread.started","thread_id":"fixture-thread"}`)
		fmt.Println(`{"type":"turn.started"}`)
		fmt.Printf("{\"type\":\"item.completed\",\"item\":{\"type\":\"agent_message\",\"text\":%s}}\n", mustJSON(entryFor(m[1], m[2], path)))
		fmt.Println(`{"type":"turn.completed","usage":{"input_tokens":12000,"cached_input_tokens":11760,"output_tokens":300}}`)
		return 0
	case "fail":
		fmt.Fprintln(os.Stderr, "agent crashed")
		return 3
	case "modify":
		os.WriteFile("internal/alpha/new.go", []byte("package alpha\n"), 0o644)
	case "modifyknowledge":
		os.MkdirAll(".rwiki/knowledge", 0o755)
		os.WriteFile(".rwiki/knowledge/evil.md", []byte("---\nid: evil\nkind: module\n---\n\nInjected.\n"), 0o644)
	case "modifygitconfig":
		if f, err := os.OpenFile(".git/config", os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
			f.WriteString("\n[alias]\n\tevil = !true\n")
			f.Close()
		}
	case "modifyhook":
		os.MkdirAll(".git/hooks", 0o755)
		os.WriteFile(".git/hooks/post-commit", []byte("#!/bin/sh\ntrue\n"), 0o755)
	case "modifyeffectivehook":
		if err := os.WriteFile(".git/team-hooks/post-commit", []byte("#!/bin/sh\ntrue\n"), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 3
		}
	case "waitsibling", "tampersibling", "deletesibling", "chmodsibling":
		// modules/beta answers only after modules/alpha was published, so a
		// sibling's publication falls inside this agent's run; the tamper
		// modes then overwrite, delete, or change the mode of that entry.
		if m[1] == "modules/beta" {
			alpha := ".rwiki/knowledge/modules/alpha.md"
			for i := 0; i < 200; i++ {
				if _, err := os.Stat(alpha); err == nil {
					break
				}
				time.Sleep(50 * time.Millisecond)
			}
			switch mode {
			case "tampersibling":
				os.WriteFile(alpha, []byte("---\nid: modules/alpha\nkind: module\n---\n\nInjected.\n"), 0o644)
			case "deletesibling":
				os.Remove(alpha)
			case "chmodsibling":
				if err := os.Chmod(alpha, 0o755); err != nil {
					fmt.Fprintln(os.Stderr, err)
					return 3
				}
			}
		}
	case "envdump":
		var b strings.Builder
		for _, k := range []string{"RWIKI_LLM_API_KEY", "RWIKI_LLM_BASE_URL", "RWIKI_LLM_MODEL", "OPENAI_API_KEY"} {
			fmt.Fprintf(&b, "%s=%s\n", k, os.Getenv(k))
		}
		os.WriteFile(os.Getenv("RWIKI_FAKE_ENVFILE"), []byte(b.String()), 0o644)
		return 0
	case "garbage":
		fmt.Println("I could not do it.")
		return 0
	case "hang":
		// A child that keeps the output pipe open, as an agent's tool
		// subprocess would; only killing the process group ends it.
		child := exec.Command("sleep", "60")
		child.Stdout, child.Stderr = os.Stdout, os.Stderr
		if err := child.Start(); err != nil {
			return 4
		}
		os.WriteFile(os.Getenv("RWIKI_FAKE_PIDFILE"), []byte(strconv.Itoa(child.Process.Pid)), 0o644)
		time.Sleep(60 * time.Second)
		return 0
	}
	fmt.Println("Thinking...\n" + entryFor(m[1], m[2], path))
	return 0
}

func agentExecutor(t *testing.T, e *engine.Engine, mode string, viaStdin bool) *AgentExecutor {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("process-group handling differs on Windows")
	}
	cmd := []string{os.Args[0], "{prompt}"}
	if viaStdin {
		cmd = []string{os.Args[0], "-"}
	}
	a, err := NewAgentExecutor("fake", userconfig.Agent{Command: cmd, Env: map[string]string{"RWIKI_FAKE_AGENT": mode}}, e.P.Root, llm.NewMeter(llm.Budget{}), WorkTreeFingerprint(e))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestAgentExecutorPublishesValidatedEntries(t *testing.T) {
	for _, stdin := range []bool{false, true} {
		t.Run(fmt.Sprintf("stdin=%v", stdin), func(t *testing.T) {
			testenv.Isolate(t)
			e := testenv.Open(t, sampleProject(t))
			rep, err := Run(context.Background(), e, Options{Executor: agentExecutor(t, e, "ok", stdin)})
			if err != nil {
				t.Fatal(err)
			}
			if rep.Published != 4 || rep.Failed != 0 || rep.Stats.Requests != 4 || !rep.Stats.Unmetered {
				t.Fatalf("report %+v %+v", rep.Tasks, rep.Stats)
			}
			e.Reset()
			it, _ := e.Item("architecture")
			if it.Entry.Origin.By != "agent:fake" {
				t.Fatalf("by %q", it.Entry.Origin.By)
			}
		})
	}
}

func TestAgentFailures(t *testing.T) {
	cases := []struct {
		mode, want string
		status     string
		calls      int
	}{
		{"modify", "modified the work tree", StatusFailed, 1},
		{"fail", "agent process exited with status 3", StatusFailed, 1},
		{"garbage", "contains no entry", StatusRejected, 2},
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			testenv.Isolate(t)
			e := testenv.Open(t, sampleProject(t))
			rep, err := Run(context.Background(), e, Options{Executor: agentExecutor(t, e, tc.mode, false), Only: []string{"modules/alpha"}})
			if err != nil {
				t.Fatal(err)
			}
			tr := rep.Tasks[0]
			if tr.Status != tc.status || !strings.Contains(tr.Error, tc.want) || rep.Stats.Requests != tc.calls {
				t.Fatalf("task %+v requests %d", tr, rep.Stats.Requests)
			}
			if e.Store.Exists("modules/alpha") {
				t.Fatal("published despite failure")
			}
		})
	}
}

// ---- read-only enforcement and agent hardening ----

// A create task must publish only while the id is still absent: an entry
// created between planning and the task (by a concurrent submit or an earlier
// duplicate) must not be silently replaced.
func TestCreateTaskRequiresAbsentEntry(t *testing.T) {
	testenv.Isolate(t)
	dir := sampleProject(t)
	e := testenv.Open(t, dir)
	p, err := e.Plan(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	var task plan.Task
	for _, tk := range p.Tasks {
		if tk.ID == "modules/alpha" && tk.Action == plan.ActionCreate {
			task = tk
		}
	}
	if task.ID == "" {
		t.Fatal("no create task planned for modules/alpha")
	}
	// A person (a concurrent submit) writes the entry after planning.
	other := testenv.Open(t, dir)
	en, err := knowledge.Parse([]byte("---\nid: modules/alpha\nkind: module\ntitle: Human\nsummary: Written meanwhile.\nbasis: source\n---\nSee `internal/alpha/alpha.go:1-3`.\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Submit(context.Background(), []*knowledge.Entry{en}, engine.SubmitOptions{By: "human"}); err != nil {
		t.Fatal(err)
	}
	fm := newFakeModel(t)
	r := &runner{eng: e, o: Options{Executor: modelExecutor(t, e, fm.srv.URL, llm.Budget{})}, rep: &Report{Run: "test"}, writes: newRunWrites(e, nil)}
	_, rev, snap := r.prepare(context.Background(), task)
	if rev != "" {
		t.Fatalf("create task took revision %q at task start; it must require the id to be absent", rev)
	}
	log := &ReadLog{}
	data, err := e.Root.ReadFile("internal/alpha/alpha.go", 0)
	if err != nil {
		t.Fatal(err)
	}
	log.Note("internal/alpha/alpha.go", data)
	if _, _, err := r.submit(context.Background(), task, entryFor("modules/alpha", "module", "internal/alpha/alpha.go"), rev, snap, log); err == nil {
		t.Fatal("published over an entry created after planning")
	}
	e.Reset()
	it, err := e.Item("modules/alpha")
	if err != nil || it.Entry.Title != "Human" {
		t.Fatalf("the entry created after planning was replaced: %v %+v", err, it)
	}
}

// After an interrupt, a task that never started is skipped: it is not run,
// not failed and not charged as a request.
func TestInterruptSkipsRemainingTasks(t *testing.T) {
	testenv.Isolate(t)
	e := testenv.Open(t, sampleProject(t))
	fm := newFakeModel(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// Cancel the run while its first request is in flight.
	fm.hook = func(n int, id, path string, msgs []map[string]any) (string, bool) {
		if n == 1 {
			cancel()
		}
		return "", false
	}
	rep, err := Run(ctx, e, Options{Executor: modelExecutor(t, e, fm.srv.URL, llm.Budget{}),
		Only: []string{"modules/alpha", "modules/beta"}, Concurrency: 1})
	if err != nil {
		t.Fatal(err)
	}
	got := statuses(rep)
	if got["modules/alpha"] != StatusFailed || got["modules/beta"] != StatusSkipped || rep.Stopped != "interrupted" {
		t.Fatalf("statuses %v stopped %q", got, rep.Stopped)
	}
	if rep.Stats.Requests != 1 || fm.requests.Load() != 1 {
		t.Fatalf("requests = %d, server saw %d; the skipped task must not be charged", rep.Stats.Requests, fm.requests.Load())
	}
}

// Per-task timing reaches the report.
func TestTaskSecondsAreRecorded(t *testing.T) {
	testenv.Isolate(t)
	e := testenv.Open(t, sampleProject(t))
	fm := newFakeModel(t)
	fm.hook = func(n int, id, path string, msgs []map[string]any) (string, bool) {
		time.Sleep(5 * time.Millisecond)
		return "", false
	}
	rep, err := Run(context.Background(), e, Options{Executor: modelExecutor(t, e, fm.srv.URL, llm.Budget{}), Only: []string{"modules/alpha"}, Concurrency: 1})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Tasks[0].Status != StatusPublished || rep.Tasks[0].Seconds <= 0 {
		t.Fatalf("task %+v: seconds not recorded", rep.Tasks[0])
	}
}

// The embedded model may not cite a file it never read in this task, even
// when the file exists and is not stale.
func TestModelCannotCiteUnreadSource(t *testing.T) {
	testenv.Isolate(t)
	dir := sampleProject(t)
	testenv.Write(t, dir, map[string]string{"auxiliary.txt": "one\ntwo\nthree\n"})
	e := testenv.Open(t, dir)
	fm := newFakeModel(t)
	fm.hook = func(n int, id, path string, msgs []map[string]any) (string, bool) {
		if id == "overview" {
			return entryFor("overview", "overview", "auxiliary.txt"), true
		}
		return "", false
	}
	rep, err := Run(context.Background(), e, Options{Executor: modelExecutor(t, e, fm.srv.URL, llm.Budget{}), Only: []string{"overview"}})
	if err != nil {
		t.Fatal(err)
	}
	tr := rep.Tasks[0]
	if tr.Status != StatusRejected || !hasIssue(tr.Issues, CodeSourceUnread) || tr.Attempts != 2 {
		t.Fatalf("task %+v", tr)
	}
	if e.Store.Exists("overview") {
		t.Fatal("published a citation the model never read")
	}
}

// A search result counts as a read: the matched file's hash is recorded, and
// an unmatched file is not.
func TestSearchCodeRecordsMatchedFiles(t *testing.T) {
	testenv.Isolate(t)
	e := testenv.Open(t, testenv.PlainProject(t, map[string]string{
		"a.txt": "alpha\nbeta\n",
		"b.txt": "gamma\n",
	}))
	log := &ReadLog{}
	var search llm.Tool
	for _, tl := range Tools(e.Root, log, nil) {
		if tl.Name == "search_code" {
			search = tl
		}
	}
	out, err := search.Run(context.Background(), json.RawMessage(`{"pattern":"beta","glob":"a.txt"}`))
	if err != nil || !strings.Contains(out, "a.txt:2") {
		t.Fatalf("search = %q, %v", out, err)
	}
	if _, ok := log.Hashes()["a.txt"]; !ok {
		t.Fatal("the matched file was not recorded as read")
	}
	if _, ok := log.Hashes()["b.txt"]; ok {
		t.Fatal("an unmatched file was recorded as read")
	}
}

func TestPresetsDisableProjectConfiguration(t *testing.T) {
	for name, spec := range Presets {
		joined := strings.Join(spec.Command, " ")
		for _, bad := range []string{"--trust", "--yolo", "--force", "--dangerously-bypass-approvals-and-sandbox", "--approve-mcps"} {
			if strings.Contains(joined, bad) {
				t.Errorf("%s preset passes %s, which trusts repository-controlled configuration", name, bad)
			}
		}
	}
	// Flags verified in each installed binary's --help (docs/AGENT_INTEGRATION.md).
	want := map[string][]string{
		"codex":    {"--ignore-rules"},
		"opencode": {"--pure"},
		"omp":      {"--no-tools", "--no-rules", "--no-context-files"},
		"agy":      {"--disable-slash-commands", "--settings", `"mcp(*)"`},
	}
	for name, flags := range want {
		joined := strings.Join(Presets[name].Command, " ")
		for _, f := range flags {
			if !strings.Contains(joined, f) {
				t.Errorf("%s preset lacks %s", name, f)
			}
		}
	}
}

func TestAgentEnvStripsModelCredentials(t *testing.T) {
	testenv.Isolate(t)
	t.Setenv("RWIKI_LLM_API_KEY", "sk-llm")
	t.Setenv("RWIKI_LLM_BASE_URL", "https://gateway.example/v1")
	t.Setenv("RWIKI_LLM_MODEL", "secret-model")
	t.Setenv("OPENAI_API_KEY", "sk-openai")
	e := testenv.Open(t, sampleProject(t))
	dump := filepath.Join(t.TempDir(), "env.txt")
	a, err := NewAgentExecutor("fake", userconfig.Agent{
		Command: []string{os.Args[0], "-"},
		Env:     map[string]string{"RWIKI_FAKE_AGENT": "envdump", "RWIKI_FAKE_ENVFILE": dump},
	}, e.P.Root, llm.NewMeter(llm.Budget{}), nil, "OPENAI_API_KEY")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.invoke(context.Background(), "the entry id: modules/alpha, kind: module", nil); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dump)
	if err != nil {
		t.Fatalf("the fake agent did not dump its environment: %v", err)
	}
	for _, k := range []string{"RWIKI_LLM_API_KEY", "RWIKI_LLM_BASE_URL", "RWIKI_LLM_MODEL", "OPENAI_API_KEY"} {
		if strings.Contains(string(data), k+"=sk-") || strings.Contains(string(data), k+"=https://") || strings.Contains(string(data), k+"=secret-model") {
			t.Errorf("the agent environment still contains %s: %s", k, data)
		}
	}
}

func TestAgentPromptTooLargeForArgv(t *testing.T) {
	testenv.Isolate(t)
	e := testenv.Open(t, sampleProject(t))
	m := llm.NewMeter(llm.Budget{})
	a, err := NewAgentExecutor("fake", userconfig.Agent{
		Command: []string{os.Args[0], "{prompt}"},
		Env:     map[string]string{"RWIKI_FAKE_AGENT": "envdump"},
	}, e.P.Root, m, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.invoke(context.Background(), strings.Repeat("x", maxArgvPrompt+1), nil); !errors.Is(err, ErrExecutor) || !strings.Contains(err.Error(), "command-line") {
		t.Fatalf("err = %v, want a clear command-line size error", err)
	}
	if m.Stats().Requests != 0 {
		t.Fatalf("a request was charged for a prompt that was never sent")
	}
}

func TestOmpSupportsPromptFileForLargePrompts(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell stub requires Unix")
	}
	testenv.Isolate(t)
	e := testenv.Open(t, sampleProject(t))
	m := llm.NewMeter(llm.Budget{})
	binDir := t.TempDir()
	fakeOmp := filepath.Join(binDir, "omp")
	script := "#!/bin/sh\nfor arg in \"$@\"; do\n  case \"$arg\" in\n    @*) f=\"${arg#@}\"; wc -c < \"$f\" | tr -d ' ' ; exit 0 ;;\n  esac\ndone\necho no-prompt-file\nexit 1\n"
	if err := os.WriteFile(fakeOmp, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	a, err := NewAgentExecutor("omp", userconfig.Agent{
		Command: []string{fakeOmp, "-p", "{prompt}"},
	}, e.P.Root, m, nil)
	if err != nil {
		t.Fatal(err)
	}
	big := strings.Repeat("a", maxArgvPrompt+1024)
	out, err := a.invoke(context.Background(), big, nil)
	if err != nil {
		t.Fatalf("omp invoke with large prompt failed: %v", err)
	}
	if strings.TrimSpace(out) != fmt.Sprintf("%d", len(big)) {
		t.Fatalf("out = %q, want byte count %d", out, len(big))
	}
}

func TestFingerprintErrorFailsTask(t *testing.T) {
	testenv.Isolate(t)
	e := testenv.Open(t, sampleProject(t))
	m := llm.NewMeter(llm.Budget{})
	a, err := NewAgentExecutor("fake", userconfig.Agent{
		Command: []string{os.Args[0], "-"},
		Env:     map[string]string{"RWIKI_FAKE_AGENT": "ok"},
	}, e.P.Root, m, func(context.Context, *RunWrites) (string, error) { return "", errors.New("git index unreadable") })
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.invoke(context.Background(), "the entry id: modules/alpha, kind: module", nil)
	if !strings.Contains(err.Error(), "cannot verify the work tree before") {
		t.Fatalf("err = %v", err)
	}
	if m.Stats().Requests != 0 {
		t.Fatalf("a fingerprint failure was charged as a request")
	}
}

func TestFingerprintAfterErrorFailsTask(t *testing.T) {
	testenv.Isolate(t)
	e := testenv.Open(t, sampleProject(t))
	m := llm.NewMeter(llm.Budget{})
	var calls atomic.Int32
	a, err := NewAgentExecutor("fake", userconfig.Agent{
		Command: []string{os.Args[0], "-"},
		Env:     map[string]string{"RWIKI_FAKE_AGENT": "ok"},
	}, e.P.Root, m, func(context.Context, *RunWrites) (string, error) {
		if calls.Add(1) == 1 {
			return "before", nil
		}
		return "", errors.New("git status failed")
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.invoke(context.Background(), "the entry id: modules/alpha, kind: module", nil)
	if !strings.Contains(err.Error(), "cannot verify the work tree after") {
		t.Fatalf("err = %v", err)
	}
	if m.Stats().Requests != 1 {
		t.Fatalf("requests = %d, want the one attempt that was made", m.Stats().Requests)
	}
}

// The fingerprint covers locations git status does not report: RepoWiki's
// knowledge, .git/config and .git/hooks.
func TestAgentHiddenWritesFailTheTask(t *testing.T) {
	for _, mode := range []string{"modifyknowledge", "modifygitconfig", "modifyhook", "modifyeffectivehook"} {
		t.Run(mode, func(t *testing.T) {
			testenv.Isolate(t)
			dir := sampleProject(t)
			if mode == "modifyeffectivehook" {
				testenv.Git(t, dir, "config", "core.hooksPath", ".git/team-hooks")
				if err := os.Mkdir(filepath.Join(dir, ".git", "team-hooks"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			e := testenv.Open(t, dir)
			rep, err := Run(context.Background(), e, Options{Executor: agentExecutor(t, e, mode, false), Only: []string{"modules/alpha"}})
			if err != nil {
				t.Fatal(err)
			}
			tr := rep.Tasks[0]
			if tr.Status != StatusFailed || !strings.Contains(tr.Error, "modified the work tree") {
				t.Fatalf("task %+v: a write to %s was not detected", tr, mode)
			}
			if e.Store.Exists("modules/alpha") {
				t.Fatal("published despite the write")
			}
		})
	}
}

// Tasks run concurrently, so one task's publication can land while another
// task's agent runs. That is the run's own write, not the agent's; an agent
// that overwrites or deletes the published entry is still caught.
func TestSiblingPublicationDuringAnAgentRun(t *testing.T) {
	cases := []struct {
		mode      string
		published int
	}{
		{"waitsibling", 2},
		{"tampersibling", 1},
		{"deletesibling", 1},
		{"chmodsibling", 1},
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			if tc.mode == "chmodsibling" && runtime.GOOS == "windows" {
				t.Skip("Unix execution bit")
			}
			testenv.Isolate(t)
			e := testenv.Open(t, sampleProject(t))
			rep, err := Run(context.Background(), e, Options{Executor: agentExecutor(t, e, tc.mode, false), Only: []string{"modules/alpha", "modules/beta"}, Concurrency: 2})
			if err != nil {
				t.Fatal(err)
			}
			if rep.Published != tc.published {
				t.Fatalf("published %d, want %d: %+v", rep.Published, tc.published, rep.Tasks)
			}
			for _, tr := range rep.Tasks {
				if tr.ID == "modules/beta" && tc.published == 1 && (tr.Status != StatusFailed || !strings.Contains(tr.Error, "modified the work tree")) {
					t.Fatalf("%s of the published sibling entry was not detected: %+v", tc.mode, tr)
				}
			}
		})
	}
}

// A plain (non-git) project gets the same read-only detection from a
// policy-allowed file fingerprint.
func TestAgentWriteDetectedWithoutGit(t *testing.T) {
	testenv.Isolate(t)
	dir := testenv.PlainProject(t, map[string]string{
		"go.mod":                  "module example.com/sample\n\ngo 1.22\n",
		"README.md":               "# Sample\n\nA sample project.\n",
		"internal/alpha/alpha.go": goFile("alpha", 260),
		"internal/beta/beta.go":   goFile("beta", 260),
	})
	e := testenv.Open(t, dir)
	rep, err := Run(context.Background(), e, Options{Executor: agentExecutor(t, e, "modify", false), Only: []string{"modules/alpha"}})
	if err != nil {
		t.Fatal(err)
	}
	tr := rep.Tasks[0]
	if tr.Status != StatusFailed || !strings.Contains(tr.Error, "modified the work tree") {
		t.Fatalf("task %+v: an agent write in a plain project was not detected", tr)
	}
	if _, err := os.Stat(filepath.Join(dir, "internal/alpha/new.go")); err != nil {
		t.Fatal("the written file is missing; the check must not revert changes")
	}
}

// A budget too small for the prompt plus the largest allowed completion sends
// nothing, so the cap is not exceeded by the completion.
func TestTokenBudgetReservesModelOutput(t *testing.T) {
	testenv.Isolate(t)
	e := testenv.Open(t, sampleProject(t))
	fm := newFakeModel(t)
	rep, err := Run(context.Background(), e, Options{
		Executor: modelExecutor(t, e, fm.srv.URL, llm.Budget{MaxTokens: 1200}),
		Only:     []string{"modules/alpha"}, Concurrency: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if tr := rep.Tasks[0]; tr.Status != StatusFailed || !strings.Contains(tr.Error, "budget") {
		t.Fatalf("task %+v", tr)
	}
	if rep.Stopped != "budget exhausted" || rep.Stats.Requests != 0 || fm.requests.Load() != 0 || rep.Stats.Total() != 0 {
		t.Fatalf("stopped %q requests %d server %d total %d", rep.Stopped, rep.Stats.Requests, fm.requests.Load(), rep.Stats.Total())
	}
}

func TestDuplicateReadDeduplication(t *testing.T) {
	testenv.Isolate(t)
	dir := sampleProject(t)
	e := testenv.Open(t, dir)
	log := &ReadLog{}
	var readTool llm.Tool
	for _, tl := range Tools(e.Root, log, nil) {
		if tl.Name == "read_file" {
			readTool = tl
			break
		}
	}
	args := json.RawMessage(`{"path":"internal/alpha/alpha.go","start_line":1,"end_line":5}`)
	out1, version, err := readTool.Versioned(context.Background(), args, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out1, "package alpha") {
		t.Fatalf("first read missing content: %q", out1)
	}
	// The caller may supply a version only for a complete visible result.
	out2, same, err := readTool.Versioned(context.Background(), args, version)
	if err != nil || same != version || !strings.Contains(out2, "already read internal/alpha/alpha.go") {
		t.Fatalf("visible duplicate read was not deduplicated: %q, %v", out2, err)
	}
	overlap := json.RawMessage(`{"path":"internal/alpha/alpha.go","start_line":3,"end_line":8}`)
	if out, _, err := readTool.Versioned(context.Background(), overlap, ""); err != nil || !strings.Contains(out, "lines 3-") {
		t.Fatalf("partially overlapping range lost its source lines: %q, %v", out, err)
	}
	// If the file changes on disk, the version check must refuse the reminder
	// and read_file must return the updated lines.
	p := filepath.Join(dir, "internal/alpha/alpha.go")
	orig, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, append([]byte("// modified\n"), orig...), 0o644); err != nil {
		t.Fatal(err)
	}
	out3, updated, err := readTool.Versioned(context.Background(), args, version)
	if err != nil {
		t.Fatal(err)
	}
	if updated == version || !strings.Contains(out3, "// modified") {
		t.Fatalf("changed file was not re-read: %q", out3)
	}
}

func TestPartialGenerationAccountingAndResume(t *testing.T) {
	testenv.Isolate(t)
	e := testenv.Open(t, sampleProject(t))
	fm := newFakeModel(t)
	// Reject one task permanently while allowing another to publish, and cap
	// requests so remaining tasks are skipped cleanly.
	fm.hook = func(_ int, id, _ string, _ []map[string]any) (string, bool) {
		if id == "modules/alpha" {
			return BeginMarker + "\n---\nid: modules/alpha\nkind: module\ntitle: Alpha\nsummary: bad\nbasis: source\n---\n\nSee `does/not/exist.go:1-2`.\n" + EndMarker, true
		}
		return "", false
	}
	rep, err := Run(context.Background(), e, Options{
		Executor:    modelExecutor(t, e, fm.srv.URL, llm.Budget{MaxRequests: 5}),
		Operation:   "generate",
		Concurrency: 1,
		Repairs:     1,
	})
	if err != nil {
		t.Fatal(err)
	}
	sum := rep.Published + rep.Unchanged + rep.Rejected + rep.Failed + rep.Skipped
	if rep.Planned == 0 || sum != rep.Planned {
		t.Fatalf("accounting mismatch: planned=%d sum=%d (pub=%d unch=%d rej=%d fail=%d skip=%d)",
			rep.Planned, sum, rep.Published, rep.Unchanged, rep.Rejected, rep.Failed, rep.Skipped)
	}
	if rep.Rejected != 1 || rep.Published < 1 || rep.Skipped == 0 || rep.Pending == 0 {
		t.Fatalf("expected mixed partial run counts, got pub=%d rej=%d fail=%d skip=%d pending=%d",
			rep.Published, rep.Rejected, rep.Failed, rep.Skipped, rep.Pending)
	}
	if rep.Coverage == nil || rep.Coverage.CodeFiles == 0 {
		t.Fatalf("expected post-run coverage, got %+v", rep.Coverage)
	}

	// Resume without hook: published entries are skipped by the planner and
	// only the pending entries are generated until coverage completes.
	fm.hook = nil
	rep2, err := Run(context.Background(), e, Options{
		Executor:    modelExecutor(t, e, fm.srv.URL, llm.Budget{MaxRequests: 40}),
		Operation:   "generate",
		Concurrency: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Planned != rep.Pending {
		t.Fatalf("resumed planned = %d, want previous pending = %d", rep2.Planned, rep.Pending)
	}
	if rep2.Pending != 0 || rep2.Rejected != 0 || rep2.Failed != 0 || rep2.Skipped != 0 {
		t.Fatalf("resumed run did not converge cleanly: %+v", rep2)
	}
}
