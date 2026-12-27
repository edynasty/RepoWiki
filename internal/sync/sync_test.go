package sync_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/project"
	wikisync "github.com/edynasty/RepoWiki/internal/sync"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func initBareRemote(t *testing.T, workDir string) string {
	t.Helper()
	bare := filepath.Join(t.TempDir(), "remote.git")
	testenv.Git(t, filepath.Dir(bare), "init", "--bare", "-q", bare)
	testenv.Git(t, workDir, "remote", "add", "origin", bare)
	testenv.Git(t, workDir, "config", "user.name", "Tester")
	testenv.Git(t, workDir, "config", "user.email", "tester@example.com")
	testenv.Git(t, workDir, "push", "-q", "-u", "origin", "main")
	return bare
}

func TestValidateTargetBlocksCodeBranches(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	dir := testenv.GitProject(t, map[string]string{"main.go": "package main\n"})
	ctx := context.Background()
	p, err := project.Discover(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"main", "master", "dev", "develop", "release/1.0", "HEAD", "-bad"} {
		cfg := wikisync.EffectiveConfig{
			Mode:       wikisync.ModeGitBranch,
			TargetType: wikisync.TargetSameRepoBranch,
			Remote:     "origin",
			Branch:     bad,
		}
		if err := wikisync.ValidateTarget(ctx, p, cfg); err == nil {
			t.Errorf("ValidateTarget accepted forbidden branch %q", bad)
		}
	}
	// Reject file:// and option injection in external-repo URL.
	for _, badURL := range []string{"file:///tmp/repo.git", "--upload-pack=evil", "ext::sh -c id"} {
		cfg := wikisync.EffectiveConfig{
			Mode:       wikisync.ModeGitBranch,
			TargetType: wikisync.TargetExternalRepo,
			RemoteURL:  badURL,
			Branch:     "rwiki-docs",
		}
		if err := wikisync.ValidateTarget(ctx, p, cfg); err == nil {
			t.Errorf("ValidateTarget accepted unsafe external URL %q", badURL)
		}
	}
}

