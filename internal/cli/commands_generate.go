package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/edynasty/RepoWiki/internal/atomicfs"
	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/generate"
	"github.com/edynasty/RepoWiki/internal/hooks"
	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/merge"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/plan"
	wikisync "github.com/edynasty/RepoWiki/internal/sync"
	"github.com/edynasty/RepoWiki/internal/userconfig"
)

// Default run budgets when the user configuration sets none.
const (
	defaultMaxRequests = 300
	defaultMaxTokens   = 3_000_000
)

// runFlags is parsed input. The zero value inherits all settings, including
// for internal callers that do not parse command-line flags.
type runFlags struct {
	executor, model, reasoningEffort string
	maxRequests, maxTokens           int
	only                             []string
	maxTasks, concurrency            int
	outputMode, strategy             string
	dryRun, overviewFirst            bool
	progressiveCatalog               bool
	catalogDepth                     int
	replanCatalog                    bool
	evolveCatalog                    bool
	noEvolveCatalog                  bool
	contextTokens                    int
	maxReadLines                     int
	maxToolBytes                     int
	prompt                           string
	promptFile                       string
}

const maxCustomPromptBytes = 16 << 10

func addRunFlags(f *flags) func() runFlags {
	executor := f.String("executor", "", "named executor profile from config, 'codex' (recommended default), agent:<name> (native CLI defaults), or legacy 'model'; default from user configuration")
	model := f.String("model", "", "override model id for this run (highest precedence; errors if the selected executor does not support model overrides)")
	effort := f.String("reasoning-effort", "", "override reasoning effort / thinking level for this run (e.g. low, medium, high; errors if unsupported by the selected executor)")
	requests := f.Int("max-requests", 0, "stop after this many model requests or agent invocations (-1 = unlimited)")
	tokens := f.Int("max-tokens", 0, "token cap per run (-1 = unlimited; pre-reserved for Direct API, checked between tasks for observed CLIs, unmeasured for plain CLIs)")
	only := f.List("only", "run only these task ids (comma-separated)")
	tasks := f.Int("max-tasks", 0, "run at most this many tasks")
	concurrency := f.Int("concurrency", 0, "tasks run in parallel (default 2)")
	outMode := f.String("output", "auto", "live output mode: auto (TTY dashboard, plain in pipes), plain, json, or jsonl")
	strategy := f.String("strategy", "", "parallel scheduling strategy: prefix-affinity (default), module-group, or independent")
	dryRun := f.Bool("dry-run", "show the tasks that would run; call no model or agent")
	overviewFirst := f.Bool("overview-first", "generate the project overview in the first wave so readers can inspect it immediately")
	progressiveCatalog := f.Bool("progressive-catalog", "plan a progressive multi-level Wiki catalog (L1 -> L2 -> L3 -> L4) before generating pages")
	catalogDepth := f.Int("catalog-depth", 3, "maximum expansion depth for --progressive-catalog (default 3 => up to 4 levels)")
	replanCatalog := f.Bool("replan-catalog", "discard saved progressive catalog and re-plan from scratch")
	evolveCatalog := f.Bool("evolve-catalog", "incrementally evolve saved progressive catalog for added/removed modules without wiping existing entries")
	noEvolveCatalog := f.Bool("no-evolve-catalog", "keep saved progressive catalog frozen during update --create")
	contextTokens := f.Int("context-tokens", 0, "context window budget in tokens (0 = profile/default 64000; controls Direct API epoch reset & omp compaction threshold)")
	maxReadLines := f.Int("max-read-lines", 0, "cap lines returned per file read call to limit new input and keep prompt cache hit rate high (0 = profile/default)")
	maxToolBytes := f.Int("max-tool-bytes", 0, "cap bytes returned per tool call (0 = profile/default; per-turn batch capped at 2x)")
	prompt := f.String("prompt", "", "additional operator instructions for catalog planning and entry generation")
	promptFile := f.String("prompt-file", "", "path to a UTF-8 file containing additional operator instructions for catalog planning and entry generation")
	return func() runFlags {
		return runFlags{executor: *executor, model: *model, reasoningEffort: *effort, maxRequests: *requests, maxTokens: *tokens,
			only: *only, maxTasks: *tasks, concurrency: *concurrency, outputMode: *outMode, strategy: *strategy, dryRun: *dryRun,
			overviewFirst: *overviewFirst, progressiveCatalog: *progressiveCatalog, catalogDepth: *catalogDepth, replanCatalog: *replanCatalog,
			evolveCatalog: *evolveCatalog, noEvolveCatalog: *noEvolveCatalog,
			contextTokens: *contextTokens, maxReadLines: *maxReadLines, maxToolBytes: *maxToolBytes,
			prompt: *prompt, promptFile: *promptFile}
	}
}

