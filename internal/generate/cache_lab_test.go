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
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/testenv"
	"github.com/edynasty/RepoWiki/internal/userconfig"
)

// mockCacheEntry holds one cached tokenized prefix string with expiry.
type mockCacheEntry struct {
	prefix  string
	expires time.Time
}

// mockCacheServer simulates a deterministic OpenAI/DeepSeek prefix KV-cache
// server supporting both /chat/completions and /responses, block-aligned
// longest-common-prefix matching, minimum cache threshold, controllable TTL,
// and realistic prefill delay so concurrent cold-start races occur naturally.
type mockCacheServer struct {
	mu             sync.Mutex
	proto          string
	blockTokens    int
	minCacheTokens int
	ttl            time.Duration
	prefillDelay   time.Duration
	nowFn          func() time.Time
	buckets        map[string][]mockCacheEntry
	reqCount       atomic.Int64
	inFlight       atomic.Int32
	maxInFlight    atomic.Int32
	matchPrefix    func(string, string) int
	beforeFill     func(context.Context, map[string]any, int, http.ResponseWriter) bool
	handler        func(reqNum int64, raw string, body map[string]any, cachedTokens, totalInputTokens int) (text string, calls [][3]string)
	srv            *httptest.Server
}

func newMockCacheServer(t *testing.T, proto string, blockTokens, minCacheTokens int, ttl, prefillDelay time.Duration, handler func(int64, string, map[string]any, int, int) (string, [][3]string), configure ...func(*mockCacheServer)) *mockCacheServer {
	t.Helper()
	if blockTokens <= 0 {
		blockTokens = 64
	}
	if minCacheTokens <= 0 {
		minCacheTokens = 64
	}
	m := &mockCacheServer{
		proto:          proto,
		blockTokens:    blockTokens,
		minCacheTokens: minCacheTokens,
		ttl:            ttl,
		prefillDelay:   prefillDelay,
		nowFn:          time.Now,
		matchPrefix:    commonPrefixBytes,
		buckets:        map[string][]mockCacheEntry{},
		handler:        handler,
	}
	for _, apply := range configure {
		apply(m)
	}
	m.srv = httptest.NewServer(http.HandlerFunc(m.serveHTTP))
	t.Cleanup(m.srv.Close)
	return m
}

func (m *mockCacheServer) URL() string { return m.srv.URL }

// canonicalPrefixStream defines the simulator's order: tools before system
// instructions and messages. It ignores tool_choice; provider templates,
// tokenization, routing and persistence can differ.
func canonicalPrefixStream(proto string, body map[string]any) string {
	var b strings.Builder
	if tools, ok := body["tools"]; ok && tools != nil {
		tb, _ := json.Marshal(tools)
		b.WriteString("TOOLS:")
		b.Write(tb)
		b.WriteByte('\n')
	} else {
		b.WriteString("TOOLS:NONE\n")
	}
	if proto == llm.ProtocolOpenAIResponses {
		if ins, ok := body["instructions"].(string); ok {
			b.WriteString("SYS:")
			b.WriteString(ins)
			b.WriteByte('\n')
		}
		if inp, ok := body["input"].([]any); ok {
			for _, it := range inp {
				ib, _ := json.Marshal(it)
				b.WriteString("IN:")
				b.Write(ib)
				b.WriteByte('\n')
			}
		}
	} else {
		if msgs, ok := body["messages"].([]any); ok {
			for _, msg := range msgs {
				mb, _ := json.Marshal(msg)
				b.WriteString("MSG:")
				b.Write(mb)
				b.WriteByte('\n')
			}
		}
	}
	return b.String()
}

func commonPrefixBytes(a, b string) int {
	n := min(len(a), len(b))
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	return i
}

