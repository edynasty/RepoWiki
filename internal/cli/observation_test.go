package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/generate"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

type failedOutput struct{}

func (failedOutput) Write([]byte) (int, error) { return 0, errors.New("closed stdout fixture") }

func TestRunFramingBeforeDiscoveryAndOnWriteFailure(t *testing.T) {
	testenv.Isolate(t)
	for _, tc := range []struct {
		args []string
		code int
		kind string
	}{
		{[]string{"generate", "--nonesuch", "--output", "jsonl"}, ExitUsage, "run.failed"},
		{[]string{"--json", "generate", "--output=jsonl"}, ExitUsage, "run.failed"},
		{[]string{"generate", "--output=json"}, ExitNotInitialized, ""},
		{[]string{"runs", "watch", "--output=jsonl"}, ExitNotInitialized, "run.failed"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			var out, stderr bytes.Buffer
			args := append([]string{"-C", t.TempDir()}, tc.args...)
			code := Main(args, strings.NewReader(""), &out, &stderr)
			var got map[string]any
			if code != tc.code || json.Unmarshal(out.Bytes(), &got) != nil {
				t.Fatalf("exit=%d out=%q err=%q", code, &out, &stderr)
			}
			if tc.kind != "" && (got["type"] != tc.kind || strings.Count(out.String(), "\n") != 1) {
				t.Fatalf("bad stream %q", &out)
			}
			stderr.Reset()
			if code := Main(args, nil, failedOutput{}, &stderr); code != ExitFailure || !strings.Contains(stderr.String(), "closed stdout fixture") {
				t.Fatalf("write error: exit=%d %q", code, &stderr)
			}
		})
	}
}

func TestJSONLDryRunPublishesNonemptyPlanAndNoopFrame(t *testing.T) {
	testenv.Isolate(t)
	dir := t.TempDir()
	if code := Main([]string{"-C", dir, "init"}, nil, io.Discard, io.Discard); code != 0 {
		t.Fatal(code)
	}
	for _, tc := range []struct {
		args    []string
		status  string
		planned bool
	}{
		{[]string{"generate", "--dry-run", "--only", "overview", "--output=jsonl"}, "dry_run", true},
		{[]string{"update", "--output=jsonl"}, "noop", false},
	} {
		var out bytes.Buffer
		stderr := new(bytes.Buffer)
		code := Main(append([]string{"-C", dir}, tc.args...), nil, &out, stderr)
		var frame struct {
			Type, Status string
			Plan         []struct{ ID string }
		}
		if code != 0 || json.Unmarshal(out.Bytes(), &frame) != nil || frame.Type != "run.completed" || frame.Status != tc.status || (len(frame.Plan) > 0) != tc.planned {
			t.Fatalf("%v exit=%d %s / %s", tc.args, code, &out, stderr)
		}
		if tc.planned && frame.Plan[0].ID != "overview" {
			t.Fatal(fmt.Sprint(frame.Plan))
		}
	}
}

func TestRenderRunIncludesCatalogNote(t *testing.T) {
	var emptyOut bytes.Buffer
	renderRun(&emptyOut, &generate.Report{
		CatalogNote: "目录增量演进失败，继续更新已有章节：boom",
	})
	if !strings.Contains(emptyOut.String(), "catalog evolution note: 目录增量演进失败") {
		t.Fatalf("empty run output missing catalog note: %q", emptyOut.String())
	}

	var nonEmptyOut bytes.Buffer
	renderRun(&nonEmptyOut, &generate.Report{
		Run:         "run-1",
		Operation:   "update",
		Executor:    "codex",
		Planned:     1,
		Published:   1,
		Tasks:       []generate.TaskReport{{ID: "overview", Action: "refresh", Status: generate.StatusPublished}},
		CatalogNote: "目录增量演进未产生目录变更（模型未返回可挂载的新增/扩展项）",
	})
	if !strings.Contains(nonEmptyOut.String(), "catalog evolution note: 目录增量演进未产生目录变更") {
		t.Fatalf("non-empty run output missing catalog note: %q", nonEmptyOut.String())
	}
}