func cmdGenerate(ctx context.Context, env *Env, args []string) error {
	f := newFlags("generate", 0, 0)
	runValues := addRunFlags(f)
	return parseRun(ctx, env, "generate", f, args, runValues, nil)
}

func cmdUpdate(ctx context.Context, env *Env, args []string) error {
	f := newFlags("update", 0, 0)
	runValues := addRunFlags(f)
	create := f.Bool("create", "also write entries that are planned but missing (new modules)")
	return parseRun(ctx, env, "update", f, args, runValues, func() map[string]bool {
		rf := runValues()
		actions := map[string]bool{plan.ActionRefresh: true, plan.ActionExtend: true}
		if *create || rf.evolveCatalog {
			actions[plan.ActionCreate] = true
		}
		return actions
	})
}

func parseRun(ctx context.Context, env *Env, op string, f *flags, args []string, values func() runFlags, actions func() map[string]bool) error {
	_, parseErr := f.Parse(args)
	rf := values()
	mode, err := selectOutput(env, f.outputMode(args, rf.outputMode, parseErr))
	if err != nil {
		return err
	}
	if parseErr != nil {
		return parseErr
	}
	rf.outputMode = mode
	var selected map[string]bool
	if actions != nil {
		selected = actions()
	}
	return runTasks(ctx, env, op, selected, rf)
}

