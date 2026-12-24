package generate

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func TestToolsWithOptionsCapsReadLines(t *testing.T) {
	dir := t.TempDir()
	var sb strings.Builder
	for i := 1; i <= 200; i++ {
		sb.WriteString("line content\n")
	}
	root := mustWriteRoot(t, dir, map[string]string{"big.go": sb.String()})
	tools := ToolsWithOptions(root, &ReadLog{}, nil, ToolOptions{MaxReadLines: 60})
	var readToolIdx = -1
	for i, tl := range tools {
		if tl.Name == "read_file" {
			readToolIdx = i
			break
		}
	}
	if readToolIdx < 0 {
		t.Fatal("read_file tool missing")
	}
	if !strings.Contains(tools[readToolIdx].Description, "at most 60 lines") {
		t.Fatalf("unexpected description: %s", tools[readToolIdx].Description)
	}
	out, _, err := tools[readToolIdx].ContextAware(context.Background(), json.RawMessage(`{"path":"big.go"}`), nil)
	if err != nil {
		t.Fatalf("read_file failed: %v", err)
	}
	if !strings.Contains(out, "(lines 1-60 of 200)") || !strings.Contains(out, "[continues; read from line 61]") {
		t.Fatalf("expected 60-line cap, got:\n%s", out[:min(len(out), 300)])
	}
}

func TestBuildOmpOverlayYAMLAndStaticPrefix(t *testing.T) {
	a := &AgentExecutor{
		ContextTokens: 32768,
		MaxReadLines:  120,
	}
	yml := a.buildOmpOverlayYAML()
	for _, want := range []string{
		"readLineNumbers: true",
		"defaultLimit: 80",
		"summarize:\n    enabled: true",
		"minTotalLines: 81",
		"unfoldUntil: 0",
		"supersedeReads: true",
		"thresholdTokens: 26214",
		"keepRecentTokens: 16384",
		"v2RetainedMessageBudget: 19660",
	} {
		if !strings.Contains(yml, want) {
			t.Fatalf("omp overlay missing %q:\n%s", want, yml)
		}
	}

	reqA := &Request{
		Project:        "demo",
		Language:       "zh-CN",
		ProjectContext: "{}",
		ContextTokens:  32768,
		MaxReadLines:   120,
		Task:           plan.Task{ID: "modules/a", Kind: "module"},
	}
	reqB := &Request{
		Project:        "demo",
		Language:       "zh-CN",
		ProjectContext: "{}",
		ContextTokens:  32768,
		MaxReadLines:   120,
		Task:           plan.Task{ID: "modules/b", Kind: "module"},
	}
	pa := AgentStaticPrefix(reqA)
	pb := AgentStaticPrefix(reqB)
	if pa != pb {
		t.Fatalf("AgentStaticPrefix must remain byte-identical across sibling tasks")
	}
	if !strings.Contains(pa, "at most 120 lines") || !strings.Contains(pa, "~32768-token window") {
		t.Fatalf("AgentStaticPrefix missing input/context caps:\n%s", pa)
	}
}

func TestAgentHintsFollowNormalReadWindow(t *testing.T) {
	testenv.Isolate(t)
	dir := testenv.PlainProject(t, map[string]string{
		"short.go":  workpackEGoFile(60),
		"medium.go": workpackEGoFile(180),
	})
	r := runner{eng: testenv.Open(t, dir), o: Options{Executor: &AgentExecutor{}, MaxReadLines: 400}}
	task := plan.Task{ID: "modules/demo", Action: plan.ActionCreate, Read: []string{"short.go", "medium.go"}}
	req, _, _ := r.prepare(context.Background(), task)
	prompt := AgentPrompt(req)
	if !strings.Contains(prompt, "func Verify (180-180)") || strings.Contains(prompt, "func Verify (60-60)") {
		t.Fatal("expected a direct jump to the medium file's declaration, without outlining the short file")
	}
	r.o.MaxReadLines = 40
	req, _, _ = r.prepare(context.Background(), task)
	if !strings.Contains(AgentPrompt(req), "func Verify (60-60)") {
		t.Fatal("smaller configured read window should also expose short.go's declaration")
	}
}

func mustWriteRoot(t *testing.T, dir string, files map[string]string) *fsx.Root {
	t.Helper()
	for rel, content := range files {
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	root, err := fsx.Open(dir, nil, nil)
	if err != nil {
		t.Fatalf("fsx.Open: %v", err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return root
}
