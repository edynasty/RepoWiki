package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/export"
	"github.com/edynasty/RepoWiki/internal/generate"
	"github.com/edynasty/RepoWiki/internal/gitx"
	"github.com/edynasty/RepoWiki/internal/hooks"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/project"
	"github.com/edynasty/RepoWiki/internal/skillinstall"
	"github.com/edynasty/RepoWiki/internal/userconfig"
)

func cmdExport(ctx context.Context, env *Env, args []string) error {
	f := newFlags("export", 0, 0)
	to := f.String("to", "", "target directory (required)")
	format := f.String("format", export.FormatMarkdown, "markdown (one page per entry plus index.md) or json (knowledge.json)")
	force := f.Bool("force", "write into a non-empty directory that is not a previous export")
	if _, err := f.Parse(args); err != nil {
		return err
	}
	if *to == "" {
		return usagef("export: --to DIR is required")
	}
	eng, err := openEngine(ctx, env)
	if err != nil {
		return err
	}
	defer eng.Close()
	dir := *to
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(env.Dir, dir)
	}
	res, err := export.Export(ctx, eng, export.Options{Dir: dir, Format: *format, Force: *force})
	if errors.Is(err, export.ErrNotEmpty) {
		return &engine.Error{Code: engine.CodeConflict, Msg: err.Error()}
	}
	if err != nil {
		return err
	}
	output(env, res, func(w io.Writer) {
		fmt.Fprintf(w, "exported %d entries (%s) to %s\n", res.Entries, res.Format, res.Dir)
		if len(res.Invalid) > 0 {
			fmt.Fprintf(w, "skipped invalid entries: %s\n", strings.Join(res.Invalid, ", "))
		}
	})
	return nil
}

// check is one doctor finding.
type check struct {
	Area   string `json:"area"`
	Status string `json:"status"` // ok, warn, fail, info
	Detail string `json:"detail"`
	Hint   string `json:"hint,omitempty"`
}