func runTasks(ctx context.Context, env *Env, op string, actions map[string]bool, rf runFlags) error {
	eng, err := openEngine(ctx, env)
	if err != nil {
		return err
	}
	defer eng.Close()
	if err := eng.P.Require(); err != nil {
		return err
	}
	cfg, cfgPath, err := loadUserConfig()
	if err != nil {
		return err
	}
	outMode := rf.outputMode
	strategy := strings.ToLower(strings.TrimSpace(rf.strategy))
	switch strategy {
	case "", generate.SchedulePrefixAffinity, generate.ScheduleModuleGroup, generate.ScheduleIndependent:
	default:
		return usagef("--strategy: unsupported strategy %q (want prefix-affinity, module-group, or independent)", rf.strategy)
	}
	customPrompt, err := resolveCustomPrompt(rf.prompt, rf.promptFile)
	if err != nil {
		return err
	}
	var forceIDs []string
	if op == "update" && len(rf.only) == 0 {
		forceIDs = merge.ForceRegenerateIDs(eng.P.StateDir())
	}
	o := generate.Options{
		Operation: op, Actions: actions, Only: rf.only, MaxTasks: rf.maxTasks,
		Concurrency: rf.concurrency, Strategy: strategy, DryRun: rf.dryRun,
		OverviewFirst: rf.overviewFirst, ProgressiveCatalog: rf.progressiveCatalog || rf.evolveCatalog || rf.replanCatalog,
		CatalogMaxDepth: rf.catalogDepth, ReplanCatalog: rf.replanCatalog,
		EvolveCatalog: rf.evolveCatalog, NoEvolveCatalog: rf.noEvolveCatalog,
		ForceIDs:      forceIDs,
		ContextTokens: rf.contextTokens, MaxReadLines: rf.maxReadLines, MaxToolBytes: rf.maxToolBytes,
		CustomPrompt:   customPrompt,
		PriceOverrides: cfg.Pricing,
	}
	if o.Concurrency == 0 {
		o.Concurrency = cfg.Concurrency
	}
	if o.Concurrency <= 0 {
		o.Concurrency = 2
	}
	var bus *observe.Bus
	var mon *observe.Monitor
	if !o.DryRun {
		exec, err := buildExecutor(eng, cfg, cfgPath, rf)
		if err != nil {
			// A run with nothing to do needs no executor: a plain `update`
			// in a project that is already current must not fail with
			// no_executor (the README Quick Start path). An operator who named
			// an executor or passed --model/--reasoning-effort still gets its error.
			var ee *engine.Error
			if errors.As(err, &ee) && ee.Code == engine.CodeNoExecutor &&
				rf.executor == "" && rf.model == "" && rf.reasoningEffort == "" &&
				cfg.EffectiveDefault() == "" {
				pre := o
				pre.DryRun = true
				if rep, perr := generate.Run(ctx, eng, pre); perr == nil && len(rep.Tasks) == 0 {
					rep.DryRun = false
					return renderRunOutput(env, rep)
				}
			}
			return err
		}
		o.Executor = exec
		switch e := exec.(type) {
		case *generate.ModelExecutor:
			o.PriceRoute = e.Client.PriceRoute()
			if o.ContextTokens <= 0 {
				o.ContextTokens = e.Loop.ContextTokens
			}
			if o.MaxReadLines <= 0 {
				o.MaxReadLines = e.MaxReadLines
			}
			if o.MaxToolBytes <= 0 {
				o.MaxToolBytes = e.Loop.MaxToolOutput
			}
		case *generate.AgentExecutor:
			o.PriceRoute = e.PriceRoute
			o.Subscription = e.Subscription
			if o.ContextTokens <= 0 {
				o.ContextTokens = e.ContextTokens
			}
			if o.MaxReadLines <= 0 {
				o.MaxReadLines = e.MaxReadLines
			}
			if o.MaxToolBytes <= 0 {
				o.MaxToolBytes = e.MaxToolBytes
			}
		}
		bus = observe.NewBus(observe.BusDefaults{Executor: observe.SafeExecutorLabel(exec.Name())})
		monWriter := env.Stderr
		if outMode == observe.OutputJSONL {
			monWriter = env.Stdout
		}
		mon = observe.NewMonitor(observe.MonitorOptions{
			Mode:           outMode,
			Writer:         monWriter,
			MaxConcurrency: o.Concurrency,
			Budget:         exec.Meter().BudgetSnapshot(),
			Cost: func() observe.CostSummary {
				return generate.EstimateRunCost(exec.Meter().Stats(), exec.Meter().Breakdown().Requests, o.PriceRoute, o.Subscription, o.PriceOverrides)
			},
		})
		bus.Subscribe(mon)
		o.Observer = bus
	} else if rf.executor != "" || rf.model != "" || rf.reasoningEffort != "" {
		// Validate explicit executor/model/reasoning-effort overrides even on
		// --dry-run (without requiring the agent binary on PATH) so operators
		// catch unsupported parameters before spending quota.
		if _, err := resolveProfileWithOverrides(cfg, cfgPath, rf); err != nil {
			return err
		}
	}
	seq := hooks.Journal{Dir: eng.P.StateDir()}.LastSeq()
	rep, err := generate.Run(ctx, eng, o)
	var outputErr error
	if bus != nil {
		if bus.Close() {
			outputErr = mon.Close()
		} else {
			outputErr = errors.New("live output did not drain")
		}
	}
	if errors.Is(err, generate.ErrRunActive) {
		active := observe.NewWorktreeStore(eng.P.Home, filepath.Base(eng.P.StateDir())).ActiveDescription()
		return &engine.Error{Code: engine.CodeBusy, Msg: err.Error() + ": " + active, Hint: "wait for it to finish; an interrupted run is resumed by running the command again"}
	}
	if err != nil {
		return err
	}
	if !rep.DryRun && (rep.Published > 0 || rep.Unchanged > 0) {
		var doneIDs []string
		for _, tr := range rep.Tasks {
			if tr.Status == generate.StatusPublished || tr.Status == generate.StatusUnchanged {
				doneIDs = append(doneIDs, tr.ID)
			}
		}
		if len(doneIDs) > 0 {
			_ = merge.RemoveForceRegenerate(eng.P.StateDir(), doneIDs)
		}
		if rep.Published > 0 {
			_, _ = wikisync.RefreshManifest(ctx, eng)
		}
	}
	markRunComplete(ctx, eng, op, seq, rep, rf)
	if outputErr != nil {
		fmt.Fprintln(env.Stderr, "rwiki: live output incomplete:", outputErr)
		return exitError{ExitFailure}
	}
	if err := renderRunOutput(env, rep); err != nil {
		return err
	}
	switch {
	case rep.DryRun:
		return nil
	case rep.Stopped == "budget exhausted":
		return exitError{ExitExecutor}
	case rep.Stopped == "interrupted":
		return exitError{ExitFailure}
	case rep.Failed > 0 || rep.Rejected > 0:
		return exitError{ExitExecutor}
	}
	return nil
}

