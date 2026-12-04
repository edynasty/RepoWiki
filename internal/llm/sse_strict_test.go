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

func TestChatSSETerminalContract(t *testing.T) {
	frame := func(data string) string { return "data: " + data + "\n\n" }
	stop := frame(`{"choices":[{"index":0,"finish_reason":"stop","delta":{"content":"ok"}}]}`)
	done := frame(`[DONE]`)
	tool := frame(`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"first","function":{"name":"fixture","arguments":"{}"}}]}}]}`)
	toolFinish := frame(`{"choices":[{"index":0,"finish_reason":"tool_calls"}]}`)
	usage := frame(`{"choices":[],"usage":{"prompt_tokens":100,"cached_tokens":0}}`)
	for _, tc := range []struct{ name, body, code string }{
		{"missing finish", frame(`{"choices":[{"index":0,"delta":{"content":"partial"}}]}`) + done, "truncated_sse"},
		{"missing done", stop, "truncated_sse"},
		{"error after done", stop + done + "event: error\ndata: {}\n\n", "provider_error"},
		{"data after done", stop + done + usage, "invalid_sse"},
		{"two done markers", stop + done + done, "invalid_sse"},
		{"unrecognized terminal data", stop + frame(`{}`) + done, "invalid_sse"},
		{"failure finish", strings.Replace(stop, `"stop"`, `"content_filter"`, 1) + done, "invalid_sse"},
		{"length with tools", tool + strings.Replace(toolFinish, `"tool_calls"`, `"length"`, 1) + done, "invalid_sse"},
		{"duplicate finish", stop + stop + done, "invalid_sse"},
		{"missing choice index", strings.Replace(stop, `"index":0,`, ``, 1) + done, "invalid_sse"},
		{"duplicate choice index", frame(`{"choices":[{"index":0},{"index":0}]}`) + stop + done, "invalid_sse"},
		{"missing tool index", tool + frame(`{"choices":[{"index":0,"delta":{"tool_calls":[{"function":{"arguments":"more"}}]}}]}`) + toolFinish + done, "invalid_sse"},
		{"sparse tool indices", frame(`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":2,"id":"first","function":{"name":"fixture","arguments":"{}"}}]}}]}`) + toolFinish + done, "invalid_sse"},
		{"tool id changes", tool + frame(`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"different"}]}}]}`) + toolFinish + done, "invalid_tool_call_id"},
		{"tool id reused", tool + frame(`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":1,"id":"first"}]}}]}`) + toolFinish + done, "invalid_tool_call_id"},
		{"tool arguments not object", strings.Replace(tool, `"{}"`, `"[]"`, 1) + toolFinish + done, "invalid_sse"},
		{"conflicting terminal usage", stop + usage + frame(`{"usage":{"prompt_tokens":57}}`) + done, "invalid_sse"},
		{"conflicting top-level alias", stop + usage + frame(`{"usage":{"cached_tokens":9}}`) + done, "invalid_sse"},
		{"usage before finish", usage + stop + done, "invalid_sse"},
		{"line limit", stop + done + ":" + strings.Repeat("x", maxSSELineBytes) + "\n", "response_too_large"},
		{"event byte limit", "data: " + strings.Repeat("x", maxSSELineBytes-6) + "\ndata: " + strings.Repeat("x", maxSSELineBytes-6) + "\ndata: " + strings.Repeat("x", 24) + "\n", "response_too_large"},
		{"event count limit", stop + strings.Repeat(usage, maxSSEEvents) + done, "response_too_large"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := parseChatSSEPayload([]byte(tc.body))
			var pe *ProtocolError
			if resp != nil || !errors.As(err, &pe) || pe.Code != tc.code {
				t.Fatalf("response=%v error=%v; want %s", resp, err, tc.code)
			}
		})
	}
	mixed := "\ufeff: keepalive\r\nevent: message\rdata: {\r\ndata: \"choices\":[{\"index\":0,\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}]}\r\r"
	resp, err := parseChatSSEPayload([]byte(mixed + usage + usage + frame(`{"usage":{"prompt_tokens":100,"completion_tokens":5,"total_tokens":105}}`) + done + ": keepalive\n"))
	if err != nil || resp.Message.Content != "ok" || resp.Usage.TotalTokens != 105 || !resp.Usage.CacheMeasured || resp.Usage.CacheReadTokens != 0 {
		t.Fatalf("valid stream: %+v, %v", resp, err)
	}
}

func TestChatSSEIncompleteToolBatchDoesNotExecute(t *testing.T) {
	var attempts, calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, `data: {"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"good","function":{"name":"fixture","arguments":"{}"}},{"index":1,"id":"bad","function":{"name":"fixture"}}]},"finish_reason":"tool_calls"}]}`+"\n\ndata: [DONE]\n\n")
	}))
	defer srv.Close()
	tool := Tool{Name: "fixture", Parameters: `{"type":"object"}`, Run: func(context.Context, json.RawMessage) (string, error) {
		calls.Add(1)
		return "fixture", nil
	}}
	client := NewClient(Config{BaseURL: srv.URL, Model: "fixture", MaxAttempts: 2}, NewMeter(Budget{}))
	_, err := client.Run(context.Background(), []Message{{Role: "user", Content: "fixture"}}, []Tool{tool}, LoopOptions{MaxSteps: 3})
	var pe *ProtocolError
	if !errors.As(err, &pe) || pe.Code != "invalid_sse" || calls.Load() != 0 || attempts.Load() != 1 {
		t.Fatalf("error=%v attempts=%d tool invocations=%d", err, attempts.Load(), calls.Load())
	}
}
