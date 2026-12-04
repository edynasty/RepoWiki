package e2e

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestSkillsUninstallKeepsUserFiles: an ordinary uninstall removes only the
// files RepoWiki installed; a file the user added next to them stays.
func TestSkillsUninstallKeepsUserFiles(t *testing.T) {
	x := newH(t)
	dir := x.repo()
	x.ok(dir, "skills", "install", "--project", "--agent", "claude")
	skillDir := filepath.Join(dir, ".claude", "skills", "rwiki")
	added := filepath.Join(skillDir, "user-added.md")
	if err := os.WriteFile(added, []byte("my notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	x.ok(dir, "skills", "uninstall", "--project", "--agent", "claude")
	if _, err := os.Stat(added); err != nil {
		t.Fatalf("uninstall deleted a user-added file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(skillDir, "SKILL.md")); !os.IsNotExist(err) {
		t.Fatalf("uninstall kept an installed file: %v", err)
	}
}

// TestSkillsUninstallIgnoresTraversingManifest: a manifest is installed
// project content and may name a path outside the skill directory; that
// name must never delete anything there, with or without --force.
func TestSkillsUninstallIgnoresTraversingManifest(t *testing.T) {
	x := newH(t)
	dir := x.repo()
	x.ok(dir, "skills", "install", "--project", "--agent", "claude")
	skillDir := filepath.Join(dir, ".claude", "skills", "rwiki")
	outside := filepath.Join(dir, ".claude", "skills", "escape.txt")
	secret := "do not delete\n"
	if err := os.WriteFile(outside, []byte(secret), 0o644); err != nil {
		t.Fatal(err)
	}

	manifestPath := filepath.Join(skillDir, ".rwiki-skill.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Version string            `json:"version"`
		Content string            `json:"contentHash"`
		Files   map[string]string `json:"files"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(secret))
	m.Files["../escape.txt"] = hex.EncodeToString(sum[:])
	patched, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, patched, 0o644); err != nil {
		t.Fatal(err)
	}

	if r := x.run(dir, "skills", "uninstall", "--project", "--agent", "claude"); r.code == 0 {
		t.Fatalf("uninstall without --force accepted a traversing manifest: %s", r.out)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatalf("uninstall deleted a file outside the skill directory: %v", err)
	}
	if r := x.run(dir, "skills", "uninstall", "--project", "--agent", "claude", "--force"); r.code != 0 {
		t.Fatalf("forced uninstall: %s %s", r.out, r.err)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatalf("forced uninstall deleted a file outside the skill directory: %v", err)
	}
	if _, err := os.Stat(skillDir); !os.IsNotExist(err) {
		t.Fatalf("forced uninstall kept the skill directory: %v", err)
	}
}
