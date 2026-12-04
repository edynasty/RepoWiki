package observe

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/edynasty/RepoWiki/internal/flock"
)

func TestRunTerminalSurvivesSaturatedSubscriberAndRecorderDrains(t *testing.T) {
	const id = "run-gap"
	st := NewStore(t.TempDir())
	ew, err := st.InitRun(RunMeta{RunID: id})
	if err != nil {
		t.Fatal(err)
	}
	bus := NewBus(BusDefaults{RunID: id})
	bus.bufSize = 2
	entered, release := make(chan struct{}), make(chan struct{})
	done := make(chan Event, 8)
	bus.Subscribe(SinkFunc(func(ev Event) {
		if ev.Sequence == 1 {
			close(entered)
			<-release
		}
		done <- ev
	}))
	recorded := bus.Record(ew)
	bus.Emit(Event{Type: EventRunStarted})
	<-entered
	for range 5 {
		bus.Emit(Event{Type: EventTaskStarted})
	}
	terminal := bus.Emit(Event{Type: EventRunInterrupted})
	drained := bus.Close()
	close(release)
	if drained {
		t.Fatal("close hid stalled live observer")
	}
	select {
	case rec := <-recorded:
		if rec.EventError != "" || (rec.Events == "complete") != (rec.Dropped == 0) {
			t.Fatalf("recorder receipt: %+v", rec)
		}
	case <-time.After(time.Second):
		t.Fatal("recorder waited on live observer")
	}
	var gap Event
	for {
		select {
		case ev := <-done:
			if ev.Type == EventLogGap {
				gap = ev
			}
			if ev.Type != EventRunInterrupted {
				continue
			}
			if ev.Sequence != terminal.Sequence || gap.Sequence != 4 || gap.Meta["dropped_events"] != 3 {
				t.Fatalf("end=%+v gap=%+v", ev, gap)
			}
		case <-time.After(time.Second):
			t.Fatal("interrupted terminal lost")
		}
		break
	}
	rec, err := st.Lookup(id)
	if err != nil {
		t.Fatal(err)
	}
	log, err := st.OpenEvents(*rec)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	if d, err := log.Read(true, nil); err != nil || !d.TerminalSeen || d.CorruptLines != 0 {
		t.Fatalf("recorded log: %+v %v", d, err)
	}
}

func TestRunRecordFailureIsNotPublicationFailure(t *testing.T) {
	st := NewStore(t.TempDir())
	for _, tc := range []struct{ file, code string }{{"run.json", "run_meta_write_failed"}, {"summary.json", "summary_write_failed"}} {
		t.Run(tc.file, func(t *testing.T) {
			id := "run-" + tc.file
			started := time.Now().UTC()
			ew, err := st.InitRun(RunMeta{RunID: id, Started: started})
			if err != nil {
				t.Fatal(err)
			}
			ew.Handle(Event{SchemaVersion: SchemaVersion, Sequence: 1, RunID: id, Type: EventRunCompleted})
			receipt := ew.finish(0)
			target := filepath.Join(st.RunDir(id), tc.file)
			if tc.file == "run.json" {
				if err := os.Remove(target); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Mkdir(target, 0700); err != nil {
				t.Fatal(err)
			}
			meta := &RunMeta{RunID: id, Status: "completed", Published: 1, Started: started, Finished: &started, Evidence: &receipt}
			err = st.WriteSummary(id, map[string]any{"run": id, "published": 1, "evidence": &receipt}, meta)
			if err == nil || receipt.RecordsError != tc.code || receipt.Events != "complete" {
				t.Fatalf("err=%v evidence=%+v", err, receipt)
			}
			r, err := st.Resolve(id)
			if err != nil {
				t.Fatal(err)
			}
			if r.Meta.Status != "completed" || r.Meta.Published != 1 || r.Meta.Evidence.RecordsError == "" {
				t.Fatalf("history lost outcome or evidence failure: %+v", r.Meta)
			}
		})
	}
}

func TestHistoryRefusesLinkedStateAndKeepsUnknownEntries(t *testing.T) {
	home, outside := t.TempDir(), t.TempDir()
	if runtime.GOOS != "windows" {
		if err := os.Symlink(outside, filepath.Join(home, "worktrees")); err != nil {
			t.Fatal(err)
		}
		st := NewWorktreeStore(home, "p-a")
		if _, err := st.List(); err == nil {
			t.Fatal("listed through linked state")
		}
		if _, err := st.InitRun(RunMeta{RunID: "run-a"}); err == nil {
			t.Fatal("wrote through linked state")
		}
		if _, err := os.Stat(filepath.Join(outside, "p-a")); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("linked target changed: %v", err)
		}
	}
	st := NewStore(t.TempDir())
	st.MaxRuns = 1
	started := time.Now().UTC().Truncate(time.Second)
	for i, id := range []string{"run-z", "run-a"} {
		at := started.Add(time.Duration(i) * time.Millisecond)
		ew, err := st.InitRun(RunMeta{RunID: id, Started: at})
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			if err := os.WriteFile(filepath.Join(st.RunsDir, "unrelated.json"), []byte(`{"unrelated":true}`), 0600); err != nil {
				t.Fatal(err)
			}
		}
		ew.Handle(Event{SchemaVersion: SchemaVersion, Sequence: 1, RunID: id, Type: EventRunCompleted})
		r := ew.finish(0)
		if err := st.WriteSummary(id, map[string]any{"run": id}, &RunMeta{RunID: id, Status: "completed", Started: at, Finished: &at, Evidence: &r}); err != nil {
			t.Fatal(err)
		}
	}
	list, err := st.List()
	if err != nil || len(list) != 1 || list[0].ID != "run-a" {
		t.Fatalf("history order/rotation %v %v", list, err)
	}
	if _, err := os.Stat(filepath.Join(st.RunsDir, "unrelated.json")); err != nil {
		t.Fatal("unknown file removed", err)
	}
}

