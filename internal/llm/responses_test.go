package llm

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestResponsesAPIToolLoopAndAccounting(t *testing.T) {
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/responses" {
			t.Errorf("path = %q, want /responses", r.URL.Path)
			http.Error(w, "wrong path", 404)
			return
		}
		n := int(count.Add(1))
		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, "bad json", 400)
			return
		}
		if req["stream"] != false {
			t.Errorf("req %d stream = %v, want explicit false", n, req["stream"])
		}
		if gotAE := r.Header.Get("Accept-Encoding"); gotAE != "identity" {
			t.Errorf("req %d Accept-Encoding = %q, want identity", n, gotAE)
		}
		if req["instructions"] != "You are a helpful indexer." {
			t.Errorf("req %d instructions = %v", n, req["instructions"])
		}
		if rsn, _ := req["reasoning"].(map[string]any); rsn["effort"] != "medium" {
			t.Errorf("req %d reasoning = %v, want effort=medium", n, req["reasoning"])
		}
		if n == 1 {
			tools, _ := req["tools"].([]any)
			if len(tools) != 1 {
				t.Errorf("req 1 tools len = %d, want 1", len(tools))
			} else {
				tool0 := tools[0].(map[string]any)
				if tool0["type"] != "function" || tool0["name"] != "echo" {
					t.Errorf("req 1 tool0 = %v, want flat responses function tool", tool0)
				}
			}
			w.WriteHeader(200)
			io.WriteString(w, `{
				"status": "completed",
				"output": [
					{"type": "function_call", "call_id": "fc_1", "name": "echo", "arguments": "{\"text\":\"hello\"}"}
				],
				"usage": {"input_tokens": 120, "output_tokens": 25, "total_tokens": 145}
			}`)
			return
		}
		input, _ := req["input"].([]any)
		var sawCall, sawOut bool
		for _, raw := range input {
			it := raw.(map[string]any)
			if it["type"] == "function_call" && it["call_id"] == "fc_1" {
				sawCall = true
			}
			if it["type"] == "function_call_output" && it["call_id"] == "fc_1" && it["output"] == "ECHO:hello" {
				sawOut = true
			}
		}
		if !sawCall || !sawOut {
			t.Errorf("req 2 missing function_call/output pair: %v", input)
		}
		w.WriteHeader(200)
		io.WriteString(w, `{
			"status": "completed",
			"output": [
				{"type": "message", "role": "assistant", "content": [{"type": "output_text", "text": "final answer"}]}
			],
			"usage": {"input_tokens": 180, "output_tokens": 40, "total_tokens": 220}
		}`)
	}))
	defer srv.Close()

	m := NewMeter(Budget{MaxRequests: 10, MaxTokens: 50000})
	c := NewClient(Config{
		Protocol:        ProtocolOpenAIResponses,
		BaseURL:         srv.URL,
		Model:           "any-model-name",
		ReasoningEffort: "medium",
		MaxOutputTokens: 1024,
	}, m)
	c.sleep = func(ctx context.Context, d time.Duration) error { return ctx.Err() }

	tools := []Tool{{
		Name:        "echo",
		Description: "echoes text",
		Parameters:  `{"type":"object","properties":{"text":{"type":"string"}}}`,
		Run: func(ctx context.Context, args json.RawMessage) (string, error) {
			var p struct{ Text string }
			_ = json.Unmarshal(args, &p)
			return "ECHO:" + p.Text, nil
		},
	}}
	res, err := c.Run(context.Background(), []Message{
		{Role: "system", Content: "You are a helpful indexer."},
		{Role: "user", Content: "Say hello"},
	}, tools, LoopOptions{MaxSteps: 4})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Final != "final answer" || res.Steps != 2 {
		t.Fatalf("res = %+v, want final answer in 2 steps", res)
	}
	st := m.Stats()
	if st.Requests != 2 || st.PromptTokens != 300 || st.CompletionTokens != 65 || st.ToolCalls != 1 {
		t.Fatalf("stats = %+v", st)
	}
	if st.TokenMetering != MeteringExact || !st.TokenBudgetEnforced {
		t.Fatalf("metering = %q enforced=%v, want exact/true", st.TokenMetering, st.TokenBudgetEnforced)
	}
}

func TestResponsesAPITruncationRejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		io.WriteString(w, `{
			"status": "incomplete",
			"incomplete_details": {"reason": "max_output_tokens"},
			"output": [{"type": "message", "role": "assistant", "content": [{"type": "output_text", "text": "cut off"}]}],
			"usage": {"input_tokens": 50, "output_tokens": 100}
		}`)
	}))
	defer srv.Close()

	c := NewClient(Config{Protocol: ProtocolOpenAIResponses, BaseURL: srv.URL, Model: "m"}, NewMeter(Budget{}))
	_, err := c.Run(context.Background(), []Message{{Role: "user", Content: "hi"}}, nil, LoopOptions{})
	if !errors.Is(err, ErrNoAnswer) {
		t.Fatalf("err = %v, want ErrNoAnswer on incomplete/max_output_tokens", err)
	}
}

