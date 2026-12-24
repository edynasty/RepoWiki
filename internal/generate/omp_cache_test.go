package generate

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/testenv"
	"github.com/edynasty/RepoWiki/internal/userconfig"
)

type ompInput struct {
	Args           []string
	Prompt, System string
}

func (in ompInput) flag(name string) string {
	if i := slices.Index(in.Args, name); i >= 0 && i+1 < len(in.Args) {
		return in.Args[i+1]
	}
	return ""
}

// Relay the real CLI input and stream replies one turn at a time so the
// second worker can only start if the first process is still running.
func fakeOMPStream() int {
	in := ompInput{Args: os.Args[1:]}
	prompt, err := io.ReadAll(os.Stdin)
	if err != nil {
		return 1
	}
	system, err := os.ReadFile(in.flag("--append-system-prompt"))
	if err != nil {
		return 2
	}
	in.Prompt, in.System = string(prompt), string(system)
	body, err := json.Marshal(in)
	if err != nil {
		return 3
	}
	res, err := http.Post(os.Getenv("OMP_FIXTURE"), "application/json", bytes.NewReader(body))
	if err != nil {
		return 4
	}
	defer res.Body.Close()
	if _, err := io.Copy(os.Stdout, res.Body); err != nil || res.StatusCode != http.StatusOK {
		return 5
	}
	return 0
}

func ompFixture(t *testing.T, dir, mode string, respond func(http.ResponseWriter, ompInput)) *AgentExecutor {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("requires a symlink named omp")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "omp")
	if err := os.Symlink(exe, bin); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in ompInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			t.Error(err)
			http.Error(w, "invalid input", http.StatusBadRequest)
			return
		}
		respond(w, in)
	}))
	t.Cleanup(srv.Close)
	spec, err := BuildAgentSpecE(nil, userconfig.ExecutorProfile{
		Type: userconfig.ExecutorAgent, Preset: "omp", Model: "local/combo/deepseek-v4.1-flash", ReasoningEffort: "max",
		Cache: userconfig.CacheConfig{Enabled: mode},
		Env:   map[string]string{"RWIKI_FAKE_AGENT": "omp-stream", "OMP_FIXTURE": srv.URL, "GORACE": "atexit_sleep_ms=0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	spec.Command[0] = bin
	a, err := NewAgentExecutor("paseo-default", spec, dir, llm.NewMeter(llm.Budget{MaxRequests: 2}), nil)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestOMPPrefixReusedAfterFirstTurnWithoutWarmup(t *testing.T) {
	testenv.Isolate(t)
	e := testenv.Open(t, sampleProject(t))
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	park, parked := c4Barrier(1)
	start, second := c4Barrier(1)
	var first atomic.Pointer[ompInput]
	a := ompFixture(t, e.P.Root, "", func(w http.ResponseWriter, in ompInput) {
		m := taskRe.FindStringSubmatch(in.Prompt)
		if m == nil || in.flag("--tools") != "read,grep,glob" || !slices.Contains(in.Args, "--no-session") {
			t.Error("expected an isolated entry task with read-only tools")
			return
		}
		if first.CompareAndSwap(nil, &in) {
			if !c4Ready(ctx, parked) {
				t.Error("sibling never parked for the cold prefix")
				return
			}
			fmt.Fprintln(w, `{"type":"message_end","message":{"role":"assistant","content":[{"type":"toolCall","name":"read"}],"usage":{"input":500,"cacheRead":0,"output":10}}}`)
			w.(http.Flusher).Flush()
			if !c4Ready(ctx, second) {
				t.Error("sibling waited for process exit instead of the first completed turn")
				return
			}
		} else {
			start()
			prev := first.Load()
			key := in.flag("--prompt-cache-key")
			if key == "" || key != prev.flag("--prompt-cache-key") || in.System == "" || in.System != prev.System || in.Prompt == prev.Prompt {
				t.Error("siblings must share a cache key and system prefix but not task input")
			}
		}
		mod := filepath.Base(m[1])
		entry := entryFor(m[1], m[2], "internal/"+mod+"/"+mod+".go")
		fmt.Fprintf(w, `{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":%s}],"usage":{"input":100,"cacheRead":500,"output":80}}}`+"\n", mustJSON(entry))
	})
	rep, err := Run(ctx, e, Options{Executor: a, Only: []string{"modules/alpha", "modules/beta"}, Concurrency: 2,
		Observer: c4Bus(park), ColdStartStaggerTimeout: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Published != 2 || rep.Stats.Requests != 2 || rep.Stats.ObservedModelRequests != 3 || rep.Stats.PromptTokens != 1700 || rep.Stats.CachedTokens != 1000 {
		t.Fatalf("unexpected tasks or observed usage: %+v %+v", rep.Tasks, rep.Stats)
	}
}

func TestOMPCatalogNoToolsAndNoVolatileAttachment(t *testing.T) {
	testenv.Isolate(t)
	prompt := strings.Repeat("目录输入", maxArgvPrompt/4)
	for _, mode := range []string{llm.CacheModeAuto, llm.CacheModeOff} {
		t.Run(mode, func(t *testing.T) {
			a := ompFixture(t, t.TempDir(), mode, func(w http.ResponseWriter, in ompInput) {
				if in.Prompt != prompt || in.System != "plan" || in.flag("--thinking") != "max" {
					t.Error("catalog input, system instructions or explicit reasoning effort changed")
				}
				if !slices.Contains(in.Args, "--no-tools") || hasCommandFlag(in.Args, "--tools") {
					t.Error("catalog execution still permits tool calls")
				}
				key := in.flag("--prompt-cache-key")
				if (key == "") != (mode == llm.CacheModeOff) || strings.Contains(key, "private") {
					t.Error("cache key leaked its source or ignored cache policy")
				}
				fmt.Fprintln(w, `{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"[]"}]}}`)
			})
			out, err := a.CompleteText(t.Context(), "plan", prompt, "private:catalog")
			if err != nil || out != "[]" {
				t.Fatalf("catalog: %q, %v", out, err)
			}
		})
	}
}
