package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/generate"
	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/project"
)

func renderCacheAndCostLines(w io.Writer, rep *generate.Report) {
	if rep == nil {
		return
	}
	s := rep.Stats
	switch s.CacheTelemetry {
	case llm.CacheTelemetryMeasured, llm.CacheTelemetryPartial:
		overall := formatOptPct(s.OverallCacheHitRate)
		measured := formatOptPct(s.MeasuredCacheHitRate)
		cold := formatOptPct(s.ColdCacheHitRate)
		hot := formatOptPct(s.HotCacheHitRate)
		extra := ""
		if s.CacheWriteTokens > 0 {
			extra += fmt.Sprintf(", cache_write=%d", s.CacheWriteTokens)
		}
		if s.ReasoningTokens > 0 {
			extra += fmt.Sprintf(", reasoning=%d", s.ReasoningTokens)
		}
		if s.EpochResets > 0 {
			extra += fmt.Sprintf(", epoch_resets=%d", s.EpochResets)
		}
		fmt.Fprintf(w, "cache: full_run=%s, measured_subset=%s (cold=%s, hot=%s, telemetry=%s, request_coverage=%.2f%%, input_coverage=%s, uncached=%d%s)\n",
			overall, measured, cold, hot, s.CacheTelemetry, s.CacheTelemetryCoverage, formatOptPct(s.CacheInputTokenCoverage), s.UncachedInputTokens, extra)
	case llm.CacheTelemetryUnmeasured:
		fmt.Fprintf(w, "cache: unmeasured (provider/CLI reported no cache telemetry)\n")
	}
	if rep.Cost != nil {
		switch rep.Cost.Basis {
		case observe.CostReference, observe.CostConservativeEstimate, observe.CostConfirmedBilling:
			writePart := ""
			if rep.Cost.CacheWriteCost > 0 {
				writePart = fmt.Sprintf(", cache_write=$%.4f", rep.Cost.CacheWriteCost)
			}
			fmt.Fprintf(w, "cost: %.4f %s (%s%s; net_cache_savings=%.4f)\n",
				rep.Cost.TotalCost, rep.Cost.Currency, rep.Cost.Basis, writePart, rep.Cost.NetCacheSavings)
		case observe.CostSubscription:
			fmt.Fprintf(w, "cost: subscription quota (%s)\n", rep.Cost.Note)
		case observe.CostUnmeasured:
			if rep.Cost.Note != "" {
				fmt.Fprintf(w, "cost: unmeasured (%s)\n", rep.Cost.Note)
			}
		}
	}
}

func formatOptPct(p *float64) string {
	if p == nil {
		return "n/a"
	}
	return fmt.Sprintf("%.2f%%", *p)
}

// Run history is independent of the knowledge engine: opening the engine
// can recover pending publication transactions and create state directories.
func openRunHistory(ctx context.Context, env *Env) (*observe.Store, error) {
	p, err := project.Discover(ctx, env.Dir)
	if err != nil {
		return nil, err
	}
	if err := p.Require(); err != nil {
		return nil, err
	}
	st := observe.NewWorktreeStore(p.Home, filepath.Base(p.StateDir()))
	st.SetPortableDir(p.StoreDir())
	st.SetPortableAuthoritative(p.Config.SyncEnabled())
	return st, nil
}

// cmdRuns implements the read-only `rwiki runs` command family:
//   - rwiki runs [list] [--limit N]
//   - rwiki runs show [latest|<run-id>]
//   - rwiki runs watch [latest|<run-id>] [--output auto|plain|jsonl] [--interval MS]
func cmdRuns(ctx context.Context, env *Env, args []string) error {
	sub := "list"
	rest := args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub = args[0]
		rest = args[1:]
	}
	switch sub {
	case "list":
		return cmdRunsList(ctx, env, rest)
	case "show":
		return cmdRunsShow(ctx, env, rest)
	case "watch":
		return cmdRunsWatch(ctx, env, rest)
	case "-h", "--help":
		f := newFlags("runs", 0, 2)
		return f.helpErr()
	default:
		return usagef("runs: unknown subcommand %q (want list, show, or watch)", sub)
	}
}

