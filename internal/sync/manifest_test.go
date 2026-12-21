package sync_test

import (
	"path/filepath"
	"testing"
	"time"

	wikisync "github.com/edynasty/RepoWiki/internal/sync"
)

func TestManifestReadWrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "manifest.json")

	want := wikisync.Manifest{
		SchemaVersion: 1,
		Source: wikisync.ManifestSource{
			Branch: "main",
			Commit: "a8f3c21",
			Tree:   "e53c892",
		},
		Language:       "zh-CN",
		GeneratedAt:    time.Date(2026, 12, 21, 10, 30, 0, 0, time.UTC),
		Pages:          48,
		CatalogVersion: 12,
	}
	if err := wikisync.WriteManifest(path, want); err != nil {
		t.Fatalf("WriteManifest: %v", err)
	}
	got, err := wikisync.ReadManifest(path)
	if err != nil {
		t.Fatalf("ReadManifest: %v", err)
	}
	if got == nil {
		t.Fatal("ReadManifest returned nil")
	}
	if got.Source.Branch != "main" || got.Source.Commit != "a8f3c21" || got.Source.Tree != "e53c892" {
		t.Fatalf("unexpected source: %+v", got.Source)
	}
	if got.Pages != 48 || got.CatalogVersion != 12 || got.Language != "zh-CN" {
		t.Fatalf("unexpected manifest fields: %+v", got)
	}
}
