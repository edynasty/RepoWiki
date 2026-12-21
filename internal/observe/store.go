package observe

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/edynasty/RepoWiki/internal/atomicfs"
	"github.com/edynasty/RepoWiki/internal/flock"
	"github.com/edynasty/RepoWiki/internal/fsx"
)

const (
	DefaultMaxRuns              = 50
	DefaultMaxEventsBytes int64 = 32 << 20
	maxRunRecord                = 16 << 20
	maxMetaRecord               = 64 << 10
)

// EvidenceReceipt describes recording independently of execution and publication.
type EvidenceReceipt struct {
	Events       string `json:"events"` // complete, incomplete, unavailable
	Dropped      int    `json:"dropped,omitempty"`
	Truncated    bool   `json:"truncated,omitempty"`
	EventError   string `json:"event_error,omitempty"`
	RecordsError string `json:"records_error,omitempty"`
}

type RunMeta struct {
	SchemaVersion            int              `json:"schema_version"`
	RunID                    string           `json:"run_id"`
	Operation                string           `json:"operation"`
	Executor                 string           `json:"executor"`
	ProfileSource            string           `json:"profile_source,omitempty"`
	RequestedModel           string           `json:"requested_model,omitempty"`
	ObservedModel            string           `json:"observed_model,omitempty"`
	RequestedReasoningEffort string           `json:"requested_reasoning_effort,omitempty"`
	Protocol                 string           `json:"protocol,omitempty"`
	Concurrency              int              `json:"concurrency,omitempty"`
	Status                   string           `json:"status"`
	PID                      int              `json:"pid,omitempty"`
	Started                  time.Time        `json:"started"`
	Finished                 *time.Time       `json:"finished,omitempty"`
	Seconds                  float64          `json:"seconds,omitempty"`
	Planned                  int              `json:"planned"`
	Published                int              `json:"published"`
	Unchanged                int              `json:"unchanged,omitempty"`
	Rejected                 int              `json:"rejected,omitempty"`
	Failed                   int              `json:"failed"`
	Skipped                  int              `json:"skipped,omitempty"`
	Stopped                  string           `json:"stopped,omitempty"`
	CacheHitRate             *float64         `json:"cache_hit_rate,omitempty"`
	CacheTelemetry           string           `json:"cache_telemetry,omitempty"`
	Cost                     *CostSummary     `json:"cost,omitempty"`
	Evidence                 *EvidenceReceipt `json:"evidence,omitempty"`
	Legacy                   bool             `json:"legacy,omitempty"`
}

type RunRecord struct {
	ID           string
	Dir          string
	SummaryPath  string
	EventsPath   string
	Legacy       bool
	Meta         *RunMeta
	SummaryBytes []byte
}

// Store is scoped to a single worktree below the configured state home.
type Store struct {
	RunsDir        string
	MaxRuns        int
	MaxEventsBytes int64
	home, worktree string
	// portableDir optionally points to the project's .rwiki directory so
	// catalog.json is mirrored in a Git-portable location.
	portableDir  string
	portableAuth bool
}

// SetPortableDir enables mirroring catalog.json to <dir>/catalog.json.
func (s *Store) SetPortableDir(dir string) {
	s.portableDir = strings.TrimSpace(dir)
}

// SetPortableAuthoritative marks <portableDir>/catalog.json as authoritative
// over the local StateDir cache (used when Git Wiki sync is enabled).
func (s *Store) SetPortableAuthoritative(authoritative bool) {
	s.portableAuth = authoritative
}

func NewStore(stateDir string) *Store {
	return &Store{RunsDir: filepath.Join(stateDir, "runs"), MaxRuns: DefaultMaxRuns, MaxEventsBytes: DefaultMaxEventsBytes}
}

func NewWorktreeStore(home, worktree string) *Store {
	s := NewStore(filepath.Join(home, "worktrees", worktree))
	s.home, s.worktree = home, worktree
	return s
}

func (s *Store) RunDir(id string) string { return filepath.Join(s.RunsDir, id) }

func (s *Store) OpenState(create bool) (*os.Root, error) {
	path := s.home
	if path == "" {
		path = filepath.Dir(s.RunsDir)
	}
	if create {
		if err := os.MkdirAll(path, 0700); err != nil {
			return nil, err
		}
	}
	r, ok, err := fsx.OpenRealDir(path)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fs.ErrNotExist
	}
	if s.home == "" {
		return r, nil
	}
	defer r.Close()
	parent, err := openHistoryDir(r, "worktrees", create)
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	return openHistoryDir(parent, s.worktree, create)
}