func TestChatCompletionsReasoningContentAndEffort(t *testing.T) {
	srv, _ := strictServer(t, func(n int, req map[string]any) (int, string) {
		if req["reasoning_effort"] != "high" {
			t.Errorf("req %d reasoning_effort = %v, want high", n, req["reasoning_effort"])
		}
		if n == 1 {
			return 200, `{
				"choices": [{
					"message": {
						"role": "assistant",
						"content": null,
						"reasoning_content": "step 1 think",
						"tool_calls": [{"id": "c1", "type": "function", "function": {"name": "ping", "arguments": "{}"}}]
					},
					"finish_reason": "tool_calls"
				}],
				"usage": {"prompt_tokens": 40, "completion_tokens": 15}
			}`
		}
		msgs := req["messages"].([]any)
		var echoed bool
		for _, raw := range msgs {
			m := raw.(map[string]any)
			if m["role"] == "assistant" && m["reasoning_content"] == "step 1 think" {
				echoed = true
			}
		}
		if !echoed {
			t.Errorf("req 2 did not preserve assistant reasoning_content: %v", msgs)
		}
		return 200, completion("ok", "", "")
	})
	m := NewMeter(Budget{})
	c := NewClient(Config{
		Protocol:        ProtocolOpenAIChat,
		BaseURL:         srv.URL,
		Model:           "deepseek-v4.1-flash",
		ReasoningEffort: "high",
	}, m)
	tools := []Tool{{
		Name:       "ping",
		Parameters: `{"type":"object"}`,
		Run:        func(context.Context, json.RawMessage) (string, error) { return "pong", nil },
	}}
	res, err := c.Run(context.Background(), []Message{{Role: "user", Content: "go"}}, tools, LoopOptions{MaxSteps: 4})
	if err != nil || res.Final != "ok" {
		t.Fatalf("Run = %+v, %v", res, err)
	}
}

func TestMeterHonestTokenMeteringModes(t *testing.T) {
	t.Run("unmeasured external CLI", func(t *testing.T) {
		m := NewMeter(Budget{MaxRequests: 5, MaxTokens: 1000})
		if err := m.Begin(0, 0); err != nil {
			t.Fatal(err)
		}
		m.End(Usage{}, 0, 0)
		st := m.Stats()
		if st.TokenMetering != MeteringUnmeasured || st.TokenBudgetEnforced || !st.Unmetered {
			t.Fatalf("unmeasured stats = %+v", st)
		}
	})
	t.Run("observed external CLI stops between tasks", func(t *testing.T) {
		m := NewMeter(Budget{MaxRequests: 5, MaxTokens: 1000})
		if err := m.Begin(0, 0); err != nil {
			t.Fatal(err)
		}
		m.End(Usage{PromptTokens: 800, CompletionTokens: 200}, 0, 0)
		st := m.Stats()
		if st.TokenMetering != MeteringObserved || st.TokenBudgetEnforced || !st.Observed || st.Total() != 1000 {
			t.Fatalf("observed stats = %+v", st)
		}
		if err := m.Begin(0, 0); !errors.Is(err, ErrBudget) {
			t.Fatalf("second Begin after hitting observed MaxTokens = %v, want ErrBudget", err)
		}
	})
	t.Run("exact API pre-reserved", func(t *testing.T) {
		m := NewMeter(Budget{MaxRequests: 5, MaxTokens: 1000})
		if err := m.Begin(100, 200); err != nil {
			t.Fatal(err)
		}
		m.End(Usage{PromptTokens: 90, CachedTokens: 60, CompletionTokens: 40}, 100, 200)
		st := m.Stats()
		if st.TokenMetering != MeteringExact || !st.TokenBudgetEnforced || st.CachedTokens != 60 {
			t.Fatalf("exact stats = %+v", st)
		}
	})
}

