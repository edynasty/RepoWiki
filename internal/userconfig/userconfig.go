// Package userconfig loads the per-user RepoWiki configuration: named executor
// profiles (Direct API and Agent CLI), default executor selection, and run
// budgets. These settings decide where source code is sent and what may spend
// money, so they never come from a repository; a project can only narrow what
// RepoWiki reads.
package userconfig

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/observe"
	yaml "go.yaml.in/yaml/v3"
)

// Executor profile types.
const (
	ExecutorAPI   = "api"   // Direct API executor (base_url + model + protocol + api_key_env)
	ExecutorAgent = "agent" // External Agent CLI executor (preset or custom command; reuses CLI auth)
)

// Direct API protocols (decoupled from model vendors/providers).
const (
	ProtocolOpenAIChat      = "openai-chat"
	ProtocolOpenAIResponses = "openai-responses"
)

// Recommended default Codex CLI model and reasoning effort for knowledge
// generation (verified against codex-cli 0.172.0: slug "gpt-6-luna",
// supported reasoning efforts: low, medium, high, xhigh, max). Used only in
// the example configuration and the built-in unconfigured "codex" shorthand;
// never overrides a user's explicit profile or native agent configuration.
const (
	RecommendedCodexModel           = "gpt-6-luna"
	RecommendedCodexReasoningEffort = "medium"
	RecommendedCodexTimeoutSeconds  = 0
)

// Executor resolution sources distinguish user-defined profiles, RepoWiki's
// recommended built-in default, native agent CLI defaults, and legacy config.
const (
	SourceProfile     = "profile"
	SourceRecommended = "recommended"
	SourceAgentNative = "agent-native"
	SourceLegacy      = "legacy"
)

// Config is ~/.config/rwiki/config.yaml (see Path).
type Config struct {
	Version int `yaml:"version"`

	// DefaultExecutor names the default profile from Executors (or a legacy
	// shorthand such as "model" or "agent:<name>"). Empty means none:
	// interactive Skill sessions need no executor, while unattended generate/
	// update commands ask for --executor.
	DefaultExecutor string `yaml:"default_executor,omitempty"`

	// Executors defines named executor profiles (type: api or type: agent),
	// selectable via default_executor or --executor <name>.
	Executors map[string]ExecutorProfile `yaml:"executors,omitempty"`

	// Budget sets global per-run limits. Executor profiles may specify their
	// own budget; CLI flags override both.
	Budget Budget `yaml:"budget,omitempty"`

	// Concurrency is the number of tasks run in parallel (default 2).
	Concurrency int `yaml:"concurrency,omitempty"`

	// Pricing holds reference rates keyed by exact observed model; each rate
	// applies only to its explicitly configured route.
	Pricing map[string]observe.PriceEntry `yaml:"pricing,omitempty"`

	// Legacy single-executor v1 fields retained for backward compatibility.
	Executor string           `yaml:"executor,omitempty"`
	Model    Model            `yaml:"model,omitempty"`
	Agents   map[string]Agent `yaml:"agents,omitempty"`
}

// ExecutorProfile configures one named executor (either Direct API or Agent CLI).
type ExecutorProfile struct {
	Type string `yaml:"type"` // "api" or "agent"

	// Direct API fields (type: api).
	Protocol        string            `yaml:"protocol,omitempty"` // "openai-chat" (default) or "openai-responses"
	BaseURL         string            `yaml:"base_url,omitempty"`
	Model           string            `yaml:"model,omitempty"` // also optional model override for agent presets
	APIKeyEnv       string            `yaml:"api_key_env,omitempty"`
	Headers         map[string]string `yaml:"headers,omitempty"`
	ContextTokens   int               `yaml:"context_tokens,omitempty"`
	MaxOutputTokens int               `yaml:"max_output_tokens,omitempty"`
	Temperature     *float64          `yaml:"temperature,omitempty"`
	ReasoningEffort string            `yaml:"reasoning_effort,omitempty"` // optional for API and agent presets that support it
	MaxSteps        int               `yaml:"max_steps,omitempty"`
	FinalToolChoice string            `yaml:"final_tool_choice,omitempty"`

	// Agent CLI fields (type: agent).
	Preset      string            `yaml:"preset,omitempty"`  // codex, omp, claude, opencode, agy, cursor
	Profile     string            `yaml:"profile,omitempty"` // optional CLI profile (e.g. codex -p, omp --profile)
	Command     []string          `yaml:"command,omitempty"` // custom command override
	Env         map[string]string `yaml:"env,omitempty"`
	BillingMode string            `yaml:"billing_mode,omitempty"` // subscription is an explicit operator declaration for an Agent CLI

	// Shared limits.
	TimeoutSeconds int         `yaml:"timeout_seconds,omitempty"`
	MaxReadLines   int         `yaml:"max_read_lines,omitempty"`
	MaxToolBytes   int         `yaml:"max_tool_bytes,omitempty"`
	Budget         Budget      `yaml:"budget,omitempty"`
	Cache          CacheConfig `yaml:"cache,omitempty"`
}

