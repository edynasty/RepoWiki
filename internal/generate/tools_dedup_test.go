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
	"sync"
	"sync/atomic"
	"testing"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

// toolContents joins the tool output on the actual Chat or Responses wire.
func toolContents(msgs []map[string]any) string {
	var b strings.Builder
	for _, m := range msgs {
		switch {
		case m["role"] == "tool":
			c, _ := m["content"].(string)
			b.WriteString(c)
		case m["type"] == "function_call_output":
			c, _ := m["output"].(string)
			b.WriteString(c)
		default:
			continue
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// A repeated read may only be replaced by a reminder while the earlier output
// is still in the model-visible transcript. Context compaction elides old tool
// results, so a re-read after elision must return the file content again; an
// immediately visible duplicate is still deduplicated.
func TestReadDedupObeysCompaction(t *testing.T) {
	testenv.Isolate(t)
	e := testenv.Open(t, sampleProject(t))

	var requests atomic.Int32
	var seen [6][]map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := int(requests.Add(1))
		var req struct {
			Messages []map[string]any `json:"messages"`
		}
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if n <= len(seen) {
			seen[n-1] = req.Messages
		}
		read := func(path string) (string, string) {
			args, _ := json.Marshal(map[string]any{"path": path, "start_line": 1, "end_line": 15})
			return "", fmt.Sprintf(`[{"id":"call_%d","type":"function","function":{"name":"read_file","arguments":%q}}]`, n, args)
		}
		var content, calls string
		switch n {
		case 1:
			content, calls = read("internal/alpha/alpha.go")
		case 2:
			// A second read pushes the first result out of the protected tail.
			content, calls = read("internal/beta/beta.go")
		case 3:
			// By now compaction has elided the first alpha result: the model
			// can no longer see it, so this re-read must return the content.
			content, calls = read("internal/alpha/alpha.go")
		case 4:
			// The fresh alpha result from step 3 is still visible, so this
			// duplicate read may be deduplicated.
			content, calls = read("internal/alpha/alpha.go")
		case 5:
			// The reminder became the protected tail and the raw read was
			// evicted. Read again before citing rather than relying on history.
			content, calls = read("internal/alpha/alpha.go")
		default:
			content = entryFor("modules/alpha", "module", "internal/alpha/alpha.go")
		}
		writeCompletion(w, content, calls)
	}))
	t.Cleanup(srv.Close)

	m := modelExecutor(t, e, srv.URL, llm.Budget{})
	// Choose a tight legal budget whose epoch trigger sits below the prompt+tools
	// size (~2900) so historical tool results are evicted via Context Epoch Reset
	// as soon as the protected tail moves while every wire request stays strictly
	// within ContextTokens.
	m.Loop.ContextTokens = 4400
	m.Loop.EpochTriggerTokens = 2600

	rep, err := Run(context.Background(), e, Options{Executor: m, Only: []string{"modules/alpha"}, Concurrency: 1})
	if err != nil {
		t.Fatal(err)
	}

	var seen2All strings.Builder
	for _, msg := range seen[2] {
		c, _ := msg["content"].(string)
		seen2All.WriteString(c)
		seen2All.WriteByte('\n')
	}
	if got := toolContents(seen[2]); strings.Contains(got, "package alpha") || !strings.Contains(seen2All.String(), "[context epoch ") {
		t.Fatalf("the model still had its first read, or epoch reset did not run:\ntools:\n%s\nall:\n%s", got, seen2All.String())
	}
	if got := toolContents(seen[3]); !strings.Contains(got, "package alpha") {
		t.Fatalf("re-read after compaction did not return file content; tool results were:\n%s", got)
	}
	if got := toolContents(seen[4]); !strings.Contains(got, "already read internal/alpha/alpha.go") {
		t.Fatalf("a duplicate read whose output is still visible was not deduplicated; tool results were:\n%s", got)
	}
	if got := toolContents(seen[4]); strings.Contains(got, "package alpha") {
		t.Fatalf("the reminder did not displace the old alpha output:\n%s", got)
	}
	if got := toolContents(seen[5]); !strings.Contains(got, "package alpha") {
		t.Fatalf("the final reply request did not carry the fresh alpha output:\n%s", got)
	}
	if tr := rep.Tasks[0]; tr.Status != StatusPublished {
		t.Fatalf("task %+v: citation supported by the final reply request was rejected", tr)
	}
	if !e.Store.Exists("modules/alpha") {
		t.Fatal("the entry was not published")
	}
}