func cmdRunsList(ctx context.Context, env *Env, args []string) error {
	f := newFlags("runs", 0, 0)
	limit := f.Int("limit", 20, "maximum number of recent runs to display")
	if _, err := f.Parse(args); err != nil {
		return err
	}
	st, err := openRunHistory(ctx, env)
	if err != nil {
		return err
	}
	list, err := st.List()
	if err != nil {
		return err
	}
	if *limit > 0 && len(list) > *limit {
		list = list[:*limit]
	}
	metas := make([]*observe.RunMeta, 0, len(list))
	for i := range list {
		metas = append(metas, list[i].Meta)
	}
	active := st.ActiveDescription()
	if env.JSON {
		return outputResult(env, map[string]any{"active": active, "runs": metas})
	}
	return observerOutputError(env, printRunList(env.Stdout, active, metas))
}

func printRunList(w io.Writer, active string, metas []*observe.RunMeta) error {
	var b strings.Builder
	if active != "" {
		fmt.Fprintf(&b, "active: %s\n", active)
	}
	if len(metas) == 0 {
		fmt.Fprintln(&b, "No runs recorded for this project.")
		_, err := io.WriteString(w, b.String())
		return err
	}
	fmt.Fprintf(&b, "%-24s %-11s %-9s %-18s %-8s %-10s %s\n", "RUN", "STATUS", "OP", "EXECUTOR", "TASKS", "CACHE HIT", "DURATION")
	for _, m := range metas {
		cacheStr := "unmeasured"
		if m.CacheHitRate != nil {
			cacheStr = fmt.Sprintf("%.1f%%", *m.CacheHitRate)
		}
		tasksStr := fmt.Sprintf("%d/%d", m.Published+m.Unchanged, m.Planned)
		fmt.Fprintf(&b, "%-24s %-11s %-9s %s %-8s %-10s %.1fs\n",
			m.RunID, m.Status, orDash(observe.SafeLabel(m.Operation)), textColumn(orDash(m.Executor), 18), tasksStr, cacheStr, m.Seconds)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func cmdRunsShow(ctx context.Context, env *Env, args []string) error {
	f := newFlags("runs", 0, 1)
	pos, err := f.Parse(args)
	if err != nil {
		return err
	}
	target := "latest"
	if len(pos) == 1 {
		target = pos[0]
	}
	st, err := openRunHistory(ctx, env)
	if err != nil {
		return err
	}
	rec, err := st.Resolve(target)
	if errors.Is(err, fs.ErrNotExist) {
		return &engine.Error{Code: engine.CodeNotFound, Msg: fmt.Sprintf("run %q not found", target)}
	}
	if err != nil {
		return err
	}

	rep := generate.ReadRunReport(rec)
	if rep != nil {
		rep.Evidence = rec.Meta.Evidence
	}
	var diag *observe.JSONLDiagnostics
	if rec.EventsPath != "" {
		log, err := st.OpenEvents(*rec)
		if err != nil {
			return err
		}
		defer log.Close()
		d, err := log.Read(rec.Meta.Status != "running", nil)
		if err != nil {
			return err
		}
		diag = &d
	}

	if env.JSON {
		out := map[string]any{
			"runId":  rec.ID,
			"meta":   rec.Meta,
			"legacy": rec.Legacy,
		}
		if rep != nil {
			out["report"] = rep
		}
		if diag != nil {
			out["eventsDiagnostics"] = diag
		}
		return outputResult(env, out)
	}

	w := &outputWriter{Writer: env.Stdout}
	if rep != nil {
		renderRun(w, rep)
		if rep.Breakdown != nil && len(rep.Breakdown.Workers) > 0 {
			fmt.Fprintln(w, "\nworkers:")
			for _, ws := range rep.Breakdown.Workers {
				fmt.Fprintf(w, "  %-4s reqs=%d prompt=%d cached=%d hit=%s tools=%d\n",
					observe.SafeLabel(ws.ID), ws.Requests, ws.PromptTokens, ws.CachedTokens, formatOptPct(ws.OverallCacheHitRate), ws.ToolCalls)
			}
		}
	} else if rec.Meta != nil {
		m := rec.Meta
		fmt.Fprintf(w, "run %s (%s, %s): status=%s planned=%d started=%s\n",
			m.RunID, observe.SafeLabel(m.Operation), m.Executor, m.Status, m.Planned, m.Started.Format(time.RFC3339))
	}
	if diag != nil {
		fmt.Fprintf(w, "events: %d valid", diag.ValidLines)
		if diag.CorruptLines > 0 {
			fmt.Fprintf(w, ", %d corrupt lines %v", diag.CorruptLines, diag.CorruptLineNumbers)
		}
		if diag.Truncated {
			fmt.Fprint(w, " [truncated at size cap]")
		}
		if diag.MissingEvents > 0 {
			fmt.Fprintf(w, ", %d missing events", diag.MissingEvents)
		}
		if rec.Meta.Status != "running" && !diag.TerminalSeen {
			fmt.Fprint(w, " [terminal event missing]")
		}
		fmt.Fprintln(w)
	}
	return observerOutputError(env, w.err)
}

func cmdRunsWatch(ctx context.Context, env *Env, args []string) error {
	f := newFlags("runs", 0, 1)
	outMode := f.String("output", "auto", "display mode: auto, plain, or jsonl")
	intervalMs := f.Int("interval", 250, "poll interval in milliseconds when tailing an active run")
	pos, parseErr := f.Parse(args)
	mode := f.outputMode(args, *outMode, parseErr)
	// Historical --json on watch requests a stream. An explicit mode must agree.
	if env.JSON && (mode == "" || mode == observe.OutputAuto || mode == observe.OutputJSONL) {
		env.JSON = false
		mode = observe.OutputJSONL
	}
	mode, err := selectOutput(env, mode)
	if err != nil {
		return err
	}
	if parseErr != nil {
		return parseErr
	}
	if mode == observe.OutputJSON {
		return usagef("runs watch: --output wants auto, plain, or jsonl")
	}
	if *intervalMs < 1 || *intervalMs > 60_000 {
		return usagef("runs watch: --interval wants 1–60000 milliseconds")
	}
	target := "latest"
	if len(pos) == 1 {
		target = pos[0]
	}
	st, rec, log, err := openRunEvents(ctx, env, target)
	if err != nil {
		return err
	}
	defer log.Close()
	mon := observe.NewMonitor(observe.MonitorOptions{Mode: mode, Writer: env.Stdout, MaxConcurrency: max(rec.Meta.Concurrency, 1)})
	diag, err := readRunEvents(ctx, st, rec, log, true, time.Duration(max(*intervalMs, 50))*time.Millisecond, func(ev observe.Event) error {
		mon.Handle(ev)
		return mon.Err()
	}, nil)
	err = errors.Join(err, mon.Close())
	if err == nil {
		warnEventDiagnostics(env.Stderr, rec, diag)
	}
	return observerOutputError(env, err)
}

func cmdLogs(ctx context.Context, env *Env, args []string) error {
	f := newFlags("logs", 0, 0)
	runID := f.String("run", "latest", "run id or 'latest'")
	taskFilter := f.String("task", "", "filter events for one task id")
	workerFilter := f.String("worker", "", "filter by worker id (e.g. 2 or W2)")
	typeFilter := f.String("type", "", "filter by event type prefix (e.g. cache., request., tool.)")
	follow := f.Bool("follow", "continue streaming new events until the selected run ends")
	limit := f.Int("limit", 0, "show the last N matching events before following (0 = all)")
	_, parseErr := f.Parse(args)
	if env.JSON && *follow {
		env.JSON, env.JSONL = false, true
	}
	if parseErr != nil {
		return parseErr
	}
	if *limit < 0 {
		return usagef("logs: --limit must not be negative")
	}
	st, rec, log, err := openRunEvents(ctx, env, *runID)
	if err != nil {
		return err
	}
	defer log.Close()
	enc := json.NewEncoder(&outputWriter{Writer: env.Stdout})
	emit := func(ev observe.Event) error {
		if env.JSONL {
			return enc.Encode(ev)
		}
		return printLogEvent(env.Stdout, ev)
	}
	worker := normalizeWorkerFilter(*workerFilter)
	var batch []observe.Event
	var next int
	collect := env.JSON || *limit > 0
	consume := func(ev observe.Event) error {
		if (*taskFilter != "" && ev.TaskID != *taskFilter) || (worker != "" && !strings.EqualFold(ev.WorkerID, worker)) || !strings.HasPrefix(ev.Type, *typeFilter) {
			return nil
		}
		if !collect {
			return emit(ev)
		}
		if *limit > 0 && len(batch) == *limit {
			batch[next] = ev
			next = (next + 1) % len(batch)
		} else {
			batch = append(batch, ev)
		}
		return nil
	}
	var firstDone func() error
	if !env.JSON && collect {
		firstDone = func() error {
			for i := range batch {
				if err := emit(batch[(next+i)%len(batch)]); err != nil {
					return err
				}
			}
			batch, collect = nil, false
			return nil
		}
	}
	diag, err := readRunEvents(ctx, st, rec, log, *follow, 250*time.Millisecond, consume, firstDone)
	if err != nil {
		return observerOutputError(env, err)
	}
	if env.JSON {
		if next > 0 {
			slicesRotate(batch, next)
		}
		return outputResult(env, map[string]any{"runId": rec.ID, "events": batch, "diagnostics": diag})
	}
	warnEventDiagnostics(env.Stderr, rec, diag)
	return nil
}

func slicesRotate(s []observe.Event, n int) {
	slices.Reverse(s[:n])
	slices.Reverse(s[n:])
	slices.Reverse(s)
}

func openRunEvents(ctx context.Context, env *Env, target string) (*observe.Store, *observe.RunRecord, *observe.EventLog, error) {
	st, err := openRunHistory(ctx, env)
	if err != nil {
		return nil, nil, nil, err
	}
	rec, err := st.Lookup(target)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil, &engine.Error{Code: engine.CodeNotFound, Msg: fmt.Sprintf("run %q not found", target)}
	}
	if err != nil {
		return nil, nil, nil, err
	}
	log, err := st.OpenEvents(*rec)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil, &engine.Error{Code: engine.CodeNotFound, Msg: fmt.Sprintf("run %s has no events.jsonl", rec.ID)}
	}
	return st, rec, log, err
}