func renderRunOutput(env *Env, rep *generate.Report) error {
	switch {
	case env.JSONL:
		ev := observe.Event{SchemaVersion: observe.SchemaVersion, Sequence: rep.TerminalSequence + 1, Timestamp: rep.Started, RunID: rep.Run, Executor: rep.Executor}
		if rep.TerminalSequence == 0 {
			ev.Type, ev.Status = observe.EventRunCompleted, "noop"
			ev.Meta = map[string]any{"planned": rep.Planned}
			if rep.DryRun {
				ev.Status = "dry_run"
				ev.Plan = make([]observe.PlannedTask, 0, len(rep.Tasks))
				for _, t := range rep.Tasks {
					ev.Plan = append(ev.Plan, observe.PlannedTask{ID: t.ID, Action: t.Action})
				}
			}
		} else {
			ev.Type, ev.Status, ev.Evidence, ev.Timestamp = observe.EventRunEvidence, "complete", rep.Evidence, time.Now().UTC()
			if rep.Evidence.Events != "complete" || rep.Evidence.RecordsError != "" {
				ev.Status = "incomplete"
			}
		}
		if code := writeOutput(env, ev); code != ExitOK {
			return exitError{code}
		}
	case env.JSON:
		if code := writeOutput(env, rep); code != ExitOK {
			return exitError{code}
		}
	default:
		w := &outputWriter{Writer: env.Stdout}
		renderRun(w, rep)
		return observerOutputError(env, w.err)
	}
	return nil
}

func budgetFrom(cfg *userconfig.Config, execType string, execBudget userconfig.Budget, rf runFlags) llm.Budget {
	defTokens := defaultMaxTokens
	if execType == userconfig.ExecutorAgent {
		// External coding agents report cumulative multi-turn input tokens
		// (often mostly cached prompt reads). Do not impose the 3M Direct-API
		// token cap unless the user explicitly configures max_tokens;
		// max_requests (default 300 invocations) still bounds runaway runs.
		defTokens = 0
	}
	b := userconfig.ResolveBudget(
		userconfig.Budget{MaxRequests: rf.maxRequests, MaxTokens: rf.maxTokens},
		execBudget,
		cfg.Budget,
		userconfig.Budget{MaxRequests: defaultMaxRequests, MaxTokens: defTokens},
	)
	return llm.Budget{MaxRequests: b.MaxRequests, MaxTokens: b.MaxTokens}
}

