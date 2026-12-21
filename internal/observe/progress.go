package observe

import (
	"encoding/json"
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/edynasty/RepoWiki/internal/atomicfs"
	"github.com/edynasty/RepoWiki/internal/fsx"
)

const (
	StageIdle            = "idle"
	StageInitializing    = "initializing"
	StageCatalogPlanning = "catalog_planning"
	StageGenerating      = "generating"
	StageCompleted       = "completed"
	StagePaused          = "paused"
	StageFailed          = "failed"

	progressFileName  = "progress.json"
	catalogFileName   = "catalog.json"
	maxProgressRecord = 2 << 20
)

// ProgressTask is one planned or active entry in a progressive generation catalog.
type ProgressTask struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Kind       string   `json:"kind"`
	Action     string   `json:"action"`
	Phase      int      `json:"phase"`
	ParentID   string   `json:"parent_id,omitempty"`
	Level      int      `json:"level"`
	Order      int      `json:"order"`
	Scope      []string `json:"scope,omitempty"`
	Read       []string `json:"read,omitempty"`
	Status     string   `json:"status"`
	WorkerID   string   `json:"worker_id,omitempty"`
	DurationMs int64    `json:"duration_ms,omitempty"`
	Error      string   `json:"error,omitempty"`
}

// ProgressSnapshot captures the live progressive catalog and execution state of
// the current or most recent generate/update run.
type ProgressSnapshot struct {
	SchemaVersion   int            `json:"schema_version"`
	RunID           string         `json:"run_id"`
	Operation       string         `json:"operation"`
	Stage           string         `json:"stage"`
	Message         string         `json:"message,omitempty"`
	CatalogDepth    int            `json:"catalog_depth,omitempty"`
	CatalogMaxDepth int            `json:"catalog_max_depth,omitempty"`
	CatalogPlanned  int            `json:"catalog_planned,omitempty"`
	Executor        string         `json:"executor,omitempty"`
	Model           string         `json:"model,omitempty"`
	Language        string         `json:"language,omitempty"`
	Commit          string         `json:"commit,omitempty"`
	Branch          string         `json:"branch,omitempty"`
	Active          bool           `json:"active"`
	PID             int            `json:"pid,omitempty"`
	Started         time.Time      `json:"started"`
	Updated         time.Time      `json:"updated"`
	Finished        *time.Time     `json:"finished,omitempty"`
	Total           int            `json:"total"`
	Completed       int            `json:"completed"`
	Running         int            `json:"running"`
	Failed          int            `json:"failed"`
	Skipped         int            `json:"skipped"`
	Pending         int            `json:"pending"`
	Percent         float64        `json:"percent"`
	InputTokens     int            `json:"input_tokens,omitempty"`
	CachedTokens    int            `json:"cached_tokens,omitempty"`
	OutputTokens    int            `json:"output_tokens,omitempty"`
	CacheHitRate    *float64       `json:"cache_hit_rate,omitempty"`
	Stopped         string         `json:"stopped,omitempty"`
	Tasks           []ProgressTask `json:"tasks"`
}

// CatalogNode is one planned node in a persisted hierarchical Wiki catalog.
type CatalogNode struct {
	ID         string   `json:"id"`
	ParentID   string   `json:"parent_id,omitempty"`
	Level      int      `json:"level"`
	Order      int      `json:"order"`
	Title      string   `json:"title"`
	Kind       string   `json:"kind"`
	Scope      []string `json:"scope,omitempty"`
	Read       []string `json:"read,omitempty"`
	Uses       []string `json:"uses,omitempty"`
	Brief      string   `json:"brief,omitempty"`
	Expandable bool     `json:"expandable,omitempty"`
}

// CatalogPlan persists the hierarchical progressive catalog planned for a
// worktree so Pause/Resume and single-entry generation reuse the exact same
// multi-level tree without re-running catalog discovery.
type CatalogPlan struct {
	SchemaVersion  int           `json:"schema_version"`
	Language       string        `json:"language"`
	Commit         string        `json:"commit,omitempty"`
	MaxDepth       int           `json:"max_depth"`
	BuiltDepth     int           `json:"built_depth"`
	Complete       bool          `json:"complete"`
	CatalogVersion int           `json:"catalog_version,omitempty"`
	Updated        time.Time     `json:"updated"`
	Nodes          []CatalogNode `json:"nodes"`
}

// CatalogDriftModule describes a baseline code module not covered by any node
// in the persisted progressive catalog.
type CatalogDriftModule struct {
	ID    string   `json:"id"`
	Dir   string   `json:"dir"`
	Scope []string `json:"scope,omitempty"`
	Files int      `json:"files"`
	Bytes int64    `json:"bytes,omitempty"`
}

// CatalogDrift summarizes structural divergence between the persisted
// progressive catalog and the repository's current source tree.
type CatalogDrift struct {
	UncoveredModules []CatalogDriftModule `json:"uncovered_modules,omitempty"`
	ObsoleteNodes    []string             `json:"obsolete_nodes,omitempty"`
	UncoveredFiles   int                  `json:"uncovered_files,omitempty"`
	TotalCodeFiles   int                  `json:"total_code_files,omitempty"`
	UncoveredPercent int                  `json:"uncovered_percent,omitempty"`
}

// HasChanges reports whether the catalog has any uncovered modules or obsolete
// chapters whose scopes no longer match any repository files.
func (d CatalogDrift) HasChanges() bool {
	return len(d.UncoveredModules) > 0 || len(d.ObsoleteNodes) > 0
}