// Read from a pinned file. Sample the holder before each read so the first
// pass after it releases or changes holders also drains the final bytes.
func readRunEvents(ctx context.Context, st *observe.Store, rec *observe.RunRecord, log *observe.EventLog, follow bool, interval time.Duration, consume func(observe.Event) error, firstDone func() error) (observe.JSONLDiagnostics, error) {
	var ticker *time.Ticker
	for {
		active := rec.Meta.Status == "running" && st.ActiveID() == rec.ID
		diag, err := log.Read(!active, consume)
		if err != nil {
			return diag, err
		}
		if firstDone != nil {
			if err := firstDone(); err != nil {
				return diag, err
			}
			firstDone = nil
		}
		if !follow || !active || diag.TerminalSeen {
			return diag, nil
		}
		if ticker == nil {
			ticker = time.NewTicker(interval)
			defer ticker.Stop()
		}
		select {
		case <-ctx.Done():
			return diag, nil
		case <-ticker.C:
		}
	}
}

func warnEventDiagnostics(w io.Writer, rec *observe.RunRecord, d observe.JSONLDiagnostics) {
	if d.CorruptLines > 0 {
		fmt.Fprintf(w, "warning: skipped %d corrupt JSONL line(s) in run %s (lines %v)\n", d.CorruptLines, rec.ID, d.CorruptLineNumbers)
	}
	if d.MissingEvents > 0 || d.Truncated {
		fmt.Fprintf(w, "warning: run %s has incomplete events (missing=%d, truncated=%t)\n", rec.ID, d.MissingEvents, d.Truncated)
	}
}

