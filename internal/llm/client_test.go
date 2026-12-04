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
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"
)

// strictServer validates requests like a strict OpenAI-compatible server and
// answers with reply(n, request) for the n-th request (1-based).
func strictServer(t *testing.T, reply func(n int, req map[string]any) (int, string)) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := int(count.Add(1))
		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, "bad json", 400)
			return
		}
		if msg := validateWire(req); msg != "" {
			t.Errorf("request %d violates the chat completions format: %s", n, msg)
			http.Error(w, msg, 400)
			return
		}
		status, out := reply(n, req)
		w.WriteHeader(status)
		io.WriteString(w, out)
	}))
	t.Cleanup(srv.Close)
	return srv, &count
}

// validateWire checks the rules strict servers enforce on tool calling.
func validateWire(req map[string]any) string {
	msgs, _ := req["messages"].([]any)
	pending := map[string]bool{}
	for i, raw := range msgs {
		m := raw.(map[string]any)
		role, _ := m["role"].(string)
		switch role {
		case "assistant":
			if len(pending) > 0 {
				return fmt.Sprintf("message %d: assistant before all tool results arrived", i)
			}
			if calls, ok := m["tool_calls"].([]any); ok && len(calls) > 0 {
				if c, present := m["content"]; !present || c != nil {
					return fmt.Sprintf("message %d: tool-calling assistant message must have content null", i)
				}
				for _, c := range calls {
					cm := c.(map[string]any)
					if cm["type"] != "function" || cm["id"] == "" {
						return fmt.Sprintf("message %d: malformed tool call", i)
					}
					fn := cm["function"].(map[string]any)
					if _, ok := fn["arguments"].(string); !ok {
						return fmt.Sprintf("message %d: arguments must be a string", i)
					}
					pending[cm["id"].(string)] = true
				}
			}
		case "tool":
			id, _ := m["tool_call_id"].(string)
			if !pending[id] {
				return fmt.Sprintf("message %d: tool result for unknown call %q", i, id)
			}
			delete(pending, id)
		case "system", "user":
			if _, ok := m["content"].(string); !ok {
				return fmt.Sprintf("message %d: content must be a string", i)
			}
		default:
			return fmt.Sprintf("message %d: unknown role %q", i, role)
		}
	}
	if len(pending) > 0 {
		return "request ends with unanswered tool calls"
	}
	return ""
}

func completion(content string, toolCalls string, usage string) string {
	msg := fmt.Sprintf(`{"role":"assistant","content":%q}`, content)
	if toolCalls != "" {
		msg = `{"role":"assistant","content":null,"tool_calls":` + toolCalls + `}`
	}
	if usage == "" {
		usage = `{"prompt_tokens":100,"completion_tokens":20,"total_tokens":120}`
	}
	return `{"choices":[{"message":` + msg + `,"finish_reason":"stop"}],"usage":` + usage + `}`
}

func newTestClient(url string, m *Meter) *Client {
	c := NewClient(Config{BaseURL: url, Model: "test", MaxAttempts: 3}, m)
	c.sleep = func(ctx context.Context, d time.Duration) error { return ctx.Err() }
	return c
}

