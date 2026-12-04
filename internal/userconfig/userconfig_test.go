package userconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNamedExecutorProfilesAndValidation(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	t.Setenv(EnvConfig, cfgPath)
	for _, k := range []string{EnvExecutor, EnvBaseURL, EnvModel, EnvAPIKey, EnvProtocol, EnvReasoningEffort} {
		t.Setenv(k, "")
	}

	raw := `version: 1
default_executor: ds-chat
budget:
  max_requests: 200
  max_tokens: 2000000
executors:
  ds-chat:
    type: api
    protocol: openai-chat
    base_url: https://api.example.invalid/v1
    model: deepseek-v4.1-flash
    api_key_env: MY_DS_KEY
    reasoning_effort: medium
    budget:
      max_requests: 80
  oai-resp:
    type: api
    protocol: openai-responses
    base_url: https://api.example.invalid/v1
    model: custom-model-x
    api_key_env: MY_OAI_KEY
  codex-ro:
    type: agent
    preset: codex
    model: gpt-5.4
    reasoning_effort: high
    budget:
      max_requests: 25
`
	if err := os.WriteFile(cfgPath, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, gotPath, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if gotPath != cfgPath {
		t.Errorf("path = %q, want %q", gotPath, cfgPath)
	}
	if cfg.EffectiveDefault() != "ds-chat" {
		t.Errorf("EffectiveDefault = %q, want ds-chat", cfg.EffectiveDefault())
	}

	// Default resolution.
	res, ok, err := cfg.ResolveExecutor("")
	if err != nil || !ok || res.Name != "ds-chat" || res.Profile.EffectiveProtocol() != ProtocolOpenAIChat || res.Profile.ReasoningEffort != "medium" {
		t.Fatalf("ResolveExecutor(default) = %+v, %v, %v", res, ok, err)
	}
	// Explicit Responses API profile.
	res, ok, err = cfg.ResolveExecutor("oai-resp")
	if err != nil || !ok || res.Profile.EffectiveProtocol() != ProtocolOpenAIResponses || res.Profile.Model != "custom-model-x" {
		t.Fatalf("ResolveExecutor(oai-resp) = %+v, %v, %v", res, ok, err)
	}
	// Explicit Codex agent profile.
	res, ok, err = cfg.ResolveExecutor("codex-ro")
	if err != nil || !ok || res.Profile.Type != ExecutorAgent || res.Profile.Preset != "codex" || res.Profile.Model != "gpt-5.4" {
		t.Fatalf("ResolveExecutor(codex-ro) = %+v, %v, %v", res, ok, err)
	}
	// agent:codex-ro resolves named agent profile.
	res, ok, err = cfg.ResolveExecutor("agent:codex-ro")
	if err != nil || !ok || res.Profile.Model != "gpt-5.4" {
		t.Fatalf("ResolveExecutor(agent:codex-ro) = %+v, %v, %v", res, ok, err)
	}
	// AllAPIKeyEnvs collects every API profile key env so agent processes strip them all.
	envs := cfg.AllAPIKeyEnvs()
	if strings.Join(envs, ",") != "MY_DS_KEY,MY_OAI_KEY" {
		t.Errorf("AllAPIKeyEnvs = %v, want [MY_DS_KEY MY_OAI_KEY]", envs)
	}
	// Budget precedence: flag > executor > global > default.
	b := ResolveBudget(Budget{}, cfg.Executors["ds-chat"].Budget, cfg.Budget, Budget{MaxRequests: 300, MaxTokens: 3000000})
	if b.MaxRequests != 80 || b.MaxTokens != 2000000 {
		t.Errorf("ResolveBudget(exec+global) = %+v, want {80 2000000}", b)
	}
	b = ResolveBudget(Budget{MaxRequests: -1, MaxTokens: 50000}, cfg.Executors["ds-chat"].Budget, cfg.Budget, Budget{MaxRequests: 300, MaxTokens: 3000000})
	if b.MaxRequests != 0 || b.MaxTokens != 50000 {
		t.Errorf("ResolveBudget(flag override) = %+v, want {0 50000}", b)
	}
}

func TestLegacyConfigBackwardCompatibility(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	t.Setenv(EnvConfig, cfgPath)
	for _, k := range []string{EnvExecutor, EnvBaseURL, EnvModel, EnvAPIKey, EnvProtocol, EnvReasoningEffort} {
		t.Setenv(k, "")
	}

	raw := `version: 1
executor: model
model:
  base_url: https://legacy.invalid/v1
  name: legacy-m
  api_key_env: LEGACY_KEY
agents:
  custom:
    command: ["echo", "{prompt}"]
`
	if err := os.WriteFile(cfgPath, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, _, err := Load()
	if err != nil {
		t.Fatalf("Load legacy: %v", err)
	}
	res, ok, err := cfg.ResolveExecutor("")
	if err != nil || !ok || res.Profile.Type != ExecutorAPI || res.Profile.Model != "legacy-m" || !res.FromLegacy {
		t.Fatalf("legacy model = %+v, %v, %v", res, ok, err)
	}
	res, ok, err = cfg.ResolveExecutor("agent:custom")
	if err != nil || !ok || res.Profile.Type != ExecutorAgent || len(res.Profile.Command) != 2 {
		t.Fatalf("legacy agent = %+v, %v, %v", res, ok, err)
	}
}

func TestInvalidExecutorProfilesRejected(t *testing.T) {
	cases := []struct {
		name string
		yaml string
	}{
		{"bad-type", "version: 1\nexecutors:\n  x:\n    type: magic\n"},
		{"bad-protocol", "version: 1\nexecutors:\n  x:\n    type: api\n    protocol: grpc\n"},
		{"agent-with-api-key", "version: 1\nexecutors:\n  x:\n    type: agent\n    preset: codex\n    api_key_env: SECRET\n"},
		{"agent-missing-cmd", "version: 1\nexecutors:\n  x:\n    type: agent\n"},
		{"api-with-command", "version: 1\nexecutors:\n  x:\n    type: api\n    command: [\"sh\"]\n"},
		{"reserved-name", "version: 1\nexecutors:\n  model:\n    type: api\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "config.yaml")
			t.Setenv(EnvConfig, p)
			if err := os.WriteFile(p, []byte(tc.yaml), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, _, err := Load(); err == nil {
				t.Errorf("Load(%s) succeeded, want error", tc.name)
			}
		})
	}
}

func TestCodexRecommendedDefaultNativeInheritanceAndPrecedence(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	t.Setenv(EnvConfig, cfgPath)
	for _, k := range []string{EnvExecutor, EnvBaseURL, EnvModel, EnvAPIKey, EnvProtocol, EnvReasoningEffort} {
		t.Setenv(k, "")
	}

	// 1. Empty config: built-in "codex" shorthand uses recommended low-cost Luna default,
	// while "agent:codex" preserves native Codex CLI defaults (empty model & effort),
	// and unknown executor returns an error (no silent fallback).
	cfg, _, err := Load()
	if err != nil {
		t.Fatalf("Load empty: %v", err)
	}
	res, ok, err := cfg.ResolveExecutor("codex")
	if err != nil || !ok || res.Source != SourceRecommended || res.Profile.Preset != "codex" ||
		res.Profile.Model != RecommendedCodexModel || res.Profile.ReasoningEffort != RecommendedCodexReasoningEffort {
		t.Fatalf("ResolveExecutor(codex) = %+v, %v, %v", res, ok, err)
	}
	native, ok, err := cfg.ResolveExecutor("agent:codex")
	if err != nil || !ok || native.Source != SourceAgentNative || native.Profile.Preset != "codex" ||
		native.Profile.Model != "" || native.Profile.ReasoningEffort != "" {
		t.Fatalf("ResolveExecutor(agent:codex) = %+v, %v, %v", native, ok, err)
	}
	if _, _, err := cfg.ResolveExecutor("no-such-profile"); err == nil {
		t.Fatal("unknown executor succeeded, want error")
	}

	// 2. Direct API env vars (RWIKI_LLM_MODEL, RWIKI_LLM_REASONING_EFFORT) must NOT
	// leak into Agent CLI profiles, while they DO override Direct API profiles.
	t.Setenv(EnvModel, "env-api-model")
	t.Setenv(EnvReasoningEffort, "high")
	raw := `version: 1
executors:
  codex:
    type: agent
    preset: codex
    model: user-custom-codex-model
    reasoning_effort: low
  codex-native:
    type: agent
    preset: codex
  api-prof:
    type: api
    protocol: openai-responses
    base_url: https://api.example.invalid/v1
    model: profile-api-model
    reasoning_effort: low
`
	if err := os.WriteFile(cfgPath, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg2, _, err := Load()
	if err != nil {
		t.Fatalf("Load explicit: %v", err)
	}
	// User's explicit executors.codex always beats the built-in recommended default.
	gotCodex, ok, err := cfg2.ResolveExecutor("codex")
	if err != nil || !ok || gotCodex.Source != SourceProfile ||
		gotCodex.Profile.Model != "user-custom-codex-model" || gotCodex.Profile.ReasoningEffort != "low" {
		t.Fatalf("user executors.codex = %+v, %v, %v", gotCodex, ok, err)
	}
	// User's codex-native profile stays empty (inherits Codex CLI config, unaffected by RWIKI_LLM_*).
	gotNative, ok, err := cfg2.ResolveExecutor("codex-native")
	if err != nil || !ok || gotNative.Source != SourceProfile ||
		gotNative.Profile.Model != "" || gotNative.Profile.ReasoningEffort != "" {
		t.Fatalf("user executors.codex-native = %+v, %v, %v", gotNative, ok, err)
	}
	// Direct API profile receives RWIKI_LLM_* overrides cleanly.
	gotAPI, ok, err := cfg2.ResolveExecutor("api-prof")
	if err != nil || !ok || gotAPI.Source != SourceProfile ||
		gotAPI.Profile.Model != "env-api-model" || gotAPI.Profile.ReasoningEffort != "high" {
		t.Fatalf("user executors.api-prof = %+v, %v, %v", gotAPI, ok, err)
	}
}
