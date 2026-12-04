package generate

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/testenv"
	"github.com/edynasty/RepoWiki/internal/userconfig"
)

func TestEvaluationGateSharesAttemptsAcrossGenerateAndUpdate(t *testing.T) {
	for _, cap := range []int{5, 6} {
		t.Run(fmt.Sprint(cap), func(t *testing.T) {
			testenv.Isolate(t)
			dir := multiModuleProject(t)
			e := testenv.Open(t, dir)
			const proto = llm.ProtocolOpenAIChat
			srv := newMockCacheServer(t, proto, 64, 64, 0, 0, standardLabHandler(proto, 1))
			meter := llm.NewMeter(llm.Budget{MaxRequests: cap, MaxTokens: 450_000, RequireReportedUsage: true})
			m, err := NewModelExecutorFromProfile("fixture", userconfig.ExecutorProfile{Type: userconfig.ExecutorAPI, Protocol: proto, BaseURL: srv.URL(), Model: "deepseek-v4.1-flash"}, meter, e.Root, nil, "en")
			if err != nil {
				t.Fatal(err)
			}
			// Evaluate one HTTP attempt per request with the existing client
			// and retain the same ledger through both generation phases.
			m.Client = llm.NewClient(llm.Config{BaseURL: srv.URL(), Model: "deepseek-v4.1-flash", MaxAttempts: 1, MaxOutputTokens: 8192, ContextTokens: 64000}, meter)
			only := []string{"modules/api-auth", "modules/api-router"}
			ctx := context.Background()
			rep, err := Run(ctx, e, Options{Executor: m, Operation: "generate", Only: only, Concurrency: 2, Repairs: -1})
			if err != nil || rep.Published != 2 || srv.reqCount.Load() != 4 {
				t.Fatalf("generate: %+v; %v", rep, err)
			}
			const source = "internal/api-auth/api_auth.go"
			data, err := os.ReadFile(filepath.Join(dir, source))
			if err != nil {
				t.Fatal(err)
			}
			testenv.Write(t, dir, map[string]string{source: strings.Replace(string(data), "return x + 0 }", "return x + 999 }", 1)})
			testenv.Git(t, dir, "add", source)
			testenv.Git(t, dir, "commit", "-qm", "fixture: change a cited operation")
			e.Reset()
			upd, err := Run(ctx, e, Options{Executor: m, Operation: "update", Only: only, Actions: map[string]bool{"refresh": true}, Concurrency: 2, Repairs: -1})
			if err != nil || upd.Planned != 1 || int(srv.reqCount.Load()) != cap || meter.Stats().HTTPAttempts != cap || meter.Stats().BudgetUncertain {
				t.Fatalf("update: %+v; %v; hits=%d", upd, err, srv.reqCount.Load())
			}
			if cap == 5 {
				if upd.Published != 0 || upd.Stopped != "budget exhausted" || upd.Tasks[0].ErrorCode != "budget_exhausted" {
					t.Fatalf("stage reused a fresh budget: %+v", upd)
				}
			} else if upd.Published != 1 || upd.Tasks[0].ID != "modules/api-auth" {
				t.Fatalf("expected one targeted refresh: %+v", upd)
			}
		})
	}
}

func changeEvalSource(t *testing.T, dir string) {
	t.Helper()
	testenv.Write(t, dir, map[string]string{"internal/alpha/alpha.go": strings.Replace(goFile("alpha", 260), "// F0 returns 0.", "// F0 returns the initial value.", 1)})
	testenv.Git(t, dir, "add", "internal/alpha/alpha.go")
	testenv.Git(t, dir, "commit", "-qm", "fixture: change a cited line")
}

func TestEvaluationAgentFixtureHonorsThreeLaunchLimit(t *testing.T) {
	testenv.Isolate(t)
	dir := sampleProject(t)
	e := testenv.Open(t, dir)
	meter := llm.NewMeter(llm.Budget{MaxRequests: 3})
	a, err := NewAgentExecutor("codex-fixture", userconfig.Agent{
		OutputFormat: "codex-json", Command: []string{os.Args[0], "-"},
		Env: map[string]string{"RWIKI_FAKE_AGENT": "eval-codex", "GORACE": "atexit_sleep_ms=0"},
	}, dir, meter, WorkTreeFingerprint(e))
	if err != nil {
		t.Fatal(err)
	}
	a.RequestedModel, a.RequestedReasoningEffort = "gpt-6-luna", "medium"
	ctx := context.Background()
	rep, err := Run(ctx, e, Options{Executor: a, Operation: "generate", Only: []string{"modules/alpha", "modules/beta"}, Concurrency: 2, Repairs: -1})
	if err != nil || rep.Published != 2 || rep.ObservedModel != "" || rep.RequestedModel != "gpt-6-luna" {
		t.Fatalf("create: %+v; %v", rep, err)
	}
	changeEvalSource(t, dir)
	e.Reset()
	rep, err = Run(ctx, e, Options{Executor: a, Operation: "update", Only: []string{"modules/alpha"}, Actions: map[string]bool{"refresh": true}, Repairs: -1})
	if err != nil || rep.Published != 1 || rep.Planned != 1 || rep.ObservedModel != "" {
		t.Fatalf("refresh: %+v; %v", rep, err)
	}
	rep, err = Run(ctx, e, Options{Executor: a, Operation: "generate", Only: []string{"overview"}, Repairs: -1})
	if err != nil || rep.Published != 0 || rep.Stopped != "budget exhausted" || !meter.Exhausted() {
		t.Fatalf("a fourth launch was not refused: %+v; %v", rep, err)
	}
	s := meter.Stats()
	if s.AgentInvocations != 3 || s.HTTPAttempts != 0 || s.ObservedModelRequests != 3 || s.PromptTokens != 36000 || s.CachedTokens != 35280 || s.HotCacheHitRate != nil {
		t.Fatalf("Agent invocation ledger: %+v", s)
	}
	v, err := e.Verify(ctx, []string{"modules/alpha", "modules/beta"})
	if err != nil || v.Checked != 2 || v.Errors != 0 || v.Warnings != 0 || len(v.Stale)+len(v.Unknown) != 0 {
		t.Fatalf("publication and evidence: %+v; %v", v, err)
	}
}
