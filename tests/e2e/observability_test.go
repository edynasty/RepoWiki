package e2e

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
)

func TestObservabilityOutputModesPersistenceRedactionAndReadOnlyCLI(t *testing.T) {
	x := newH(t)
	repo := x.repo()
	x.ok(repo, "init")

	const secretKey = "sk-e2e-secret-999999999999999999999"
	var apiHits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := apiHits.Add(1)
		body, _ := io.ReadAll(r.Body)
		raw := string(body)

		id := "overview"
		kind := "overview"
		file := "go.mod"
		if strings.Contains(raw, "entry id: modules/alpha") {
			id, kind, file = "modules/alpha", "module", "internal/alpha/alpha.go"
		} else if strings.Contains(raw, "entry id: modules/beta") {
			id, kind, file = "modules/beta", "module", "internal/beta/beta.go"
		}

		cached := 0
		if n > 1 {
			cached = 990
		}
		w.Header().Set("Content-Type", "application/json")
		if !strings.Contains(raw, `"role":"tool"`) {
			args, _ := json.Marshal(map[string]any{"path": file, "start_line": 1, "end_line": 20})
			fmt.Fprintf(w, `{"model":"deepseek-v4.1-flash","choices":[{"message":{"role":"assistant","content":null,"tool_calls":[{"id":"c_%d","type":"function","function":{"name":"read_file","arguments":%q}}]},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":1000,"completion_tokens":40,"total_tokens":1040,"prompt_cache_hit_tokens":%d,"prompt_cache_miss_tokens":%d}}`,
				n, string(args), cached, 1000-cached)
			return
		}
		entry := fmt.Sprintf("=== BEGIN RWIKI ENTRY ===\n---\nid: %s\nkind: %s\ntitle: %s\nsummary: Grounded summary of %s.\nbasis: source\n---\n\n## Overview\n\nSee `%s:1-3`.\n=== END RWIKI ENTRY ===", id, kind, id, id, file)
		eb, _ := json.Marshal(entry)
		fmt.Fprintf(w, `{"model":"deepseek-v4.1-flash","choices":[{"message":{"role":"assistant","content":%s},"finish_reason":"stop"}],"usage":{"prompt_tokens":1000,"completion_tokens":80,"total_tokens":1080,"prompt_cache_hit_tokens":990,"prompt_cache_miss_tokens":10}}`, string(eb))
	}))
	defer srv.Close()

	cfgYAML := fmt.Sprintf(`version: 1
default_executor: ds
executors:
  ds:
    type: api
    protocol: openai-chat
    base_url: %s
    model: combo/deepseek-v4.1-flash
    api_key_env: RWIKI_TEST_API_KEY
    cache:
      enabled: auto
pricing:
  deepseek-v4.1-flash:
    route: %s
    provider: loopback-fixture
    currency: USD
    price_source: synthetic:e2e
    effective_date: "2026-12-02"
    uncached_input_per_m: 0.27
    cached_input_per_m: 0.027
    output_per_m: 1.10
`, srv.URL, srv.URL)
	if err := os.WriteFile(filepath.Join(x.home, "config.yaml"), []byte(cfgYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	x.env = append(x.env, "RWIKI_TEST_API_KEY="+secretKey)

	// 1. Run with --output jsonl: every stdout line must be valid JSON, zero ANSI, monotonic sequence.
	r1 := x.run(repo, "generate", "--only", "modules/alpha", "--output", "jsonl")
	if r1.code != 0 {
		t.Fatalf("generate --output jsonl failed (code=%d)\nstdout:\n%s\nstderr:\n%s", r1.code, r1.out, r1.err)
	}
	if strings.Contains(r1.out, "\x1b[") || strings.Contains(r1.err, "\x1b[") {
		t.Fatalf("ANSI escape leaked into --output jsonl:\nstdout=%q\nstderr=%q", r1.out, r1.err)
	}
	lines := strings.Split(strings.TrimSpace(r1.out), "\n")
	if len(lines) < 5 {
		t.Fatalf("expected structured JSONL stream (>=5 lines), got %d:\n%s", len(lines), r1.out)
	}
	const wantExecutor = "ds (openai-chat:combo/deepseek-v4.1-flash)"
	var lastSeq uint64
	var runID string
	var sawCacheObs bool
	for i, line := range lines {
		var ev struct {
			SchemaVersion int    `json:"schema_version"`
			Sequence      uint64 `json:"sequence"`
			Type          string `json:"type"`
			RunID         string `json:"run_id"`
			Executor      string `json:"executor"`
		}
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			t.Fatalf("invalid JSONL line %d: %v (%s)", i, err, line)
		}
		if ev.SchemaVersion != 1 || ev.Sequence <= lastSeq {
			t.Fatalf("line %d bad schema/sequence: %+v (prev=%d)", i, ev, lastSeq)
		}
		if ev.Executor != wantExecutor {
			t.Fatalf("line %d (%s) executor = %q, want %q", i, ev.Type, ev.Executor, wantExecutor)
		}
		lastSeq = ev.Sequence
		if runID == "" {
			runID = ev.RunID
		}
		if ev.Type == "cache.observed" {
			sawCacheObs = true
		}
	}
	if !sawCacheObs || runID == "" {
		t.Fatalf("expected cache.observed and runID, got sawCache=%v runID=%q", sawCacheObs, runID)
	}

	// 2. Run with --output plain on modules/beta: zero ANSI, cache & cost lines present.
	r2 := x.run(repo, "generate", "--only", "modules/beta", "--output", "plain")
	if r2.code != 0 {
		t.Fatalf("generate --output plain failed (code=%d)\nstdout:\n%s\nstderr:\n%s", r2.code, r2.out, r2.err)
	}
	if strings.Contains(r2.out, "\x1b[") || strings.Contains(r2.err, "\x1b[") {
		t.Fatalf("ANSI escape leaked into --output plain:\nstdout=%q\nstderr=%q", r2.out, r2.err)
	}
	if !strings.Contains(r2.out, "cache: full_run=99.00%, measured_subset=99.00%") || !strings.Contains(r2.out, "USD (reference;") || !strings.Contains(r2.out, wantExecutor) {
		t.Fatalf("plain summary missing executor/cache/cost lines:\n%s", r2.out)
	}

	// 3. Run with --json on overview: clean single JSON document with cache hit rates & cost basis.
	r3 := x.run(repo, "--json", "generate", "--only", "overview")
	if r3.code != 0 {
		t.Fatalf("generate --json failed (code=%d)\nstdout:\n%s\nstderr:\n%s", r3.code, r3.out, r3.err)
	}
	if strings.Contains(r3.out, "\x1b[") || strings.Contains(r3.err, "\x1b[") {
		t.Fatalf("ANSI escape leaked into --json")
	}
	var repJSON struct {
		Run      string `json:"run"`
		Executor string `json:"executor"`
		Usage    struct {
			OverallCacheHitRate *float64 `json:"overallCacheHitRate"`
			HotCacheHitRate     *float64 `json:"hotCacheHitRate"`
			CacheTelemetry      string   `json:"cacheTelemetry"`
		} `json:"usage"`
		Cost struct {
			Basis string `json:"basis"`
		} `json:"cost"`
		Breakdown struct {
			Workers []any `json:"workers"`
			Tasks   []any `json:"tasks"`
		} `json:"breakdown"`
	}
	if err := json.Unmarshal([]byte(r3.out), &repJSON); err != nil {
		t.Fatalf("invalid --json output: %v\n%s", err, r3.out)
	}
	if repJSON.Executor != wantExecutor {
		t.Fatalf("generate --json executor = %q, want %q", repJSON.Executor, wantExecutor)
	}
	if repJSON.Usage.OverallCacheHitRate == nil || repJSON.Usage.CacheTelemetry != "measured" {
		t.Fatalf("missing measured cache telemetry in --json: %+v", repJSON.Usage)
	}
	if repJSON.Cost.Basis != "reference" {
		t.Fatalf("cost basis = %q, want reference", repJSON.Cost.Basis)
	}
	if len(repJSON.Breakdown.Workers) == 0 || len(repJSON.Breakdown.Tasks) == 0 {
		t.Fatalf("missing worker/task breakdown in --json: %+v", repJSON.Breakdown)
	}

	// 4. Verify persistent run directory layout, 0600 permissions, and secret redaction.
	var runDirs []string
	_ = filepath.Walk(filepath.Join(x.home, "worktrees"), func(p string, info os.FileInfo, err error) error {
		if err == nil && info.IsDir() && info.Name() == runID {
			runDirs = append(runDirs, p)
		}
		return nil
	})
	if len(runDirs) != 1 {
		t.Fatalf("expected 1 persisted run dir for %s, found %v", runID, runDirs)
	}
	for _, fn := range []string{"run.json", "events.jsonl", "summary.json"} {
		fp := filepath.Join(runDirs[0], fn)
		info, err := os.Stat(fp)
		if err != nil {
			t.Fatalf("missing persisted file %s: %v", fn, err)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
			t.Fatalf("%s mode = %o, want 0600", fn, info.Mode().Perm())
		}
		data, err := os.ReadFile(fp)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), secretKey) {
			t.Fatalf("API key leaked into %s!", fn)
		}
		if !strings.Contains(string(data), wantExecutor) {
			t.Fatalf("executor label %q missing from %s", wantExecutor, fn)
		}
	}

	// 5. Append a corrupt line to events.jsonl to test corrupt JSONL diagnostics.
	evPath := filepath.Join(runDirs[0], "events.jsonl")
	f, err := os.OpenFile(evPath, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("{partial corrupt line\n")
	_ = f.Close()

	// 6. Exercise strictly read-only CLI commands (`rwiki runs` & `rwiki logs`):
	// ZERO extra API requests may be made!
	hitsBeforeCLI := apiHits.Load()

	rList := x.run(repo, "runs", "list")
	if rList.code != 0 || !strings.Contains(rList.out, runID) || !strings.Contains(rList.out, "ds (openai-chat:") {
		t.Fatalf("runs list failed or dropped executor (code=%d): stdout=%s stderr=%s", rList.code, rList.out, rList.err)
	}

	rShow := x.run(repo, "runs", "show", runID, "--json")
	if rShow.code != 0 {
		t.Fatalf("runs show --json failed (code=%d): %s %s", rShow.code, rShow.out, rShow.err)
	}
	var showPayload struct {
		Meta struct {
			Executor string `json:"executor"`
		} `json:"meta"`
		Report struct {
			Executor string `json:"executor"`
		} `json:"report"`
		EventsDiagnostics struct {
			CorruptLines int `json:"corrupt_lines"`
		} `json:"eventsDiagnostics"`
	}
	if err := json.Unmarshal([]byte(rShow.out), &showPayload); err != nil || showPayload.EventsDiagnostics.CorruptLines != 1 || showPayload.Meta.Executor != wantExecutor || showPayload.Report.Executor != wantExecutor {
		t.Fatalf("runs show diagnostics/executor mismatch: err=%v payload=%+v out=%s", err, showPayload, rShow.out)
	}

	rShowPlain := x.run(repo, "runs", "show", runID)
	if rShowPlain.code != 0 || !strings.Contains(rShowPlain.out, wantExecutor) {
		t.Fatalf("runs show plain missing executor (code=%d): %s %s", rShowPlain.code, rShowPlain.out, rShowPlain.err)
	}

	rLogs := x.run(repo, "logs", "--run", runID, "--task", "modules/alpha", "--worker", "1")
	if rLogs.code != 0 || !strings.Contains(rLogs.out, "modules/alpha") || !strings.Contains(rLogs.err, "skipped 1 corrupt JSONL line") {
		t.Fatalf("logs filter/diagnostics failed (code=%d):\nstdout:\n%s\nstderr:\n%s", rLogs.code, rLogs.out, rLogs.err)
	}

	rWatch := x.run(repo, "runs", "watch", runID, "--output", "plain")
	if rWatch.code != 0 || !strings.Contains(rWatch.out, "modules/alpha") || !strings.Contains(rWatch.out, wantExecutor) {
		t.Fatalf("runs watch failed or dropped executor (code=%d):\nstdout:\n%s\nstderr:\n%s", rWatch.code, rWatch.out, rWatch.err)
	}

	if apiHits.Load() != hitsBeforeCLI {
		t.Fatalf("read-only monitoring CLI triggered %d unexpected API requests!", apiHits.Load()-hitsBeforeCLI)
	}
}