// resolveProfileWithOverrides applies the frozen configuration precedence:
//  1. CLI flags (--model, --reasoning-effort)
//  2. Applicable env overrides (RWIKI_LLM_* for Direct API only; never applied to Agent CLIs)
//  3. Selected Executor Profile
//  4. Global default_executor / legacy model: block
//  5. Built-in recommended 'codex' default or agent CLI native default
func resolveProfileWithOverrides(cfg *userconfig.Config, cfgPath string, rf runFlags) (userconfig.ResolvedExecutor, error) {
	resolved, ok, err := cfg.ResolveExecutor(rf.executor)
	if err != nil {
		known := cfg.ExecutorNames()
		hint := "pass --executor <profile>, --executor codex, --executor agent:<name> (" + strings.Join(generate.AgentNames, ", ") + "), or --executor model"
		if len(known) > 0 {
			hint = "configured profiles: " + strings.Join(known, ", ") + "; " + hint
		}
		return userconfig.ResolvedExecutor{}, usagef("--executor: %v (%s)", err, hint)
	}
	if !ok {
		return userconfig.ResolvedExecutor{}, &engine.Error{
			Code: engine.CodeNoExecutor,
			Msg:  "no executor chosen",
			Hint: "pass --executor <profile>, --executor codex, --executor agent:<name> (" + strings.Join(generate.AgentNames, ", ") + "), or --executor model, or set 'default_executor' in " + cfgPath + "; interactive agent sessions using the rwiki skill need no executor ('rwiki plan' / 'rwiki submit')",
		}
	}
	if m := strings.TrimSpace(rf.model); m != "" {
		resolved.Profile.Model = m
	}
	if eff := strings.TrimSpace(rf.reasoningEffort); eff != "" {
		resolved.Profile.ReasoningEffort = eff
	}
	if rf.contextTokens < 0 {
		return userconfig.ResolvedExecutor{}, usagef("--context-tokens must be >= 0")
	}
	if rf.maxReadLines < 0 {
		return userconfig.ResolvedExecutor{}, usagef("--max-read-lines must be >= 0")
	}
	if rf.maxToolBytes < 0 {
		return userconfig.ResolvedExecutor{}, usagef("--max-tool-bytes must be >= 0")
	}
	if rf.contextTokens > 0 {
		resolved.Profile.ContextTokens = rf.contextTokens
	}
	if rf.maxReadLines > 0 {
		resolved.Profile.MaxReadLines = rf.maxReadLines
	}
	if rf.maxToolBytes > 0 {
		resolved.Profile.MaxToolBytes = rf.maxToolBytes
	}
	if err := resolved.Profile.ValidateModelOptions(); err != nil {
		return userconfig.ResolvedExecutor{}, usagef("executor %q: %v", resolved.Name, err)
	}
	if resolved.Profile.Type == userconfig.ExecutorAgent {
		if err := validateAgent(cfg, resolved.Profile); err != nil {
			if strings.Contains(err.Error(), "unknown agent preset") {
				return userconfig.ResolvedExecutor{}, &engine.Error{
					Code: engine.CodeNoExecutor,
					Msg:  fmt.Sprintf("unknown agent %q", resolved.Name),
					Hint: "known agent presets: " + strings.Join(generate.AgentNames, ", ") + "; add named profiles under 'executors' in " + cfgPath,
				}
			}
			return userconfig.ResolvedExecutor{}, usagef("executor %q: %v", resolved.Name, err)
		}
	}
	return resolved, nil
}

func buildExecutor(eng *engine.Engine, cfg *userconfig.Config, cfgPath string, rf runFlags) (generate.Executor, error) {
	resolved, err := resolveProfileWithOverrides(cfg, cfgPath, rf)
	if err != nil {
		return nil, err
	}
	meter := llm.NewMeter(budgetFrom(cfg, resolved.Profile.Type, resolved.Profile.Budget, rf))
	switch resolved.Profile.Type {
	case userconfig.ExecutorAPI:
		kr := func(ctx context.Context, id string) (string, error) {
			data, err := eng.Store.Read(id)
			return string(data), err
		}
		m, err := generate.NewModelExecutorFromProfile(resolved.Name, resolved.Profile, meter, eng.Root, kr, eng.P.Config.Language)
		if err != nil {
			return nil, &engine.Error{Code: engine.CodeNoExecutor, Msg: err.Error(), Hint: "configure it in " + cfgPath + " ('rwiki config init' writes a commented example)"}
		}
		m.ProfileSource = resolved.Source
		return m, nil
	case userconfig.ExecutorAgent:
		spec, specErr := generate.BuildAgentSpecE(cfg, resolved.Profile)
		if specErr != nil {
			return nil, usagef("executor %q: %v", resolved.Name, specErr)
		}
		a, err := generate.NewAgentExecutor(resolved.Name, spec, eng.P.Root, meter, generate.WorkTreeFingerprint(eng), cfg.AllAPIKeyEnvs()...)
		if err != nil {
			return nil, &engine.Error{Code: engine.CodeNoExecutor, Msg: err.Error()}
		}
		a.ProfileSource = resolved.Source
		a.RequestedModel = strings.TrimSpace(resolved.Profile.Model)
		a.RequestedReasoningEffort = strings.TrimSpace(resolved.Profile.ReasoningEffort)
		a.PriceRoute = "agent:" + resolved.Name
		a.Subscription = resolved.Profile.BillingMode == "subscription"
		a.ContextTokens = resolved.Profile.ContextTokens
		a.MaxReadLines = resolved.Profile.MaxReadLines
		a.MaxToolBytes = resolved.Profile.MaxToolBytes
		return a, nil
	default:
		return nil, &engine.Error{Code: engine.CodeNoExecutor, Msg: fmt.Sprintf("unsupported executor type %q", resolved.Profile.Type)}
	}
}