// Recompute derives aggregate task counts and completion percentage from Tasks.
func (p *ProgressSnapshot) Recompute() {
	if p == nil {
		return
	}
	p.Total = len(p.Tasks)
	p.Completed, p.Running, p.Failed, p.Skipped, p.Pending = 0, 0, 0, 0, 0
	for _, t := range p.Tasks {
		switch t.Status {
		case "published", "unchanged":
			p.Completed++
		case "running":
			p.Running++
		case "failed", "rejected":
			p.Failed++
		case "skipped":
			p.Skipped++
		default:
			p.Pending++
		}
	}
	if p.Total > 0 {
		done := p.Completed + p.Failed
		pct := float64(done) * 100 / float64(p.Total)
		p.Percent = math.Round(pct*10) / 10
	} else {
		p.Percent = 0
	}
}

// WriteProgress atomically persists the latest progressive run snapshot in the
// worktree state directory (outside the repository working tree).
func (s *Store) WriteProgress(snap ProgressSnapshot) error {
	state, err := s.OpenState(true)
	if err != nil {
		return err
	}
	defer state.Close()
	snap.SchemaVersion = SchemaVersion
	if snap.PID == 0 {
		snap.PID = os.Getpid()
	}
	snap.Updated = time.Now().UTC()
	snap.Recompute()
	if snap.Tasks == nil {
		snap.Tasks = []ProgressTask{}
	}
	return writeRecord(state, progressFileName, snap, maxProgressRecord)
}

// ReadProgress returns the latest progressive snapshot without acquiring locks
// or scanning repository files. When no snapshot exists, it returns (nil, nil).
func (s *Store) ReadProgress() (*ProgressSnapshot, error) {
	state, err := s.OpenState(false)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	defer state.Close()
	data, err := fsx.ReadRegularInRoot(state, progressFileName, maxProgressRecord)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var snap ProgressSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return nil, err
	}
	if snap.Tasks == nil {
		snap.Tasks = []ProgressTask{}
	}
	activeID := s.ActiveID()
	if snap.Active && (activeID == "" || (snap.RunID != "" && activeID != snap.RunID)) {
		snap.Active = false
		if snap.Stage == StageInitializing || snap.Stage == StageCatalogPlanning || snap.Stage == StageGenerating {
			for i := range snap.Tasks {
				if snap.Tasks[i].Status == "running" {
					snap.Tasks[i].Status = "pending"
				}
			}
			snap.Stage = StagePaused
			snap.Message = "上次生成已中断，可继续生成剩余页面"
		}
	}
	snap.Recompute()
	return &snap, nil
}

// WriteCatalog atomically persists the progressive hierarchical catalog plan in
// the worktree state directory and, when configured, mirrors it cleanly to
// <portableDir>/catalog.json so teams sharing Wiki over Git keep the catalog.
func (s *Store) WriteCatalog(cat CatalogPlan) error {
	state, err := s.OpenState(true)
	if err != nil {
		return err
	}
	defer state.Close()
	cat.SchemaVersion = SchemaVersion
	if cat.CatalogVersion <= 0 {
		if prev, _ := s.readLocalCatalog(state); prev != nil && prev.CatalogVersion > 0 {
			cat.CatalogVersion = prev.CatalogVersion + 1
		} else {
			cat.CatalogVersion = 1
		}
	}
	cat.Updated = time.Now().UTC()
	if cat.Nodes == nil {
		cat.Nodes = []CatalogNode{}
	}
	if err := writeRecord(state, catalogFileName, cat, maxProgressRecord); err != nil {
		return err
	}
	if s.portableDir != "" {
		if data, mErr := json.MarshalIndent(cat, "", "  "); mErr == nil {
			_ = os.MkdirAll(s.portableDir, 0o755)
			_ = atomicfs.WriteFile(filepath.Join(s.portableDir, catalogFileName), append(data, '\n'), 0o644)
		}
	}
	return nil
}

func (s *Store) readLocalCatalog(state *os.Root) (*CatalogPlan, error) {
	data, err := fsx.ReadRegularInRoot(state, catalogFileName, maxProgressRecord)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var cat CatalogPlan
	if err := json.Unmarshal(data, &cat); err != nil {
		return nil, err
	}
	if cat.Nodes == nil {
		cat.Nodes = []CatalogNode{}
	}
	return &cat, nil
}

func (s *Store) readPortableCatalog() (*CatalogPlan, error) {
	if s.portableDir == "" {
		return nil, nil
	}
	data, err := os.ReadFile(filepath.Join(s.portableDir, catalogFileName))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	if len(data) > maxProgressRecord {
		return nil, nil
	}
	var cat CatalogPlan
	if err := json.Unmarshal(data, &cat); err != nil {
		return nil, err
	}
	if cat.Nodes == nil {
		cat.Nodes = []CatalogNode{}
	}
	return &cat, nil
}

// ReadCatalog reads the saved hierarchical catalog plan for this worktree, or
// returns (nil, nil) if none has been planned yet. When portableDir is set,
// <portableDir>/catalog.json is consulted and hydrated into local StateDir
// cache; when portableAuth is true, the portable copy is authoritative.
func (s *Store) ReadCatalog() (*CatalogPlan, error) {
	var localCat *CatalogPlan
	state, err := s.OpenState(false)
	if err == nil {
		localCat, err = s.readLocalCatalog(state)
		state.Close()
		if err != nil {
			localCat = nil
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}

	portableCat, _ := s.readPortableCatalog()

	switch {
	case portableCat == nil && localCat == nil:
		return nil, nil
	case portableCat != nil && (s.portableAuth || localCat == nil || portableCat.Updated.After(localCat.Updated)):
		// Best-effort hydrate local StateDir cache.
		if st, oErr := s.OpenState(true); oErr == nil {
			_ = writeRecord(st, catalogFileName, *portableCat, maxProgressRecord)
			st.Close()
		}
		return portableCat, nil
	default:
		return localCat, nil
	}
}