func TestEventLogRejectsWrongIdentityVersionAndOversizeAndKeepsTail(t *testing.T) {
	const id = "run-parse"
	st := NewStore(t.TempDir())
	w, err := st.InitRun(RunMeta{RunID: id})
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(filepath.Join(st.RunDir(id), "events.jsonl"), os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	write := func(s string) {
		t.Helper()
		if _, err := f.WriteString(s); err != nil {
			t.Fatal(err)
		}
	}
	record := func(version, seq int, run, kind string) string {
		return fmt.Sprintf(`{"schema_version":%d,"sequence":%d,"run_id":%q,"type":%q}`, version, seq, run, kind)
	}
	write(record(1, 1, id, EventRunStarted) + "\n")
	write(record(1, 1, id, EventRunStarted) + "\n")
	write(record(2, 2, id, EventTaskStarted) + "\n")
	write(record(1, 2, "another", EventTaskStarted) + "\n")
	write(strings.Repeat(" ", maxEventRecord) + "\n")
	last := record(1, 3, id, EventRunCompleted)
	write(last[:len(last)-1])
	rec, err := st.Lookup(id)
	if err != nil {
		t.Fatal(err)
	}
	log, err := st.OpenEvents(*rec)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	var got []string
	collect := func(ev Event) error { got = append(got, ev.Type); return nil }
	d, err := log.Read(false, collect)
	if err != nil || d.ValidLines != 1 || d.CorruptLines != 4 || d.TerminalSeen {
		t.Fatalf("active read %#v %v", d, err)
	}
	write("}\n")
	d, err = log.Read(true, collect)
	if err != nil || d.ValidLines != 2 || d.MissingEvents != 1 || !d.TerminalSeen || strings.Join(got, ",") != "run.started,run.completed" {
		t.Fatalf("final read %#v %v %v", d, err, got)
	}
}

func TestMonitorReplacesLiveAgentUsageAndCountsAttemptsBeforeFinish(t *testing.T) {
	var dst strings.Builder
	m := NewMonitor(MonitorOptions{Mode: OutputAuto, ForceTTY: true, Writer: &dst})
	m.Handle(Event{Type: EventRunStarted})
	m.Handle(Event{Type: EventRequestStarted, RequestID: "req-1"})
	if text := m.formatDashboardLocked(); !strings.Contains(text, "1 (0 failed)") {
		t.Fatal(text)
	}
	m.Handle(Event{Type: EventRequestFailed, RequestID: "req-1", Budget: &BudgetSnapshot{UsedRequests: 1, UsedTokens: 120}})
	m.Handle(Event{Type: EventAgentStarted, InvocationID: "a"})
	ev := Event{Type: EventAgentUsage, InvocationID: "a", Usage: &UsageSnapshot{InputTokens: 100, CachedInputTokens: 80, UncachedInputTokens: 20}, Cache: &CacheSnapshot{Telemetry: "measured"}, Meta: map[string]any{"observed_inner_turns": 2}}
	m.Handle(ev)
	if text := m.formatDashboardLocked(); !strings.Contains(text, "80.0% (measured subset)") {
		t.Fatal(text)
	}
	ev.Type = EventAgentFailed
	m.Handle(ev)
	if text := m.formatDashboardLocked(); strings.Count(text, "1 (1 failed)") != 2 || m.inputTokens != 100 || m.innerTurns != 2 || m.budget.UsedTokens != 120 {
		t.Fatal(text)
	}
}

func TestRunLogReportsClosedEventFile(t *testing.T) {
	st := NewStore(t.TempDir())
	ew, err := st.InitRun(RunMeta{RunID: "run-io"})
	if err != nil {
		t.Fatal(err)
	}
	// Force the same filesystem write error path without filling the host disk.
	if err := ew.f.Close(); err != nil {
		t.Fatal(err)
	}
	ew.Handle(Event{Type: EventRunCompleted, RunID: "run-io", Sequence: 1})
	r := ew.finish(0)
	if r.Events != "incomplete" || r.EventError != "events_write_failed" {
		t.Fatalf("%+v", r)
	}
}

func TestSafeExecutorLabelContract(t *testing.T) {
	valid := []string{
		"deepseek (openai-chat:combo/deepseek-v4.1-flash)",
		"fixture (openai-chat:fixture-deepseek)",
		"model:gpt-5",
		"agent:codex",
		strings.Repeat("a", 128),
	}
	for _, in := range valid {
		if got := SafeExecutorLabel(in); got != in {
			t.Errorf("SafeExecutorLabel(%q) = %q, want unchanged", in, got)
		}
	}
	invalid := []struct {
		name string
		in   string
	}{
		{"empty", ""},
		{"leading-space", " deepseek (openai-chat:m)"},
		{"trailing-space", "deepseek (openai-chat:m) "},
		{"tab", "deepseek\t(openai-chat:m)"},
		{"newline", "deepseek\n(openai-chat:m)"},
		{"ansi-escape", "deepseek \x1b[31m(openai-chat:m)"},
		{"nul-byte", "deepseek\x00(openai-chat:m)"},
		{"bidi-cf", "deepseek\u202e(openai-chat:m)"},
		{"zero-width-cf", "deepseek\u200b(openai-chat:m)"},
		{"nbsp", "deep\u00a0seek"},
		{"url-scheme", "https://api.example/v1"},
		{"url-credentials", "https://user:secret@api.example/v1"},
		{"userinfo-at", "user:secret@api.example"},
		{"overlong", strings.Repeat("a", 129)},
		{"sk-secret", "deepseek (openai-chat:sk-proj-1234567890abcdef1234)"},
		{"bearer-secret", "Bearer abcdefghijkl123456"},
		{"api-key-secret", "api_key: supersecret123"},
		{"ghp-secret", "fixture (openai-chat:ghp_1234567890abcdefghij1234)"},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got := SafeExecutorLabel(tc.in); got != "" {
				t.Errorf("SafeExecutorLabel(%q) = %q, want empty", tc.in, got)
			}
		})
	}
	// Strict SafeLabel rules for non-executor identifiers MUST remain unchanged.
	if got := SafeLabel("deepseek (openai-chat:combo/deepseek-v4.1-flash)"); got != "" {
		t.Errorf("SafeLabel must stay strict and reject spaces/parens, got %q", got)
	}
	if got := SafeLabel("run with space"); got != "" {
		t.Errorf("SafeLabel must reject whitespace, got %q", got)
	}
	sanitized := SanitizeEvent(Event{
		Type:          "run.started",
		RunID:         "20261203T000000Z-aabbcc",
		Executor:      "deepseek (openai-chat:combo/deepseek-v4.1-flash)",
		ObservedModel: "bad (model)",
	})
	if sanitized.Executor != "deepseek (openai-chat:combo/deepseek-v4.1-flash)" {
		t.Errorf("SanitizeEvent dropped valid executor label: %q", sanitized.Executor)
	}
	if sanitized.ObservedModel != "" {
		t.Errorf("SanitizeEvent relaxed SafeLabel on non-executor field: %q", sanitized.ObservedModel)
	}
}

