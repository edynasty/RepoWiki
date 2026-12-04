package skillinstall

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func writeManifest(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	data, err := json.Marshal(manifest{Version: "test", Content: "deadbeef", Files: files})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ManifestName), data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// A user file next to the installed skill survives an ordinary uninstall;
// only manifest-owned files and empty directories are removed.
func TestUninstallKeepsUserFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "repowiki")
	targets := []Target{{Name: "agents", Dir: dir}}
	if _, err := Install(targets, "v1", false); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "user-added.md"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Uninstall(targets, false); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "user-added.md")); err != nil {
		t.Fatalf("uninstall deleted a user-added file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "SKILL.md")); !os.IsNotExist(err) {
		t.Fatalf("uninstall kept an installed file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ManifestName)); !os.IsNotExist(err) {
		t.Fatalf("uninstall kept the manifest: %v", err)
	}
}

// Manifest names come from a possibly committed project target: a name that
// points outside the skill directory must never let uninstall delete
// anything outside it.
func TestUninstallRefusesManifestTraversal(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(filepath.Dir(dir), "escape.txt")
	inside := "installed\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(inside), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outside, []byte("user secret\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeManifest(t, dir, map[string]string{
		"SKILL.md":      hashBytes([]byte(inside)),
		"../escape.txt": hashBytes([]byte("user secret\n")),
	})

	targets := []Target{{Name: "agents", Dir: dir}}
	if st := Inspect(targets)[0].State; st != StateModified {
		t.Fatalf("state = %q, want modified for an unusable manifest name", st)
	}
	if _, err := Uninstall(targets, false); err == nil {
		t.Fatal("uninstall without --force accepted a traversing manifest")
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatalf("uninstall deleted a file outside the skill directory: %v", err)
	}
	if _, err := Uninstall(targets, true); err != nil {
		t.Fatalf("forced uninstall: %v", err)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatalf("forced uninstall deleted a file outside the skill directory: %v", err)
	}

	// removeOwned (outdated install) skips the unusable name as well.
	dir2 := t.TempDir()
	outside2 := filepath.Join(filepath.Dir(dir2), "escape2.txt")
	if err := os.WriteFile(filepath.Join(dir2, "SKILL.md"), []byte(inside), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outside2, []byte("secret\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeManifest(t, dir2, map[string]string{
		"SKILL.md":          hashBytes([]byte(inside)),
		"../../escape2.txt": hashBytes([]byte("secret\n")),
	})
	if err := removeOwned(dir2); err != nil {
		t.Fatalf("removeOwned: %v", err)
	}
	if _, err := os.Stat(outside2); err != nil {
		t.Fatalf("removeOwned deleted a file outside the skill directory: %v", err)
	}
}
