package generate

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/testenv"
	"github.com/edynasty/RepoWiki/internal/userconfig"
)

func TestAgentExecutorPreservesFailedInvocationUsage(t *testing.T) {
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("requires /bin/sh fixture")
	}
	meter := llm.NewMeter(llm.Budget{})
	a, err := NewAgentExecutor("fixture", userconfig.Agent{OutputFormat: "codex-json", Command: []string{"/bin/sh", "-c", `printf '%s\n' '{"type":"turn.completed","usage":{"input_tokens":100,"cached_input_tokens":40,"output_tokens":10}}'; exit 3`}}, t.TempDir(), meter, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = a.invoke(context.Background(), "fixture", nil); err == nil {
		t.Fatal("expected failed invocation")
	}
	s, rows := meter.Stats(), meter.Breakdown().Requests
	if s.Requests != 1 || s.AgentInvocations != 1 || s.HTTPAttempts != 0 || s.Failed != 1 || s.ObservedModelRequests != 1 || s.PromptTokens != 100 || s.CachedTokens != 40 || s.CompletionTokens != 10 || s.OverallCacheHitRate != nil || len(rows) != 1 || !rows[0].NativeUsagePartial {
		t.Fatalf("failed invocation: %+v / %+v", s, rows)
	}
}

func TestBuildAgentSpecCodexAndOMP(t *testing.T) {
	codexSpec, ok := BuildAgentSpec(nil, userconfig.ExecutorProfile{
		Type:            userconfig.ExecutorAgent,
		Preset:          "codex",
		Model:           "gpt-5.4",
		ReasoningEffort: "high",
		Profile:         "work",
	})
	if !ok {
		t.Fatal("BuildAgentSpec(codex) returned !ok")
	}
	if codexSpec.OutputFormat != "codex-json" {
		t.Errorf("OutputFormat = %q, want codex-json", codexSpec.OutputFormat)
	}
	wantSub := []string{"codex", "exec", "--sandbox", "read-only", "--ephemeral", "--json", "-o", "{out}", "-m", "gpt-5.4", "-c", `model_reasoning_effort="high"`, "-p", "work", "-"}
	for _, w := range wantSub {
		if !slices.Contains(codexSpec.Command, w) {
			t.Errorf("codex command %v missing %q", codexSpec.Command, w)
		}
	}
	if codexSpec.Command[len(codexSpec.Command)-1] != "-" {
		t.Errorf("codex command must end with stdin sentinel '-': %v", codexSpec.Command)
	}
	if slices.Contains(codexSpec.Command, "--ignore-user-config") {
		t.Errorf("codex preset must reuse user auth/config and not pass --ignore-user-config: %v", codexSpec.Command)
	}

	ompSpec, ok := BuildAgentSpec(nil, userconfig.ExecutorProfile{
		Type:            userconfig.ExecutorAgent,
		Preset:          "omp",
		Model:           "local/combo/deepseek-v4.1-flash",
		ReasoningEffort: "medium",
	})
	if !ok || ompSpec.OutputFormat != "omp-json" {
		t.Fatalf("omp spec = %+v, ok=%v", ompSpec, ok)
	}
	for _, w := range []string{"--mode", "json", "--no-session", "--no-tools", "--no-extensions", "--no-lsp", "--no-prewalk", "--model", "local/combo/deepseek-v4.1-flash", "--thinking", "medium"} {
		if !slices.Contains(ompSpec.Command, w) {
			t.Errorf("omp command %v missing %q", ompSpec.Command, w)
		}
	}

	a := &AgentExecutor{Spec: ompSpec}
	envMap := map[string]string{}
	for _, kv := range a.environment() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			envMap[k] = v
		}
	}
	if envMap["RWIKI_AGENT"] != "1" || envMap["OPENVIKING_MEMORY_ENABLED"] != "false" || envMap["OPENVIKING_BYPASS_SESSION"] != "1" {
		t.Errorf("agent environment must isolate OpenViking/RepoWiki markers, got RWIKI_AGENT=%q OPENVIKING_MEMORY_ENABLED=%q OPENVIKING_BYPASS_SESSION=%q",
			envMap["RWIKI_AGENT"], envMap["OPENVIKING_MEMORY_ENABLED"], envMap["OPENVIKING_BYPASS_SESSION"])
	}
}