func (m *mockCacheServer) serveHTTP(w http.ResponseWriter, r *http.Request) {
	cur := m.inFlight.Add(1)
	for {
		prev := m.maxInFlight.Load()
		if cur <= prev || m.maxInFlight.CompareAndSwap(prev, cur) {
			break
		}
	}
	defer m.inFlight.Add(-1)

	rawBytes, _ := io.ReadAll(r.Body)
	raw := string(rawBytes)
	var body map[string]any
	if err := json.Unmarshal(rawBytes, &body); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	reqNum := m.reqCount.Add(1)
	stream := canonicalPrefixStream(m.proto, body)
	totalInput := max(len(stream)/4, 1)

	bucket := "global"
	if k, ok := body["prompt_cache_key"].(string); ok && k != "" {
		bucket = k
	}

	// Lookup longest non-expired matching prefix BEFORE prefill completes
	// (modeling true concurrent cold-start races!).
	m.mu.Lock()
	now := m.nowFn()
	entries := m.buckets[bucket]
	kept := entries[:0]
	bestMatchBytes := 0
	for _, e := range entries {
		if m.ttl > 0 && now.After(e.expires) {
			continue
		}
		kept = append(kept, e)
		if lcp := m.matchPrefix(stream, e.prefix); lcp > bestMatchBytes {
			bestMatchBytes = lcp
		}
	}
	m.buckets[bucket] = kept
	m.mu.Unlock()

	cachedTokens := 0
	matchTokens := bestMatchBytes / 4
	if matchTokens >= m.minCacheTokens {
		cachedTokens = (matchTokens / m.blockTokens) * m.blockTokens
		if cachedTokens > totalInput {
			cachedTokens = totalInput
		}
	}
	uncachedTokens := max(totalInput-cachedTokens, 0)
	cacheWriteTokens := 0
	if uncachedTokens >= m.blockTokens {
		cacheWriteTokens = (uncachedTokens / m.blockTokens) * m.blockTokens
	}

	if m.beforeFill != nil && !m.beforeFill(r.Context(), body, cachedTokens, w) {
		return
	}
	if m.prefillDelay > 0 {
		time.Sleep(m.prefillDelay)
	}

	// Populate KV cache AFTER prefill finishes.
	m.mu.Lock()
	exp := time.Time{}
	if m.ttl > 0 {
		exp = m.nowFn().Add(m.ttl)
	}
	m.buckets[bucket] = append(m.buckets[bucket], mockCacheEntry{prefix: stream, expires: exp})
	m.mu.Unlock()

	text, calls := m.handler(reqNum, raw, body, cachedTokens, totalInput)
	outTokens := max(len(text)/4, 24)
	for _, c := range calls {
		outTokens += max(len(c[2])/4, 12)
	}

	w.Header().Set("Content-Type", "application/json")
	if m.proto == llm.ProtocolOpenAIResponses {
		var items []string
		if text != "" {
			tb, _ := json.Marshal(text)
			items = append(items, fmt.Sprintf(`{"type":"message","role":"assistant","content":[{"type":"output_text","text":%s}]}`, tb))
		}
		for _, c := range calls {
			ab, _ := json.Marshal(c[2])
			items = append(items, fmt.Sprintf(`{"type":"function_call","call_id":%q,"name":%q,"arguments":%s}`, c[0], c[1], ab))
		}
		fmt.Fprintf(w, `{"id":"resp_%d","model":"gpt-6-luna","status":"completed","output":[%s],"usage":{"input_tokens":%d,"output_tokens":%d,"total_tokens":%d,"input_tokens_details":{"cached_tokens":%d},"cache_creation_input_tokens":%d}}`,
			reqNum, strings.Join(items, ","), totalInput, outTokens, totalInput+outTokens, cachedTokens, cacheWriteTokens)
		return
	}

	msg := fmt.Sprintf(`{"role":"assistant","content":%q}`, text)
	finish := "stop"
	if len(calls) > 0 {
		finish = "tool_calls"
		var items []string
		for _, c := range calls {
			ab, _ := json.Marshal(c[2])
			items = append(items, fmt.Sprintf(`{"id":%q,"type":"function","function":{"name":%q,"arguments":%s}}`, c[0], c[1], ab))
		}
		msg = `{"role":"assistant","content":null,"tool_calls":[` + strings.Join(items, ",") + `]}`
	}
	fmt.Fprintf(w, `{"model":"deepseek-v4.1-flash","choices":[{"message":%s,"finish_reason":%q}],"usage":{"prompt_tokens":%d,"completion_tokens":%d,"total_tokens":%d,"prompt_cache_hit_tokens":%d,"prompt_cache_miss_tokens":%d,"cache_creation_input_tokens":%d}}`,
		msg, finish, totalInput, outTokens, totalInput+outTokens, cachedTokens, uncachedTokens, cacheWriteTokens)
}

// multiModuleProject creates an isolated git repository of synthetic modules.
func multiModuleProject(t *testing.T, mods ...string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "cachelab")
	files := map[string]string{
		"go.mod":    "module example.com/cachelab\n\ngo 1.25.0\n",
		"README.md": "# CacheLab\n\nMulti-module synthetic repository for offline cache experiments.\n",
	}
	if len(mods) == 0 {
		mods = []string{"api-auth", "api-router", "api-rate", "store-kv", "store-wal", "store-index", "ui-render", "ui-theme"}
	}
	for _, m := range mods {
		pkg := strings.ReplaceAll(m, "-", "_")
		var b strings.Builder
		fmt.Fprintf(&b, "package %s\n\n// Module %s handles deterministic domain operations.\n", pkg, m)
		for i := 0; i < 180; i++ {
			fmt.Fprintf(&b, "// Op%d executes step %d in %s.\nfunc Op%d(x int) int { return x + %d }\n\n", i, i, m, i, i)
		}
		files["internal/"+m+"/"+pkg+".go"] = b.String()
	}
	for p, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGitLab(t, dir, "init", "-q", "-b", "main")
	runGitLab(t, dir, "config", "user.email", "lab@example.com")
	runGitLab(t, dir, "config", "user.name", "CacheLab")
	runGitLab(t, dir, "add", "-A")
	runGitLab(t, dir, "commit", "-q", "-m", "initial")
	return dir
}

func runGitLab(t *testing.T, dir string, args ...string) {
	t.Helper()
	_ = testenv.Git(t, dir, args...)
}

func standardLabHandler(proto string, toolTurns int) func(int64, string, map[string]any, int, int) (string, [][3]string) {
	return func(_ int64, raw string, body map[string]any, _, _ int) (string, [][3]string) {
		// Identify target module from TaskPrompt.
		taskID := "overview"
		kind := "overview"
		srcPath := "go.mod"
		if _, rest, ok := strings.Cut(raw, "entry id: modules/"); ok {
			if module, _, ok := strings.Cut(rest, ", kind:"); ok {
				taskID = "modules/" + module
				kind = "module"
				srcPath = "internal/" + module + "/" + strings.ReplaceAll(module, "-", "_") + ".go"
			}
		}
		if strings.Contains(raw, "entry id: architecture") {
			taskID, kind, srcPath = "architecture", "architecture", "go.mod"
		} else if strings.Contains(raw, "entry id: testing") {
			taskID, kind, srcPath = "testing", "guide", "go.mod"
		}

		// Count tool results already present in this request.
		toolCount := 0
		if proto == llm.ProtocolOpenAIResponses {
			if inp, ok := body["input"].([]any); ok {
				for _, it := range inp {
					if m, ok := it.(map[string]any); ok && m["type"] == "function_call_output" {
						toolCount++
					}
				}
			}
		} else {
			if msgs, ok := body["messages"].([]any); ok {
				for _, it := range msgs {
					if m, ok := it.(map[string]any); ok && m["role"] == "tool" {
						toolCount++
					}
				}
			}
		}

		if toolCount < toolTurns && body["tool_choice"] != "none" {
			startLine := 1 + toolCount*40
			endLine := startLine + 39
			args, _ := json.Marshal(map[string]any{"path": srcPath, "start_line": startLine, "end_line": endLine})
			return "", [][3]string{{fmt.Sprintf("call_%d", toolCount), "read_file", string(args)}}
		}
		citeRange := "1-20"
		if srcPath == "go.mod" {
			citeRange = "1-3"
		}
		return fmt.Sprintf("=== BEGIN RWIKI ENTRY ===\n---\nid: %s\nkind: %s\ntitle: %s\nsummary: Deterministic grounded documentation for %s.\nbasis: source\n---\n\n## Overview\n\nDocumented from `%s:%s`.\n=== END RWIKI ENTRY ===",
			taskID, kind, taskID, taskID, srcPath, citeRange), nil
	}
}

