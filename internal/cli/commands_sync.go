package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/generate"
	"github.com/edynasty/RepoWiki/internal/hooks"
	"github.com/edynasty/RepoWiki/internal/merge"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/project"
	wikisync "github.com/edynasty/RepoWiki/internal/sync"
)

func cmdSync(ctx context.Context, env *Env, args []string) error {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return cmdSyncOrchestrate(ctx, env, args)
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "status":
		return cmdSyncStatus(ctx, env, rest)
	case "pull":
		return cmdSyncPull(ctx, env, rest)
	case "push":
		return cmdSyncPush(ctx, env, rest)
	case "test":
		return cmdSyncTest(ctx, env, rest)
	case "config":
		return cmdSyncConfig(ctx, env, rest)
	case "migrate-check":
		return cmdSyncMigrateCheck(ctx, env, rest)
	case "history":
		return cmdSyncHistory(ctx, env, rest)
	case "preview":
		return cmdSyncPreview(ctx, env, rest)
	default:
		return usagef("sync: unknown subcommand %q (want status, pull, push, test, config, migrate-check, history, or preview)", sub)
	}
}

func cmdSyncStatus(ctx context.Context, env *Env, args []string) error {
	f := newFlags("sync status", 0, 0)
	checkRemote := f.Bool("remote", "query remote branch ref via git ls-remote")
	fast := f.Bool("fast", "skip full-repository plan scan for faster status checks")
	if _, err := f.Parse(args); err != nil {
		return err
	}
	eng, err := openEngine(ctx, env)
	if err != nil {
		return err
	}
	defer eng.Close()
	rep, err := wikisync.InspectStatus(ctx, eng, wikisync.StatusOptions{CheckRemote: *checkRemote, Fast: *fast})
	if err != nil {
		return err
	}
	output(env, rep, func(w io.Writer) {
		fmt.Fprintf(w, "Wiki storage:     %s\n", rep.WikiStorage)
		if rep.WikiRemote != "" {
			fmt.Fprintf(w, "Wiki remote:      %s\n", rep.WikiRemote)
		}
		fmt.Fprintf(w, "Source branch:    %s\n", rep.SourceBranch)
		if rep.SourceCommit != "" {
			fmt.Fprintf(w, "Source commit:    %s\n", rep.SourceCommit)
		}
		if rep.CurrentBranch != "" {
			fmt.Fprintf(w, "Current branch:   %s\n", rep.CurrentBranch)
		}
		if rep.CurrentCommit != "" {
			fmt.Fprintf(w, "Current commit:   %s\n", rep.CurrentCommit)
		}
		fmt.Fprintf(w, "\nStatus:           %s\n", rep.Status)
		fmt.Fprintf(w, "Pages:            %d\n", rep.Pages)
		if rep.BehindCommits > 0 {
			fmt.Fprintf(w, "Behind:           %d commits\n", rep.BehindCommits)
		}
		if rep.DivergedCommits > 0 {
			fmt.Fprintf(w, "Branch ahead:     %d commits\n", rep.DivergedCommits)
		}
		if rep.AffectedPages > 0 {
			fmt.Fprintf(w, "Affected pages:   %d\n", rep.AffectedPages)
		}
		if rep.NewModules > 0 {
			fmt.Fprintf(w, "New modules:      %d\n", rep.NewModules)
		}
		if len(rep.ForceRegenerate) > 0 {
			fmt.Fprintf(w, "Force regenerate: %s\n", strings.Join(rep.ForceRegenerate, ", "))
		}
		if len(rep.PreviewEntries) > 0 {
			fmt.Fprintf(w, "Local preview:    %d entries\n", len(rep.PreviewEntries))
		}
	})
	return nil
}

