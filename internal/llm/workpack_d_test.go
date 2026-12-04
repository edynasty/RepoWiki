package llm

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/edynasty/RepoWiki/internal/observe"
)

func workpackDResponseJSON(proto, content string) string {
	if proto == ProtocolOpenAIResponses {
		return `{"id":"resp_1","status":"completed","model":"fixture","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":` + `"` + content + `"` + `}]}],"usage":{"input_tokens":50,"output_tokens":10,"total_tokens":60}}`
	}
	return `{"id":"chat_1","model":"fixture","choices":[{"finish_reason":"stop","message":{"role":"assistant","content":` + `"` + content + `"` + `}}],"usage":{"prompt_tokens":50,"completion_tokens":10,"total_tokens":60}}`
}

// Workpack D (A-01): Pre-dispatch cancellations, context-budget rejections,
// and Meter budget denials must NEVER advance PrefixTracker on either protocol.
func TestWorkpackDPrefixTrackerIgnoresUnadmittedRequests(t *testing.T) {
	for _, proto := range []string{ProtocolOpenAIChat, ProtocolOpenAIResponses} {
		t.Run(proto, func(t *testing.T) {
			var sent atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				sent.Add(1)
				_, _ = io.Copy(io.Discard, r.Body)
				_, _ = io.WriteString(w, workpackDResponseJSON(proto, "ok"))
			}))
			defer srv.Close()

			msgs := []Message{
				StaticMessage("system", "workpack D static system prompt"),
				StaticMessage("user", "workpack D static task instruction"),
			}
			tracker := NewPrefixTracker()

			// 1. Pre-dispatch context cancellation.
			c1 := NewClient(Config{Protocol: proto, BaseURL: srv.URL, Model: "fixture"}, NewMeter(Budget{}))
			ctxCanceled, cancel := context.WithCancel(context.Background())
			cancel()
			if _, err := c1.Run(ctxCanceled, msgs, nil, LoopOptions{PrefixTracker: tracker}); !errors.Is(err, context.Canceled) {
				t.Fatalf("expected context.Canceled, got %v", err)
			}

			// 2. Context-budget rejection before HTTP dispatch.
			c2 := NewClient(Config{Protocol: proto, BaseURL: srv.URL, Model: "fixture", ContextTokens: 5}, NewMeter(Budget{}))
			if _, err := c2.Run(context.Background(), msgs, nil, LoopOptions{PrefixTracker: tracker, ContextTokens: 5}); !errors.Is(err, ErrContextBudget) {
				t.Fatalf("expected ErrContextBudget, got %v", err)
			}

			// 3. Meter budget denial before HTTP dispatch (MaxRequests=1 exhausted by a dummy prior call or tiny MaxTokens=1).
			c3 := NewClient(Config{Protocol: proto, BaseURL: srv.URL, Model: "fixture"}, NewMeter(Budget{MaxTokens: 1}))
			if _, err := c3.Run(context.Background(), msgs, nil, LoopOptions{PrefixTracker: tracker}); !errors.Is(err, ErrBudget) {
				t.Fatalf("expected ErrBudget, got %v", err)
			}

			if sent.Load() != 0 {
				t.Fatalf("unadmitted requests must never hit HTTP, got sent=%d", sent.Load())
			}

			// 4. First actually dispatched & confirmed request must see LCP == 0.
			bus := observe.NewBus(observe.BusDefaults{})
			var mu sync.Mutex
			var started []*observe.PrefixSnapshot
			bus.Subscribe(observe.SinkFunc(func(ev observe.Event) {
				if ev.Type == observe.EventRequestStarted && ev.Prefix != nil {
					cp := *ev.Prefix
					mu.Lock()
					started = append(started, &cp)
					mu.Unlock()
				}
			}))
			c4 := NewClient(Config{Protocol: proto, BaseURL: srv.URL, Model: "fixture"}, NewMeter(Budget{}))
			c4.SetObserver(bus)

			if _, err := c4.Run(context.Background(), msgs, nil, LoopOptions{PrefixTracker: tracker}); err != nil {
				t.Fatalf("first real run failed: %v", err)
			}
			// 5. Subsequent confirmed continuation (e.g. Repair) MUST see positive LCP.
			repairMsgs := append(append([]Message(nil), msgs...),
				Message{Role: "assistant", Content: "ok"},
				Message{Role: "user", Content: "repair feedback"},
			)
			if _, err := c4.Run(context.Background(), repairMsgs, nil, LoopOptions{PrefixTracker: tracker}); err != nil {
				t.Fatalf("second real run failed: %v", err)
			}
			bus.Close()

			if sent.Load() != 2 || len(started) != 2 {
				t.Fatalf("expected 2 real dispatches and 2 started events, got sent=%d started=%d", sent.Load(), len(started))
			}
			if started[0].LongestCommonPrefix != 0 {
				t.Fatalf("first wire request must report LCP=0 after unadmitted failures, got %d", started[0].LongestCommonPrefix)
			}
			if started[1].LongestCommonPrefix <= 0 {
				t.Fatalf("second wire request after confirmed first must report LCP>0, got %d", started[1].LongestCommonPrefix)
			}
		})
	}
}

