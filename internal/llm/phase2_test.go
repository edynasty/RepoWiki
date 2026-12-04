package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/observe"
)

// P0-A: PrefixTracker persisted across sequential Run calls (Draft -> Repair)
// must measure continuous LongestCommonPrefix across the Draft->Repair boundary
// rather than resetting blind to 0 on Repair turn 1.
func TestCrossDraftRepairPrefixTrackerContinuity(t *testing.T) {
	var callNum int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callNum++
		_, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		switch callNum {
		case 1:
			io.WriteString(w, responseJSON(ProtocolOpenAIChat, "", [][3]string{{"c1", "read", `{"path":"a.go"}`}}))
		case 2:
			io.WriteString(w, responseJSON(ProtocolOpenAIChat, "initial draft with bad citation", nil))
		default:
			io.WriteString(w, responseJSON(ProtocolOpenAIChat, "repaired draft", nil))
		}
	}))
	defer srv.Close()

	bus := observe.NewBus(observe.BusDefaults{RunID: "test-run"})
	var started []observe.Event
	bus.Subscribe(observe.SinkFunc(func(ev observe.Event) {
		if ev.Type == observe.EventRequestStarted {
			started = append(started, ev)
		}
	}))

	c := NewClient(Config{BaseURL: srv.URL, Protocol: ProtocolOpenAIChat, Model: "fixture"}, NewMeter(Budget{}))
	c.SetObserver(bus)

	tracker := NewPrefixTracker()
	tool := Tool{
		Name:       "read",
		Parameters: `{"type":"object","properties":{"path":{"type":"string"}}}`,
		Run: func(context.Context, json.RawMessage) (string, error) {
			return strings.Repeat("source line\n", 40), nil
		},
	}
	msgs := []Message{
		StaticMessage("system", "Fixed system rules for RepoWiki."),
		ProjectContextMessage("Project Context\n" + `{"project":"demo","language":"en"}`),
		StaticMessage("user", "Write entry modules/demo."),
	}
	res1, err := c.Run(context.Background(), msgs, []Tool{tool}, LoopOptions{
		MaxSteps:      4,
		ContextTokens: 16000,
		PrefixTracker: tracker,
	})
	if err != nil {
		t.Fatalf("draft Run failed: %v", err)
	}
	repairMsgs := append(append([]Message(nil), res1.Messages...), RepairMessage("Fix citation on line 10."))
	res2, err := c.Run(context.Background(), repairMsgs, []Tool{tool}, LoopOptions{
		MaxSteps:      4,
		ContextTokens: 16000,
		InitialEpoch:  res1.Epoch,
		PrefixTracker: tracker,
	})
	if err != nil {
		t.Fatalf("repair Run failed: %v", err)
	}
	if res2.Final != "repaired draft" {
		t.Fatalf("final = %q, want repaired draft", res2.Final)
	}
	bus.Close()
	if len(started) != 3 {
		t.Fatalf("observed %d request.started events, want 3", len(started))
	}
	repairSnap := started[2].Prefix
	if repairSnap == nil {
		t.Fatal("missing prefix snapshot on repair turn 1")
	}
	if repairSnap.LongestCommonPrefix <= 0 {
		t.Fatalf("repair turn 1 LongestCommonPrefix = %d, want > 0 (must continue from Draft)", repairSnap.LongestCommonPrefix)
	}
	if repairSnap.PrefixChangedAt != "" {
		t.Fatalf("repair turn 1 reported unexpected divergence %q (%q)", repairSnap.PrefixChangedAt, repairSnap.PrefixChangeReason)
	}
	if repairSnap.ProjectContextHash == "" || repairSnap.TaskPromptHash == "" {
		t.Fatalf("missing structural static hashes: %+v", repairSnap)
	}
}

// P0-A: StaticMessage and ProjectContextMessage establish an explicit static
// prefix boundary that does not depend on string heuristics.
func TestStructuralStaticPrefixBoundary(t *testing.T) {
	msgs := []Message{
		StaticMessage("system", "Rules"),
		ProjectContextMessage("custom non-heuristic project metadata"),
		StaticMessage("user", "Task body"),
		{Role: "assistant", Content: "old turn"},
		{Role: "user", Content: "follow-up"},
	}
	if got := staticPrefixEnd(msgs); got != 3 {
		t.Fatalf("staticPrefixEnd = %d, want 3", got)
	}
	tr := NewPrefixTracker()
	snap := tr.observe(Request{Messages: msgs}, "")
	if snap.ProjectContextHash == "" || snap.TaskPromptHash == "" {
		t.Fatalf("expected non-empty ProjectContextHash and TaskPromptHash from structural tags, got %+v", snap)
	}
}

