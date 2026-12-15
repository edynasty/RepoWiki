// Package e2e checks the CLI contract findings of the release review:
// dispatch errors in JSON mode (C10), config JSON (C11), -C-relative submit
// inputs (C12), update without an executor when nothing is planned (C09),
// and the help/version flag exceptions (C27).
package e2e

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func jsonError(t *testing.T, x *h, dir string, wantExit int, wantCode string, args ...string) string {
	t.Helper()
	r := x.run(dir, args...)
	var e errorOut
	if r.code != wantExit {
		t.Fatalf("%v: exit %d, want %d\nstdout: %s\nstderr: %s", args, r.code, wantExit, r.out, r.err)
	}
	if err := json.Unmarshal([]byte(r.out), &e); err != nil {
		t.Fatalf("%v: stdout is not one JSON error: %v\n%s", args, err, r.out)
	}
	if e.Error.Code != wantCode {
		t.Fatalf("%v: error code %q, want %q\n%s", args, e.Error.Code, wantCode, r.out)
	}
	return r.out
}

// TestJSONDispatchErrors is review C10: unknown commands and bad global
// flags must go through the JSON error formatter once --json is set.
func TestJSONDispatchErrors(t *testing.T) {
	x := newH(t)
	dir := tempDir(t)
	for _, args := range [][]string{
		{"--json", "no-such-command"},
		{"--json", "--bogus", "status"},
		{"--json", "-C"},
	} {
		jsonError(t, x, dir, 2, "usage", args...)
	}
	// Without --json the message stays on stderr and stdout stays empty.
	r := x.run(dir, "no-such-command")
	if r.code != 2 || strings.TrimSpace(r.out) != "" {
		t.Fatalf("unknown command: exit %d stdout %q", r.code, r.out)
	}
}

// TestConfigJSON is review C11: config path and init honor --json.
func TestConfigJSON(t *testing.T) {
	x := newH(t)
	dir := tempDir(t)
	cfgPath := filepath.Join(x.home, "config.yaml")

	var p struct{ Path string }
	x.json(dir, &p, "config", "path")
	if p.Path != cfgPath {
		t.Fatalf("config path = %q, want %q", p.Path, cfgPath)
	}

	var init1 struct {
		Path    string
		Created bool
	}
	x.json(dir, &init1, "config", "init")
	if !init1.Created || init1.Path != cfgPath {
		t.Fatalf("config init = %+v", init1)
	}
	if _, err := os.Stat(cfgPath); err != nil {
		t.Fatalf("config init did not write the file: %v", err)
	}
	// Repeating init is a JSON error like any other command failure.
	jsonError(t, x, dir, 1, "conflict", "--json", "config", "init")
}

// TestSubmitRelativeInputWithC is review C12: like git -C, relative submit
// inputs resolve against the selected directory.
func TestSubmitRelativeInputWithC(t *testing.T) {
	x := newH(t)
	dir := x.repo()
	x.ok(dir, "init")
	write(t, dir, map[string]string{
		"fixture.md": entry("lessons/fixture", "Fixture", "A fixture lesson.", "internal/alpha/alpha.go:1-3"),
	})
	parent := tempDir(t)

	var res struct {
		Items []struct {
			ID     string `json:"id"`
			Action string `json:"action"`
		} `json:"items"`
		Published bool `json:"published"`
	}
	x.json(parent, &res, "-C", dir, "submit", "fixture.md", "--dry-run")
	if len(res.Items) != 1 || res.Items[0].ID != "lessons/fixture" || res.Items[0].Action != "created" || res.Published {
		t.Fatalf("dry-run from the parent directory = %+v", res)
	}
}