// CacheConfig configures optional prompt-cache behavior for an executor.
// Normal users need not set it; empty defaults to enabled="auto".
type CacheConfig struct {
	Enabled   string `yaml:"enabled,omitempty" json:"enabled,omitempty"` // auto (default), on, off
	Key       string `yaml:"key,omitempty" json:"key,omitempty"`
	Retention string `yaml:"retention,omitempty" json:"retention,omitempty"` // e.g. in_memory, 24h
	Account   string `yaml:"account,omitempty" json:"account,omitempty"`     // non-secret cache namespace label
}

// Model is the legacy single OpenAI-compatible direct API configuration.
type Model struct {
	Protocol string `yaml:"protocol,omitempty"`
	BaseURL  string `yaml:"base_url,omitempty"`
	Name     string `yaml:"name,omitempty"`
	// APIKeyEnv names the environment variable holding the key. The key
	// itself is never stored in a file RepoWiki writes or reads.
	APIKeyEnv       string            `yaml:"api_key_env,omitempty"`
	Headers         map[string]string `yaml:"headers,omitempty"`
	ContextTokens   int               `yaml:"context_tokens,omitempty"`
	MaxOutputTokens int               `yaml:"max_output_tokens,omitempty"`
	Temperature     *float64          `yaml:"temperature,omitempty"`
	ReasoningEffort string            `yaml:"reasoning_effort,omitempty"`
	TimeoutSeconds  int               `yaml:"timeout_seconds,omitempty"`
	// MaxSteps bounds tool-calling requests per task (default 24).
	MaxSteps int         `yaml:"max_steps,omitempty"`
	Cache    CacheConfig `yaml:"cache,omitempty"`
}

// Agent is a headless coding agent command. Arguments may contain
// {prompt} (the task prompt), {dir} (the project root) and {out} (a file the
// agent's final message is written to, when the agent supports it). When no
// argument contains {prompt} the prompt is written to standard input.
type Agent struct {
	Command        []string          `yaml:"command"`
	Env            map[string]string `yaml:"env,omitempty"`
	TimeoutSeconds int               `yaml:"timeout_seconds,omitempty"`
	// OutputFormat optionally names a known structured stdout parser ("codex-json", "omp-json", "agy-json").
	OutputFormat string `yaml:"-"`
	// ResumeAGYRepairs is a capability of the built-in stream-json preset only.
	ResumeAGYRepairs bool `yaml:"-"`
	// OMPCacheMode is auto/on/off for the built-in OMP preset. A custom
	// command may emit the same JSONL but owns its own tools and routing.
	OMPCacheMode string `yaml:"-"`
}

// Budget limits one generate or update run. Zero means inherit/default; -1
// means unlimited.
type Budget struct {
	MaxRequests int `yaml:"max_requests,omitempty" json:"maxRequests"`
	MaxTokens   int `yaml:"max_tokens,omitempty" json:"maxTokens"`
}

// Environment overrides, highest precedence. Unified under RWIKI_* to avoid
// colliding with unrelated tools that use REPOWIKI_*.
const (
	EnvHome            = "RWIKI_HOME"
	EnvConfig          = "RWIKI_CONFIG"
	EnvBaseURL         = "RWIKI_LLM_BASE_URL"
	EnvModel           = "RWIKI_LLM_MODEL"
	EnvAPIKey          = "RWIKI_LLM_API_KEY"
	EnvProtocol        = "RWIKI_LLM_PROTOCOL"
	EnvReasoningEffort = "RWIKI_LLM_REASONING_EFFORT"
	EnvExecutor        = "RWIKI_EXECUTOR"
)

