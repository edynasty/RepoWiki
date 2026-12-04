package llm

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// With usage missing, admitting another request cannot assume the output
// allowance of the first successful request went entirely unused.
func TestIndependentMeterRetainsUnknownOutputCost(t *testing.T) {
	for _, proto := range []string{ProtocolOpenAIChat, ProtocolOpenAIResponses} {
		t.Run(proto, func(t *testing.T) {
			const output = 80
			wire := `{"choices":[{"message":{"role":"assistant","content":"valid answer"},"finish_reason":"stop"}]}`
			if proto == ProtocolOpenAIResponses {
				wire = `{"status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"valid answer"}]}]}`
			}
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				hits.Add(1)
				fmt.Fprint(w, wire)
			}))
			defer srv.Close()
			cfg := Config{BaseURL: srv.URL, Protocol: proto, Model: "fixture", MaxOutputTokens: output, MaxAttempts: 1, ContextTokens: 280}
			req := Request{Messages: []Message{{Role: "user", Content: "q"}}}
			probe := NewClient(cfg, NewMeter(Budget{}))
			input, err := probe.EstimateRequest(req)
			if err != nil {
				t.Fatal(err)
			}
			limit := input*2 + output
			m := NewMeter(Budget{MaxTokens: limit})
			c := NewClient(cfg, m)
			if _, err := c.Complete(context.Background(), req); err != nil {
				t.Fatal(err)
			}
			_, err = c.Complete(context.Background(), req)
			s := m.Stats()
			t.Logf("input=%d output allowance=%d cap=%d requests observed=%d charged tokens=%d enforced=%t", input, output, limit, hits.Load(), s.Total(), s.TokenBudgetEnforced)
			if s.TokenBudgetEnforced && (!errors.Is(err, ErrBudget) || hits.Load() != 1) {
				t.Fatal("second request was admitted while first completion usage was unknown, yet the run reports an enforced cap")
			}
			if !errors.Is(err, ErrBudget) || hits.Load() != 1 || s.Total() != input+output || s.UsageMissing != 1 || !s.Estimated || !s.TokenBudgetEnforced {
				t.Fatalf("want one usable response with the full allowance charged: hits=%d err=%v stats=%+v", hits.Load(), err, s)
			}
		})
	}
}

func TestIndependentMeterUsagePresenceAndUncertainSettlement(t *testing.T) {
	for _, proto := range []string{ProtocolOpenAIChat, ProtocolOpenAIResponses} {
		t.Run(proto, func(t *testing.T) {
			input, output := "prompt_tokens", "completion_tokens"
			if proto == ProtocolOpenAIResponses {
				input, output = "input_tokens", "output_tokens"
			}
			for _, tc := range []struct {
				name, usage                 string
				allowance, missing, partial int
				blocked                     bool
			}{
				{"null", `null`, 80, 1, 0, false},
				{"empty", `{}`, 80, 1, 0, false},
				{"input only", fmt.Sprintf(`{%q:1}`, input), 80, 0, 1, false},
				{"output only with explicit zero", fmt.Sprintf(`{%q:0}`, output), 80, 0, 1, false},
				{"actual zero", fmt.Sprintf(`{%q:0,%q:0,"total_tokens":0}`, input, output), 80, 0, 0, false},
				{"no output cap", `null`, 0, 1, 0, true},
				{"reported excess", `{"total_tokens":10000}`, 80, 0, 1, true},
			} {
				t.Run(tc.name, func(t *testing.T) {
					wire := responseJSON(proto, "done", nil)
					i := strings.LastIndex(wire, `"usage":`)
					wire = wire[:i] + `"usage":` + tc.usage + "}"
					var hits atomic.Int32
					srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
						hits.Add(1)
						fmt.Fprint(w, wire)
					}))
					defer srv.Close()
					m := NewMeter(Budget{MaxTokens: 20000})
					c := NewClient(Config{BaseURL: srv.URL, Protocol: proto, Model: "fixture", MaxOutputTokens: tc.allowance}, m)
					req := Request{Messages: []Message{{Role: "user", Content: "q"}}}
					n, err := c.EstimateRequest(req)
					if err != nil {
						t.Fatal(err)
					}
					if _, err := c.Complete(context.Background(), req); err != nil {
						t.Fatal(err)
					}
					s := m.Stats()
					if hits.Load() != 1 || s.UsageMissing != tc.missing || s.UsagePartial != tc.partial || s.BudgetUncertain != tc.blocked || s.TokenBudgetEnforced == tc.blocked {
						t.Fatalf("settlement: hits=%d stats=%+v", hits.Load(), s)
					}
					switch {
					case tc.missing+tc.partial == 0:
						if s.Total() != 0 || s.TokenMetering != MeteringExact {
							t.Fatalf("explicit zero was not exact: %+v", s)
						}
					case s.Total() < n+tc.allowance || s.TokenMetering != MeteringEstimated:
						t.Fatalf("estimated charge did not cover the allowance: %+v", s)
					}
					_, err = c.Complete(context.Background(), req)
					if tc.blocked {
						if !errors.Is(err, ErrBudget) || hits.Load() != 1 {
							t.Fatalf("uncertain budget sent again: hits=%d err=%v", hits.Load(), err)
						}
					} else if err != nil || hits.Load() != 2 {
						t.Fatalf("known remaining allowance was not usable: hits=%d err=%v", hits.Load(), err)
					}
				})
			}
		})
	}
}

func TestIndependentMeterUncertainFailureUsesReservation(t *testing.T) {
	for _, proto := range []string{ProtocolOpenAIChat, ProtocolOpenAIResponses} {
		t.Run(proto, func(t *testing.T) {
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if hits.Add(1) == 1 {
					http.Error(w, "upstream status unknown", http.StatusBadGateway)
					return
				}
				fmt.Fprint(w, responseJSON(proto, "done", nil))
			}))
			defer srv.Close()
			const output = 80
			cfg := Config{BaseURL: srv.URL, Protocol: proto, Model: "fixture", MaxOutputTokens: output}
			req := Request{Messages: []Message{{Role: "user", Content: "q"}}}
			n, err := NewClient(cfg, nil).EstimateRequest(req)
			if err != nil {
				t.Fatal(err)
			}
			m := NewMeter(Budget{MaxTokens: n + output})
			c := NewClient(cfg, m)
			c.sleep = func(context.Context, time.Duration) error { return nil }
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if _, err := c.Complete(ctx, req); !errors.Is(err, context.Canceled) || m.Stats().Requests != 0 {
				t.Fatalf("pre-cancelled call touched accounting: %v %+v", err, m.Stats())
			}
			if _, err := c.Complete(context.Background(), req); !errors.Is(err, ErrBudget) {
				t.Fatalf("retry should not be admitted after uncertain failure spent the allowance: %v", err)
			}
			s := m.Stats()
			if hits.Load() != 1 || s.Failed != 1 || s.UsageUnknownFailures != 1 || s.Total() != n+output {
				t.Fatalf("failed attempt settled incorrectly: hits=%d stats=%+v", hits.Load(), s)
			}
		})
	}
}
