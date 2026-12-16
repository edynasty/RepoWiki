package generate

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/plan"
)

func TestAffinityQueuePartitioningAndDeterminism(t *testing.T) {
	tasks := []plan.Task{
		{ID: "modules/api-auth"},
		{ID: "modules/api-router"},
		{ID: "modules/api-mw"},
		{ID: "modules/db-pg"},
		{ID: "modules/db-sqlite"},
		{ID: "modules/ui-home"},
	}
	q1 := buildAffinityQueues(tasks, 2)
	q2 := buildAffinityQueues(tasks, 2)
	if len(q1) != 2 || len(q2) != 2 {
		t.Fatalf("queues=%d, want 2", len(q1))
	}
	// All three modules/api-* tasks must stay grouped on the same worker queue!
	workerFor := map[string]int{}
	for w, q := range q1 {
		if len(q) != len(q2[w]) {
			t.Fatalf("non-deterministic queue %d length", w)
		}
		for i, task := range q {
			if task.ID != q2[w][i].ID {
				t.Fatalf("non-deterministic ordering at worker %d index %d: %s vs %s", w, i, task.ID, q2[w][i].ID)
			}
			workerFor[task.ID] = w
		}
	}
	if workerFor["modules/api-auth"] != workerFor["modules/api-router"] ||
		workerFor["modules/api-router"] != workerFor["modules/api-mw"] {
		t.Fatalf("expected api-* affinity group on same worker, got %v", workerFor)
	}
	if workerFor["modules/db-pg"] != workerFor["modules/db-sqlite"] {
		t.Fatalf("expected db-* affinity group on same worker, got %v", workerFor)
	}
}