// Path returns the configuration file location: $RWIKI_CONFIG, else
// $RWIKI_HOME/config.yaml when RWIKI_HOME is set, else the platform user
// configuration directory (<UserConfigDir>/rwiki/config.yaml).
func Path() (string, error) {
	if p := os.Getenv(EnvConfig); p != "" {
		return filepath.Abs(p)
	}
	if h := os.Getenv(EnvHome); h != "" {
		return filepath.Abs(filepath.Join(h, "config.yaml"))
	}
	d, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("cannot locate the user configuration directory (set %s): %w", EnvConfig, err)
	}
	return filepath.Join(d, "rwiki", "config.yaml"), nil
}

// Load reads the configuration (missing file = defaults), validates all
// executor profiles, and applies environment overrides.
func Load() (*Config, string, error) {
	path, err := Path()
	if err != nil {
		return nil, "", err
	}
	cfg := &Config{Version: 1}
	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, path, err
	default:
		dec := yaml.NewDecoder(bytes.NewReader(data))
		dec.KnownFields(true)
		if err := dec.Decode(cfg); err != nil && !errors.Is(err, io.EOF) {
			return nil, path, configYAMLError(path, err)
		}
		if err := dec.Decode(new(any)); !errors.Is(err, io.EOF) {
			return nil, path, fmt.Errorf("%s: configuration must contain only one YAML document", path)
		}
	}
	if v := os.Getenv(EnvBaseURL); v != "" {
		cfg.Model.BaseURL = v
	}
	if v := os.Getenv(EnvModel); v != "" {
		cfg.Model.Name = v
	}
	if v := os.Getenv(EnvProtocol); v != "" {
		cfg.Model.Protocol = v
	}
	if v := os.Getenv(EnvReasoningEffort); v != "" {
		cfg.Model.ReasoningEffort = v
	}
	if v := os.Getenv(EnvExecutor); v != "" {
		cfg.DefaultExecutor = v
		cfg.Executor = v
	}
	if err := cfg.Validate(path); err != nil {
		return nil, path, err
	}
	return cfg, path, nil
}

// Decoder errors can contain raw scalar values, including secrets. Keep
// line numbers and ordinary unknown field names, not the raw values.
func configYAMLError(path string, err error) error {
	var details []string
	var te *yaml.TypeError
	if errors.As(err, &te) {
		for _, detail := range te.Errors {
			location, rest, _ := strings.Cut(detail, ": ")
			number, ok := strings.CutPrefix(location, "line ")
			if !ok || number == "" || strings.ContainsFunc(number, func(r rune) bool { return r < '0' || r > '9' }) {
				continue
			}
			if field, ok := strings.CutPrefix(rest, "field "); ok {
				field, _, _ = strings.Cut(field, " not found in type ")
				if field != "" && !strings.ContainsFunc(field, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' }) {
					details = append(details, location+": unknown field "+field)
					continue
				}
			}
			details = append(details, location+": incompatible value or duplicate field")
		}
	}
	if len(details) > 0 {
		return fmt.Errorf("%s: invalid YAML configuration (%s)", path, strings.Join(details, "; "))
	}
	return fmt.Errorf("%s: invalid YAML configuration", path)
}

// ValidateModelOptions checks argument syntax without hard-coding an API
// provider's model or reasoning catalog.
func (p ExecutorProfile) ValidateModelOptions() error {
	for _, field := range []struct{ name, value string }{{"model", p.Model}, {"reasoning_effort", p.ReasoningEffort}, {"profile", p.Profile}} {
		if field.value != "" && (strings.HasPrefix(field.value, "-") || strings.ContainsFunc(field.value, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) })) {
			return fmt.Errorf("invalid %s: expected a value without whitespace, control characters or a leading dash", field.name)
		}
	}
	return nil
}

func (p ExecutorProfile) validateAPI() error {
	if p.Protocol != "" && !validProtocol(p.Protocol) {
		return fmt.Errorf("unsupported protocol (want %s or %s)", ProtocolOpenAIChat, ProtocolOpenAIResponses)
	}
	if p.BaseURL != "" {
		u, err := url.Parse(p.BaseURL)
		if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
			return fmt.Errorf("invalid base_url: expected an HTTP(S) endpoint prefix without credentials, query or fragment")
		}
	}
	if strings.ContainsAny(p.APIKeyEnv, "=\x00\r\n \t") {
		return fmt.Errorf("invalid api_key_env name")
	}
	if err := p.Cache.Validate(true); err != nil {
		return err
	}
	if err := llm.ValidateCacheConfig(llm.Config{BaseURL: p.BaseURL, Protocol: p.EffectiveProtocol(), FinalToolChoice: p.FinalToolChoice,
		Cache: llm.CacheConfig{Enabled: p.Cache.Enabled, Key: p.Cache.Key, Retention: p.Cache.Retention}}); err != nil {
		return err
	}
	return p.ValidateModelOptions()
}

