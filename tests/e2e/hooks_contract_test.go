package e2e

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestHooksAutoIsPerRepository: a hooks directory shared through
// core.hooksPath serves several repositories. Auto mode must be refused for
// such a directory, and a --mode auto argument in a hook file must not start
// updates in a repository whose local git config does not enable them. Local
// git config is the authority.
func TestHooksAutoIsPerRepository(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("hook scripts are exercised on Unix")
	}
	x := newH(t)
	x.env = append(x.env, "RWIKI_AUTO_DELAY=0")
	a, b := x.repo(), x.repo()
	x.ok(a, "init")
	x.ok(b, "init")
	shared := filepath.Join(tempDir(t), "hooks")
	x.git(a, "config", "core.hooksPath", shared)
	x.git(b, "config", "core.hooksPath", shared)

	if r := x.run(a, "hooks", "install", "--mode", "auto"); r.code == 0 {
		t.Fatalf("auto mode was installed into a shared hooks directory: %s", r.out)
	}
	x.ok(a, "hooks", "install")

	write(t, b, map[string]string{"README.md": "# B changed\n"})
	x.git(b, "commit", "-qam", "b1")
	var st status
	x.json(b, &st, "status")
	if st.Pending == 0 {
		t.Fatalf("the shared lazy hook did not journal in repository B: %+v", st)
	}
	if logs := autoLogs(x); len(logs) > 0 {
		t.Fatalf("a shared lazy hook started an updater: %v", logs)
	}

	// A hook-manager file (or a committed one) can pass --mode auto; without
	// this repository's local config that must stay a no-op.
	x.run(b, "hook", "post-commit", "--mode", "auto", "--project", ".")
	if logs := autoLogs(x); len(logs) > 0 {
		t.Fatalf("a --mode auto argument authorised an update: %v", logs)
	}

	// Enable the repository's authoritative mode and the same entry point
	// starts the updater.
	x.git(b, "config", "--local", "rwiki.autoupdate", "auto")
	x.run(b, "hook", "post-commit", "--mode", "lazy", "--project", ".")
	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(stateDirFor(x.home, b), "auto.json")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("local git config did not authorise the updater; auto logs: %v", autoLogs(x))
		}
		time.Sleep(50 * time.Millisecond)
	}

	// Installing auto in the repository's own hooks directory records it in
	// local git config; uninstall clears it.
	c := x.repo()
	x.agent("ok")
	x.ok(c, "init")
	x.ok(c, "hooks", "install", "--mode", "auto")
	if !strings.Contains(x.git(c, "config", "--local", "--list"), "rwiki.autoupdate") {
		t.Fatalf("auto install did not record the mode:\n%s", x.git(c, "config", "--local", "--list"))
	}
	x.ok(c, "hooks", "uninstall")
	if strings.Contains(x.git(c, "config", "--local", "--list"), "rwiki.autoupdate") {
		t.Fatalf("uninstall left the auto mode behind:\n%s", x.git(c, "config", "--local", "--list"))
	}
}

func autoLogs(x *h) []string {
	logs, _ := filepath.Glob(filepath.Join(x.home, "worktrees", "*", "auto.log"))
	return logs
}

// stateDirFor mirrors project.Project.StateDir: the per-work-tree state
// directory is keyed by the absolute project root.
func stateDirFor(home, root string) string {
	sum := sha256.Sum256([]byte(root))
	name := filepath.Base(root) + "-" + hex.EncodeToString(sum[:6])
	return filepath.Join(home, "worktrees", name)
}