func cmdDoctor(ctx context.Context, env *Env, args []string) error {
	if _, err := newFlags("doctor", 0, 0).Parse(args); err != nil {
		return err
	}
	var checks []check
	add := func(area, status, detail, hint string) {
		checks = append(checks, check{Area: area, Status: status, Detail: detail, Hint: hint})
	}
	add("rwiki", "info", fmt.Sprintf("%s %s/%s", Version, runtime.GOOS, runtime.GOARCH), "")

	if out, err := exec.CommandContext(ctx, "git", "--version").Output(); err != nil {
		add("git", "warn", "git not found", "without git RepoWiki works on plain directories; hooks, branches and diffs need git")
	} else {
		add("git", "ok", strings.TrimSpace(string(out)), "")
	}

	if home, err := project.Home(); err != nil {
		add("state", "fail", err.Error(), "set RWIKI_HOME")
	} else if err := writable(home); err != nil {
		add("state", "fail", home+": "+err.Error(), "set RWIKI_HOME to a writable directory")
	} else {
		add("state", "ok", home, "")
	}

	cfg, cfgPath, err := loadUserConfig()
	defExec := ""
	if err == nil {
		defExec = cfg.EffectiveDefault()
	}
	switch {
	case err != nil:
		add("config", "fail", err.Error(), "fix or remove the file; 'rwiki config init' writes an example")
	case defExec == "":
		detail := cfgPath + ": no default executor"
		if len(cfg.Executors) > 0 {
			detail += fmt.Sprintf(" (%d named profiles: %s)", len(cfg.Executors), strings.Join(cfg.ExecutorNames(), ", "))
		}
		add("config", "info", detail, "generation needs --executor or 'default_executor' in the configuration; interactive agent sessions using the rwiki skill need no executor (rwiki plan / submit)")
	default:
		add("config", "ok", cfgPath+": default_executor "+defExec, "")
	}
	if defExec != "" {
		resolved, ok, rerr := cfg.ResolveExecutor(defExec)
		switch {
		case rerr != nil:
			add("executor", "fail", rerr.Error(), "fix 'default_executor' in "+cfgPath)
		case ok && resolved.Profile.Type == userconfig.ExecutorAPI:
			key, from := resolved.Profile.APIKey()
			status := "ok"
			if !resolved.Profile.ModelConfigured() {
				status = "fail"
			}
			add("executor", status, fmt.Sprintf("%s (%s): endpoint %s, model %s, key %s", resolved.Name, resolved.Profile.EffectiveProtocol(), orDash(resolved.Profile.BaseURL), orDash(resolved.Profile.Model), keyState(key, from)), "")
		case ok && resolved.Profile.Type == userconfig.ExecutorAgent:
			spec, specErr := generate.BuildAgentSpecE(cfg, resolved.Profile)
			switch {
			case specErr != nil:
				add("executor", "fail", specErr.Error(), "")
			default:
				if _, err := lookPath(spec.Command[0]); err != nil {
					add("executor", "fail", spec.Command[0]+" not found on PATH", "install it or change 'default_executor'")
				} else {
					detail := fmt.Sprintf("%s (agent CLI: %s, source: %s", resolved.Name, spec.Command[0], resolved.Source)
					if resolved.Profile.Model != "" {
						detail += ", model: " + resolved.Profile.Model
					} else {
						detail += ", model: native CLI default"
					}
					if resolved.Profile.ReasoningEffort != "" {
						detail += ", effort: " + resolved.Profile.ReasoningEffort
					}
					detail += ")"
					add("executor", "ok", detail, "")
				}
			}
		}
	} else if cfg != nil && cfg.Model.BaseURL != "" {
		key, from := cfg.APIKey()
		status := "ok"
		if cfg.Model.BaseURL == "" || cfg.Model.Name == "" {
			status = "fail"
		}
		add("model", status, fmt.Sprintf("endpoint %s, model %s, key %s", orDash(cfg.Model.BaseURL), orDash(cfg.Model.Name), keyState(key, from)), "")
	}
	var agents []string
	// Discover built-in tools independently even when user configuration failed.
	if cfg == nil {
		cfg = &userconfig.Config{}
	}
	for _, a := range agentView(cfg) {
		if a["available"] == "on PATH" {
			agents = append(agents, a["name"])
		}
	}
	if len(agents) == 0 {
		add("agents", "info", "no supported coding agent CLI on PATH", "")
	} else {
		add("agents", "ok", "on PATH: "+strings.Join(agents, ", "), "")
	}

	if se, err := skillinstall.DefaultEnv(func(n string) bool { _, err := exec.LookPath(n); return err == nil }); err == nil {
		var parts []string
		status := "ok"
		for _, s := range skillinstall.Inspect(skillinstall.GlobalTargets(se)) {
			if !s.Detected && s.State == skillinstall.StateMissing {
				continue
			}
			parts = append(parts, s.Name+": "+s.State)
			switch {
			case s.State == skillinstall.StateOutdated || s.State == skillinstall.StateForeign || s.State == skillinstall.StateModified:
				status = "warn"
			case s.State == skillinstall.StateMissing && s.Name == "agents":
				status = "warn"
			}
		}
		add("skills", status, strings.Join(parts, ", "), "rwiki skills install (user-wide) or --project")
	}

	doctorProject(ctx, env, add)

	failed := false
	output(env, map[string]any{"checks": checks}, func(w io.Writer) {
		for _, c := range checks {
			fmt.Fprintf(w, "%-5s %-10s %s\n", strings.ToUpper(c.Status), c.Area, c.Detail)
			if c.Hint != "" && c.Status != "ok" {
				fmt.Fprintf(w, "      %-10s hint: %s\n", "", c.Hint)
			}
		}
	})
	for _, c := range checks {
		failed = failed || c.Status == "fail"
	}
	if failed {
		return exitError{ExitFailure}
	}
	return nil
}

