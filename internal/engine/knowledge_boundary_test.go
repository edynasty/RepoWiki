package engine

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/project"
)

// Contract A (FINAL-01): Engine.load must read every knowledge entry through
// Store.Read's confined boundary (never bypassing Store via direct os.ReadFile).
func TestContractAEngineLoadUsesStoreReadBoundary(t *testing.T) {
	t.Setenv("RWIKI_HOME", t.TempDir())
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := project.Discover(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Init(project.InitOptions{}); err != nil {
		t.Fatal(err)
	}
	e, err := Open(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()

	// 1. Oversized (>4MiB) entry file in knowledge/: Store.Read enforces
	// maxEntryBytes; if Engine.load bypassed Store.Read with os.ReadFile, it
	// would read and parse the oversized entry without error.
	bigBody := "---\nschema: 1\nid: overview\nkind: overview\ntitle: Overview\nsummary: Big\n---\n\n" + strings.Repeat("x", (4<<20)+1024) + "\n"
	if err := os.WriteFile(filepath.Join(e.Store.Dir, "overview.md"), []byte(bigBody), 0o644); err != nil {
		t.Fatal(err)
	}
	e.Reset()
	items, err := e.Items()
	if err != nil {
		t.Fatalf("Items: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if items[0].Err == nil {
		t.Fatal("Engine.load read an oversized (>4MiB) entry; it bypassed Store.Read's bounded reader")
	}

	// 2. Symlinked entry pointing to an outside sentinel must be classified
	// invalid and its content must never appear in Status, Verify, or Search.
	sentinel := filepath.Join(t.TempDir(), "secret-sentinel.md")
	const secretText = "SUPER_SECRET_SENTINEL_998877"
	if err := os.WriteFile(sentinel, []byte("---\nschema: 1\nid: leaked\nkind: guide\ntitle: "+secretText+"\nsummary: "+secretText+"\n---\n\n"+secretText+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(e.Store.Dir, "overview.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(sentinel, filepath.Join(e.Store.Dir, "leaked.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	e.Reset()
	st, err := e.Status(context.Background())
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if len(st.Invalid) != 1 || st.Invalid[0].ID != "leaked.md" {
		t.Fatalf("Status.Invalid = %+v, want [leaked.md]", st.Invalid)
	}
	if _, err := e.Item("leaked"); err == nil {
		t.Fatal("Item(leaked) succeeded on symlinked entry")
	} else if strings.Contains(err.Error(), secretText) {
		t.Fatalf("Item error leaked sentinel content: %v", err)
	}
	if got, _ := os.ReadFile(sentinel); !strings.Contains(string(got), secretText) {
		t.Fatal("external sentinel was modified")
	}
}
