package generate

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/userconfig"
)

// Executor writes entries for tasks. RepoWiki owns everything around it:
// which tasks exist, validation, provenance and publication.
type Executor interface {
	// Name identifies the executor in reports ("model:<name>", "agent:codex").
	Name() string
	// By is recorded as the author of published entries.
	By() string
	// Begin starts a task.
	Begin(req *Request, log *ReadLog) Session
	// Meter accounts requests (and tokens when known) for the whole run.
	Meter() *llm.Meter
	// VerifiesReads reports whether the executor's tool reads are observable,
	// so every source an entry cites must appear in the task's read log. The
	// embedded model executor can; an external agent's tools cannot.
	VerifiesReads() bool
}

// Session is one task's conversation with an executor.
type Session interface {
	// Draft returns the executor's reply for the task.
	Draft(ctx context.Context) (string, error)
	// Repair returns a corrected reply after a rejection.
	Repair(ctx context.Context, issues string) (string, error)
}

// ExecutorMeta reports transparent executor selection and model provenance so
// reports distinguish requested vs observed model identity (and native CLI
// defaults vs explicit overrides).
type ExecutorMeta struct {
	ProfileSource            string `json:"profileSource,omitempty"`
	RequestedModel           string `json:"requestedModel,omitempty"`
	RequestedReasoningEffort string `json:"requestedReasoningEffort,omitempty"`
	ObservedModel            string `json:"observedModel,omitempty"`
}

// MetaProvider is optionally implemented by Executors that expose model and
// reasoning-effort metadata.
type MetaProvider interface {
	Meta() ExecutorMeta
}

// ObserverAware is optionally implemented by Executors that emit structured
// runtime events onto an observe.Bus.
type ObserverAware interface {
	SetObserver(bus *observe.Bus)
}

// TextCompleter runs a single lightweight non-entry completion (e.g. for
// progressive multi-level Wiki catalog planning) reusing the executor's
// model/provider and prompt caching.
type TextCompleter interface {
	CompleteText(ctx context.Context, systemPrompt, userPrompt, cacheKey string) (string, error)
}

// ErrExecutor wraps executor failures (exit code 7 in the CLI).
var ErrExecutor = errors.New("executor failed")

// ---- Embedded model executor ----

// ModelExecutor runs tasks on a Direct API endpoint (openai-chat or
// openai-responses) with RepoWiki's read-only tools.
type ModelExecutor struct {
	ProfileName   string
	ProfileSource string
	Client        *llm.Client
	Root          *fsx.Root
	Knowledge     KnowledgeReader
	Language      string
	MaxReadLines  int
	Loop          llm.LoopOptions
	meter         *llm.Meter
}

// NewModelExecutor builds the Direct API executor from legacy config.Model.
func NewModelExecutor(cfg *userconfig.Config, meter *llm.Meter, root *fsx.Root, kr KnowledgeReader, language string) (*ModelExecutor, error) {
	return NewModelExecutorFromProfile("", cfg.LegacyModelProfile(), meter, root, kr, language)
}

// NewModelExecutorFromProfile builds the Direct API executor from a named
// ExecutorProfile (or legacy profile when profileName is empty).
func NewModelExecutorFromProfile(profileName string, prof userconfig.ExecutorProfile, meter *llm.Meter, root *fsx.Root, kr KnowledgeReader, language string) (*ModelExecutor, error) {
	if !prof.ModelConfigured() {
		return nil, fmt.Errorf("no model endpoint configured: set base_url and model in the user configuration (rwiki config) or %s and %s", userconfig.EnvBaseURL, userconfig.EnvModel)
	}
	key, _ := prof.APIKey()
	timeout := time.Duration(prof.TimeoutSeconds) * time.Second
	contextTokens := orDefault(prof.ContextTokens, 64000)
	identity, _ := json.Marshal([]string{profileName, prof.APIKeyEnv, prof.Cache.Account})
	config := llm.Config{
		Protocol:        prof.EffectiveProtocol(),
		BaseURL:         prof.BaseURL,
		APIKey:          key,
		Model:           prof.Model,
		Headers:         prof.Headers,
		MaxOutputTokens: orDefault(prof.MaxOutputTokens, 8192),
		ContextTokens:   contextTokens,
		Temperature:     prof.Temperature,
		ReasoningEffort: prof.ReasoningEffort,
		Timeout:         timeout,
		CacheIdentity:   string(identity),
		FinalToolChoice: prof.FinalToolChoice,
		Cache: llm.CacheConfig{
			Enabled:   prof.Cache.Enabled,
			Key:       prof.Cache.Key,
			Retention: prof.Cache.Retention,
		},
	}
	if err := llm.ValidateCacheConfig(config); err != nil {
		return nil, err
	}
	client := llm.NewClient(config, meter)
	loopOpts := llm.LoopOptions{
		MaxSteps:      orDefault(prof.MaxSteps, 12),
		ContextTokens: contextTokens,
	}
	if prof.MaxToolBytes > 0 {
		loopOpts.MaxToolOutput = prof.MaxToolBytes
		loopOpts.MaxTurnToolOutput = prof.MaxToolBytes * 2
	}
	return &ModelExecutor{
		ProfileName:  profileName,
		Client:       client,
		Root:         root,
		Knowledge:    kr,
		Language:     language,
		MaxReadLines: prof.MaxReadLines,
		meter:        meter,
		Loop:         loopOpts,
	}, nil
}

func orDefault(v, d int) int {
	if v > 0 {
		return v
	}
	return d
}

// Name implements Executor.
func (m *ModelExecutor) Name() string {
	if m.ProfileName != "" && m.ProfileName != "model" {
		return fmt.Sprintf("%s (%s:%s)", m.ProfileName, m.Client.Protocol(), m.Client.Model())
	}
	return "model:" + m.Client.Model()
}

