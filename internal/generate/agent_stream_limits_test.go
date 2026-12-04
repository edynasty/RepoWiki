package generate

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/userconfig"
)

func TestAgentOutputLimitsPreserveObservedEvidence(t *testing.T) {
	const turn = `{"type":"turn.completed","usage":{"input_tokens":100,"cached_input_tokens":40,"output_tokens":10}}`
	for _, tc := range []struct{ name, tail, code string }{
		{"partial", `{"type":`, "agent_invalid_jsonl"},
		{"oversized line", strings.Repeat("x", maxAgentOutput+1) + "\n" + turn, "agent_line_limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			errorsSeen := 0
			p := newAgentStreamParser("codex-json", llm.RequestScope{}, agentStreamCallbacks{OnEvent: func(ev observe.Event) {
				if ev.ErrorCode == tc.code {
					errorsSeen++
				}
			}})
			p.FeedReader(strings.NewReader(turn + "\n" + tc.tail))
			r := p.Result()
			want := 1
			if tc.name == "oversized line" {
				want = 2
			}
			if r.StreamError != tc.code || !r.UsagePartial || r.Usage.PromptTokens != want*100 || r.ObservedModelRequests != want || errorsSeen != 1 {
				t.Fatalf("result=%+v errors=%d", r, errorsSeen)
			}
		})
	}
	p := newAgentStreamParser("codex-json", llm.RequestScope{}, agentStreamCallbacks{})
	line := []byte(`{"type":"item.completed","item":{"type":"agent_message","text":"` + strings.Repeat("x", 1<<20) + `"}}`)
	for range 9 {
		p.FeedLine(line)
	}
	if r := p.Result(); r.StreamError != "agent_answer_limit" || len(r.Text) > maxAgentOutput {
		t.Fatalf("error=%q retained=%d", r.StreamError, len(r.Text))
	}
}

func TestAgentOutputFileOversizeFailsWithMatchingUsageEvent(t *testing.T) {
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("requires /bin/sh fixture")
	}
	meter := llm.NewMeter(llm.Budget{})
	a, err := NewAgentExecutor("fixture", userconfig.Agent{OutputFormat: "codex-json", Command: []string{"/bin/sh", "-c", `dd if=/dev/zero of="$1" bs=1048576 count=9 2>/dev/null; printf '%s\n' '{"type":"turn.started"}' '{"type":"turn.completed","usage":{"input_tokens":100,"cached_input_tokens":40,"output_tokens":10}}'`, "fixture", "{out}"}}, t.TempDir(), meter, nil)
	if err != nil {
		t.Fatal(err)
	}
	bus := observe.NewBus(observe.BusDefaults{})
	var got []observe.Event
	bus.Subscribe(observe.SinkFunc(func(ev observe.Event) { got = append(got, ev) }))
	a.SetObserver(bus)
	_, err = a.invoke(context.Background(), "fixture", nil)
	var failure *agentFailure
	if !errors.As(err, &failure) || !strings.Contains(err.Error(), "output file") {
		t.Fatalf("got %v", err)
	}
	if !bus.Close() {
		t.Fatal("fixture output did not drain")
	}
	want := []string{observe.EventAgentStarted, observe.EventAgentTurnStarted, observe.EventAgentTurnCompleted, observe.EventAgentUsage, observe.EventAgentFailed}
	if len(got) != len(want) {
		t.Fatalf("events=%+v", got)
	}
	for i, ev := range got {
		if ev.Type != want[i] || ev.InvocationID == "" || ev.InvocationID != got[0].InvocationID {
			t.Fatalf("events=%+v", got)
		}
	}
	if got[1].TurnID == "" || got[1].TurnID != got[2].TurnID || got[4].Usage.InputTokens != 100 || meter.Stats().PromptTokens != 100 || meter.Stats().Failed != 1 {
		t.Fatalf("usage/turn mismatch: %+v; %+v", got, meter.Stats())
	}
}