func TestToolLoopWireFormatAndAccounting(t *testing.T) {
	srv, count := strictServer(t, func(n int, req map[string]any) (int, string) {
		if n == 1 {
			if _, ok := req["tools"]; !ok {
				t.Error("first request should offer tools")
			}
			return 200, completion("", `[{"id":"c1","type":"function","function":{"name":"echo","arguments":"{\"text\":\"hi\"}"}},{"id":"c2","type":"function","function":{"name":"nope","arguments":"{}"}}]`, "")
		}
		return 200, completion("done", "", "")
	})
	m := NewMeter(Budget{})
	c := newTestClient(srv.URL, m)
	var got string
	tools := []Tool{{Name: "echo", Parameters: `{"type":"object"}`, Run: func(ctx context.Context, a json.RawMessage) (string, error) {
		var v struct{ Text string }
		json.Unmarshal(a, &v)
		got = v.Text
		return "echo:" + v.Text, nil
	}}}
	res, err := c.Run(context.Background(), []Message{{Role: "system", Content: "s"}, {Role: "user", Content: "u"}}, tools, LoopOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Final != "done" || got != "hi" {
		t.Fatalf("final %q, tool got %q", res.Final, got)
	}
	st := m.Stats()
	if int(count.Load()) != st.Requests || st.Requests != 2 {
		t.Fatalf("server saw %d requests, meter %d", count.Load(), st.Requests)
	}
	if st.ToolCalls != 2 || st.PromptTokens != 200 || st.CompletionTokens != 40 {
		t.Fatalf("stats %+v", st)
	}
	last := res.Messages[len(res.Messages)-2]
	if last.Role != "tool" || !strings.Contains(last.Content, "unknown tool") {
		t.Fatalf("unknown tool result: %+v", last)
	}
}

func TestRetrySemantics(t *testing.T) {
	cases := []struct {
		name      string
		responses []int
		wantErr   bool
		wantReqs  int
	}{
		{"429 then success", []int{429, 200}, false, 2},
		{"500 exhausts attempts", []int{500, 500, 500}, true, 3},
		{"400 is permanent", []int{400}, true, 1},
		{"invalid body is permanent", []int{-1}, true, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, count := strictServer(t, func(n int, req map[string]any) (int, string) {
				code := tc.responses[min(n, len(tc.responses))-1]
				switch code {
				case 200:
					return 200, completion("ok", "", "")
				case -1:
					return 200, "<html>gateway</html>"
				}
				return code, `{"error":{"message":"x"}}`
			})
			m := NewMeter(Budget{})
			_, err := newTestClient(srv.URL, m).Complete(context.Background(), Request{Messages: []Message{{Role: "user", Content: "q"}}})
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v", err)
			}
			if int(count.Load()) != tc.wantReqs || m.Stats().Requests != tc.wantReqs {
				t.Fatalf("requests: server %d, meter %d, want %d", count.Load(), m.Stats().Requests, tc.wantReqs)
			}
			if m.Stats().Failed != tc.wantReqs-boolInt(!tc.wantErr) {
				t.Fatalf("failed = %d", m.Stats().Failed)
			}
		})
	}
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestRetryAfterIsHonoured(t *testing.T) {
	var waited []time.Duration
	srv, _ := strictServer(t, func(n int, req map[string]any) (int, string) {
		if n == 1 {
			return 429, "slow down"
		}
		return 200, completion("ok", "", "")
	})
	// Retry-After is set by a wrapping handler.
	wrapped := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "7")
		resp, err := http.Post(srv.URL+"/chat/completions", "application/json", r.Body)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	}))
	defer wrapped.Close()
	c := NewClient(Config{BaseURL: wrapped.URL, Model: "m"}, NewMeter(Budget{}))
	c.sleep = func(ctx context.Context, d time.Duration) error { waited = append(waited, d); return nil }
	if _, err := c.Complete(context.Background(), Request{Messages: []Message{{Role: "user", Content: "q"}}}); err != nil {
		t.Fatal(err)
	}
	if len(waited) != 1 || waited[0] != 7*time.Second {
		t.Fatalf("waited %v, want [7s]", waited)
	}
}