func cmdSyncPull(ctx context.Context, env *Env, args []string) error {
	f := newFlags("sync pull", 0, 0)
	force := f.Bool("force", "overwrite conflicting human-authored files with remote versions")
	dryRun := f.Bool("dry-run", "preview pull changes without writing local files")
	if _, err := f.Parse(args); err != nil {
		return err
	}
	p, err := project.Discover(ctx, env.Dir)
	if err != nil {
		return err
	}
	cfg := wikisync.LoadEffectiveConfig(ctx, p)
	res, err := wikisync.PullIntoProject(ctx, p, cfg, wikisync.PullOptions{
		Force:  *force,
		DryRun: *dryRun,
	})
	if err != nil {
		return err
	}
	output(env, res, func(w io.Writer) {
		fmt.Fprintln(w, res.Message)
	})
	if !res.OK {
		return exitError{ExitFailure}
	}
	return nil
}

func cmdSyncPush(ctx context.Context, env *Env, args []string) error {
	f := newFlags("sync push", 0, 0)
	dryRun := f.Bool("dry-run", "preview push changes without committing or pushing")
	message := f.String("message", "", "custom commit message")
	if _, err := f.Parse(args); err != nil {
		return err
	}
	eng, err := openEngine(ctx, env)
	if err != nil {
		return err
	}
	defer eng.Close()
	res, err := wikisync.Push(ctx, eng, wikisync.PushOptions{
		DryRun:  *dryRun,
		Message: *message,
	})
	if err != nil {
		return err
	}
	output(env, res, func(w io.Writer) {
		fmt.Fprintln(w, res.Message)
	})
	if !res.OK {
		return exitError{ExitFailure}
	}
	return nil
}

func cmdSyncTest(ctx context.Context, env *Env, args []string) error {
	f := newFlags("sync test", 0, 0)
	mode := f.String("mode", "", "override mode to test (local, in-repo, git-branch)")
	targetType := f.String("target-type", "", "override target type (same-repo-branch, external-repo)")
	remote := f.String("remote", "", "override remote name")
	remoteURL := f.String("remote-url", "", "override external repository URL")
	branch := f.String("branch", "", "override Wiki branch name")
	if _, err := f.Parse(args); err != nil {
		return err
	}
	p, err := project.Discover(ctx, env.Dir)
	if err != nil {
		return err
	}
	cfg := wikisync.LoadEffectiveConfig(ctx, p)
	if *mode != "" {
		cfg.Mode = *mode
	}
	if *targetType != "" {
		cfg.TargetType = *targetType
	}
	if *remote != "" {
		cfg.Remote = *remote
	}
	if *remoteURL != "" {
		cfg.RemoteURL = *remoteURL
	}
	if *branch != "" {
		cfg.Branch = *branch
	}
	res, err := wikisync.TestConnection(ctx, p, cfg)
	if err != nil {
		return err
	}
	output(env, res, func(w io.Writer) {
		fmt.Fprintln(w, res.Message)
	})
	if !res.OK {
		return exitError{ExitFailure}
	}
	return nil
}

