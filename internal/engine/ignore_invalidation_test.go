package engine_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/plan"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

// TestIgnoreRuleChangeInvalidatesKnowledge verifies Requirement 7 of the
// Universal Ignore Policy Engine: once a previously valid cited file becomes
// excluded by .rwikiignore or .repowikiignore, the entry immediately becomes
// stale, verify reports source_excluded, plan schedules a refresh, and
// resubmitting the excluded citation is refused.
func TestIgnoreRuleChangeInvalidatesKnowledge(t *testing.T) {
	testenv.Isolate(t)
	dir := testenv.GitProject(t, map[string]string{
		"pkg/a.go": "package pkg\n\nfunc A() int { return 1 }\n",
		"pkg/b.go": "package pkg\n\nfunc B() int { return 2 }\n",
	})
	e := testenv.Open(t, dir)
	ctx := context.Background()

	ent := entryWith("modules/pkg", knowledge.KindModule, "Pkg", "pkg summary",
		"# Purpose\nSee `pkg/a.go:1-3` and `pkg/b.go:1-3`.\n",
		knowledge.Source{Path: "pkg/a.go", Lines: knowledge.Lines{From: 1, To: 3}},
		knowledge.Source{Path: "pkg/b.go", Lines: knowledge.Lines{From: 1, To: 3}},
	)
	if res := submit(t, e, engine.SubmitOptions{}, ent); !res.Published {
		t.Fatalf("initial submit failed: %+v", res)
	}
	st, err := e.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.Knowledge.Fresh != 1 || st.Knowledge.Stale != 0 {
		t.Fatalf("initial status = %+v, want 1 fresh", st.Knowledge)
	}

	// Exclude tracked file pkg/a.go via .rwikiignore (knowledge exclusion overrides Git tracking).
	if err := os.WriteFile(filepath.Join(dir, ".rwikiignore"), []byte("pkg/a.go\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Reopen engine so policy reloads ignore files as a new CLI invocation does.
	e2 := testenv.Open(t, dir)

	ex := e2.ExplainPath("pkg/a.go")
	if ex.Allowed || ex.Reason != "ignored" || ex.MatchedRule == nil || ex.MatchedRule.Tier != "rwikiignore" {
		t.Fatalf("ExplainPath(pkg/a.go) = %+v, want excluded via rwikiignore", ex)
	}

	st2, err := e2.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st2.Knowledge.Fresh != 0 || st2.Knowledge.Stale != 1 {
		t.Fatalf("status after ignore change = %+v, want 0 fresh, 1 stale", st2.Knowledge)
	}

	ver, err := e2.Verify(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ver.Errors == 0 {
		t.Fatalf("verify after ignore change reported 0 errors, want source_excluded error: %+v", ver)
	}
	foundExcl := false
	for _, is := range ver.Issues {
		if is.Code == knowledge.CodeSourceExcluded {
			foundExcl = true
		}
	}
	if !foundExcl {
		t.Fatalf("verify issues = %+v, want %s", ver.Issues, knowledge.CodeSourceExcluded)
	}

	// Plan must schedule a refresh task for the invalidated entry.
	pl, err := e2.Plan(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	foundRefresh := false
	for _, tk := range pl.Tasks {
		if tk.ID == "modules/pkg" && tk.Action == plan.ActionRefresh {
			foundRefresh = true
		}
	}
	if !foundRefresh {
		t.Fatalf("plan tasks = %+v, want refresh for modules/pkg", pl.Tasks)
	}

	// Sources marks pkg/a.go as excluded.
	srcRes, err := e2.Sources(ctx, "modules/pkg", engine.SourcesOptions{Show: true})
	if err != nil {
		t.Fatal(err)
	}
	if srcRes.Freshness != evidence.Stale {
		t.Fatalf("sources freshness = %q, want stale", srcRes.Freshness)
	}
	if srcRes.Sources[0].State != evidence.SourceExcluded || srcRes.Sources[0].Excerpt != "" {
		t.Fatalf("source[0] = %+v, want excluded with no excerpt", srcRes.Sources[0])
	}

	// Resubmitting an entry that still cites pkg/a.go must be rejected.
	if res, err := e2.Submit(ctx, []*knowledge.Entry{ent}, engine.SubmitOptions{}); err == nil || res.Published {
		t.Fatalf("Submit citing newly ignored file succeeded: %+v, %v", res, err)
	}
}