// By implements Executor.
func (m *ModelExecutor) By() string { return "embedded:" + m.Client.Model() }

// Meter implements Executor.
func (m *ModelExecutor) Meter() *llm.Meter { return m.meter }

// VerifiesReads implements Executor: every file access goes through a tool
// that records the content hash, so a citation to an unread file is detectable.
func (m *ModelExecutor) VerifiesReads() bool { return true }

// Meta implements MetaProvider.
func (m *ModelExecutor) Meta() ExecutorMeta {
	return ExecutorMeta{
		ProfileSource:            m.ProfileSource,
		RequestedModel:           m.Client.Model(),
		RequestedReasoningEffort: m.Client.ReasoningEffort(),
		ObservedModel:            m.Client.ObservedModel(),
	}
}

// SetObserver implements ObserverAware.
func (m *ModelExecutor) SetObserver(bus *observe.Bus) {
	if m != nil && m.Client != nil {
		m.Client.SetObserver(bus)
	}
}

// CompleteText implements TextCompleter for lightweight single-turn structured
// planning calls without tool invocation.
func (m *ModelExecutor) CompleteText(ctx context.Context, systemPrompt, userPrompt, cacheKey string) (string, error) {
	if m == nil || m.Client == nil {
		return "", errors.New("model executor not configured")
	}
	resp, err := m.Client.Complete(ctx, llm.Request{
		Messages: []llm.Message{
			llm.StaticMessage("system", systemPrompt),
			llm.StaticMessage("user", userPrompt),
		},
		PromptCacheKey: cacheKey,
	})
	if err != nil {
		return "", err
	}
	return resp.Message.Content, nil
}

// Begin implements Executor.
func (m *ModelExecutor) Begin(req *Request, log *ReadLog) Session {
	return &modelSession{
		m:       m,
		req:     req,
		log:     log,
		tools:   ToolsWithOptions(m.Root, log, m.Knowledge, ToolOptions{MaxReadLines: m.MaxReadLines}),
		tracker: llm.NewPrefixTracker(),
	}
}

type modelSession struct {
	m       *ModelExecutor
	req     *Request
	log     *ReadLog
	tools   []llm.Tool
	msgs    []llm.Message
	epoch   int
	tracker *llm.PrefixTracker
}

func (s *modelSession) Draft(ctx context.Context) (string, error) {
	s.msgs = []llm.Message{
		llm.StaticMessage("system", SystemPromptWithCustom(s.req.CustomPrompt)),
		llm.ProjectContextMessage(ProjectContextPrompt(s.req)),
		llm.StaticMessage("user", TaskPrompt(s.req)),
	}
	o := s.m.Loop
	o.PromptCacheKey = s.req.PromptCacheKey
	o.InitialEpoch = s.epoch
	o.PrefixTracker = s.tracker
	return s.run(ctx, o)
}

func (s *modelSession) Repair(ctx context.Context, issues string) (string, error) {
	s.msgs = append(s.msgs, llm.RepairMessage(RepairPrompt(issues)))
	o := s.m.Loop
	o.MaxSteps = min(o.MaxSteps, 8)
	o.PromptCacheKey = s.req.PromptCacheKey
	o.InitialEpoch = s.epoch
	o.PrefixTracker = s.tracker
	return s.run(ctx, o)
}

func (s *modelSession) run(ctx context.Context, o llm.LoopOptions) (string, error) {
	s.log.setActiveReadStates(nil)
	res, err := s.m.Client.Run(ctx, s.msgs, s.tools, o)
	if res != nil {
		s.msgs = res.Messages
		s.epoch = res.Epoch
	}
	if err != nil {
		return "", err
	}
	s.log.setActiveReadStates(res.VisibleToolStates("read_file"))
	return res.Final, nil
}

// ---- External agent executor ----

// agyReadOnlySettings explicitly denies MCP, shell command, and file-write
// permissions in headless agy runs. In agy >= 1.6.3 stream-json mode, tools
// governed by "ask" abort the turn immediately when no interactive approver is
// attached, whereas explicit "deny" rules enforce read-only execution and
// return a recoverable tool error so the model falls back to built-in
// read-only file/search tools.
const agyReadOnlySettings = `{"permissions":{"deny":["mcp(*)","command(*)","write_file(*)"]}}`

// Presets are the built-in headless commands of supported agents. Each runs
// the agent in its read-only mode and, where the agent's own --help documents
// such a flag, disables discovery of project configuration that could execute
// repository code (hooks, plugins, MCP tools, rules and context files). Agents
// reuse the user's existing CLI authentication cleanly from the inherited
// environment: RepoWiki never reads or copies agent credentials, and always
// checks afterwards that the work tree did not change.
//
// Flags were verified against installed binaries on 2026-12-02 (codex-cli
// 0.172.0, omp/19.4.1, opencode 1.18.32) and 2026-12-23 (agy 1.6.3). claude
// and cursor are not installed here, so their presets carry minimal documented
// flags.
var Presets = map[string]userconfig.Agent{
	"codex": {
		Command:      []string{"codex", "exec", "--sandbox", "read-only", "--ephemeral", "--skip-git-repo-check", "--ignore-rules", "--color", "never", "--json", "-C", "{dir}", "-o", "{out}", "-"},
		OutputFormat: "codex-json",
	},
	"claude":   {Command: []string{"claude", "-p", "--permission-mode", "plan", "--output-format", "text"}},
	"opencode": {Command: []string{"opencode", "run", "--agent", "plan", "--pure", "--dir", "{dir}", "{prompt}"}},
	"omp": {
		// --tools re-enables the named tools even under --no-tools. Only
		// draft/repair get an allowlist. Use stdin at every prompt size.
		Command:      []string{"omp", "-p", "--mode", "json", "--no-session", "--no-tools", "--no-extensions", "--no-lsp", "--no-prewalk", "--no-rules", "--no-skills", "--no-context-files", "--cwd", "{dir}"},
		OutputFormat: "omp-json",
		OMPCacheMode: llm.CacheModeAuto,
	},
	"agy": {
		Command:          []string{"agy", "--mode", "plan", "--input-format", "stream-json", "--output-format", "stream-json", "--disable-slash-commands", "--settings", agyReadOnlySettings},
		OutputFormat:     "agy-json",
		ResumeAGYRepairs: true,
	},
	"cursor": {Command: []string{"cursor-agent", "-p", "--mode", "ask", "--output-format", "text", "--workspace", "{dir}", "{prompt}"}},
}