func TestAgentStreamJSONLDeltaVsCumulativeAndLiveEvents(t *testing.T) {
	t.Run("codex-json delta turns plus thread.completed summary never double-counts", func(t *testing.T) {
		stream := strings.Join([]string{
			`{"type":"thread.started","thread_id":"thr-1","model":"gpt-6-luna"}`,
			`{"type":"turn.started"}`,
			`{"type":"item.completed","item":{"type":"command_execution","name":"read_file"}}`,
			`{"type":"turn.completed","usage":{"input_tokens":5000,"cached_input_tokens":0,"output_tokens":120}}`,
			`{"type":"turn.started"}`,
			`{"type":"item.completed","item":{"type":"agent_message","text":"=== BEGIN RWIKI ENTRY ===\n---\nkind: module\n---\nBody\n=== END RWIKI ENTRY ==="}}`,
			`{"type":"turn.completed","usage":{"input_tokens":6000,"cached_input_tokens":5900,"output_tokens":300,"reasoning_output_tokens":80}}`,
			`{"type":"thread.completed","total_usage":{"input_tokens":11000,"cached_input_tokens":5900,"output_tokens":420}}`,
		}, "\n")

		var mu sync.Mutex
		var evTypes []string
		p := newAgentStreamParser("codex-json", llm.RequestScope{TaskID: "modules/a", WorkerID: "W1"}, agentStreamCallbacks{
			OnEvent: func(ev observe.Event) {
				mu.Lock()
				evTypes = append(evTypes, ev.Type)
				mu.Unlock()
			},
		})
		p.FeedReader(strings.NewReader(stream))
		res := p.Result()
		if !res.Parsed || res.ObservedModel != "gpt-6-luna" || res.SessionID != "thr-1" {
			t.Fatalf("parsed header mismatch: %+v", res)
		}
		if res.ObservedModelRequests != 2 || res.ObservedToolCalls != 1 {
			t.Fatalf("counts: reqs=%d tools=%d, want 2/1", res.ObservedModelRequests, res.ObservedToolCalls)
		}
		// Must sum ONLY the 2 delta turns (11000/5900/420), NOT add thread.completed again (22000)!
		if res.Usage.PromptTokens != 11000 || res.Usage.CachedTokens != 5900 || res.Usage.CompletionTokens != 420 || res.Usage.ReasoningTokens != 80 || !res.Usage.CacheMeasured {
			t.Fatalf("usage double-counted or wrong: %+v", res.Usage)
		}
		if len(evTypes) < 5 {
			t.Fatalf("expected live streaming events, got %v", evTypes)
		}
	})

	t.Run("codex-json cumulative per-turn snapshots compute exact deltas", func(t *testing.T) {
		stream := strings.Join([]string{
			`{"type":"turn.completed","usage":{"input_tokens":4000,"cached_input_tokens":0,"output_tokens":100,"cumulative":true}}`,
			`{"type":"turn.completed","usage":{"input_tokens":10000,"cached_input_tokens":5800,"output_tokens":350,"cumulative":true}}`,
		}, "\n")
		res := parseAgentOutputDetail("codex-json", []byte(stream))
		if res.Usage.PromptTokens != 10000 || res.Usage.CachedTokens != 5800 || res.Usage.CompletionTokens != 350 {
			t.Fatalf("cumulative snapshot delta mismatch: %+v, want 10000/5800/350", res.Usage)
		}
	})

	t.Run("omp-json message_end plus agent_end snapshot never double-counts and tracks cacheWrite", func(t *testing.T) {
		stream := strings.Join([]string{
			`{"type":"session_start","sessionId":"omp-s1"}`,
			`{"type":"message_end","message":{"role":"assistant","model":"combo/deepseek-v4.1-flash","content":[{"type":"toolCall","name":"read"}],"usage":{"input":1000,"cacheRead":0,"cacheWrite":900,"output":50}}}`,
			`{"type":"message_end","message":{"role":"assistant","model":"combo/deepseek-v4.1-flash","content":[{"type":"text","text":"final answer"}],"usage":{"input":100,"cacheRead":9900,"cacheWrite":0,"output":200}}}`,
			`{"type":"agent_end","message":{"role":"assistant","model":"combo/deepseek-v4.1-flash","content":[{"type":"text","text":"final answer"}],"usage":{"input":1100,"cacheRead":9900,"cacheWrite":900,"output":250}}}`,
		}, "\n")
		res := parseAgentOutputDetail("omp-json", []byte(stream))
		// Native OMP input excludes both cache partitions.
		if res.Usage.PromptTokens != 11900 || res.Usage.CachedTokens != 9900 || res.Usage.CacheWriteTokens != 900 || res.Usage.CompletionTokens != 250 {
			t.Fatalf("omp usage mismatch (possible double-count): %+v", res.Usage)
		}
		if res.ObservedModelRequests != 2 || res.ObservedToolCalls != 1 || res.Text != "final answer" {
			t.Fatalf("omp metadata mismatch: %+v", res)
		}
	})

	t.Run("codex-json without cache fields keeps CacheMeasured false", func(t *testing.T) {
		stream := `{"type":"turn.completed","usage":{"input_tokens":2000,"output_tokens":100}}`
		res := parseAgentOutputDetail("codex-json", []byte(stream))
		if res.Usage.CacheMeasured {
			t.Fatalf("omitted cache field wrongly marked CacheMeasured=true: %+v", res.Usage)
		}
	})
}

func TestColdPrefixGateUnblocksOnSignalAndContextCancel(t *testing.T) {
	gate := newColdPrefixGate(0)
	done := make(chan struct{})
	go func() {
		gate.Wait(context.Background())
		close(done)
	}()
	gate.Release()
	<-done

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	gate2 := newColdPrefixGate(0)
	gate2.Wait(ctx) // returns immediately on canceled ctx
}

