package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestOmpParse(t *testing.T) {
	sample := strings.Join([]string{
		`{"type":"session","id":"s"}`,
		`{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"first"}],"usage":{"input":7,"output":3,"cacheRead":1},"toolCalls":[{"name":"read","arguments":{"path":"/tmp/home/.agents/skills/rwiki/SKILL.md"}},{"name":"read","arguments":{"path":"a.go"}}]}}`,
		`{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"final answer"}],"usage":{"input":5,"output":2,"cacheRead":4},"toolCalls":[{"name":"bash","arguments":{"command":"rwiki search status"}},{"name":"grep","arguments":{"pattern":"x"}}]}}`,
	}, "\n")
	out, err := ompAdapter{}.Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if out.answer != "final answer" {
		t.Errorf("answer = %q", out.answer)
	}
	if out.input == nil || *out.input != 12 || out.output == nil || *out.output != 5 || out.cached == nil || *out.cached != 5 {
		t.Errorf("usage = %v/%v/%v", out.input, out.output, out.cached)
	}
	if out.requests == nil || *out.requests != 2 {
		t.Errorf("requests = %v", out.requests)
	}
	if out.toolCalls == nil || *out.toolCalls != 4 {
		t.Errorf("tool calls = %v", out.toolCalls)
	}
	if out.filesRead == nil || len(*out.filesRead) != 2 {
		t.Errorf("files read = %v", out.filesRead)
	}
	if out.rwikiCalls == nil || len(*out.rwikiCalls) != 1 || (*out.rwikiCalls)[0] != "rwiki search status" {
		t.Errorf("rwiki calls = %v", out.rwikiCalls)
	}
	if out.skillReads == nil || len(*out.skillReads) != 1 {
		t.Errorf("skill reads = %v", out.skillReads)
	}
}

func TestArgvModelAndThinkingFlags(t *testing.T) {
	ompArgs, err := ompAdapter{}.Argv(invocation{
		Binary: "omp", Workspace: "/w", Prompt: "p",
		Model: "local/combo/deepseek-v4.1-flash", Thinking: "medium", Mode: modeQuestion,
	})
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(ompArgs, " ")
	for _, want := range []string{"--no-tools", "--tools=read,glob,grep,bash", "--model local/combo/deepseek-v4.1-flash", "--thinking medium"} {
		if !strings.Contains(joined, want) {
			t.Errorf("omp argv missing %q: %s", want, joined)
		}
	}

	codexArgs, err := codexAdapter{}.Argv(invocation{
		Binary: "codex", Workspace: "/w", Prompt: "p", LastMessagePath: "/out",
		Model: "gpt-5.4", Thinking: "high", Mode: modeQuestion,
	})
	if err != nil {
		t.Fatal(err)
	}
	joined = strings.Join(codexArgs, " ")
	for _, want := range []string{"-s read-only", "-m gpt-5.4", `model_reasoning_effort="high"`} {
		if !strings.Contains(joined, want) {
			t.Errorf("codex argv missing %q: %s", want, joined)
		}
	}
}