// AgentNames lists the preset names in a stable order.
var AgentNames = []string{"codex", "claude", "opencode", "omp", "agy", "cursor"}

// ResolveAgent returns the command for an agent: the user's legacy override,
// else the preset.
func ResolveAgent(cfg *userconfig.Config, name string) (userconfig.Agent, bool) {
	if cfg != nil {
		if prof, ok := cfg.Executors[name]; ok && prof.Type == userconfig.ExecutorAgent {
			return BuildAgentSpec(cfg, prof)
		}
		if a, ok := cfg.Agents[name]; ok {
			return a, true
		}
	}
	a, ok := Presets[name]
	return a, ok
}

// BuildAgentSpec resolves a type: agent ExecutorProfile into a concrete
// userconfig.Agent command. Call BuildAgentSpecE to receive explicit errors
// for unsupported --model, --reasoning-effort, or profile overrides.
func BuildAgentSpec(cfg *userconfig.Config, prof userconfig.ExecutorProfile) (userconfig.Agent, bool) {
	spec, err := BuildAgentSpecE(cfg, prof)
	if err != nil {
		return userconfig.Agent{}, false
	}
	return spec, true
}

// BuildAgentSpecE resolves a type: agent ExecutorProfile into a concrete
// userconfig.Agent command, applying optional model, reasoning_effort and
// profile overrides to supported presets without ever touching credentials.
// Unsupported parameters return an explicit error rather than being silently
// ignored.
func BuildAgentSpecE(cfg *userconfig.Config, prof userconfig.ExecutorProfile) (userconfig.Agent, error) {
	model := strings.TrimSpace(prof.Model)
	effort := strings.TrimSpace(prof.ReasoningEffort)
	cliProfile := strings.TrimSpace(prof.Profile)
	if strings.HasPrefix(model, "-") {
		return userconfig.Agent{}, fmt.Errorf("invalid model %q (must not start with '-')", model)
	}
	if strings.HasPrefix(effort, "-") {
		return userconfig.Agent{}, fmt.Errorf("invalid reasoning_effort %q (must not start with '-')", effort)
	}
	if strings.HasPrefix(cliProfile, "-") {
		return userconfig.Agent{}, fmt.Errorf("invalid cli profile %q (must not start with '-')", cliProfile)
	}
	if len(prof.Command) > 0 {
		if model != "" || effort != "" || cliProfile != "" {
			return userconfig.Agent{}, fmt.Errorf("custom agent command does not support --model, --reasoning-effort, or profile overrides (embed flags directly in command or use a built-in preset such as codex or omp)")
		}
		out := userconfig.Agent{
			Command:        append([]string(nil), prof.Command...),
			Env:            prof.Env,
			TimeoutSeconds: prof.TimeoutSeconds,
		}
		if p, ok := Presets[prof.Preset]; ok {
			out.OutputFormat = p.OutputFormat
		}
		return out, nil
	}
	base, ok := Presets[prof.Preset]
	if !ok {
		if cfg != nil {
			if legacy, lok := cfg.Agents[prof.Preset]; lok {
				if model != "" || effort != "" || cliProfile != "" {
					return userconfig.Agent{}, fmt.Errorf("legacy custom agent %q does not support --model, --reasoning-effort, or profile overrides", prof.Preset)
				}
				return legacy, nil
			}
		}
		return userconfig.Agent{}, fmt.Errorf("unknown agent preset %q", prof.Preset)
	}
	cmd := append([]string(nil), base.Command...)
	var extra []string
	switch prof.Preset {
	case "codex":
		if model != "" {
			extra = append(extra, "-m", model)
		}
		if effort != "" {
			extra = append(extra, "-c", fmt.Sprintf(`model_reasoning_effort=%q`, effort))
		}
		if cliProfile != "" {
			extra = append(extra, "-p", cliProfile)
		}
		// Insert before final "-" stdin sentinel.
		if len(extra) > 0 && len(cmd) > 0 && cmd[len(cmd)-1] == "-" {
			cmd = append(append(cmd[:len(cmd)-1:len(cmd)-1], extra...), "-")
		}
	case "omp":
		if model != "" {
			extra = append(extra, "--model", model)
		}
		if effort != "" {
			extra = append(extra, "--thinking", effort)
		}
		if cliProfile != "" {
			extra = append(extra, "--profile", cliProfile)
		}
		cmd = append(cmd, extra...)
		if mode := strings.ToLower(strings.TrimSpace(prof.Cache.Enabled)); mode != "" {
			base.OMPCacheMode = mode
		}
	case "claude":
		if effort != "" {
			return userconfig.Agent{}, fmt.Errorf("agent preset %q does not support --reasoning-effort", prof.Preset)
		}
		if cliProfile != "" {
			return userconfig.Agent{}, fmt.Errorf("agent preset %q does not support cli profile", prof.Preset)
		}
		if model != "" {
			cmd = append(cmd, "--model", model)
		}
	case "opencode":
		if effort != "" {
			return userconfig.Agent{}, fmt.Errorf("agent preset %q does not support --reasoning-effort", prof.Preset)
		}
		if cliProfile != "" {
			return userconfig.Agent{}, fmt.Errorf("agent preset %q does not support cli profile", prof.Preset)
		}
		if model != "" && len(cmd) > 0 && cmd[len(cmd)-1] == "{prompt}" {
			cmd = append(append(cmd[:len(cmd)-1:len(cmd)-1], "--model", model), "{prompt}")
		}
	case "agy":
		if cliProfile != "" {
			return userconfig.Agent{}, fmt.Errorf("agent preset %q does not support cli profile", prof.Preset)
		}
		if model != "" {
			extra = append(extra, "--model", model)
		}
		if effort != "" {
			extra = append(extra, "--effort", effort)
		}
		// Insert before trailing "-p", "{prompt}", or append when using stream-json stdin.
		if len(extra) > 0 {
			if len(cmd) >= 2 && cmd[len(cmd)-2] == "-p" && cmd[len(cmd)-1] == "{prompt}" {
				cmd = append(append(cmd[:len(cmd)-2:len(cmd)-2], extra...), "-p", "{prompt}")
			} else if len(cmd) > 0 && cmd[len(cmd)-1] == "{prompt}" {
				cmd = append(append(cmd[:len(cmd)-1:len(cmd)-1], extra...), "{prompt}")
			} else {
				cmd = append(cmd, extra...)
			}
		}
	default:
		// Presets without verified model/effort flags (e.g. cursor) must
		// fail loudly rather than silently ignoring user overrides.
		if model != "" {
			return userconfig.Agent{}, fmt.Errorf("agent preset %q does not support --model override", prof.Preset)
		}
		if effort != "" {
			return userconfig.Agent{}, fmt.Errorf("agent preset %q does not support --reasoning-effort override", prof.Preset)
		}
		if cliProfile != "" {
			return userconfig.Agent{}, fmt.Errorf("agent preset %q does not support cli profile", prof.Preset)
		}
	}
	timeout := prof.TimeoutSeconds
	if timeout == 0 {
		timeout = base.TimeoutSeconds
	}
	base.Command, base.Env, base.TimeoutSeconds = cmd, prof.Env, timeout
	base.ResumeAGYRepairs = base.ResumeAGYRepairs && !strings.EqualFold(strings.TrimSpace(prof.Cache.Enabled), llm.CacheModeOff)
	return base, nil
}