func observerOutputError(env *Env, err error) error {
	if err == nil {
		return nil
	}
	// After streaming begins, appending a fabricated sequence-one failure
	// would invalidate the stream. Return the error on stderr instead.
	fmt.Fprintln(env.Stderr, "rwiki: cannot read or write observation:", observe.SanitizeEvent(observe.Event{Message: err.Error()}).Message)
	return exitError{ExitFailure}
}

func normalizeWorkerFilter(w string) string {
	w = strings.TrimSpace(w)
	if w == "" {
		return ""
	}
	if w[0] >= '0' && w[0] <= '9' {
		return "W" + w
	}
	return strings.ToUpper(w)
}

func printLogEvent(w io.Writer, ev observe.Event) error {
	ts := ev.Timestamp.Format("15:04:05")
	worker := ev.WorkerID
	if worker == "" {
		worker = "-"
	}
	task := ev.TaskID
	if task == "" {
		task = "-"
	}
	var detail []string
	if ev.Status != "" {
		detail = append(detail, "status="+ev.Status)
	}
	if ev.ToolName != "" {
		detail = append(detail, "tool="+ev.ToolName)
	}
	if ev.DurationMs > 0 {
		detail = append(detail, fmt.Sprintf("dur=%dms", ev.DurationMs))
	}
	if ev.Usage != nil && (ev.Usage.InputTokens > 0 || ev.Usage.OutputTokens > 0) {
		detail = append(detail, fmt.Sprintf("in=%d cached=%d out=%d", ev.Usage.InputTokens, ev.Usage.CachedInputTokens, ev.Usage.OutputTokens))
	}
	if ev.Cache != nil && ev.Cache.HitRate != nil {
		detail = append(detail, fmt.Sprintf("hit=%.1f%%", *ev.Cache.HitRate))
	}
	if ev.Message != "" {
		detail = append(detail, ev.Message)
	}
	_, err := fmt.Fprintf(w, "%s #%-4d %-22s %-4s %s %s\n", ts, ev.Sequence, ev.Type, worker, textColumn(task, 24), strings.Join(detail, " "))
	return err
}