func TestParseCodexAndOMPJSONL(t *testing.T) {
	codexOut := strings.Join([]string{
		`{"type":"thread.started","thread_id":"t1"}`,
		`{"type":"item.completed","item":{"type":"agent_message","text":"=== BEGIN RWIKI ENTRY ===\nhi\n=== END RWIKI ENTRY ==="}}`,
		`{"type":"turn.completed","usage":{"input_tokens":1200,"cached_input_tokens":400,"output_tokens":350}}`,
	}, "\n")
	txt, u, ok := parseAgentOutput("codex-json", []byte(codexOut))
	if !ok || !strings.Contains(txt, "BEGIN RWIKI ENTRY") || u.PromptTokens != 1200 || u.CompletionTokens != 350 {
		t.Fatalf("parseCodexJSONL = (%q, %+v, %v)", txt, u, ok)
	}

	ompOut := `{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"hello from omp"}],"usage":{"input":500,"cacheRead":200,"output":90}}}` + "\n"
	txt2, u2, ok2 := parseAgentOutput("omp-json", []byte(ompOut))
	if !ok2 || txt2 != "hello from omp" || u2.PromptTokens != 700 || u2.CompletionTokens != 90 {
		t.Fatalf("parseOMPJSONL = (%q, %+v, %v)", txt2, u2, ok2)
	}
}

