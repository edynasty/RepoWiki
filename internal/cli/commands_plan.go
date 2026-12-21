package cli

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/generate"
	"github.com/edynasty/RepoWiki/internal/observe"
	"github.com/edynasty/RepoWiki/internal/plan"
)

type planCommandOutput struct {
	*plan.Result
	HasProgressiveCatalog bool                  `json:"has_progressive_catalog,omitempty"`
	CatalogDrift          *observe.CatalogDrift `json:"catalog_drift,omitempty"`
}

func cmdPlan(ctx context.Context, env *Env, args []string) error {
	f := newFlags("plan", 0, 0)
	all := f.Bool("all", "include refresh tasks for curated entries (never executed automatically)")
	if _, err := f.Parse(args); err != nil {
		return err
	}
	eng, err := openEngine(ctx, env)
	if err != nil {
		return err
	}
	defer eng.Close()
	res, err := eng.Plan(ctx, *all)
	if err != nil {
		return err
	}
	outPayload := planCommandOutput{Result: res}
	st := observe.NewWorktreeStore(eng.P.Home, filepath.Base(eng.P.StateDir()))
	st.SetPortableDir(eng.P.StoreDir())
	st.SetPortableAuthoritative(eng.P.Config.SyncEnabled())
	if cat, catErr := st.ReadCatalog(); catErr == nil && cat != nil && cat.Complete && len(cat.Nodes) > 0 {
		outPayload.HasProgressiveCatalog = true
		if files, fErr := eng.ProjectFiles(ctx); fErr == nil {
			drift := generate.DetectCatalogDrift(cat, files, res)
			outPayload.CatalogDrift = &drift
		}
	}
	output(env, outPayload, func(w io.Writer) {
		fmt.Fprintf(w, "knowledge plan: %d tasks; %d modules discovered; module entries cover %d%% of %d code files\n",
			len(res.Tasks), len(res.Modules), res.Coverage.Percent, res.Coverage.CodeFiles)
		width := 0
		for _, t := range res.Tasks {
			width = max(width, len(t.ID))
		}
		for i, t := range res.Tasks {
			fmt.Fprintf(w, "%3d. %-7s %-*s", i+1, t.Action, width, t.ID)
			switch {
			case len(t.Stale) > 0:
				fmt.Fprintf(w, "  changed: %s", strings.Join(t.Stale, ", "))
			case len(t.Scope) > 0:
				fmt.Fprintf(w, "  %s (%s)", strings.Join(t.Scope, " "), plural(t.Files, "file"))
			}
			fmt.Fprintln(w)
		}
		if outPayload.CatalogDrift != nil && outPayload.CatalogDrift.HasChanges() {
			fmt.Fprintf(w, "progressive catalog drift: %d uncovered module(s), %d obsolete chapter(s); run 'rwiki update --create --progressive-catalog --evolve-catalog'\n",
				len(outPayload.CatalogDrift.UncoveredModules), len(outPayload.CatalogDrift.ObsoleteNodes))
		}
		if len(res.Tasks) == 0 {
			fmt.Fprintln(w, "Nothing to do: every planned entry exists and no managed entry is stale.")
			return
		}
		fmt.Fprintln(w, "next: 'rwiki plan --json' for briefs and files to read; write entries ('rwiki help entry') and 'rwiki submit' them, or run 'rwiki generate'")
	})
	return nil
}

// addStatusExtras adds the plan summary, git hook state and recorded events
// to a status report. Failures here never fail status.
func addStatusExtras(ctx context.Context, eng *engine.Engine, res *engine.StatusResult) {
	if !eng.P.Initialized {
		return
	}
	if p, err := eng.Plan(ctx, false); err == nil {
		res.Plan = engine.Summary(p)
	}
	statusHooks(ctx, eng, res)
}

// plural renders "1 file" or "3 files".
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(n) + " " + noun + "s"
}
