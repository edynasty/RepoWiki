package generate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/testenv"
	"github.com/edynasty/RepoWiki/internal/userconfig"
)

// Contract D (FINAL-04) end-to-end: reproduces Sol's context_tokens=280
// dual-protocol case through NewModelExecutorFromProfile + generate.Run, plus
// over-budget repair rejection and legal-budget completion with wire-level
// request assertions on the Mock Server.
func TestContractDModelExecutorRequestAdmission(t *testing.T) {
	protocols := []string{llm.ProtocolOpenAIChat, llm.ProtocolOpenAIResponses}

	t.Run("context_tokens 280 blocks initial request on both protocols with zero HTTP calls", func(t *testing.T) {
		for _, proto := range protocols {
			t.Run(proto, func(t *testing.T) {
				testenv.Isolate(t)
				e := testenv.Open(t, sampleProject(t))

				var hits atomic.Int32
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					hits.Add(1)
					http.Error(w, "must never be called when initial request exceeds context_tokens", 500)
				}))
				t.Cleanup(srv.Close)

				meter := llm.NewMeter(llm.Budget{MaxRequests: 10, MaxTokens: 50000})
				prof := userconfig.ExecutorProfile{
					Type:          userconfig.ExecutorAPI,
					Protocol:      proto,
					BaseURL:       srv.URL,
					Model:         "stub-model",
					ContextTokens: 280,
					MaxSteps:      4,
				}
				exec, err := NewModelExecutorFromProfile("test", prof, meter, e.Root, nil, "en")
				if err != nil {
					t.Fatalf("NewModelExecutorFromProfile: %v", err)
				}

				rep, err := Run(context.Background(), e, Options{
					Executor:    exec,
					Only:        []string{"modules/alpha"},
					Concurrency: 1,
					Repairs:     1,
				})
				if err != nil {
					t.Fatalf("Run returned top-level err = %v, want task failure report", err)
				}
				if hits.Load() != 0 {
					t.Fatalf("Mock Server received %d HTTP requests under context_tokens=280 (%s), want 0", hits.Load(), proto)
				}
				if len(rep.Tasks) != 1 {
					t.Fatalf("tasks = %d, want 1", len(rep.Tasks))
				}
				tr := rep.Tasks[0]
				if tr.Status != StatusFailed {
					t.Fatalf("task status = %q, want %q", tr.Status, StatusFailed)
				}
				if !strings.Contains(tr.Error, llm.ErrContextBudget.Error()) {
					t.Fatalf("task error = %q, want %q", tr.Error, llm.ErrContextBudget.Error())
				}
				// Error must never leak system prompt or repository source content.
				for _, forbidden := range []string{"package alpha", "You are", "read_file", "modules/alpha"} {
					if strings.Contains(tr.Error, forbidden) {
						t.Fatalf("task error leaked %q: %s", forbidden, tr.Error)
					}
				}
				if rep.Stats.Requests != 0 || rep.Stats.Failed != 0 || rep.Stats.Total() != 0 {
					t.Fatalf("meter charged rejected admission: %+v", rep.Stats)
				}
				if e.Store.Exists("modules/alpha") {
					t.Fatal("entry was published despite rejected initial request")
				}
			})
		}
	})

	t.Run("over-budget repair request is blocked before dispatch while legal budget publishes cleanly", func(t *testing.T) {
		for _, proto := range protocols {
			t.Run(proto, func(t *testing.T) {
				testenv.Isolate(t)
				e := testenv.Open(t, sampleProject(t))

				// First measure exact initial request size for this protocol so we can
				// choose a tight budget that allows step 1 (invalid draft) but rejects
				// the follow-up RepairPrompt request before HTTP dispatch.
				probeClient := llm.NewClient(llm.Config{Protocol: proto, BaseURL: "http://127.0.0.1:1", Model: "stub-model"}, llm.NewMeter(llm.Budget{}))
				p, err := e.Plan(context.Background(), false)
				if err != nil {
					t.Fatal(err)
				}
				var alphaTask = p.Tasks[0]
				for _, task := range p.Tasks {
					if task.ID == "modules/alpha" {
						alphaTask = task
						break
					}
				}
				reqObj := &Request{
					Project:        e.P.Name(),
					Language:       e.P.Config.Language,
					Task:           alphaTask,
					ReadHints:      buildReadHints(e.Root, alphaTask.Read, maxReadLines),
					IgnoreSummary:  e.Root.Policy.PromptSummary(),
					ProjectContext: buildStableProjectContext(p, nil),
				}
				var specs []llm.ToolSpec
				for _, tl := range Tools(e.Root, &ReadLog{}, nil) {
					var s llm.ToolSpec
					s.Type = "function"
					s.Function.Name = tl.Name
					s.Function.Description = tl.Description
					s.Function.Parameters = json.RawMessage(tl.Parameters)
					specs = append(specs, s)
				}
				specs = llm.CanonicalToolSpecs(specs)
				initEst, err := probeClient.EstimateRequest(llm.Request{
					Messages: []llm.Message{
						{Role: "system", Content: SystemPrompt()},
						{Role: "user", Content: ProjectContextPrompt(reqObj)},
						{Role: "user", Content: TaskPrompt(reqObj)},
					},
					Tools: specs,
				})
				if err != nil {
					t.Fatal(err)
				}

				tightBudget := initEst + 20 // fits initial draft, NOT initial + draft + RepairPrompt
				var hits atomic.Int32
				var maxObserved atomic.Int64

				writeResp := func(w http.ResponseWriter, text string, calls [][3]string) {
					w.Header().Set("Content-Type", "application/json")
					if proto == llm.ProtocolOpenAIResponses {
						var items []string
						if text != "" {
							tb, _ := json.Marshal(text)
							items = append(items, fmt.Sprintf(`{"type":"message","role":"assistant","content":[{"type":"output_text","text":%s}]}`, tb))
						}
						for _, c := range calls {
							ab, _ := json.Marshal(c[2])
							items = append(items, fmt.Sprintf(`{"type":"function_call","call_id":%q,"name":%q,"arguments":%s}`, c[0], c[1], ab))
						}
						fmt.Fprintf(w, `{"id":"r","status":"completed","output":[%s],"usage":{"input_tokens":50,"output_tokens":20,"total_tokens":70}}`, strings.Join(items, ","))
						return
					}
					var tcJSON string
					if len(calls) > 0 {
						var items []string
						for _, c := range calls {
							ab, _ := json.Marshal(c[2])
							items = append(items, fmt.Sprintf(`{"id":%q,"type":"function","function":{"name":%q,"arguments":%s}}`, c[0], c[1], ab))
						}
						tcJSON = "[" + strings.Join(items, ",") + "]"
					}
					writeCompletion(w, text, tcJSON)
				}

				// Subcase 1: Repair exceeds tightBudget -> 0 repair requests dispatched.
				srvRepair := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					body, _ := io.ReadAll(r.Body)
					est := int64(llm.EstimateRequestTokens(body))
					if est > maxObserved.Load() {
						maxObserved.Store(est)
					}
					n := hits.Add(1)
					if n == 1 {
						// Invalid draft (no markers) triggers validation error & Repair().
						writeResp(w, "invalid draft missing markers", nil)
						return
					}
					http.Error(w, "repair request should have been rejected locally before dispatch", 500)
				}))
				t.Cleanup(srvRepair.Close)

				meterRepair := llm.NewMeter(llm.Budget{MaxRequests: 10, MaxTokens: 50000})
				execRepair, err := NewModelExecutorFromProfile("tight", userconfig.ExecutorProfile{
					Type:          userconfig.ExecutorAPI,
					Protocol:      proto,
					BaseURL:       srvRepair.URL,
					Model:         "stub-model",
					ContextTokens: tightBudget,
					MaxSteps:      4,
				}, meterRepair, e.Root, nil, "en")
				if err != nil {
					t.Fatal(err)
				}
				rep, err := Run(context.Background(), e, Options{
					Executor:    execRepair,
					Only:        []string{"modules/alpha"},
					Concurrency: 1,
					Repairs:     1,
				})
				if err != nil {
					t.Fatal(err)
				}
				if hits.Load() != 1 {
					t.Fatalf("Mock Server received %d requests, want 1 (over-budget repair must not be sent)", hits.Load())
				}
				if int(maxObserved.Load()) > tightBudget {
					t.Fatalf("Mock Server saw estimate %d > tightBudget %d", maxObserved.Load(), tightBudget)
				}
				if rep.Tasks[0].Status != StatusFailed || !strings.Contains(rep.Tasks[0].Error, llm.ErrContextBudget.Error()) {
					t.Fatalf("task = %+v, want StatusFailed with ErrContextBudget", rep.Tasks[0])
				}
				if rep.Stats.Requests != 1 || rep.Stats.Failed != 0 {
					t.Fatalf("meter = %+v, want Requests=1 Failed=0", rep.Stats)
				}

				// Subcase 2: Legal budget -> tool read + draft succeeds & publishes cleanly
				// with every single wire request <= legalBudget.
				legalBudget := initEst + 1200
				var legalHits atomic.Int32
				var overBudgetSeen atomic.Bool
				srvLegal := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					body, _ := io.ReadAll(r.Body)
					if llm.EstimateRequestTokens(body) > legalBudget {
						overBudgetSeen.Store(true)
						http.Error(w, "exceeded legalBudget", 400)
						return
					}
					n := legalHits.Add(1)
					if n == 1 {
						args, _ := json.Marshal(map[string]any{"path": "internal/alpha/alpha.go", "start_line": 1, "end_line": 10})
						writeResp(w, "", [][3]string{{"call_1", "read_file", string(args)}})
						return
					}
					writeResp(w, entryFor("modules/alpha", "module", "internal/alpha/alpha.go"), nil)
				}))
				t.Cleanup(srvLegal.Close)

				execLegal, err := NewModelExecutorFromProfile("legal", userconfig.ExecutorProfile{
					Type:          userconfig.ExecutorAPI,
					Protocol:      proto,
					BaseURL:       srvLegal.URL,
					Model:         "stub-model",
					ContextTokens: legalBudget,
					MaxSteps:      4,
				}, llm.NewMeter(llm.Budget{}), e.Root, nil, "en")
				if err != nil {
					t.Fatal(err)
				}
				repLegal, err := Run(context.Background(), e, Options{
					Executor:    execLegal,
					Only:        []string{"modules/alpha"},
					Concurrency: 1,
				})
				if err != nil {
					t.Fatal(err)
				}
				if overBudgetSeen.Load() {
					t.Fatalf("legal run sent a request exceeding legalBudget=%d", legalBudget)
				}
				if legalHits.Load() != 2 {
					t.Fatalf("legal run sent %d requests, want 2", legalHits.Load())
				}
				if repLegal.Tasks[0].Status != StatusPublished || !e.Store.Exists("modules/alpha") {
					t.Fatalf("legal run failed to publish: %+v", repLegal.Tasks[0])
				}
				if errors.Is(err, llm.ErrContextBudget) {
					t.Fatal("unexpected ErrContextBudget on legal run")
				}
			})
		}
	})
}
