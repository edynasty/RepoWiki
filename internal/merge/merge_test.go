package merge_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/gitx"
	"github.com/edynasty/RepoWiki/internal/merge"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func writeTempFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestMergeDriverManagedEnqueuesForceRegenerate(t *testing.T) {
	dir := t.TempDir()
	stateDir := filepath.Join(dir, "state")

	base := writeTempFile(t, dir, "base.md", "---\nid: order\ntitle: Order\nmanaged: true\n---\nBase body\n")
	ours := writeTempFile(t, dir, "ours.md", "---\nid: order\ntitle: Order\nmanaged: true\n---\nOurs body\n")
	theirs := writeTempFile(t, dir, "theirs.md", "---\nid: order\ntitle: Order\nmanaged: true\n---\nTheirs body\n")

	code, err := merge.RunMergeDriver(context.Background(), dir, stateDir, base, ours, theirs, ".rwiki/knowledge/order.md")
	if err != nil {
		t.Fatalf("RunMergeDriver: %v", err)
	}
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	got, _ := os.ReadFile(ours)
	if !strings.Contains(string(got), "Ours body") || strings.Contains(string(got), "<<<<<<<") {
		t.Fatalf("unexpected merged content:\n%s", got)
	}
	ids := merge.ForceRegenerateIDs(stateDir)
	if !slices.Equal(ids, []string{"order"}) {
		t.Fatalf("ForceRegenerateIDs = %v, want [order]", ids)
	}
}

func TestMergeDriverUnmanagedPreservesConflict(t *testing.T) {
	dir := t.TempDir()
	stateDir := filepath.Join(dir, "state")

	base := writeTempFile(t, dir, "base.md", "---\nid: guide\ntitle: Guide\nmanaged: false\n---\nRule 1\n")
	ours := writeTempFile(t, dir, "ours.md", "---\nid: guide\ntitle: Guide\nmanaged: false\n---\nRule 1 (ours)\n")
	theirs := writeTempFile(t, dir, "theirs.md", "---\nid: guide\ntitle: Guide\nmanaged: false\n---\nRule 1 (theirs)\n")

	code, err := merge.RunMergeDriver(context.Background(), dir, stateDir, base, ours, theirs, ".rwiki/knowledge/guide.md")
	if err != nil {
		t.Fatalf("RunMergeDriver: %v", err)
	}
	if code == 0 {
		t.Fatalf("expected non-zero exit code for conflicting unmanaged entry, got 0")
	}
	got, _ := os.ReadFile(ours)
	if !strings.Contains(string(got), "<<<<<<<") {
		t.Fatalf("expected git conflict markers in unmanaged entry:\n%s", got)
	}
	if ids := merge.ForceRegenerateIDs(stateDir); len(ids) != 0 {
		t.Fatalf("unmanaged entry must not enter force-regenerate queue: %v", ids)
	}
}

func TestSetupMergeDriverAndResolveConflicts(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	dir := testenv.GitProject(t, map[string]string{
		".rwiki/config.yaml":          "version: 1\nlanguage: zh-CN\n",
		".rwiki/knowledge/managed.md": "---\nid: managed\ntitle: Managed\nmanaged: true\n---\nBase\n",
		".rwiki/knowledge/curated.md": "---\nid: curated\ntitle: Curated\nmanaged: false\n---\nBase rule\n",
		"main.go":                     "package main\n",
	})
	ctx := context.Background()
	repo, err := gitx.Find(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	stateDir := t.TempDir()

	// Setup and verify git config + .gitattributes.
	st, err := merge.SetupMergeDriver(ctx, repo, "rwiki", false)
	if err != nil {
		t.Fatalf("SetupMergeDriver: %v", err)
	}
	if !st.MergeDriverInstalled || !st.GitattributesConfigured {
		t.Fatalf("expected driver installed & gitattributes configured: %+v", st)
	}

	// Uninstall so we can create real Git merge conflicts for ResolveConflicts to handle.
	st2, err := merge.SetupMergeDriver(ctx, repo, "rwiki", true)
	if err != nil {
		t.Fatalf("Uninstall merge driver: %v", err)
	}
	if st2.MergeDriverInstalled || st2.GitattributesConfigured {
		t.Fatalf("expected driver uninstalled: %+v", st2)
	}

	// Create two diverging branches that both edit managed.md and curated.md.
	testenv.Git(t, dir, "checkout", "-b", "feat/a")
	_ = os.WriteFile(filepath.Join(dir, ".rwiki/knowledge/managed.md"), []byte("---\nid: managed\ntitle: Managed\nmanaged: true\n---\nFeat A\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, ".rwiki/knowledge/curated.md"), []byte("---\nid: curated\ntitle: Curated\nmanaged: false\n---\nFeat A rule\n"), 0o644)
	testenv.Git(t, dir, "add", ".rwiki/knowledge/managed.md", ".rwiki/knowledge/curated.md")
	testenv.Git(t, dir, "commit", "-q", "-m", "feat a")

	testenv.Git(t, dir, "checkout", "-")
	_ = os.WriteFile(filepath.Join(dir, ".rwiki/knowledge/managed.md"), []byte("---\nid: managed\ntitle: Managed\nmanaged: true\n---\nMain\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, ".rwiki/knowledge/curated.md"), []byte("---\nid: curated\ntitle: Curated\nmanaged: false\n---\nMain rule\n"), 0o644)
	testenv.Git(t, dir, "add", ".rwiki/knowledge/managed.md", ".rwiki/knowledge/curated.md")
	testenv.Git(t, dir, "commit", "-q", "-m", "main edit")

	// Merge feat/a -> produces conflicts on both files.
	testenv.Git(t, dir, "config", "user.name", "Test")
	testenv.Git(t, dir, "config", "user.email", "test@example.com")
	if _, mErr := repo.Run(ctx, "merge", "feat/a"); mErr == nil {
		t.Fatal("expected merge conflict, got clean merge")
	}

	res, err := merge.ResolveConflicts(ctx, repo, stateDir)
	if err != nil {
		t.Fatalf("ResolveConflicts: %v", err)
	}
	if !slices.Contains(res.Resolved, ".rwiki/knowledge/managed.md") {
		t.Fatalf("expected managed.md resolved, got %+v", res)
	}
	if len(res.ManualRequired) != 1 || res.ManualRequired[0].Path != ".rwiki/knowledge/curated.md" {
		t.Fatalf("expected curated.md in ManualRequired, got %+v", res.ManualRequired)
	}
	if !slices.Contains(merge.ForceRegenerateIDs(stateDir), "managed") {
		t.Fatalf("expected managed in force-regenerate queue, got %v", merge.ForceRegenerateIDs(stateDir))
	}
}