// Workpack D (A-01): Transient HTTP 5xx retries must not self-advance
// PrefixTracker between failed attempts, and mid-flight uncertain failures must
// not commit prefix history.
func TestWorkpackDPrefixTrackerRetryAndUncertainFailures(t *testing.T) {
	for _, proto := range []string{ProtocolOpenAIChat, ProtocolOpenAIResponses} {
		t.Run(proto, func(t *testing.T) {
			var attempt atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				switch attempt.Add(1) {
				case 1:
					// First attempt on a non-retrying client: terminal 503 (uncertain).
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				case 2:
					// Retry attempt 1 fails 503; retry attempt 2 succeeds 200.
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				default:
					_, _ = io.WriteString(w, workpackDResponseJSON(proto, "done"))
				}
			}))
			defer srv.Close()

			msgs := []Message{
				StaticMessage("system", "retry system prompt"),
				StaticMessage("user", "retry task prompt"),
			}
			tracker := NewPrefixTracker()

			// 1. Terminal 503 failure must not commit PrefixTracker.
			cFail := NewClient(Config{Protocol: proto, BaseURL: srv.URL, Model: "fixture", MaxAttempts: 1}, NewMeter(Budget{}))
			if _, err := cFail.Run(context.Background(), msgs, nil, LoopOptions{PrefixTracker: tracker}); err == nil {
				t.Fatal("expected HTTP 503 error")
			}

			// 2. Retrying client: attempt 1 -> 503, attempt 2 -> 200.
			// BOTH attempt 1 and attempt 2 must observe LCP == 0 (no self-advance between retries).
			bus := observe.NewBus(observe.BusDefaults{})
			var mu sync.Mutex
			var lcps []int
			bus.Subscribe(observe.SinkFunc(func(ev observe.Event) {
				if ev.Type == observe.EventRequestStarted && ev.Prefix != nil {
					mu.Lock()
					lcps = append(lcps, ev.Prefix.LongestCommonPrefix)
					mu.Unlock()
				}
			}))
			cRetry := NewClient(Config{Protocol: proto, BaseURL: srv.URL, Model: "fixture", MaxAttempts: 3, MaxBackoff: 5 * time.Millisecond}, NewMeter(Budget{}))
			cRetry.SetObserver(bus)

			if _, err := cRetry.Run(context.Background(), msgs, nil, LoopOptions{PrefixTracker: tracker}); err != nil {
				t.Fatalf("retried run should succeed on attempt 2: %v", err)
			}
			// 3. After confirmation, next turn sees LCP > 0.
			nextMsgs := append(append([]Message(nil), msgs...),
				Message{Role: "assistant", Content: "done"},
				Message{Role: "user", Content: "follow-up"},
			)
			if _, err := cRetry.Run(context.Background(), nextMsgs, nil, LoopOptions{PrefixTracker: tracker}); err != nil {
				t.Fatalf("follow-up run failed: %v", err)
			}
			bus.Close()

			if len(lcps) != 3 {
				t.Fatalf("expected 3 request.started events (503 retry + 200 success + follow-up), got %v", lcps)
			}
			if lcps[0] != 0 || lcps[1] != 0 {
				t.Fatalf("failed 503 attempt and its retry must both report LCP=0, got %v", lcps)
			}
			if lcps[2] <= 0 {
				t.Fatalf("follow-up after confirmed 200 must report LCP>0, got %v", lcps)
			}
		})
	}
}
