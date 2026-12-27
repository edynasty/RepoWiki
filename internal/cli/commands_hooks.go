package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/flock"
	"github.com/edynasty/RepoWiki/internal/generate"
	"github.com/edynasty/RepoWiki/internal/gitx"
	"github.com/edynasty/RepoWiki/internal/hooks"
	"github.com/edynasty/RepoWiki/internal/merge"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/project"
	wikisync "github.com/edynasty/RepoWiki/internal/sync"
	"github.com/edynasty/RepoWiki/internal/userconfig"
)

// Environment variables of the hook machinery.
const (
	// envHookActive is set for everything a hook starts, so nothing it runs
	// can trigger RepoWiki hooks again.
	envHookActive = "RWIKI_HOOK_ACTIVE"
	// envHookDisable turns the hooks off for one command
	// (RWIKI_HOOK_DISABLE=1 git rebase ...).
	envHookDisable = "RWIKI_HOOK_DISABLE"
	// envAutoDelay overrides the auto updater's debounce delay (a Go
	// duration, for tests and impatient users).
	envAutoDelay = "RWIKI_AUTO_DELAY"
)

const defaultAutoDelay = 5 * time.Second

func cmdHooks(ctx context.Context, env *Env, args []string) error {
	f := newFlags("hooks", 1, 1)
	mode := f.String("mode", hooks.ModeLazy, "install: lazy (record changes) or auto (also start a bounded background update)")
	branches := f.String("branches", "__unset__", "install: comma-separated branch names or globs to allow (e.g. main,master,release/*; empty clears filter)")
	force := f.Bool("force", "install into a hooks directory inside the work tree (core.hooksPath); lazy mode only")
	pos, err := f.Parse(args)
	if err != nil {
		return err
	}
	eng, err := openEngine(ctx, env)
	if err != nil {
		return err
	}
	defer eng.Close()
	if eng.P.Git == nil {
		return &engine.Error{Code: engine.CodeInvalidInput, Msg: "git hooks need a git repository",
			Hint: "without git, freshness is still checked on every query; run 'rwiki status' or 'rwiki update' when you like"}
	}
	rel := eng.P.RelRoot()
	if rel == "" {
		rel = "."
	}
	var st *hooks.State
	setBranches := *branches != "__unset__"
	if pos[0] != "install" && (*mode != hooks.ModeLazy || *force || setBranches) {
		return usagef("hooks %s: --mode, --branches and --force apply to install only", pos[0])
	}
	switch pos[0] {
	case "install":
		if err := eng.P.Require(); err != nil {
			return err
		}
		if *mode == hooks.ModeAuto {
			cfg, cfgPath, err := loadUserConfig()
			if err != nil {
				return err
			}
			if cfg.EffectiveDefault() == "" {
				return &engine.Error{Code: engine.CodeNoExecutor, Msg: "auto mode needs a default executor",
					Hint: "set 'default_executor' (and a budget) in " + cfgPath + "; auto updates run it after commits, merges, checkouts and rebases"}
			}
		}
		var parsedBranches []string
		if setBranches {
			parsedBranches = hooks.ParseBranches(*branches)
		}
		st, err = hooks.Install(ctx, eng.P.Git, hooks.InstallOptions{
			Mode:        *mode,
			Project:     rel,
			Binary:      hooks.Binary(),
			Force:       *force,
			Branches:    parsedBranches,
			SetBranches: setBranches,
		})
		if err != nil {
			code := engine.CodeInternal
			hint := ""
			switch {
			case errors.Is(err, hooks.ErrAutoSharedHooksDir):
				code = engine.CodeConflict
				hint = "install lazy mode there (--force for a directory inside the work tree) or call 'rwiki hook <event>' from your hook manager; auto mode runs only in the repository's own hooks directory"
			case errors.Is(err, hooks.ErrSharedHooksDir):
				code = engine.CodeConflict
				hint = "pass --force to add the lazy block there anyway, or call 'rwiki hook <event>' from your hook manager"
			case errors.Is(err, hooks.ErrForeignHook):
				code = engine.CodeConflict
			}
			return &engine.Error{Code: code, Msg: err.Error(), Hint: hint}
		}
	case "uninstall":
		if st, err = hooks.Uninstall(ctx, eng.P.Git); err != nil {
			return err
		}
	case "status":
		if st, err = hooks.Inspect(ctx, eng.P.Git); err != nil {
			return err
		}
	case "trigger":
		if err := eng.P.Require(); err != nil {
			return err
		}
		if st, err = hooks.Inspect(ctx, eng.P.Git); err != nil {
			return err
		}
		if !hooks.AutoUpdateConfigured(ctx, eng.P.Git) {
			return &engine.Error{
				Code: engine.CodeInvalidInput,
				Msg:  "auto-update is not enabled for this repository",
				Hint: "run 'rwiki hooks install --mode auto' first to authorize background updates",
			}
		}
		cfg, cfgPath, err := loadUserConfig()
		if err != nil {
			return err
		}
		if cfg.EffectiveDefault() == "" {
			return &engine.Error{
				Code: engine.CodeNoExecutor,
				Msg:  "auto-update trigger needs a default executor",
				Hint: "set 'default_executor' in " + cfgPath,
			}
		}
		j := hooks.Journal{Dir: eng.P.StateDir()}
		ev := hooks.Event{
			Event:  "manual-trigger",
			Head:   eng.P.Git.Head(ctx),
			Branch: eng.P.Git.Branch(ctx),
			Detail: "manual-" + time.Now().UTC().Format("150405.000"),
		}
		recorded, _, err := j.Record(ev)
		if err != nil {
			return err
		}
		alreadyRunning := autoRunning(j)
		triggered := false
		if !alreadyRunning {
			spawnAutoWithDelay(env, eng.P.Root, "500ms")
			triggered = true
		}
		pending, _, _ := j.Pending()
		events, _ := j.Events(50)
		autoHist, _ := j.AutoHistory(30)
		sum := hooks.Summarize(st, rel, j)
		out := map[string]any{
			"action":               "trigger",
			"triggered":            triggered,
			"alreadyRunning":       alreadyRunning,
			"event":                recorded,
			"hooks":                st,
			"summary":              sum,
			"pendingEvents":        len(pending),
			"autoRunning":          alreadyRunning || triggered,
			"autoUpdateConfigured": true,
			"stateDir":             eng.P.StateDir(),
			"events":               events,
			"autoHistory":          autoHist,
			"logTail":              j.LogTail(80, 24<<10),
		}
		output(env, out, func(w io.Writer) {
			if alreadyRunning {
				fmt.Fprintln(w, "Recorded manual-trigger event; an automatic updater is already running and will pick it up.")
			} else {
				fmt.Fprintf(w, "Triggered detached automatic update (log: %s).\n", j.LogPath())
			}
		})
		return nil
	default:
		return usagef("hooks: want install, uninstall, status or trigger, got %q", pos[0])
	}
	j := hooks.Journal{Dir: eng.P.StateDir()}
	pending, _, _ := j.Pending()
	events, _ := j.Events(50)
	autoHist, _ := j.AutoHistory(30)
	sum := hooks.Summarize(st, rel, j)
	out := map[string]any{
		"action":               pos[0],
		"hooks":                st,
		"branches":             st.Branches,
		"summary":              sum,
		"pendingEvents":        len(pending),
		"autoRunning":          autoRunning(j),
		"autoUpdateConfigured": hooks.AutoUpdateConfigured(ctx, eng.P.Git),
		"stateDir":             eng.P.StateDir(),
		"events":               events,
		"autoHistory":          autoHist,
		"logTail":              j.LogTail(80, 24<<10),
	}
	output(env, out, func(w io.Writer) {
		fmt.Fprintf(w, "hooks directory: %s\n", st.Dir)
		for _, h := range st.Hooks {
			state := "not installed"
			if h.Installed {
				state = "installed (" + h.Mode + ")"
				if !h.Executable {
					state += ", NOT EXECUTABLE"
				}
			}
			extra := ""
			if h.Other {
				extra = "  (other hook content kept)"
			}
			fmt.Fprintf(w, "  %-14s %s%s\n", h.Event, state, extra)
		}
		fmt.Fprintln(w, sum.Line())
		if len(pending) > 0 {
			fmt.Fprintf(w, "recorded changes since the last update: %d\n", len(pending))
		}
		switch {
		case pos[0] == "install" && *mode == hooks.ModeAuto:
			fmt.Fprintln(w, "Auto mode: after git changes a detached 'rwiki update' runs with your default executor and budget.")
			fmt.Fprintf(w, "Its log: %s\n", j.LogPath())
		case pos[0] == "install":
			fmt.Fprintln(w, "Lazy mode: hooks only record changes; run 'rwiki update' (or let your agent) when knowledge is needed.")
		}
	})
	return nil
}