// P0-A: Epoch Reset must never fabricate synthetic assistant messages or mutate
// existing user messages in place, while keeping static prefix, active repair
// directive, and protected tail intact across repeated resets.
func TestEpochResetNoSyntheticAssistantAndNoUserMutation(t *testing.T) {
	base := []Message{
		StaticMessage("system", "System rules"),
		ProjectContextMessage("Project Context\n{}"),
		StaticMessage("user", "Task prompt"),
	}

	t.Run("tool batch tail without repair", func(t *testing.T) {
		var tc1, tc2 ToolCall
		tc1.ID, tc1.Type, tc1.Function.Name = "c1", "function", "read_file"
		tc2.ID, tc2.Type, tc2.Function.Name = "c2", "function", "read_file"
		msgs := append(append([]Message(nil), base...),
			Message{Role: "assistant", ToolCalls: []ToolCall{tc1}},
			Message{Role: "tool", ToolCallID: "c1", Content: "old file 1", toolState: "a.go\x00h1\x001-50"},
			Message{Role: "assistant", ToolCalls: []ToolCall{tc2}},
			Message{Role: "tool", ToolCallID: "c2", Content: "fresh file 2", toolState: "b.go\x00h2\x001-20"},
		)
		next, dropped, ok := buildEpochMessages(msgs, 1, false)
		if !ok || dropped != 2 {
			t.Fatalf("buildEpochMessages = (ok=%v, dropped=%d), want (true, 2)", ok, dropped)
		}
		for _, m := range next {
			if m.Role == "assistant" && len(m.ToolCalls) == 0 {
				t.Fatalf("unexpected synthetic assistant message in epoch reset: %+v", m)
			}
			if strings.Contains(m.Content, "Switching to context epoch") || strings.Contains(m.Content, "Continuing the current task") {
				t.Fatalf("synthetic transition filler found: %q", m.Content)
			}
		}
		// Evicted toolState (a.go) must be gone; protected tail toolState (b.go) must remain.
		got := visibleToolStates(next, "read_file")
		if len(got) != 1 || got[0] != "b.go\x00h2\x001-20" {
			t.Fatalf("visibleToolStates after epoch reset = %v, want [b.go\\x00h2\\x001-20]", got)
		}
		if next[3].Role != "user" || !strings.HasPrefix(next[3].Content, epochNoticePrefix) {
			t.Fatalf("expected user epoch notice at index 3, got %+v", next[3])
		}
	})

	t.Run("active repair directive and trailing user message unmodified", func(t *testing.T) {
		const repairText = "FIX_THIS_EXACT_ISSUE"
		const finalUser = "final prompt"
		msgs := append(append([]Message(nil), base...),
			Message{Role: "assistant", Content: "old rejected draft"},
			RepairMessage(repairText),
			Message{Role: "assistant", ToolCalls: []ToolCall{{ID: "c1", Type: "function"}}},
			Message{Role: "tool", ToolCallID: "c1", Content: "fresh evidence"},
			Message{Role: "user", Content: finalUser},
		)
		next, _, ok := buildEpochMessages(msgs, 1, false)
		if !ok {
			t.Fatal("expected epoch reset to succeed")
		}
		foundRepair := false
		foundFinal := false
		for _, m := range next {
			if m.Role == "assistant" && len(m.ToolCalls) == 0 {
				t.Fatalf("unexpected synthetic assistant message: %+v", m)
			}
			if m.Role == "user" && m.Content == repairText && m.repairDirective {
				foundRepair = true
			}
			if m.Role == "user" && m.Content == finalUser {
				foundFinal = true
			}
		}
		if !foundRepair {
			t.Fatalf("active repair directive was lost or mutated: %+v", next)
		}
		if !foundFinal {
			t.Fatalf("trailing user message was lost or mutated: %+v", next)
		}
	})
}

// P0-B / P0-D: When MaxToolOutput or fitUnsentBatchToContext clips a tool output,
// StateFromDelivered and OnDelivered must see the exact clipped wire output so
// truncated tail lines are never treated as visible.
func TestPostClipVisibilityStateAndDeliveryCallback(t *testing.T) {
	var call int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call++
		_, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		switch call {
		case 1:
			io.WriteString(w, responseJSON(ProtocolOpenAIChat, "", [][3]string{{"c1", "range_read", `{"id":1}`}}))
		case 2:
			io.WriteString(w, responseJSON(ProtocolOpenAIChat, "", [][3]string{{"c2", "range_read", `{"id":2}`}}))
		default:
			io.WriteString(w, responseJSON(ProtocolOpenAIChat, "done", nil))
		}
	}))
	defer srv.Close()

	var seenVisibleOnCall2 []string
	var deliveredTruncated []bool
	var deliveredLen []int

	tool := Tool{
		Name:       "range_read",
		Parameters: `{"type":"object","properties":{"id":{"type":"integer"}}}`,
		ContextAware: func(_ context.Context, args json.RawMessage, visible []string) (string, string, error) {
			if strings.Contains(string(args), "2") {
				seenVisibleOnCall2 = append([]string(nil), visible...)
				return "small", "full-2", nil
			}
			return strings.Repeat("line\n", 200), "unclipped-1", nil
		},
		StateFromDelivered: func(_ json.RawMessage, delivered string, truncated bool) string {
			if truncated {
				return "clipped-1"
			}
			return "full"
		},
		OnDelivered: func(_ json.RawMessage, delivered string, truncated bool) {
			deliveredTruncated = append(deliveredTruncated, truncated)
			deliveredLen = append(deliveredLen, len(delivered))
		},
	}

	c := NewClient(Config{BaseURL: srv.URL, Protocol: ProtocolOpenAIChat, Model: "fixture"}, NewMeter(Budget{}))
	res, err := c.Run(context.Background(), []Message{
		StaticMessage("system", "rules"),
		StaticMessage("user", "task"),
	}, []Tool{tool}, LoopOptions{
		MaxSteps:      4,
		ContextTokens: 8000,
		MaxToolOutput: 120,
	})
	if err != nil || res.Final != "done" {
		t.Fatalf("Run = (%+v, %v)", res, err)
	}
	if len(deliveredTruncated) != 2 || !deliveredTruncated[0] || deliveredTruncated[1] {
		t.Fatalf("deliveredTruncated = %v, want [true false]", deliveredTruncated)
	}
	if deliveredLen[0] > 120+len(truncatedToolText) {
		t.Fatalf("deliveredLen[0] = %d, expected clipped output", deliveredLen[0])
	}
	if len(seenVisibleOnCall2) != 1 || seenVisibleOnCall2[0] != "clipped-1" {
		t.Fatalf("call 2 saw visible states %v, want [clipped-1]", seenVisibleOnCall2)
	}
}