func renderRun(w io.Writer, rep *generate.Report) {
	if rep.DryRun {
		if len(rep.Tasks) == 0 {
			fmt.Fprintln(w, "Nothing to do.")
			return
		}
		fmt.Fprintf(w, "%d tasks would run:\n", len(rep.Tasks))
		for _, t := range rep.Tasks {
			fmt.Fprintf(w, "  %-7s %s\n", t.Action, t.ID)
		}
		return
	}
	if len(rep.Tasks) == 0 {
		if rep.CatalogNote != "" {
			fmt.Fprintf(w, "catalog evolution note: %s\n", rep.CatalogNote)
		}
		fmt.Fprintln(w, "Nothing to do: knowledge is up to date with the plan.")
		return
	}
	fmt.Fprintf(w, "run %s (%s, %s): planned %d | %d published, %d unchanged, %d rejected, %d failed, %d skipped, %.0fs\n",
		rep.Run, rep.Operation, rep.Executor, rep.Planned, rep.Published, rep.Unchanged, rep.Rejected, rep.Failed, rep.Skipped, rep.Seconds)
	if rep.ProfileSource != "" || rep.RequestedModel != "" || rep.RequestedReasoningEffort != "" || rep.ObservedModel != "" {
		reqModel := rep.RequestedModel
		if reqModel == "" {
			reqModel = "(agent native default)"
		}
		obsModel := rep.ObservedModel
		if obsModel == "" {
			obsModel = "unreported"
		}
		line := fmt.Sprintf("model: requested=%s, observed=%s", reqModel, obsModel)
		if rep.RequestedReasoningEffort != "" {
			line += ", reasoning_effort=" + rep.RequestedReasoningEffort
		}
		if rep.ProfileSource != "" {
			line += ", source=" + rep.ProfileSource
		}
		fmt.Fprintln(w, line)
	}
	if rep.Coverage != nil {
		fmt.Fprintf(w, "state: %d pending planned tasks; module coverage %d%% (%d/%d code files)\n",
			rep.Pending, rep.Coverage.Percent, rep.Coverage.CoveredCode, rep.Coverage.CodeFiles)
	}
	s := rep.Stats
	cachedNote := ""
	if s.CachedTokens > 0 {
		cachedNote = fmt.Sprintf(" (%d cached)", s.CachedTokens)
	}
	innerNote := ""
	if s.ObservedModelRequests > 0 {
		innerNote = fmt.Sprintf(", %d observed inner turns", s.ObservedModelRequests)
	}
	switch s.TokenMetering {
	case llm.MeteringUnmeasured:
		fmt.Fprintf(w, "usage: %d invocations (%d failed)%s, %d tool calls, tokens unmeasured by external agent CLI\n",
			s.Requests, s.Failed, innerNote, s.ToolCalls)
	case llm.MeteringObserved:
		fmt.Fprintf(w, "usage: %d invocations (%d failed)%s, %d tool calls, %d prompt%s + %d completion tokens (observed post-hoc from external agent CLI)\n",
			s.Requests, s.Failed, innerNote, s.ToolCalls, s.PromptTokens, cachedNote, s.CompletionTokens)
	case llm.MeteringEstimated:
		fmt.Fprintf(w, "usage: %d requests (%d failed), %d tool calls, %d prompt%s + %d completion tokens (partly estimated)\n",
			s.Requests, s.Failed, s.ToolCalls, s.PromptTokens, cachedNote, s.CompletionTokens)
	default:
		fmt.Fprintf(w, "usage: %d requests (%d failed), %d tool calls, %d prompt%s + %d completion tokens\n",
			s.Requests, s.Failed, s.ToolCalls, s.PromptTokens, cachedNote, s.CompletionTokens)
	}
	renderCacheAndCostLines(w, rep)
	if rep.BudgetNote != "" {
		fmt.Fprintf(w, "budget note: %s\n", rep.BudgetNote)
	}
	if rep.CatalogNote != "" {
		fmt.Fprintf(w, "catalog evolution note: %s\n", rep.CatalogNote)
	}
	if e := rep.Evidence; e != nil && (e.Events != "complete" || e.RecordsError != "") {
		fmt.Fprintf(w, "run evidence: events=%s, dropped=%d, truncated=%t", e.Events, e.Dropped, e.Truncated)
		if e.EventError != "" {
			fmt.Fprintf(w, ", %s", observe.SafeLabel(e.EventError))
		}
		if e.RecordsError != "" {
			fmt.Fprintf(w, ", %s", observe.SafeLabel(e.RecordsError))
		}
		fmt.Fprintln(w)
	}
	for _, t := range rep.Tasks {
		if t.Status == generate.StatusFailed || t.Status == generate.StatusRejected {
			fmt.Fprintf(w, "  %s %s: %s\n", t.Status, t.ID, t.Error)
			for _, is := range t.Issues {
				if is.Severity == "error" {
					fmt.Fprintf(w, "    %s\n", is)
				}
			}
		}
	}
	if rep.Stopped != "" {
		fmt.Fprintf(w, "stopped: %s\n", rep.Stopped)
	}
	if rep.Failed > 0 || rep.Rejected > 0 || rep.Skipped > 0 || rep.Pending > 0 {
		fmt.Fprintln(w, "next: run the same command again to resume; published entries are kept")
	}
}