// AgentExecutor runs a separate headless process for each draft and repair.
type AgentExecutor struct {
	AgentName                string
	ProfileSource            string
	RequestedModel           string
	RequestedReasoningEffort string
	Spec                     userconfig.Agent
	Dir                      string
	PriceRoute               string
	Subscription             bool
	ContextTokens            int
	MaxReadLines             int
	MaxToolBytes             int
	// Fingerprint identifies the work tree, taken before and after the agent
	// runs (read-only enforcement). The run's own publications meanwhile
	// (writes) are not changes.
	Fingerprint func(ctx context.Context, writes *RunWrites) (string, error)
	// StripEnv lists additional environment variables removed from the
	// agent's process (the configured model API key variable). Every
	// RWIKI_LLM_* and REPOWIKI_LLM_* variable is always removed so a
	// prompt-injected agent cannot read the embedded endpoint's credentials.
	StripEnv      []string
	meter         *llm.Meter
	obsMu         sync.Mutex
	observedModel string
	observer      *observe.Bus
	launchSeq     atomic.Uint64
}

// NewAgentExecutor builds an agent executor. stripEnv names environment
// variables to remove from the agent process in addition to REPOWIKI_LLM_*.
func NewAgentExecutor(name string, spec userconfig.Agent, dir string, meter *llm.Meter, fp func(context.Context, *RunWrites) (string, error), stripEnv ...string) (*AgentExecutor, error) {
	if len(spec.Command) == 0 {
		return nil, fmt.Errorf("agent %q has no command", name)
	}
	if _, err := exec.LookPath(spec.Command[0]); err != nil {
		return nil, fmt.Errorf("agent %q: %s is not on PATH", name, spec.Command[0])
	}
	return &AgentExecutor{AgentName: name, Spec: spec, Dir: dir, Fingerprint: fp, StripEnv: stripEnv, meter: meter}, nil
}

// Name implements Executor.
func (a *AgentExecutor) Name() string { return "agent:" + a.AgentName }

// By implements Executor.
func (a *AgentExecutor) By() string { return "agent:" + a.AgentName }

// Meter implements Executor.
func (a *AgentExecutor) Meter() *llm.Meter { return a.meter }

// VerifiesReads implements Executor: the agent reads with its own tools, which
// RepoWiki cannot observe, so only the work-tree fingerprint applies.
func (a *AgentExecutor) VerifiesReads() bool { return false }

// Meta implements MetaProvider.
func (a *AgentExecutor) Meta() ExecutorMeta {
	a.obsMu.Lock()
	obs := a.observedModel
	a.obsMu.Unlock()
	return ExecutorMeta{
		ProfileSource:            a.ProfileSource,
		RequestedModel:           a.RequestedModel,
		RequestedReasoningEffort: a.RequestedReasoningEffort,
		ObservedModel:            obs,
	}
}

func (a *AgentExecutor) recordObservedModel(m string) {
	m = strings.TrimSpace(m)
	if m == "" {
		return
	}
	a.obsMu.Lock()
	a.observedModel = m
	a.obsMu.Unlock()
}

// SetObserver implements ObserverAware.
func (a *AgentExecutor) SetObserver(bus *observe.Bus) {
	a.obsMu.Lock()
	a.observer = bus
	a.obsMu.Unlock()
}