func cmdSyncConfig(ctx context.Context, env *Env, args []string) error {
	action := "show"
	rest := args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		action = args[0]
		rest = args[1:]
	}
	if action != "show" && action != "set" {
		return usagef("sync config: want show or set, got %q", action)
	}
	p, err := project.Discover(ctx, env.Dir)
	if err != nil {
		return err
	}
	cfg := wikisync.LoadEffectiveConfig(ctx, p)
	if action == "show" {
		output(env, cfg, func(w io.Writer) {
			fmt.Fprintf(w, "mode: %s\ntargetType: %s\nremote: %s\nbranch: %s\nsourceBranch: %s\nrole: %s\nhookBranches: %s\n",
				cfg.Mode, cfg.TargetType, cfg.Remote, cfg.Branch, cfg.SourceBranch, cfg.Role, strings.Join(cfg.HookBranches, ","))
		})
		return nil
	}

	f := newFlags("sync config set", 0, 0)
	mode := f.String("mode", "", "storage mode: local, in-repo, or git-branch")
	targetType := f.String("target-type", "", "target type: same-repo-branch or external-repo")
	remote := f.String("remote", "", "git remote name")
	remoteURL := f.String("remote-url", "", "external git repository URL")
	branch := f.String("branch", "", "dedicated Wiki branch name")
	sourceBranch := f.String("source-branch", "", "source code branch tracked by Wiki")
	hookBranches := f.String("hook-branches", "__unset__", "comma-separated branch patterns for auto-update hooks")
	role := f.String("role", "", "machine role: reader, maintainer, or publisher")
	autoPull := f.String("auto-pull", "", "true or false")
	autoUpdate := f.String("auto-update", "", "true or false")
	autoEvolve := f.String("auto-evolve", "", "true or false")
	autoPush := f.String("auto-push", "", "true or false")
	autoCheckRemote := f.String("auto-check-remote", "", "true or false")
	autoCommitInRepo := f.String("auto-commit-in-repo", "", "true or false")
	excludeLocally := f.String("exclude-locally", "", "true or false")
	applyHooks := f.Bool("apply-hooks", "also install/uninstall repository Git hooks according to auto-update setting")
	if _, err := f.Parse(rest); err != nil {
		return err
	}

	if *mode != "" {
		cfg.Mode = *mode
	}
	if *targetType != "" {
		cfg.TargetType = *targetType
	}
	if *remote != "" {
		cfg.Remote = *remote
	}
	if *remoteURL != "" {
		cfg.RemoteURL = *remoteURL
	}
	if *branch != "" {
		cfg.Branch = *branch
	}
	if *sourceBranch != "" {
		cfg.SourceBranch = *sourceBranch
	}
	if *hookBranches != "__unset__" {
		cfg.HookBranches = hooks.ParseBranches(*hookBranches)
	}
	if *role != "" {
		cfg.Role = *role
	}
	applyBoolStr := func(raw string, dst *bool) error {
		if raw == "" {
			return nil
		}
		switch strings.ToLower(strings.TrimSpace(raw)) {
		case "true", "1", "yes":
			*dst = true
		case "false", "0", "no":
			*dst = false
		default:
			return usagef("expected true or false, got %q", raw)
		}
		return nil
	}
	for _, pair := range []struct {
		raw string
		dst *bool
	}{
		{*autoPull, &cfg.AutoPull},
		{*autoUpdate, &cfg.AutoUpdate},
		{*autoEvolve, &cfg.AutoEvolve},
		{*autoPush, &cfg.AutoPush},
		{*autoCheckRemote, &cfg.AutoCheckRemote},
		{*autoCommitInRepo, &cfg.AutoCommitInRepo},
		{*excludeLocally, &cfg.ExcludeLocally},
	} {
		if err := applyBoolStr(pair.raw, pair.dst); err != nil {
			return err
		}
	}

	if err := wikisync.SaveEffectiveConfig(ctx, p, cfg); err != nil {
		return &engine.Error{Code: engine.CodeInvalidInput, Msg: err.Error()}
	}
	saved := wikisync.LoadEffectiveConfig(ctx, p)

	var hookWarning string
	if *applyHooks && p.Git != nil {
		rel := p.RelRoot()
		if rel == "" {
			rel = "."
		}
		if saved.AutoUpdate && saved.Role != wikisync.RoleReader {
			if _, hErr := hooks.Install(ctx, p.Git, hooks.InstallOptions{
				Mode:        hooks.ModeAuto,
				Project:     rel,
				Binary:      hooks.Binary(),
				Branches:    saved.HookBranches,
				SetBranches: true,
			}); hErr != nil {
				hookWarning = hErr.Error()
			}
		} else {
			if _, hErr := hooks.Install(ctx, p.Git, hooks.InstallOptions{
				Mode:        hooks.ModeLazy,
				Project:     rel,
				Binary:      hooks.Binary(),
				Branches:    saved.HookBranches,
				SetBranches: true,
			}); hErr != nil {
				hookWarning = hErr.Error()
			}
		}
	}

	out := map[string]any{
		"ok":          true,
		"config":      saved,
		"hookWarning": hookWarning,
	}
	output(env, out, func(w io.Writer) {
		fmt.Fprintf(w, "Saved sync config: mode=%s role=%s branch=%s\n", saved.Mode, saved.Role, saved.Branch)
		if hookWarning != "" {
			fmt.Fprintf(w, "warning: hooks update failed: %s\n", hookWarning)
		}
	})
	return nil
}