func TestAgentExecutorCodexJSONObservedUsageAndEnvIsolation(t *testing.T) {
	testenv.Isolate(t)
	dir := sampleProject(t)
	e := testenv.Open(t, dir)

	// Fake codex script: writes entry to {out}, prints Codex JSONL with usage to
	// stdout, and checks RWIKI_LLM_API_KEY was stripped while user env survived.
	script := filepath.Join(t.TempDir(), "fake-codex.sh")
	body := `#!/bin/sh
set -eu
out=""
while [ $# -gt 0 ]; do
  if [ "$1" = "-o" ]; then out="$2"; shift 2; continue; fi
  shift
done
cat >/dev/null
if [ -n "${RWIKI_LLM_API_KEY:-}" ] || [ -n "${CUSTOM_DIRECT_KEY:-}" ]; then
  echo "LEAKED_SECRET" >&2
  exit 9
fi
if [ "${USER_CODEX_AUTH_MARKER:-}" != "preserved" ]; then
  echo "MISSING_USER_ENV" >&2
  exit 10
fi
cat <<'EOF' > "$out"
=== BEGIN RWIKI ENTRY ===
---
id: modules/alpha
kind: module
title: Alpha
summary: Alpha package.
scope:
  - internal/alpha/**
basis: source
---

## Purpose

Alpha returns one (` + "`internal/alpha/alpha.go:1-3`" + `).
=== END RWIKI ENTRY ===
EOF
printf '{"type":"turn.completed","usage":{"input_tokens":600,"output_tokens":150}}\n'
`
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("RWIKI_LLM_API_KEY", "must-be-stripped")
	t.Setenv("CUSTOM_DIRECT_KEY", "must-also-be-stripped")
	t.Setenv("USER_CODEX_AUTH_MARKER", "preserved")

	meter := llm.NewMeter(llm.Budget{MaxRequests: 5, MaxTokens: 10000})
	exec, err := NewAgentExecutor("codex-test", userconfig.Agent{
		Command:      []string{"sh", script, "-o", "{out}"},
		OutputFormat: "codex-json",
	}, dir, meter, WorkTreeFingerprint(e), "CUSTOM_DIRECT_KEY")
	if err != nil {
		t.Fatal(err)
	}
	rep, err := Run(context.Background(), e, Options{
		Executor:  exec,
		Operation: "generate",
		Only:      []string{"modules/alpha"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if rep.Published != 1 || rep.Failed != 0 {
		t.Fatalf("rep = %+v", rep)
	}
	if rep.Stats.TokenMetering != llm.MeteringObserved || rep.Stats.TokenBudgetEnforced {
		t.Fatalf("metering = %q enforced=%v, want observed/false", rep.Stats.TokenMetering, rep.Stats.TokenBudgetEnforced)
	}
	if rep.Stats.PromptTokens != 600 || rep.Stats.CompletionTokens != 150 {
		t.Fatalf("observed tokens = %+v", rep.Stats)
	}
	if !strings.Contains(rep.BudgetNote, "post-hoc") {
		t.Errorf("BudgetNote = %q, want post-hoc disclaimer", rep.BudgetNote)
	}
}

func TestDirectAPIResponsesProtocolEndToEnd(t *testing.T) {
	testenv.Isolate(t)
	dir := sampleProject(t)
	e := testenv.Open(t, dir)

	step := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/responses" {
			http.Error(w, "want /responses", 404)
			return
		}
		_, _ = io.ReadAll(r.Body)
		step++
		w.WriteHeader(200)
		if step == 1 {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "completed",
				"output": []any{map[string]any{
					"type":      "function_call",
					"call_id":   "c1",
					"name":      "read_file",
					"arguments": `{"path":"internal/alpha/alpha.go"}`,
				}},
				"usage": map[string]int{"input_tokens": 100, "output_tokens": 20, "total_tokens": 120},
			})
			return
		}
		entry := BeginMarker + "\n---\nid: modules/alpha\nkind: module\ntitle: Alpha\nsummary: Alpha package.\nscope:\n  - internal/alpha/**\nbasis: source\n---\n\n## Purpose\n\nAlpha returns one (`internal/alpha/alpha.go:1-3`).\n" + EndMarker
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "completed",
			"output": []any{map[string]any{
				"type":    "message",
				"role":    "assistant",
				"content": []any{map[string]any{"type": "output_text", "text": entry}},
			}},
			"usage": map[string]int{"input_tokens": 200, "output_tokens": 60, "total_tokens": 260},
		})
	}))
	defer srv.Close()

	meter := llm.NewMeter(llm.Budget{MaxRequests: 10, MaxTokens: 50000})
	exec, err := NewModelExecutorFromProfile("resp-profile", userconfig.ExecutorProfile{
		Type:            userconfig.ExecutorAPI,
		Protocol:        userconfig.ProtocolOpenAIResponses,
		BaseURL:         srv.URL,
		Model:           "model-x",
		ReasoningEffort: "medium",
	}, meter, e.Root, nil, "en")
	if err != nil {
		t.Fatal(err)
	}
	rep, err := Run(context.Background(), e, Options{
		Executor:  exec,
		Operation: "generate",
		Only:      []string{"modules/alpha"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if rep.Published != 1 || rep.Failed != 0 {
		t.Fatalf("rep = %+v", rep)
	}
	if rep.Stats.TokenMetering != llm.MeteringExact || !rep.Stats.TokenBudgetEnforced {
		t.Fatalf("stats = %+v, want exact + TokenBudgetEnforced=true", rep.Stats)
	}
	if rep.BudgetNote != "" {
		t.Errorf("BudgetNote = %q, want empty for exact API metering", rep.BudgetNote)
	}
}

func TestBuildAgentSpecCapabilitiesAndNoSilentIgnore(t *testing.T) {
	// 1. Native Codex inheritance: empty model and effort emit neither -m nor -c model_reasoning_effort.
	nativeCodex, err := BuildAgentSpecE(nil, userconfig.ExecutorProfile{
		Type:   userconfig.ExecutorAgent,
		Preset: "codex",
	})
	if err != nil {
		t.Fatalf("BuildAgentSpecE(codex native): %v", err)
	}
	for _, forbidden := range []string{"-m", "-p"} {
		if slices.Contains(nativeCodex.Command, forbidden) {
			t.Errorf("native codex command must not inject %q: %v", forbidden, nativeCodex.Command)
		}
	}
	for _, arg := range nativeCodex.Command {
		if strings.Contains(arg, "model_reasoning_effort") {
			t.Errorf("native codex command must not inject reasoning effort: %v", nativeCodex.Command)
		}
	}

	// 2. Recommended Codex Luna Medium flags placed cleanly before "-" stdin sentinel.
	lunaSpec, err := BuildAgentSpecE(nil, userconfig.ExecutorProfile{
		Type:            userconfig.ExecutorAgent,
		Preset:          "codex",
		Model:           userconfig.RecommendedCodexModel,
		ReasoningEffort: userconfig.RecommendedCodexReasoningEffort,
	})
	if err != nil {
		t.Fatalf("BuildAgentSpecE(codex luna): %v", err)
	}
	for _, want := range []string{"-m", "gpt-6-luna", "-c", `model_reasoning_effort="medium"`, "-"} {
		if !slices.Contains(lunaSpec.Command, want) {
			t.Errorf("luna spec %v missing %q", lunaSpec.Command, want)
		}
	}

	// 2b. Antigravity (agy) uses stream-json over stdin/stdout (avoiding the 32 KiB
	// argv prompt limit) and appends --model and --effort when requested.
	agyNative, err := BuildAgentSpecE(nil, userconfig.ExecutorProfile{
		Type:   userconfig.ExecutorAgent,
		Preset: "agy",
	})
	if err != nil {
		t.Fatalf("BuildAgentSpecE(agy native): %v", err)
	}
	if agyNative.OutputFormat != "agy-json" {
		t.Errorf("agy native OutputFormat = %q, want agy-json", agyNative.OutputFormat)
	}
	for _, forbidden := range []string{"--model", "--effort", "{prompt}", "-p"} {
		if slices.Contains(agyNative.Command, forbidden) {
			t.Errorf("native agy command must not include %q: %v", forbidden, agyNative.Command)
		}
	}
	agySpec, err := BuildAgentSpecE(nil, userconfig.ExecutorProfile{
		Type:            userconfig.ExecutorAgent,
		Preset:          "agy",
		Model:           "gemini-4-carbon",
		ReasoningEffort: "low",
	})
	if err != nil {
		t.Fatalf("BuildAgentSpecE(agy model+effort): %v", err)
	}
	if agySpec.OutputFormat != "agy-json" {
		t.Errorf("agy OutputFormat = %q, want agy-json", agySpec.OutputFormat)
	}
	for _, want := range []string{"--input-format", "stream-json", "--output-format", "stream-json", "--disable-slash-commands", "--settings", agyReadOnlySettings, "--model", "gemini-4-carbon", "--effort", "low"} {
		if !slices.Contains(agySpec.Command, want) {
			t.Errorf("agy spec %v missing %q", agySpec.Command, want)
		}
	}
	if slices.Contains(agySpec.Command, "{prompt}") {
		t.Errorf("agy spec %v must omit {prompt} so prompts stream over stdin", agySpec.Command)
	}

	// 3. Unsupported overrides must fail loudly — never silently ignored.
	badCases := []struct {
		name string
		prof userconfig.ExecutorProfile
	}{
		{"agy-profile", userconfig.ExecutorProfile{Type: userconfig.ExecutorAgent, Preset: "agy", Profile: "work"}},
		{"cursor-model", userconfig.ExecutorProfile{Type: userconfig.ExecutorAgent, Preset: "cursor", Model: "gpt-6-luna"}},
		{"cursor-effort", userconfig.ExecutorProfile{Type: userconfig.ExecutorAgent, Preset: "cursor", ReasoningEffort: "low"}},
		{"claude-effort", userconfig.ExecutorProfile{Type: userconfig.ExecutorAgent, Preset: "claude", ReasoningEffort: "medium"}},
		{"opencode-effort", userconfig.ExecutorProfile{Type: userconfig.ExecutorAgent, Preset: "opencode", ReasoningEffort: "high"}},
		{"custom-command-model", userconfig.ExecutorProfile{Type: userconfig.ExecutorAgent, Command: []string{"my-cli", "{prompt}"}, Model: "gpt-6-luna"}},
		{"custom-command-effort", userconfig.ExecutorProfile{Type: userconfig.ExecutorAgent, Command: []string{"my-cli", "{prompt}"}, ReasoningEffort: "low"}},
		{"flag-injection-model", userconfig.ExecutorProfile{Type: userconfig.ExecutorAgent, Preset: "codex", Model: "--dangerously-bypass"}},
		{"flag-injection-effort", userconfig.ExecutorProfile{Type: userconfig.ExecutorAgent, Preset: "codex", ReasoningEffort: "-x"}},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := BuildAgentSpecE(nil, tc.prof); err == nil {
				t.Errorf("BuildAgentSpecE(%s) succeeded, want explicit error", tc.name)
			}
		})
	}
}