// Validate checks cache configuration values loudly.
func (c CacheConfig) Validate(isAPI bool) error {
	mode := strings.ToLower(strings.TrimSpace(c.Enabled))
	switch mode {
	case "", "auto", "on", "off":
	default:
		return fmt.Errorf("invalid cache.enabled %q (want auto, on, or off)", c.Enabled)
	}
	for _, f := range []struct{ name, val string }{{"cache.key", c.Key}, {"cache.retention", c.Retention}, {"cache.account", c.Account}} {
		if f.val == "" {
			continue
		}
		if !isAPI {
			return fmt.Errorf("%s is only valid for Direct API (type: api) profiles", f.name)
		}
		if strings.HasPrefix(f.val, "-") || strings.ContainsFunc(f.val, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
			return fmt.Errorf("invalid %s: expected a token without whitespace, control characters or a leading dash", f.name)
		}
	}
	return nil
}

// Validate checks executor profiles and legacy fields.
func (c *Config) Validate(path string) error {
	if c.Version != 1 {
		return fmt.Errorf("%s: unsupported user configuration version (want 1)", path)
	}
	if err := c.LegacyModelProfile().validateAPI(); err != nil {
		return fmt.Errorf("%s: legacy model: %w", path, err)
	}
	for name, a := range c.Agents {
		if len(a.Command) == 0 || strings.TrimSpace(a.Command[0]) == "" {
			return fmt.Errorf("%s: agents.%s.command is empty", path, name)
		}
	}
	for _, name := range c.ExecutorNames() {
		prof := c.Executors[name]
		if strings.TrimSpace(name) == "" || name == "model" || strings.HasPrefix(name, "agent:") {
			return fmt.Errorf("%s: executors.%q: invalid profile name (cannot be empty, \"model\", or start with \"agent:\")", path, name)
		}
		if prof.BillingMode != "" && (prof.Type != ExecutorAgent || prof.BillingMode != "subscription") {
			return fmt.Errorf("%s: executors.%s.billing_mode only accepts subscription for Agent CLI profiles", path, name)
		}
		switch prof.Type {
		case ExecutorAPI:
			if err := prof.validateAPI(); err != nil {
				return fmt.Errorf("%s: executors.%s: %w", path, name, err)
			}
			if prof.Preset != "" || prof.Profile != "" || len(prof.Command) > 0 {
				return fmt.Errorf("%s: executors.%s (type: api) must not set preset, profile or command", path, name)
			}
		case ExecutorAgent:
			if err := prof.ValidateModelOptions(); err != nil {
				return fmt.Errorf("%s: executors.%s: %w", path, name, err)
			}
			if len(prof.Command) > 0 && strings.TrimSpace(prof.Command[0]) == "" {
				return fmt.Errorf("%s: executors.%s.command must start with an executable", path, name)
			}
			if prof.Preset == "" && len(prof.Command) == 0 {
				return fmt.Errorf("%s: executors.%s (type: agent) needs preset or command", path, name)
			}
			if prof.BaseURL != "" || prof.APIKeyEnv != "" || prof.Protocol != "" || len(prof.Headers) > 0 || prof.FinalToolChoice != "" {
				return fmt.Errorf("%s: executors.%s (type: agent) must not set base_url, api_key_env, protocol, headers or final_tool_choice (agent CLIs reuse their own auth)", path, name)
			}
			if err := prof.Cache.Validate(false); err != nil {
				return fmt.Errorf("%s: executors.%s: %w", path, name, err)
			}
		default:
			return fmt.Errorf("%s: executors.%s.type %q is invalid (want %q or %q)", path, name, prof.Type, ExecutorAPI, ExecutorAgent)
		}
	}
	for model, p := range c.Pricing {
		if strings.TrimSpace(model) == "" {
			return fmt.Errorf("%s: pricing key must not be empty", path)
		}
		for _, rate := range []float64{p.UncachedInputPerM, p.CachedInputPerM, p.CacheWritePerM, p.OutputPerM, p.ReasoningPerM} {
			if math.IsNaN(rate) || math.IsInf(rate, 0) || rate < 0 {
				return fmt.Errorf("%s: pricing.%s contains non-finite or negative price", path, model)
			}
		}
		if p.CacheWriteMode != "" && p.CacheWriteMode != observe.WriteReplacement && p.CacheWriteMode != observe.WriteSurcharge {
			return fmt.Errorf("%s: pricing.%s.cache_write_mode must be replacement or surcharge", path, model)
		}
	}
	return nil
}

