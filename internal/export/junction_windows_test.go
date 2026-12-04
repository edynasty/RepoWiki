package export_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/edynasty/RepoWiki/internal/export"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func TestExportRejectsWindowsJunction(t *testing.T) {
	out, other := t.TempDir(), t.TempDir()
	testenv.Write(t, other, map[string]string{"x.md": "unchanged"})
	junction := filepath.Join(out, "modules")
	if text, err := exec.Command("cmd.exe", "/c", "mklink", "/J", junction, other).CombinedOutput(); err != nil {
		t.Skipf("cannot create junction: %v: %s", err, text)
	}
	defer os.Remove(junction)
	if _, err := export.Export(context.Background(), testenv.Open(t, project(t)), export.Options{Dir: out, Force: true}); err == nil {
		t.Fatal("export accepted a junction as an output directory")
	}
	if got, err := os.ReadFile(filepath.Join(other, "x.md")); err != nil || string(got) != "unchanged" {
		t.Fatalf("junction target changed: %q, %v", got, err)
	}
}
