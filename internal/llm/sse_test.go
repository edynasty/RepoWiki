package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestChatExplicitStreamFalseAndNativeSSE(t *testing.T) {
	t.Run("explicit stream false and json passthrough", func(t *testing.T) {
		var sawStream any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode request: %v", err)
			}
			sawStream = body["stream"]
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"model":"deepseek-v4.1-flash","choices":[{"message":{"role":"assistant","content":"hello"},"finish_reason":"stop"}],"usage":{"prompt_tokens":100,"completion_tokens":5,"total_tokens":105,"prompt_cache_hit_tokens":64,"prompt_cache_miss_tokens":36}}`)
		}))
		defer srv.Close()

		c := NewClient(Config{BaseURL: srv.URL, Model: "combo/deepseek-v4.1-flash", MaxAttempts: 1}, NewMeter(Budget{}))
		resp, err := c.Complete(context.Background(), Request{Messages: []Message{{Role: "user", Content: "hi"}}})
		if err != nil {
			t.Fatalf("Complete failed: %v", err)
		}
		if sawStream != false {
			t.Fatalf("request stream = %#v, want false", sawStream)
		}
		if resp.Message.Content != "hello" || resp.Model != "deepseek-v4.1-flash" || resp.Usage.CachedTokens != 64 || !resp.Usage.CacheMeasured {
			t.Fatalf("unexpected response: %+v", resp)
		}
	})

	t.Run("forced SSE multi-turn tool loop with reasoning and parallel out-of-order calls", func(t *testing.T) {
		var step atomic.Int32
		var echoedReasoning string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := step.Add(1)
			var req struct {
				Stream   any       `json:"stream"`
				Messages []Message `json:"messages"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Errorf("step %d decode: %v", n, err)
			}
			if req.Stream != false {
				t.Errorf("step %d stream = %#v, want false", n, req.Stream)
			}
			w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
			if n == 1 {
				// Parallel tool calls arriving out of order with fragmented JSON args,
				// reasoning_content deltas, and trailing usage chunk.
				fmt.Fprint(w, strings.Join([]string{
					": keep-alive comment",
					`data: {"model":"deepseek-v4.1-flash","choices":[{"index":0,"delta":{"role":"assistant","reasoning_content":"Step 1: "}}]}`,
					`data: {"choices":[{"index":0,"delta":{"reasoning_content":"read two files."}}]}`,
					`data: {"choices":[{"index":0,"delta":{"tool_calls":[{"index":1,"id":"call_b","type":"function","function":{"name":"read_file","arguments":"{\"path\":"}}]}}]}`,
					`data: {"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_a","type":"function","function":{"name":"read_file","arguments":"{\"path\":\"a.go\"}"}}]}}]}`,
					`data: {"choices":[{"index":0,"delta":{"tool_calls":[{"index":1,"function":{"arguments":"\"b.go\"}"}}]}}]}`,
					`data: {"choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`,
					`data: {"choices":[],"usage":{"prompt_tokens":1000,"completion_tokens":50,"total_tokens":1050,"prompt_tokens_details":{"cached_tokens":640},"prompt_cache_hit_tokens":640,"prompt_cache_miss_tokens":360,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}}`,
					`data: [DONE]`,
					"",
				}, "\n\n"))
				return
			}
			for _, m := range req.Messages {
				if m.Role == "assistant" && len(m.ToolCalls) == 2 {
					echoedReasoning = m.ReasoningContent
				}
			}
			fmt.Fprint(w, strings.Join([]string{
				`data: {"model":"deepseek-v4.1-flash","choices":[{"index":0,"delta":{"role":"assistant","content":"Done: "}}]}`,
				`data: {"choices":[{"index":0,"delta":{"content":"a+b"},"finish_reason":"stop"}]}`,
				`data: {"choices":[],"usage":{"prompt_tokens":1200,"completion_tokens":20,"total_tokens":1220,"prompt_tokens_details":{"cached_tokens":1024},"prompt_cache_hit_tokens":1024,"prompt_cache_miss_tokens":176,"cache_read_input_tokens":0}}`,
				`data: [DONE]`,
				"",
			}, "\n\n"))
		}))
		defer srv.Close()

		meter := NewMeter(Budget{})
		c := NewClient(Config{BaseURL: srv.URL, Model: "combo/deepseek-v4.1-flash", MaxAttempts: 1}, meter)
		var toolOrder []string
		tools := []Tool{{
			Name:       "read_file",
			Parameters: `{"type":"object"}`,
			Run: func(_ context.Context, raw json.RawMessage) (string, error) {
				var args struct {
					Path string `json:"path"`
				}
				if err := json.Unmarshal(raw, &args); err != nil {
					return "", err
				}
				toolOrder = append(toolOrder, args.Path)
				return "contents of " + args.Path, nil
			},
		}}

		res, err := c.Run(context.Background(), []Message{{Role: "user", Content: "summarize"}}, tools, LoopOptions{MaxSteps: 4})
		if err != nil {
			t.Fatalf("Run failed: %v", err)
		}
		if res.Final != "Done: a+b" {
			t.Fatalf("Final = %q, want %q", res.Final, "Done: a+b")
		}
		if strings.Join(toolOrder, ",") != "a.go,b.go" {
			t.Fatalf("tool order = %v, want [a.go b.go]", toolOrder)
		}
		if echoedReasoning != "Step 1: read two files." {
			t.Fatalf("echoed reasoning_content = %q, want %q", echoedReasoning, "Step 1: read two files.")
		}
		st := meter.Stats()
		if st.CacheAnomalies != 0 || st.CacheMeasuredRequests != 2 || st.CachedTokens != 1664 {
			t.Fatalf("unexpected meter cache stats: %+v", st)
		}
	})

	t.Run("SSE sniffed even with text/plain content type and compact framing", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/plain")
			fmt.Fprint(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"o\"}}]}\ndata: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"k\"},\"finish_reason\":\"stop\"}]}\ndata: [DONE]\n")
		}))
		defer srv.Close()

		c := NewClient(Config{BaseURL: srv.URL, Model: "fixture", MaxAttempts: 1}, NewMeter(Budget{}))
		resp, err := c.Complete(context.Background(), Request{Messages: []Message{{Role: "user", Content: "hi"}}})
		if err != nil {
			t.Fatalf("Complete failed: %v", err)
		}
		if resp.Message.Content != "ok" || resp.FinishReason != "stop" {
			t.Fatalf("unexpected response: %+v", resp)
		}
	})
}