// NEW-05.1 regression: a nil ReadLog must never panic in Tools/ReadLog helpers,
// and submit() with a read-verifying executor must fail closed rather than
// bypassing Evidence Validation when ReadLog is nil.
func TestNilReadLogSafeAndFailsClosed(t *testing.T) {
	testenv.Isolate(t)
	e := testenv.Open(t, sampleProject(t))

	var nilLog *ReadLog
	nilLog.Note("internal/alpha/alpha.go", []byte("package alpha\n"))
	if h := nilLog.Hashes(); len(h) != 0 {
		t.Fatalf("(*ReadLog)(nil).Hashes() = %v, want empty map", h)
	}

	tools := Tools(e.Root, nil, nil)
	byName := map[string]llm.Tool{}
	for _, tl := range tools {
		byName[tl.Name] = tl
	}

	// read_file with nil ReadLog must return file contents without panicking.
	args, _ := json.Marshal(map[string]any{"path": "internal/alpha/alpha.go", "start_line": 1, "end_line": 5})
	out, ver, err := byName["read_file"].Versioned(context.Background(), args, "")
	if err != nil {
		t.Fatalf("read_file with nil ReadLog returned error: %v", err)
	}
	if !strings.Contains(out, "package alpha") || ver == "" {
		t.Fatalf("read_file with nil ReadLog = (%q, %q), want content and version", out, ver)
	}

	// search_code with nil ReadLog must also work without panicking.
	sArgs, _ := json.Marshal(map[string]any{"pattern": "package alpha"})
	sOut, err := byName["search_code"].Run(context.Background(), sArgs)
	if err != nil || !strings.Contains(sOut, "internal/alpha/alpha.go") {
		t.Fatalf("search_code with nil ReadLog = (%q, %v)", sOut, err)
	}

	// submit() with VerifiesReads()==true and nil ReadLog must fail closed
	// with CodeValidation (never silently bypass Evidence Validation).
	m := modelExecutor(t, e, "http://127.0.0.1:1", llm.Budget{})
	r := &runner{
		eng:    e,
		o:      Options{Executor: m},
		rep:    &Report{Run: "run-nil-log"},
		writes: newRunWrites(e, nil),
	}
	task := plan.Task{ID: "modules/alpha", Kind: "module", Title: "Alpha", Action: plan.ActionCreate}
	reply := entryFor("modules/alpha", "module", "internal/alpha/alpha.go")
	_, _, serr := r.submit(context.Background(), task, reply, "", nil, nil)
	var ee *engine.Error
	if !errors.As(serr, &ee) || ee.Code != engine.CodeValidation {
		t.Fatalf("submit with nil ReadLog err = %v, want engine.CodeValidation fail-closed error", serr)
	}
	if e.Store.Exists("modules/alpha") {
		t.Fatal("entry was published despite nil ReadLog on VerifiesReads executor")
	}
}

