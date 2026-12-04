package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestChatSSEPublicationRequiresFinishAndDone(t *testing.T) {
	x := newH(t)
	repo := x.repo()
	x.ok(repo, "init")
	var incomplete atomic.Bool
	var hits atomic.Int32
	const source = "internal/alpha/alpha.go"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		var req struct {
			Stream   *bool `json:"stream"`
			Messages []struct {
				Role string `json:"role"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Stream == nil || *req.Stream {
			t.Errorf("expected non-streaming request: %v", err)
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, m := range req.Messages {
			if m.Role != "tool" {
				continue
			}
			body := "Original knowledge"
			finish := `,"finish_reason":"stop"`
			if incomplete.Load() {
				body, finish = "Must not be published", ""
			}
			entry := fmt.Sprintf("=== BEGIN RWIKI ENTRY ===\n---\nid: modules/alpha\nkind: module\ntitle: Alpha\nsummary: A fixture.\nbasis: source\n---\n\n## Purpose\n\n%s. See `%s:1-3`.\n=== END RWIKI ENTRY ===", body, source)
			content, _ := json.Marshal(entry)
			fmt.Fprintf(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":%s}%s}]}\n\n", content, finish)
			fmt.Fprint(w, "data: [DONE]\n\n")
			return
		}
		args, _ := json.Marshal(map[string]any{"path": source, "start_line": 1, "end_line": 3})
		fmt.Fprintf(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"fixture\",\"function\":{\"name\":\"read_file\",\"arguments\":%q}}]},\"finish_reason\":\"tool_calls\"}]}\n\ndata: [DONE]\n\n", args)
	}))
	defer server.Close()
	cfg := fmt.Sprintf("version: 1\ndefault_executor: fixture\nexecutors:\n  fixture:\n    type: api\n    protocol: openai-chat\n    base_url: %s/v1\n    model: fixture\n    api_key_env: RWIKI_FIXTURE_KEY\n", server.URL)
	if err := os.WriteFile(filepath.Join(x.home, "config.yaml"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	x.env = append(x.env, "RWIKI_FIXTURE_KEY=loopback-test-only")
	x.ok(repo, "generate", "--only", "modules/alpha", "--max-requests", "2")
	x.ok(repo, "verify", "--strict")
	path := filepath.Join(repo, ".rwiki", "knowledge", "modules", "alpha.md")
	entry, err := os.ReadFile(path)
	if err != nil || !bytes.Contains(entry, []byte("Original knowledge")) {
		t.Fatalf("normal publication: %v", err)
	}
	file := filepath.Join(repo, filepath.FromSlash(source))
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, bytes.Replace(src, []byte("package alpha"), []byte("package alpha // edited"), 1), 0o600); err != nil {
		t.Fatal(err)
	}
	x.git(repo, "add", source)
	x.git(repo, "commit", "-qm", "change cited source")
	incomplete.Store(true)
	r := x.run(repo, "update", "--only", "modules/alpha", "--max-requests", "2")
	after, err := os.ReadFile(path)
	if err != nil || r.code == 0 || !bytes.Equal(entry, after) || hits.Load() != 4 {
		t.Fatalf("incomplete update: exit=%d attempts=%d changed=%t read=%v\n%s%s", r.code, hits.Load(), !bytes.Equal(entry, after), err, r.out, r.err)
	}
	if !strings.Contains(r.out+r.err, "truncated event stream") {
		t.Fatalf("missing safe diagnostic: %s%s", r.out, r.err)
	}
	if r := x.run(repo, "verify", "--strict"); r.code != 5 {
		t.Fatalf("source must remain stale, verify exit=%d", r.code)
	}
}