func openHistoryDir(parent *os.Root, name string, create bool) (*os.Root, error) {
	if create {
		return fsx.EnsureRealDir(parent, name, 0700)
	}
	return fsx.OpenRealSubdir(parent, name)
}

func (s *Store) openRuns(create bool) (*os.Root, error) {
	state, err := s.OpenState(create)
	if err != nil {
		return nil, err
	}
	defer state.Close()
	return openHistoryDir(state, "runs", create)
}

func validRunID(id string) bool {
	return id != "" && id != "latest" && !strings.HasPrefix(id, ".") && !strings.HasSuffix(id, ".") && SafeLabel(id) == id && !strings.ContainsAny(id, `/\:[]`)
}

func (s *Store) InitRun(meta RunMeta) (*EventWriter, error) {
	if !validRunID(meta.RunID) {
		return nil, errors.New("invalid run id")
	}
	runs, err := s.openRuns(true)
	if err != nil {
		return nil, err
	}
	defer runs.Close()
	if err := runs.Mkdir(meta.RunID, 0700); err != nil {
		return nil, err
	}
	run, err := fsx.OpenRealSubdir(runs, meta.RunID)
	if err != nil {
		return nil, err
	}
	defer run.Close()
	meta.Status, meta.PID = "running", os.Getpid()
	if err := writeMeta(run, meta); err != nil {
		return nil, err
	}
	f, err := run.OpenFile("events.jsonl", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	limit := s.MaxEventsBytes
	if limit <= 0 || limit > DefaultMaxEventsBytes {
		limit = DefaultMaxEventsBytes
	}
	return &EventWriter{f: f, maxBytes: limit}, nil
}

func writeMeta(run *os.Root, meta RunMeta) error {
	meta.SchemaVersion = SchemaVersion
	return writeRecord(run, "run.json", meta, maxMetaRecord)
}

func writeRecord(root *os.Root, name string, v any, limit int) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if len(data) > limit {
		return fmt.Errorf("%s exceeds the record size limit", name)
	}
	return atomicfs.WriteFileInRoot(root, name, data, 0600)
}

// WriteSummary attempts both records, even if one destination is broken.
func (s *Store) WriteSummary(id string, summary any, meta *RunMeta) error {
	if !validRunID(id) || meta == nil || id != meta.RunID {
		return errors.New("invalid final run metadata")
	}
	runs, err := s.openRuns(false)
	if err != nil {
		return err
	}
	defer runs.Close()
	run, err := fsx.OpenRealSubdir(runs, id)
	if err != nil {
		return err
	}
	defer run.Close()
	summaryErr := writeRecord(run, "summary.json", summary, maxRunRecord)
	if summaryErr != nil && meta.Evidence != nil {
		meta.Evidence.RecordsError = "summary_write_failed"
	}
	metaErr := writeMeta(run, *meta)
	if metaErr != nil && meta.Evidence != nil {
		meta.Evidence.RecordsError = "run_meta_write_failed"
	}
	if summaryErr == nil && metaErr == nil {
		s.rotate(runs, id)
	}
	return errors.Join(summaryErr, metaErr)
}

// ActiveID identifies a particular run without creating state or taking a writer lock.
func (s *Store) ActiveID() string { id, _ := s.active(); return id }

func (s *Store) ActiveDescription() string { _, description := s.active(); return description }

func (s *Store) active() (id, description string) {
	state, err := s.OpenState(false)
	if err != nil {
		return "", ""
	}
	defer state.Close()
	held, err := flock.HeldInRoot(state, "run.lock")
	if err != nil || !held {
		return "", ""
	}
	data, err := fsx.ReadRegularInRoot(state, "run.lock", 256)
	if err != nil {
		return "", "run active"
	}
	// The writer emits single ASCII spaces and one terminating newline.
	line, complete := strings.CutSuffix(string(data), "\n")
	v := strings.Split(line, " ")
	if !complete || len(v) != 7 || v[0] != "pid" || v[2] != "run" || v[5] != "started" || !validHolderPID(v[1]) || !validRunID(v[3]) || !validRunOperation(v[4]) {
		return "", "run active"
	}
	started, err := time.Parse(time.RFC3339, v[6])
	if err != nil {
		return "", "run active"
	}
	return v[3], fmt.Sprintf("run %s %s started %s", v[3], v[4], started.Format(time.RFC3339))
}

