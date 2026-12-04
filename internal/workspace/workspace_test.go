package workspace_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/workspace"
)

func TestWorkspaceRefusesLinkedOrNonDirRwiki(t *testing.T) {
	const sentinel = "NEON_OUTSIDE_WS_SENTINEL_4421"

	if runtime.GOOS != "windows" {
		t.Run("symlinked .rwiki directory refused on Find, Load, Save", func(t *testing.T) {
			base := t.TempDir()
			outside := filepath.Join(base, "outside")
			if err := os.MkdirAll(outside, 0o755); err != nil {
				t.Fatal(err)
			}
			outsideFile := filepath.Join(outside, "workspace.yaml")
			orig := "version: " + sentinel + "\n"
			if err := os.WriteFile(outsideFile, []byte(orig), 0o600); err != nil {
				t.Fatal(err)
			}
			root := filepath.Join(base, "ws")
			if err := os.MkdirAll(root, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, filepath.Join(root, ".rwiki")); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}

			if _, err := workspace.Find(root); err == nil || strings.Contains(err.Error(), sentinel) {
				t.Fatalf("Find followed linked .rwiki or leaked sentinel: err=%v", err)
			}
			if _, err := workspace.Load(root); err == nil || strings.Contains(err.Error(), sentinel) {
				t.Fatalf("Load followed linked .rwiki or leaked sentinel: err=%v", err)
			}
			w := &workspace.Workspace{Version: 1, Name: "test", Root: root}
			if err := w.Save(); err == nil {
				t.Fatal("Save wrote through linked .rwiki")
			}
			got, err := os.ReadFile(outsideFile)
			if err != nil || string(got) != orig {
				t.Fatalf("outside sentinel modified: %q, %v", got, err)
			}
		})

		t.Run("symlinked workspace.yaml refused on Find, Load, Save", func(t *testing.T) {
			base := t.TempDir()
			outside := filepath.Join(base, "outside.yaml")
			orig := "version: " + sentinel + "\n"
			if err := os.WriteFile(outside, []byte(orig), 0o600); err != nil {
				t.Fatal(err)
			}
			root := filepath.Join(base, "ws")
			if err := os.MkdirAll(filepath.Join(root, ".rwiki"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, filepath.Join(root, ".rwiki", "workspace.yaml")); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			if _, err := workspace.Find(root); err == nil || strings.Contains(err.Error(), sentinel) {
				t.Fatalf("Find accepted linked workspace.yaml or leaked sentinel: err=%v", err)
			}
			if _, err := workspace.Load(root); err == nil || strings.Contains(err.Error(), sentinel) {
				t.Fatalf("Load accepted linked workspace.yaml or leaked sentinel: err=%v", err)
			}
			w := &workspace.Workspace{Version: 1, Name: "test", Root: root}
			if err := w.Save(); err == nil {
				t.Fatal("Save overwrote linked workspace.yaml")
			}
			got, err := os.ReadFile(outside)
			if err != nil || string(got) != orig {
				t.Fatalf("outside sentinel modified: %q, %v", got, err)
			}
		})
	}

	t.Run("non-directory .rwiki refused on Find, Load, Save", func(t *testing.T) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, ".rwiki"), []byte("not a dir"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := workspace.Find(root); err == nil {
			t.Fatal("Find accepted regular file .rwiki")
		}
		if _, err := workspace.Load(root); err == nil {
			t.Fatal("Load accepted regular file .rwiki")
		}
		w := &workspace.Workspace{Version: 1, Name: "test", Root: root}
		if err := w.Save(); err == nil {
			t.Fatal("Save accepted regular file .rwiki")
		}
	})

	t.Run("YAML parse error does not leak raw scalar values", func(t *testing.T) {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, ".rwiki"), 0o755); err != nil {
			t.Fatal(err)
		}
		for _, secret := range []string{"s3cr3t", sentinel} {
			if err := os.WriteFile(filepath.Join(root, ".rwiki", "workspace.yaml"), []byte("version: "+secret+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := workspace.Load(root)
			if err == nil {
				t.Fatal("Load accepted invalid YAML")
			}
			if strings.Contains(err.Error(), secret) {
				t.Fatalf("workspace.Load leaked raw scalar %q in error: %v", secret, err)
			}
		}
	})

	t.Run("ErrNoWorkspace uses rwiki command name", func(t *testing.T) {
		if strings.Contains(workspace.ErrNoWorkspace.Error(), "repowiki") || !strings.Contains(workspace.ErrNoWorkspace.Error(), "rwiki workspace init") {
			t.Fatalf("ErrNoWorkspace = %q, want 'rwiki workspace init'", workspace.ErrNoWorkspace.Error())
		}
	})
}
