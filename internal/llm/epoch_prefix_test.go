package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/edynasty/RepoWiki/internal/observe"
)

func TestPromptDeterminismAndToolSchemaStability(t *testing.T) {
	// Tools supplied in two different orders with whitespace differences in
	// parameter JSON must serialize to byte-identical wire payloads.
	toolsA := []Tool{
		{Name: "read_file", Description: "Read a file", Parameters: `{ "type" : "object" , "required": ["path"], "properties": { "path": { "type": "string" } } }`},
		{Name: "list_files", Description: "List files", Parameters: `{"type":"object","properties":{"glob":{"type":"string"}}}`},
	}
	toolsB := []Tool{
		{Name: "list_files", Description: "List files", Parameters: `{ "properties": {"glob": {"type":"string"}}, "type": "object" }`},
		{Name: "read_file", Description: "Read a file", Parameters: `{"properties":{"path":{"type":"string"}},"required":["path"],"type":"object"}`},
	}
	specsA := CanonicalToolSpecs([]ToolSpec{toolsA[0].spec(), toolsA[1].spec()})
	specsB := CanonicalToolSpecs([]ToolSpec{toolsB[0].spec(), toolsB[1].spec()})

	for _, proto := range []string{ProtocolOpenAIChat, ProtocolOpenAIResponses} {
		c := NewClient(Config{Protocol: proto, Model: "deepseek-v4.1-flash"}, NewMeter(Budget{}))
		msgs := []Message{
			{Role: "system", Content: "Static rules"},
			{Role: "user", Content: "Project Context\nProject: demo"},
			{Role: "user", Content: "Task modules/core"},
		}
		bA, err := c.body(Request{Messages: msgs, Tools: specsA})
		if err != nil {
			t.Fatal(err)
		}
		bB, err := c.body(Request{Messages: msgs, Tools: specsB})
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(bA, bB) {
			t.Fatalf("%s: non-deterministic wire serialization:\nA=%s\nB=%s", proto, bA, bB)
		}
		snapA := (&prefixTracker{tools: fingerprint(specsA)}).observe(Request{Messages: msgs, Tools: specsA}, "")
		snapB := (&prefixTracker{tools: fingerprint(specsB)}).observe(Request{Messages: msgs, Tools: specsB}, "")
		if snapA.SystemPromptHash != snapB.SystemPromptHash ||
			snapA.ProjectContextHash != snapB.ProjectContextHash ||
			snapA.ToolSchemaHash != snapB.ToolSchemaHash ||
			snapA.ProjectContextHash == "" {
			t.Fatalf("%s: prefix snapshots mismatch: A=%+v B=%+v", proto, snapA, snapB)
		}
	}
}

func TestFinalStepPreservesToolSchemaWithToolChoiceNone(t *testing.T) {
	for _, proto := range []string{ProtocolOpenAIChat, ProtocolOpenAIResponses} {
		t.Run(proto, func(t *testing.T) {
			var toolJSONs []string
			var choices []any
			var count atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n := int(count.Add(1))
				body, _ := io.ReadAll(r.Body)
				var req map[string]any
				_ = json.Unmarshal(body, &req)
				tb, _ := json.Marshal(req["tools"])
				toolJSONs = append(toolJSONs, string(tb))
				choices = append(choices, req["tool_choice"])
				w.Header().Set("Content-Type", "application/json")
				if n <= 2 {
					io.WriteString(w, responseJSON(proto, "", [][3]string{{fmt.Sprintf("c%d", n), "echo", `{}`}}))
					return
				}
				io.WriteString(w, responseJSON(proto, "final synthesis", nil))
			}))
			defer srv.Close()

			c := NewClient(Config{Protocol: proto, BaseURL: srv.URL, Model: "m", FinalToolChoice: "none"}, NewMeter(Budget{}))
			tool := Tool{Name: "echo", Description: "echoes", Parameters: `{"type":"object"}`, Run: func(context.Context, json.RawMessage) (string, error) { return "ok", nil }}
			res, err := c.Run(context.Background(), []Message{{Role: "system", Content: "sys"}, {Role: "user", Content: "u"}}, []Tool{tool}, LoopOptions{MaxSteps: 2})
			if err != nil {
				t.Fatalf("Run(%s): %v", proto, err)
			}
			if res.Final != "final synthesis" || len(toolJSONs) != 3 {
				t.Fatalf("final=%q reqs=%d", res.Final, len(toolJSONs))
			}
			// Tool schema MUST stay byte-identical across all 3 turns including final turn!
			if toolJSONs[0] != toolJSONs[1] || toolJSONs[1] != toolJSONs[2] || toolJSONs[2] == "null" {
				t.Fatalf("tool schema mutated across turns: %v", toolJSONs)
			}
			if choices[0] != "auto" || choices[1] != "auto" || choices[2] != "none" {
				t.Fatalf("tool_choice sequence = %v, want [auto auto none]", choices)
			}
		})
	}
}

