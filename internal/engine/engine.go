// Package engine is RepoWiki's repository knowledge engine: it loads a
// project's knowledge entries, evaluates their freshness against the current
// files, ranks them for queries, validates and publishes submissions. Every
// front end (CLI, skills, hooks, generators) goes through it.
package engine

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"sync"

	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/index"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/project"
	"github.com/edynasty/RepoWiki/internal/store"
)

// Engine is an open project.
type Engine struct {
	P     *project.Project
	Root  *fsx.Root
	Store *store.Store

	// DisablePreviewOverlay skips composing feature-branch local preview entries
	// over the canonical knowledge store (used by sync/push operations).
	DisablePreviewOverlay bool

	checker *evidence.Checker

	loadOnce sync.Once
	loadErr  error
	items    []*Item
	byID     map[string]*Item
	invalid  []string
	idxOnce  sync.Once
	idx      *index.Index

	filesMu     sync.Mutex
	filesCached bool
	files       []plan.File
	filePaths   []string
}

// Item is a loaded entry file.
type Item struct {
	ID       string
	File     store.File
	Entry    *knowledge.Entry // nil when the file does not parse
	Err      error
	Sections []knowledge.Section
	// Preview is true when this entry comes from the current feature branch's
	// local incremental preview overlay rather than the canonical Wiki store.
	Preview bool

	fresh        *evidence.Freshness
	freshSources *evidence.Freshness
}

// Open discovers the project containing dir and opens it. Knowledge may be
// absent; operations that need it report project.ErrNotInitialized.
func Open(ctx context.Context, dir string) (*Engine, error) {
	p, err := project.Discover(ctx, dir)
	if err != nil {
		return nil, err
	}
	return OpenProject(p)
}

// OpenProject opens an already discovered project.
func OpenProject(p *project.Project) (*Engine, error) {
	root, err := p.OpenRoot()
	if err != nil {
		return nil, err
	}
	e := &Engine{
		P:     p,
		Root:  root,
		Store: store.New(p.StoreDir(), filepath.Join(p.StateDir(), "backups")),
	}
	e.checker = &evidence.Checker{Root: root, Inventory: e.fileInventory}
	if p.Initialized {
		if err := e.Store.Recover(); err != nil {
			root.Close()
			return nil, fmt.Errorf("recovering an interrupted publication: %w", err)
		}
	}
	return e, nil
}

// Close releases the project root.
func (e *Engine) Close() error { return e.Root.Close() }

// ExplainPath evaluates rel against path confinement, symlink rules, security
// hard limits, and the Universal Ignore Policy Engine.
func (e *Engine) ExplainPath(rel string) fsx.PathExplanation {
	return e.Root.Explain(rel)
}

// Reset drops loaded entries and cached file state, so the next call sees the
// files as they are now (used after publishing).
func (e *Engine) Reset() {
	e.loadOnce, e.idxOnce = sync.Once{}, sync.Once{}
	e.loadErr = nil
	e.items, e.byID, e.invalid, e.idx = nil, nil, nil, nil
	e.filesMu.Lock()
	e.filesCached = false
	e.files = nil
	e.filePaths = nil
	e.filesMu.Unlock()
	e.checker = &evidence.Checker{Root: e.Root, Inventory: e.fileInventory}
}

func (e *Engine) load() error {
	e.loadOnce.Do(func() {
		if err := e.P.Require(); err != nil {
			e.loadErr = err
			return
		}
		files, invalid, err := e.Store.Files()
		if err != nil {
			e.loadErr = err
			return
		}
		e.invalid = invalid
		e.byID = make(map[string]*Item, len(files))
		for _, f := range files {
			it := &Item{ID: f.ID, File: f}
			data, err := e.Store.Read(f.ID)
			if err == nil {
				it.Entry, err = knowledge.Parse(data)
			}
			if err != nil {
				it.Err = err
			} else {
				it.Sections = knowledge.Sections(it.Entry.Body)
			}
			e.items = append(e.items, it)
			e.byID[f.ID] = it
		}
		// Compose feature-branch local incremental preview overlay on top of
		// canonical entries when present for the current branch.
		if !e.DisablePreviewOverlay && e.P.Git != nil {
			branch := e.P.EffectiveBranch(context.Background())
			if pDir := project.PreviewDir(e.P.StateDir(), branch); pDir != "" {
				pStore := store.New(pDir, "")
				if pFiles, _, pErr := pStore.Files(); pErr == nil && len(pFiles) > 0 {
					for _, pf := range pFiles {
						pit := &Item{ID: pf.ID, File: pf, Preview: true}
						data, rErr := pStore.Read(pf.ID)
						if rErr == nil {
							pit.Entry, rErr = knowledge.Parse(data)
						}
						if rErr != nil {
							pit.Err = rErr
						} else {
							pit.Sections = knowledge.Sections(pit.Entry.Body)
						}
						if existing, ok := e.byID[pf.ID]; ok {
							for i := range e.items {
								if e.items[i] == existing {
									e.items[i] = pit
									break
								}
							}
						} else {
							e.items = append(e.items, pit)
						}
						e.byID[pf.ID] = pit
					}
					sort.Slice(e.items, func(i, j int) bool { return e.items[i].ID < e.items[j].ID })
				}
			}
		}
	})
	return e.loadErr
}

