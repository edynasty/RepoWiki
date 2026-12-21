package hooks

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/edynasty/RepoWiki/internal/atomicfs"
	"github.com/edynasty/RepoWiki/internal/flock"
)

// Event is one recorded git event.
type Event struct {
	Seq        int64     `json:"seq"`
	Time       time.Time `json:"time"`
	Event      string    `json:"event"`
	Head       string    `json:"head,omitempty"`
	Prev       string    `json:"prev,omitempty"`
	Branch     string    `json:"branch,omitempty"`
	SourceTree string    `json:"sourceTree,omitempty"`
	// Detail is the hook's qualifier: amend or rebase for post-rewrite,
	// squash for post-merge.
	Detail string `json:"detail,omitempty"`
}

// Mark records the last event a complete update covered.
type Mark struct {
	Seq  int64     `json:"seq"`
	Head string    `json:"head,omitempty"`
	Time time.Time `json:"time"`
	// By is "update", "generate" or "auto".
	By string `json:"by"`
}

// AutoResult is the outcome of an automatic update.
type AutoResult struct {
	Time            time.Time `json:"time"`
	OK              bool      `json:"ok"`
	Run             string    `json:"run,omitempty"`
	Published       int       `json:"published"`
	Failed          int       `json:"failed"`
	Stopped         string    `json:"stopped,omitempty"`
	Error           string    `json:"error,omitempty"`
	TriggerEvent    string    `json:"triggerEvent,omitempty"`
	Head            string    `json:"head,omitempty"`
	Branch          string    `json:"branch,omitempty"`
	DurationSeconds float64   `json:"durationSeconds,omitempty"`
	Executor        string    `json:"executor,omitempty"`
	Model           string    `json:"model,omitempty"`
	FailedTasks     []string  `json:"failedTasks,omitempty"`
}

// Journal is the event log of one project work tree, kept in its local
// state directory (never in the repository). It is advisory: it tells
// agents and the auto updater that something happened, while freshness
// itself is always computed from file contents.
type Journal struct{ Dir string }

const (
	journalFile     = "events.jsonl"
	markFile        = "updated.json"
	autoFile        = "auto.json"
	autoHistoryFile = "auto-history.jsonl"
	// compactAt bounds the journal; older covered events are dropped.
	compactAt      = 256 << 10
	keepLines      = 500
	maxAutoHistory = 100
)

func (j Journal) path(name string) string { return filepath.Join(j.Dir, name) }

func (j Journal) lock() (*flock.Lock, error) {
	return flock.Acquire(j.path("events.lock"), 3*time.Second)
}

// Record appends ev unless it repeats the last event (same kind, head and
// previous head), which happens when several hooks fire for one operation
// or an operation is retried. It reports whether the event was recorded.
func (j Journal) Record(ev Event) (*Event, bool, error) {
	if err := os.MkdirAll(j.Dir, 0o700); err != nil {
		return nil, false, err
	}
	l, err := j.lock()
	if err != nil {
		return nil, false, err
	}
	defer l.Unlock()
	events, err := j.read()
	if err != nil {
		return nil, false, err
	}
	var last *Event
	if len(events) > 0 {
		last = &events[len(events)-1]
		if last.Event == ev.Event && last.Head == ev.Head && last.Prev == ev.Prev && last.Detail == ev.Detail {
			return last, false, nil
		}
		ev.Seq = last.Seq + 1
	} else {
		ev.Seq = j.markSeq() + 1
	}
	if ev.Time.IsZero() {
		ev.Time = time.Now().UTC()
	}
	line, err := json.Marshal(ev)
	if err != nil {
		return nil, false, err
	}
	f, err := os.OpenFile(j.path(journalFile), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return nil, false, err
	}
	_, werr := f.Write(append(line, '\n'))
	cerr := f.Close()
	if werr != nil {
		return nil, false, werr
	}
	if cerr != nil {
		return nil, false, cerr
	}
	if info, err := os.Stat(j.path(journalFile)); err == nil && info.Size() > compactAt {
		j.compact(append(events, ev))
	}
	return &ev, true, nil
}

