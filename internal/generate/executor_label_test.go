package generate

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/testenv"
	"github.com/edynasty/RepoWiki/internal/userconfig"
)

func TestNamedAPIProfileExecutorIdentityPersistsAndSeparatesCacheKey(t *testing.T) {
	cases := []struct {
		profile string
		model   string
		want    string
	}{
		{"deepseek", "combo/deepseek-v4.1-flash", "deepseek (openai-chat:combo/deepseek-v4.1-flash)"},
		{"fixture", "fixture-deepseek", "fixture (openai-chat:fixture-deepseek)"},
	}
	keys := make([]string, 0, len(cases))
	for _, tc := range cases {
		t.Run(tc.profile, func(t *testing.T) {
			testenv.Isolate(t)
			dir := sampleProject(t)
			e := testenv.Open(t, dir)
			var calls int
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				calls++
				w.Header().Set("Content-Type", "application/json")
				if calls == 1 {
					writeCompletion(w, "", `[{"id":"read-readme","type":"function","function":{"name":"read_file","arguments":"{\"path\":\"README.md\",\"start_line\":1,\"end_line\":5}"}}]`)
					return
				}
				writeCompletion(w, entryFor("overview", "overview", "README.md"), "")
			}))
			defer srv.Close()

			meter := llm.NewMeter(llm.Budget{MaxRequests: 5, MaxTokens: 100000})
			exec, err := NewModelExecutorFromProfile(tc.profile, userconfig.ExecutorProfile{
				Type: userconfig.ExecutorAPI, Protocol: userconfig.ProtocolOpenAIChat,
				BaseURL: srv.URL, Model: tc.model,
			}, meter, e.Root, nil, "en")
			if err != nil {
				t.Fatal(err)
			}
			rep, err := Run(context.Background(), e, Options{
				Executor: exec, Operation: "generate", Only: []string{"overview"}, Repairs: -1,
			})
			if err != nil || rep.Published != 1 {
				t.Fatalf("Run failed: rep=%+v err=%v", rep, err)
			}
			if rep.Executor != tc.want {
				t.Fatalf("rep.Executor = %q, want %q", rep.Executor, tc.want)
			}
			if rep.Breakdown == nil || len(rep.Breakdown.Requests) != 2 || rep.Breakdown.Requests[0].PrefixFamily == "" {
				t.Fatalf("missing request breakdown prefix family: %+v", rep.Breakdown)
			}
			keys = append(keys, rep.Breakdown.Requests[0].PrefixFamily)

			st := observe.NewWorktreeStore(e.P.Home, filepath.Base(e.P.StateDir()))
			rec, err := st.Resolve(rep.Run)
			if err != nil {
				t.Fatal(err)
			}
			if rec.Meta.Executor != tc.want {
				t.Fatalf("run.json Executor = %q, want %q", rec.Meta.Executor, tc.want)
			}
			var summary Report
			if err := json.Unmarshal(rec.SummaryBytes, &summary); err != nil {
				t.Fatal(err)
			}
			if summary.Executor != tc.want {
				t.Fatalf("summary.json Executor = %q, want %q", summary.Executor, tc.want)
			}
			log, err := st.OpenEvents(*rec)
			if err != nil {
				t.Fatal(err)
			}
			defer log.Close()
			var evCount int
			if _, err := log.Read(true, func(ev observe.Event) error {
				evCount++
				if ev.Executor != tc.want {
					t.Errorf("event %s (#%d) Executor = %q, want %q", ev.Type, ev.Sequence, ev.Executor, tc.want)
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if evCount == 0 {
				t.Fatal("expected recorded events in events.jsonl")
			}
		})
	}
	if len(keys) == 2 && keys[0] == keys[1] {
		t.Fatalf("distinct named API profiles collapsed to identical PrefixFamily %q", keys[0])
	}
	if k1, k2 := buildPromptCacheKey("/repo", "demo", "en", cases[0].want, "ctx"), buildPromptCacheKey("/repo", "demo", "en", cases[1].want, "ctx"); k1 == k2 {
		t.Fatalf("buildPromptCacheKey ignored distinct executor labels: %q == %q", k1, k2)
	}
}
