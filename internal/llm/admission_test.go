package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"
)

func responseJSON(proto, text string, calls [][3]string) string {
	if proto == ProtocolOpenAIResponses {
		var items []string
		if text != "" {
			tb, _ := json.Marshal(text)
			items = append(items, fmt.Sprintf(`{"type":"message","role":"assistant","content":[{"type":"output_text","text":%s}]}`, tb))
		}
		for _, c := range calls {
			ab, _ := json.Marshal(c[2])
			items = append(items, fmt.Sprintf(`{"type":"function_call","call_id":%q,"name":%q,"arguments":%s}`, c[0], c[1], ab))
		}
		return fmt.Sprintf(`{"id":"r","status":"completed","output":[%s],"usage":{"input_tokens":20,"output_tokens":10,"total_tokens":30}}`, strings.Join(items, ","))
	}
	var tcJSON string
	if len(calls) > 0 {
		var items []string
		for _, c := range calls {
			ab, _ := json.Marshal(c[2])
			items = append(items, fmt.Sprintf(`{"id":%q,"type":"function","function":{"name":%q,"arguments":%s}}`, c[0], c[1], ab))
		}
		tcJSON = "[" + strings.Join(items, ",") + "]"
	}
	return completion(text, tcJSON, "")
}

// Contract D (FINAL-04): Every HTTP model request (initial, direct Complete,
// tool loop, post-compaction, repair, final no-tool, retry) on BOTH Chat
// Completions and Responses API must pass unified context and cumulative budget
// admission BEFORE any HTTP dispatch or Meter reservation.
func TestContractDUnifiedRequestAdmission(t *testing.T) {
	protocols := []string{ProtocolOpenAIChat, ProtocolOpenAIResponses}

	t.Run("direct Complete rejects over Config.ContextTokens and Request.ContextTokens with zero HTTP calls", func(t *testing.T) {
		for _, proto := range protocols {
			t.Run(proto, func(t *testing.T) {
				var hits atomic.Int32
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					hits.Add(1)
					w.Header().Set("Content-Type", "application/json")
					io.WriteString(w, responseJSON(proto, "ok", nil))
				}))
				defer srv.Close()

				const secretPrompt = "PRIVATE_SOURCE_SENTINEL_NEVER_LEAK_IN_ERROR"
				meter := NewMeter(Budget{MaxRequests: 5, MaxTokens: 5000})
				c := NewClient(Config{
					Protocol:      proto,
					BaseURL:       srv.URL,
					Model:         "test-model",
					ContextTokens: 40,
					MaxAttempts:   4,
				}, meter)

				req := Request{Messages: []Message{
					{Role: "system", Content: "You are a documentation generator."},
					{Role: "user", Content: secretPrompt + " " + strings.Repeat("alpha ", 60)},
				}}
				_, err := c.Complete(context.Background(), req)
				if !errors.Is(err, ErrContextBudget) {
					t.Fatalf("Complete err = %v, want ErrContextBudget", err)
				}
				if strings.Contains(err.Error(), secretPrompt) {
					t.Fatalf("admission error leaked prompt content: %v", err)
				}
				if hits.Load() != 0 {
					t.Fatalf("server received %d requests, want 0", hits.Load())
				}
				st := meter.Stats()
				if st.Requests != 0 || st.Failed != 0 || st.Total() != 0 {
					t.Fatalf("meter charged rejected admission: %+v", st)
				}

				// Caller passing a larger Request.ContextTokens must NOT enlarge Config.ContextTokens.
				req.ContextTokens = 99999
				_, err = c.Complete(context.Background(), req)
				if !errors.Is(err, ErrContextBudget) {
					t.Fatalf("Complete with enlarged Request.ContextTokens err = %v, want ErrContextBudget", err)
				}
				if hits.Load() != 0 {
					t.Fatalf("server received %d requests after enlarged Request.ContextTokens, want 0", hits.Load())
				}

				// Tighter Request.ContextTokens must restrict an unbounded client.
				c2 := NewClient(Config{Protocol: proto, BaseURL: srv.URL, Model: "test-model"}, NewMeter(Budget{}))
				_, err = c2.Complete(context.Background(), Request{
					Messages:      []Message{{Role: "user", Content: strings.Repeat("beta ", 40)}},
					ContextTokens: 20,
				})
				if !errors.Is(err, ErrContextBudget) {
					t.Fatalf("Complete with tight Request.ContextTokens err = %v, want ErrContextBudget", err)
				}
				if hits.Load() != 0 {
					t.Fatalf("server received %d requests, want 0", hits.Load())
				}
			})
		}
	})

	t.Run("tool schema pushes request over context budget with zero HTTP calls", func(t *testing.T) {
		for _, proto := range protocols {
			t.Run(proto, func(t *testing.T) {
				var hits atomic.Int32
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					hits.Add(1)
					w.Header().Set("Content-Type", "application/json")
					io.WriteString(w, responseJSON(proto, "ok", nil))
				}))
				defer srv.Close()

				bigTool := Tool{
					Name:        "inspect_repository",
					Description: strings.Repeat("detailed tool schema description ", 20),
					Parameters:  `{"type":"object","properties":{"path":{"type":"string","description":"relative repository path"},"start_line":{"type":"integer"},"end_line":{"type":"integer"}}}`,
					Run:         func(context.Context, json.RawMessage) (string, error) { return "ok", nil },
				}
				baseMsgs := []Message{{Role: "user", Content: "hi"}}
				meter := NewMeter(Budget{})
				c := NewClient(Config{Protocol: proto, BaseURL: srv.URL, Model: "m"}, meter)

				noToolsEst, err := c.EstimateRequest(Request{Messages: baseMsgs})
				if err != nil {
					t.Fatal(err)
				}
				withToolsEst, err := c.EstimateRequest(Request{Messages: baseMsgs, Tools: []ToolSpec{bigTool.spec()}})
				if err != nil {
					t.Fatal(err)
				}
				if withToolsEst <= noToolsEst+50 {
					t.Fatalf("tool schema did not increase request estimate: without=%d with=%d", noToolsEst, withToolsEst)
				}
				// Pick budget strictly between no-tools and with-tools sizes.
				budget := noToolsEst + 10
				_, err = c.Run(context.Background(), baseMsgs, []Tool{bigTool}, LoopOptions{ContextTokens: budget})
				if !errors.Is(err, ErrContextBudget) {
					t.Fatalf("Run err = %v, want ErrContextBudget when tool schema exceeds budget %d (est=%d)", err, budget, withToolsEst)
				}
				if hits.Load() != 0 {
					t.Fatalf("server received %d requests, want 0", hits.Load())
				}
				if st := meter.Stats(); st.Requests != 0 || st.Failed != 0 {
					t.Fatalf("meter = %+v, want 0 requests and 0 failed", st)
				}
			})
		}
	})

	t.Run("reasoning_content counts toward Chat admission budget", func(t *testing.T) {
		var hits atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, completion("ok", "", ""))
		}))
		defer srv.Close()

		c := NewClient(Config{Protocol: ProtocolOpenAIChat, BaseURL: srv.URL, Model: "deepseek-reasoner"}, NewMeter(Budget{}))
		msgs := []Message{
			{Role: "user", Content: "q"},
			{Role: "assistant", Content: "a", ReasoningContent: strings.Repeat("chain-of-thought ", 60)},
			{Role: "user", Content: "follow-up"},
		}
		_, err := c.Complete(context.Background(), Request{Messages: msgs, ContextTokens: 120})
		if !errors.Is(err, ErrContextBudget) {
			t.Fatalf("Complete with large ReasoningContent err = %v, want ErrContextBudget", err)
		}
		if hits.Load() != 0 {
			t.Fatalf("server received %d requests, want 0", hits.Load())
		}
	})

	t.Run("over-budget final no-tool request is rejected before dispatch with clean meter and transcript", func(t *testing.T) {
		for _, proto := range protocols {
			t.Run(proto, func(t *testing.T) {
				var hits atomic.Int32
				var maxObservedEst atomic.Int64
				var budget int

				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					body, _ := io.ReadAll(r.Body)
					est := int64(EstimateRequestTokens(body))
					if est > maxObservedEst.Load() {
						maxObservedEst.Store(est)
					}
					n := hits.Add(1)
					w.Header().Set("Content-Type", "application/json")
					if n == 1 {
						io.WriteString(w, responseJSON(proto, "", [][3]string{{"c1", "echo", `{}`}}))
						return
					}
					// Any second request would be an illegal over-budget final request.
					io.WriteString(w, responseJSON(proto, "should-never-be-requested", nil))
				}))
				defer srv.Close()

				// Tiny tool schema so removing tools on final step saves fewer tokens
				// than adding the tool call + tool output + final-answer user prompt.
				tool := Tool{
					Name:       "echo",
					Parameters: `{}`,
					Run:        func(context.Context, json.RawMessage) (string, error) { return "short-output", nil },
				}
				initMsgs := []Message{{Role: "user", Content: "start"}}
				meter := NewMeter(Budget{MaxTokens: 2000})
				probe := NewClient(Config{Protocol: proto, BaseURL: srv.URL, Model: "m"}, meter)
				initEst, err := probe.EstimateRequest(Request{Messages: initMsgs, Tools: []ToolSpec{tool.spec()}})
				if err != nil {
					t.Fatal(err)
				}
				// Allow step 0 (initEst) with tight slack, but NOT step 0 + tool call + output + final nudge.
				budget = initEst + 12

				c := NewClient(Config{Protocol: proto, BaseURL: srv.URL, Model: "m", ContextTokens: budget}, meter)
				res, err := c.Run(context.Background(), initMsgs, []Tool{tool}, LoopOptions{MaxSteps: 1, ContextTokens: budget})
				if !errors.Is(err, ErrContextBudget) {
					t.Fatalf("Run err = %v, want ErrContextBudget on over-budget final request (initEst=%d budget=%d)", err, initEst, budget)
				}
				if hits.Load() != 1 {
					t.Fatalf("server received %d requests, want 1 (final over-budget request must not be sent)", hits.Load())
				}
				if int(maxObservedEst.Load()) > budget {
					t.Fatalf("server observed request with estimate %d > budget %d", maxObservedEst.Load(), budget)
				}
				st := meter.Stats()
				if st.Requests != 1 || st.Failed != 0 {
					t.Fatalf("meter = %+v, want Requests=1 Failed=0", st)
				}
				// Verify no reservation leaked: the entire remaining MaxTokens budget must be usable.
				rem := 2000 - st.Total()
				if err := meter.Begin(rem, 0); err != nil {
					t.Fatalf("meter reservation leaked after rejected final request (remaining=%d): %v", rem, err)
				}
				meter.Fail(rem, 0)
				// Verify unsent final user nudge was not left dangling in transcript.
				for _, m := range res.Messages {
					if strings.Contains(m.Content, "You have used all tool calls") {
						t.Fatalf("unsent final-answer nudge left in transcript: %+v", res.Messages)
					}
				}
			})
		}
	})

	t.Run("compaction admits when freeing history suffices and rejects when still over budget", func(t *testing.T) {
		for _, proto := range protocols {
			t.Run(proto, func(t *testing.T) {
				var budget int
				var hits atomic.Int32
				var observedEsts []int

				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					body, _ := io.ReadAll(r.Body)
					est := EstimateRequestTokens(body)
					observedEsts = append(observedEsts, est)
					if est > budget {
						http.Error(w, fmt.Sprintf("over budget: %d > %d", est, budget), 400)
						return
					}
					n := hits.Add(1)
					w.Header().Set("Content-Type", "application/json")
					switch n {
					case 1:
						io.WriteString(w, responseJSON(proto, "", [][3]string{{"c1", "fetch", `{"k":"old"}`}}))
					case 2:
						io.WriteString(w, responseJSON(proto, "", [][3]string{{"c2", "fetch", `{"k":"new"}`}}))
					default:
						io.WriteString(w, responseJSON(proto, "done", nil))
					}
				}))
				defer srv.Close()

				bigHist := strings.Repeat("historical-line-content ", 25) // ~600 bytes (> len(elided))
				tool := Tool{
					Name:       "fetch",
					Parameters: `{"type":"object"}`,
					Run: func(_ context.Context, raw json.RawMessage) (string, error) {
						var a struct{ K string }
						_ = json.Unmarshal(raw, &a)
						if a.K == "old" {
							return bigHist, nil
						}
						return "fresh-small-result", nil
					},
				}

				budget = 340
				c := NewClient(Config{Protocol: proto, BaseURL: srv.URL, Model: "m", ContextTokens: budget}, NewMeter(Budget{}))
				res, err := c.Run(context.Background(), []Message{{Role: "user", Content: "summarize"}}, []Tool{tool}, LoopOptions{ContextTokens: budget})
				if err != nil {
					t.Fatalf("Run with compaction failed: %v (observed=%v)", err, observedEsts)
				}
				if res.Final != "done" {
					t.Fatalf("Final = %q, want done", res.Final)
				}
				if res.EpochResets < 1 || strings.Contains(toolText(res.Messages), bigHist) {
					t.Fatalf("expected epoch reset to evict historical output (resets=%d):\n%s", res.EpochResets, toolText(res.Messages))
				}
				for i, est := range observedEsts {
					if est > budget {
						t.Errorf("request %d estimate %d exceeded budget %d", i+1, est, budget)
					}
				}

				// Now send a continuation with a huge un-elidable user message:
				// compaction cannot bring it under budget, so 0 additional requests are sent.
				before := hits.Load()
				msgs := append(res.Messages, Message{Role: "user", Content: strings.Repeat("unelidable-repair-text ", 90)})
				_, err = c.Run(context.Background(), msgs, []Tool{tool}, LoopOptions{ContextTokens: budget})
				if !errors.Is(err, ErrContextBudget) {
					t.Fatalf("post-compaction over-budget err = %v, want ErrContextBudget", err)
				}
				if hits.Load() != before {
					t.Fatalf("server received %d extra requests when post-compaction still exceeded budget, want 0", hits.Load()-before)
				}
			})
		}
	})

	t.Run("retry stays under unified admission and accurate meter accounting", func(t *testing.T) {
		for _, proto := range protocols {
			t.Run(proto, func(t *testing.T) {
				var hits atomic.Int32
				const budget = 200
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					body, _ := io.ReadAll(r.Body)
					if est := EstimateRequestTokens(body); est > budget {
						http.Error(w, "over budget", 400)
						return
					}
					n := hits.Add(1)
					if n == 1 {
						w.WriteHeader(http.StatusTooManyRequests)
						io.WriteString(w, "rate limited")
						return
					}
					w.Header().Set("Content-Type", "application/json")
					io.WriteString(w, responseJSON(proto, "recovered", nil))
				}))
				defer srv.Close()

				meter := NewMeter(Budget{MaxRequests: 3, MaxTokens: 500})
				c := NewClient(Config{
					Protocol:      proto,
					BaseURL:       srv.URL,
					Model:         "m",
					ContextTokens: budget,
					MaxAttempts:   3,
				}, meter)
				c.sleep = func(context.Context, time.Duration) error { return nil }

				resp, err := c.Complete(context.Background(), Request{Messages: []Message{{Role: "user", Content: "hi"}}})
				if err != nil {
					t.Fatalf("retry Complete failed: %v", err)
				}
				if resp.Message.Content != "recovered" {
					t.Fatalf("content = %q, want recovered", resp.Message.Content)
				}
				if hits.Load() != 2 {
					t.Fatalf("hits = %d, want 2", hits.Load())
				}
				wantTotal := 30
				if proto == ProtocolOpenAIChat {
					wantTotal = 120 // completion() helper reports prompt_tokens=100, completion_tokens=20
				}
				st := meter.Stats()
				if st.Requests != 2 || st.Failed != 1 || st.Total() != wantTotal {
					t.Fatalf("meter = %+v, want Requests=2 Failed=1 Total=%d", st, wantTotal)
				}
			})
		}
	})

	t.Run("JSON-escaped multi-tool batch shrinks to exact wire budget preserving UTF-8 and dedup safety", func(t *testing.T) {
		const budget = 320
		var hits atomic.Int32
		var escapedRuns int
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			if est := EstimateRequestTokens(body); est > budget {
				http.Error(w, fmt.Sprintf("wire request %d > budget %d", est, budget), 400)
				return
			}
			n := hits.Add(1)
			w.Header().Set("Content-Type", "application/json")
			switch n {
			case 1:
				io.WriteString(w, responseJSON(ProtocolOpenAIChat, "", [][3]string{
					{"c1", "read", `{"k":"q1"}`},
					{"c2", "read", `{"k":"q2"}`},
				}))
			case 2:
				// Re-call q1: since q1 was shrunk to fit JSON wire budget, it must re-run (not deduplicate).
				io.WriteString(w, responseJSON(ProtocolOpenAIChat, "", [][3]string{
					{"c3", "read", `{"k":"q1"}`},
				}))
			default:
				io.WriteString(w, responseJSON(ProtocolOpenAIChat, "ok", nil))
			}
		}))
		defer srv.Close()

		// Every quote and newline doubles in JSON wire bytes.
		heavyEscaped := strings.Repeat("中\"\n", 300)
		tool := Tool{
			Name:       "read",
			Parameters: `{"type":"object"}`,
			Versioned: func(_ context.Context, _ json.RawMessage, previous string) (string, string, error) {
				if previous == "v1" {
					return "duplicate-should-not-happen", "v1", nil
				}
				escapedRuns++
				return heavyEscaped, "v1", nil
			},
		}
		c := NewClient(Config{Protocol: ProtocolOpenAIChat, BaseURL: srv.URL, Model: "m", ContextTokens: budget}, NewMeter(Budget{}))
		res, err := c.Run(context.Background(), []Message{{Role: "user", Content: "u"}}, []Tool{tool}, LoopOptions{ContextTokens: budget, MaxToolOutput: 24000})
		if err != nil {
			t.Fatalf("Run failed: %v", err)
		}
		if escapedRuns != 3 {
			t.Fatalf("escapedRuns = %d, want 3 (wire-shrunk result must not be deduplicated)", escapedRuns)
		}
		for _, m := range res.Messages {
			if m.Role == "tool" && !utf8.ValidString(m.Content) {
				t.Fatalf("invalid UTF-8 after wire shrink: %q", m.Content)
			}
		}
	})
}
