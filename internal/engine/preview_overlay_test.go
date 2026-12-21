package engine_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/project"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func TestFeatureBranchPreviewOverlayComposesOverMainWiki(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	t.Setenv("RWIKI_HOME", t.TempDir())

	dir := testenv.GitProject(t, map[string]string{
		"main.go": "package main\nfunc main() {}\n",
	})
	eng := testenv.Open(t, dir)
	eng.Close()

	// Write a main Wiki entry.
	mainEntry := "---\nid: order\nkind: module\ntitle: Order Main\nsummary: Main order docs\nbasis: source\nmanaged: true\n---\n# Order Main\n\nMain body.\n"
	if err := os.WriteFile(filepath.Join(dir, ".rwiki/knowledge/order.md"), []byte(mainEntry), 0o644); err != nil {
		t.Fatal(err)
	}

	// Switch to feature/order branch and drop a local preview overlay in StateDir.
	testenv.Git(t, dir, "checkout", "-b", "feature/order")
	ctx := context.Background()
	p, err := project.Discover(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	previewDir := project.PreviewKnowledgeDir(p.StateDir(), "feature/order")
	if err := os.MkdirAll(previewDir, 0o755); err != nil {
		t.Fatal(err)
	}
	overrideEntry := "---\nid: order\nkind: module\ntitle: Order Preview\nsummary: Feature preview\nbasis: source\nmanaged: true\n---\n# Order Preview\n\nFeature refund logic.\n"
	newPreviewEntry := "---\nid: refund\nkind: module\ntitle: Refund Preview\nsummary: New refund chapter\nbasis: source\nmanaged: true\n---\n# Refund Preview\n\nRefund flow.\n"
	if err := os.WriteFile(filepath.Join(previewDir, "order.md"), []byte(overrideEntry), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(previewDir, "refund.md"), []byte(newPreviewEntry), 0o644); err != nil {
		t.Fatal(err)
	}

	eng2, err := engine.Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer eng2.Close()

	rd, err := eng2.Read(ctx, "order", engine.ReadOptions{NoDrift: true})
	if err != nil {
		t.Fatalf("Read(order): %v", err)
	}
	if !rd.Preview || !strings.Contains(rd.Content, "Feature refund logic.") {
		t.Fatalf("expected preview override for order, got preview=%v content=%q", rd.Preview, rd.Content)
	}

	rdNew, err := eng2.Read(ctx, "refund", engine.ReadOptions{NoDrift: true})
	if err != nil {
		t.Fatalf("Read(refund): %v", err)
	}
	if !rdNew.Preview || rdNew.Title != "Refund Preview" {
		t.Fatalf("expected new preview entry refund, got %+v", rdNew)
	}

	// Switching back to main must NOT see feature/order preview.
	testenv.Git(t, dir, "checkout", "main")
	engMain, err := engine.Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer engMain.Close()
	rdMain, err := engMain.Read(ctx, "order", engine.ReadOptions{NoDrift: true})
	if err != nil {
		t.Fatalf("Read(order on main): %v", err)
	}
	if rdMain.Preview || !strings.Contains(rdMain.Content, "Main body.") {
		t.Fatalf("main branch leaked preview overlay: preview=%v content=%q", rdMain.Preview, rdMain.Content)
	}
}
