package generate

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

// Exercise the wire request used to answer, not the epoch number when a
// read originally arrived. The newest protected batch survives an eviction.
func TestG3EpochPublication(t *testing.T) {
	const id = "modules/mod"
	names := []string{"e1", "e2", "e3", "e4"}
	path := func(name string) string { return "internal/mod/" + name + ".go" }
	for _, protocol := range []string{llm.ProtocolOpenAIChat, llm.ProtocolOpenAIResponses} {
		for _, mode := range []string{"retained_only", "evicted_rejected", "repair_rereads"} {
			t.Run(protocol+"/"+mode, func(t *testing.T) {
				testenv.Isolate(t)
				ctx := context.Background()
				files := map[string]string{"go.mod": "module example.com/g3\n\ngo 1.25\n"}
				for i, name := range names {
					files[path(name)] = "package mod\n" + strings.Repeat("// padded to exercise a reset in the context window\n", 43) + fmt.Sprintf("func E%d() int { return %d }\n", i+1, i+1)
				}
				e := testenv.Open(t, testenv.GitProject(t, files))
				task := plan.Task{ID: id, Kind: knowledge.KindModule, Action: plan.ActionCreate}
				reply := func(paths []string) string {
					var b strings.Builder
					b.WriteString(BeginMarker + "\n---\nid: modules/mod\nkind: module\ntitle: Module\nsummary: Four values.\nbasis: source\n---\n\n## Values\n\n")
					for _, name := range paths {
						fmt.Fprintf(&b, "`%s:44-45`\n", path(name))
					}
					return b.String() + EndMarker
				}
				requests := 0
				var originalConfirmed, evictedAtAnswer, retainedAtAnswer, pairOK bool
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
					requests++
					var wire struct{ Messages, Input []map[string]any }
					if err := json.NewDecoder(req.Body).Decode(&wire); err != nil {
						t.Error(err)
						w.WriteHeader(400)
						return
					}
					respond := func(text string, calls []map[string]any) {
						if protocol == llm.ProtocolOpenAIChat {
							var raw string
							if len(calls) > 0 {
								data, _ := json.Marshal(calls)
								raw = string(data)
							}
							writeCompletion(w, text, raw)
							return
						}
						output := calls
						if text != "" {
							output = []map[string]any{{"type": "message", "role": "assistant", "content": []map[string]string{{"type": "output_text", "text": text}}}}
						}
						_ = json.NewEncoder(w).Encode(map[string]any{"status": "completed", "output": output})
					}
					call := func(key, name string, from int) map[string]any {
						args, _ := json.Marshal(map[string]any{"path": path(name), "start_line": from, "end_line": 45})
						if protocol == llm.ProtocolOpenAIResponses {
							return map[string]any{"type": "function_call", "call_id": key, "name": "read_file", "arguments": string(args)}
						}
						return map[string]any{"id": key, "type": "function", "function": map[string]string{"name": "read_file", "arguments": string(args)}}
					}
					if requests <= 4 {
						if requests == 2 {
							originalConfirmed = strings.Contains(fmt.Sprint(wire.Messages, wire.Input), "func E1()")
						}
						from := 1
						if requests == 4 {
							from = 44 // leave space to retain this complete result
						}
						respond("", []map[string]any{call(fmt.Sprintf("c%d", requests), names[requests-1], from)})
						return
					}
					wireText := fmt.Sprint(wire.Messages, wire.Input)
					if requests == 5 {
						evictedAtAnswer = !strings.Contains(wireText, "func E1()") && strings.Contains(wireText, "earlier tool history compacted")
						retainedAtAnswer = strings.Contains(wireText, "func E4()")
						if mode == "retained_only" {
							respond(reply(names[3:]), nil)
						} else {
							respond(reply(names), nil)
						}
						return
					}
					if mode != "repair_rereads" || requests > 8 {
						t.Errorf("unexpected request %d in %s", requests, mode)
						w.WriteHeader(400)
						return
					}
					if requests == 6 {
						var calls []map[string]any
						for _, name := range names {
							// Repair may reset context again. Ask for each exact span.
							calls = append(calls, call("again-"+name, name, 44))
						}
						respond("", calls)
						return
					}
					if requests == 7 && !strings.Contains(wireText, "func E4()") {
						// A reminder cannot replace an output evicted before the next request.
						respond("", []map[string]any{call("restore-e4", "e4", 44)})
						return
					}
					pairOK = strings.Contains(wireText, "again-e1") && strings.Contains(wireText, "func E1()")
					respond(reply(names), nil)
				}))
				defer srv.Close()
				ex := &ModelExecutor{Client: llm.NewClient(llm.Config{BaseURL: srv.URL, Model: "fixture", Protocol: protocol}, llm.NewMeter(llm.Budget{})), Root: e.Root, Loop: llm.LoopOptions{ContextTokens: 4700, EpochTriggerTokens: 3750}}
				log := &ReadLog{}
				sess := ex.Begin(&Request{Task: task}, log)
				r := &runner{eng: e, o: Options{Executor: ex}, rep: &Report{}, writes: newRunWrites(e, []plan.Task{task})}
				draft, err := sess.Draft(ctx)
				if err != nil {
					t.Fatal(err)
				}
				if !originalConfirmed || !evictedAtAnswer || !retainedAtAnswer {
					t.Fatalf("wire precondition failed: original=%t evicted=%t retained=%t", originalConfirmed, evictedAtAnswer, retainedAtAnswer)
				}
				hash, err := e.Root.HashFile(path(names[0]))
				if err != nil {
					t.Fatal(err)
				}
				if !log.CoversVersion(path(names[0]), hash, lineRange{44, 45}) {
					t.Fatal("historical confirmed delivery lost")
				}
				res, issues, err := r.submit(ctx, task, draft, "", nil, log)
				if mode == "retained_only" {
					if err != nil || res == nil || !res.Published {
						t.Fatalf("protected delivery should publish: %+v %+v %v", res, issues, err)
					}
					return
				}
				if err == nil || !hasIssue(issues, CodeSourceUnread) || e.Store.Exists(id) {
					t.Fatalf("evicted-only evidence published: %+v %+v %v", res, issues, err)
				}
				if mode == "evicted_rejected" {
					return
				}
				draft, err = sess.Repair(ctx, "Read the missing current lines and preserve any still-visible reads.")
				if err != nil {
					t.Fatal(err)
				}
				res, issues, err = r.submit(ctx, task, draft, "", nil, log)
				if !pairOK || err != nil || res == nil || !res.Published {
					t.Fatalf("re-read should publish: paired=%t %+v %+v %v", pairOK, res, issues, err)
				}
				it, err := e.Item(id)
				if err != nil || len(it.Entry.Sources) != len(names) {
					t.Fatalf("stored evidence: %+v %v", it, err)
				}
			})
		}
	}
}