func TestActiveAutoUpdateHolderLifecycle(t *testing.T) {
	home := t.TempDir()
	st := NewWorktreeStore(home, "proj-auto")
	state, err := st.OpenState(true)
	if err != nil {
		t.Fatal(err)
	}
	defer state.Close()

	for _, op := range []string{"generate", "update", "auto-update"} {
		t.Run("active-"+op, func(t *testing.T) {
			lock, ok, err := flock.TryLockInRoot(state, "run.lock")
			if err != nil || !ok {
				t.Fatalf("lock failed: ok=%v err=%v", ok, err)
			}
			runID := "20261203T010203Z-" + strings.ReplaceAll(op, "-", "")
			started := time.Date(2026, 12, 3, 1, 2, 3, 0, time.UTC)
			holder := fmt.Sprintf("pid 4242 run %s %s started %s\n", runID, op, started.Format(time.RFC3339))
			if err := lock.File().Truncate(0); err != nil {
				lock.Unlock()
				t.Fatal(err)
			}
			if _, err := lock.File().WriteAt([]byte(holder), 0); err != nil {
				lock.Unlock()
				t.Fatal(err)
			}
			ew, err := st.InitRun(RunMeta{
				RunID:     runID,
				Operation: op,
				Executor:  "deepseek (openai-chat:combo/deepseek-v4.1-flash)",
				Started:   started,
			})
			if err != nil {
				lock.Unlock()
				t.Fatal(err)
			}
			if gotID := st.ActiveID(); gotID != runID {
				ew.Close()
				lock.Unlock()
				t.Fatalf("ActiveID()=%q, want %q", gotID, runID)
			}
			if desc := st.ActiveDescription(); !strings.Contains(desc, runID) || !strings.Contains(desc, op) {
				ew.Close()
				lock.Unlock()
				t.Fatalf("ActiveDescription()=%q, want runID %q and op %q", desc, runID, op)
			}
			rec, err := st.Lookup(runID)
			if err != nil || rec.Meta.Status != "running" || rec.Meta.Executor != "deepseek (openai-chat:combo/deepseek-v4.1-flash)" {
				ew.Close()
				lock.Unlock()
				t.Fatalf("active lookup: rec=%+v meta=%+v err=%v", rec, rec.Meta, err)
			}
			// Simulate abnormal termination (release lock without WriteSummary): must become interrupted!
			ew.Close()
			lock.Unlock()
			if gotID := st.ActiveID(); gotID != "" {
				t.Fatalf("ActiveID after unlock = %q, want empty", gotID)
			}
			after, err := st.Lookup(runID)
			if err != nil || after.Meta.Status != "interrupted" || after.Meta.Evidence == nil || after.Meta.Evidence.RecordsError != "final_run_meta_missing" {
				t.Fatalf("post-crash lookup: meta=%+v err=%v", after.Meta, err)
			}
		})
	}

	// Unknown operation in run.lock must still be rejected by holder parser.
	lock, ok, err := flock.TryLockInRoot(state, "run.lock")
	if err != nil || !ok {
		t.Fatalf("lock failed: ok=%v err=%v", ok, err)
	}
	defer lock.Unlock()
	_ = lock.File().Truncate(0)
	_, _ = lock.File().WriteAt([]byte("pid 1 run 20261203T010203Z-bad bogus-op started 2026-12-03T01:02:03Z\n"), 0)
	if got := st.ActiveID(); got != "" {
		t.Fatalf("unknown operation yielded ActiveID=%q, want empty", got)
	}
	if desc := st.ActiveDescription(); desc != "run active" {
		t.Fatalf("unknown operation yielded ActiveDescription=%q, want %q", desc, "run active")
	}

	// Verify Monitor dashboard header and named executor rendering for auto-update.
	var buf strings.Builder
	mon := NewMonitor(MonitorOptions{Mode: OutputAuto, ForceTTY: true, Writer: &buf})
	mon.Handle(SanitizeEvent(Event{
		Type:     EventRunStarted,
		RunID:    "20261203T010203Z-auto",
		Executor: "deepseek (openai-chat:combo/deepseek-v4.1-flash)",
		Meta:     map[string]any{"operation": "auto-update", "planned": 1, "concurrency": 2},
	}))
	dash := mon.FormatDashboard()
	if !strings.Contains(dash, "RepoWiki — Knowledge Update") || !strings.Contains(dash, "Executor:  deepseek (openai-chat:combo/deepseek-v4.1-flash)") {
		t.Fatalf("auto-update dashboard mismatch:\n%s", dash)
	}
}