func (a *AgentExecutor) getObserver() *observe.Bus {
	a.obsMu.Lock()
	defer a.obsMu.Unlock()
	return a.observer
}

// Begin implements Executor.
func (a *AgentExecutor) Begin(req *Request, _ *ReadLog) Session {
	return &agentSession{a: a, req: req}
}

type agentSession struct {
	a     *AgentExecutor
	req   *Request
	draft string
	agy   agyConversation // never shared between tasks, even on the same worker
}

func (a *AgentExecutor) supportsSystemPromptFile() bool {
	if a.Spec.OutputFormat != "omp-json" || len(a.Spec.Command) == 0 {
		return false
	}
	if filepath.Base(a.Spec.Command[0]) != "omp" {
		return false
	}
	for _, arg := range a.Spec.Command {
		if arg == "--append-system-prompt" || strings.HasPrefix(arg, "--append-system-prompt=") ||
			arg == "--system-prompt" || strings.HasPrefix(arg, "--system-prompt=") {
			return false
		}
	}
	return true
}

// supportsPromptFile reports whether the agent CLI accepts an @<path> file
// argument in place of an inline {prompt} string (e.g. omp's positional
// MESSAGES syntax). Using a temp file avoids hitting command-line length
// limits on large repair prompts.
func (a *AgentExecutor) supportsPromptFile() bool {
	if len(a.Spec.Command) == 0 {
		return false
	}
	if filepath.Base(a.Spec.Command[0]) != "omp" {
		return false
	}
	for _, arg := range a.Spec.Command {
		if arg == "{prompt}" {
			return true
		}
	}
	return false
}

func hasCommandFlag(cmd []string, flags ...string) bool {
	for _, arg := range cmd {
		for _, fl := range flags {
			if arg == fl || strings.HasPrefix(arg, fl+"=") {
				return true
			}
		}
	}
	return false
}

func (a *AgentExecutor) sharesOMPPrefix() bool {
	return a.Spec.OMPCacheMode != "" && a.Spec.OMPCacheMode != llm.CacheModeOff
}

// Bare reads are for navigation. An explicit line selector still returns
// source text, not a summary, for checking citations.
func (a *AgentExecutor) buildOmpOverlayYAML() string {
	target, _ := agentReadLimits(a.MaxReadLines)
	var b strings.Builder
	b.WriteString("readLineNumbers: true\n")
	b.WriteString("read:\n")
	fmt.Fprintf(&b, "  defaultLimit: %d\n", target)
	b.WriteString("  summarize:\n")
	b.WriteString("    enabled: true\n")
	fmt.Fprintf(&b, "    minTotalLines: %d\n", target+1)
	b.WriteString("    unfoldUntil: 0\n")
	b.WriteString("compaction:\n")
	b.WriteString("  enabled: true\n")
	b.WriteString("  supersedeReads: true\n")
	b.WriteString("  dropUseless: true\n")
	if a.ContextTokens > 0 {
		threshold := max(8192, a.ContextTokens*80/100)
		keepRecent := min(max(4096, a.ContextTokens*50/100), 60000)
		retained := min(max(8192, a.ContextTokens*60/100), 64000)
		fmt.Fprintf(&b, "  thresholdTokens: %d\n", threshold)
		fmt.Fprintf(&b, "  keepRecentTokens: %d\n", keepRecent)
		fmt.Fprintf(&b, "  v2RetainedMessageBudget: %d\n", retained)
	}
	return b.String()
}

func (s *agentSession) Draft(ctx context.Context) (string, error) {
	s.agy = agyConversation{}
	return s.run(ctx, "")
}

func (s *agentSession) Repair(ctx context.Context, issues string) (string, error) {
	return s.run(ctx, RepairPrompt(issues))
}

func (s *agentSession) run(ctx context.Context, repair string) (string, error) {
	opts := agentInvokeOpts{writes: s.req.Writes}
	if s.a.Spec.ResumeAGYRepairs {
		opts.agy = &s.agy
	}
	if s.agy.id != "" {
		// The rejected reply and its reads are already in this conversation.
		opts.prompt = repair
	} else {
		if s.a.supportsSystemPromptFile() {
			guidance := ""
			if s.a.Spec.OMPCacheMode != "" {
				guidance = ompReadGuidance
				opts.cacheKey = s.req.PromptCacheKey
			}
			opts.systemPrefix, opts.prompt = agentStaticPrefix(s.req, guidance), TaskPrompt(s.req)
		} else {
			opts.prompt = AgentPrompt(s.req)
		}
		if repair != "" {
			opts.prompt += "\n\nYour previous reply was:\n" + s.draft + "\n\n" + repair
		}
	}
	out, err := s.a.invokeWithOptions(ctx, opts)
	s.draft = out
	return out, err
}

const maxAgentOutput = 8 << 20

// maxArgvPrompt bounds a prompt passed as one command-line argument. Linux
// refuses a single argument over 128 KiB (MAX_ARG_STRLEN) with E2BIG, which
// makes the agent fail without a useful message; 32 KiB stays well clear and
// matches the size a headless agent can take without a temp file.
const maxArgvPrompt = 32 << 10

// agentFailure contains only program-authored text and numeric details.
type agentFailure struct{ code, message string }

func (e *agentFailure) Error() string { return e.message }
func (e *agentFailure) Unwrap() error { return ErrExecutor }

func (a *AgentExecutor) invoke(ctx context.Context, prompt string, writes *RunWrites) (string, error) {
	return a.invokeWithOptions(ctx, agentInvokeOpts{prompt: prompt, writes: writes})
}