func validProtocol(p string) bool {
	return p == ProtocolOpenAIChat || p == ProtocolOpenAIResponses
}

// EffectiveDefault returns default_executor, falling back to legacy executor.
func (c *Config) EffectiveDefault() string {
	if strings.TrimSpace(c.DefaultExecutor) != "" {
		return strings.TrimSpace(c.DefaultExecutor)
	}
	return strings.TrimSpace(c.Executor)
}

// EffectiveProtocol returns p.Protocol or ProtocolOpenAIChat when omitted.
func (p ExecutorProfile) EffectiveProtocol() string {
	if p.Protocol == "" {
		return ProtocolOpenAIChat
	}
	return p.Protocol
}

// APIKey resolves the API key for an API profile from RWIKI_LLM_API_KEY or
// profile.APIKeyEnv.
func (p ExecutorProfile) APIKey() (key, from string) {
	if v := os.Getenv(EnvAPIKey); v != "" {
		return v, EnvAPIKey
	}
	if p.APIKeyEnv != "" {
		return os.Getenv(p.APIKeyEnv), p.APIKeyEnv
	}
	return "", ""
}

// ModelConfigured reports whether the API profile has base_url and model set.
func (p ExecutorProfile) ModelConfigured() bool {
	return strings.TrimSpace(p.BaseURL) != "" && strings.TrimSpace(p.Model) != ""
}

// APIKey returns the legacy model API key from RWIKI_LLM_API_KEY or
// model.api_key_env.
func (c *Config) APIKey() (key, from string) {
	if v := os.Getenv(EnvAPIKey); v != "" {
		return v, EnvAPIKey
	}
	if c.Model.APIKeyEnv != "" {
		return os.Getenv(c.Model.APIKeyEnv), c.Model.APIKeyEnv
	}
	return "", ""
}

// ModelConfigured reports whether the legacy model endpoint and name are set.
func (c *Config) ModelConfigured() bool {
	return strings.TrimSpace(c.Model.BaseURL) != "" && strings.TrimSpace(c.Model.Name) != ""
}

// LegacyModelProfile converts legacy Config.Model into an ExecutorProfile.
func (c *Config) LegacyModelProfile() ExecutorProfile {
	return ExecutorProfile{
		Type:            ExecutorAPI,
		Protocol:        c.Model.Protocol,
		BaseURL:         c.Model.BaseURL,
		Model:           c.Model.Name,
		APIKeyEnv:       c.Model.APIKeyEnv,
		Headers:         c.Model.Headers,
		ContextTokens:   c.Model.ContextTokens,
		MaxOutputTokens: c.Model.MaxOutputTokens,
		Temperature:     c.Model.Temperature,
		ReasoningEffort: c.Model.ReasoningEffort,
		TimeoutSeconds:  c.Model.TimeoutSeconds,
		MaxSteps:        c.Model.MaxSteps,
		Cache:           c.Model.Cache,
	}
}

// ResolvedExecutor is the result of resolving a CLI --executor choice (or
// default_executor) against named profiles, legacy fields, and env overrides.
type ResolvedExecutor struct {
	Name    string
	Profile ExecutorProfile
	// Source identifies where the profile came from: SourceProfile (named
	// executors entry), SourceRecommended (built-in recommended "codex"
	// shorthand when unconfigured), SourceAgentNative (agent:<preset>
	// inheriting the agent CLI's native defaults), or SourceLegacy.
	Source string
	// FromLegacy is true when resolved from legacy model/agents fields or
	// built-in agent:<preset> shorthand rather than a named executors entry.
	FromLegacy bool
}

