package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/edynasty/RepoWiki/internal/generate"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func TestRunHistoryExecutorProjection(t *testing.T) {
	testenv.Isolate(t)
	dir := t.TempDir()
	e := testenv.Open(t, dir)
	st := observe.NewStore(e.P.StateDir())
	const id = "20261203T010203Z-history"
	for _, tc := range []struct {
		name, label, want, column string
	}{
		{"ascii", "agent:omp", "agent:omp", "agent:omp         "},
		{"ascii-exact", "abcdefghijklmnopqr", "abcdefghijklmnopqr", "abcdefghijklmnopqr"},
		{"chinese", "生产研究集群缓存评测 (openai-chat:flash)", "生产研究集群缓存评测 (openai-chat:flash)", "生产研究集群缓存… "},
		{"mixed", "abc中文Mix日本語測試", "abc中文Mix日本語測試", "abc中文Mix日本語… "},
		{"japanese", "日本語カタカナのモデル", "日本語カタカナのモデル", "日本語カタカナの… "},
		{"four-byte-letter", strings.Repeat("𐐀", 24), strings.Repeat("𐐀", 24), strings.Repeat("𐐀", 17) + "…"},
		{"max-length", strings.Repeat("界", 42), strings.Repeat("界", 42), strings.Repeat("界", 8) + "… "},
		{"emoji-is-not-a-label", "model😁", "", "-                 "},
		{"api-key", "sk-test-syntheticfixture01234567", "", "-                 "},
		{"bearer", "Bearer syntheticfixture987654321", "", "-                 "},
		{"url-userinfo", "https://fixture:synthetic@example.invalid", "", "-                 "},
		{"invalid-utf8", "model\xff", "", "-                 "},
		{"control", "model\x1b[1m", "", "-                 "},
		{"format", "model\u202etest", "", "-                 "},
		{"whitespace", " model", "", "-                 "},
		{"overlong", strings.Repeat("界", 43), "", "-                 "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Seed retained files directly: current writers need not accept these values.
			run := st.RunDir(id)
			if err := os.MkdirAll(run, 0700); err != nil {
				t.Fatal(err)
			}
			files := map[string][]byte{}
			put := func(name string, value any, jsonl bool) {
				t.Helper()
				data, err := json.Marshal(value)
				if err != nil {
					t.Fatal(err)
				}
				if jsonl {
					data = append(data, '\n')
				}
				path := filepath.Join(run, name)
				if err := os.WriteFile(path, data, 0600); err != nil {
					t.Fatal(err)
				}
				files[path] = data
			}
			put("run.json", observe.RunMeta{SchemaVersion: observe.SchemaVersion, RunID: id, Operation: "generate", Executor: tc.label, Status: "completed", Planned: 3, Published: 2}, false)
			put("summary.json", generate.Report{Run: id, Operation: "generate", Executor: tc.label, Planned: 3, Published: 2,
				Tasks: []generate.TaskReport{{ID: "overview", Status: generate.StatusPublished}}}, false)
			put("events.jsonl", observe.Event{SchemaVersion: observe.SchemaVersion, Sequence: 1, RunID: id, Type: observe.EventRunStarted, Executor: tc.label}, true)

			cli := func(args ...string) []byte {
				t.Helper()
				var out, stderr bytes.Buffer
				if code := Main(append([]string{"-C", dir}, args...), nil, &out, &stderr); code != 0 || !utf8.Valid(out.Bytes()) || !utf8.Valid(stderr.Bytes()) {
					t.Fatalf("%v: exit=%d stdout=%q stderr=%q", args, code, out.Bytes(), stderr.Bytes())
				}
				if tc.want == "" && (strings.Contains(out.String(), tc.label) || strings.Contains(stderr.String(), tc.label)) {
					t.Fatalf("%v exposed an unsafe label", args)
				}
				return out.Bytes()
			}
			plain := cli("runs", "list")
			if !bytes.Contains(plain, []byte("generate  "+tc.column+" 2/3")) {
				t.Fatalf("list column for %q: %s", tc.name, plain)
			}
			var listed struct{ Runs []observe.RunMeta }
			if data := cli("runs", "list", "--json"); json.Unmarshal(data, &listed) != nil || len(listed.Runs) != 1 || listed.Runs[0].Executor != tc.want {
				t.Fatalf("list lost or exposed executor: %s", data)
			}
			var shown struct {
				Meta   *observe.RunMeta
				Report *generate.Report
			}
			if data := cli("runs", "show", id, "--json"); json.Unmarshal(data, &shown) != nil || shown.Meta == nil || shown.Report == nil || shown.Meta.Executor != tc.want || shown.Report.Executor != tc.want {
				t.Fatalf("show lost or exposed executor: %s", data)
			}
			if rep := generate.LastRun(e); rep == nil || rep.Executor != tc.want {
				t.Fatalf("latest report lost or exposed executor: %+v", rep)
			}
			for _, data := range [][]byte{cli("runs", "show", id), cli("runs", "watch", id, "--output", "plain")} {
				if tc.want != "" && !bytes.Contains(data, []byte(tc.want)) {
					t.Fatalf("plain report lost executor: %s", data)
				}
			}
			var watched observe.Event
			if line, _, _ := bytes.Cut(cli("runs", "watch", id, "--output", "jsonl"), []byte{'\n'}); json.Unmarshal(line, &watched) != nil || watched.Executor != tc.want {
				t.Fatalf("watch lost or exposed executor: %s", line)
			}
			var logged struct{ Events []observe.Event }
			if data := cli("logs", "--run", id, "--json"); json.Unmarshal(data, &logged) != nil || len(logged.Events) != 1 || logged.Events[0].Executor != tc.want {
				t.Fatalf("logs lost or exposed executor: %s", data)
			}
			cli("logs", "--run", id)
			for path, want := range files {
				if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, want) {
					t.Fatalf("read-only commands modified %s: %v", filepath.Base(path), err)
				}
			}
		})
	}
}