// CompleteText implements TextCompleter for fast single-turn structured JSON
// planning calls (disabling tools/LSP/MCP when supported by the CLI).
func (a *AgentExecutor) CompleteText(ctx context.Context, systemPrompt, userPrompt, cacheKey string) (string, error) {
	if a.supportsSystemPromptFile() {
		return a.invokeWithOptions(ctx, agentInvokeOpts{
			systemPrefix: systemPrompt,
			prompt:       userPrompt,
			cacheKey:     cacheKey,
			noTools:      true,
		})
	}
	combined := userPrompt
	if strings.TrimSpace(systemPrompt) != "" {
		combined = systemPrompt + "\n\n" + userPrompt
	}
	return a.invokeWithOptions(ctx, agentInvokeOpts{
		prompt:  combined,
		noTools: true,
	})
}

type agentInvokeOpts struct {
	systemPrefix string
	prompt       string
	cacheKey     string
	writes       *RunWrites
	noTools      bool
	agy          *agyConversation
}

func (a *AgentExecutor) invokeWithOptions(ctx context.Context, opts agentInvokeOpts) (string, error) {
	systemPrefix := opts.systemPrefix
	prompt := opts.prompt
	writes := opts.writes
	usesPrompt := false
	for _, arg := range a.Spec.Command {
		if strings.Contains(arg, "{prompt}") {
			usesPrompt = true
		}
	}
	usePromptFile := usesPrompt && len(prompt) > maxArgvPrompt && a.supportsPromptFile()
	if usesPrompt && len(prompt) > maxArgvPrompt && !usePromptFile {
		return "", &agentFailure{"agent_prompt_limit", fmt.Sprintf("task prompt is %d bytes, over the %d-byte command-line limit; omit {prompt} and use standard input", len(prompt), maxArgvPrompt)}
	}
	// A fingerprint failure is not skipped: an unverifiable tree must fail the
	// task instead of looking unchanged. Take it before the request is counted
	// so a failure here does not show up as a model request.
	before := ""
	if a.Fingerprint != nil && !opts.noTools {
		var err error
		if before, err = a.Fingerprint(ctx, writes); err != nil {
			return "", &agentFailure{"agent_fingerprint_before", "cannot verify the work tree before the run"}
		}
	}
	tmp, err := os.MkdirTemp("", "rwiki-agent-")
	if err != nil {
		return "", &agentFailure{"agent_temp_dir", "cannot create the agent output directory"}
	}
	defer os.RemoveAll(tmp)
	outFile := filepath.Join(tmp, "reply.md")
	promptArg := prompt
	if usePromptFile {
		promptFile := filepath.Join(tmp, "prompt.md")
		if err := os.WriteFile(promptFile, []byte(prompt), 0600); err != nil {
			return "", &agentFailure{"agent_temp_dir", "cannot write the agent prompt file"}
		}
		promptArg = "@" + promptFile
	}
	prefixFile := ""
	if systemPrefix != "" && a.supportsSystemPromptFile() {
		prefixFile = filepath.Join(tmp, "system-prefix.md")
		if err := os.WriteFile(prefixFile, []byte(systemPrefix), 0600); err != nil {
			return "", &agentFailure{"agent_temp_dir", "cannot write the agent system prefix file"}
		}
	}
	extraFlags := []string{}
	if opts.agy != nil && opts.agy.id != "" {
		// Never use --continue: the latest conversation can belong to another worker.
		extraFlags = append(extraFlags, "--conversation", opts.agy.id)
	}
	if a.supportsSystemPromptFile() {
		appendFlagIfMissing := func(flag string) {
			if !hasCommandFlag(a.Spec.Command, flag) {
				extraFlags = append(extraFlags, flag)
			}
		}
		for _, fl := range []string{"--no-extensions", "--no-skills", "--no-rules", "--no-context-files", "--no-lsp", "--no-prewalk"} {
			appendFlagIfMissing(fl)
		}
		if a.sharesOMPPrefix() && opts.cacheKey != "" {
			// The preset command includes the model, effort and CLI profile,
			// never the task, random temp paths, or a provider session ID.
			key := sha256.Sum256([]byte(opts.cacheKey + "\x00" + strings.Join(a.Spec.Command, "\x00")))
			extraFlags = append(extraFlags, "--prompt-cache-key", fmt.Sprintf("rwiki-%x", key[:24]))
		}
		if opts.noTools {
			appendFlagIfMissing("--no-tools")
			if !hasCommandFlag(a.Spec.Command, "--thinking") {
				extraFlags = append(extraFlags, "--thinking=off")
			}
		} else {
			if a.Spec.OMPCacheMode != "" || !hasCommandFlag(a.Spec.Command, "--tools", "--no-tools") {
				appendFlagIfMissing("--no-tools")
				extraFlags = append(extraFlags, "--tools", "read,grep,glob")
			}
			overlayFile := filepath.Join(tmp, "omp-overlay.yml")
			if err := os.WriteFile(overlayFile, []byte(a.buildOmpOverlayYAML()), 0600); err != nil {
				return "", &agentFailure{"agent_temp_dir", "cannot write the agent read settings"}
			}
			extraFlags = append(extraFlags, "--config", overlayFile)
		}
	}
	if prefixFile != "" {
		extraFlags = append(extraFlags, "--append-system-prompt", prefixFile)
	}
	usesOut := false
	injectedExtras := false
	args := make([]string, 0, len(a.Spec.Command)+len(extraFlags))
	for _, arg := range a.Spec.Command {
		if strings.Contains(arg, "{out}") {
			usesOut = true
		}
		if len(extraFlags) > 0 && !injectedExtras && arg == "{prompt}" {
			args = append(args, extraFlags...)
			injectedExtras = true
		}
		arg = strings.ReplaceAll(arg, "{dir}", a.Dir)
		arg = strings.ReplaceAll(arg, "{out}", outFile)
		arg = strings.ReplaceAll(arg, "{prompt}", promptArg)
		args = append(args, arg)
	}
	if len(extraFlags) > 0 && !injectedExtras {
		args = append(args, extraFlags...)
	}
	var (
		timeout time.Duration
		cctx    context.Context
		cancel  context.CancelFunc
	)
	if a.Spec.TimeoutSeconds > 0 {
		timeout = time.Duration(a.Spec.TimeoutSeconds) * time.Second
		cctx, cancel = context.WithTimeout(ctx, timeout)
	} else {
		// Default (0 / unset): no per-task timeout so long agent runs are never
		// killed mid-flight; callers can always pause/cancel via ctx.
		cctx, cancel = context.WithCancel(ctx)
	}
	defer cancel()
	cmd := exec.CommandContext(cctx, args[0], args[1:]...)
	cmd.Dir = a.Dir
	cmd.Env = a.environment()
	if !usesPrompt {
		if a.Spec.OutputFormat == "agy-json" {
			stdinJSON, err := encodeAGYStreamInput(prompt)
			if err != nil {
				return "", &agentFailure{"agent_prompt_encode", "cannot encode agent stream-json input"}
			}
			cmd.Stdin = bytes.NewReader(stdinJSON)
		} else {
			cmd.Stdin = strings.NewReader(prompt)
		}
	}
	stdout := &capped{}
	cmd.Stderr = io.Discard
	setProcessGroup(cmd)
	cmd.WaitDelay = 10 * time.Second
	// Agents cannot have tokens pre-reserved before running; each invocation
	// counts as one request against the run budget, and any structured CLI
	// usage emitted on stdout is recorded post-hoc (observed) afterwards.
	scope := llm.RequestScopeFrom(ctx)
	scope.AgentInvocation = true
	scope.RequestID = fmt.Sprintf("agent-%d", a.launchSeq.Add(1))
	bus := a.getObserver()
	if err := a.meter.Dispatch(&scope, 0, 0); err != nil {
		if bus != nil && errors.Is(err, llm.ErrBudget) {
			bud := a.meter.BudgetSnapshot()
			bus.Emit(observe.Event{
				Type:            observe.EventBudgetExhausted,
				TaskID:          scope.TaskID,
				WorkerID:        scope.WorkerID,
				SessionID:       scope.SessionID,
				RequestedModel:  a.RequestedModel,
				ReasoningEffort: a.RequestedReasoningEffort,
				Status:          "exhausted",
				ErrorCode:       "budget_exhausted",
				Message:         llm.ErrBudget.Error(),
				Budget:          &bud,
			})
		}
		return "", err
	}

	start := time.Now()
	if bus != nil {
		bud := a.meter.BudgetSnapshot()
		bus.Emit(observe.Event{
			Type:            observe.EventAgentStarted,
			TaskID:          scope.TaskID,
			WorkerID:        scope.WorkerID,
			SessionID:       scope.SessionID,
			InvocationID:    scope.RequestID,
			RequestedModel:  a.RequestedModel,
			ReasoningEffort: a.RequestedReasoningEffort,
			Status:          "running",
			Meta:            map[string]any{"output_format": a.Spec.OutputFormat},
			Budget:          &bud,
		})
	}
	parser := newAgentStreamParser(a.Spec.OutputFormat, scope, agentStreamCallbacks{
		OnEvent: func(ev observe.Event) {
			// Don't wait for the entire entry or for an observer to flush.
			if ev.Type == observe.EventAgentTurnCompleted && a.sharesOMPPrefix() {
				llm.SignalAttemptSettled(ctx)
			}
			if bus != nil {
				if ev.RequestedModel == "" {
					ev.RequestedModel = a.RequestedModel
				}
				if ev.ReasoningEffort == "" {
					ev.ReasoningEffort = a.RequestedReasoningEffort
				}
				bus.Emit(ev)
			}
		},
	})
	parser.agyPrior = opts.agy
	structured := a.Spec.OutputFormat == "codex-json" || a.Spec.OutputFormat == "omp-json" || a.Spec.OutputFormat == "agy-json"
	if structured {
		cmd.Stdout = parser
	} else {
		cmd.Stdout = stdout
	}
	runErr := cmd.Start()
	started := runErr == nil
	if started {
		runErr = cmd.Wait()
	}
	if structured && started {
		if errors.Is(runErr, exec.ErrWaitDelay) {
			parser.streamProblem("agent_stdout_timeout")
		}
		parser.finishStream()
	}
	durMs := time.Since(start).Milliseconds()
	parsed := parser.Result()
	if runErr != nil && structured {
		parsed.UsagePartial = true
	}
	scope.NativeSessionID = observe.SessionLabel(parsed.SessionID)
	scope.ObservedModel = observe.SafeLabel(parsed.ObservedModel)
	scope.NativeUsageKnown = parsed.UsageKnown
	scope.NativeUsagePartial = parsed.UsagePartial
	a.meter.AddObservedTurnsWithScope(scope, parsed.ObservedModelRequests)
	a.meter.AddToolCallsWithScope(scope, parsed.ObservedToolCalls)
	a.recordObservedModel(scope.ObservedModel)
	settle := func(code string) {
		kind, status := observe.EventAgentCompleted, "completed"
		if code == "" {
			a.meter.EndWithScope(scope, parsed.Usage, 0, 0)
		} else {
			a.meter.FailAgentWithUsage(scope, parsed.Usage)
			kind, status = observe.EventAgentFailed, "failed"
		}
		if bus != nil {
			bud := a.meter.BudgetSnapshot()
			bus.Emit(snapshotAgentEvent(parsed, observe.Event{
				Type: kind, TaskID: scope.TaskID, WorkerID: scope.WorkerID, SessionID: scope.SessionID, InvocationID: scope.RequestID,
				RequestedModel: a.RequestedModel, ObservedModel: scope.ObservedModel, ReasoningEffort: a.RequestedReasoningEffort,
				Status: status, DurationMs: durMs, ErrorCode: code, Budget: &bud,
			}))
		}
	}
	fail := func(code, message string) (string, error) { settle(code); return "", &agentFailure{code, message} }
	if !started {
		return fail("agent_start", "cannot start the agent process")
	}

	if a.Fingerprint != nil && !opts.noTools {
		// Verify the work tree even after timeout or cancellation using a fresh
		// short-lived context so a cancelled parent context does not hide a
		// dirty work tree or swallow context.Canceled.
		fpCtx, fpCancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
		after, err := a.Fingerprint(fpCtx, writes)
		fpCancel()
		if err != nil {
			return fail("agent_fingerprint_after", "cannot verify the work tree after the run")
		}
		if after != before {
			return fail("agent_tree_modified", "agent modified the work tree during a read-only task; review changes with git status")
		}
	}
	if timeout > 0 && cctx.Err() == context.DeadlineExceeded {
		return fail("agent_timeout", fmt.Sprintf("agent timed out after %s", timeout))
	}
	if ctx.Err() != nil {
		settle("agent_canceled")
		return "", ctx.Err()
	}
	if parsed.StreamError == "agent_conversation_mismatch" {
		return fail(parsed.StreamError, "agent returned a different repair conversation")
	}
	if parsed.StreamError != "" {
		return fail(parsed.StreamError, "agent output stream was incomplete or exceeded its limit")
	}
	resuming := opts.agy != nil && opts.agy.id != ""
	if resuming && parsed.ResultError != "" {
		parsed.ResultError = strings.ReplaceAll(parsed.ResultError, opts.agy.id, observe.SessionLabel(opts.agy.id))
	}
	if runErr != nil {
		var exit *exec.ExitError
		if errors.As(runErr, &exit) && exit.ExitCode() >= 0 {
			if parsed.ResultError != "" {
				return fail("agent_exit", fmt.Sprintf("agent process exited with status %d: %s", exit.ExitCode(), parsed.ResultError))
			}
			return fail("agent_exit", fmt.Sprintf("agent process exited with status %d", exit.ExitCode()))
		}
		return fail("agent_exit", "agent process failed")
	}
	if parsed.ResultError != "" && (strings.TrimSpace(parsed.Text) == "" || resuming) {
		return fail("agent_session_failed", parsed.ResultError)
	}
	if opts.agy != nil {
		if resuming && !parser.agyCompleted {
			return fail("agent_conversation_mismatch", "agent did not confirm the requested repair conversation")
		}
		parser.saveAGYConversation(parsed)
	}
	if stdout.truncated {
		return fail("agent_stdout_limit", "agent stdout exceeded its size limit")
	}
	answer := parsed.Text
	if !structured {
		answer = stdout.String()
	}
	if usesOut {
		root, exists, err := fsx.OpenRealDir(tmp)
		if err != nil || !exists {
			return fail("agent_output_file", "cannot verify the agent output directory")
		}
		data, err := fsx.ReadRegularInRoot(root, filepath.Base(outFile), maxAgentOutput)
		root.Close()
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return fail("agent_output_file", "agent output file is unsafe, unreadable, or over its size limit")
		}
		if len(data) != 0 && len(bytes.TrimSpace(data)) != 0 {
			answer = string(data)
		}
	}
	settle("")
	return answer, nil
}