// compact keeps the uncovered events and the most recent covered ones.
func (j Journal) compact(events []Event) {
	mark := j.markSeq()
	start := max(0, len(events)-keepLines)
	for start > 0 && events[start-1].Seq > mark {
		start-- // never drop an event no update has covered
	}
	var b bytes.Buffer
	for _, e := range events[start:] {
		line, _ := json.Marshal(e)
		b.Write(line)
		b.WriteByte('\n')
	}
	_ = atomicfs.WriteFile(j.path(journalFile), b.Bytes(), 0o600)
}

// read parses the journal, skipping torn or foreign lines.
func (j Journal) read() ([]Event, error) {
	data, err := os.ReadFile(j.path(journalFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var events []Event
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		var e Event
		if json.Unmarshal(sc.Bytes(), &e) == nil && e.Seq > 0 && e.Event != "" {
			events = append(events, e)
		}
	}
	return events, nil
}

// LastSeq returns the sequence number of the newest event (0 when none).
func (j Journal) LastSeq() int64 {
	events, _ := j.read()
	if len(events) == 0 {
		return j.markSeq()
	}
	return events[len(events)-1].Seq
}

// Pending returns the events no complete update has covered yet.
func (j Journal) Pending() ([]Event, *Mark, error) {
	events, err := j.read()
	if err != nil {
		return nil, nil, err
	}
	mark := j.LoadMark()
	var since int64
	if mark != nil {
		since = mark.Seq
	}
	var out []Event
	for _, e := range events {
		if e.Seq > since {
			out = append(out, e)
		}
	}
	return out, mark, nil
}

// LoadMark returns the last update mark, nil when there is none.
func (j Journal) LoadMark() *Mark {
	var m Mark
	if !readJSON(j.path(markFile), &m) {
		return nil
	}
	return &m
}

func (j Journal) markSeq() int64 {
	if m := j.LoadMark(); m != nil {
		return m.Seq
	}
	return 0
}

// MarkUpdated records that a complete update covered every event up to seq
// (the newest event when the update started). Marks only move forward, so
// a slow run finishing after a newer one cannot hide events.
func (j Journal) MarkUpdated(seq int64, head, by string) error {
	if err := os.MkdirAll(j.Dir, 0o700); err != nil {
		return err
	}
	l, err := j.lock()
	if err != nil {
		return err
	}
	defer l.Unlock()
	if cur := j.LoadMark(); cur != nil && cur.Seq > seq {
		return nil
	}
	return writeJSON(j.path(markFile), Mark{Seq: seq, Head: head, Time: time.Now().UTC(), By: by})
}

// Events returns up to the last limit recorded events in chronological order
// (all events when limit <= 0).
func (j Journal) Events(limit int) ([]Event, error) {
	events, err := j.read()
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(events) > limit {
		events = events[len(events)-limit:]
	}
	return events, nil
}

// SaveAuto stores the outcome of an automatic update as both the latest
// summary (auto.json) and an appended history record (auto-history.jsonl).
func (j Journal) SaveAuto(r AutoResult) error {
	if err := os.MkdirAll(j.Dir, 0o700); err != nil {
		return err
	}
	if err := writeJSON(j.path(autoFile), r); err != nil {
		return err
	}
	l, err := j.lock()
	if err != nil {
		return err
	}
	defer l.Unlock()
	history, _ := j.readAutoHistory()
	history = append(history, r)
	if len(history) > maxAutoHistory {
		history = history[len(history)-maxAutoHistory:]
	}
	var b bytes.Buffer
	for _, item := range history {
		line, err := json.Marshal(item)
		if err != nil {
			continue
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	return atomicfs.WriteFile(j.path(autoHistoryFile), b.Bytes(), 0o600)
}

func (j Journal) readAutoHistory() ([]AutoResult, error) {
	data, err := os.ReadFile(j.path(autoHistoryFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var items []AutoResult
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		var r AutoResult
		if json.Unmarshal(sc.Bytes(), &r) == nil && !r.Time.IsZero() {
			items = append(items, r)
		}
	}
	return items, nil
}

// AutoHistory returns up to the last limit automatic update outcomes in
// chronological order (all when limit <= 0). When no history file exists yet
// it falls back to the single auto.json record if present.
func (j Journal) AutoHistory(limit int) ([]AutoResult, error) {
	items, err := j.readAutoHistory()
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		if last := j.LoadAuto(); last != nil {
			items = []AutoResult{*last}
		}
	}
	if limit > 0 && len(items) > limit {
		items = items[len(items)-limit:]
	}
	return items, nil
}

// LogTail returns the tail of auto.log bounded by maxLines and maxBytes.
func (j Journal) LogTail(maxLines, maxBytes int) string {
	data, err := os.ReadFile(j.LogPath())
	if err != nil || len(data) == 0 {
		return ""
	}
	if maxBytes > 0 && len(data) > maxBytes {
		data = data[len(data)-maxBytes:]
		if idx := bytes.IndexByte(data, '\n'); idx >= 0 && idx+1 < len(data) {
			data = data[idx+1:]
		}
	}
	lines := bytes.Split(bytes.TrimRight(data, "\n"), []byte("\n"))
	if maxLines > 0 && len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	return string(bytes.Join(lines, []byte("\n")))
}

// LoadAuto returns the last automatic update outcome, nil when none ran.
func (j Journal) LoadAuto() *AutoResult {
	var r AutoResult
	if !readJSON(j.path(autoFile), &r) {
		return nil
	}
	return &r
}

// AutoLockPath is held by the running automatic updater.
func (j Journal) AutoLockPath() string { return j.path("auto.lock") }

// LogPath is where the automatic updater's output goes.
func (j Journal) LogPath() string { return j.path("auto.log") }

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return atomicfs.WriteFile(path, append(data, '\n'), 0o600)
}

func readJSON(path string, v any) bool {
	data, err := os.ReadFile(path)
	return err == nil && json.Unmarshal(data, v) == nil
}

// Spawn starts binary with args detached from the hook: in its own session
// (process group on Windows), with no terminal and its output appended to
// logPath, so git returns immediately and an interrupted terminal does not
// stop it.
func Spawn(binary string, args []string, env []string, dir, logPath string) error {
	if info, err := os.Stat(logPath); err == nil && info.Size() > 1<<20 {
		_ = os.Remove(logPath)
	}
	log, err := os.OpenFile(logPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer log.Close()
	fmt.Fprintf(log, "--- %s %v\n", time.Now().UTC().Format(time.RFC3339), args)
	cmd := exec.Command(binary, args...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdout = log
	cmd.Stderr = log
	detach(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// Summary is the hook and journal state shown by 'rwiki status'.
type Summary struct {
	// Mode is lazy, auto, mixed or none.
	Mode string `json:"mode"`
	// Complete is false when some event's hook is missing or not executable.
	Complete bool `json:"complete"`
	// Covers is false when the installed hooks record events for other
	// projects of the repository but not this one.
	Covers     bool        `json:"coversProject"`
	Dir        string      `json:"dir"`
	Branches   []string    `json:"branches,omitempty"`
	LastEvent  *Event      `json:"lastEvent,omitempty"`
	LastUpdate *Mark       `json:"lastUpdate,omitempty"`
	Auto       *AutoResult `json:"lastAuto,omitempty"`
}

// Summarize combines the hook files and the journal of one project.
func Summarize(st *State, rel string, j Journal) *Summary {
	s := &Summary{Mode: st.Mode(), Complete: st.Complete(), Covers: st.Covers(rel), Dir: st.Dir,
		Branches: st.Branches, LastUpdate: j.LoadMark(), Auto: j.LoadAuto()}
	if s.Mode == "" {
		s.Mode = "none"
	}
	if events, _ := j.read(); len(events) > 0 {
		s.LastEvent = &events[len(events)-1]
	}
	return s
}

// Line renders the summary for humans.
func (s *Summary) Line() string {
	if s.Mode == "none" {
		return "hooks: not installed"
	}
	line := "hooks: " + s.Mode
	switch {
	case !s.Complete:
		line += " (incomplete: run 'rwiki hooks install' again)"
	case !s.Covers:
		line += " (not recording this project: run 'rwiki hooks install' here)"
	}
	if s.LastEvent != nil {
		line += fmt.Sprintf("; last event %s %s ago", s.LastEvent.Event, ago(s.LastEvent.Time))
	}
	if a := s.Auto; a != nil {
		if a.OK {
			line += fmt.Sprintf("; last auto update %s ago: %d published", ago(a.Time), a.Published)
		} else {
			msg := a.Error
			if msg == "" {
				msg = a.Stopped
			}
			line += fmt.Sprintf("; last auto update %s ago FAILED: %s", ago(a.Time), msg)
		}
	}
	return line
}

func ago(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}