// NEW-05.2 + RC-06 regression: verify end-to-end compaction + multi-tool batch
// protection + repair loop + concurrent multi-task isolation on BOTH Chat
// Completions and OpenAI Responses API protocols.
func TestDualProtocolCompactionMultiBatchRepairAndIsolation(t *testing.T) {
	for _, proto := range []string{llm.ProtocolOpenAIChat, llm.ProtocolOpenAIResponses} {
		t.Run(proto, func(t *testing.T) {
			testenv.Isolate(t)
			e := testenv.Open(t, sampleProject(t))

			var mu sync.Mutex
			taskSteps := map[string]int{}

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				raw := string(body)
				var req struct{ Messages, Input []map[string]any }
				if err := json.Unmarshal(body, &req); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				tools := toolContents(req.Messages) + toolContents(req.Input)

				// Identify which concurrent task this request belongs to from its TaskPrompt.
				taskKey := "alpha"
				targetID, targetFile, otherFile := "modules/alpha", "internal/alpha/alpha.go", "internal/beta/beta.go"
				if strings.Contains(raw, "entry id: modules/beta") {
					taskKey = "beta"
					targetID, targetFile, otherFile = "modules/beta", "internal/beta/beta.go", "internal/alpha/alpha.go"
				}

				mu.Lock()
				taskSteps[taskKey]++
				step := taskSteps[taskKey]
				mu.Unlock()

				writeResp := func(text string, calls [][2]string) {
					w.Header().Set("Content-Type", "application/json")
					if proto == llm.ProtocolOpenAIResponses {
						var items []string
						if text != "" {
							tb, _ := json.Marshal(text)
							items = append(items, fmt.Sprintf(`{"type":"message","role":"assistant","content":[{"type":"output_text","text":%s}]}`, tb))
						}
						for i, c := range calls {
							ab, _ := json.Marshal(c[1])
							items = append(items, fmt.Sprintf(`{"type":"function_call","call_id":"%s_%d_%d","name":%q,"arguments":%s}`, taskKey, step, i, c[0], ab))
						}
						fmt.Fprintf(w, `{"id":"resp_%s_%d","status":"completed","output":[%s],"usage":{"input_tokens":40,"output_tokens":20,"total_tokens":60}}`, taskKey, step, strings.Join(items, ","))
						return
					}
					var tcJSON string
					if len(calls) > 0 {
						var items []string
						for i, c := range calls {
							ab, _ := json.Marshal(c[1])
							items = append(items, fmt.Sprintf(`{"id":"%s_%d_%d","type":"function","function":{"name":%q,"arguments":%s}}`, taskKey, step, i, c[0], ab))
						}
						tcJSON = "[" + strings.Join(items, ",") + "]"
					}
					writeCompletion(w, text, tcJSON)
				}

				argsFor := func(p string) string {
					b, _ := json.Marshal(map[string]any{"path": p, "start_line": 1, "end_line": 15})
					return string(b)
				}

				switch step {
				case 1:
					// First read of the other file (will be elided after step 2).
					writeResp("", [][2]string{{"read_file", argsFor(otherFile)}})
				case 2:
					// Parallel batch of 3 calls: all 3 must remain visible in step 3
					// while step 1 is elided (old len(msgs)-2 elided the first tool of a 3-call batch).
					writeResp("", [][2]string{
						{"read_file", argsFor(targetFile)},
						{"read_file", argsFor("README.md")},
						{"list_files", `{"glob":"**/*.go"}`},
					})
				case 3:
					// Verify step 1 was evicted via Context Epoch Reset AND ALL 3 latest-batch tool outputs are intact!
					if !strings.Contains(raw, "[context epoch ") {
						http.Error(w, "expected historical output to be evicted by context epoch reset", 400)
						return
					}
					if strings.Contains(tools, otherFile+" (lines ") {
						http.Error(w, "expected step 1 tool output to be evicted", 400)
						return
					}
					if !strings.Contains(tools, targetFile+" (lines ") || !strings.Contains(tools, "README.md (lines ") || !strings.Contains(tools, otherFile+"  ") {
						http.Error(w, "expected all 3 latest-batch tool outputs to remain intact", 400)
						return
					}
					// Submit an intentionally invalid draft (missing markers) to trigger repair loop!
					writeResp("draft without entry markers", nil)
				case 4:
					// The repair directive displaced the previous tool batch. The
					// task must reacquire its own evidence before the repaired reply.
					if strings.Contains(tools, targetFile+" (lines ") {
						http.Error(w, "expected repair request to evict the draft's source output", 400)
						return
					}
					writeResp("", [][2]string{{"read_file", argsFor(targetFile)}})
				case 5:
					if !strings.Contains(tools, targetFile+" (lines ") || strings.Contains(tools, otherFile+" (lines ") {
						http.Error(w, "repaired reply must have its own fresh source output only", 400)
						return
					}
					writeResp(entryFor(targetID, "module", targetFile), nil)
				default:
					http.Error(w, "unexpected model turn", 400)
				}
			}))
			t.Cleanup(srv.Close)

			const budget = 4400
			m := modelExecutor(t, e, srv.URL, llm.Budget{})
			m.Client = llm.NewClient(llm.Config{BaseURL: srv.URL, Model: "stub", Protocol: proto, ContextTokens: budget}, m.Meter())
			m.Loop.ContextTokens = budget
			m.Loop.EpochTriggerTokens = 2600

			rep, err := Run(context.Background(), e, Options{
				Executor:    m,
				Only:        []string{"modules/alpha", "modules/beta"},
				Concurrency: 2,
				Repairs:     1,
			})
			if err != nil {
				t.Fatalf("Run(%s): %v", proto, err)
			}
			if len(rep.Tasks) != 2 {
				t.Fatalf("tasks = %d, want 2", len(rep.Tasks))
			}
			for _, tr := range rep.Tasks {
				if tr.Status != StatusPublished || tr.Attempts != 2 {
					t.Errorf("task %s: status=%s attempts=%d err=%q, want published after 2 attempts (1 repair)", tr.ID, tr.Status, tr.Attempts, tr.Error)
				}
			}
			if !e.Store.Exists("modules/alpha") || !e.Store.Exists("modules/beta") {
				t.Fatalf("expected both modules/alpha and modules/beta published under %s", proto)
			}
		})
	}
}