func gzipBytes(t *testing.T, s string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write([]byte(s)); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestHTTPCompressionNegotiationAndEdgeCases(t *testing.T) {
	t.Run("default identity header and plain JSON response with cached tokens", func(t *testing.T) {
		for _, proto := range []string{ProtocolOpenAIChat, ProtocolOpenAIResponses} {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if ae := r.Header.Get("Accept-Encoding"); ae != "identity" {
					t.Errorf("%s: Accept-Encoding = %q, want identity", proto, ae)
				}
				w.Header().Set("Content-Type", "application/json")
				if proto == ProtocolOpenAIResponses {
					io.WriteString(w, `{"status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"ok-resp"}]}],"usage":{"input_tokens":100,"output_tokens":20,"total_tokens":120,"input_tokens_details":{"cached_tokens":75}}}`)
				} else {
					io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"ok-chat"},"finish_reason":"stop"}],"usage":{"prompt_tokens":100,"completion_tokens":20,"total_tokens":120,"prompt_tokens_details":{"cached_tokens":75}}}`)
				}
			}))
			m := NewMeter(Budget{})
			c := NewClient(Config{Protocol: proto, BaseURL: srv.URL, Model: "m"}, m)
			resp, err := c.Complete(context.Background(), Request{Messages: []Message{{Role: "user", Content: "hi"}}})
			srv.Close()
			if err != nil {
				t.Fatalf("%s: Complete: %v", proto, err)
			}
			if resp.Usage.CachedTokens != 75 || m.Stats().CachedTokens != 75 {
				t.Fatalf("%s: cached tokens = %d / stats %+v, want 75", proto, resp.Usage.CachedTokens, m.Stats())
			}
		}
	})

	t.Run("explicit Accept-Encoding gzip and gzipped 200 response", func(t *testing.T) {
		payload := `{"status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"from-gzip"}]}],"usage":{"input_tokens":40,"output_tokens":10,"total_tokens":50}}`
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if ae := r.Header.Get("Accept-Encoding"); ae != "gzip" {
				t.Errorf("Accept-Encoding = %q, want caller-specified gzip", ae)
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Content-Encoding", "gzip")
			_, _ = w.Write(gzipBytes(t, payload))
		}))
		defer srv.Close()
		c := NewClient(Config{
			Protocol: ProtocolOpenAIResponses,
			BaseURL:  srv.URL,
			Model:    "m",
			Headers:  map[string]string{"Accept-Encoding": "gzip"},
		}, NewMeter(Budget{}))
		resp, err := c.Complete(context.Background(), Request{Messages: []Message{{Role: "user", Content: "hi"}}})
		if err != nil || resp.Message.Content != "from-gzip" {
			t.Fatalf("Complete(gzip) = %+v, %v", resp, err)
		}
	})

	t.Run("gzipped error reports HTTP status without exposing its body or retrying", func(t *testing.T) {
		var hits atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			w.Header().Set("Content-Encoding", "gzip")
			w.WriteHeader(401)
			_, _ = w.Write(gzipBytes(t, `{"error":{"message":"bad api key"}}`))
		}))
		defer srv.Close()
		c := NewClient(Config{Protocol: ProtocolOpenAIResponses, BaseURL: srv.URL, Model: "m"}, NewMeter(Budget{}))
		_, err := c.Complete(context.Background(), Request{Messages: []Message{{Role: "user", Content: "hi"}}})
		var status *StatusError
		if !errors.As(err, &status) || status.Status != 401 || strings.Contains(err.Error(), "bad api key") {
			t.Fatalf("err = %v, want typed, body-free HTTP 401", err)
		}
		if hits.Load() != 1 {
			t.Fatalf("401 retried %d times, want 1 attempt", hits.Load())
		}
	})

	t.Run("corrupt gzip response fails immediately as ProtocolError without retry", func(t *testing.T) {
		var hits atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			w.Header().Set("Content-Encoding", "gzip")
			w.WriteHeader(200)
			_, _ = w.Write([]byte("not-valid-gzip-bytes"))
		}))
		defer srv.Close()
		c := NewClient(Config{Protocol: ProtocolOpenAIResponses, BaseURL: srv.URL, Model: "m"}, NewMeter(Budget{}))
		_, err := c.Complete(context.Background(), Request{Messages: []Message{{Role: "user", Content: "hi"}}})
		var pe *ProtocolError
		if !errors.As(err, &pe) || !strings.Contains(pe.Error(), "gzip") {
			t.Fatalf("err = %v, want ProtocolError for corrupt gzip", err)
		}
		if hits.Load() != 1 {
			t.Fatalf("corrupt gzip retried %d times, want 1 attempt", hits.Load())
		}
	})

	t.Run("cancellation stops immediately without retrying", func(t *testing.T) {
		var hits atomic.Int32
		release := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			select {
			case <-r.Context().Done():
			case <-release:
			}
		}))
		defer func() {
			close(release)
			srv.Close()
		}()
		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			time.Sleep(30 * time.Millisecond)
			cancel()
		}()
		c := NewClient(Config{Protocol: ProtocolOpenAIResponses, BaseURL: srv.URL, Model: "m"}, NewMeter(Budget{}))
		_, err := c.Complete(ctx, Request{Messages: []Message{{Role: "user", Content: "hi"}}})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
		if hits.Load() != 1 {
			t.Fatalf("canceled request retried %d times, want 1", hits.Load())
		}
	})
}