// ResolveExecutor resolves choice (or EffectiveDefault when empty) into a
// concrete ExecutorProfile. Returns (res, true, nil) on success, (zero, false, nil)
// when no executor is configured, or an error for an unknown profile name.
//
// Precedence:
//   - Named profile in executors: always wins (never overwritten by recommended defaults).
//   - Direct API profiles apply RWIKI_LLM_* env overrides; Agent CLI profiles do
//     NOT inherit RWIKI_LLM_* env vars so Direct API settings cannot accidentally
//     override external agent CLIs.
//   - Built-in shorthand "codex" (when no executors.codex or agents.codex exists)
//     resolves to RepoWiki's recommended low-cost Codex profile (gpt-6-luna / medium).
//   - Shorthand "agent:<preset>" (when no named profile matches) inherits the
//     agent CLI's own native model and reasoning settings.
func (c *Config) ResolveExecutor(choice string) (ResolvedExecutor, bool, error) {
	choice = strings.TrimSpace(choice)
	if choice == "" {
		choice = c.EffectiveDefault()
	}
	if choice == "" {
		return ResolvedExecutor{}, false, nil
	}
	// 1. Named profile in executors:.
	if prof, ok := c.Executors[choice]; ok {
		if prof.Type == ExecutorAPI {
			prof = applyEnvToAPIProfile(prof)
		}
		return ResolvedExecutor{Name: choice, Profile: prof, Source: SourceProfile}, true, nil
	}
	// 2. Legacy shorthand "model": uses legacy model: block + env overrides
	// (or falls back to default_executor when it is a type: api profile and
	// legacy model: is unset).
	if choice == "model" {
		if c.ModelConfigured() {
			return ResolvedExecutor{Name: "model", Profile: c.LegacyModelProfile(), Source: SourceLegacy, FromLegacy: true}, true, nil
		}
		if def := c.EffectiveDefault(); def != "" && def != "model" {
			if prof, ok := c.Executors[def]; ok && prof.Type == ExecutorAPI {
				return ResolvedExecutor{Name: def, Profile: applyEnvToAPIProfile(prof), Source: SourceProfile}, true, nil
			}
		}
		return ResolvedExecutor{Name: "model", Profile: c.LegacyModelProfile(), Source: SourceLegacy, FromLegacy: true}, true, nil
	}
	// 3. Shorthand "agent:<name>": named agent profile, legacy agents.<name>,
	// or built-in preset name inheriting the agent CLI's native defaults.
	if strings.HasPrefix(choice, "agent:") {
		name := strings.TrimPrefix(choice, "agent:")
		if prof, ok := c.Executors[name]; ok && prof.Type == ExecutorAgent {
			return ResolvedExecutor{Name: name, Profile: prof, Source: SourceProfile}, true, nil
		}
		if a, ok := c.Agents[name]; ok {
			return ResolvedExecutor{
				Name: name,
				Profile: ExecutorProfile{
					Type:           ExecutorAgent,
					Command:        a.Command,
					Env:            a.Env,
					TimeoutSeconds: a.TimeoutSeconds,
				},
				Source:     SourceLegacy,
				FromLegacy: true,
			}, true, nil
		}
		return ResolvedExecutor{
			Name:       name,
			Profile:    ExecutorProfile{Type: ExecutorAgent, Preset: name},
			Source:     SourceAgentNative,
			FromLegacy: true,
		}, true, nil
	}
	// 4. Built-in recommended shorthand "codex" when the user has not defined
	// executors.codex or legacy agents.codex. Respects legacy agents.codex if present.
	if choice == "codex" {
		if a, ok := c.Agents["codex"]; ok {
			return ResolvedExecutor{
				Name: "codex",
				Profile: ExecutorProfile{
					Type:           ExecutorAgent,
					Command:        a.Command,
					Env:            a.Env,
					TimeoutSeconds: a.TimeoutSeconds,
				},
				Source:     SourceLegacy,
				FromLegacy: true,
			}, true, nil
		}
		return ResolvedExecutor{
			Name: "codex",
			Profile: ExecutorProfile{
				Type:            ExecutorAgent,
				Preset:          "codex",
				Model:           RecommendedCodexModel,
				ReasoningEffort: RecommendedCodexReasoningEffort,
				TimeoutSeconds:  RecommendedCodexTimeoutSeconds,
			},
			Source: SourceRecommended,
		}, true, nil
	}
	return ResolvedExecutor{}, false, fmt.Errorf("unknown executor %q", choice)
}