func TestChatSSEErrors(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		wantCode string
	}{
		{
			name:     "truncated without done or finish_reason",
			body:     "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"partial\"}}]}\n\n",
			wantCode: "truncated_sse",
		},
		{
			name:     "truncated mid tool_call arguments without done",
			body:     "data: {\"choices\":[{\"index\":0,\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"call_1\",\"function\":{\"name\":\"read_file\",\"arguments\":\"{\\\"path\\\":\"}}]},\"finish_reason\":\"tool_calls\"}]}\n\n",
			wantCode: "truncated_sse",
		},
		{
			name:     "malformed json delta",
			body:     "data: {not-json}\n\ndata: [DONE]\n\n",
			wantCode: "malformed_json",
		},
		{
			name:     "in-stream error payload",
			body:     "data: {\"error\":{\"message\":\"upstream failed\"}}\n\n",
			wantCode: "provider_error",
		},
		{
			name:     "in-stream error event",
			body:     "event: error\ndata: {\"message\":\"boom\"}\n\n",
			wantCode: "provider_error",
		},
		{
			name:     "empty done stream",
			body:     "data: [DONE]\n\n",
			wantCode: "missing_output",
		},
		{
			name:     "invalid tool call id",
			body:     "data: {\"choices\":[{\"index\":0,\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"\",\"function\":{\"name\":\"read_file\",\"arguments\":\"{}\"}}]},\"finish_reason\":\"tool_calls\"}]}\n\ndata: [DONE]\n\n",
			wantCode: "invalid_tool_call_id",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				hits.Add(1)
				w.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprint(w, tc.body)
			}))
			defer srv.Close()

			c := NewClient(Config{BaseURL: srv.URL, Model: "fixture", MaxAttempts: 3}, NewMeter(Budget{}))
			_, err := c.Complete(context.Background(), Request{Messages: []Message{{Role: "user", Content: "hi"}}})
			var pe *ProtocolError
			if !errors.As(err, &pe) || pe.Code != tc.wantCode {
				t.Fatalf("err = %v, want ProtocolError{%q}", err, tc.wantCode)
			}
			if hits.Load() != 1 {
				t.Fatalf("hits = %d, want 1 (ProtocolError must not retry)", hits.Load())
			}
		})
	}
}

