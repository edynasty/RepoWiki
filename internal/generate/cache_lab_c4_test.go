package generate

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

// c4Prefix limits inter-task reuse to the complete shared project prefix.
// Partial matches within a different task's prompt are not modelled in C4;
// which of several equal-age tasks fills first cannot change the result.
func c4Prefix(a, b string) int {
	const task = "\nMSG:{\"content\":\"Task\\n"
	aPrefix, aTask, ok := strings.Cut(a, task)
	if !ok {
		return 0
	}
	bPrefix, bTask, ok := strings.Cut(b, task)
	if !ok || aPrefix != bPrefix {
		return 0
	}
	aLine, _, _ := strings.Cut(aTask, "\n")
	bLine, _, _ := strings.Cut(bTask, "\n")
	if aLine == bLine {
		return commonPrefixBytes(a, b)
	}
	return len(aPrefix) + 1 // include the project message's terminating newline
}

// c4Barrier counts participants, not time. The first cold lookups reach it
// after reading the empty cache; E's other workers reach it via the parked
// event. No request can populate the cache before everyone is accounted for.
func c4Barrier(workers int) (arrive func(), ready <-chan struct{}) {
	var arrived atomic.Int32
	done := make(chan struct{})
	return func() {
		if arrived.Add(1) == int32(workers) {
			close(done)
		}
	}, done
}

func c4Bus(parked func()) *observe.Bus {
	bus := observe.NewBus(observe.BusDefaults{})
	bus.Subscribe(observe.SinkFunc(func(ev observe.Event) {
		if ev.Type == observe.EventWorkerIdle && ev.Status == "waiting_cold_prefix" {
			parked()
		}
	}))
	return bus
}

func c4Ready(ctx context.Context, ready <-chan struct{}) bool {
	select {
	case <-ready:
		return true
	case <-ctx.Done():
		return false
	}
}

func runC4Comparison(t *testing.T) {
	t.Helper()
	// Four equal affinity groups give every worker a first task before any
	// work stealing, so the cold cohort's token denominator is stable too.
	mods := []string{"api-auth", "api-router", "rate-check", "rate-limit", "store-index", "store-kv", "ui-render", "ui-theme"}
	ids := make([]string, len(mods))
	for i, mod := range mods {
		ids[i] = "modules/" + mod
	}
	var reference []string
	for _, arm := range []struct {
		name, strategy string
		workers, cold  int
	}{
		{"A", ScheduleIndependent, 4, 4},
		{"B", ScheduleModuleGroup, 4, 4},
		{"D", SchedulePrefixAffinity, 1, 1},
		{"E", SchedulePrefixAffinity, 4, 1},
	} {
		t.Run(arm.name, func(t *testing.T) {
			testenv.Isolate(t)
			e := testenv.Open(t, multiModuleProject(t, mods...))
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			arrive, ready := c4Barrier(arm.workers)
			wire := make(chan string, 3*len(ids))
			var cold, parked atomic.Int32
			bus := c4Bus(func() { parked.Add(1); arrive() })
			srv := newMockCacheServer(t, llm.ProtocolOpenAIChat, 64, 64, 0, 0, standardLabHandler(llm.ProtocolOpenAIChat, 2), func(s *mockCacheServer) {
				s.matchPrefix = c4Prefix
				s.beforeFill = func(ctx context.Context, body map[string]any, cached int, _ http.ResponseWriter) bool {
					data, err := json.Marshal(body)
					if err != nil {
						t.Error(err)
						return false
					}
					select {
					case wire <- fmt.Sprintf("%x", sha256.Sum256(data)):
					default:
						t.Error("unexpected extra C4 request")
						return false
					}
					if cached == 0 {
						cold.Add(1)
						arrive()
					}
					return c4Ready(ctx, ready)
				}
			})
			rep := runLabWithServer(t, ctx, e, srv, llm.Budget{MaxRequests: 3 * len(ids)}, Options{
				Strategy: arm.strategy, Concurrency: arm.workers, Only: ids, Observer: bus, ColdStartStaggerTimeout: time.Hour,
			})
			var requests []llm.RequestRecord
			if rep.Breakdown != nil {
				requests = rep.Breakdown.Requests
			}
			logLabLedger(t, "C4 "+arm.name, rep.Stats, requests)
			logC4Sample(t, arm.name, rep.Stats, requests)
			t.Logf("C4 cost %s: %s %.9f", arm.name, rep.Cost.Basis, rep.Cost.TotalCost)
			if ctx.Err() != nil || rep.Published != len(ids) || rep.Stats.HTTPAttempts != 3*len(ids) || rep.Stats.CacheMeasuredRequests != 3*len(ids) {
				t.Fatalf("C4 did not complete all tasks and measured requests: context=%v tasks=%+v stats=%+v", ctx.Err(), rep.Tasks, rep.Stats)
			}
			if int(cold.Load()) != arm.cold || int(parked.Load()) != arm.workers-arm.cold || rep.Stats.ColdDispatches != arm.cold || rep.Stats.OverlappingCold != arm.cold-1 {
				t.Fatalf("cold lookups=%d parked=%d; dispatches=%d overlapping=%d; want %d/%d/%d/%d", cold.Load(), parked.Load(), rep.Stats.ColdDispatches, rep.Stats.OverlappingCold, arm.cold, arm.workers-arm.cold, arm.cold, arm.cold-1)
			}
			var got []string
			for len(wire) > 0 {
				got = append(got, <-wire)
			}
			slices.Sort(got)
			if reference == nil {
				reference = got
			} else if !slices.Equal(got, reference) {
				t.Fatalf("request multiset differs from A:\ngot  %v\nwant %v", got, reference)
			}
			t.Logf("C4 wire %s: %x", arm.name, sha256.Sum256([]byte(strings.Join(got, "\n"))))
		})
	}
}