func applyEnvToAPIProfile(p ExecutorProfile) ExecutorProfile {
	if v := os.Getenv(EnvBaseURL); v != "" {
		p.BaseURL = v
	}
	if v := os.Getenv(EnvModel); v != "" {
		p.Model = v
	}
	if v := os.Getenv(EnvProtocol); v != "" {
		p.Protocol = v
	}
	if v := os.Getenv(EnvReasoningEffort); v != "" {
		p.ReasoningEffort = v
	}
	return p
}

// AllAPIKeyEnvs returns every api_key_env variable name referenced anywhere in
// the configuration so external agent subprocesses can strip them all.
func (c *Config) AllAPIKeyEnvs() []string {
	seen := map[string]bool{}
	var out []string
	add := func(k string) {
		k = strings.TrimSpace(k)
		if k != "" && !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	add(c.Model.APIKeyEnv)
	for _, p := range c.Executors {
		add(p.APIKeyEnv)
	}
	sort.Strings(out)
	return out
}

// ExecutorNames returns sorted named profile keys from Executors.
func (c *Config) ExecutorNames() []string {
	out := make([]string, 0, len(c.Executors))
	for k := range c.Executors {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ResolveBudget combines CLI flag, executor-level budget, global budget, and
// built-in defaults. Precedence per field: flag > executor > global > default.
// Negative means unlimited (returned as 0); zero inherits from the next level.
func ResolveBudget(flag, execBudget, globalBudget, defaults Budget) Budget {
	pick := func(f, e, g, d int) int {
		switch {
		case f < 0:
			return 0
		case f > 0:
			return f
		case e < 0:
			return 0
		case e > 0:
			return e
		case g < 0:
			return 0
		case g > 0:
			return g
		}
		return d
	}
	return Budget{
		MaxRequests: pick(flag.MaxRequests, execBudget.MaxRequests, globalBudget.MaxRequests, defaults.MaxRequests),
		MaxTokens:   pick(flag.MaxTokens, execBudget.MaxTokens, globalBudget.MaxTokens, defaults.MaxTokens),
	}
}

// Example is a commented configuration written by 'rwiki config init'.
const Example = `# RepoWiki (rwiki) user configuration. Never committed; holds what a repository
# must not decide: where code is sent, which agent CLI runs, and what may spend money.
# Interactive agent sessions using the rwiki Skill need no configuration here.
version: 1

# Default named executor profile for 'rwiki generate' and 'rwiki update'
# (override per run with '--executor <profile>', '--model', '--reasoning-effort'):
# default_executor: codex

# Global per-run budget defaults (overridable per executor and via CLI flags).
# Use -1 for unlimited. For external Agent CLIs, max_requests bounds invocations;
# token usage is reported as observed (post-hoc) or unmeasured, never strictly
# enforced mid-invocation.
budget:
  max_requests: 300
  max_tokens: 3000000

# Tasks run in parallel (default 2).
# concurrency: 2

# Named executor profiles. Choose between Agent CLI profiles (reuse your
# existing CLI login; rwiki never reads or copies CLI credentials) and Direct
# API profiles (protocol decoupled from model vendor: openai-chat or
# openai-responses).
# executors:
#   # Recommended low-cost Codex CLI default (verified slug: gpt-6-luna).
#   codex:
#     type: agent
#     preset: codex
#     model: gpt-6-luna
#     reasoning_effort: medium
#     timeout_seconds: 300
#
#   # Inherit Codex CLI's own ~/.codex/config.toml model and reasoning settings:
#   codex-native:
#     type: agent
#     preset: codex
#
#   omp:
#     type: agent
#     preset: omp
#     # model: local/combo/deepseek-v4.1-flash
#     # reasoning_effort: medium
#
#   deepseek:
#     type: api
#     protocol: openai-chat
#     base_url: https://your-endpoint.example/v1
#     api_key_env: RWIKI_API_KEY
#     model: your-model
#     reasoning_effort: medium
#     context_tokens: 64000
#     max_output_tokens: 8192
#     max_steps: 12
#     budget:
#       max_requests: 150
#       max_tokens: 1500000
#
#   responses:
#     type: api
#     protocol: openai-responses
#     base_url: https://your-endpoint.example/v1
#     api_key_env: RWIKI_API_KEY
#     model: your-model
#     reasoning_effort: medium
`