func runLabExperiment(t *testing.T, proto, strategy string, concurrency, toolTurns int, prefillDelay time.Duration, only []string) (*Report, *mockCacheServer, *engine.Engine) {
	t.Helper()
	testenv.Isolate(t)
	dir := multiModuleProject(t)
	e := testenv.Open(t, dir)

	srv := newMockCacheServer(t, proto, 64, 64, 5*time.Minute, prefillDelay, standardLabHandler(proto, toolTurns))
	rep := runLabWithServer(t, t.Context(), e, srv, llm.Budget{MaxRequests: 500, MaxTokens: 5_000_000}, Options{Strategy: strategy, Concurrency: concurrency, Only: only})
	logLabLedger(t, fmt.Sprintf("%s/%s/c=%d", proto, strategy, concurrency), rep.Stats, rep.Breakdown.Requests)
	return rep, srv, e
}

func runLabWithServer(t *testing.T, ctx context.Context, e *engine.Engine, srv *mockCacheServer, budget llm.Budget, o Options) *Report {
	t.Helper()
	meter := llm.NewMeter(budget)
	kr := func(ctx context.Context, id string) (string, error) {
		b, err := e.Store.Read(id)
		return string(b), err
	}
	modelName := "deepseek-v4.1-flash"
	if srv.proto == llm.ProtocolOpenAIResponses {
		modelName = "gpt-6-luna"
	}
	exec, err := NewModelExecutorFromProfile("lab", userconfig.ExecutorProfile{
		Type:            userconfig.ExecutorAPI,
		Protocol:        srv.proto,
		BaseURL:         srv.URL(),
		Model:           modelName,
		ContextTokens:   64000,
		MaxOutputTokens: 4096,
		MaxSteps:        12,
		Cache:           userconfig.CacheConfig{Enabled: "auto"},
	}, meter, e.Root, kr, "en")
	if err != nil {
		t.Fatal(err)
	}
	o.Executor, o.Operation, o.PriceOverrides = exec, "generate", labRates(srv.URL())
	rep, err := Run(ctx, e, o)
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

func labRates(route string) map[string]observe.PriceEntry {
	return map[string]observe.PriceEntry{
		"deepseek-v4.1-flash": {Route: route, Provider: "fixture", Currency: "USD", EffectiveDate: "2026-12-02", PriceSource: "synthetic:cache-lab", UncachedInputPerM: .27, CachedInputPerM: .027, OutputPerM: 1.10, CacheWriteMode: observe.WriteSurcharge},
		"gpt-6-luna":          {Route: route, Provider: "fixture", Currency: "USD", EffectiveDate: "2026-12-02", PriceSource: "synthetic:cache-lab", UncachedInputPerM: .40, CachedInputPerM: .04, OutputPerM: 1.60, CacheWriteMode: observe.WriteSurcharge},
	}
}

func fmtRate(p *float64) string {
	if p == nil {
		return "unmeasured"
	}
	return fmt.Sprintf("%.2f%%", *p)
}

// Recompute each sample from settled attempts, including the cohort denominators.
func logLabLedger(t *testing.T, label string, st llm.Stats, records []llm.RequestRecord) {
	t.Helper()
	var in, read, write, out, failed, measured, coldIn, coldRead, hotIn, hotRead int
	for _, r := range records {
		in += r.PromptTokens
		read += r.CachedTokens
		write += r.CacheWriteTokens
		out += r.CompletionTokens
		if r.Failed {
			failed++
		}
		if r.CacheMeasured {
			measured++
			if !r.AgentInvocation && r.ReportedInputTokens != nil {
				if r.ColdStart {
					coldIn += *r.ReportedInputTokens
					coldRead += r.CachedTokens
				} else {
					hotIn += *r.ReportedInputTokens
					hotRead += r.CachedTokens
				}
			}
		}
	}
	if len(records) != st.Requests || failed != st.Failed || in != st.PromptTokens || read != st.CachedTokens || write != st.CacheWriteTokens || out != st.CompletionTokens || measured != st.CacheMeasuredRequests || coldIn != st.ColdPromptTokens || coldRead != st.ColdCachedTokens || hotIn != st.HotPromptTokens || hotRead != st.HotCachedTokens {
		t.Fatalf("%s: request rollup does not reconcile: %d/%d/%d/%d, cold=%d/%d hot=%d/%d, %+v", label, in, read, write, out, coldRead, coldIn, hotRead, hotIn, st)
	}
	t.Logf("lab_ledger %s: attempts=%d (http=%d agent=%d), failed=%d measured=%d; input=%d output=%d cache_read=%d cache_write=%d cold=%d/%d hot=%d/%d cold_dispatch=%d overlap=%d first_task=%d", label, len(records), st.HTTPAttempts, st.AgentInvocations, failed, measured, in, out, read, write, coldRead, coldIn, hotRead, hotIn, st.ColdDispatches, st.OverlappingCold, st.FirstTaskDispatches)
}

// TestCacheLabExperimentsC1toC12 runs the zero-cost simulation matrix. Fixture
// responses are scripted; concurrent arrival order and throughput may vary.
func TestCacheLabExperimentsC1toC12(t *testing.T) {
	moduleIDs := []string{
		"modules/api-auth", "modules/api-router", "modules/api-rate",
		"modules/store-kv", "modules/store-wal", "modules/store-index",
		"modules/ui-render", "modules/ui-theme",
	}

	t.Run("C1_ColdStartAndHotCacheWithTTL", func(t *testing.T) {
		now := time.Date(2026, 12, 2, 14, 0, 0, 0, time.UTC)
		srv := newMockCacheServer(t, llm.ProtocolOpenAIChat, 64, 64, 5*time.Minute, 0, func(n int64, raw string, body map[string]any, cached, total int) (string, [][3]string) {
			if n <= 4 {
				return "", [][3]string{{fmt.Sprintf("c%d", n), "echo", fmt.Sprintf(`{"n":%d}`, n)}}
			}
			return "done", nil
		})
		srv.nowFn = func() time.Time { return now }

		meter := llm.NewMeter(llm.Budget{})
		meter.SetCacheTTL(5 * time.Minute)
		meter.SetClock(func() time.Time { return now })
		c := llm.NewClient(llm.Config{BaseURL: srv.URL(), Model: "deepseek-v4.1-flash"}, meter)
		tool := llm.Tool{Name: "echo", Description: "echo", Parameters: `{"type":"object"}`, Run: func(context.Context, json.RawMessage) (string, error) { return "small-result", nil }}
		project := ProjectContextPrompt(&Request{Project: "lab", ProjectContext: strings.Repeat("Shared project invariant documentation line.\n", 80)})

		ctx := llm.WithRequestScope(context.Background(), llm.RequestScope{TaskID: "t1", PrefixFamily: "fam1"})
		if _, err := c.Run(ctx, []llm.Message{{Role: "system", Content: SystemPrompt()}, {Role: "user", Content: project}, {Role: "user", Content: "Task 1"}}, []llm.Tool{tool}, llm.LoopOptions{MaxSteps: 6}); err != nil {
			t.Fatal(err)
		}
		st := meter.Stats()
		logLabLedger(t, "C1 before TTL", st, meter.Breakdown().Requests)
		t.Logf("C1 Cold=%s Hot=%s Overall=%s CacheWrite=%d Uncached=%d", fmtRate(st.ColdCacheHitRate), fmtRate(st.HotCacheHitRate), fmtRate(st.OverallCacheHitRate), st.CacheWriteTokens, st.UncachedInputTokens)
		if st.ColdCacheHitRate == nil || *st.ColdCacheHitRate != 0 {
			t.Fatalf("expected cold hit rate 0%%, got %v", st.ColdCacheHitRate)
		}
		if st.HotCacheHitRate == nil || *st.HotCacheHitRate < 95.0 {
			t.Fatalf("expected hot hit rate >=95%%, got %v", st.HotCacheHitRate)
		}

		// Advance clock beyond TTL -> next request misses cache (cold again!).
		now = now.Add(10 * time.Minute)
		resp, err := c.Complete(ctx, llm.Request{Messages: []llm.Message{{Role: "system", Content: SystemPrompt()}, {Role: "user", Content: project}, {Role: "user", Content: "Task 2"}}})
		if err != nil {
			t.Fatal(err)
		}
		if resp.Usage.CachedTokens != 0 {
			t.Fatalf("expected 0 cached tokens after TTL expiry, got %d", resp.Usage.CachedTokens)
		}
		logLabLedger(t, "C1 after TTL", meter.Stats(), meter.Breakdown().Requests)
	})

	t.Run("C2_MultiTurnAppendOnlyVsBaselineInPlaceAndFinalToolDrop", func(t *testing.T) {
		// The forced-elision script is not the 4823ab0 binary: the original
		// loop elides history only at a context threshold.
		project := ProjectContextPrompt(&Request{Project: "lab", ProjectContext: strings.Repeat("Stable architectural rule line.\n", 90)})
		runSeq := func(mutateInPlace, dropToolsOnFinal bool) llm.Stats {
			srv := newMockCacheServer(t, llm.ProtocolOpenAIChat, 64, 64, 5*time.Minute, 0, func(n int64, raw string, body map[string]any, cached, total int) (string, [][3]string) {
				if n <= 4 && body["tool_choice"] != "none" {
					return "", [][3]string{{fmt.Sprintf("c%d", n), "read", fmt.Sprintf(`{"i":%d}`, n)}}
				}
				return "final synthesis", nil
			})
			meter := llm.NewMeter(llm.Budget{})
			c := llm.NewClient(llm.Config{BaseURL: srv.URL(), Model: "deepseek-v4.1-flash", FinalToolChoice: "none"}, meter)
			specs := llm.CanonicalToolSpecs([]llm.ToolSpec{{Type: "function", Function: struct {
				Name        string          `json:"name"`
				Description string          `json:"description"`
				Parameters  json.RawMessage `json:"parameters"`
			}{Name: "read", Description: "Read file", Parameters: json.RawMessage(`{"type":"object"}`)}}})

			if !mutateInPlace && !dropToolsOnFinal {
				tool := llm.Tool{Name: "read", Description: "Read file", Parameters: `{"type":"object"}`, Run: func(context.Context, json.RawMessage) (string, error) {
					return strings.Repeat("source line\n", 40), nil
				}}
				_, err := c.Run(context.Background(), []llm.Message{{Role: "system", Content: SystemPrompt()}, {Role: "user", Content: project}, {Role: "user", Content: "Task"}}, []llm.Tool{tool}, llm.LoopOptions{MaxSteps: 4})
				if err != nil {
					t.Fatal(err)
				}
				logLabLedger(t, "C2 production append-only", meter.Stats(), meter.Breakdown().Requests)
				return meter.Stats()
			}
			// Forced elision and final tool omission are diagnostic conditions.
			msgs := []llm.Message{{Role: "system", Content: SystemPrompt()}, {Role: "user", Content: project}, {Role: "user", Content: "Task"}}
			for step := 0; step <= 4; step++ {
				final := step == 4
				req := llm.Request{Messages: msgs}
				if !final || !dropToolsOnFinal {
					req.Tools = specs
					if final {
						req.ToolChoice = "none"
					}
				}
				if final {
					msgs = append(msgs, llm.Message{Role: "user", Content: "Write final answer."})
					req.Messages = msgs
				}
				resp, err := c.Complete(context.Background(), req)
				if err != nil {
					t.Fatal(err)
				}
				if final || len(resp.Message.ToolCalls) == 0 {
					break
				}
				msgs = append(msgs, resp.Message, llm.Message{Role: "tool", ToolCallID: resp.Message.ToolCalls[0].ID, Content: strings.Repeat("source line\n", 40)})
				if mutateInPlace && step >= 1 {
					// Mutate the first historical tool output in place (destroys downstream KV cache!).
					for i := range msgs {
						if msgs[i].Role == "tool" && i < len(msgs)-2 {
							msgs[i].Content = "[earlier tool output elided]"
							break
						}
					}
				}
			}
			logLabLedger(t, "C2 forced-elision script", meter.Stats(), meter.Breakdown().Requests)
			return meter.Stats()
		}

		base := runSeq(true, true)
		opt := runSeq(false, false)
		t.Logf("C2 Baseline (in-place elision + drop tools): Overall=%s Hot=%s Uncached=%d TotalIn=%d",
			fmtRate(base.OverallCacheHitRate), fmtRate(base.HotCacheHitRate), base.UncachedInputTokens, base.PromptTokens)
		t.Logf("C2 Optimized (append-only + tool_choice=none): Overall=%s Hot=%s Uncached=%d TotalIn=%d",
			fmtRate(opt.OverallCacheHitRate), fmtRate(opt.HotCacheHitRate), opt.UncachedInputTokens, opt.PromptTokens)
		if opt.OverallCacheHitRate == nil || base.OverallCacheHitRate == nil || *opt.OverallCacheHitRate <= *base.OverallCacheHitRate {
			t.Fatalf("expected optimized hit rate > baseline: opt=%v base=%v", opt.OverallCacheHitRate, base.OverallCacheHitRate)
		}
		if opt.UncachedInputTokens >= base.UncachedInputTokens {
			t.Fatalf("expected optimized uncached tokens < baseline: opt=%d base=%d", opt.UncachedInputTokens, base.UncachedInputTokens)
		}
	})

	t.Run("C3_CrossTaskSharedStaticPrefix", func(t *testing.T) {
		rep, _, _ := runLabExperiment(t, llm.ProtocolOpenAIChat, SchedulePrefixAffinity, 1, 2, 0, moduleIDs[:4])
		t.Logf("C3 Cross-Task (4 modules, c=1): Published=%d/%d Cold=%s Hot=%s Overall=%s Uncached=%d TotalIn=%d Cost=$%.6f",
			rep.Published, rep.Planned, fmtRate(rep.Stats.ColdCacheHitRate), fmtRate(rep.Stats.HotCacheHitRate),
			fmtRate(rep.Stats.OverallCacheHitRate), rep.Stats.UncachedInputTokens, rep.Stats.PromptTokens, rep.Cost.TotalCost)
		if rep.Published != 4 || rep.Stats.HotCacheHitRate == nil || *rep.Stats.HotCacheHitRate < 85.0 {
			t.Fatalf("unexpected C3 result: pub=%d hot=%v", rep.Published, fmtRate(rep.Stats.HotCacheHitRate))
		}
	})

	t.Run("C4_StrategyComparison_A_B_C_D_E", func(t *testing.T) {
		runC4Comparison(t)

		// Strategy C is illustrative only: tool count/size, prompts, timing
		// and response rules differ from A, B, D and E.
		srvC := newMockCacheServer(t, llm.ProtocolOpenAIChat, 64, 64, 5*time.Minute, 0, func(n int64, raw string, body map[string]any, cached, total int) (string, [][3]string) {
			if n%2 == 1 {
				return "", [][3]string{{fmt.Sprintf("c%d", n), "read", fmt.Sprintf(`{"n":%d}`, n)}}
			}
			return "=== BEGIN RWIKI ENTRY ===\nentry\n=== END RWIKI ENTRY ===", nil
		})
		meterC := llm.NewMeter(llm.Budget{})
		cliC := llm.NewClient(llm.Config{BaseURL: srvC.URL(), Model: "deepseek-v4.1-flash"}, meterC)
		projectC := ProjectContextPrompt(&Request{Project: "lab", ProjectContext: strings.Repeat("Module context.\n", 40)})
		msgsC := []llm.Message{{Role: "system", Content: SystemPrompt()}, {Role: "user", Content: projectC}}
		toolC := llm.Tool{Name: "read", Description: "read", Parameters: `{"type":"object"}`, Run: func(context.Context, json.RawMessage) (string, error) {
			return strings.Repeat("module source lines\n", 120), nil
		}}
		for taskIdx := 0; taskIdx < 8; taskIdx++ {
			msgsC = append(msgsC, llm.Message{Role: "user", Content: fmt.Sprintf("Task %d: document modules/m%d", taskIdx, taskIdx)})
			resC, err := cliC.Run(context.Background(), msgsC, []llm.Tool{toolC}, llm.LoopOptions{MaxSteps: 4})
			if err != nil {
				t.Fatal(err)
			}
			msgsC = resC.Messages
		}
		stC := meterC.Stats()
		logLabLedger(t, "C4 C simulation", stC, meterC.Breakdown().Requests)
		logC4Sample(t, "C", stC, meterC.Breakdown().Requests)
		costC := observe.EstimateCost(observe.CostInput{
			Model: "deepseek-v4.1-flash", PromptTokens: stC.PromptTokens, CachedTokens: stC.CachedTokens,
			CacheWrite: stC.CacheWriteTokens, OutputTokens: stC.CompletionTokens, TokenMetering: stC.TokenMetering, CacheMeasured: true,
			Route: srvC.URL(), CacheWriteReported: true,
		}, labRates(srvC.URL()))
		t.Logf("C4 cost C: %s %.9f", costC.Basis, costC.TotalCost)

		t.Logf("C4 Strategy C (SessionReuse c=1 sim):  Overall=%s Hot=%s Uncached=%d TotalIn=%d CacheWrite=%d Cost=$%.6f (inflated input + cross-task contamination risk)",
			fmtRate(stC.OverallCacheHitRate), fmtRate(stC.HotCacheHitRate), stC.UncachedInputTokens, stC.PromptTokens, stC.CacheWriteTokens, costC.TotalCost)
	})

	t.Run("C5_ConcurrencyMatrix_1_2_4_8", func(t *testing.T) {
		for _, c := range []int{1, 2, 4, 8} {
			rep, srv, _ := runLabExperiment(t, llm.ProtocolOpenAIChat, SchedulePrefixAffinity, c, 2, 15*time.Millisecond, moduleIDs)
			throughput := float64(rep.Published) / max(rep.Seconds, 0.001)
			t.Logf("C5 Concurrency=%d maxInFlight=%d Workers=%d Reqs=%d Overall=%s Cold=%s Hot=%s Uncached=%d TotalIn=%d Cost=$%.6f Dur=%.3fs Throughput=%.1f tasks/s Failed=%d",
				c, srv.maxInFlight.Load(), len(rep.Breakdown.Workers), rep.Stats.Requests,
				fmtRate(rep.Stats.OverallCacheHitRate), fmtRate(rep.Stats.ColdCacheHitRate), fmtRate(rep.Stats.HotCacheHitRate),
				rep.Stats.UncachedInputTokens, rep.Stats.PromptTokens, rep.Cost.TotalCost, rep.Seconds, throughput, rep.Failed)
			if rep.Published != len(moduleIDs) || rep.Failed != 0 {
				t.Fatalf("c=%d failed: pub=%d failed=%d", c, rep.Published, rep.Failed)
			}
		}
	})

	t.Run("C6_CompactionEpochResetCacheAndRC06", func(t *testing.T) {
		srv := newMockCacheServer(t, llm.ProtocolOpenAIChat, 64, 64, 5*time.Minute, 0, func(n int64, raw string, body map[string]any, cached, total int) (string, [][3]string) {
			if n <= 4 {
				return "", [][3]string{{fmt.Sprintf("c%d", n), "big", fmt.Sprintf(`{"k":%d}`, n)}}
			}
			return "done", nil
		})
		meter := llm.NewMeter(llm.Budget{})
		c := llm.NewClient(llm.Config{BaseURL: srv.URL(), Model: "deepseek-v4.1-flash", ContextTokens: 3200}, meter)
		tool := llm.Tool{Name: "big", Description: "big", Parameters: `{"type":"object"}`, Run: func(context.Context, json.RawMessage) (string, error) {
			return strings.Repeat("source-block ", 350), nil
		}}
		project := ProjectContextPrompt(&Request{Project: "lab", ProjectContext: strings.Repeat("Stable policy.\n", 30)})
		res, err := c.Run(context.Background(), []llm.Message{{Role: "system", Content: SystemPrompt()}, {Role: "user", Content: project}, {Role: "user", Content: "Task"}}, []llm.Tool{tool}, llm.LoopOptions{ContextTokens: 3200, EpochTriggerTokens: 2000})
		if err != nil {
			t.Fatal(err)
		}
		st := meter.Stats()
		logLabLedger(t, "C6", st, meter.Breakdown().Requests)
		t.Logf("C6 EpochResets=%d Overall=%s Hot=%s Uncached=%d", res.EpochResets, fmtRate(st.OverallCacheHitRate), fmtRate(st.HotCacheHitRate), st.UncachedInputTokens)
		if res.EpochResets < 1 {
			t.Fatalf("expected >=1 epoch reset, got 0")
		}
		// Static prefix must STILL hit cache even across Epoch Resets!
		if st.HotCacheHitRate == nil || *st.HotCacheHitRate < 40.0 {
			t.Fatalf("expected static prefix cache hits after epoch reset, got %v", st.HotCacheHitRate)
		}
	})

	t.Run("C7_ChatVsResponsesProtocols", func(t *testing.T) {
		repChat, _, _ := runLabExperiment(t, llm.ProtocolOpenAIChat, SchedulePrefixAffinity, 2, 2, 5*time.Millisecond, moduleIDs[:4])
		repResp, _, _ := runLabExperiment(t, llm.ProtocolOpenAIResponses, SchedulePrefixAffinity, 2, 2, 5*time.Millisecond, moduleIDs[:4])
		t.Logf("C7 Chat:      Pub=%d Overall=%s Hot=%s Uncached=%d TotalIn=%d Cost=$%.6f",
			repChat.Published, fmtRate(repChat.Stats.OverallCacheHitRate), fmtRate(repChat.Stats.HotCacheHitRate), repChat.Stats.UncachedInputTokens, repChat.Stats.PromptTokens, repChat.Cost.TotalCost)
		t.Logf("C7 Responses: Pub=%d Overall=%s Hot=%s Uncached=%d TotalIn=%d Cost=$%.6f",
			repResp.Published, fmtRate(repResp.Stats.OverallCacheHitRate), fmtRate(repResp.Stats.HotCacheHitRate), repResp.Stats.UncachedInputTokens, repResp.Stats.PromptTokens, repResp.Cost.TotalCost)
		if repChat.Published != 4 || repResp.Published != 4 {
			t.Fatalf("C7 publish mismatch: chat=%d resp=%d", repChat.Published, repResp.Published)
		}
	})

	t.Run("C8_FullGenerationAndVerifyStrict", func(t *testing.T) {
		rep, _, eng := runLabExperiment(t, llm.ProtocolOpenAIChat, SchedulePrefixAffinity, 4, 2, 5*time.Millisecond, nil)
		vr, err := eng.Verify(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		ok := vr.Errors == 0 && vr.Warnings == 0 && len(vr.Stale) == 0 && len(vr.Unknown) == 0
		t.Logf("C8 FullGen: Planned=%d Published=%d Pending=%d Overall=%s Hot=%s VerifyOK=%v Errors=%d Stale=%d",
			rep.Planned, rep.Published, rep.Pending, fmtRate(rep.Stats.OverallCacheHitRate), fmtRate(rep.Stats.HotCacheHitRate), ok, vr.Errors, len(vr.Stale))
		if rep.Published != rep.Planned || rep.Pending != 0 || !ok {
			t.Fatalf("C8 full gen/verify failed: pub=%d/%d pending=%d verify=%+v", rep.Published, rep.Planned, rep.Pending, vr)
		}
	})

	t.Run("C9_GitIncrementalUpdate", func(t *testing.T) {
		rep, srv, eng := runLabExperiment(t, llm.ProtocolOpenAIChat, SchedulePrefixAffinity, 2, 2, 0, moduleIDs[:3])
		if rep.Published != 3 {
			t.Fatalf("initial gen pub=%d, want 3", rep.Published)
		}
		// Mutate cited lines inside api-auth source file and commit -> modules/api-auth becomes stale!
		p := filepath.Join(eng.P.Root, "internal", "api-auth", "api_auth.go")
		orig, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		mutated := strings.Replace(string(orig), "func Op0(x int) int { return x + 0 }", "func Op0(x int) int { return x + 999 }", 1)
		if err := os.WriteFile(p, []byte(mutated), 0o644); err != nil {
			t.Fatal(err)
		}
		runGitLab(t, eng.P.Root, "add", "-A")
		runGitLab(t, eng.P.Root, "commit", "-q", "-m", "update api-auth")
		eng.Reset()

		meter := llm.NewMeter(llm.Budget{})
		exec, err := NewModelExecutorFromProfile("lab", userconfig.ExecutorProfile{
			Type: userconfig.ExecutorAPI, Protocol: llm.ProtocolOpenAIChat, BaseURL: srv.URL(), Model: "deepseek-v4.1-flash",
		}, meter, eng.Root, nil, "en")
		if err != nil {
			t.Fatal(err)
		}
		upd, err := Run(context.Background(), eng, Options{
			Executor:  exec,
			Operation: "update",
			Actions:   map[string]bool{"refresh": true, "extend": true},
		})
		if err != nil {
			t.Fatal(err)
		}
		logLabLedger(t, "C9 update", upd.Stats, upd.Breakdown.Requests)
		t.Logf("C9 Incremental Update: Planned=%d Published=%d Overall=%s Hot=%s",
			upd.Planned, upd.Published, fmtRate(upd.Stats.OverallCacheHitRate), fmtRate(upd.Stats.HotCacheHitRate))
		if upd.Planned != 1 || upd.Published != 1 {
			t.Fatalf("expected 1 stale task refreshed, got planned=%d pub=%d", upd.Planned, upd.Published)
		}
	})

	t.Run("C10_InterruptedRunRecovery", func(t *testing.T) {
		testenv.Isolate(t)
		dir := multiModuleProject(t)
		e := testenv.Open(t, dir)

		ctx, cancel := context.WithCancel(context.Background())
		var completed atomic.Int32
		srv := newMockCacheServer(t, llm.ProtocolOpenAIChat, 64, 64, 5*time.Minute, 0, func(n int64, raw string, body map[string]any, cached, total int) (string, [][3]string) {
			txt, calls := standardLabHandler(llm.ProtocolOpenAIChat, 1)(n, raw, body, cached, total)
			// Cancel on the start of task 3 (after tasks 1 & 2 finished publishing cleanly).
			if len(calls) > 0 && completed.Add(1) == 3 {
				cancel()
			}
			return txt, calls
		})
		exec1, _ := NewModelExecutorFromProfile("lab", userconfig.ExecutorProfile{
			Type: userconfig.ExecutorAPI, Protocol: llm.ProtocolOpenAIChat, BaseURL: srv.URL(), Model: "deepseek-v4.1-flash",
		}, llm.NewMeter(llm.Budget{}), e.Root, nil, "en")
		rep1, err := Run(ctx, e, Options{Executor: exec1, Only: moduleIDs[:4], Concurrency: 1})
		if err != nil {
			t.Fatal(err)
		}
		if rep1.Stopped != "interrupted" || rep1.Published != 2 {
			t.Fatalf("expected partial interrupted run with 2 published, got pub=%d fail=%d skip=%d stopped=%q tasks=%+v",
				rep1.Published, rep1.Failed, rep1.Skipped, rep1.Stopped, rep1.Tasks)
		}
		// Resume cleanly with a fresh context: already-published entries are skipped by plan!
		exec2, _ := NewModelExecutorFromProfile("lab", userconfig.ExecutorProfile{
			Type: userconfig.ExecutorAPI, Protocol: llm.ProtocolOpenAIChat, BaseURL: srv.URL(), Model: "deepseek-v4.1-flash",
		}, llm.NewMeter(llm.Budget{}), e.Root, nil, "en")
		rep2, err := Run(context.Background(), e, Options{Executor: exec2, Only: moduleIDs[:4], Concurrency: 2})
		if err != nil {
			t.Fatal(err)
		}
		logLabLedger(t, "C10 interrupted", rep1.Stats, rep1.Breakdown.Requests)
		logLabLedger(t, "C10 resumed selection", rep2.Stats, rep2.Breakdown.Requests)
		t.Logf("C10 Recovery: Run1(pub=%d,fail=%d,skip=%d,stopped=%s) -> Run2(planned=%d,pub=%d,pending=%d)",
			rep1.Published, rep1.Failed, rep1.Skipped, rep1.Stopped, rep2.Planned, rep2.Published, rep2.Pending)
		if rep1.Published+rep2.Published != 4 || rep2.Planned != 2 {
			t.Fatalf("expected Run2 to plan and publish only the remaining 2 tasks: run1=%d run2=%d/%d", rep1.Published, rep2.Published, rep2.Planned)
		}
	})

	t.Run("C11_WorkerPrefixAffinityAndWorkStealing", func(t *testing.T) {
		rep, _, _ := runLabExperiment(t, llm.ProtocolOpenAIChat, SchedulePrefixAffinity, 3, 1, 5*time.Millisecond, moduleIDs)
		byWorker := map[string][]string{}
		for _, tr := range rep.Tasks {
			byWorker[tr.WorkerID] = append(byWorker[tr.WorkerID], tr.ID+"("+tr.AffinityGroup+")")
		}
		var keys []string
		for k := range byWorker {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			t.Logf("C11 %s -> %v", k, byWorker[k])
		}
		if len(byWorker) < 2 {
			t.Fatalf("expected multiple concurrent workers, got %v", byWorker)
		}
	})

	t.Run("C12_ExternalAgentCLIObservabilityHonesty", func(t *testing.T) {
		// A pinned Codex-shaped invocation reports one cumulative turn and
		// no serving model or internal HTTP attempt count.
		codexStream := strings.Join([]string{
			`{"type":"thread.started","thread_id":"t-c12"}`,
			`{"type":"turn.started"}`,
			`{"type":"item.completed","item":{"type":"agent_message","text":"ok"}}`,
			`{"type":"turn.completed","usage":{"input_tokens":12000,"cached_input_tokens":11760,"output_tokens":300}}`,
		}, "\n")
		for _, tc := range []struct {
			name   string
			parsed agentParseResult
		}{
			{"codex-json", parseAgentOutputDetail("codex-json", []byte(codexStream))},
			{"plain", parseAgentOutputDetail("plain", []byte("ok"))},
		} {
			m := llm.NewMeter(llm.Budget{})
			scope := llm.RequestScope{TaskID: "m1", AgentInvocation: true, NativeUsageKnown: tc.parsed.UsageKnown, NativeUsagePartial: tc.parsed.UsagePartial}
			if err := m.Dispatch(&scope, 0, 0); err != nil {
				t.Fatal(err)
			}
			m.EndWithScope(scope, tc.parsed.Usage, 0, 0)
			m.AddObservedTurnsWithScope(scope, tc.parsed.ObservedModelRequests)
			st := m.Stats()
			logLabLedger(t, "C12 "+tc.name, st, m.Breakdown().Requests)
			if tc.name == "codex-json" {
				if tc.parsed.ObservedModel != "" || st.ObservedModelRequests != 1 || st.HTTPAttempts != 0 || st.CacheTelemetry != llm.CacheTelemetryMeasured || st.HotCacheHitRate != nil || st.OverallCacheHitRate == nil || *st.OverallCacheHitRate != 98 {
					t.Fatalf("C12 Codex fixture mismatch: %+v / %+v", tc.parsed, st)
				}
			} else if st.ObservedModelRequests != 0 || st.TokenMetering != llm.MeteringUnmeasured || st.CacheTelemetry != llm.CacheTelemetryUnmeasured || st.OverallCacheHitRate != nil {
				t.Fatalf("C12 plain CLI must be unmeasured: %+v", st)
			}
		}
	})
}

func TestRuntimeObservabilityMemoryOverhead(t *testing.T) {
	runtime.GC()
	var mBefore, mAfter runtime.MemStats
	runtime.ReadMemStats(&mBefore)

	bus := observe.NewBus(observe.BusDefaults{RunID: "mem-bench", Executor: "deepseek"})
	meter := llm.NewMeter(llm.Budget{})
	for i := 0; i < 500; i++ {
		_ = meter.Begin(1000, 100)
		meter.EndWithScope(llm.RequestScope{TaskID: "modules/a", WorkerID: "W1", PrefixFamily: "p1"}, llm.Usage{
			PromptTokens: 1000, CachedTokens: 990, CompletionTokens: 80, CacheMeasured: true,
		}, 1000, 100)
		bus.Emit(observe.Event{Type: observe.EventRequestCompleted, TaskID: "modules/a", WorkerID: "W1"})
	}
	bus.Close()
	runtime.GC()
	runtime.ReadMemStats(&mAfter)
	allocDeltaKB := int64(mAfter.TotalAlloc-mBefore.TotalAlloc) / 1024
	heapKB := int64(mAfter.HeapAlloc) / 1024
	t.Logf("Observability 500-request overhead: total_alloc_delta=%d KB, live_heap=%d KB", allocDeltaKB, heapKB)
	if heapKB > 64*1024 {
		t.Fatalf("unexpected live heap bloat: %d KB", heapKB)
	}
}