func TestParseCodexAndOMPTelemetry(t *testing.T) {
	codexStream := strings.Join([]string{
		`{"type":"thread.started","thread_id":"t1","model":"gpt-6-luna"}`,
		`{"type":"item.completed","item":{"type":"reasoning","text":"thinking"}}`,
		`{"type":"item.completed","item":{"type":"command_execution","text":"ls"}}`,
		`{"type":"item.completed","item":{"type":"file_read","text":"a.go"}}`,
		`{"type":"turn.completed","usage":{"input_tokens":1200,"cached_input_tokens":400,"output_tokens":150}}`,
		`{"type":"item.completed","item":{"type":"agent_message","text":"=== BEGIN RWIKI ENTRY ===\nok\n=== END RWIKI ENTRY ==="}}`,
		`{"type":"turn.completed","usage":{"input_tokens":800,"cached_input_tokens":500,"output_tokens":200}}`,
	}, "\n")
	r := parseAgentOutputDetail("codex-json", []byte(codexStream))
	if !r.Parsed || r.ObservedModel != "gpt-6-luna" || r.ObservedModelRequests != 2 || r.ObservedToolCalls != 2 ||
		r.Usage.PromptTokens != 2000 || r.Usage.CachedTokens != 900 || r.Usage.CompletionTokens != 350 {
		t.Fatalf("codex telemetry = %+v", r)
	}

	// When codex does not emit a model field, ObservedModel must stay empty (never guessed).
	noModelStream := `{"type":"turn.completed","usage":{"input_tokens":100,"output_tokens":20}}` + "\n"
	rNoModel := parseAgentOutputDetail("codex-json", []byte(noModelStream))
	if rNoModel.ObservedModel != "" || rNoModel.ObservedModelRequests != 1 {
		t.Fatalf("codex without model = %+v, want empty ObservedModel", rNoModel)
	}

	ompStream := strings.Join([]string{
		`{"type":"message_end","message":{"role":"assistant","model":"combo/deepseek-v4.1-flash","content":[{"type":"toolCall","text":""}],"toolCalls":[{"name":"read"}],"usage":{"input":300,"cacheRead":100,"output":40}}}`,
		`{"type":"message_end","message":{"role":"assistant","model":"combo/deepseek-v4.1-flash","content":[{"type":"text","text":"done"}],"usage":{"input":200,"cacheRead":200,"output":60}}}`,
	}, "\n")
	rOMP := parseAgentOutputDetail("omp-json", []byte(ompStream))
	if !rOMP.Parsed || rOMP.ObservedModel != "combo/deepseek-v4.1-flash" || rOMP.ObservedModelRequests != 2 || rOMP.ObservedToolCalls != 1 ||
		rOMP.Usage.PromptTokens != 800 || rOMP.Usage.CachedTokens != 300 || rOMP.Usage.CompletionTokens != 100 {
		t.Fatalf("omp telemetry = %+v", rOMP)
	}

	agyStream := strings.Join([]string{
		`{"event":"init","conversation_id":"conv-1","init":{"model":"gemini-4-carbon","cwd":"/tmp"}}`,
		`{"event":"step_update","step_update":{"conversation_id":"conv-1","step_index":3,"state":"DONE","step_type":"agent_response","usage":{"input_tokens":2000,"output_tokens":70,"thinking_tokens":40,"cache_read_tokens":0,"total_tokens":2070}}}`,
		`{"event":"step_update","step_update":{"conversation_id":"conv-1","step_index":4,"state":"ACTIVE","step_type":"tool","tool_name":"read_file"}}`,
		`{"event":"step_update","step_update":{"conversation_id":"conv-1","step_index":4,"state":"DONE","step_type":"tool","tool_name":"read_file"}}`,
		`{"event":"step_update","step_update":{"conversation_id":"conv-1","step_index":5,"state":"ACTIVE","step_type":"agent_response","text_delta":"final "}}`,
		`{"event":"step_update","step_update":{"conversation_id":"conv-1","step_index":5,"state":"DONE","step_type":"agent_response","text_delta":"answer\n","usage":{"input_tokens":200,"output_tokens":50,"thinking_tokens":10,"cache_read_tokens":1800,"total_tokens":250}}}`,
		`{"event":"step_update","step_update":{"conversation_id":"conv-1","step_index":5,"state":"DONE","step_type":"agent_response","usage":{"input_tokens":200,"output_tokens":50,"thinking_tokens":10,"cache_read_tokens":1800,"total_tokens":250}}}`,
		`{"event":"result","result":{"conversation_id":"conv-1","status":"SUCCESS","response":"final answer\n","num_turns":1,"usage":{"input_tokens":2200,"output_tokens":120,"thinking_tokens":50,"cache_read_tokens":1800,"total_tokens":2320}}}`,
	}, "\n")
	rAGY := parseAgentOutputDetail("agy-json", []byte(agyStream))
	if !rAGY.Parsed || rAGY.ObservedModel != "gemini-4-carbon" || rAGY.SessionID != "conv-1" ||
		rAGY.ObservedModelRequests != 2 || rAGY.ObservedToolCalls != 1 || rAGY.Text != "final answer" ||
		rAGY.Usage.PromptTokens != 4000 || rAGY.Usage.CachedTokens != 1800 || rAGY.Usage.CompletionTokens != 120 ||
		rAGY.Usage.ReasoningTokens != 50 || !rAGY.Usage.CacheMeasured || rAGY.UsagePartial || rAGY.ResultError != "" {
		t.Fatalf("agy telemetry = %+v", rAGY)
	}

	agyErrStream := strings.Join([]string{
		`{"event":"init","conversation_id":"conv-err","init":{"model":"gemini-4-carbon","cwd":"/tmp"}}`,
		`{"event":"result","result":{"conversation_id":"conv-err","status":"ERROR","response":"","error":"permission denied for mcp","num_turns":1}}`,
	}, "\n")
	rAGYErr := parseAgentOutputDetail("agy-json", []byte(agyErrStream))
	if rAGYErr.ResultError != "permission denied for mcp" || !rAGYErr.UsagePartial {
		t.Fatalf("agy error telemetry = %+v, want ResultError and UsagePartial", rAGYErr)
	}
}