func TestPrefixDiagnosticsSeparateAppendEpochAndToolOmission(t *testing.T) {
	specs := CanonicalToolSpecs([]ToolSpec{{Type: "function"}})
	p := prefixTracker{tools: fingerprint(specs)}
	msgs := []Message{{Role: "system", Content: "fixed rules"}, {Role: "user", Content: "Project Context\nfixed metadata"}, {Role: "user", Content: "work"}}
	req := Request{Tools: specs, Messages: msgs}
	first := p.observe(req, "")
	req.Messages = append(req.Messages, Message{Role: "assistant", Content: strings.Repeat("prior evidence ", 20)})
	second := p.observe(req, "")
	req.Messages = append(req.Messages, Message{Role: "user", Content: "write the answer"})
	req.ToolChoice = "none"
	third := p.observe(req, "")
	if second.PrefixChangedAt != "" || third.PrefixChangedAt != "" || third.PrefixChangeReason != "" || second.LongestCommonPrefix != first.PrefixTokenEstimate || third.LongestCommonPrefix <= second.LongestCommonPrefix || third.ConversationPrefixHash == second.ConversationPrefixHash {
		t.Fatalf("append should extend the prefix, not replace it: %+v %+v %+v", first, second, third)
	}
	req.Messages[3].Content = "epoch summary"
	reset := p.observe(req, "context_epoch_reset")
	if reset.PrefixChangedAt != "conversation" || reset.PrefixChangeReason != "context_epoch_reset" || reset.LongestCommonPrefix != first.PrefixTokenEstimate || reset.TaskPromptHash != first.TaskPromptHash {
		t.Fatalf("epoch reset must retain the static prefix: %+v", reset)
	}
	req.Tools = nil
	final := p.observe(req, "final_turn_tools_omitted_for_context_budget")
	if final.PrefixChangedAt != "tool_schema" || final.PrefixChangeReason != "final_turn_tools_omitted_for_context_budget" || final.LongestCommonPrefix != 0 {
		t.Fatalf("tool removal affects the first logical segment: %+v", final)
	}
}

func TestAppendOnlyHistoryWithinEpochByteStablePrefix(t *testing.T) {
	// Verify that within one epoch (before hitting EpochTrigger), every turn
	// sends an EXACT prefix match of all previous messages — zero in-place
	// mutation of already-sent messages!
	var reqMsgs [][]json.RawMessage
	srv, _ := strictServer(t, func(n int, req map[string]any) (int, string) {
		rawList := req["messages"].([]any)
		var encoded []json.RawMessage
		for _, item := range rawList {
			b, _ := json.Marshal(item)
			encoded = append(encoded, b)
		}
		reqMsgs = append(reqMsgs, encoded)
		if n <= 3 {
			return 200, completion("", fmt.Sprintf(`[{"id":"c%d","type":"function","function":{"name":"read","arguments":"{\"n\":%d}"}}]`, n, n), "")
		}
		return 200, completion("done", "", "")
	})
	tool := Tool{
		Name:       "read",
		Parameters: `{"type":"object"}`,
		Run: func(_ context.Context, raw json.RawMessage) (string, error) {
			return "content-" + string(raw) + "-" + strings.Repeat("x", 120), nil
		},
	}
	c := NewClient(Config{BaseURL: srv.URL, Model: "m", ContextTokens: 32000}, NewMeter(Budget{}))
	res, err := c.Run(context.Background(), []Message{
		{Role: "system", Content: "System rules"},
		{Role: "user", Content: "Task prompt"},
	}, []Tool{tool}, LoopOptions{ContextTokens: 32000})
	if err != nil {
		t.Fatal(err)
	}
	if res.EpochResets != 0 {
		t.Fatalf("unexpected epoch reset within generous budget: %d", res.EpochResets)
	}
	if len(reqMsgs) != 4 {
		t.Fatalf("requests = %d, want 4", len(reqMsgs))
	}
	for turn := 1; turn < len(reqMsgs); turn++ {
		prev := reqMsgs[turn-1]
		cur := reqMsgs[turn]
		if len(cur) <= len(prev) {
			t.Fatalf("turn %d did not append messages: prev=%d cur=%d", turn, len(prev), len(cur))
		}
		for i := range prev {
			if !bytes.Equal(prev[i], cur[i]) {
				t.Fatalf("turn %d mutated already-sent message[%d]:\nprev=%s\ncur=%s", turn, i, prev[i], cur[i])
			}
		}
	}
}