func cmdSyncMigrateCheck(ctx context.Context, env *Env, args []string) error {
	f := newFlags("sync migrate-check", 0, 0)
	to := f.String("to", wikisync.ModeGitBranch, "target mode: local, in-repo, or git-branch")
	if _, err := f.Parse(args); err != nil {
		return err
	}
	p, err := project.Discover(ctx, env.Dir)
	if err != nil {
		return err
	}
	res, err := wikisync.CheckMigration(ctx, p, *to)
	if err != nil {
		return err
	}
	output(env, res, func(w io.Writer) {
		fmt.Fprintf(w, "Migration %s -> %s (safe=%v)\n", res.CurrentMode, res.TargetMode, res.Safe)
		for _, warn := range res.Warnings {
			fmt.Fprintf(w, "  warning: %s\n", warn)
		}
		for _, cmd := range res.SuggestedCommands {
			fmt.Fprintf(w, "  next: %s\n", cmd)
		}
	})
	return nil
}

func cmdSyncHistory(ctx context.Context, env *Env, args []string) error {
	f := newFlags("sync history", 0, 0)
	limit := f.Int("limit", 20, "maximum number of commits to show")
	if _, err := f.Parse(args); err != nil {
		return err
	}
	eng, err := openEngine(ctx, env)
	if err != nil {
		return err
	}
	defer eng.Close()
	res, err := wikisync.History(ctx, eng, *limit)
	if err != nil {
		return err
	}
	output(env, res, func(w io.Writer) {
		fmt.Fprintf(w, "Wiki history (%s / %s): %d commits\n", res.Mode, res.Branch, len(res.Commits))
		for _, c := range res.Commits {
			fmt.Fprintf(w, "  %s  %s  %s  %s\n", c.ShortSHA, c.Date, c.Author, c.Message)
		}
	})
	return nil
}