func TestAgentExecutorAGYStreamJSONLargePrompt(t *testing.T) {
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("requires /bin/sh fixture")
	}
	dir := t.TempDir()
	stdinDump := filepath.Join(dir, "stdin.json")
	script := filepath.Join(dir, "fake-agy.sh")
	body := `#!/bin/sh
set -eu
cat > "$1"
printf '%s\n' \
  '{"event":"init","conversation_id":"conv-big","init":{"model":"gemini-4-neon"}}' \
  '{"event":"step_update","step_update":{"conversation_id":"conv-big","step_index":3,"state":"DONE","step_type":"tool","tool_name":"view_file"}}' \
  '{"event":"step_update","step_update":{"conversation_id":"conv-big","step_index":4,"state":"DONE","step_type":"agent_response","text_delta":"ok\n","usage":{"input_tokens":500,"output_tokens":30,"thinking_tokens":12,"cache_read_tokens":1500,"total_tokens":530}}}' \
  '{"event":"result","result":{"conversation_id":"conv-big","status":"SUCCESS","response":"large prompt accepted\n","num_turns":1,"usage":{"input_tokens":500,"output_tokens":30,"thinking_tokens":12,"cache_read_tokens":1500,"total_tokens":530}}}'
`
	if err := os.WriteFile(script, []byte(body), 0700); err != nil {
		t.Fatal(err)
	}
	meter := llm.NewMeter(llm.Budget{})
	a, err := NewAgentExecutor("agy", userconfig.Agent{
		Command:      []string{script, stdinDump},
		OutputFormat: "agy-json",
	}, dir, meter, nil)
	if err != nil {
		t.Fatal(err)
	}
	largePrompt := strings.Repeat("repair-context-line\n", 2100) // ~42 KiB > 32 KiB maxArgvPrompt
	if len(largePrompt) <= maxArgvPrompt {
		t.Fatalf("test prompt too small: %d", len(largePrompt))
	}
	got, err := a.invoke(context.Background(), largePrompt, nil)
	if err != nil {
		t.Fatalf("agy large prompt invoke failed: %v", err)
	}
	if got != "large prompt accepted" {
		t.Fatalf("answer = %q, want %q", got, "large prompt accepted")
	}
	rawStdin, err := os.ReadFile(stdinDump)
	if err != nil {
		t.Fatal(err)
	}
	var sent struct {
		Event   string `json:"event"`
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal(rawStdin, &sent); err != nil {
		t.Fatalf("stdin was not valid stream-json: %v", err)
	}
	if sent.Event != "user" || sent.Message.Content != largePrompt {
		t.Fatalf("stdin payload mismatch: event=%q len=%d want=%d", sent.Event, len(sent.Message.Content), len(largePrompt))
	}
	st := meter.Stats()
	if st.ObservedModelRequests != 1 || st.ToolCalls != 1 || st.PromptTokens != 2000 || st.CachedTokens != 1500 || st.CompletionTokens != 30 || st.ReasoningTokens != 12 {
		t.Fatalf("meter stats = %+v", st)
	}
	if gotModel := a.Meta().ObservedModel; gotModel != "gemini-4-neon" {
		t.Fatalf("ObservedModel = %q, want gemini-4-neon", gotModel)
	}
}