// textColumn truncates validated text at a rune boundary and pads to the same
// cell width. Common CJK scripts are wide; other runes count as one cell.
// This is not a general grapheme or terminal-width implementation.
func textColumn(s string, width int) string {
	used, clip, clipWidth := 0, 0, 0
	for i, r := range s {
		if used < width {
			clip, clipWidth = i, used
		}
		used++
		if unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) || r >= 0xff01 && r <= 0xff60 {
			used++
		}
		if used > width {
			return s[:clip] + "…" + strings.Repeat(" ", width-clipWidth-1)
		}
	}
	return s + strings.Repeat(" ", width-used)
}

// cmdProgress prints the lightweight live progressive catalog & generation
// snapshot without scanning the repository.
func cmdProgress(ctx context.Context, env *Env, args []string) error {
	f := newFlags("progress", 0, 0)
	if _, err := f.Parse(args); err != nil {
		return err
	}
	st, err := openRunHistory(ctx, env)
	if err != nil {
		return err
	}
	snap, err := st.ReadProgress()
	if err != nil {
		return err
	}
	if env.JSON {
		out := map[string]any{"progress": snap}
		if cat, catErr := st.ReadCatalog(); catErr == nil && cat != nil && len(cat.Nodes) > 0 {
			catalogOrder := make(map[string]int, len(cat.Nodes))
			for i, n := range cat.Nodes {
				if n.ID == "" {
					continue
				}
				ord := n.Order
				if ord <= 0 {
					ord = i + 1
				}
				catalogOrder[n.ID] = ord
			}
			if len(catalogOrder) > 0 {
				out["catalog_order"] = catalogOrder
			}
		}
		return outputResult(env, out)
	}
	if snap == nil {
		_, err := io.WriteString(env.Stdout, "No generation progress recorded yet.\n")
		return observerOutputError(env, err)
	}
	_, err = fmt.Fprintf(env.Stdout, "run=%s stage=%s active=%v done=%d/%d (%.1f%%) running=%d failed=%d\n",
		snap.RunID, snap.Stage, snap.Active, snap.Completed, snap.Total, snap.Percent, snap.Running, snap.Failed)
	return observerOutputError(env, err)
}