func TestGitBranchPushPullAndPreserveTeammatePages(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	t.Setenv("RWIKI_HOME", t.TempDir())

	// Machine A sets up project + bare remote (simulating Codeup).
	dirA := testenv.GitProject(t, map[string]string{
		"main.go": "package main\nfunc main() {}\n",
	})
	bare := initBareRemote(t, dirA)
	ctx := context.Background()

	engA := testenv.Open(t, dirA)
	defer engA.Close()

	// Write a managed page + a curated page locally on Machine A.
	managedPage := "---\nid: overview\nkind: overview\ntitle: Overview\nmanaged: true\n---\n# Overview A\n"
	curatedPage := "---\nid: guide\nkind: guide\ntitle: Guide\nmanaged: false\n---\n# Team Guide\n"
	if err := os.WriteFile(filepath.Join(dirA, ".rwiki/knowledge/overview.md"), []byte(managedPage), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dirA, ".rwiki/knowledge/guide.md"), []byte(curatedPage), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := wikisync.EffectiveConfig{
		Mode:           wikisync.ModeGitBranch,
		TargetType:     wikisync.TargetSameRepoBranch,
		Remote:         "origin",
		Branch:         "rwiki-docs",
		SourceBranch:   "main",
		HookBranches:   []string{"main"},
		Role:           wikisync.RolePublisher,
		AutoPull:       true,
		AutoUpdate:     true,
		AutoEvolve:     true,
		ExcludeLocally: true,
	}
	if err := wikisync.SaveEffectiveConfig(ctx, engA.P, cfg); err != nil {
		t.Fatalf("SaveEffectiveConfig: %v", err)
	}

	// Verify .git/info/exclude got the marker block so code branch stays clean.
	excludeBytes, err := os.ReadFile(filepath.Join(engA.P.Git.CommonDir, "info", "exclude"))
	if err != nil || !strings.Contains(string(excludeBytes), "# >>> rwiki-exclude >>>") {
		t.Fatalf("expected rwiki-exclude block in .git/info/exclude, got: %s (%v)", excludeBytes, err)
	}

	// Push from Machine A creates orphan rwiki-docs branch with README.md, manifest.json, config.yaml, knowledge/.
	pushA, err := wikisync.Push(ctx, engA, wikisync.PushOptions{})
	if err != nil {
		t.Fatalf("Push(A): %v", err)
	}
	if !pushA.OK || !pushA.Changed || pushA.Pages < 2 {
		t.Fatalf("unexpected Push(A) result: %+v", pushA)
	}

	// Machine B freshly clones the repo (no .rwiki/ exists yet on main!).
	dirB := filepath.Join(t.TempDir(), "cloneB")
	testenv.Git(t, filepath.Dir(dirB), "clone", "-q", bare, dirB)
	testenv.Git(t, dirB, "config", "user.name", "Teammate")
	testenv.Git(t, dirB, "config", "user.email", "teammate@example.com")

	pB, err := project.Discover(ctx, dirB)
	if err != nil {
		t.Fatal(err)
	}
	// Configure Machine B as git-branch reader/maintainer before pulling.
	cfgB := cfg
	cfgB.Role = wikisync.RoleMaintainer
	// Pull on fresh clone must materialize .rwiki/config.yaml + knowledge + manifest!
	pullB, err := wikisync.PullIntoProject(ctx, pB, cfgB, wikisync.PullOptions{})
	if err != nil {
		t.Fatalf("Pull(B): %v", err)
	}
	if !pullB.OK || pullB.Pages < 2 {
		t.Fatalf("unexpected Pull(B): %+v", pullB)
	}
	if _, err := os.Stat(filepath.Join(dirB, ".rwiki/config.yaml")); err != nil {
		t.Fatalf("fresh clone pull did not materialize .rwiki/config.yaml: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dirB, ".rwiki/manifest.json")); err != nil {
		t.Fatalf("fresh clone pull did not materialize .rwiki/manifest.json: %v", err)
	}

	// Teammate B adds a new page and pushes.
	engB, err := engine.Open(ctx, dirB)
	if err != nil {
		t.Fatal(err)
	}
	defer engB.Close()
	if err := wikisync.SaveEffectiveConfig(ctx, engB.P, cfgB); err != nil {
		t.Fatal(err)
	}
	teammatePage := "---\nid: payments\nkind: module\ntitle: Payments\nmanaged: true\n---\n# Payments\n"
	if err := os.WriteFile(filepath.Join(dirB, ".rwiki/knowledge/payments.md"), []byte(teammatePage), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := wikisync.Push(ctx, engB, wikisync.PushOptions{}); err != nil {
		t.Fatalf("Push(B): %v", err)
	}

	// Machine A edits overview.md and pushes WITHOUT pulling first:
	// 3-way reconciliation must preserve B's payments.md on remote AND mirror it back to A!
	updatedOverview := "---\nid: overview\nkind: overview\ntitle: Overview\nmanaged: true\n---\n# Overview A v2\n"
	if err := os.WriteFile(filepath.Join(dirA, ".rwiki/knowledge/overview.md"), []byte(updatedOverview), 0o644); err != nil {
		t.Fatal(err)
	}
	pushA2, err := wikisync.Push(ctx, engA, wikisync.PushOptions{})
	if err != nil {
		t.Fatalf("Push(A2): %v", err)
	}
	if !pushA2.OK || len(pushA2.PreservedRemote) == 0 {
		t.Fatalf("expected teammate page preserved, got %+v", pushA2)
	}
	if _, err := os.Stat(filepath.Join(dirA, ".rwiki/knowledge/payments.md")); err != nil {
		t.Fatalf("preserved teammate page was not mirrored back to Machine A: %v", err)
	}

	// Verify human-authored (managed: false) conflict aborts push safely without overwriting!
	if err := os.WriteFile(filepath.Join(dirB, ".rwiki/knowledge/guide.md"), []byte("---\nid: guide\nkind: guide\ntitle: Guide\nmanaged: false\n---\n# Guide B\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := wikisync.Push(ctx, engB, wikisync.PushOptions{}); err != nil {
		t.Fatalf("Push(B guide): %v", err)
	}
	if err := os.WriteFile(filepath.Join(dirA, ".rwiki/knowledge/guide.md"), []byte("---\nid: guide\nkind: guide\ntitle: Guide\nmanaged: false\n---\n# Guide A conflicting\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	conflictPush, err := wikisync.Push(ctx, engA, wikisync.PushOptions{})
	if err != nil {
		t.Fatalf("expected structured conflict result, got error: %v", err)
	}
	if conflictPush.OK || len(conflictPush.Conflicts) == 0 {
		t.Fatalf("expected managed:false conflict to abort push safely, got: %+v", conflictPush)
	}

	// Verify sync history returns commits on rwiki-docs.
	hist, err := wikisync.History(ctx, engA, 5)
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if len(hist.Commits) < 2 {
		t.Fatalf("expected >=2 commits in rwiki-docs history, got %+v", hist)
	}
}

func TestInspectStatusFast(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	t.Setenv("RWIKI_HOME", t.TempDir())

	dir := testenv.GitProject(t, map[string]string{
		"main.go": "package main\nfunc main() {}\n",
	})
	ctx := context.Background()
	eng := testenv.Open(t, dir)
	defer eng.Close()

	staleEntry := "---\nid: overview\nkind: overview\ntitle: Overview\nbasis: source\nmanaged: true\nsources:\n  - path: main.go\n    hash: 0000000000000000\n---\n# Overview\n"
	if err := os.WriteFile(filepath.Join(dir, ".rwiki/knowledge/overview.md"), []byte(staleEntry), 0o644); err != nil {
		t.Fatal(err)
	}
	eng.Reset()

	rep, err := wikisync.InspectStatus(ctx, eng, wikisync.StatusOptions{Fast: true})
	if err != nil {
		t.Fatalf("InspectStatus(Fast): %v", err)
	}
	if rep.Pages != 1 {
		t.Errorf("Pages = %d, want 1", rep.Pages)
	}
	if rep.WikiStorage != wikisync.ModeLocal {
		t.Errorf("WikiStorage = %q, want %q", rep.WikiStorage, wikisync.ModeLocal)
	}
	if rep.SourceBranch == "" || rep.CurrentBranch == "" {
		t.Errorf("expected non-empty branches, got source=%q current=%q", rep.SourceBranch, rep.CurrentBranch)
	}
	if rep.Status != wikisync.StatusOutdated {
		t.Errorf("Status = %q, want %q", rep.Status, wikisync.StatusOutdated)
	}
	if rep.AffectedPages != 1 || len(rep.AffectedEntries) != 1 || rep.AffectedEntries[0] != "overview" {
		t.Errorf("Affected = %d %v, want 1 [overview]", rep.AffectedPages, rep.AffectedEntries)
	}
}

func TestLoadEffectiveConfigAutoEvolveDefaultsTrue(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	t.Setenv("RWIKI_HOME", t.TempDir())

	dir := testenv.GitProject(t, map[string]string{"main.go": "package main\n"})
	ctx := context.Background()
	p, err := project.Discover(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}

	// 1. No sync-local.json at all -> AutoEvolve and ExcludeLocally default true.
	cfg := wikisync.LoadEffectiveConfig(ctx, p)
	if !cfg.AutoEvolve {
		t.Fatalf("default AutoEvolve without sync-local.json = false, want true")
	}
	if !cfg.ExcludeLocally {
		t.Fatalf("default ExcludeLocally without sync-local.json = false, want true")
	}

	// 2. Legacy sync-local.json without autoEvolve key -> AutoEvolve still defaults true.
	if err := os.MkdirAll(p.StateDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.StateDir(), "sync-local.json"), []byte(`{"role":"maintainer","autoUpdate":true}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg = wikisync.LoadEffectiveConfig(ctx, p)
	if !cfg.AutoEvolve {
		t.Fatalf("AutoEvolve with legacy sync-local.json omitting autoEvolve = false, want true")
	}

	// 3. Explicit opt-out saved via SaveEffectiveConfig -> AutoEvolve is false.
	cfg.AutoEvolve = false
	if err := wikisync.SaveEffectiveConfig(ctx, p, cfg); err != nil {
		t.Fatalf("SaveEffectiveConfig(AutoEvolve=false): %v", err)
	}
	cfg = wikisync.LoadEffectiveConfig(ctx, p)
	if cfg.AutoEvolve {
		t.Fatalf("AutoEvolve after explicit opt-out = true, want false")
	}

	// 4. Re-enabling AutoEvolve -> AutoEvolve is true.
	cfg.AutoEvolve = true
	if err := wikisync.SaveEffectiveConfig(ctx, p, cfg); err != nil {
		t.Fatalf("SaveEffectiveConfig(AutoEvolve=true): %v", err)
	}
	cfg = wikisync.LoadEffectiveConfig(ctx, p)
	if !cfg.AutoEvolve {
		t.Fatalf("AutoEvolve after re-enable = false, want true")
	}
}
