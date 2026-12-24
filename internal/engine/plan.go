package engine

import (
	"context"
	"path/filepath"

	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/plan"
)

// ProjectFiles lists policy-allowed files with their sizes, cached for the
// lifetime of the Engine until Reset is called.
func (e *Engine) ProjectFiles(ctx context.Context) ([]plan.File, error) {
	e.filesMu.Lock()
	if e.filesCached {
		out := make([]plan.File, len(e.files))
		copy(out, e.files)
		e.filesMu.Unlock()
		return out, nil
	}
	e.filesMu.Unlock()

	entries, err := e.Root.FilesWithSize(ctx)
	if err != nil {
		return nil, err
	}
	files := make([]plan.File, len(entries))
	paths := make([]string, len(entries))
	for i, ent := range entries {
		files[i] = plan.File{Path: ent.Path, Size: ent.Size}
		paths[i] = ent.Path
	}

	e.filesMu.Lock()
	e.files = files
	e.filePaths = paths
	e.filesCached = true
	out := make([]plan.File, len(files))
	copy(out, files)
	e.filesMu.Unlock()
	return out, nil
}

// fileInventory returns cached policy-allowed file paths for scope checks.
func (e *Engine) fileInventory(ctx context.Context) ([]string, error) {
	if _, err := e.ProjectFiles(ctx); err != nil {
		return nil, err
	}
	e.filesMu.Lock()
	out := make([]string, len(e.filePaths))
	copy(out, e.filePaths)
	e.filesMu.Unlock()
	return out, nil
}

// Plan computes the knowledge tasks for the project.
func (e *Engine) Plan(ctx context.Context, includeCurated bool) (*plan.Result, error) {
	return e.plan(ctx, includeCurated, true)
}

// plan builds the task list. Without freshness it skips hashing every cited
// file: create tasks do not depend on it, refresh and extend tasks do.
func (e *Engine) plan(ctx context.Context, includeCurated, freshness bool) (*plan.Result, error) {
	if err := e.load(); err != nil {
		return nil, err
	}
	files, err := e.ProjectFiles(ctx)
	if err != nil {
		return nil, err
	}
	var existing []plan.Existing
	for _, it := range e.items {
		if it.Err != nil {
			continue
		}
		ex := plan.Existing{ID: it.ID, Kind: it.Entry.Kind, Scope: it.Entry.Scope, Managed: it.Entry.Managed, Cited: it.Entry.SourcePaths()}
		if freshness {
			f := e.Freshness(ctx, it)
			ex.Drifted = f.Drift != nil
			if f.State == evidence.Stale {
				ex.Stale = f.StaleSources()
			}
		}
		existing = append(existing, ex)
	}
	return plan.Build(plan.Inputs{
		Files:          files,
		Existing:       existing,
		Modules:        plan.Options{Explicit: e.P.Config.Modules},
		IncludeCurated: includeCurated,
	}), nil
}

// relatedResolver tells whether a related id names an entry, one in the
// same submission, or one the plan will create: while a knowledge base is
// being built, links to planned entries are expected and not reported.
type relatedResolver struct {
	e       *Engine
	ctx     context.Context
	extra   func(id string) bool
	planned map[string]bool
}

func (r *relatedResolver) known(id string) bool {
	if _, ok := r.e.byID[id]; ok || (r.extra != nil && r.extra(id)) {
		return true
	}
	if r.planned == nil {
		r.planned = map[string]bool{}
		if p, err := r.e.plan(r.ctx, true, false); err == nil {
			for _, t := range p.Tasks {
				if t.Action == plan.ActionCreate {
					r.planned[t.ID] = true
				}
			}
		}
		st := observe.NewWorktreeStore(r.e.P.Home, filepath.Base(r.e.P.StateDir()))
		st.SetPortableDir(r.e.P.StoreDir())
		st.SetPortableAuthoritative(r.e.P.Config.SyncEnabled())
		if cat, err := st.ReadCatalog(); err == nil && cat != nil {
			for _, n := range cat.Nodes {
				if n.ID != "" {
					r.planned[n.ID] = true
				}
			}
		}
	}
	return r.planned[id]
}

// Summary condenses a plan for status output.
func Summary(r *plan.Result) *PlanSummary {
	s := &PlanSummary{}
	for _, t := range r.Tasks {
		switch t.Action {
		case plan.ActionCreate:
			s.Missing++
		case plan.ActionRefresh:
			s.Stale++
		case plan.ActionExtend:
			s.Drifted++
		}
	}
	return s
}
