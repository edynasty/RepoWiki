package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestEvaluationGateStopsOnUnreportedUsageAndDisablesRetries(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		usage   string
		blocked bool
	}{
		{"rate_limit_no_retry", 429, "", false},
		{"uncertain_failure_no_retry", 502, "", true},
		{"missing", 200, `null`, true},
		{"partial", 200, `{"prompt_tokens":100,"prompt_cache_hit_tokens":0}`, true},
		{"cache_unreported", 200, `{"prompt_tokens":100,"completion_tokens":20}`, true},
		{"cache_inconsistent", 200, `{"prompt_tokens":100,"completion_tokens":20,"prompt_cache_hit_tokens":99,"prompt_cache_miss_tokens":50}`, true},
		{"output_exceeds_cap", 200, `{"prompt_tokens":100,"completion_tokens":8193,"prompt_cache_hit_tokens":0}`, true},
		{"explicit_zero_available", 200, `{"prompt_tokens":100,"completion_tokens":20,"prompt_cache_hit_tokens":0}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				var body struct {
					Max int `json:"max_tokens"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Max != 8192 {
					t.Errorf("wire output cap = %d, decode = %v", body.Max, err)
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, completion("ack", "", tc.usage))
			}))
			defer srv.Close()
			m := NewMeter(Budget{MaxRequests: 25, MaxTokens: 450_000, RequireReportedUsage: true})
			config := Config{BaseURL: srv.URL, MaxAttempts: 1, MaxOutputTokens: 8192, Model: "fixture"}
			req := Request{Messages: []Message{{Role: "user", Content: "fixture"}}}
			_, err := NewClient(config, m).Complete(context.Background(), req)
			if (err != nil) != (tc.status != 200) || hits.Load() != 1 || m.Stats().BudgetUncertain != tc.blocked {
				t.Fatalf("first attempt: err=%v hits=%d stats=%+v", err, hits.Load(), m.Stats())
			}
			// A new phase sharing the same meter must not clear a sticky stop.
			_, err = NewClient(config, m).Complete(context.Background(), req)
			if tc.blocked {
				if !errors.Is(err, ErrBudget) || hits.Load() != 1 || m.Stats().HTTPAttempts != 1 || !m.Exhausted() {
					t.Fatalf("uncertain settlement admitted another attempt: err=%v hits=%d %+v", err, hits.Load(), m.Stats())
				}
			} else if hits.Load() != 2 || m.Stats().HTTPAttempts != 2 {
				t.Fatalf("second phase did not share the ledger: err=%v hits=%d %+v", err, hits.Load(), m.Stats())
			}
		})
	}
}
