package observe_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/edynasty/RepoWiki/internal/observe"
)

func TestPortableCatalogMirrorAndAuthoritativeRead(t *testing.T) {
	home := t.TempDir()
	rwikiDir := filepath.Join(t.TempDir(), ".rwiki")
	if err := os.MkdirAll(rwikiDir, 0o755); err != nil {
		t.Fatal(err)
	}

	st := observe.NewWorktreeStore(home, "proj-1")
	st.SetPortableDir(rwikiDir)

	cat := observe.CatalogPlan{
		Language:   "zh-CN",
		MaxDepth:   3,
		BuiltDepth: 2,
		Complete:   true,
		Nodes: []observe.CatalogNode{
			{ID: "overview", Title: "项目总览", Kind: "overview", Level: 0, Order: 1},
		},
	}
	if err := st.WriteCatalog(cat); err != nil {
		t.Fatalf("WriteCatalog: %v", err)
	}

	portablePath := filepath.Join(rwikiDir, "catalog.json")
	if _, err := os.Stat(portablePath); err != nil {
		t.Fatalf("portable catalog.json not created: %v", err)
	}

	// Simulate a teammate cloning into a fresh machine with empty StateDir:
	// ReadCatalog must read from .rwiki/catalog.json and hydrate StateDir.
	freshStore := observe.NewWorktreeStore(t.TempDir(), "proj-fresh")
	freshStore.SetPortableDir(rwikiDir)
	got, err := freshStore.ReadCatalog()
	if err != nil {
		t.Fatalf("fresh ReadCatalog: %v", err)
	}
	if got == nil || len(got.Nodes) != 1 || got.Nodes[0].ID != "overview" {
		t.Fatalf("fresh ReadCatalog = %+v", got)
	}

	// When authoritative mode is enabled (Git sync active), .rwiki/catalog.json
	// wins over stale local StateDir even if StateDir has a newer timestamp.
	staleLocal := observe.CatalogPlan{
		Language: "zh-CN",
		Complete: true,
		Updated:  time.Now().UTC().Add(10 * time.Hour),
		Nodes: []observe.CatalogNode{
			{ID: "stale-local", Title: "Local", Kind: "module", Level: 0, Order: 1},
		},
	}
	// Write directly to local cache only.
	localOnly := observe.NewWorktreeStore(home, "proj-1")
	if err := localOnly.WriteCatalog(staleLocal); err != nil {
		t.Fatal(err)
	}
	st.SetPortableAuthoritative(true)
	authGot, err := st.ReadCatalog()
	if err != nil {
		t.Fatalf("authoritative ReadCatalog: %v", err)
	}
	if authGot == nil || len(authGot.Nodes) != 1 || authGot.Nodes[0].ID != "overview" {
		t.Fatalf("authoritative ReadCatalog = %+v, want portable overview", authGot)
	}
}
