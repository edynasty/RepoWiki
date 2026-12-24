package generate

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/testenv"
	"github.com/edynasty/RepoWiki/internal/userconfig"
)

const alphaConversation = "077ee460-0a00-4220-ae8c-05362176e018"
const betaConversation = "927044a0-265c-43b7-b812-da897eb7a380"

// fakeAGYRepair speaks the CLI's stream-json protocol as a subprocess. It can
// repair a citation only with the original task's context or a full replay.
func fakeAGYRepair() int {
	var in struct{ Message struct{ Content string } }
	if json.NewDecoder(os.Stdin).Decode(&in) != nil {
		return 2
	}
	prompt := in.Message.Content
	mode := os.Getenv("AGY_CASE")
	module, id := "alpha", alphaConversation
	if strings.Contains(prompt, "entry id: modules/beta,") || strings.Contains(prompt, "internal/beta/missing.go") {
		module, id = "beta", betaConversation
	}
	if mode == "invalid-id" {
		id = "--continue"
	}
	stage := "draft"
	reply := entryFor("modules/"+module, "module", "internal/"+module+"/"+module+".go")
	idx := slices.Index(os.Args, "--conversation")
	if slices.Contains(os.Args, "--continue") || slices.Contains(os.Args, "-c") {
		return 3
	}
	turns := 1
	step := `{"input_tokens":2000,"cache_read_tokens":0,"output_tokens":70,"thinking_tokens":40}`
	total := step
	if strings.Contains(prompt, "RepoWiki rejected the entry:") {
		stage = "repair"
		step = `{"input_tokens":80,"cache_read_tokens":1980,"output_tokens":20,"thinking_tokens":10}`
		total = `{"input_tokens":84,"cache_read_tokens":1980,"output_tokens":21,"thinking_tokens":10}`
		if idx >= 0 {
			if idx+1 >= len(os.Args) || os.Args[idx+1] != id || !strings.HasPrefix(prompt, "RepoWiki rejected the entry:") {
				return 4
			}
			turns = 2
			// The terminal snapshot includes the first turn and a checkpoint.
			total = `{"input_tokens":2084,"cache_read_tokens":1980,"output_tokens":91,"thinking_tokens":50}`
			if mode == "mismatch" {
				id = betaConversation
			}
		} else if !strings.Contains(prompt, "Your previous reply was:") || !strings.Contains(prompt, "## Purpose") {
			return 5
		}
	} else {
		if idx >= 0 {
			return 6
		}
		if mode != "source-changed" {
			reply = strings.Replace(reply, EndMarker, "\n## Links\n\nSee `internal/"+module+"/missing.go:1-3`.\n"+EndMarker, 1)
		}
	}
	if err := os.WriteFile(filepath.Join(os.Getenv("AGY_CAPTURE"), stage+"-"+module), []byte(prompt), 0600); err != nil {
		return 7
	}
	fmt.Printf("{\"event\":\"init\",\"conversation_id\":%q,\"init\":{}}\n", id)
	fmt.Printf(`{"event":"step_update","step_update":{"conversation_id":%q,"step_type":"agent_response","step_index":3,"state":"DONE","usage":%s}}`+"\n", id, step)
	fmt.Printf(`{"event":"result","result":{"conversation_id":%q,"status":"SUCCESS","response":%s,"num_turns":%d,"usage":%s}}`+"\n", id, mustJSON(reply), turns, total)
	return 0
}

