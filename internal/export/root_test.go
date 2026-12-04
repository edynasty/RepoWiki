package export

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExportRejectsUnsafeOutputNames(t *testing.T) {
	for _, name := range []string{"../outside.md", "/outside.md", `C:\outside.md`, "modules/../other.md", "modules/note.txt", ".rwiki/a.md"} {
		if err := checkOutputName(name); err == nil {
			t.Errorf("accepted unsafe output name %q", name)
		}
	}
}

func TestExportDetectsReplacedDirectory(t *testing.T) {
	for _, parent := range []string{"", "modules"} {
		t.Run("parent="+parent, func(t *testing.T) {
			base := t.TempDir()
			dir := filepath.Join(base, "out")
			name := filepath.Join(dir, parent)
			if err := os.MkdirAll(name, 0o755); err != nil {
				t.Fatal(err)
			}
			dir, err := filepath.EvalSymlinks(dir)
			if err != nil {
				t.Fatal(err)
			}
			r, err := openExportRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			pinned, closePinned, err := r.pinDir(parent)
			if err != nil {
				t.Fatal(err)
			}
			if closePinned {
				defer pinned.Close()
			}
			if err := os.Rename(name, filepath.Join(base, "original")); err != nil {
				t.Skipf("filesystem disallows replacing an open directory: %v", err)
			}
			if err := os.Mkdir(name, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := r.checkPinned(parent, pinned); err == nil {
				t.Fatal("pinned handle was accepted after its path was replaced")
			}
		})
	}
}