// searchIndex builds the BM25F index on first use: of the commands that load
// entries, only search ranks them, so read, sources and status skip the cost.
// Call it after a successful load.
func (e *Engine) searchIndex() *index.Index {
	e.idxOnce.Do(func() {
		docs := make([]*index.Doc, 0, len(e.items))
		for _, it := range e.items {
			if it.Err == nil {
				docs = append(docs, &index.Doc{Entry: it.Entry, Sections: it.Sections})
			}
		}
		e.idx = index.Build(docs)
	})
	return e.idx
}

// Items returns all entry files, sorted by id.
func (e *Engine) Items() ([]*Item, error) {
	if err := e.load(); err != nil {
		return nil, err
	}
	return e.items, nil
}

// Item returns one entry by id.
func (e *Engine) Item(id string) (*Item, error) {
	if err := e.load(); err != nil {
		return nil, err
	}
	it, ok := e.byID[id]
	if !ok {
		return nil, &Error{Code: CodeNotFound, Msg: fmt.Sprintf("no knowledge entry %q", id), Hint: suggestHint(e.closestIDs(id))}
	}
	if it.Err != nil {
		return nil, &Error{Code: CodeInvalidEntry, Msg: fmt.Sprintf("%s: %v", id, it.Err)}
	}
	return it, nil
}

// Freshness evaluates (once per engine) an entry's freshness including scope drift.
func (e *Engine) Freshness(ctx context.Context, it *Item) evidence.Freshness {
	if it.fresh == nil {
		f := e.checker.Check(ctx, it.Entry)
		it.fresh = &f
		it.freshSources = &f
	}
	return *it.fresh
}

// FreshnessSources evaluates an entry's cited sources without scanning the
// entire repository inventory for scope drift (used by overview/sources/refs
// where Drift is not reported).
func (e *Engine) FreshnessSources(it *Item) evidence.Freshness {
	if it.fresh != nil {
		return *it.fresh
	}
	if it.freshSources == nil {
		f := e.checker.CheckSources(it.Entry)
		it.freshSources = &f
	}
	return *it.freshSources
}

func (e *Engine) closestIDs(id string) []string {
	type cand struct {
		id string
		d  int
	}
	var cs []cand
	for _, it := range e.items {
		d := editDistance(id, it.ID)
		if d <= len(id)/2+2 || filepath.Base(it.ID) == filepath.Base(id) {
			cs = append(cs, cand{it.ID, d})
		}
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].d < cs[j].d || (cs[i].d == cs[j].d && cs[i].id < cs[j].id) })
	var out []string
	for i := 0; i < len(cs) && i < 3; i++ {
		out = append(out, cs[i].id)
	}
	return out
}

func suggestHint(ids []string) string {
	if len(ids) == 0 {
		return "list entries with: rwiki overview"
	}
	s := "did you mean"
	for i, id := range ids {
		if i > 0 {
			s += ","
		}
		s += " " + id
	}
	return s + "?"
}

func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			c := 1
			if ra[i-1] == rb[j-1] {
				c = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+c)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}

// Error is an engine error with a stable code (part of the CLI contract).
type Error struct {
	Code string
	Msg  string
	Hint string
}

func (e *Error) Error() string { return e.Msg }

// Error codes.
const (
	CodeNotInitialized = "not_initialized"
	CodeNotFound       = "not_found"
	CodeInvalidEntry   = "invalid_entry"
	CodeInvalidInput   = "invalid_input"
	CodeValidation     = "validation_failed"
	CodeConflict       = "conflict"
	CodeBusy           = "busy"
	CodeNoExecutor     = "no_executor"
	CodeBudget         = "budget_exhausted"
	CodeExecutor       = "executor_failed"
	CodeInternal       = "internal"
	// CodeSourceChanged is an issue code: a cited file changed between the
	// author reading it and the submission.
	CodeSourceChanged = "source_changed"
)

// CodeOf maps any error to a stable code.
func CodeOf(err error) string {
	var ee *Error
	switch {
	case err == nil:
		return ""
	case errors.As(err, &ee):
		return ee.Code
	case errors.Is(err, project.ErrNotInitialized):
		return CodeNotInitialized
	case errors.Is(err, store.ErrNotFound):
		return CodeNotFound
	case errors.Is(err, store.ErrBusy):
		return CodeBusy
	case errors.Is(err, store.ErrConflict):
		return CodeConflict
	}
	return CodeInternal
}