// statusHooks adds the hook summary and pending events to a status report.
func statusHooks(ctx context.Context, eng *engine.Engine, res *engine.StatusResult) {
	j := hooks.Journal{Dir: eng.P.StateDir()}
	if pending, _, err := j.Pending(); err == nil {
		res.Pending = len(pending)
	}
	if eng.P.Git == nil {
		return
	}
	st, err := hooks.Inspect(ctx, eng.P.Git)
	if err != nil {
		return
	}
	rel := eng.P.RelRoot()
	if rel == "" {
		rel = "."
	}
	res.Hooks = hooks.Summarize(st, rel, j)
}

// cmdHookEvent is what an installed hook runs. It must be fast, silent and
// never fail the git operation (the hook block ignores its exit status as
// well), so errors are swallowed after a best effort.
func cmdHookEvent(ctx context.Context, env *Env, args []string) error {
	if len(args) == 0 {
		return usagef("hook: missing event")
	}
	event, rest := args[0], args[1:]
	var projects []string
	var gitArgs []string
	for i := 0; i < len(rest); i++ {
		switch a := rest[i]; {
		case a == "--":
			gitArgs = rest[i+1:]
			i = len(rest)
		case a == "--mode" && i+1 < len(rest):
			// The mode string is repository content (hook files, hook
			// managers). It is advisory only: the local git config below
			// decides whether an update may spend quota.
			i++
		case a == "--project" && i+1 < len(rest):
			projects = append(projects, rest[i+1])
			i++
		default:
			gitArgs = append(gitArgs, a)
		}
	}
	if event == "auto-update" {
		return autoUpdate(ctx, env, projects)
	}
	if os.Getenv(envHookDisable) != "" {
		return nil
	}
	if len(projects) == 0 {
		projects = []string{"."}
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	repo, err := gitx.Find(ctx, env.Dir)
	if err != nil {
		return nil
	}
	ev, ok := describeEvent(ctx, repo, event, gitArgs)
	if !ok {
		return nil
	}
	// Branch-scoped hook filtering: ignore non-matching branches (e.g. feature/*)
	// so feature branch work never triggers noisy background updates.
	if allowed := hooks.ConfiguredBranches(ctx, repo); len(allowed) > 0 && !hooks.MatchBranch(ev.Branch, allowed) {
		return nil
	}
	// Auto updates run only when this repository's local git config says so;
	// local config is never committed, so a hook file from the repository
	// cannot make anyone spend model quota.
	auto := hooks.AutoUpdateConfigured(ctx, repo)
	var autoRoots []string
	for _, rel := range projects {
		want := filepath.Join(repo.Top, filepath.FromSlash(rel))
		p, err := project.Discover(ctx, want)
		if err != nil || !p.Initialized || !sameDir(p.Root, want) {
			continue
		}
		// Skip wiki-only commits so committing updated .rwiki/ files never loops.
		if ev.Event == "post-commit" && ev.Head != "" && repo.CommitOnlyTouchesWiki(ctx, ev.Head, p.RelRoot()) {
			continue
		}
		evCopy := ev
		if evCopy.Head != "" {
			if tree, tErr := repo.SourceTreeHash(ctx, evCopy.Head, p.RelRoot()); tErr == nil {
				evCopy.SourceTree = tree
			}
		}
		j := hooks.Journal{Dir: p.StateDir()}
		if _, _, err := j.Record(evCopy); err != nil {
			fmt.Fprintln(env.Stderr, "rwiki hook:", err)
			continue
		}
		if auto && !autoRunning(j) {
			autoRoots = append(autoRoots, p.Root)
		}
	}
	for _, root := range autoRoots {
		spawnAuto(env, root)
	}
	return nil
}

// describeEvent turns a hook invocation into an event; ok is false for
// invocations that change nothing RepoWiki cares about.
func describeEvent(ctx context.Context, repo *gitx.Repo, event string, args []string) (hooks.Event, bool) {
	ev := hooks.Event{Event: event}
	arg := func(i int) string {
		if i < len(args) {
			return args[i]
		}
		return ""
	}
	switch event {
	case "post-checkout":
		// prev, new, flag (1 = branch checkout, 0 = file checkout).
		if arg(2) == "0" || arg(0) == arg(1) {
			return ev, false
		}
		ev.Prev, ev.Head = arg(0), arg(1)
	case "post-commit":
		// The commits of a rebase are reported once, by post-rewrite.
		for _, d := range []string{"rebase-merge", "rebase-apply"} {
			if _, err := os.Stat(filepath.Join(repo.GitDir, d)); err == nil {
				return ev, false
			}
		}
		ev.Head = repo.Head(ctx)
	case "post-merge":
		ev.Head = repo.Head(ctx)
		if arg(0) == "1" {
			ev.Detail = "squash"
		}
	case "post-rewrite":
		ev.Head = repo.Head(ctx)
		ev.Detail = arg(0)
	default:
		return ev, false
	}
	ev.Branch = repo.Branch(ctx)
	return ev, true
}

func sameDir(a, b string) bool {
	if ra, err := filepath.EvalSymlinks(a); err == nil {
		a = ra
	}
	if rb, err := filepath.EvalSymlinks(b); err == nil {
		b = rb
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// autoRunning reports whether an automatic updater holds the project's
// lock; it will pick up the new event before it exits.
func autoRunning(j hooks.Journal) bool {
	l, ok, err := flock.TryLock(j.AutoLockPath())
	if err != nil {
		return false
	}
	if ok {
		l.Unlock()
		return false
	}
	return true
}

func spawnAuto(env *Env, root string) {
	spawnAutoWithDelay(env, root, "")
}

func spawnAutoWithDelay(env *Env, root, delayOverride string) {
	self, err := os.Executable()
	if err != nil {
		return
	}
	p, err := project.Discover(context.Background(), root)
	if err != nil {
		return
	}
	j := hooks.Journal{Dir: p.StateDir()}
	childEnv := augmentEnvPath(autoEnviron(os.Environ()))
	if delayOverride != "" && os.Getenv(envAutoDelay) == "" {
		childEnv = append(childEnv, envAutoDelay+"="+delayOverride)
	}
	if err := hooks.Spawn(self, []string{"hook", "auto-update", "--project", root}, childEnv, root, j.LogPath()); err != nil {
		fmt.Fprintln(env.Stderr, "rwiki hook:", err)
	}
}

// autoEnviron is the environment of the detached updater: git's hook
// location variables (GIT_DIR, GIT_INDEX_FILE, ...) would make every git call
// inside it resolve the wrong work tree and ignore the top-level .gitignore.
func autoEnviron(base []string) []string {
	return append(gitx.StripLocation(base), envHookActive+"=1")
}

// augmentEnvPath appends common user bin directories to PATH so detached
// updates spawned by GUI Git clients still find agent CLIs (omp, agy, codex,
// claude, etc.).
func augmentEnvPath(env []string) []string {
	extraDirs := commonUserBinDirs()
	if len(extraDirs) == 0 {
		return env
	}
	out := make([]string, len(env))
	copy(out, env)
	foundPath := false
	for i, kv := range out {
		if strings.HasPrefix(kv, "PATH=") {
			out[i] = "PATH=" + augmentPath(strings.TrimPrefix(kv, "PATH="), extraDirs)
			foundPath = true
			break
		}
	}
	if !foundPath {
		out = append(out, "PATH="+strings.Join(extraDirs, string(os.PathListSeparator)))
	}
	return out
}

func commonUserBinDirs() []string {
	var dirs []string
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		dirs = append(dirs,
			filepath.Join(home, ".local", "bin"),
			filepath.Join(home, "go", "bin"),
			filepath.Join(home, ".bun", "bin"),
			filepath.Join(home, ".cargo", "bin"),
		)
	}
	dirs = append(dirs, "/opt/homebrew/bin", "/usr/local/bin")
	var existing []string
	for _, d := range dirs {
		if info, err := os.Stat(d); err == nil && info.IsDir() {
			existing = append(existing, d)
		}
	}
	return existing
}

func augmentPath(current string, extra []string) string {
	seen := make(map[string]bool)
	var parts []string
	for _, p := range filepath.SplitList(current) {
		if p == "" {
			continue
		}
		if !seen[p] {
			seen[p] = true
			parts = append(parts, p)
		}
	}
	for _, d := range extra {
		if !seen[d] {
			seen[d] = true
			parts = append(parts, d)
		}
	}
	return strings.Join(parts, string(os.PathListSeparator))
}

// autoUpdate is the detached updater started by auto-mode hooks. It waits a
// moment so bursts of git operations coalesce, then runs bounded updates
// until no unhandled event is left (at most a few rounds), recording each
// outcome for 'rwiki status'.
func autoUpdate(ctx context.Context, env *Env, roots []string) error {
	if len(roots) != 1 {
		return usagef("hook auto-update: want exactly one --project")
	}
	root := roots[0]
	p, err := project.Discover(ctx, root)
	if err != nil {
		return err
	}
	if !p.Initialized {
		return project.ErrNotInitialized
	}
	// 'rwiki hook auto-update' can be called directly by repository
	// content (a committed hook-manager file). The local git config, which
	// is never committed, is the only thing that may authorise spending
	// model quota here.
	if p.Git == nil || !hooks.AutoUpdateConfigured(ctx, p.Git) {
		return nil
	}
	j := hooks.Journal{Dir: p.StateDir()}
	lock, ok, err := flock.TryLock(j.AutoLockPath())
	if err != nil {
		return err
	}
	if !ok {
		return nil // another updater is running and will see our event
	}
	defer func() {
		if lock != nil {
			lock.Unlock()
		}
	}()
	// Clean up any detached auto-update worktrees left over from a killed run
	// now that we hold the exclusive auto.lock for this project.
	p.Git.PruneDetachedWorktrees(ctx, filepath.Join(p.StateDir(), "auto-worktrees"))

	delay := defaultAutoDelay
	if d, err := time.ParseDuration(os.Getenv(envAutoDelay)); err == nil {
		delay = d
	}
	var lastSeen int64
	ok = true
	for round := 0; round < 5; round++ {
		if err := sleepCtx(ctx, delay); err != nil {
			break
		}
		pending, _, err := j.Pending()
		if err != nil {
			return err
		}
		if len(pending) == 0 {
			break
		}
		lastSeen = j.LastSeq()
		var triggerEv *hooks.Event
		if len(pending) > 0 {
			evCopy := pending[len(pending)-1]
			triggerEv = &evCopy
		}
		res := runAutoOnce(ctx, env, root, lastSeen, triggerEv, j)
		if err := j.SaveAuto(res); err != nil {
			return fmt.Errorf("save automatic update result: %w", err)
		}
		fmt.Fprintf(env.Stdout, "auto update: ok=%v published=%d failed=%d stopped=%q error=%q\n", res.OK, res.Published, res.Failed, res.Stopped, res.Error)
		ok = res.OK
		// Stop when no newer git events arrived or when setup/executor failed
		// fatally (e.g. invalid config or missing binary). If a task-level
		// failure occurred while a newer event arrived, continue to handle the
		// newer commit in the next coalesced round (capped at 5 rounds).
		if res.Error != "" || j.LastSeq() == lastSeen {
			break
		}
	}
	lock.Unlock()
	lock = nil
	// An event recorded after our last check but while we still held the
	// lock started no updater; start one for it.
	if ok && j.LastSeq() > lastSeen && lastSeen > 0 {
		spawnAuto(env, root)
	}
	return nil
}

func runAutoOnce(ctx context.Context, env *Env, root string, seq int64, triggerEv *hooks.Event, j hooks.Journal) hooks.AutoResult {
	start := time.Now()
	res := hooks.AutoResult{Time: start.UTC()}
	if triggerEv != nil {
		res.TriggerEvent = triggerEv.Event
		res.Head = triggerEv.Head
		res.Branch = triggerEv.Branch
	}
	finish := func() hooks.AutoResult {
		res.DurationSeconds = math.Round(time.Since(start).Seconds()*10) / 10
		return res
	}
	fail := func(err error) hooks.AutoResult {
		res.Error = err.Error()
		return finish()
	}
	cfg, cfgPath, err := loadUserConfig()
	if err != nil {
		return fail(err)
	}
	if cfg.EffectiveDefault() == "" {
		return fail(errors.New("no default executor configured"))
	}
	res.Executor = cfg.EffectiveDefault()
	for wait := 0; ; wait++ {
		rep, snapHead, snapBranch, err := runAutoAttempt(ctx, root, cfg, cfgPath, triggerEv)
		if res.Head == "" && snapHead != "" {
			res.Head = snapHead
		}
		if res.Branch == "" && snapBranch != "" {
			res.Branch = snapBranch
		}
		if errors.Is(err, generate.ErrRunActive) && wait < 40 {
			// A manual run is in progress; wait for it rather than skip.
			if sleepCtx(ctx, 15*time.Second) != nil {
				return fail(err)
			}
			continue
		}
		if err != nil {
			return fail(err)
		}
		res.Run, res.Published, res.Failed, res.Stopped = rep.Run, rep.Published, rep.Failed+rep.Rejected, rep.Stopped
		if rep.CatalogNote != "" {
			fmt.Fprintf(env.Stdout, "auto update: catalog evolution note: %s\n", rep.CatalogNote)
		}
		if rep.Executor != "" {
			res.Executor = rep.Executor
		}
		if rep.ObservedModel != "" {
			res.Model = rep.ObservedModel
		} else if rep.RequestedModel != "" {
			res.Model = rep.RequestedModel
		}
		for _, task := range rep.Tasks {
			if task.Status == "failed" || task.Status == "rejected" {
				msg := task.ID
				if task.Error != "" {
					msg += ": " + task.Error
				} else if task.ErrorCode != "" {
					msg += ": " + task.ErrorCode
				}
				res.FailedTasks = append(res.FailedTasks, msg)
			}
		}
		res.OK = rep.Failed == 0 && rep.Rejected == 0 && rep.Stopped == ""
		if res.OK {
			markHead := snapHead
			if markHead == "" {
				markHead = res.Head
			}
			if err := j.MarkUpdated(seq, markHead, "auto"); err != nil {
				res.OK = false
				res.Error = fmt.Sprintf("record completed automatic update: %v", err)
			}
		}
		return finish()
	}
}

func runAutoAttempt(ctx context.Context, root string, cfg *userconfig.Config, cfgPath string, triggerEv *hooks.Event) (rep *generate.Report, head, branch string, err error) {
	pinnedHead, pinnedBranch := "", ""
	if triggerEv != nil {
		pinnedHead = strings.TrimSpace(triggerEv.Head)
		pinnedBranch = strings.TrimSpace(triggerEv.Branch)
	}
	eng, head, branch, cleanup, err := openAutoEngineForCommit(ctx, root, pinnedHead, pinnedBranch)
	if err != nil {
		return nil, head, branch, err
	}
	defer cleanup()

	syncCfg := wikisync.LoadEffectiveConfig(ctx, eng.P)
	forceIDs := merge.ForceRegenerateIDs(eng.P.StateDir())

	// Prevent an older background task from overwriting a newer Wiki version:
	// if manifest.json already tracks a newer commit (same tree or descendant)
	// and there are no forced-regeneration entries, skip cleanly.
	if eng.P.Git != nil && head != "" && len(forceIDs) == 0 {
		if m, mErr := wikisync.ReadManifest(wikisync.ManifestPath(eng.P.StoreDir())); mErr == nil && m != nil && m.Source.Commit != "" {
			if m.Source.Commit != head && eng.P.Git.CommitExists(ctx, m.Source.Commit) && eng.P.Git.IsAncestor(ctx, head, m.Source.Commit) {
				return &generate.Report{Operation: "auto-update", Started: time.Now().UTC()}, head, branch, nil
			}
		}
	}

	exec, err := buildExecutor(eng, cfg, cfgPath, runFlags{})
	if err != nil {
		return nil, head, branch, err
	}
	obsStore := observe.NewStore(eng.P.StateDir())
	obsStore.SetPortableDir(eng.P.StoreDir())
	obsStore.SetPortableAuthoritative(eng.P.Config.SyncEnabled())
	hasSavedCatalog := false
	if saved, rErr := obsStore.ReadCatalog(); rErr == nil && saved != nil && saved.Complete && saved.Language == eng.P.Config.Language && len(saved.Nodes) > 0 {
		hasSavedCatalog = true
	}
	actions := map[string]bool{plan.ActionRefresh: true, plan.ActionExtend: true}
	if hasSavedCatalog && syncCfg.AutoEvolve {
		actions[plan.ActionCreate] = true
	}
	opts := generate.Options{
		Executor:           exec,
		Operation:          "auto-update",
		Concurrency:        cfg.Concurrency,
		Actions:            actions,
		ProgressiveCatalog: hasSavedCatalog,
		EvolveCatalog:      hasSavedCatalog && syncCfg.AutoEvolve,
		CreateOnlyEvolved:  true,
		ForceIDs:           forceIDs,
		PriceOverrides:     cfg.Pricing,
	}
	switch e := exec.(type) {
	case *generate.ModelExecutor:
		opts.PriceRoute = e.Client.PriceRoute()
	case *generate.AgentExecutor:
		opts.PriceRoute = e.PriceRoute
		opts.Subscription = e.Subscription
	}
	rep, err = generate.Run(ctx, eng, opts)
	if err == nil && rep != nil && rep.Failed == 0 && rep.Rejected == 0 && rep.Stopped == "" {
		if len(forceIDs) > 0 {
			var doneIDs []string
			for _, tr := range rep.Tasks {
				if tr.Status == generate.StatusPublished || tr.Status == generate.StatusUnchanged {
					doneIDs = append(doneIDs, tr.ID)
				}
			}
			_ = merge.RemoveForceRegenerate(eng.P.StateDir(), doneIDs)
		}
		if rep.Published > 0 || len(forceIDs) > 0 {
			_, _ = wikisync.RefreshManifest(ctx, eng)
		}
		// Auto-push when this machine is explicitly authorized as publisher with autoPush
		// and the captured source branch satisfies the branch allowlist.
		if rep.Published > 0 && syncCfg.Role == wikisync.RolePublisher && syncCfg.AutoPush &&
			syncCfg.Mode != wikisync.ModeLocal && hooks.MatchBranch(branch, syncCfg.HookBranches) {
			if syncCfg.Mode == wikisync.ModeGitBranch || (syncCfg.Mode == wikisync.ModeInRepo && syncCfg.AutoCommitInRepo) {
				if mainEng, mErr := engine.Open(ctx, root); mErr == nil {
					_, _ = wikisync.Push(ctx, mainEng, wikisync.PushOptions{})
					_ = mainEng.Close()
				}
			}
		}
	}
	return rep, head, branch, err
}

// openAutoEngine opens an engine pinned to a temporary detached git worktree
// at HEAD.
func openAutoEngine(ctx context.Context, root string) (*engine.Engine, string, string, func(), error) {
	return openAutoEngineForCommit(ctx, root, "", "")
}

// openAutoEngineForCommit pins the temporary detached worktree to pinnedHead
// (captured at hook trigger time) when available, falling back to current HEAD,
// so switching branches immediately after `git merge` cannot hijack an in-flight
// background update.
func openAutoEngineForCommit(ctx context.Context, root, pinnedHead, pinnedBranch string) (*engine.Engine, string, string, func(), error) {
	mainProj, err := project.Discover(ctx, root)
	if err != nil {
		return nil, "", "", nil, err
	}
	var head, branch string
	if mainProj.Git != nil {
		if pinnedHead != "" && mainProj.Git.CommitExists(ctx, pinnedHead) {
			head = pinnedHead
			branch = pinnedBranch
			if branch == "" {
				branch = mainProj.Git.Branch(ctx)
			}
		} else {
			head = mainProj.Git.Head(ctx)
			branch = mainProj.Git.Branch(ctx)
		}
	}
	if mainProj.Git != nil && head != "" {
		wtBase := filepath.Join(mainProj.StateDir(), "auto-worktrees")
		if mkErr := os.MkdirAll(wtBase, 0o700); mkErr == nil {
			if slotDir, tmpErr := os.MkdirTemp(wtBase, "wt-*"); tmpErr == nil {
				treeDir := filepath.Join(slotDir, "tree")
				if wtRepo, wtErr := mainProj.Git.AddDetachedWorktree(ctx, treeDir, head); wtErr == nil {
					wtRoot := wtRepo.Top
					if rel := mainProj.RelRoot(); rel != "" {
						wtRoot = filepath.Join(wtRepo.Top, filepath.FromSlash(rel))
					}
					if info, stErr := os.Stat(wtRoot); stErr == nil && info.IsDir() {
						wtProj := &project.Project{
							Root:             wtRoot,
							Git:              wtRepo,
							Config:           mainProj.Config,
							Initialized:      mainProj.Initialized,
							Home:             mainProj.Home,
							StateDirOverride: mainProj.StateDir(),
							StoreDirOverride: mainProj.Dir(),
							CacheKeyRoot:     mainProj.Root,
							BranchOverride:   branch,
						}
						if wtEng, openErr := engine.OpenProject(wtProj); openErr == nil {
							cleanup := func() {
								wtEng.Close()
								_ = mainProj.Git.RemoveWorktree(ctx, treeDir)
								_ = os.RemoveAll(slotDir)
							}
							return wtEng, head, branch, cleanup, nil
						}
					}
					_ = mainProj.Git.RemoveWorktree(ctx, treeDir)
				}
				_ = os.RemoveAll(slotDir)
			}
		}
	}
	eng, err := engine.OpenProject(mainProj)
	if err != nil {
		return nil, head, branch, nil, err
	}
	return eng, head, branch, func() { eng.Close() }, nil
}

func headOf(ctx context.Context, eng *engine.Engine) string {
	if eng.P.Git == nil {
		return ""
	}
	return eng.P.Git.Head(ctx)
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// markRunComplete records that a complete manual run covered the journal up
// to seq. Partial runs (--only, --max-tasks) and failed runs do not.
func markRunComplete(ctx context.Context, eng *engine.Engine, op string, seq int64, rep *generate.Report, rf runFlags) {
	if rep.DryRun || rep.Failed > 0 || rep.Rejected > 0 || rep.Stopped != "" || len(rf.only) > 0 || rf.maxTasks > 0 {
		return
	}
	_ = hooks.Journal{Dir: eng.P.StateDir()}.MarkUpdated(seq, headOf(ctx, eng), op)
}