func doctorProject(ctx context.Context, env *Env, add func(area, status, detail, hint string)) {
	eng, err := openEngine(ctx, env)
	if err != nil {
		add("project", "fail", err.Error(), "")
		return
	}
	defer eng.Close()
	if !eng.P.Initialized {
		add("project", "info", eng.P.Root+": not initialised", "rwiki init")
		return
	}
	vcs := "no git"
	if eng.P.Git != nil {
		vcs = "git"
		if eng.P.Git.LinkedWorktree() {
			vcs = "git linked worktree"
		}
	}
	add("project", "ok", fmt.Sprintf("%s (%s); state %s", eng.P.Root, vcs, eng.P.StateDir()), "")
	corrupt, pending, txnErr := eng.Store.TxnStatus()
	if txnErr != nil {
		add("store", "fail", txnErr.Error(), "inspect .rwiki/.txn and remove unsafe links or non-directory entries")
	} else {
		if len(corrupt) > 0 {
			add("store", "warn", "damaged publication records kept in "+eng.Store.TxnDir+": "+strings.Join(corrupt, ", "),
				"knowledge files were left as they were; inspect, then delete the .corrupt directories")
		}
		if len(pending) > 0 {
			add("store", "warn", fmt.Sprintf("%d publications in progress or interrupted", len(pending)), "the next command that writes completes or discards them")
		}
	}
	res, err := eng.Verify(ctx, nil)
	if err != nil {
		add("knowledge", "fail", err.Error(), "")
	} else {
		status := "ok"
		if res.Errors > 0 {
			status = "fail"
		} else if len(res.Stale) > 0 {
			status = "warn"
		}
		add("knowledge", status, fmt.Sprintf("%d entries: %d errors, %d warnings, %d stale, %d unknown", res.Checked, res.Errors, res.Warnings, len(res.Stale), len(res.Unknown)), "rwiki verify; rwiki update")
	}
	if srcs := eng.Root.Policy.ActiveIgnoreSources(); len(srcs) > 0 {
		add("ignore", "info", "active sources: "+strings.Join(srcs, ", "), "")
	}
	if active := observe.NewWorktreeStore(eng.P.Home, filepath.Base(eng.P.StateDir())).ActiveDescription(); active != "" {
		add("run", "info", "a generate/update run is active: "+active, "")
	}
	if eng.P.Git != nil {
		if st, err := hooks.Inspect(ctx, eng.P.Git); err == nil {
			rel := eng.P.RelRoot()
			if rel == "" {
				rel = "."
			}
			sum := hooks.Summarize(st, rel, hooks.Journal{Dir: eng.P.StateDir()})
			status := "ok"
			if sum.Mode != "none" && (!sum.Complete || !sum.Covers) {
				status = "warn"
			}
			if sum.Auto != nil && !sum.Auto.OK {
				status = "warn"
			}
			add("hooks", status, sum.Line(), "")
		}
		if gitx.Available() && eng.P.Git.ConfigGet(ctx, "core.hooksPath") != "" {
			add("hooks", "info", "core.hooksPath = "+eng.P.Git.ConfigGet(ctx, "core.hooksPath"), "")
		}
	}
}

func writable(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".doctor-*")
	if err != nil {
		return err
	}
	name := f.Name()
	f.Close()
	return os.Remove(name)
}

func cmdExplainPath(ctx context.Context, env *Env, args []string) error {
	f := newFlags("explain-path", 1, -1)
	pos, err := f.Parse(args)
	if err != nil {
		return err
	}
	eng, err := openEngine(ctx, env)
	if err != nil {
		return err
	}
	defer eng.Close()
	results := make([]any, 0, len(pos))
	for _, p := range pos {
		results = append(results, eng.ExplainPath(p))
	}
	var jsonVal any
	if len(pos) == 1 {
		jsonVal = results[0]
	} else {
		jsonVal = map[string]any{"paths": results}
	}
	output(env, jsonVal, func(w io.Writer) {
		for i := range pos {
			ex := eng.ExplainPath(pos[i])
			verdict := "ALLOW"
			if !ex.Allowed {
				verdict = "DENY"
			}
			line := fmt.Sprintf("%-5s %s", verdict, ex.Path)
			if ex.Reason != "" {
				line += "  [" + ex.Reason
				if ex.HardLimit {
					line += ", hard limit"
				}
				line += "]"
			}
			if ex.GitTracked {
				line += "  (git tracked)"
			}
			fmt.Fprintln(w, line)
			if ex.MatchedRule != nil {
				r := ex.MatchedRule
				loc := r.Source
				if r.Line > 0 {
					loc = fmt.Sprintf("%s:%d", r.Source, r.Line)
				}
				fmt.Fprintf(w, "      rule:   %s  (%s, tier=%s, base=%s)\n", r.Pattern, loc, r.Tier, r.BaseDir)
			}
			if ex.ParentExcluded != "" {
				fmt.Fprintf(w, "      parent: %s\n", ex.ParentExcluded)
			}
			if ex.Note != "" {
				fmt.Fprintf(w, "      note:   %s\n", ex.Note)
			}
			if len(ex.ActiveSources) > 0 && i == len(pos)-1 {
				fmt.Fprintf(w, "      active: %s\n", strings.Join(ex.ActiveSources, ", "))
			}
		}
	})
	return nil
}