func TestBudgetStopsBeforeSending(t *testing.T) {
	srv, count := strictServer(t, func(n int, req map[string]any) (int, string) { return 200, completion("ok", "", "") })
	m := NewMeter(Budget{MaxRequests: 1})
	c := newTestClient(srv.URL, m)
	req := Request{Messages: []Message{{Role: "user", Content: "q"}}}
	if _, err := c.Complete(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Complete(context.Background(), req); !errors.Is(err, ErrBudget) {
		t.Fatalf("err = %v, want ErrBudget", err)
	}
	if count.Load() != 1 {
		t.Fatalf("server saw %d requests", count.Load())
	}

	// Token budget: a request whose estimated prompt would cross the limit
	// is not sent.
	m2 := NewMeter(Budget{MaxTokens: 50})
	c2 := newTestClient(srv.URL, m2)
	big := Request{Messages: []Message{{Role: "user", Content: strings.Repeat("x", 4000)}}}
	if _, err := c2.Complete(context.Background(), big); !errors.Is(err, ErrBudget) {
		t.Fatalf("err = %v, want ErrBudget", err)
	}
	if count.Load() != 1 {
		t.Fatalf("token budget sent a request")
	}
}

func TestMissingUsageIsEstimated(t *testing.T) {
	srv, _ := strictServer(t, func(n int, req map[string]any) (int, string) {
		return 200, `{"choices":[{"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}]}`
	})
	m := NewMeter(Budget{})
	if _, err := newTestClient(srv.URL, m).Complete(context.Background(), Request{Messages: []Message{{Role: "user", Content: "hello"}}}); err != nil {
		t.Fatal(err)
	}
	if st := m.Stats(); !st.Estimated || st.PromptTokens == 0 {
		t.Fatalf("stats %+v", st)
	}
}

func TestLoopStepLimitForcesAnswerWithoutTools(t *testing.T) {
	srv, _ := strictServer(t, func(n int, req map[string]any) (int, string) {
		if req["tool_choice"] != "none" {
			if _, ok := req["tools"]; ok {
				return 200, completion("", fmt.Sprintf(`[{"id":"c%d","type":"function","function":{"name":"echo","arguments":"{}"}}]`, n), "")
			}
		}
		return 200, completion("final", "", "")
	})
	m := NewMeter(Budget{})
	tools := []Tool{{Name: "echo", Parameters: `{"type":"object"}`, Run: func(context.Context, json.RawMessage) (string, error) { return "x", nil }}}
	res, err := newTestClient(srv.URL, m).Run(context.Background(), []Message{{Role: "user", Content: "u"}}, tools, LoopOptions{MaxSteps: 3})
	if err != nil {
		t.Fatal(err)
	}
	if res.Final != "final" || res.Steps != 4 || m.Stats().Requests != 4 {
		t.Fatalf("final %q steps %d requests %d", res.Final, res.Steps, m.Stats().Requests)
	}
}

func TestTruncatedAnswerIsRejected(t *testing.T) {
	srv, _ := strictServer(t, func(n int, req map[string]any) (int, string) {
		return 200, strings.Replace(completion("## Overview\nThe store wri", "", ""), `"stop"`, `"length"`, 1)
	})
	_, err := newTestClient(srv.URL, NewMeter(Budget{})).Run(context.Background(), []Message{{Role: "user", Content: "u"}}, nil, LoopOptions{})
	if !errors.Is(err, ErrNoAnswer) || !strings.Contains(err.Error(), "output limit") {
		t.Fatalf("truncated answer: err %v", err)
	}
}

func TestCompactionKeepsTranscriptBounded(t *testing.T) {
	var sizes []int
	srv, _ := strictServer(t, func(n int, req map[string]any) (int, string) {
		b, _ := json.Marshal(req["messages"])
		sizes = append(sizes, len(b))
		if n <= 8 {
			return 200, completion("", fmt.Sprintf(`[{"id":"c%d","type":"function","function":{"name":"big","arguments":"{}"}}]`, n), "")
		}
		return 200, completion("final", "", "")
	})
	tools := []Tool{{Name: "big", Parameters: `{"type":"object"}`, Run: func(context.Context, json.RawMessage) (string, error) {
		return strings.Repeat("y", 20000), nil
	}}}
	_, err := newTestClient(srv.URL, NewMeter(Budget{})).Run(context.Background(), []Message{{Role: "user", Content: "u"}}, tools, LoopOptions{ContextTokens: 20000})
	if err != nil {
		t.Fatal(err)
	}
	// 60% of 20k tokens is about 48 KB; one fresh 20 KB result may be added
	// on top before the next compaction.
	for i, s := range sizes {
		if s > 80000 {
			t.Fatalf("request %d carried %d bytes of messages", i+1, s)
		}
	}
}

// The token budget reserves the prompt and the request's whole completion
// allowance, so a request whose prompt fits but whose completion could cross
// the limit is not sent.
func TestTokenBudgetReservesCompletion(t *testing.T) {
	srv, count := strictServer(t, func(n int, req map[string]any) (int, string) { return 200, completion("ok", "", "") })
	m := NewMeter(Budget{MaxTokens: 1000})
	c := NewClient(Config{BaseURL: srv.URL, Model: "m", MaxOutputTokens: 5000}, m)
	req := Request{Messages: []Message{{Role: "user", Content: "q"}}}
	if _, err := c.Complete(context.Background(), req); !errors.Is(err, ErrBudget) {
		t.Fatalf("err = %v, want ErrBudget", err)
	}
	if count.Load() != 0 || m.Stats().Requests != 0 || m.Stats().Total() != 0 {
		t.Fatalf("server saw %d, stats %+v: a request that could exceed the cap was sent", count.Load(), m.Stats())
	}
}

// Concurrent requests cannot together reserve more than the remaining budget.
func TestMeterReservationsDoNotOverrun(t *testing.T) {
	m := NewMeter(Budget{MaxTokens: 3000})
	var wg sync.WaitGroup
	var allowed atomic.Int32
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if m.Begin(0, 1000) == nil {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()
	if got := allowed.Load(); got != 3 {
		t.Fatalf("reserved %d of 8 requests, want 3 (3000/1000)", got)
	}
	// A response reporting both counts as zero releases exactly one reservation.
	m.End(Usage{presence: usageComplete}, 0, 1000)
	if err := m.Begin(0, 1000); err != nil {
		t.Fatalf("after a release: %v", err)
	}
	if err := m.Begin(0, 1000); !errors.Is(err, ErrBudget) {
		t.Fatalf("second begin after release = %v, want ErrBudget", err)
	}
}

// A redirect must not be followed: the next host would receive the prompt and
// the custom header credentials.
func TestRedirectRefused(t *testing.T) {
	var reached atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached.Add(1)
		io.WriteString(w, completion("ok", "", ""))
	}))
	defer target.Close()
	redirecting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", target.URL+"/chat/completions")
		w.WriteHeader(http.StatusTemporaryRedirect)
	}))
	defer redirecting.Close()
	m := NewMeter(Budget{})
	c := NewClient(Config{BaseURL: redirecting.URL, Model: "m", Headers: map[string]string{"api-key": "secret"}}, m)
	_, err := c.Complete(context.Background(), Request{Messages: []Message{{Role: "user", Content: "q"}}})
	var se *StatusError
	if !errors.As(err, &se) || se.Status != http.StatusTemporaryRedirect {
		t.Fatalf("err = %v, want a non-2xx StatusError for the redirect", err)
	}
	if reached.Load() != 0 {
		t.Fatal("the redirect was followed to the next host")
	}
	if m.Stats().Requests != 1 {
		t.Fatalf("requests = %d, a redirect must not be retried", m.Stats().Requests)
	}
}