func TestAgentLedgerReconcilesSessionUsage(t *testing.T) {
	for _, tc := range []struct{ format, stream string }{
		{"codex-json", `{"type":"turn.completed","turn":{"id":"one"},"usage":{"input_tokens":100,"cached_input_tokens":60,"cache_write_input_tokens":30,"output_tokens":5}}
{"type":"turn.completed","turn":{"id":"one"},"usage":{"input_tokens":100,"cached_input_tokens":60,"cache_write_input_tokens":30,"output_tokens":5}}
{"type":"turn.completed","turn":{"id":"two"},"usage":{"input_tokens":200,"cached_input_tokens":160,"cache_write_input_tokens":30,"output_tokens":20,"cumulative":true}}
{"type":"thread.completed","total_usage":{"input_tokens":100,"cached_input_tokens":60,"output_tokens":5}}`},
		{"omp-json", `{"type":"message_end","message":{"role":"assistant","id":"one","usage":{"input":10,"cacheRead":60,"cacheWrite":30,"output":5}}}
{"type":"message_end","message":{"role":"assistant","id":"one","usage":{"input":10,"cacheRead":60,"cacheWrite":30,"output":5}}}
{"type":"message_end","message":{"role":"assistant","id":"two","usage":{"input":10,"cacheRead":160,"cacheWrite":30,"output":20,"cumulative":true}}}
{"type":"agent_end","message":{"role":"assistant","usage":{"input":10,"cacheRead":60,"cacheWrite":30,"output":5,"cumulative":true}}}`},
		{"agy-json", `{"event":"init","conversation_id":"c1","init":{}}
{"event":"step_update","step_update":{"conversation_id":"c1","step_index":3,"state":"DONE","step_type":"agent_response","usage":{"input_tokens":40,"cache_read_tokens":60,"output_tokens":5}}}
{"event":"step_update","step_update":{"conversation_id":"c1","step_index":3,"state":"DONE","step_type":"agent_response","usage":{"input_tokens":40,"cache_read_tokens":60,"output_tokens":5}}}
{"event":"step_update","step_update":{"conversation_id":"c1","step_index":5,"state":"DONE","step_type":"agent_response","usage":{"input_tokens":0,"cache_read_tokens":100,"output_tokens":15}}}
{"event":"result","result":{"conversation_id":"c1","status":"SUCCESS","response":"ok","usage":{"input_tokens":40,"cache_read_tokens":160,"output_tokens":20}}}`},
	} {
		t.Run(tc.format, func(t *testing.T) {
			r := parseAgentOutputDetail(tc.format, []byte(tc.stream))
			wantWrite := 30
			if tc.format == "agy-json" {
				wantWrite = 0
			}
			if !r.UsageKnown || r.UsagePartial || r.ObservedModelRequests != 2 || r.ObservedModel != "" || r.Usage.PromptTokens != 200 || r.Usage.CachedTokens != 160 || r.Usage.CacheWriteTokens != wantWrite || r.Usage.CompletionTokens != 20 {
				t.Fatalf("ledger: %+v", r)
			}
		})
	}
}

func TestAgentLedgerKeepsIndependentSessionsAcrossInterleavedSnapshots(t *testing.T) {
	stream := `{"type":"turn.completed","thread_id":"a","turn_id":"one","model":"fixture-a","usage":{"input_tokens":100,"cached_input_tokens":40,"output_tokens":10}}
{"type":"turn.completed","thread_id":"b","turn_id":"one","model":"fixture-b","usage":{"input_tokens":200,"cached_input_tokens":60,"output_tokens":20}}
{"type":"thread.completed","thread_id":"a","total_usage":{"input_tokens":100,"cached_input_tokens":40,"output_tokens":10}}`
	r := parseAgentOutputDetail("codex-json", []byte(stream))
	if r.ObservedModel != "" || r.ObservedModelRequests != 2 || r.Usage.PromptTokens != 300 || r.Usage.CachedTokens != 100 || r.Usage.CompletionTokens != 30 {
		t.Fatalf("interleaved sessions: %+v", r)
	}
}

func TestAgentLedgerDoesNotReplayOMPEndMessages(t *testing.T) {
	a := `{"role":"assistant","content":[{"type":"text","text":"answer"}],"usage":{"input":100,"cacheRead":50,"cacheWrite":20,"output":10}}`
	end := `{"type":"agent_end","messages":[` + a + `]}`
	for _, stream := range []string{end, `{"type":"message_end","message":` + a + "}\n" + end} {
		r := parseAgentOutputDetail("omp-json", []byte(stream))
		if r.Text != "answer" || r.ObservedModelRequests != 1 || !r.Usage.CacheWriteReported || r.Usage.PromptTokens != 170 || r.Usage.CompletionTokens != 10 {
			t.Fatalf("OMP end: %+v", r)
		}
	}
}