func TestAgentExecutorAGYResultErrorSurfacesFailure(t *testing.T) {
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("requires /bin/sh fixture")
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "fake-agy-err.sh")
	body := `#!/bin/sh
set -eu
cat >/dev/null
printf '%s\n' \
  '{"event":"init","conversation_id":"conv-fail","init":{"model":"gemini-4-neon"}}' \
  '{"event":"result","result":{"conversation_id":"conv-fail","status":"ERROR","response":"","error":"permission denied for mcp","num_turns":1}}'
`
	if err := os.WriteFile(script, []byte(body), 0700); err != nil {
		t.Fatal(err)
	}
	a, err := NewAgentExecutor("agy", userconfig.Agent{
		Command:      []string{script},
		OutputFormat: "agy-json",
	}, dir, llm.NewMeter(llm.Budget{}), nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.invoke(context.Background(), "hello", nil)
	if err == nil {
		t.Fatal("expected agent_session_failed error, got nil")
	}
	var af *agentFailure
	if !errors.As(err, &af) || af.code != "agent_session_failed" || !strings.Contains(af.message, "permission denied for mcp") {
		t.Fatalf("unexpected error = %v (%T), want agent_session_failed with permission denied message", err, err)
	}
}

func TestDirectAPIObservedModelDistinctFromRequested(t *testing.T) {
	testenv.Isolate(t)
	dir := sampleProject(t)
	e := testenv.Open(t, dir)

	step := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		step++
		if step == 1 {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model":  "server-resolved-model-id",
				"status": "completed",
				"output": []any{map[string]any{
					"type":      "function_call",
					"call_id":   "c1",
					"name":      "read_file",
					"arguments": `{"path":"internal/alpha/alpha.go"}`,
				}},
				"usage": map[string]any{
					"input_tokens":         100,
					"output_tokens":        20,
					"total_tokens":         120,
					"input_tokens_details": map[string]int{"cached_tokens": 25},
				},
			})
			return
		}
		entry := BeginMarker + "\n---\nid: modules/alpha\nkind: module\ntitle: Alpha\nsummary: Alpha package.\nscope:\n  - internal/alpha/**\nbasis: source\n---\n\n## Purpose\n\nAlpha returns one (`internal/alpha/alpha.go:1-3`).\n" + EndMarker
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model":  "server-resolved-model-id",
			"status": "completed",
			"output": []any{map[string]any{
				"type":    "message",
				"role":    "assistant",
				"content": []any{map[string]any{"type": "output_text", "text": entry}},
			}},
			"usage": map[string]any{
				"input_tokens":         120,
				"output_tokens":        40,
				"total_tokens":         160,
				"input_tokens_details": map[string]int{"cached_tokens": 50},
			},
		})
	}))
	defer srv.Close()

	meter := llm.NewMeter(llm.Budget{MaxRequests: 5, MaxTokens: 20000})
	exec, err := NewModelExecutorFromProfile("resp-profile", userconfig.ExecutorProfile{
		Type:            userconfig.ExecutorAPI,
		Protocol:        userconfig.ProtocolOpenAIResponses,
		BaseURL:         srv.URL,
		Model:           "requested-model-alias",
		ReasoningEffort: "low",
	}, meter, e.Root, nil, "en")
	if err != nil {
		t.Fatal(err)
	}
	exec.ProfileSource = userconfig.SourceProfile
	rep, err := Run(context.Background(), e, Options{
		Executor:  exec,
		Operation: "generate",
		Only:      []string{"modules/alpha"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if rep.Published != 1 || rep.ProfileSource != userconfig.SourceProfile ||
		rep.RequestedModel != "requested-model-alias" || rep.RequestedReasoningEffort != "low" ||
		rep.ObservedModel != "server-resolved-model-id" || rep.Stats.CachedTokens != 75 {
		t.Fatalf("rep meta/usage = %+v", rep)
	}
}