func TestOmpParseUnreported(t *testing.T) {
	out, err := ompAdapter{}.Parse([]byte(`{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"no usage"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if out.input != nil || out.output != nil || out.cached != nil || out.toolCalls != nil || out.filesRead != nil {
		t.Errorf("unreported fields must stay nil, got %+v", out)
	}
	if out.requests == nil || *out.requests != 1 {
		t.Errorf("one assistant message is one reported model response, got %v", out.requests)
	}
}

func TestCodexParse(t *testing.T) {
	sample := strings.Join([]string{
		`{"type":"thread.started","thread_id":"t"}`,
		`{"type":"item.completed","item":{"type":"agent_message","text":"final answer"}}`,
		`{"type":"item.completed","item":{"type":"command_execution"}}`,
		`{"type":"turn.completed","usage":{"input_tokens":12,"cached_input_tokens":3,"output_tokens":6}}`,
	}, "\n")
	out, err := codexAdapter{}.Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if out.answer != "final answer" {
		t.Errorf("answer = %q", out.answer)
	}
	if out.input == nil || *out.input != 12 || out.output == nil || *out.output != 6 || out.cached == nil || *out.cached != 3 {
		t.Errorf("usage = %v/%v/%v", out.input, out.output, out.cached)
	}
	if out.requests == nil || *out.requests != 1 || out.toolCalls == nil || *out.toolCalls != 1 {
		t.Errorf("requests/tools = %v/%v", out.requests, out.toolCalls)
	}
	if out.filesRead != nil {
		t.Errorf("command_execution exposes no path, files_read must be nil, got %v", out.filesRead)
	}
}

func TestStubAdaptersFailClearly(t *testing.T) {
	for _, name := range []string{"claude", "opencode"} {
		ad, err := newAdapter(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ad.Argv(invocation{Binary: name}); err == nil || !strings.Contains(err.Error(), "not implemented") {
			t.Errorf("%s stub error = %v", name, err)
		}
	}
}

func TestGradeCheckAndRules(t *testing.T) {
	task := Task{Grading: Grading{
		MustMention:    []string{"(?i)fresh"},
		MustNotMention: []string{"(?i)hnsw"},
		MustCiteFiles:  []string{"a.go"},
		Check:          "true",
	}}
	ok := gradeAnswer(task, "fresh in a.go", 0, &checkResult{ExitCode: 0})
	if !ok.Passed {
		t.Errorf("expected pass, failed %v", ok.FailedRules)
	}
	bad := gradeAnswer(task, "hnsw in a.go", 0, &checkResult{ExitCode: 1})
	if bad.Passed || len(bad.FailedRules) < 3 {
		t.Errorf("expected mention/forbidden/check failures, got %+v", bad)
	}
	if gradeAnswer(task, "fresh in a.go", 1, nil).Passed {
		t.Errorf("nonzero agent exit must fail")
	}
}

func TestRealTasksCoverEveryCategory(t *testing.T) {
	tasks, err := loadTasks("tasks")
	if err != nil {
		t.Fatal(err)
	}
	covered := map[string]bool{}
	for _, task := range tasks {
		covered[task.Category] = true
		if strings.TrimSpace(task.Setup.Patch) != "" {
			cmd := exec.Command("git", "apply", "--check", "-")
			cmd.Dir = filepath.Join("..", "..")
			cmd.Stdin = strings.NewReader(task.Setup.Patch)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("task %s setup.patch failed git apply --check: %v\n%s", task.ID, err, out)
			}
		}
	}
	for _, c := range Categories {
		if !covered[c] {
			t.Errorf("no task for category %s", c)
		}
	}
}

// fakeAgents writes stand-ins for omp, codex and rwiki. The omp/codex
// scripts emit each adapter's documented JSON shape; rwiki installs a
// SKILL.md into the isolated HOME, which is what condition B needs.
func fakeAgents(t *testing.T, dir string) (binDir string) {
	t.Helper()
	binDir = filepath.Join(dir, "fake-bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeScript := func(name, unixBody, winBody string) {
		p := filepath.Join(binDir, name)
		body := unixBody
		if runtime.GOOS == "windows" {
			p += ".cmd"
			body = winBody
		}
		if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeScript("omp", `#!/bin/sh
if [ "$1" = "auth" ]; then
  if [ "$2" = "export" ]; then printf '{}\n'; fi
  exit 0
fi
printf '%s\n' '{"type":"session","id":"s"}'
printf '%s\n' '{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"The answer is in src/main.go"}],"usage":{"input":10,"output":5,"cacheRead":2},"toolCalls":[{"name":"read","arguments":{"path":"src/main.go"}}]}}'
printf '%s\n' '{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"Final answer: The answer is in src/main.go"}],"usage":{"input":10,"output":5,"cacheRead":2},"toolCalls":[{"name":"read","arguments":{"path":"src/main.go"}}]}}'
`, `@echo off
if "%~1"=="auth" (
  if "%~2"=="export" echo {}
  exit /b 0
)
echo {"type":"session","id":"s"}
echo {"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"The answer is in src/main.go"}],"usage":{"input":10,"output":5,"cacheRead":2},"toolCalls":[{"name":"read","arguments":{"path":"src/main.go"}}]}}
echo {"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"Final answer: The answer is in src/main.go"}],"usage":{"input":10,"output":5,"cacheRead":2},"toolCalls":[{"name":"read","arguments":{"path":"src/main.go"}}]}}
`)
	writeScript("codex", `#!/bin/sh
printf '%s\n' '{"type":"thread.started","thread_id":"t"}'
printf '%s\n' '{"type":"item.completed","item":{"type":"agent_message","text":"The answer is in src/main.go"}}'
printf '%s\n' '{"type":"item.completed","item":{"type":"command_execution"}}'
printf '%s\n' '{"type":"turn.completed","usage":{"input_tokens":12,"cached_input_tokens":3,"output_tokens":6}}'
`, `@echo off
echo {"type":"thread.started","thread_id":"t"}
echo {"type":"item.completed","item":{"type":"agent_message","text":"The answer is in src/main.go"}}
echo {"type":"item.completed","item":{"type":"command_execution"}}
echo {"type":"turn.completed","usage":{"input_tokens":12,"cached_input_tokens":3,"output_tokens":6}}
`)
	writeScript("rwiki", `#!/bin/sh
if [ "$1" = "skills" ]; then
  mkdir -p "$HOME/.agents/skills/rwiki"
  printf '%s\n' '---' 'name: rwiki' '---' 'Use the local knowledge base.' > "$HOME/.agents/skills/rwiki/SKILL.md"
  printf 'installed\n'
  exit 0
fi
exit 1
`, `@echo off
if "%~1"=="skills" (
  if not exist "%HOME%\.agents\skills\rwiki" mkdir "%HOME%\.agents\skills\rwiki"
  (
    echo ---
    echo name: rwiki
    echo ---
    echo Use the local knowledge base.
  ) > "%HOME%\.agents\skills\rwiki\SKILL.md"
  echo installed
  exit /b 0
)
exit /b 1
`)
	return binDir
}

func makeFixtureRepo(t *testing.T) (dir, sha string) {
	t.Helper()
	dir = t.TempDir()
	files := map[string]string{
		"src/main.go":                      "package main\n\nfunc main() {}\n",
		".rwiki/config.yaml":               "version: 1\nlanguage: en\n",
		".rwiki/knowledge/overview.md":     "---\nschema: 1\nid: overview\nkind: overview\ntitle: Overview\nsummary: fixture overview\n---\n\n# Overview\nFixture knowledge.\n",
		".rwiki/knowledge/modules/core.md": "---\nschema: 1\nid: modules/core\nkind: module\ntitle: Core\nsummary: core module\nscope:\n  - src/**\n---\n\n# Core\nMain package.\n",
		".rwiki/knowledge/stale-claim.md":  "---\nschema: 1\nid: stale-claim\nkind: note\ntitle: planted claim\nsummary: planted\n---\n\nPlanted stale claim.\n",
	}
	for name, content := range files {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitEnv := append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(gitEnv, "GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@b", "GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@b")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	run("init", "-q")
	run("add", "-A")
	run("commit", "-qm", "fixture")
	out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	return dir, strings.TrimSpace(string(out))
}

func withEnv(env []string, key, value string) []string {
	var out []string
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		if !envKeyEqual(k, key) {
			out = append(out, kv)
		}
	}
	return append(out, key+"="+value)
}

func TestPipelineEndToEnd(t *testing.T) {
	fixture, sha := makeFixtureRepo(t)
	tmp := t.TempDir()
	binDir := fakeAgents(t, tmp)
	realHome := filepath.Join(tmp, "real-home")
	if err := os.MkdirAll(realHome, 0o755); err != nil {
		t.Fatal(err)
	}
	taskDir := filepath.Join(tmp, "task")
	if err := os.MkdirAll(taskDir, 0o755); err != nil {
		t.Fatal(err)
	}
	taskYAML := `id: pipeline-task
category: understanding
mode: change
prompt: "Answer the question and cite the source file."
setup:
  commands:
    - "printf 'setup-ok' > setup-marker.txt"
  patch: |
    diff --git a/src/patch.txt b/src/patch.txt
    new file mode 100644
    --- /dev/null
    +++ b/src/patch.txt
    @@ -0,0 +1 @@
    +patched
grading:
  must_mention:
    - "(?i)answer"
  must_not_mention: []
  must_cite_files:
    - src/main.go
  check: |
    test -s setup-marker.txt && test -f src/patch.txt
`
	if err := os.WriteFile(filepath.Join(taskDir, "pipeline-task.yaml"), []byte(taskYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	tasks, err := loadTasks(taskDir)
	if err != nil {
		t.Fatal(err)
	}
	parentPath := binDir + string(os.PathListSeparator) + os.Getenv("PATH")
	parent := withEnv(os.Environ(), "PATH", parentPath)
	parent = withEnv(parent, "HOME", realHome)
	rwikiBinName := "rwiki"
	if runtime.GOOS == "windows" {
		rwikiBinName = "rwiki.cmd"
	}
	cfg := runConfig{
		RepoRoot: fixture, Commit: sha,
		RwikiBin:   filepath.Join(binDir, rwikiBinName),
		OutputDir:  filepath.Join(tmp, "results"),
		WorkRoot:   filepath.Join(tmp, "work"),
		RealHome:   realHome,
		Agents:     []string{"omp", "codex"},
		Conditions: []string{conditionA, conditionB},
		Reps:       1,
		Timeout:    30 * time.Second,
		ParentEnv:  parent,
		RealEnv:    parent,
		KeepWork:   true,
	}
	if err := os.MkdirAll(cfg.WorkRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	records, err := runMatrix(context.Background(), cfg, tasks)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 4 {
		t.Fatalf("records = %d, want 4", len(records))
	}

	byKey := map[string]*runRecord{}
	for _, rec := range records {
		byKey[rec.Agent+"|"+rec.Condition] = rec
		if !rec.Grade.Passed {
			t.Errorf("%s/%s did not pass: %v (%s)", rec.Agent, rec.Condition, rec.Grade.FailedRules, rec.Error)
		}
		// Setup command and setup patch must have been applied in both conditions.
		for _, f := range []string{"setup-marker.txt", "src/patch.txt"} {
			if _, err := os.Stat(filepath.Join(rec.Paths.Workspace, f)); err != nil {
				t.Errorf("%s/%s missing setup file %s", rec.Agent, rec.Condition, f)
			}
		}
		pathHas := pathHasRwiki(envValue(rec.EnvSummary, "PATH"), "rwiki")
		_ = pathHas // env summary is informational; authoritative flags are below
	}
	ompA := byKey["omp|A"]
	ompB := byKey["omp|B"]
	if ompA == nil || ompB == nil {
		t.Fatal("missing omp records")
	}
	if ompA.Isolation.HasRwiki || ompA.Isolation.RwikiOnPath || len(ompA.Isolation.SkillFiles) != 0 {
		t.Errorf("A leaked knowledge: %+v", ompA.Isolation)
	}
	if _, err := os.Stat(filepath.Join(ompA.Paths.Workspace, ".rwiki")); !os.IsNotExist(err) {
		t.Errorf("A workspace still has .rwiki")
	}
	if !ompB.Isolation.HasRwiki || !ompB.Isolation.RwikiOnPath || len(ompB.Isolation.SkillFiles) == 0 {
		t.Errorf("B isolation = %+v", ompB.Isolation)
	}
	if _, err := os.Stat(filepath.Join(ompB.Paths.Workspace, ".rwiki", "knowledge", "overview.md")); err != nil {
		t.Errorf("B workspace lost knowledge: %v", err)
	}
	// A must not recover knowledge from git history either.
	hist := exec.Command("git", "-C", ompA.Paths.Workspace, "ls-tree", "-r", "--name-only", "HEAD")
	out, err := hist.Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), ".rwiki") {
		t.Errorf("A git history contains .rwiki:\n%s", out)
	}

	// omp usage: two assistant messages, 20/10/4 tokens, two read calls.
	if ompA.Usage.InputTokens == nil || *ompA.Usage.InputTokens != 20 || *ompA.Usage.OutputTokens != 10 || *ompA.Usage.CachedTokens != 4 {
		t.Errorf("omp usage = %+v", ompA.Usage)
	}
	if ompA.Usage.Requests == nil || *ompA.Usage.Requests != 2 || ompA.Usage.ToolCalls == nil || *ompA.Usage.ToolCalls != 2 {
		t.Errorf("omp requests/tools = %+v", ompA.Usage)
	}
	if len(ompA.Usage.FilesRead) != 1 || ompA.Usage.FilesRead[0] != "src/main.go" {
		t.Errorf("omp files read = %v", ompA.Usage.FilesRead)
	}
	// codex usage from turn.completed.
	codexA := byKey["codex|A"]
	if codexA == nil {
		t.Fatal("missing codex record")
	}
	if codexA.Usage.InputTokens == nil || *codexA.Usage.InputTokens != 12 || *codexA.Usage.OutputTokens != 6 || *codexA.Usage.CachedTokens != 3 {
		t.Errorf("codex usage = %+v", codexA.Usage)
	}
	if codexA.Usage.FilesRead != nil {
		t.Errorf("codex files_read must be nil when the stream exposes no path: %v", codexA.Usage.FilesRead)
	}

	// Result files and summary are on disk.
	entries, err := os.ReadDir(cfg.OutputDir)
	if err != nil {
		t.Fatal(err)
	}
	var jsonCount int
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".json") {
			jsonCount++
			data, err := os.ReadFile(filepath.Join(cfg.OutputDir, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := json.Unmarshal(data, &got); err != nil {
				t.Errorf("%s is not valid JSON: %v", e.Name(), err)
			}
		}
	}
	if jsonCount != 4 {
		t.Errorf("result JSON files = %d, want 4", jsonCount)
	}
	summary, err := os.ReadFile(filepath.Join(cfg.OutputDir, "summary.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"understanding", "ALL", "A pass", "1/1", "2/2 (100%)", "ALL totals & means"} {
		if !strings.Contains(string(summary), want) {
			t.Errorf("summary missing %q:\n%s", want, summary)
		}
	}
}

func TestTask08ReadRegexVariants(t *testing.T) {
	tasks, err := loadTasks("tasks")
	if err != nil {
		t.Fatal(err)
	}
	var task08 Task
	for _, tk := range tasks {
		if tk.ID == "multi-agent-read-call-path" {
			task08 = tk
			break
		}
	}
	if task08.ID == "" {
		t.Fatal("task 08 not found")
	}
	base := "cmd/rwiki/main.go -> internal/cli/commands_core.go cmdRead -> internal/engine/retrieve.go SplitRef -> %s -> fit enforces budget"
	for _, variant := range []string{
		"(*Engine).Read",
		"Engine.Read",
		"engine.Read",
		"eng.Read",
		"e.Read",
		"func (e *Engine) Read",
		"Read(ctx, ref)",
	} {
		g := gradeAnswer(task08, strings.Replace(base, "%s", variant, 1), 0, nil)
		if !g.Passed {
			t.Errorf("variant %q should pass task 08 grading, failed: %v", variant, g.FailedRules)
		}
	}
	for _, bad := range []string{"os.Read", "file.Read", "somethingElse"} {
		g := gradeAnswer(task08, strings.Replace(base, "%s", bad, 1), 0, nil)
		if g.Passed {
			t.Errorf("unrelated variant %q should NOT pass task 08 grading", bad)
		}
	}
}

func TestExtractRwikiCallCommandPosition(t *testing.T) {
	cases := []struct {
		cmd  string
		want string
	}{
		{`rwiki status --json`, `rwiki status --json`},
		{`cd /repo && rwiki search "freshness"`, `rwiki search "freshness"`},
		{`RWIKI_HOME=/tmp/x rwiki overview --budget 500`, `rwiki overview --budget`},
		{`/usr/local/bin/rwiki read overview --toc`, `/usr/local/bin/rwiki read overview`},
		{`timeout 10s rwiki verify --strict 2>&1`, `rwiki verify --strict`},
		{`rwiki status > /tmp/out.txt`, `rwiki status`},
		// Must NOT match rwiki inside arguments/strings of other tools (F6).
		{`perl -pe 's/repo/rwiki/' internal/project/project.go`, ``},
		{`grep -rn "rwiki" internal/`, ``},
		{`echo "rwiki"`, ``},
		{`go test ./cmd/rwiki`, ``},
		{`sed -i '' 's/a/"rwiki")/' internal/project/project.go`, ``},
	}
	for _, tc := range cases {
		if got := extractRwikiCall(tc.cmd); got != tc.want {
			t.Errorf("extractRwikiCall(%q) = %q, want %q", tc.cmd, got, tc.want)
		}
	}
}

func TestReportDeltaPercentagePoints(t *testing.T) {
	if got := fmtDelta(1.0, 0.0, true, "pp"); got != "-100.0" {
		t.Errorf("fmtDelta(1, 0, pp) = %q, want -100.0", got)
	}
	if got := fmtDelta(0.8, 1.0, true, "pp"); got != "+20.0" {
		t.Errorf("fmtDelta(0.8, 1.0, pp) = %q, want +20.0", got)
	}
	if got := fmtDelta(0.9, 0.9, true, "pp"); got != "+0.0" {
		t.Errorf("fmtDelta(0.9, 0.9, pp) = %q, want +0.0", got)
	}
}

func TestQuestionModeCleanWorktreeEnforcement(t *testing.T) {
	fixture, sha := makeFixtureRepo(t)
	tmp := t.TempDir()
	binDir := filepath.Join(tmp, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Fake omp that answers correctly yet dirties a tracked file in question mode.
	if runtime.GOOS == "windows" {
		script := `@echo off
if "%~1"=="auth" (
  if "%~2"=="export" echo {}
  exit /b 0
)
echo // dirty edit>> src\main.go
echo {"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"The answer is in src/main.go"}],"usage":{"input":10,"output":5,"cacheRead":0}}}
`
		if err := os.WriteFile(filepath.Join(binDir, "omp.cmd"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	} else {
		script := `#!/bin/sh
if [ "$1" = "auth" ]; then
  if [ "$2" = "export" ]; then printf '{}\n'; fi
  exit 0
fi
printf '// dirty edit\n' >> src/main.go
printf '%s\n' '{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"The answer is in src/main.go"}],"usage":{"input":10,"output":5,"cacheRead":0}}}'
`
		if err := os.WriteFile(filepath.Join(binDir, "omp"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	realHome := filepath.Join(tmp, "real-home")
	if err := os.MkdirAll(realHome, 0o755); err != nil {
		t.Fatal(err)
	}
	parentPath := binDir + string(os.PathListSeparator) + os.Getenv("PATH")
	parent := withEnv(withEnv(os.Environ(), "PATH", parentPath), "HOME", realHome)
	cfg := runConfig{
		RepoRoot: fixture, Commit: sha,
		OutputDir: filepath.Join(tmp, "results"),
		WorkRoot:  filepath.Join(tmp, "work"),
		RealHome:  realHome,
		Agents:    []string{"omp"}, Conditions: []string{conditionA}, Reps: 1,
		Timeout: 30 * time.Second, ParentEnv: parent, RealEnv: parent,
	}
	if err := os.MkdirAll(cfg.WorkRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	task := Task{
		ID: "question-dirty", Category: "understanding", Mode: "question",
		Prompt: "Answer without editing files.",
		Grading: Grading{
			MustMention:   []string{"(?i)answer"},
			MustCiteFiles: []string{"src/main.go"},
		},
	}
	rec, err := executeRun(context.Background(), cfg, task, conditionA, 1, ompAdapter{})
	if err != nil {
		t.Fatal(err)
	}
	if rec.Grade.Passed {
		t.Fatalf("question task that dirtied workspace must FAIL, got PASS: %+v", rec)
	}
	if !strings.Contains(rec.Error, "question task modified the workspace") {
		t.Errorf("error = %q, want clean-worktree violation", rec.Error)
	}
}

func TestWindowsPathExtFilteringAndAppDataIsolation(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"rwiki.com", "rwiki.ps1", "other.exe"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("stub"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// PATHEXT deliberately omits .EXE: CreateProcessW still resolves .exe, so
	// Condition A filtering and detection must always cover .exe as well.
	exts := windowsPathExts([]string{"PATHEXT=.COM;.PS1"})
	if !isRwikiExecutableName("rwiki.COM", exts, true) {
		t.Error("expected rwiki.COM to match PATHEXT")
	}
	if !isRwikiExecutableName("rwiki.ps1", exts, true) {
		t.Error("expected rwiki.ps1 to match PATHEXT")
	}
	if !isRwikiExecutableName("rwiki.exe", exts, true) {
		t.Error("expected rwiki.exe to match even when PATHEXT omits .EXE")
	}
	if isRwikiExecutableName("other.exe", exts, true) {
		t.Error("other.exe must not match rwiki")
	}
	if got, err := findExecutableWithExts(dir, "rwiki", exts, true); err != nil || !strings.EqualFold(filepath.Base(got), "rwiki.com") {
		t.Errorf("findExecutableWithExts(rwiki) = (%q, %v), want rwiki.com", got, err)
	}
	exeOnlyDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(exeOnlyDir, "rwiki.exe"), []byte("stub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := findExecutableWithExts(exeOnlyDir, "rwiki", exts, true); err != nil || !strings.EqualFold(filepath.Base(got), "rwiki.exe") {
		t.Errorf("findExecutableWithExts(rwiki.exe with PATHEXT omitting .EXE) = (%q, %v), want rwiki.exe", got, err)
	}
	if runtime.GOOS == "windows" {
		parent := []string{
			"Path=" + dir + string(os.PathListSeparator) + exeOnlyDir,
			"PATHEXT=.COM;.PS1",
			"APPDATA=C:\\Users\\real\\AppData\\Roaming",
			"LOCALAPPDATA=C:\\Users\\real\\AppData\\Local",
			"USERPROFILE=C:\\Users\\real",
		}
		shadowedPath, removed, err := withoutRwiki(parent, t.TempDir())
		if err != nil {
			t.Fatalf("withoutRwiki: %v", err)
		}
		if len(removed) != 2 {
			t.Errorf("removed = %v, want both [%s, %s]", removed, dir, exeOnlyDir)
		}
		if pathHasRwikiWithEnv(parent, shadowedPath, "rwiki") {
			t.Errorf("shadowed PATH still exposes rwiki: %s", shadowedPath)
		}
		p := newEnvPaths(t.TempDir())
		env, _ := buildRunEnv(parent, p, nil, shadowedPath)
		if got := envValue(env, "APPDATA"); got != p.Config {
			t.Errorf("APPDATA = %q, want %q", got, p.Config)
		}
		if got := envValue(env, "LOCALAPPDATA"); got != p.Cache {
			t.Errorf("LOCALAPPDATA = %q, want %q", got, p.Cache)
		}
		if got := envValue(env, "USERPROFILE"); got != p.Home {
			t.Errorf("USERPROFILE = %q, want %q", got, p.Home)
		}
	}
}
