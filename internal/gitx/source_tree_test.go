package gitx_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/edynasty/RepoWiki/internal/gitx"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func TestSourceTreeHashIgnoresWikiFiles(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	dir := testenv.GitProject(t, map[string]string{
		"main.go":               "package main\nfunc main() {}\n",
		".rwiki/config.yaml":    "version: 1\nlanguage: zh-CN\n",
		".rwiki/knowledge/a.md": "# A\n",
	})
	ctx := context.Background()
	repo, err := gitx.Find(ctx, dir)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	h1, err := repo.SourceTreeHash(ctx, "HEAD", "")
	if err != nil || h1 == "" {
		t.Fatalf("SourceTreeHash(1): %q, %v", h1, err)
	}

	// Commit modifying only .rwiki files must produce identical SourceTreeHash
	// and be flagged as wiki-only.
	if err := os.WriteFile(filepath.Join(dir, ".rwiki", "knowledge", "a.md"), []byte("# A updated\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testenv.Git(t, dir, "add", ".rwiki/knowledge/a.md")
	testenv.Git(t, dir, "commit", "-q", "-m", "docs: update wiki")
	headWiki := repo.Head(ctx)

	h2, err := repo.SourceTreeHash(ctx, headWiki, "")
	if err != nil {
		t.Fatalf("SourceTreeHash(2): %v", err)
	}
	if h1 != h2 {
		t.Fatalf("SourceTreeHash changed after wiki-only commit: %s != %s", h1, h2)
	}
	if !repo.CommitOnlyTouchesWiki(ctx, headWiki, "") {
		t.Fatalf("CommitOnlyTouchesWiki(%s) = false, want true", headWiki)
	}

	// Commit modifying source code must change SourceTreeHash and NOT be wiki-only.
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nfunc main() { println(1) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testenv.Git(t, dir, "add", "main.go")
	testenv.Git(t, dir, "commit", "-q", "-m", "feat: update main")
	headCode := repo.Head(ctx)

	h3, err := repo.SourceTreeHash(ctx, headCode, "")
	if err != nil {
		t.Fatalf("SourceTreeHash(3): %v", err)
	}
	if h3 == h2 {
		t.Fatalf("SourceTreeHash unchanged after code commit: %s", h3)
	}
	if repo.CommitOnlyTouchesWiki(ctx, headCode, "") {
		t.Fatalf("CommitOnlyTouchesWiki(%s) = true, want false", headCode)
	}
}