func cmdSyncPreview(ctx context.Context, env *Env, args []string) error {
	f := newFlags("sync preview", 0, 0)
	clean := f.Bool("clean", "remove local incremental preview for current branch")
	statusOnly := f.Bool("status", "show current branch preview entries and affected chapters without generating")
	executor := f.String("executor", "", "executor profile override")
	model := f.String("model", "", "model override")
	effort := f.String("reasoning-effort", "", "reasoning effort override")
	if _, err := f.Parse(args); err != nil {
		return err
	}
	eng, err := openEngine(ctx, env)
	if err != nil {
		return err
	}
	defer eng.Close()
	if err := eng.P.Require(); err != nil {
		return err
	}
	if eng.P.Git == nil {
		return &engine.Error{Code: engine.CodeInvalidInput, Msg: "branch preview requires a git repository"}
	}
	branch := eng.P.EffectiveBranch(ctx)
	if branch == "" {
		return &engine.Error{Code: engine.CodeInvalidInput, Msg: "detached HEAD cannot store a branch preview"}
	}
	if *clean {
		if err := wikisync.CleanPreview(eng.P.StateDir(), branch); err != nil {
			return err
		}
		out := map[string]any{"ok": true, "action": "clean", "branch": branch, "message": fmt.Sprintf("已清理分支 %s 的本地增量预览", branch)}
		output(env, out, func(w io.Writer) { fmt.Fprintln(w, out["message"]) })
		return nil
	}

	st, err := wikisync.InspectStatus(ctx, eng, wikisync.StatusOptions{})
	if err != nil {
		return err
	}
	if *statusOnly {
		out := map[string]any{
			"branch":          branch,
			"sourceBranch":    st.SourceBranch,
			"divergedCommits": st.DivergedCommits,
			"affectedEntries": st.AffectedEntries,
			"changedFiles":    st.ChangedFiles,
			"previewEntries":  st.PreviewEntries,
		}
		output(env, out, func(w io.Writer) {
			fmt.Fprintf(w, "Branch: %s (base: %s, +%d commits)\nAffected chapters: %d\nLocal preview chapters: %d\n",
				branch, st.SourceBranch, st.DivergedCommits, len(st.AffectedEntries), len(st.PreviewEntries))
		})
		return nil
	}

	if len(st.AffectedEntries) == 0 && st.NewModules == 0 {
		out := map[string]any{
			"ok":             true,
			"branch":         branch,
			"generated":      0,
			"previewEntries": st.PreviewEntries,
			"message":        "当前分支相对主干没有影响已有 Wiki 章节的代码改动",
		}
		output(env, out, func(w io.Writer) { fmt.Fprintln(w, out["message"]) })
		return nil
	}

	// Build a preview engine targeting StateDir()/previews/<branch>/ so canonical
	// .rwiki/knowledge/ is NEVER modified.
	previewStoreDir := project.PreviewDir(eng.P.StateDir(), branch)
	if err := os.MkdirAll(filepath.Join(previewStoreDir, "knowledge"), 0o755); err != nil {
		return err
	}
	// Copy affected existing entries into previewStoreDir first so Refresh/Extend
	// works cleanly against them without mutating canonical files.
	for _, id := range st.AffectedEntries {
		srcPath := filepath.Join(eng.P.KnowledgeDir(), filepath.FromSlash(id+".md"))
		dstPath := filepath.Join(previewStoreDir, "knowledge", filepath.FromSlash(id+".md"))
		if raw, rErr := os.ReadFile(srcPath); rErr == nil {
			_ = os.MkdirAll(filepath.Dir(dstPath), 0o755)
			if _, statErr := os.Stat(dstPath); os.IsNotExist(statErr) {
				_ = os.WriteFile(dstPath, raw, 0o644)
			}
		}
	}

	previewProj := *eng.P
	previewProj.StoreDirOverride = previewStoreDir
	previewEng, err := engine.OpenProject(&previewProj)
	if err != nil {
		return err
	}
	defer previewEng.Close()
	previewEng.DisablePreviewOverlay = true

	cfg, cfgPath, err := loadUserConfig()
	if err != nil {
		return err
	}
	rf := runFlags{executor: *executor, model: *model, reasoningEffort: *effort}
	exec, err := buildExecutor(previewEng, cfg, cfgPath, rf)
	if err != nil {
		return err
	}
	opts := generate.Options{
		Executor:       exec,
		Operation:      "preview",
		Only:           st.AffectedEntries,
		ForceIDs:       st.AffectedEntries,
		Actions:        map[string]bool{plan.ActionRefresh: true, plan.ActionExtend: true, plan.ActionCreate: true},
		Concurrency:    max(1, cfg.Concurrency),
		PriceOverrides: cfg.Pricing,
	}
	rep, err := generate.Run(ctx, previewEng, opts)
	if err != nil {
		return err
	}
	entries := wikisync.ListPreviewEntries(eng.P.StateDir(), branch)
	out := map[string]any{
		"ok":             rep.Failed == 0 && rep.Rejected == 0,
		"branch":         branch,
		"published":      rep.Published,
		"failed":         rep.Failed + rep.Rejected,
		"previewEntries": entries,
		"message":        fmt.Sprintf("已为分支 %s 生成 %d 篇本地增量预览章节（不影响主干 Wiki）", branch, rep.Published),
	}
	output(env, out, func(w io.Writer) { fmt.Fprintln(w, out["message"]) })
	return nil
}