func logC4Sample(t *testing.T, arm string, st llm.Stats, rs []llm.RequestRecord) {
	t.Helper()
	t.Logf("C4 sample %s: http=%d measured=%d failed=%d input=%d read=%d write=%d output=%d uncached=%d cold=%d overlap=%d", arm, st.HTTPAttempts, st.CacheMeasuredRequests, st.Failed, st.PromptTokens, st.CachedTokens, st.CacheWriteTokens, st.CompletionTokens, st.UncachedInputTokens, st.ColdDispatches, st.OverlappingCold)
	for _, r := range rs {
		line, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("C4 ledger %s: %s", arm, line)
	}
}

func TestColdPrefixWaitersReleaseOnCancellationFailureAndBudgetDenial(t *testing.T) {
	for _, outcome := range []string{"cancel", "http-rejection", "budget-denial"} {
		t.Run(outcome, func(t *testing.T) {
			testenv.Isolate(t)
			e := testenv.Open(t, multiModuleProject(t))
			watchdog, stop := context.WithTimeout(t.Context(), 10*time.Second)
			defer stop()
			ctx, cancel := context.WithCancel(watchdog)
			defer cancel()
			parked := make(chan struct{})
			bus := c4Bus(func() { close(parked) })
			var arrivals atomic.Int32
			srv := newMockCacheServer(t, llm.ProtocolOpenAIChat, 64, 64, 0, 0, standardLabHandler(llm.ProtocolOpenAIChat, 1), func(s *mockCacheServer) {
				s.beforeFill = func(ctx context.Context, _ map[string]any, cached int, w http.ResponseWriter) bool {
					n := arrivals.Add(1)
					if n != 1 {
						if n == 2 && cached != 0 {
							t.Errorf("request after failed fill unexpectedly read %d cached tokens", cached)
						}
						return true
					}
					if !c4Ready(ctx, parked) {
						return false
					}
					if outcome == "cancel" {
						cancel()
						<-ctx.Done() // let cancellation reach HTTP before returning
					} else if outcome == "http-rejection" {
						http.Error(w, "fixture rejection", http.StatusBadRequest)
					}
					return false
				}
			})
			budget := llm.Budget{}
			if outcome == "budget-denial" {
				budget.MaxTokens = 1 // admission fails without an HTTP attempt to settle
			}
			rep := runLabWithServer(t, ctx, e, srv, budget, Options{
				Concurrency: 2, Only: []string{"modules/api-auth", "modules/store-kv"}, Observer: bus, ColdStartStaggerTimeout: time.Hour,
			})
			if watchdog.Err() != nil || !c4Ready(watchdog, parked) {
				t.Fatal("sibling was not parked or did not exit before the watchdog")
			}
			wantAttempts, wantPublished, wantStopped := 0, 0, "budget exhausted"
			if outcome == "cancel" {
				wantAttempts, wantStopped = 1, "interrupted"
			} else if outcome == "http-rejection" {
				wantAttempts, wantPublished, wantStopped = 3, 1, ""
			}
			if int(arrivals.Load()) != wantAttempts || rep.Stats.HTTPAttempts != wantAttempts || rep.Published != wantPublished || rep.Stopped != wantStopped || rep.Failed != 1 {
				t.Fatalf("unexpected run outcome: arrivals=%d published=%d failed=%d stopped=%q tasks=%+v", arrivals.Load(), rep.Published, rep.Failed, rep.Stopped, rep.Tasks)
			}
		})
	}
}