// repeatOnlyWhileVisible drives three calls: "a", "b", then "a" again. The
// result of the first "a" is either still visible (no compaction) or elided
// (tiny transcript budget), and the tool's Run count shows whether the repeat
// was replaced by its Repeat reminder.
func repeatOnlyWhileVisible(t *testing.T, contextTokens int) (int, []Message) {
	t.Helper()
	runs := 0
	contentA := "content-a-" + strings.Repeat("x", 320)
	srv, _ := strictServer(t, func(n int, req map[string]any) (int, string) {
		if n >= 4 {
			return 200, completion("final", "", "")
		}
		v := "a"
		if n == 2 {
			v = "b"
		}
		args, _ := json.Marshal(map[string]string{"v": v})
		return 200, completion("", fmt.Sprintf(`[{"id":"call_%d","type":"function","function":{"name":"echo","arguments":%q}}]`, n, args), "")
	})
	tool := Tool{
		Name:       "echo",
		Parameters: `{"type":"object"}`,
		Versioned:  testVersioned(&runs, contentA),
	}
	res, err := newTestClient(srv.URL, NewMeter(Budget{})).Run(context.Background(), []Message{{Role: "user", Content: "u"}}, []Tool{tool}, LoopOptions{ContextTokens: contextTokens})
	if err != nil {
		t.Fatal(err)
	}
	return runs, res.Messages
}

func testVersioned(runs *int, content string) func(context.Context, json.RawMessage, string) (string, string, error) {
	return func(_ context.Context, _ json.RawMessage, previous string) (string, string, error) {
		if previous == "v1" {
			return "duplicate", "v1", nil
		}
		*runs++
		return content, "v1", nil
	}
}

