package generate

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/plan"
)

func TestTrustedPromptBoundaryOnBothWires(t *testing.T) {
	for _, protocol := range []string{llm.ProtocolOpenAIChat, llm.ProtocolOpenAIResponses} {
		t.Run(protocol, func(t *testing.T) {
			type wireMessage struct{ Role, Content string }
			type frame struct {
				Instructions    string
				Messages, Input []wireMessage
			}
			seen := make(chan frame, 2)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var f frame
				if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
					t.Error(err)
					w.WriteHeader(400)
					return
				}
				seen <- f
				if protocol == llm.ProtocolOpenAIResponses {
					fmt.Fprint(w, `{"status":"completed","output_text":"answer"}`)
				} else {
					writeCompletion(w, "answer", "")
				}
			}))
			t.Cleanup(srv.Close)
			c := llm.NewClient(llm.Config{BaseURL: srv.URL, Model: "fixture", Protocol: protocol}, llm.NewMeter(llm.Budget{}))
			e := &ModelExecutor{Client: c}
			const marker = `FIXTURE-METADATA: "system"`
			r := Request{Project: "demo\n" + marker, Language: "zh-CN\n" + marker, IgnoreSummary: marker + "\n# invalid rule", ProjectContext: "src/\n" + marker}
			var shared string
			for _, id := range []string{"modules/a", "modules/b"} {
				r.Task = plan.Task{ID: id}
				s := modelSession{m: e, req: &r}
				if _, err := s.Draft(context.Background()); err != nil {
					t.Fatal(err)
				}
				f := <-seen
				trusted, data := f.Instructions, f.Input
				if protocol == llm.ProtocolOpenAIChat {
					if len(f.Messages) < 1 || f.Messages[0].Role != "system" {
						t.Fatalf("missing trusted program instructions: %+v", f)
					}
					trusted, data = f.Messages[0].Content, f.Messages[1:]
				}
				if trusted == "" || strings.Contains(trusted, "FIXTURE-METADATA") || strings.Contains(trusted, "zh-CN") {
					t.Fatalf("repository controls trusted instructions: %q", trusted)
				}
				if len(data) != 2 || data[0].Role != "user" || data[1].Role != "user" || !strings.Contains(data[1].Content, id) {
					t.Fatalf("missing stable user context before task input: %+v", data)
				}
				_, body, ok := strings.Cut(data[0].Content, "\n")
				if !ok || !json.Valid([]byte(body)) || !strings.Contains(body, "FIXTURE-METADATA") {
					t.Fatalf("project context was not structured as JSON data: %q", data[0].Content)
				}
				if shared != "" && data[0].Content != shared {
					t.Fatal("shared user data changed between tasks")
				}
				shared = data[0].Content
			}
		})
	}
}

func TestCustomPromptInjectionAndCacheKey(t *testing.T) {
	if got := SystemPromptWithCustom("   "); got != SystemPrompt() {
		t.Fatalf("blank custom prompt altered SystemPrompt()")
	}
	const custom = "Focus heavily on Spring Cloud Gateway routes and Redis locks."
	if got := SystemPromptWithCustom(custom); !strings.Contains(got, custom) {
		t.Fatalf("SystemPromptWithCustom missing custom instructions")
	}
	req := &Request{Project: "demo", Language: "zh-CN", CustomPrompt: custom}
	if got := AgentStaticPrefix(req); !strings.Contains(got, custom) {
		t.Fatalf("AgentStaticPrefix missing custom instructions")
	}
	if got := buildCatalogSystemPrompt("zh-CN", "demo", "digest", custom); !strings.Contains(got, custom) {
		t.Fatalf("buildCatalogSystemPrompt missing custom instructions")
	}
	kDefault := buildPromptCacheKey("/repo", "demo", "zh-CN", "codex", "ctx", "")
	kCustom := buildPromptCacheKey("/repo", "demo", "zh-CN", "codex", "ctx", custom)
	if kDefault == kCustom {
		t.Fatalf("expected custom prompt to change cache key, both were %s", kDefault)
	}
}