func TestAGYTaskLocalRepair(t *testing.T) {
	for _, mode := range []string{"parallel", "off", "custom", "invalid-id", "source-changed", "mismatch"} {
		t.Run(mode, func(t *testing.T) {
			testenv.Isolate(t)
			dir, capture := sampleProject(t), t.TempDir()
			e := testenv.Open(t, dir)
			profile := userconfig.ExecutorProfile{Preset: "agy", Type: userconfig.ExecutorAgent}
			if mode == "off" {
				profile.Cache.Enabled = "off"
			}
			if mode == "custom" {
				profile.Command = []string{os.Args[0]}
			}
			spec, err := BuildAgentSpecE(nil, profile)
			if err != nil {
				t.Fatal(err)
			}
			spec.Command[0] = os.Args[0]
			spec.Env = map[string]string{"RWIKI_FAKE_AGENT": "agy-repair", "AGY_CASE": mode, "AGY_CAPTURE": capture, "GORACE": "atexit_sleep_ms=0"}
			ids := []string{"modules/alpha"}
			if mode == "parallel" {
				ids = append(ids, "modules/beta")
			}
			fp := WorkTreeFingerprint(e)
			if mode == "source-changed" {
				// Change the source after prepare's evidence snapshot but before
				// the first process, so the fingerprint itself remains stable.
				original, changed := fp, false
				fp = func(ctx context.Context, w *RunWrites) (string, error) {
					if !changed {
						changed = true
						if err := os.WriteFile(filepath.Join(dir, "internal/alpha/alpha.go"), []byte(goFile("alpha", 261)), 0644); err != nil {
							return "", err
						}
					}
					return original(ctx, w)
				}
			}
			meter := llm.NewMeter(llm.Budget{MaxRequests: 2 * len(ids)})
			a, err := NewAgentExecutor("paseo-default", spec, dir, meter, fp)
			if err != nil {
				t.Fatal(err)
			}
			rep, err := Run(context.Background(), e, Options{Executor: a, Only: ids, Concurrency: 2})
			if err != nil {
				t.Fatal(err)
			}
			if mode == "mismatch" {
				if rep.Failed != 1 || rep.Tasks[0].ErrorCode != "agent_conversation_mismatch" || e.Store.Exists(ids[0]) || meter.Stats().Requests != 2 {
					t.Fatalf("wrong conversation accepted or retried: %+v", rep.Tasks)
				}
				return
			}
			n := len(ids)
			s := meter.Stats()
			if rep.Published != n || s.Requests != 2*n || s.ObservedModelRequests != 2*n || s.PromptTokens != 4064*n || s.CachedTokens != 1980*n || s.CompletionTokens != 91*n || s.ReasoningTokens != 50*n || s.UsagePartial != 0 {
				t.Fatalf("tasks=%+v usage=%+v", rep.Tasks, s)
			}
			for _, id := range ids {
				module := filepath.Base(id)
				draft, err := os.ReadFile(filepath.Join(capture, "draft-"+module))
				if err != nil {
					t.Fatal(err)
				}
				repair, err := os.ReadFile(filepath.Join(capture, "repair-"+module))
				if err != nil {
					t.Fatal(err)
				}
				if mode == "parallel" {
					if !strings.Contains(string(repair), BeginSectionPatchMarker) || strings.Contains(string(repair), "## Purpose") || strings.Contains(string(repair), "Project Context") {
						t.Fatalf("expected just the targeted feedback: %s", repair)
					}
				} else if !strings.HasPrefix(string(repair), string(draft)) {
					t.Fatal("unsafe continuation instead of a fresh prompt")
				}
				t.Logf("%s: draft=%d bytes, repair=%d bytes", id, len(draft), len(repair))
			}
		})
	}
}

func TestAGYResumedUsageSnapshots(t *testing.T) {
	for _, tc := range []struct {
		name, terminal string
		partial        bool
	}{
		{"local", `{"input_tokens":40,"cache_read_tokens":60,"output_tokens":10}`, false},
		{"cumulative", `{"input_tokens":1040,"cache_read_tokens":260,"output_tokens":30}`, false},
		{"inconsistent", `{"input_tokens":1040,"cache_read_tokens":250,"output_tokens":30}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newAgentStreamParser("agy-json", llm.RequestScope{}, agentStreamCallbacks{})
			p.agyPrior = &agyConversation{id: alphaConversation, prompt: 1200, cached: 200, output: 20}
			p.FeedLine([]byte(`{"event":"step_update","step_update":{"step_type":"agent_response","step_index":9,"state":"DONE","usage":{"input_tokens":40,"cache_read_tokens":60,"output_tokens":10}}}`))
			p.FeedLine([]byte(`{"event":"result","result":{"status":"SUCCESS","num_turns":2,"usage":` + tc.terminal + `}}`))
			r := p.Result()
			if r.Usage.PromptTokens != 100 || r.Usage.CachedTokens != 60 || r.Usage.CompletionTokens != 10 || r.UsagePartial != tc.partial {
				t.Fatalf("usage=%+v partial=%t", r.Usage, r.UsagePartial)
			}
		})
	}
}