func TestResponsesRejectsForcedSSEWithoutRetry(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"type\":\"response.completed\",\"response\":{\"status\":\"completed\",\"output_text\":\"answer\"}}\n\n")
	}))
	defer srv.Close()
	c := NewClient(Config{Protocol: ProtocolOpenAIResponses, BaseURL: srv.URL, Model: "fixture", MaxAttempts: 3}, NewMeter(Budget{}))
	_, err := c.Complete(context.Background(), Request{Messages: []Message{{Role: "user", Content: "hi"}}})
	var pe *ProtocolError
	if !errors.As(err, &pe) || pe.Code != "unsupported_response_stream" || hits.Load() != 1 {
		t.Fatalf("got %v after %d attempts; want unsupported_response_stream once", err, hits.Load())
	}
}

func TestCacheTelemetryMultiFieldCompatibility(t *testing.T) {
	cases := []struct {
		name         string
		usageJSON    string
		wantMeasured bool
		wantCached   int
		wantWrite    int
		wantAnomaly  bool
	}{
		{
			name:         "gateway emits openai+deepseek hits with zero anthropic placeholder",
			usageJSON:    `{"prompt_tokens":10881,"completion_tokens":77,"total_tokens":10958,"prompt_tokens_details":{"cached_tokens":3456},"prompt_cache_hit_tokens":3456,"prompt_cache_miss_tokens":7425,"cached_tokens":0,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}`,
			wantMeasured: true,
			wantCached:   3456,
			wantWrite:    0,
			wantAnomaly:  false,
		},
		{
			name:         "positive gateway alias cannot override native zero",
			usageJSON:    `{"prompt_tokens":5000,"completion_tokens":100,"total_tokens":5100,"prompt_tokens_details":{"cached_tokens":0},"cache_read_input_tokens":4000,"cache_creation_input_tokens":500}`,
			wantMeasured: false,
			wantCached:   0,
			wantWrite:    500,
			wantAnomaly:  true,
		},
		{
			name:         "all explicit zeros stay measured with zero hit",
			usageJSON:    `{"prompt_tokens":5000,"completion_tokens":100,"total_tokens":5100,"prompt_tokens_details":{"cached_tokens":0},"prompt_cache_hit_tokens":0,"prompt_cache_miss_tokens":5000,"cache_read_input_tokens":0}`,
			wantMeasured: true,
			wantCached:   0,
			wantAnomaly:  false,
		},
		{
			name:         "real cross-dialect non-zero conflict remains anomaly",
			usageJSON:    `{"prompt_tokens":10881,"completion_tokens":77,"total_tokens":10958,"prompt_tokens_details":{"cached_tokens":3456},"prompt_cache_hit_tokens":3456,"cache_read_input_tokens":1000}`,
			wantMeasured: false,
			wantCached:   0,
			wantAnomaly:  true,
		},
		{
			name:         "native openai vs deepseek conflict (non-zero vs zero) remains anomaly",
			usageJSON:    `{"prompt_tokens":1000,"completion_tokens":50,"total_tokens":1050,"prompt_tokens_details":{"cached_tokens":512},"prompt_cache_hit_tokens":0}`,
			wantMeasured: false,
			wantCached:   0,
			wantAnomaly:  true,
		},
		{
			name:         "native openai vs deepseek conflict (distinct non-zero) remains anomaly",
			usageJSON:    `{"prompt_tokens":1000,"completion_tokens":50,"total_tokens":1050,"prompt_tokens_details":{"cached_tokens":512},"prompt_cache_hit_tokens":256}`,
			wantMeasured: false,
			wantCached:   0,
			wantAnomaly:  true,
		},
		{
			name:         "anthropic hit contradicted by deepseek miss remains anomaly",
			usageJSON:    `{"prompt_tokens":5000,"completion_tokens":100,"total_tokens":5100,"prompt_cache_hit_tokens":0,"prompt_cache_miss_tokens":5000,"cache_read_input_tokens":4000}`,
			wantMeasured: false,
			wantCached:   0,
			wantAnomaly:  true,
		},
		{
			name:         "negative cross-dialect field remains anomaly",
			usageJSON:    `{"prompt_tokens":1000,"completion_tokens":50,"total_tokens":1050,"prompt_cache_hit_tokens":512,"cache_read_input_tokens":-1}`,
			wantMeasured: false,
			wantCached:   0,
			wantAnomaly:  true,
		},
		{
			name:         "write cross-dialect zero is not a corroborated read alias",
			usageJSON:    `{"prompt_tokens":1000,"completion_tokens":50,"total_tokens":1050,"prompt_tokens_details":{"cached_tokens":200,"cache_write_tokens":300},"cache_creation_input_tokens":0}`,
			wantMeasured: true,
			wantCached:   200,
			wantWrite:    0,
			wantAnomaly:  true,
		},
		{
			name:         "write cross-dialect non-zero conflict remains anomaly",
			usageJSON:    `{"prompt_tokens":1000,"completion_tokens":50,"total_tokens":1050,"prompt_tokens_details":{"cached_tokens":200,"cache_write_tokens":300},"cache_creation_input_tokens":150}`,
			wantMeasured: true,
			wantCached:   200,
			wantWrite:    0,
			wantAnomaly:  true,
		},
		{
			name:        "uncorroborated zero in gateway read alias",
			usageJSON:   `{"prompt_tokens":100,"completion_tokens":5,"total_tokens":105,"prompt_tokens_details":{"cached_tokens":30},"cache_read_input_tokens":0}`,
			wantAnomaly: true,
		},
		{
			name:        "top level positive conflict",
			usageJSON:   `{"prompt_tokens":100,"completion_tokens":5,"total_tokens":105,"prompt_tokens_details":{"cached_tokens":30},"prompt_cache_hit_tokens":30,"prompt_cache_miss_tokens":70,"cached_tokens":15,"cache_read_input_tokens":0}`,
			wantAnomaly: true,
		},
		{
			name:        "negative top level alias",
			usageJSON:   `{"prompt_tokens":100,"completion_tokens":5,"total_tokens":105,"prompt_cache_hit_tokens":30,"prompt_cache_miss_tokens":70,"cached_tokens":-1}`,
			wantAnomaly: true,
		},
		{
			name:        "no reported total does not corroborate placeholder",
			usageJSON:   `{"prompt_tokens":100,"completion_tokens":5,"prompt_tokens_details":{"cached_tokens":30},"prompt_cache_hit_tokens":30,"prompt_cache_miss_tokens":70,"cached_tokens":0}`,
			wantAnomaly: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := parseChatPayload([]byte(`{"choices":[{"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":` + tc.usageJSON + `}`))
			if err != nil {
				t.Fatalf("parseChatPayload: %v", err)
			}
			u := resp.Usage
			if u.CacheMeasured != tc.wantMeasured || u.CachedTokens != tc.wantCached || u.CacheWriteTokens != tc.wantWrite || u.CacheAnomaly != tc.wantAnomaly {
				t.Fatalf("got measured=%v cached=%d write=%d anomaly=%v; want measured=%v cached=%d write=%d anomaly=%v",
					u.CacheMeasured, u.CachedTokens, u.CacheWriteTokens, u.CacheAnomaly,
					tc.wantMeasured, tc.wantCached, tc.wantWrite, tc.wantAnomaly)
			}
		})
	}
}