func encodeAGYStreamInput(prompt string) ([]byte, error) {
	payload := struct {
		Event   string `json:"event"`
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}{
		Event: "user",
	}
	payload.Message.Content = prompt
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

func firstNonEmptyStr(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

// environment is the agent's environment: the user's own variables (reusing
// the agent CLI's own authentication without ever reading or copying its
// credentials) minus RepoWiki's Direct API credentials, plus any env entries
// the user explicitly configured on the profile.
func (a *AgentExecutor) environment() []string {
	strip := make(map[string]bool, len(a.StripEnv))
	for _, k := range a.StripEnv {
		if k != "" {
			strip[k] = true
		}
	}
	// Isolate headless RepoWiki agent invocations from external memory plugins
	// (such as OpenViking) that would inject dynamic context, bust prompt caches,
	// or commit ephemeral wiki-generation turns; explicit Spec.Env overrides win.
	defaultIsolate := [][2]string{
		{"RWIKI_AGENT", "1"},
		{"OPENVIKING_MEMORY_ENABLED", "false"},
		{"OPENVIKING_BYPASS_SESSION", "1"},
	}
	managed := make(map[string]bool, len(defaultIsolate)+len(a.Spec.Env))
	for _, kv := range defaultIsolate {
		managed[kv[0]] = true
	}
	for k := range a.Spec.Env {
		managed[k] = true
	}
	env := make([]string, 0, 64)
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "RWIKI_LLM_") || strings.HasPrefix(name, "REPOWIKI_LLM_") || strip[name] || managed[name] {
			continue
		}
		env = append(env, kv)
	}
	for _, kv := range defaultIsolate {
		if _, overridden := a.Spec.Env[kv[0]]; !overridden {
			env = append(env, kv[0]+"="+kv[1])
		}
	}
	for k, v := range a.Spec.Env {
		env = append(env, k+"="+v)
	}
	return env
}

// capped keeps at most max bytes from the start of the stream.
type capped struct {
	buf       []byte
	truncated bool
}

func (c *capped) Write(p []byte) (int, error) {
	keep := min(len(p), maxAgentOutput-len(c.buf))
	c.buf = append(c.buf, p[:keep]...)
	c.truncated = c.truncated || keep < len(p)
	return len(p), nil
}

func (c *capped) String() string { return string(c.buf) }