func toolText(msgs []Message) string {
	var b strings.Builder
	for _, m := range msgs {
		if m.Role == "tool" {
			b.WriteString(m.Content)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func TestRepeatUsedWhileResultVisible(t *testing.T) {
	runs, msgs := repeatOnlyWhileVisible(t, 0)
	if runs != 2 {
		t.Fatalf("tool ran %d times, want 2: a visible duplicate must use Repeat", runs)
	}
	if got := toolText(msgs); !strings.Contains(got, "duplicate") || !strings.Contains(got, "content-a") {
		t.Fatalf("transcript lacks the reminder or the visible original:\n%s", got)
	}
}

func allMsgText(msgs []Message) string {
	var b strings.Builder
	for _, m := range msgs {
		b.WriteString(m.Content)
		b.WriteByte('\n')
	}
	return b.String()
}

func TestRepeatSkippedAfterCompaction(t *testing.T) {
	runs, msgs := repeatOnlyWhileVisible(t, 320)
	if runs != 3 {
		t.Fatalf("tool ran %d times, want 3: an evicted result must be re-fetched", runs)
	}
	if got := toolText(msgs); strings.Contains(got, "duplicate") {
		t.Fatalf("a reminder was served after epoch reset evicted the original:\n%s", got)
	}
	if got := allMsgText(msgs); !strings.Contains(got, epochNoticePrefix) {
		t.Fatalf("test did not actually trigger context epoch reset:\n%s", got)
	}
}

// Two identical calls in one assistant turn are not "previously visible": the
// model has not received either result yet, so both must run.
func TestSameTurnDuplicateCallsRunBoth(t *testing.T) {
	runs := 0
	srv, _ := strictServer(t, func(n int, req map[string]any) (int, string) {
		if n >= 2 {
			return 200, completion("final", "", "")
		}
		two := `[{"id":"c1","type":"function","function":{"name":"echo","arguments":"{\"v\":\"a\"}"}},` +
			`{"id":"c2","type":"function","function":{"name":"echo","arguments":"{\"v\":\"a\"}"}}]`
		return 200, completion("", two, "")
	})
	tool := Tool{
		Name:       "echo",
		Parameters: `{"type":"object"}`,
		Versioned:  testVersioned(&runs, "content-a"),
	}
	res, err := newTestClient(srv.URL, NewMeter(Budget{})).Run(context.Background(), []Message{{Role: "user", Content: "u"}}, []Tool{tool}, LoopOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if runs != 2 {
		t.Fatalf("tool ran %d times, want 2: same-turn duplicates must not suppress", runs)
	}
	if got := toolText(res.Messages); strings.Contains(got, "duplicate") {
		t.Fatalf("a same-turn duplicate was replaced by a reminder:\n%s", got)
	}
}

// A repeat reminder is not output: once compaction elides the real result it
// refers to, a later identical call must run again even though the reminder
// itself is still visible.
func TestRepeatNoticeDoesNotReplaceRealResult(t *testing.T) {
	runs := 0
	srv, _ := strictServer(t, func(n int, req map[string]any) (int, string) {
		if n >= 6 {
			return 200, completion("final", "", "")
		}
		v := "a"
		switch n {
		case 2:
			v = "b"
		case 3, 4, 5:
			v = "a"
		}
		args, _ := json.Marshal(map[string]string{"v": v})
		return 200, completion("", fmt.Sprintf(`[{"id":"call_%d","type":"function","function":{"name":"echo","arguments":%q}}]`, n, args), "")
	})
	contentA := "content-a-" + strings.Repeat("x", 320)
	tool := Tool{
		Name:       "echo",
		Parameters: `{"type":"object"}`,
		Versioned:  testVersioned(&runs, contentA),
	}
	res, err := newTestClient(srv.URL, NewMeter(Budget{})).Run(context.Background(), []Message{{Role: "user", Content: "u"}}, []Tool{tool}, LoopOptions{ContextTokens: 420, EpochTriggerTokens: 250})
	if err != nil {
		t.Fatal(err)
	}
	// a(1) b(2) a(3) are real runs; the 4th read is a reminder; at the 5th
	// call the real result is elided while the reminder is visible.
	if runs != 4 {
		t.Fatalf("tool ran %d times, want 4: a visible reminder must not stand in for an elided result", runs)
	}
	if got := toolText(res.Messages); !strings.Contains(got, "content-a") {
		t.Fatalf("no real content was fetched after the reminder's target was elided:\n%s", got)
	}
}

// A prior result cut by MaxToolOutput is not a complete answer: an identical
// call re-runs instead of serving a reminder.
func TestTruncatedResultIsNotDeduplicated(t *testing.T) {
	runs := 0
	srv, _ := strictServer(t, func(n int, req map[string]any) (int, string) {
		if n >= 4 {
			return 200, completion("final", "", "")
		}
		v := "a"
		if n == 2 {
			v = "b"
		}
		if n == 3 {
			v = "a"
		}
		args, _ := json.Marshal(map[string]string{"v": v})
		return 200, completion("", fmt.Sprintf(`[{"id":"call_%d","type":"function","function":{"name":"echo","arguments":%q}}]`, n, args), "")
	})
	tool := Tool{
		Name:       "echo",
		Parameters: `{"type":"object"}`,
		Versioned:  testVersioned(&runs, strings.Repeat("z", 30000)),
	}
	res, err := newTestClient(srv.URL, NewMeter(Budget{})).Run(context.Background(), []Message{{Role: "user", Content: "u"}}, []Tool{tool}, LoopOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if runs != 3 {
		t.Fatalf("tool ran %d times, want 3: a truncated result must not suppress the retry", runs)
	}
	if got := toolText(res.Messages); strings.Contains(got, "duplicate") {
		t.Fatalf("a truncated result was treated as fully visible:\n%.80s", got)
	}
}

// Deduplication follows the transcript, not a tool's internal history: a
// repair continuation that still shows the result may be reminded, while a
// new session with a fresh transcript must run the call again.
func TestRepeatAcrossContinuationAndFreshSession(t *testing.T) {
	runs := 0
	srv, _ := strictServer(t, func(n int, req map[string]any) (int, string) {
		switch n {
		case 3, 5, 7:
			return 200, completion("final", "", "")
		}
		v := "a"
		if n == 2 {
			v = "b"
		}
		args, _ := json.Marshal(map[string]string{"v": v})
		return 200, completion("", fmt.Sprintf(`[{"id":"call_%d","type":"function","function":{"name":"echo","arguments":%q}}]`, n, args), "")
	})
	tool := Tool{
		Name:       "echo",
		Parameters: `{"type":"object"}`,
		Versioned:  testVersioned(&runs, "content-a"),
	}
	first, err := newTestClient(srv.URL, NewMeter(Budget{})).Run(context.Background(), []Message{{Role: "user", Content: "u"}}, []Tool{tool}, LoopOptions{})
	if err != nil {
		t.Fatal(err)
	}
	// Continuation (repair) reuses the returned transcript: the first "a" is
	// still visible, so the duplicate is reminded without running.
	second, err := newTestClient(srv.URL, NewMeter(Budget{})).Run(context.Background(), first.Messages, []Tool{tool}, LoopOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if runs != 2 {
		t.Fatalf("tool ran %d times after continuation, want 2", runs)
	}
	if got := toolText(second.Messages); !strings.Contains(got, "duplicate") {
		t.Fatalf("continuation did not deduplicate a visible read:\n%s", got)
	}
	// A new session starts with a fresh transcript: no earlier call exists to
	// refer to, so the same call runs again.
	third, err := newTestClient(srv.URL, NewMeter(Budget{})).Run(context.Background(), []Message{{Role: "user", Content: "u"}}, []Tool{tool}, LoopOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if runs != 3 {
		t.Fatalf("tool ran %d times after a fresh session, want 3", runs)
	}
	if got := toolText(third.Messages); strings.Contains(got, "duplicate") {
		t.Fatalf("a fresh session suppressed its first call:\n%s", got)
	}
}

// NEW-05.2 regression: when an assistant turn issues multiple parallel tool
// calls, compaction may elide historical tool results from earlier turns, but
// must never elide any tool result belonging to the latest batch before the
// model sees it (verified for both Chat Completions and Responses API).
func TestCompactProtectsEntireLatestToolBatch(t *testing.T) {
	t.Run("chat_completions", func(t *testing.T) {
		var req3Msgs []map[string]any
		srv, _ := strictServer(t, func(n int, req map[string]any) (int, string) {
			switch n {
			case 1:
				return 200, completion("", `[{"id":"c1","type":"function","function":{"name":"echo","arguments":"{\"v\":\"hist\"}"}}]`, "")
			case 2:
				batch := `[` +
					`{"id":"c2","type":"function","function":{"name":"echo","arguments":"{\"v\":\"b1\"}"}},` +
					`{"id":"c3","type":"function","function":{"name":"echo","arguments":"{\"v\":\"b2\"}"}},` +
					`{"id":"c4","type":"function","function":{"name":"echo","arguments":"{\"v\":\"b3\"}"}}]`
				return 200, completion("", batch, "")
			default:
				if raw, ok := req["messages"].([]any); ok {
					for _, item := range raw {
						if m, ok := item.(map[string]any); ok {
							req3Msgs = append(req3Msgs, m)
						}
					}
				}
				return 200, completion("final", "", "")
			}
		})
		tool := Tool{
			Name:       "echo",
			Parameters: `{"type":"object"}`,
			Run: func(_ context.Context, raw json.RawMessage) (string, error) {
				var a struct{ V string }
				_ = json.Unmarshal(raw, &a)
				if a.V == "hist" {
					return "payload-hist-" + strings.Repeat("h", 320), nil
				}
				return "payload-" + a.V, nil
			},
		}
		_, err := newTestClient(srv.URL, NewMeter(Budget{})).Run(
			context.Background(),
			[]Message{{Role: "user", Content: "u"}},
			[]Tool{tool},
			LoopOptions{ContextTokens: 320, EpochTriggerTokens: 200},
		)
		if err != nil {
			t.Fatal(err)
		}
		byCallID := map[string]string{}
		for _, m := range req3Msgs {
			if m["role"] == "tool" {
				id, _ := m["tool_call_id"].(string)
				content, _ := m["content"].(string)
				byCallID[id] = content
			}
		}
		if _, stillPresent := byCallID["c1"]; stillPresent {
			t.Errorf("historical tool c1 still present after epoch reset: %q", byCallID["c1"])
		}
		for id, want := range map[string]string{"c2": "payload-b1", "c3": "payload-b2", "c4": "payload-b3"} {
			if byCallID[id] != want {
				t.Errorf("latest-batch tool %s = %q, want %q (must not be elided before model sees it)", id, byCallID[id], want)
			}
		}
	})

	t.Run("responses_api", func(t *testing.T) {
		var req3Input []map[string]any
		var count atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := int(count.Add(1))
			body, _ := io.ReadAll(r.Body)
			var req map[string]any
			if err := json.Unmarshal(body, &req); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch n {
			case 1:
				io.WriteString(w, `{"id":"r1","status":"completed","output":[{"type":"function_call","call_id":"c1","name":"echo","arguments":"{\"v\":\"hist\"}"}],"usage":{"input_tokens":10,"output_tokens":5,"total_tokens":15}}`)
			case 2:
				io.WriteString(w, `{"id":"r2","status":"completed","output":[`+
					`{"type":"function_call","call_id":"c2","name":"echo","arguments":"{\"v\":\"b1\"}"},`+
					`{"type":"function_call","call_id":"c3","name":"echo","arguments":"{\"v\":\"b2\"}"},`+
					`{"type":"function_call","call_id":"c4","name":"echo","arguments":"{\"v\":\"b3\"}"}`+
					`],"usage":{"input_tokens":10,"output_tokens":5,"total_tokens":15}}`)
			default:
				if raw, ok := req["input"].([]any); ok {
					for _, item := range raw {
						if m, ok := item.(map[string]any); ok {
							req3Input = append(req3Input, m)
						}
					}
				}
				io.WriteString(w, `{"id":"r3","status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"final"}]}],"usage":{"input_tokens":10,"output_tokens":5,"total_tokens":15}}`)
			}
		}))
		t.Cleanup(srv.Close)

		tool := Tool{
			Name:       "echo",
			Parameters: `{"type":"object"}`,
			Run: func(_ context.Context, raw json.RawMessage) (string, error) {
				var a struct{ V string }
				_ = json.Unmarshal(raw, &a)
				if a.V == "hist" {
					return "payload-hist-" + strings.Repeat("h", 320), nil
				}
				return "payload-" + a.V, nil
			},
		}
		c := NewClient(Config{BaseURL: srv.URL, Model: "gpt-6-luna", Protocol: ProtocolOpenAIResponses}, NewMeter(Budget{}))
		_, err := c.Run(context.Background(), []Message{{Role: "user", Content: "u"}}, []Tool{tool}, LoopOptions{ContextTokens: 320, EpochTriggerTokens: 200})
		if err != nil {
			t.Fatal(err)
		}
		outputs := map[string]string{}
		for _, item := range req3Input {
			if item["type"] == "function_call_output" {
				id, _ := item["call_id"].(string)
				out, _ := item["output"].(string)
				outputs[id] = out
			}
		}
		if _, stillPresent := outputs["c1"]; stillPresent {
			t.Errorf("responses historical tool c1 still present after epoch reset: %q", outputs["c1"])
		}
		for id, want := range map[string]string{"c2": "payload-b1", "c3": "payload-b2", "c4": "payload-b3"} {
			if outputs[id] != want {
				t.Errorf("responses latest-batch tool %s = %q, want %q", id, outputs[id], want)
			}
		}
	})
}

// NEW-05.2 regression: a single multi-tool batch with large outputs is
// deterministically bounded to stay within context budget, preserves valid
// UTF-8 and tool_call/tool pairing, and never marks batch-truncated results as
// complete/deduplicatable.
func TestMultiToolBatchBoundedAndTruncatedNotDeduplicated(t *testing.T) {
	var req2Size int
	var req2Outputs = map[string]string{}
	var smallRuns, bigRuns int

	srv, _ := strictServer(t, func(n int, req map[string]any) (int, string) {
		switch n {
		case 1:
			batch := `[` +
				`{"id":"c1","type":"function","function":{"name":"read","arguments":"{\"k\":\"small\"}"}},` +
				`{"id":"c2","type":"function","function":{"name":"read","arguments":"{\"k\":\"big1\"}"}},` +
				`{"id":"c3","type":"function","function":{"name":"read","arguments":"{\"k\":\"big2\"}"}},` +
				`{"id":"c4","type":"function","function":{"name":"read","arguments":"{\"k\":\"big3\"}"}}]`
			return 200, completion("", batch, "")
		case 2:
			b, _ := json.Marshal(req["messages"])
			req2Size = len(b)
			if raw, ok := req["messages"].([]any); ok {
				for _, item := range raw {
					if m, ok := item.(map[string]any); ok && m["role"] == "tool" {
						id, _ := m["tool_call_id"].(string)
						c, _ := m["content"].(string)
						req2Outputs[id] = c
					}
				}
			}
			// Repeat both small (complete) and big1 (truncated by batch cap).
			batch := `[` +
				`{"id":"c5","type":"function","function":{"name":"read","arguments":"{\"k\":\"small\"}"}},` +
				`{"id":"c6","type":"function","function":{"name":"read","arguments":"{\"k\":\"big1\"}"}}]`
			return 200, completion("", batch, "")
		default:
			return 200, completion("final", "", "")
		}
	})

	bigPayload := strings.Repeat("中a", 4000) // 16,000 bytes (> batch share)
	tool := Tool{
		Name:       "read",
		Parameters: `{"type":"object"}`,
		Versioned: func(_ context.Context, raw json.RawMessage, previous string) (string, string, error) {
			var a struct{ K string }
			_ = json.Unmarshal(raw, &a)
			if a.K == "small" {
				if previous == "v-small" {
					return "duplicate-small", "v-small", nil
				}
				smallRuns++
				return "small-body", "v-small", nil
			}
			if previous == "v-big" {
				return "duplicate-big", "v-big", nil
			}
			bigRuns++
			return bigPayload, "v-big", nil
		},
	}

	res, err := newTestClient(srv.URL, NewMeter(Budget{})).Run(
		context.Background(),
		[]Message{{Role: "user", Content: "u"}},
		[]Tool{tool},
		LoopOptions{ContextTokens: 2000, MaxToolOutput: 24000},
	)
	if err != nil {
		t.Fatal(err)
	}
	// Unbounded would be 48,000+ bytes; bounded 60% of 2000 tokens is ~4800 bytes.
	if req2Size > 9000 {
		t.Errorf("request 2 carried %d bytes of messages; multi-tool batch was not bounded to ContextTokens", req2Size)
	}
	if len(req2Outputs) != 4 {
		t.Fatalf("request 2 carried %d tool outputs, want all 4 paired", len(req2Outputs))
	}
	if req2Outputs["c1"] != "small-body" {
		t.Errorf("c1 (small) = %q, want intact small-body", req2Outputs["c1"])
	}
	for _, id := range []string{"c2", "c3", "c4"} {
		out := req2Outputs[id]
		if !strings.Contains(out, truncatedToolText) {
			t.Errorf("%s was not truncated under tight batch budget (len=%d)", id, len(out))
		}
		if !utf8.ValidString(out) {
			t.Errorf("%s truncated mid-UTF8 rune", id)
		}
	}
	if smallRuns != 1 {
		t.Errorf("smallRuns = %d, want 1 (complete result should deduplicate)", smallRuns)
	}
	if bigRuns != 4 { // c2, c3, c4, plus c6 re-run because c2 was truncated!
		t.Errorf("bigRuns = %d, want 4 (batch-truncated big1 must NOT be deduplicated)", bigRuns)
	}
	if strings.Contains(toolText(res.Messages), "duplicate-big") {
		t.Error("a batch-truncated output was falsely deduplicated")
	}
}

// NEW-05.2 regression: a pathological multi-tool batch whose envelopes alone
// exceed the context window fails deterministically without sending an
// unbounded request or leaving unpaired tool calls in the transcript.
func TestPathologicalMultiToolBatchReturnsContextBudgetError(t *testing.T) {
	var parts []string
	for i := range 30 {
		parts = append(parts, fmt.Sprintf(`{"id":"c%d","type":"function","function":{"name":"echo","arguments":"{}"}}`, i))
	}
	batch := "[" + strings.Join(parts, ",") + "]"

	srv, count := strictServer(t, func(n int, req map[string]any) (int, string) {
		return 200, completion("", batch, "")
	})
	tool := Tool{
		Name:       "echo",
		Parameters: `{"type":"object"}`,
		Run:        func(context.Context, json.RawMessage) (string, error) { return "ok", nil },
	}
	res, err := newTestClient(srv.URL, NewMeter(Budget{})).Run(
		context.Background(),
		[]Message{{Role: "user", Content: "u"}},
		[]Tool{tool},
		LoopOptions{ContextTokens: 200},
	)
	if !errors.Is(err, ErrContextBudget) {
		t.Fatalf("err = %v, want ErrContextBudget", err)
	}
	if count.Load() != 1 {
		t.Errorf("server saw %d requests, want 1 (must fail before sending unbounded request)", count.Load())
	}
	for _, m := range res.Messages {
		if m.Role == "assistant" && len(m.ToolCalls) > 0 {
			t.Errorf("transcript left unpaired assistant tool_calls after ErrContextBudget: %+v", m)
		}
	}
}