func cmdConfig(ctx context.Context, env *Env, args []string) error {
	f := newFlags("config", 0, 1)
	pos, err := f.Parse(args)
	if err != nil {
		return err
	}
	path, err := userconfig.Path()
	if err != nil {
		return invalidUserConfig(err)
	}
	if len(pos) == 1 {
		switch pos[0] {
		case "path":
			// --json applies to every command, including these two results.
			output(env, map[string]string{"path": path}, func(w io.Writer) { fmt.Fprintln(w, path) })
			return nil
		case "init":
			if _, err := os.Stat(path); err == nil {
				return &engine.Error{Code: engine.CodeConflict, Msg: path + " already exists"}
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			if err := atomicfs.WriteFile(path, []byte(userconfig.Example), 0o600); err != nil {
				return err
			}
			output(env, map[string]any{"path": path, "created": true}, func(w io.Writer) {
				fmt.Fprintln(w, "wrote", path)
			})
			return nil
		case "show":
		default:
			return usagef("config: want show, path or init, got %q", pos[0])
		}
	}
	cfg, path, err := loadUserConfig()
	if err != nil {
		return err
	}
	key, keyFrom := cfg.APIKey()
	execViews := executorViews(cfg)
	defExec := cfg.EffectiveDefault()
	view := map[string]any{
		"path":            path,
		"defaultExecutor": defExec,
		"executor":        defExec,
		"executors":       execViews,
		"model": map[string]any{
			"protocol": cfg.Model.Protocol, "baseURL": cfg.Model.BaseURL, "name": cfg.Model.Name,
			"reasoningEffort": cfg.Model.ReasoningEffort,
			"apiKeyFrom":      keyFrom, "apiKeySet": key != "",
			"contextTokens": cfg.Model.ContextTokens, "maxOutputTokens": cfg.Model.MaxOutputTokens,
		},
		"budget":      cfg.Budget,
		"concurrency": cfg.Concurrency,
		"agents":      agentView(cfg),
	}
	output(env, view, func(w io.Writer) {
		fmt.Fprintf(w, "user configuration: %s\n", path)
		fmt.Fprintf(w, "default executor: %s\n", orDash(defExec))
		fmt.Fprintf(w, "global budget per run: %s requests, %s tokens\n", limitText(cfg.Budget.MaxRequests, defaultMaxRequests), limitText(cfg.Budget.MaxTokens, defaultMaxTokens))
		if len(execViews) > 0 {
			fmt.Fprintln(w, "executors:")
			for _, ev := range execViews {
				fmt.Fprintf(w, "  %-16s %-6s %s\n", ev["name"], ev["type"], ev["summary"])
			}
		}
		if cfg.Model.BaseURL != "" || cfg.Model.Name != "" {
			fmt.Fprintf(w, "legacy model: %s (%s) at %s (API key: %s)\n", orDash(cfg.Model.Name), orDash(cfg.Model.Protocol), orDash(cfg.Model.BaseURL), keyState(key, keyFrom))
		}
		fmt.Fprintln(w, "agent presets:")
		for _, a := range agentView(cfg) {
			fmt.Fprintf(w, "  %-9s %-9s %s\n", a["name"], a["available"], a["command"])
		}
	})
	return nil
}

func executorViews(cfg *userconfig.Config) []map[string]any {
	names := cfg.ExecutorNames()
	out := make([]map[string]any, 0, len(names))
	for _, n := range names {
		p := cfg.Executors[n]
		row := map[string]any{
			"name":   n,
			"type":   p.Type,
			"budget": p.Budget,
		}
		switch p.Type {
		case userconfig.ExecutorAPI:
			k, from := p.APIKey()
			row["protocol"] = p.EffectiveProtocol()
			row["baseURL"] = p.BaseURL
			row["model"] = p.Model
			row["reasoningEffort"] = p.ReasoningEffort
			row["apiKeyFrom"] = from
			row["apiKeySet"] = k != ""
			sum := fmt.Sprintf("protocol=%s model=%s at %s (key: %s)", p.EffectiveProtocol(), orDash(p.Model), orDash(p.BaseURL), keyState(k, from))
			if p.ReasoningEffort != "" {
				sum += " effort=" + p.ReasoningEffort
			}
			row["summary"] = sum
		case userconfig.ExecutorAgent:
			row["preset"] = p.Preset
			row["model"] = p.Model
			row["reasoningEffort"] = p.ReasoningEffort
			spec, specErr := generate.BuildAgentSpecE(cfg, p)
			avail := "unknown"
			if specErr != nil {
				avail = "invalid"
				row["error"] = specErr.Error()
			} else if len(spec.Command) > 0 {
				row["command"] = filepath.Base(spec.Command[0])
				if _, err := lookPath(spec.Command[0]); err == nil {
					avail = "on PATH"
				} else {
					avail = "missing"
				}
			}
			row["available"] = avail
			sum := fmt.Sprintf("preset=%s (%s)", orDash(p.Preset), avail)
			if p.Model != "" {
				sum += " model=" + p.Model
			} else if p.Preset != "" && len(p.Command) == 0 {
				sum += " model=(native CLI default)"
			}
			if p.ReasoningEffort != "" {
				sum += " effort=" + p.ReasoningEffort
			}
			if specErr != nil {
				sum += " [" + specErr.Error() + "]"
			}
			row["summary"] = sum
		}
		out = append(out, row)
	}
	return out
}

func agentView(cfg *userconfig.Config) []map[string]string {
	names := append([]string{}, generate.AgentNames...)
	for n := range cfg.Agents {
		if _, ok := generate.Presets[n]; !ok {
			names = append(names, n)
		}
	}
	var out []map[string]string
	for _, n := range names {
		spec, ok := generate.ResolveAgent(cfg, n)
		row := map[string]string{"name": n, "available": "invalid"}
		if ok && len(spec.Command) > 0 {
			row["available"] = "missing"
			row["command"] = filepath.Base(spec.Command[0])
			if _, err := lookPath(spec.Command[0]); err == nil {
				row["available"] = "on PATH"
			}
		}
		out = append(out, row)
	}
	return out
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func keyState(key, from string) string {
	switch {
	case key != "":
		return "set via " + from
	case from != "":
		return from + " is empty"
	}
	return "none"
}

func limitText(conf, def int) string {
	switch {
	case conf < 0:
		return "unlimited"
	case conf > 0:
		return fmt.Sprint(conf)
	}
	return fmt.Sprintf("%d (default)", def)
}

var lookPath = exec.LookPath

func resolveCustomPrompt(inline, filePath string) (string, error) {
	inline = strings.TrimSpace(inline)
	filePath = strings.TrimSpace(filePath)
	if inline != "" && filePath != "" {
		return "", usagef("--prompt and --prompt-file cannot both be set")
	}
	if filePath != "" {
		info, err := os.Stat(filePath)
		if err != nil {
			return "", fmt.Errorf("--prompt-file: %w", err)
		}
		if info.IsDir() {
			return "", usagef("--prompt-file: %s is a directory", filePath)
		}
		if info.Size() > maxCustomPromptBytes {
			return "", usagef("--prompt-file: file exceeds %d bytes", maxCustomPromptBytes)
		}
		data, err := os.ReadFile(filePath)
		if err != nil {
			return "", fmt.Errorf("--prompt-file: %w", err)
		}
		inline = strings.TrimSpace(string(data))
	}
	if len(inline) > maxCustomPromptBytes {
		return "", usagef("--prompt exceeds %d bytes", maxCustomPromptBytes)
	}
	return inline, nil
}