func validHolderPID(s string) bool {
	if s == "" || s[0] < '1' || s[0] > '9' {
		return false
	}
	// Atoi rejects non-decimal characters and values outside the native int
	// range. The OS lock, not a PID lookup, proves that a writer is active.
	_, err := strconv.Atoi(s)
	return err == nil
}

func validRunOperation(op string) bool {
	return op == "generate" || op == "update" || op == "auto-update"
}

func (s *Store) rotate(runs *os.Root, current string) {
	limit := s.MaxRuns
	if limit <= 0 {
		limit = DefaultMaxRuns
	}
	list, err := s.list(runs)
	if err != nil {
		return
	}
	kept := 0
	for _, rec := range list {
		if !(rec.Meta.Status == "completed" || rec.Meta.Status == "failed" || rec.Meta.Status == "interrupted") || rec.Meta.Finished == nil && !rec.Legacy {
			continue
		}
		kept++
		if kept <= limit || rec.ID == current {
			continue
		}
		if rec.Legacy {
			_ = runs.Remove(rec.ID + ".json")
			continue
		}
		run, err := fsx.OpenRealSubdir(runs, rec.ID)
		if err != nil {
			continue
		}
		entries, err := fs.ReadDir(run.FS(), ".")
		if err == nil {
			for _, e := range entries {
				if !e.Type().IsRegular() || (e.Name() != "summary.json" && e.Name() != "run.json" && e.Name() != "events.jsonl") {
					err = errors.New("unrecognized run content")
					break
				}
			}
		}
		if err == nil {
			for _, e := range entries {
				_ = run.Remove(e.Name())
			}
		}
		run.Close()
		if err == nil {
			_ = runs.Remove(rec.ID)
		}
	}
}

func (s *Store) List() ([]RunRecord, error) {
	runs, err := s.openRuns(false)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer runs.Close()
	return s.list(runs)
}