func TestIndependentCLIRejectsOversizedRenderedBatch(t *testing.T) {
	x := newH(t)
	dir := x.repo()
	x.ok(dir, "init")
	const good = "modules/first"
	write(t, dir, map[string]string{"first.md": entry(good, "First", "Original", "internal/alpha/alpha.go:1-3")})
	x.ok(dir, "submit", "first.md")
	get := func() []byte {
		b, err := os.ReadFile(filepath.Join(dir, ".rwiki", "knowledge", "modules", "first.md"))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	before := string(get())
	oversized := "---\nid: size-check\nkind: module\ntitle: Size check\nsummary: Size check\nbasis: confirmed\nsources:\n  - note: " + strings.Repeat("x", 4<<20) + "\n---\n\nSmall body.\n"
	write(t, dir, map[string]string{
		"first.md": entry(good, "First", "Replacement", "internal/alpha/alpha.go:1-3"),
		"large.md": oversized,
	})
	res := x.run(dir, "--json", "submit", "--confirmed", "first.md", "large.md")
	if res.code != 1 || !strings.Contains(res.out, `"entry_too_large"`) {
		t.Fatalf("submit should reject rendered size: exit=%d output=%s stderr=%s", res.code, res.out, res.err)
	}
	if string(get()) != before {
		t.Fatal("rejected second entry changed the first")
	}
	if _, err := os.Stat(filepath.Join(dir, ".rwiki", "knowledge", "size-check.md")); !os.IsNotExist(err) {
		t.Fatalf("oversized entry was not left absent: %v", err)
	}
	x.ok(dir, "verify", "--strict")
}

// TestUpdateWithoutExecutorWhenNothingToDo is review C09: a plain update
// with nothing planned succeeds without an executor; a command that has
// work still reports no_executor.
func TestUpdateWithoutExecutorWhenNothingToDo(t *testing.T) {
	x := newH(t)
	dir := x.repo()
	x.ok(dir, "init")

	r := x.run(dir, "update")
	if r.code != 0 || !strings.Contains(r.out, "Nothing to do") {
		t.Fatalf("update without an executor: exit %d\nstdout: %s\nstderr: %s", r.code, r.out, r.err)
	}
	var up runReport
	x.json(dir, &up, "update")
	if up.Published != 0 || up.Usage.Requests != 0 || len(up.Tasks) != 0 || up.Stopped != "" {
		t.Fatalf("empty update report = %+v", up)
	}

	// generate has create work here, so the missing executor is real.
	jsonError(t, x, dir, 7, "no_executor", "--json", "generate")
	// A named but unknown executor is an operator error even with no work.
	jsonError(t, x, dir, 7, "no_executor", "--json", "update", "--executor", "agent:nosuchagent")
}

// TestHelpAndVersionFlags is review C27: help flags and stray version
// arguments are ordinary flag handling, not silent no-ops.
func TestHelpAndVersionFlags(t *testing.T) {
	x := newH(t)
	dir := tempDir(t)
	for _, args := range [][]string{{"help", "--help"}, {"help", "help"}, {"version", "--help"}} {
		r := x.run(dir, args...)
		if r.code != 0 || !strings.Contains(r.out, "Usage: rwiki") {
			t.Fatalf("%v: exit %d\nstdout: %s\nstderr: %s", args, r.code, r.out, r.err)
		}
	}
	r := x.run(dir, "version", "unexpected")
	if r.code != 2 || !strings.Contains(r.err, "too many arguments") {
		t.Fatalf("version with an argument: exit %d stderr %q", r.code, r.err)
	}
}

// TestEditableMaintenanceLoop follows the skill's maintenance steps: a code
// change makes an entry stale, the agent takes the editable form, moves the
// citation in the body and submits the file. The entry is fresh again and the
// old citation does not linger as a header source.
func TestEditableMaintenanceLoop(t *testing.T) {
	x := newH(t)
	dir := x.repo()
	x.ok(dir, "init")
	if r := x.runIn(dir, entry("modules/alpha", "Alpha", "Alpha functions.", "internal/alpha/alpha.go:3-4"), "submit", "-"); r.code != 0 {
		t.Fatalf("submit: exit %d %s %s", r.code, r.out, r.err)
	}
	// Two new functions above F0 move it; F0 itself changes.
	path := filepath.Join(dir, "internal", "alpha", "alpha.go")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(string(src), "package alpha\n\n", "package alpha\n\nfunc New() {}\n\nfunc Old() {}\n\n", 1)
	changed = strings.Replace(changed, "func F0() int { return 0 }", "func F0() int { return 100 }", 1)
	if err := os.WriteFile(path, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	var st status
	x.json(dir, &st, "status")
	if len(st.Stale) != 1 || st.Stale[0].ID != "modules/alpha" {
		t.Fatalf("status after the change = %+v", st)
	}

	if r := x.run(dir, "read", "modules/alpha#details", "--editable"); r.code != 2 {
		t.Fatalf("--editable with a section: exit %d", r.code)
	}
	text := x.ok(dir, "read", "modules/alpha", "--editable")
	if strings.Contains(text, "hash:") || strings.Contains(text, "sources:") {
		t.Fatalf("editable form carries stamps or folded citations:\n%s", text)
	}
	edited := strings.Replace(text, "`internal/alpha/alpha.go:3-4`", "`internal/alpha/alpha.go:7-8`", 1)
	file := filepath.Join(tempDir(t), "alpha.md")
	if err := os.WriteFile(file, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	x.ok(dir, "submit", file, "--by", "agent:test")

	var src2 struct {
		Freshness string `json:"freshness"`
		Sources   []struct {
			Ref string `json:"ref"`
		} `json:"sources"`
	}
	x.json(dir, &src2, "sources", "modules/alpha")
	if src2.Freshness != "fresh" || len(src2.Sources) != 1 || src2.Sources[0].Ref != "internal/alpha/alpha.go:7-8" {
		t.Fatalf("sources after the edit = %+v", src2)
	}
}

// TestSourcesDiffAndSubmitWording checks the human output agents act on: a
// second citation of a file whose diff is already printed points to it, and
// submit counts sources in the singular when there is one.
func TestSourcesDiffAndSubmitWording(t *testing.T) {
	x := newH(t)
	dir := x.repo()
	x.ok(dir, "init")
	two := entry("modules/alpha", "Alpha", "Alpha functions.", "internal/alpha/alpha.go:3-4` and `internal/alpha/alpha.go:6-7")
	if r := x.runIn(dir, two, "submit", "-"); r.code != 0 || !strings.Contains(r.out, "(2 sources, fresh)") || !strings.Contains(r.out, "published: publication ") {
		t.Fatalf("submit: exit %d %s %s", r.code, r.out, r.err)
	}
	one := entry("modules/beta", "Beta", "Beta functions.", "internal/beta/beta.go:3-4")
	if r := x.runIn(dir, one, "submit", "-", "--dry-run"); r.code != 0 || !strings.Contains(r.out, "(1 source, fresh)") || !strings.Contains(r.out, "what submit would do") {
		t.Fatalf("dry run: exit %d %s %s", r.code, r.out, r.err)
	}

	path := filepath.Join(dir, "internal", "alpha", "alpha.go")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(string(src), "return 0 }", "return 100 }", 1)
	changed = strings.Replace(changed, "return 1 }", "return 101 }", 1)
	if err := os.WriteFile(path, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	out := x.ok(dir, "sources", "modules/alpha", "--diff")
	if strings.Count(out, "diff --git") != 1 || !strings.Contains(out, "(diff shown above, under internal/alpha/alpha.go:3-4)") {
		t.Fatalf("sources --diff:\n%s", out)
	}
	// The work-tree count leaves out .rwiki/ and says so, so it can be
	// checked against git status.
	if out := x.ok(dir, "status"); !strings.Contains(out, "work tree: 1 uncommitted file change outside .rwiki/; entries they make stale: modules/alpha\n") {
		t.Fatalf("status:\n%s", out)
	}
}

// TestExplainPathAndIgnoreInvalidationCLI verifies the `rwiki explain-path`
// diagnostic command (human and JSON) and verifies that adding a cited file
// to .rwikiignore immediately invalidates existing knowledge entries.
func TestExplainPathAndIgnoreInvalidationCLI(t *testing.T) {
	x := newH(t)
	dir := x.repo()
	x.ok(dir, "init")

	// Submit a valid entry citing internal/alpha/alpha.go.
	ent := entry("modules/alpha", "Alpha", "Alpha functions.", "internal/alpha/alpha.go:1-4")
	if r := x.runIn(dir, ent, "submit", "-"); r.code != 0 {
		t.Fatalf("initial submit: %d %s %s", r.code, r.out, r.err)
	}
	if r := x.run(dir, "verify", "--strict"); r.code != 0 {
		t.Fatalf("initial verify --strict: %d %s %s", r.code, r.out, r.err)
	}

	// Write .gitignore (untracked ignored), .rwikiignore (overrides git tracking + attempts !.env).
	write(t, dir, map[string]string{
		".gitignore":   "*.tmp\n",
		".rwikiignore": "internal/alpha/alpha.go\n!.env\n",
		"scratch.tmp":  "ignored",
		".env":         "SECRET=1",
	})

	// explain-path human output for multiple paths.
	human := x.ok(dir, "explain-path", "internal/alpha/alpha.go", "scratch.tmp", ".env", "internal/beta/beta.go")
	for _, want := range []string{
		"DENY  internal/alpha/alpha.go  [ignored]",
		"rwikiignore",
		"DENY  scratch.tmp  [ignored]",
		"DENY  .env  [secret, hard limit]",
		"ALLOW internal/beta/beta.go",
	} {
		if !strings.Contains(human, want) {
			t.Errorf("explain-path human output missing %q:\n%s", want, human)
		}
	}

	// explain-path --json for a single path.
	var ex struct {
		Path        string `json:"path"`
		Allowed     bool   `json:"allowed"`
		Reason      string `json:"reason"`
		HardLimit   bool   `json:"hardLimit"`
		GitTracked  bool   `json:"gitTracked"`
		MatchedRule *struct {
			Tier   string `json:"tier"`
			Source string `json:"source"`
			Line   int    `json:"line"`
		} `json:"matchedRule"`
	}
	x.json(dir, &ex, "explain-path", "internal/alpha/alpha.go")
	if ex.Allowed || ex.Reason != "ignored" || !ex.GitTracked || ex.MatchedRule == nil || ex.MatchedRule.Tier != "rwikiignore" || ex.MatchedRule.Line != 1 {
		t.Fatalf("explain-path --json = %+v", ex)
	}

	// Security hard limit beats !.env in .rwikiignore.
	var secEx struct {
		Allowed   bool   `json:"allowed"`
		Reason    string `json:"reason"`
		HardLimit bool   `json:"hardLimit"`
	}
	x.json(dir, &secEx, "explain-path", ".env")
	if secEx.Allowed || !secEx.HardLimit || secEx.Reason != "secret" {
		t.Fatalf("explain-path .env = %+v, want hardLimit/secret", secEx)
	}

	// Changing ignore rules immediately invalidates modules/alpha.
	if r := x.run(dir, "verify"); r.code == 0 || !strings.Contains(r.out, "source_excluded") {
		t.Fatalf("verify after .rwikiignore = exit %d\n%s\n%s", r.code, r.out, r.err)
	}
}

// TestNamedExecutorProfilesCLI verifies named executor profile configuration,
// `rwiki config show --json`, `--executor <profile>` selection, and honest
// unmeasured token reporting for external agent CLIs.
func TestNamedExecutorProfilesCLI(t *testing.T) {
	x := newH(t)
	dir := x.repo()
	x.ok(dir, "init")

	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cfg := "version: 1\n" +
		"default_executor: fake-profile\n" +
		"budget:\n" +
		"  max_requests: 50\n" +
		"  max_tokens: 100000\n" +
		"executors:\n" +
		"  fake-profile:\n" +
		"    type: agent\n" +
		"    command: [" + `"` + filepath.ToSlash(self) + `"` + `, "{prompt}"]` + "\n" +
		"    env:\n" +
		"      RWIKI_E2E_AGENT: ok\n" +
		"    budget:\n" +
		"      max_requests: 10\n" +
		"  api-resp:\n" +
		"    type: api\n" +
		"    protocol: openai-responses\n" +
		"    base_url: https://example.invalid/v1\n" +
		"    model: test-model\n" +
		"    api_key_env: MY_RESP_KEY\n" +
		"    reasoning_effort: medium\n"
	if err := os.WriteFile(filepath.Join(x.home, "config.yaml"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}

	var cfgView struct {
		DefaultExecutor string `json:"defaultExecutor"`
		Executors       []struct {
			Name     string `json:"name"`
			Type     string `json:"type"`
			Protocol string `json:"protocol"`
		} `json:"executors"`
	}
	x.json(dir, &cfgView, "config", "show")
	if cfgView.DefaultExecutor != "fake-profile" || len(cfgView.Executors) != 2 {
		t.Fatalf("config show = %+v", cfgView)
	}

	// Run generate using the named profile via --executor fake-profile.
	var rep struct {
		Published  int    `json:"published"`
		BudgetNote string `json:"budgetNote"`
		Usage      struct {
			TokenMetering       string `json:"tokenMetering"`
			TokenBudgetEnforced bool   `json:"tokenBudgetEnforced"`
		} `json:"usage"`
	}
	x.json(dir, &rep, "generate", "--executor", "fake-profile", "--only", "modules/alpha")
	if rep.Published != 1 {
		t.Fatalf("generate with named profile: %+v", rep)
	}
	if rep.Usage.TokenMetering != "unmeasured" || rep.Usage.TokenBudgetEnforced || rep.BudgetNote == "" {
		t.Fatalf("expected honest unmeasured metering + budgetNote, got %+v", rep)
	}
}

// TestModelAndReasoningEffortOverridesCLI verifies CLI --model and
// --reasoning-effort precedence, Codex recommended default vs native
// inheritance, Direct API wire overrides, observed vs requested reporting,
// and loud rejection of unsupported executor overrides.
func TestModelAndReasoningEffortOverridesCLI(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX fake codex script")
	}
	x := newH(t)
	dir := x.repo()
	x.ok(dir, "init")

	// 1. Fake `codex` binary on an isolated PATH that logs its exact argv to a
	// file outside the repo, writes a valid entry to -o, and prints Codex JSONL.
	fakeBin := t.TempDir()
	argvLog := filepath.Join(t.TempDir(), "codex-argv.log")
	codexScript := `#!/bin/sh
set -eu
printf '%s\n' "$*" >> "` + argvLog + `"
out=""
while [ $# -gt 0 ]; do
  if [ "$1" = "-o" ]; then out="$2"; shift 2; continue; fi
  shift
done
cat >/dev/null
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

Returns one (` + "`internal/alpha/alpha.go:1-10`" + `).
=== END RWIKI ENTRY ===
EOF
printf '{"type":"thread.started","thread_id":"t1"}\n'
printf '{"type":"item.completed","item":{"type":"command_execution","text":"cat a.go"}}\n'
printf '{"type":"turn.completed","usage":{"input_tokens":500,"cached_input_tokens":200,"output_tokens":80}}\n'
printf '{"type":"item.completed","item":{"type":"agent_message","text":"done"}}\n'
printf '{"type":"turn.completed","usage":{"input_tokens":300,"cached_input_tokens":250,"output_tokens":70}}\n'
`
	if err := os.WriteFile(filepath.Join(fakeBin, "codex"), []byte(codexScript), 0o755); err != nil {
		t.Fatal(err)
	}
	// Prepend fakeBin to harness PATH and set RWIKI_LLM_MODEL to prove API env
	// vars never leak into Agent CLI profiles.
	origPath := os.Getenv("PATH")
	x.env = append(x.env,
		"PATH="+fakeBin+string(os.PathListSeparator)+origPath,
		"RWIKI_LLM_MODEL=api-env-must-not-hit-codex",
		"RWIKI_LLM_REASONING_EFFORT=xhigh",
	)

	// 1a. Recommended built-in `--executor codex` (no config.yaml): must pass
	// gpt-6-luna + medium, report profileSource=recommended, requestedModel,
	// empty observedModel (since fake codex omitted it), 1 invocation vs 2 inner turns.
	var recRep struct {
		Published                int    `json:"published"`
		ProfileSource            string `json:"profileSource"`
		RequestedModel           string `json:"requestedModel"`
		RequestedReasoningEffort string `json:"requestedReasoningEffort"`
		ObservedModel            string `json:"observedModel"`
		Usage                    struct {
			Requests              int    `json:"requests"`
			ObservedModelRequests int    `json:"observedModelRequests"`
			ToolCalls             int    `json:"toolCalls"`
			PromptTokens          int    `json:"promptTokens"`
			CachedTokens          int    `json:"cachedTokens"`
			CompletionTokens      int    `json:"completionTokens"`
			TokenMetering         string `json:"tokenMetering"`
			TokenBudgetEnforced   bool   `json:"tokenBudgetEnforced"`
		} `json:"usage"`
	}
	x.json(dir, &recRep, "generate", "--executor", "codex", "--only", "modules/alpha")
	if recRep.Published != 1 || recRep.ProfileSource != "recommended" ||
		recRep.RequestedModel != "gpt-6-luna" || recRep.RequestedReasoningEffort != "medium" ||
		recRep.ObservedModel != "" {
		t.Fatalf("recommended codex report = %+v", recRep)
	}
	if recRep.Usage.Requests != 1 || recRep.Usage.ObservedModelRequests != 2 || recRep.Usage.ToolCalls != 1 ||
		recRep.Usage.PromptTokens != 800 || recRep.Usage.CachedTokens != 450 || recRep.Usage.CompletionTokens != 150 ||
		recRep.Usage.TokenMetering != "observed" || recRep.Usage.TokenBudgetEnforced {
		t.Fatalf("recommended codex usage = %+v", recRep.Usage)
	}
	loggedBytes, err := os.ReadFile(argvLog)
	if err != nil {
		t.Fatal(err)
	}
	logged := string(loggedBytes)
	if !strings.Contains(logged, "-m gpt-6-luna") || !strings.Contains(logged, `model_reasoning_effort="medium"`) {
		t.Fatalf("fake codex argv did not receive gpt-6-luna/medium:\n%s", logged)
	}
	if strings.Contains(logged, "api-env-must-not-hit-codex") {
		t.Fatalf("RWIKI_LLM_MODEL leaked into codex argv:\n%s", logged)
	}

	// 1b. CLI `--model` + `--reasoning-effort` override on `codex`.
	// Edit inside cited lines 1-10 so anchor hash actually changes (stale, not moved).
	_ = os.Remove(argvLog)
	origAlpha, err := os.ReadFile(filepath.Join(dir, "internal/alpha/alpha.go"))
	if err != nil {
		t.Fatal(err)
	}
	edited1 := strings.Replace(string(origAlpha), "package alpha\n", "package alpha\n// edit-1 inside cited block\n", 1)
	if err := os.WriteFile(filepath.Join(dir, "internal/alpha/alpha.go"), []byte(edited1), 0o644); err != nil {
		t.Fatal(err)
	}
	var updRep struct {
		Published                int    `json:"published"`
		RequestedModel           string `json:"requestedModel"`
		RequestedReasoningEffort string `json:"requestedReasoningEffort"`
	}
	x.json(dir, &updRep, "update", "--executor", "codex", "--model", "gpt-6-luna", "--reasoning-effort", "low", "--only", "modules/alpha")
	if updRep.Published != 1 || updRep.RequestedModel != "gpt-6-luna" || updRep.RequestedReasoningEffort != "low" {
		t.Fatalf("update override report = %+v", updRep)
	}
	loggedBytes, _ = os.ReadFile(argvLog)
	if !strings.Contains(string(loggedBytes), `model_reasoning_effort="low"`) {
		t.Fatalf("update override argv missing low effort:\n%s", string(loggedBytes))
	}

	// 1c. Native `--executor agent:codex` must NOT pass -m or model_reasoning_effort.
	_ = os.Remove(argvLog)
	edited2 := strings.Replace(string(origAlpha), "package alpha\n", "package alpha\n// edit-2 inside cited block\n", 1)
	if err := os.WriteFile(filepath.Join(dir, "internal/alpha/alpha.go"), []byte(edited2), 0o644); err != nil {
		t.Fatal(err)
	}
	var natRep struct {
		Published                int    `json:"published"`
		ProfileSource            string `json:"profileSource"`
		RequestedModel           string `json:"requestedModel"`
		RequestedReasoningEffort string `json:"requestedReasoningEffort"`
	}
	x.json(dir, &natRep, "update", "--executor", "agent:codex", "--only", "modules/alpha")
	if natRep.Published != 1 || natRep.ProfileSource != "agent-native" || natRep.RequestedModel != "" || natRep.RequestedReasoningEffort != "" {
		t.Fatalf("native agent:codex report = %+v", natRep)
	}
	loggedBytes, _ = os.ReadFile(argvLog)
	if strings.Contains(string(loggedBytes), " -m ") || strings.Contains(string(loggedBytes), "model_reasoning_effort") {
		t.Fatalf("native agent:codex must not pass -m or reasoning_effort:\n%s", string(loggedBytes))
	}

	// 2. Direct API precedence: CLI --model / --reasoning-effort beats RWIKI_LLM_* and profile.
	var mu sync.Mutex
	var gotModel, gotEffort string
	step := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawBody, _ := io.ReadAll(r.Body)
		var req struct {
			Model     string `json:"model"`
			Reasoning *struct {
				Effort string `json:"effort"`
			} `json:"reasoning"`
		}
		_ = json.Unmarshal(rawBody, &req)
		mu.Lock()
		gotModel = req.Model
		if req.Reasoning != nil {
			gotEffort = req.Reasoning.Effort
		}
		step++
		cur := step
		mu.Unlock()
		if cur == 1 {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model":  "srv-actual-model",
				"status": "completed",
				"output": []any{map[string]any{
					"type":      "function_call",
					"call_id":   "c1",
					"name":      "read_file",
					"arguments": `{"path":"internal/beta/beta.go"}`,
				}},
				"usage": map[string]int{"input_tokens": 80, "output_tokens": 15, "total_tokens": 95},
			})
			return
		}
		entryText := "=== BEGIN RWIKI ENTRY ===\n---\nid: modules/beta\nkind: module\ntitle: Beta\nsummary: Beta package.\nscope:\n  - internal/beta/**\nbasis: source\n---\n\n## Purpose\n\nReturns two (`internal/beta/beta.go:1-10`).\n=== END RWIKI ENTRY ==="
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model":  "srv-actual-model",
			"status": "completed",
			"output": []any{map[string]any{
				"type":    "message",
				"role":    "assistant",
				"content": []any{map[string]any{"type": "output_text", "text": entryText}},
			}},
			"usage": map[string]int{"input_tokens": 120, "output_tokens": 45, "total_tokens": 165},
		})
	}))
	defer srv.Close()

	cfg := "version: 1\nexecutors:\n  resp:\n    type: api\n    protocol: openai-responses\n    base_url: " + srv.URL + "\n    model: profile-model\n    reasoning_effort: low\n  custom-cli:\n    type: agent\n    command: [\"echo\", \"{prompt}\"]\n"
	if err := os.WriteFile(filepath.Join(x.home, "config.yaml"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	var apiRep struct {
		Published                int    `json:"published"`
		RequestedModel           string `json:"requestedModel"`
		RequestedReasoningEffort string `json:"requestedReasoningEffort"`
		ObservedModel            string `json:"observedModel"`
	}
	x.json(dir, &apiRep, "generate", "--executor", "resp", "--model", "cli-override-model", "--reasoning-effort", "medium", "--only", "modules/beta")
	if apiRep.Published != 1 || apiRep.RequestedModel != "cli-override-model" ||
		apiRep.RequestedReasoningEffort != "medium" || apiRep.ObservedModel != "srv-actual-model" {
		t.Fatalf("API override report = %+v", apiRep)
	}
	if gotModel != "cli-override-model" || gotEffort != "medium" {
		t.Fatalf("wire request received model=%q effort=%q, want cli-override-model/medium", gotModel, gotEffort)
	}

	// 2b. Antigravity (agy) accepts --model and --reasoning-effort on dry-run.
	var agyDry struct {
		DryRun    bool   `json:"dryRun"`
		Operation string `json:"operation"`
	}
	x.json(dir, &agyDry, "generate", "--dry-run", "--executor", "agent:agy", "--model", "gemini-4-carbon", "--reasoning-effort", "low")
	if !agyDry.DryRun || agyDry.Operation != "generate" {
		t.Fatalf("agy dry-run with model+effort = %+v", agyDry)
	}

	// 3. Unsupported overrides must fail loudly (exit 2) — never silently ignored!
	jsonError(t, x, dir, 2, "usage", "--json", "generate", "--dry-run", "--executor", "agent:cursor", "--model", "gpt-6-luna")
	jsonError(t, x, dir, 2, "usage", "--json", "generate", "--dry-run", "--executor", "agent:claude", "--reasoning-effort", "high")
	jsonError(t, x, dir, 2, "usage", "--json", "generate", "--dry-run", "--executor", "custom-cli", "--model", "gpt-6-luna")
	jsonError(t, x, dir, 2, "usage", "--json", "generate", "--dry-run", "--executor", "nonexistent")
}
