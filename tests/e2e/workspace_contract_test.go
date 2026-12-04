package e2e

import (
	"path/filepath"
	"testing"

	"github.com/edynasty/RepoWiki/internal/project"
)

// TestWorkspaceMembershipSyncsRootPolicy: adding a member that the root
// project excluded at initialisation must make its files citable, and
// removing a member must drop its module declaration again.
func TestWorkspaceMembershipSyncsRootPolicy(t *testing.T) {
	x := newH(t)
	root := tempDir(t)
	member := filepath.Join(root, "future-member")
	write(t, member, map[string]string{"main.go": "package main\n\nfunc main() {}\n"})
	x.ok(root, "workspace", "init", "--knowledge")

	x.ok(root, "workspace", "add", "future-member")
	cfg := loadRootConfig(t, root)
	if !has(cfg.Modules, "/future-member/") {
		t.Fatalf("added member has no module: %v", cfg.Modules)
	}
	if has(cfg.Exclude, "/future-member/") {
		t.Fatalf("added member stays excluded: %v", cfg.Exclude)
	}
	r := x.runIn(root, entry("modules/future", "Future", "The future member.", "future-member/main.go:1-2"), "submit", "-", "--dry-run")
	if r.code != 0 {
		t.Fatalf("root submission citing an added member failed: %s %s", r.out, r.err)
	}

	x.ok(root, "workspace", "remove", "future-member")
	cfg = loadRootConfig(t, root)
	if has(cfg.Modules, "/future-member/") {
		t.Fatalf("removed member kept its module: %v", cfg.Modules)
	}
	if !has(cfg.Exclude, "/future-member/") {
		t.Fatalf("removed member is no longer excluded: %v", cfg.Exclude)
	}
	r = x.runIn(root, entry("modules/future", "Future", "The future member.", "future-member/main.go:1-2"), "submit", "-", "--dry-run")
	if r.code == 0 {
		t.Fatalf("root submission citing a removed member was accepted: %s", r.out)
	}
}

func loadRootConfig(t *testing.T, root string) *project.Config {
	t.Helper()
	cfg, err := project.LoadConfig(filepath.Join(root, ".rwiki", "config.yaml"))
	if err != nil {
		t.Fatalf("load root config: %v", err)
	}
	return cfg
}