func cmdSyncOrchestrate(ctx context.Context, env *Env, args []string) error {
	f := newFlags("sync", 0, 0)
	dryRun := f.Bool("dry-run", "preview what sync would pull, update, and push without making changes")
	if _, err := f.Parse(args); err != nil {
		return err
	}
	p, err := project.Discover(ctx, env.Dir)
	if err != nil {
		return err
	}
	cfg := wikisync.LoadEffectiveConfig(ctx, p)
	result := map[string]any{
		"ok":     true,
		"mode":   cfg.Mode,
		"role":   cfg.Role,
		"dryRun": *dryRun,
	}

	// Step 1: Pull if git-branch / in-repo is enabled and (autoPull or uninitialized).
	if cfg.Mode != wikisync.ModeLocal && (cfg.AutoPull || !p.Initialized) {
		pullRes, pErr := wikisync.PullIntoProject(ctx, p, cfg, wikisync.PullOptions{DryRun: *dryRun})
		if pErr != nil {
			return pErr
		}
		result["pull"] = pullRes
		if !pullRes.OK && len(pullRes.Conflicts) > 0 {
			result["ok"] = false
			result["message"] = pullRes.Message
			output(env, result, func(w io.Writer) { fmt.Fprintln(w, pullRes.Message) })
			return exitError{ExitFailure}
		}
	}

	if !p.Initialized {
		result["message"] = "项目尚未初始化，且远端暂无可拉取的 Wiki"
		output(env, result, func(w io.Writer) { fmt.Fprintln(w, result["message"]) })
		return nil
	}

	eng, err := engine.OpenProject(p)
	if err != nil {
		return err
	}
	defer eng.Close()

	st, err := wikisync.InspectStatus(ctx, eng, wikisync.StatusOptions{CheckRemote: cfg.Mode == wikisync.ModeGitBranch})
	if err != nil {
		return err
	}
	result["status"] = st

	// Step 2: Publisher auto-update when on allowed source branch and changes exist.
	needsUpdate := st.OnSourceBranch && (st.BehindCommits > 0 || st.AffectedPages > 0 || st.NewModules > 0 || len(st.ForceRegenerate) > 0)
	if cfg.Role == wikisync.RolePublisher && cfg.AutoUpdate && needsUpdate {
		if *dryRun {
			result["update"] = map[string]any{
				"dryRun":          true,
				"affectedPages":   st.AffectedPages,
				"newModules":      st.NewModules,
				"forceRegenerate": st.ForceRegenerate,
			}
		} else {
			ucfg, cfgPath, err := loadUserConfig()
			if err == nil && ucfg.EffectiveDefault() != "" {
				if exec, eErr := buildExecutor(eng, ucfg, cfgPath, runFlags{}); eErr == nil {
					opts := generate.Options{
						Executor:           exec,
						Operation:          "sync-update",
						Concurrency:        max(1, ucfg.Concurrency),
						Actions:            map[string]bool{plan.ActionRefresh: true, plan.ActionExtend: true, plan.ActionCreate: cfg.AutoEvolve},
						ProgressiveCatalog: true,
						EvolveCatalog:      cfg.AutoEvolve,
						CreateOnlyEvolved:  true,
						ForceIDs:           st.ForceRegenerate,
						PriceOverrides:     ucfg.Pricing,
					}
					if rep, gErr := generate.Run(ctx, eng, opts); gErr == nil {
						result["update"] = rep
						if rep.Failed == 0 && rep.Rejected == 0 {
							var doneIDs []string
							for _, tr := range rep.Tasks {
								if tr.Status == generate.StatusPublished || tr.Status == generate.StatusUnchanged {
									doneIDs = append(doneIDs, tr.ID)
								}
							}
							_ = merge.RemoveForceRegenerate(eng.P.StateDir(), doneIDs)
							_, _ = wikisync.RefreshManifest(ctx, eng)
						}
					}
				}
			}
		}
	}

	// Step 3: Push when authorized (publisher + autoPush on allowed branch).
	if cfg.Mode != wikisync.ModeLocal && cfg.Role == wikisync.RolePublisher && cfg.AutoPush && st.OnSourceBranch {
		pushRes, pushErr := wikisync.Push(ctx, eng, wikisync.PushOptions{DryRun: *dryRun})
		if pushErr != nil {
			return pushErr
		}
		result["push"] = pushRes
		if !pushRes.OK {
			result["ok"] = false
			result["message"] = pushRes.Message
			output(env, result, func(w io.Writer) { fmt.Fprintln(w, pushRes.Message) })
			return exitError{ExitFailure}
		}
	}

	result["message"] = fmt.Sprintf("同步检查完成：当前状态 %s（%d 篇章节）", st.Status, st.Pages)
	output(env, result, func(w io.Writer) { fmt.Fprintln(w, result["message"]) })
	return nil
}