func (s *Store) list(runs *os.Root) ([]RunRecord, error) {
	entries, err := fs.ReadDir(runs.FS(), ".")
	if err != nil {
		return nil, err
	}
	active := s.ActiveID()
	out := make([]RunRecord, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() && validRunID(name) {
			run, err := fsx.OpenRealSubdir(runs, name)
			if err != nil {
				continue
			}
			rec := RunRecord{ID: name, Dir: s.RunDir(name)}
			if regular(run, "summary.json") {
				rec.SummaryPath = filepath.Join(rec.Dir, "summary.json")
			}
			if regular(run, "events.jsonl") {
				rec.EventsPath = filepath.Join(rec.Dir, "events.jsonl")
			}
			rec.Meta = loadRunMeta(run, rec, "summary.json", active)
			run.Close()
			if rec.Meta != nil {
				out = append(out, rec)
			}
		} else if id, ok := strings.CutSuffix(name, ".json"); ok && validRunID(id) && e.Type().IsRegular() {
			rec := RunRecord{ID: id, Legacy: true, SummaryPath: filepath.Join(s.RunsDir, name)}
			rec.Meta = loadRunMeta(runs, rec, name, active)
			if rec.Meta != nil {
				out = append(out, rec)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].Meta.Started, out[j].Meta.Started
		if !a.Equal(b) {
			return a.After(b)
		}
		if out[i].ID == out[j].ID {
			return !out[i].Legacy && out[j].Legacy
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}

func regular(root *os.Root, name string) bool {
	i, err := root.Lstat(name)
	return err == nil && i.Mode().IsRegular()
}

// Lookup never reads the selected run's summary unless needed to identify
// legacy or incomplete metadata. Follow uses it without re-reading history.
func (s *Store) Lookup(id string) (*RunRecord, error) {
	list, err := s.List()
	if err != nil {
		return nil, err
	}
	for _, rec := range list {
		if id == "" || id == "latest" || rec.ID == id {
			return &rec, nil
		}
	}
	return nil, fs.ErrNotExist
}

func (s *Store) Resolve(id string) (*RunRecord, error) {
	rec, err := s.Lookup(id)
	if err != nil || rec.SummaryPath == "" {
		return rec, err
	}
	root, name, err := s.openRecord(*rec, "summary.json")
	if err != nil {
		return nil, err
	}
	defer root.Close()
	rec.SummaryBytes, err = fsx.ReadRegularInRoot(root, name, maxRunRecord)
	if err != nil {
		return nil, err
	}
	return rec, nil
}

func (s *Store) openRecord(rec RunRecord, name string) (*os.Root, string, error) {
	if !validRunID(rec.ID) {
		return nil, "", errors.New("invalid run id")
	}
	runs, err := s.openRuns(false)
	if err != nil {
		return nil, "", err
	}
	if rec.Legacy {
		return runs, rec.ID + ".json", nil
	}
	defer runs.Close()
	run, err := fsx.OpenRealSubdir(runs, rec.ID)
	return run, name, err
}

func loadRunMeta(root *os.Root, rec RunRecord, summary, active string) *RunMeta {
	var prior *RunMeta
	if !rec.Legacy {
		if data, err := fsx.ReadRegularInRoot(root, "run.json", maxMetaRecord); err == nil {
			var m RunMeta
			if json.Unmarshal(data, &m) == nil && m.RunID == rec.ID && m.SchemaVersion == SchemaVersion {
				m.Executor = SafeExecutorLabel(m.Executor)
				switch m.Status {
				case "completed", "failed", "interrupted":
					return &m
				case "running":
					if rec.ID == active {
						return &m
					}
					prior = &m
				}
			}
		}
	}
	if rec.SummaryPath != "" {
		if data, err := fsx.ReadRegularInRoot(root, summary, maxRunRecord); err == nil {
			var v struct {
				Run, Operation, Executor, ProfileSource, RequestedModel, ObservedModel, RequestedReasoningEffort, Stopped string
				Started                                                                                                   time.Time
				Seconds                                                                                                   float64
				Planned, Published, Unchanged, Rejected, Failed, Skipped                                                  int
				Usage                                                                                                     struct {
					OverallCacheHitRate *float64
					CacheTelemetry      string
				}
				Cost     *CostSummary
				Evidence *EvidenceReceipt
			}
			if json.Unmarshal(data, &v) == nil && v.Run == rec.ID {
				m := &RunMeta{SchemaVersion: SchemaVersion, RunID: rec.ID, Operation: v.Operation, Executor: SafeExecutorLabel(v.Executor), ProfileSource: v.ProfileSource, RequestedModel: v.RequestedModel, ObservedModel: v.ObservedModel, RequestedReasoningEffort: v.RequestedReasoningEffort, Started: v.Started, Seconds: v.Seconds, Planned: v.Planned, Published: v.Published, Unchanged: v.Unchanged, Rejected: v.Rejected, Failed: v.Failed, Skipped: v.Skipped, Stopped: v.Stopped, CacheHitRate: v.Usage.OverallCacheHitRate, CacheTelemetry: v.Usage.CacheTelemetry, Cost: v.Cost, Evidence: v.Evidence, Legacy: rec.Legacy, Status: "completed"}
				if v.Stopped == "interrupted" {
					m.Status = "interrupted"
				} else if v.Stopped != "" || v.Failed != 0 || v.Rejected != 0 {
					m.Status = "failed"
				}
				if m.Started.IsZero() {
					stamp, _, _ := strings.Cut(rec.ID, "-")
					m.Started, _ = time.Parse("20060102T150405Z", stamp)
				}
				if !rec.Legacy {
					if m.Evidence == nil {
						m.Evidence = &EvidenceReceipt{Events: "unavailable"}
					}
					m.Evidence.RecordsError = "final_run_meta_missing"
				}
				return m
			}
		}
	}
	if prior != nil {
		prior.Status = "interrupted"
		prior.Evidence = &EvidenceReceipt{Events: "incomplete", RecordsError: "final_run_meta_missing"}
		return prior
	}
	if !rec.Legacy && (rec.EventsPath != "" || rec.SummaryPath != "") {
		return &RunMeta{SchemaVersion: SchemaVersion, RunID: rec.ID, Status: "unknown", Evidence: &EvidenceReceipt{Events: "incomplete", RecordsError: "invalid_run_record"}}
	}
	return nil
}
