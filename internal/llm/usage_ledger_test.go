package llm

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLedgerUsesReportedInputOnlyForCoverage(t *testing.T) {
	for _, protocol := range []string{ProtocolOpenAIChat, ProtocolOpenAIResponses} {
		t.Run(protocol, func(t *testing.T) {
			chat := []string{
				`{"prompt_tokens":100,"completion_tokens":10,"prompt_tokens_details":{"cached_tokens":80}}`,
				`{"prompt_tokens":200,"completion_tokens":10,"cache_creation_input_tokens":30}`,
				`{"prompt_tokens":300,"completion_tokens":10,"prompt_cache_miss_tokens":300}`,
				`{"prompt_tokens":400,"completion_tokens":10,"prompt_tokens_details":{"cached_tokens":100},"prompt_cache_hit_tokens":90}`,
				`{"prompt_tokens":500,"completion_tokens":10,"prompt_cache_hit_tokens":499,"prompt_cache_miss_tokens":20}`,
				`{"completion_tokens":10,"prompt_tokens_details":{"cached_tokens":0}}`,
			}
			responses := []string{
				`{"input_tokens":100,"output_tokens":10,"input_tokens_details":{"cached_tokens":80}}`,
				`{"input_tokens":200,"output_tokens":10,"cache_creation_input_tokens":30}`,
				`{"input_tokens":300,"output_tokens":10,"prompt_cache_miss_tokens":300}`,
				`{"input_tokens":400,"output_tokens":10,"input_tokens_details":{"cached_tokens":100},"prompt_cache_hit_tokens":90}`,
				`{"input_tokens":500,"output_tokens":10,"prompt_cache_hit_tokens":499,"prompt_cache_miss_tokens":20}`,
				`{"output_tokens":10,"input_tokens_details":{"cached_tokens":0}}`,
			}
			meter := NewMeter(Budget{})
			scope := RequestScope{TaskID: "task", SessionID: "session", WorkerID: "worker"}
			for i := range chat {
				if err := meter.Begin(1024, 64); err != nil {
					t.Fatal(err)
				}
				var r *Response
				var err error
				if protocol == ProtocolOpenAIChat {
					r, err = parseChatPayload([]byte(`{"choices":[{"message":{"content":"ok"}}],"usage":` + chat[i] + `}`))
				} else {
					r, err = parseResponsesPayload([]byte(`{"output_text":"ok","usage":` + responses[i] + `}`))
				}
				if err != nil {
					t.Fatal(err)
				}
				meter.EndWithScope(scope, r.Usage, 1024, 64)
			}
			st := meter.Stats()
			if st.CacheMeasuredRequests != 1 || st.CacheTelemetryCoverage != 16.67 || st.CacheInputTokenCoverage == nil || *st.CacheInputTokenCoverage != 6.67 || st.CacheAnomalies != 2 || st.CacheWriteTokens != 30 || st.OverallCacheHitRate != nil || st.MeasuredCacheHitRate == nil || *st.MeasuredCacheHitRate != 80 {
				t.Fatalf("mixed sample: %+v", st)
			}
			if st.PromptTokens != 2524 || st.CompletionTokens != 114 || st.UsagePartial != 1 {
				t.Fatalf("budget settlement: %+v", st)
			}
			sc := meter.Breakdown().Tasks[0]
			if sc.CacheInputTokenCoverage == nil || *sc.CacheInputTokenCoverage != *st.CacheInputTokenCoverage || sc.CacheTelemetry != CacheTelemetryPartial {
				t.Fatalf("scoped sample: %+v", sc)
			}
		})
	}
}

func TestLedgerOneRecordPerHTTPAttempt(t *testing.T) {
	for _, code := range []int{http.StatusBadRequest, http.StatusBadGateway} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(code)
			io.WriteString(w, "fixture")
		}))
		m := NewMeter(Budget{MaxTokens: 10000})
		c := NewClient(Config{BaseURL: s.URL, Model: "fixture", MaxAttempts: 1, MaxOutputTokens: 64}, m)
		scope := RequestScope{TaskID: "task", SessionID: "session", WorkerID: "worker", RequestID: "test-attempt"}
		_, err := c.Complete(context.Background(), Request{Scope: scope, Messages: []Message{{Role: "user", Content: "test"}}})
		s.Close()
		if err == nil {
			t.Fatalf("HTTP %d accepted", code)
		}
		st, bd := m.Stats(), m.Breakdown()
		if st.Requests != 1 || st.Failed != 1 || len(bd.Requests) != 1 || bd.Requests[0].RequestID != scope.RequestID || !bd.Requests[0].Failed {
			t.Fatalf("HTTP %d run ledger: %+v / %+v", code, st, bd.Requests)
		}
		for _, sc := range []ScopeStats{bd.Tasks[0], bd.Sessions[0], bd.Workers[0]} {
			if sc.Requests != 1 || sc.Failed != 1 || sc.PromptTokens != st.PromptTokens || sc.CompletionTokens != st.CompletionTokens {
				t.Fatalf("HTTP %d scope ledger: %+v", code, sc)
			}
		}
	}
}

func TestLedgerClassifiesAtDispatchNotAtSettlement(t *testing.T) {
	m := NewMeter(Budget{})
	now := time.Unix(0, 0)
	m.SetClock(func() time.Time { return now })
	m.SetCacheTTL(time.Minute)
	dispatch := func(task, id string) RequestScope {
		t.Helper()
		s := RequestScope{TaskID: task, RequestID: id, PrefixFamily: "family"}
		if err := m.Dispatch(&s, 100, 10); err != nil {
			t.Fatal(err)
		}
		return s
	}
	settle := func(s RequestScope) bool {
		return m.EndWithScope(s, Usage{PromptTokens: 100, CacheMeasured: true}, 100, 10)
	}
	a := dispatch("task-a", "a")
	b := dispatch("task-b", "b")
	if !settle(b) || !settle(a) || settle(dispatch("task-b", "c")) {
		t.Fatal("expected two overlapping cold dispatches, then one warm cohort")
	}
	now = now.Add(time.Minute)
	m.failUnknownWithScope(dispatch("task-c", "d"), 100, 10)
	if !settle(dispatch("task-c", "e")) {
		t.Fatal("an uncertain failure at TTL expiry cannot warm the cohort")
	}
	st, records := m.Stats(), m.Breakdown().Requests
	if st.ColdDispatches != 4 || st.OverlappingCold != 1 || st.FirstTaskDispatches != 3 || st.HotPromptTokens != 100 || len(records) != 5 || !records[0].OverlappingCold || !records[0].FirstForTask || !records[3].Failed || records[4].FirstForTask {
		t.Fatalf("dispatch ledger: %+v / %+v", st, records)
	}
}