func TestExplicitContextEpochResetEmitsEventAndPreservesStaticPrefix(t *testing.T) {
	bus := observe.NewBus(observe.BusDefaults{RunID: "run-ep", Executor: "deepseek", RequestedModel: "m"})
	var mu sync.Mutex
	var events []observe.Event
	bus.Subscribe(observe.SinkFunc(func(ev observe.Event) {
		mu.Lock()
		events = append(events, ev)
		mu.Unlock()
	}))

	var sentTurns [][]map[string]any
	srv, _ := strictServer(t, func(n int, req map[string]any) (int, string) {
		raw := req["messages"].([]any)
		var turn []map[string]any
		for _, item := range raw {
			turn = append(turn, item.(map[string]any))
		}
		sentTurns = append(sentTurns, turn)
		if n <= 3 {
			return 200, completion("", fmt.Sprintf(`[{"id":"c%d","type":"function","function":{"name":"big","arguments":"{\"i\":%d}"}}]`, n, n), "")
		}
		return 200, completion("done", "", "")
	})
	tool := Tool{
		Name:       "big",
		Parameters: `{"type":"object"}`,
		Run: func(_ context.Context, raw json.RawMessage) (string, error) {
			return "payload-" + string(raw) + "-" + strings.Repeat("z", 800), nil
		},
	}
	m := NewMeter(Budget{})
	c := NewClient(Config{BaseURL: srv.URL, Model: "m", ContextTokens: 900, Observer: bus}, m)
	ctx := WithRequestScope(context.Background(), RequestScope{TaskID: "modules/a", SessionID: "s1", WorkerID: "W1"})
	res, err := c.Run(ctx, []Message{
		{Role: "system", Content: "Immutable System Prompt\n\nProject Context\nProject: demo"},
		{Role: "user", Content: "Original Task Prompt"},
	}, []Tool{tool}, LoopOptions{ContextTokens: 900, EpochTriggerTokens: 550})
	bus.Close()
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if res.EpochResets < 1 || res.Epoch < 1 {
		t.Fatalf("expected >=1 epoch reset, got resets=%d epoch=%d", res.EpochResets, res.Epoch)
	}
	// Verify every turn kept the exact same immutable static prefix [0] and [1]!
	for i, turn := range sentTurns {
		if turn[0]["content"] != "Immutable System Prompt\n\nProject Context\nProject: demo" || turn[1]["content"] != "Original Task Prompt" {
			t.Fatalf("turn %d altered static prefix: %+v", i, turn[:2])
		}
	}
	// Verify context.epoch_reset event was emitted and Meter recorded it.
	mu.Lock()
	var sawReset bool
	for _, ev := range events {
		if ev.Type == observe.EventContextEpochReset && ev.Epoch >= 1 {
			sawReset = true
		}
	}
	mu.Unlock()
	if !sawReset {
		t.Fatal("expected context.epoch_reset event to be emitted")
	}
	if st := m.Stats(); st.EpochResets != res.EpochResets {
		t.Fatalf("meter EpochResets=%d, want %d", st.EpochResets, res.EpochResets)
	}
}
