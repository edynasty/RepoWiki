package e2e

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/store"
)

// NEW-02 regression: a repository whose .rwiki is a symbolic link (or a
// non-directory) must be refused across CLI commands (text and JSON),
// workspace discovery/init, and knowledge store access without reading or
// modifying external sentinel files or leaking their content.
func TestRCRwikiSymlinkAndNonDirConfinement(t *testing.T) {
	const sentinelKey = "OUTSIDE_SENTINEL_FIELD_9812"
	const sentinelVal = "OUTSIDE_SENTINEL_SECRET_7731"

	if runtime.GOOS != "windows" {
		t.Run("symlinked .rwiki dir", func(t *testing.T) {
			x := newH(t)
			dir := x.repo()
			outside := t.TempDir()
			cfgOrig := "version: " + sentinelVal + "\n" + sentinelKey + ": true\n"
			wsOrig := "version: " + sentinelVal + "\nmembers: []\n"
			if err := os.WriteFile(filepath.Join(outside, "config.yaml"), []byte(cfgOrig), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(outside, "workspace.yaml"), []byte(wsOrig), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, filepath.Join(dir, ".rwiki")); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}

			cmds := [][]string{
				{"status"}, {"--json", "status"},
				{"doctor"}, {"--json", "doctor"},
				{"explain-path", "README.md"}, {"--json", "explain-path", "README.md"},
				{"init"}, {"--json", "init"},
				{"workspace", "status"}, {"--json", "workspace", "status"},
				{"workspace", "init"}, {"--json", "workspace", "init"},
			}
			for _, args := range cmds {
				got := x.run(dir, args...)
				combined := got.out + got.err
				if got.code == 0 {
					t.Errorf("%v succeeded with symlinked .rwiki: out=%q err=%q", args, got.out, got.err)
				}
				if strings.Contains(combined, sentinelKey) || strings.Contains(combined, sentinelVal) {
					t.Errorf("%v leaked outside config content: out=%q err=%q", args, got.out, got.err)
				}
				if args[0] == "--json" {
					var obj map[string]any
					if err := json.Unmarshal([]byte(got.out), &obj); err != nil {
						t.Errorf("%v did not emit valid JSON: %v (out=%q)", args, err, got.out)
					}
				}
			}

			// Direct knowledge store check must also refuse linked .rwiki.
			st := store.New(filepath.Join(dir, ".rwiki"), filepath.Join(x.home, "backups"))
			if _, _, err := st.Files(); err == nil {
				t.Error("store.Files accepted symlinked .rwiki")
			}

			// Verify external sentinel files were not touched or augmented.
			if data, err := os.ReadFile(filepath.Join(outside, "config.yaml")); err != nil || string(data) != cfgOrig {
				t.Fatalf("outside config.yaml modified: %q, %v", data, err)
			}
			if data, err := os.ReadFile(filepath.Join(outside, "workspace.yaml")); err != nil || string(data) != wsOrig {
				t.Fatalf("outside workspace.yaml modified: %q, %v", data, err)
			}
			if entries, err := os.ReadDir(outside); err != nil || len(entries) != 2 {
				t.Fatalf("outside dir entries changed: %v, %v", entries, err)
			}
		})
	}

	t.Run("non-directory .rwiki file", func(t *testing.T) {
		x := newH(t)
		dir := x.repo()
		if err := os.WriteFile(filepath.Join(dir, ".rwiki"), []byte("not-a-dir\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{
			{"status"}, {"--json", "status"},
			{"doctor"}, {"--json", "doctor"},
			{"explain-path", "README.md"}, {"--json", "explain-path", "README.md"},
			{"init"}, {"--json", "init"},
			{"workspace", "status"}, {"--json", "workspace", "status"},
			{"workspace", "init"}, {"--json", "workspace", "init"},
		} {
			got := x.run(dir, args...)
			if got.code == 0 {
				t.Errorf("%v succeeded with non-directory .rwiki: out=%q err=%q", args, got.out, got.err)
			}
			if args[0] == "--json" {
				var obj map[string]any
				if err := json.Unmarshal([]byte(got.out), &obj); err != nil {
					t.Errorf("%v did not emit valid JSON: %v (out=%q)", args, err, got.out)
				}
			}
		}
	})

	t.Run("real .rwiki with symlinked knowledge file and symlinked .txn", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("symlink test requires Unix")
		}
		x := newH(t)
		dir := x.repo()
		if got := x.run(dir, "init"); got.code != 0 {
			t.Fatalf("init failed: %s %s", got.out, got.err)
		}
		outside := t.TempDir()
		outsideEntry := filepath.Join(outside, "secret.md")
		outsideBody := "---\nid: overview\nkind: overview\ntitle: " + sentinelVal + "\nsources:\n  - path: README.md\n    hash: deadbeef\n---\n" + sentinelKey + "\n"
		if err := os.WriteFile(outsideEntry, []byte(outsideBody), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outsideEntry, filepath.Join(dir, ".rwiki", "knowledge", "overview.md")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		outsideTxn := filepath.Join(outside, "txn")
		if err := os.MkdirAll(outsideTxn, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outsideTxn, filepath.Join(dir, ".rwiki", ".txn")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}

		// verify, status, search, read must NEVER read or leak outsideEntry.
		for _, args := range [][]string{
			{"verify"}, {"--json", "verify"},
			{"status"}, {"--json", "status"},
			{"search", sentinelKey}, {"--json", "search", sentinelKey},
			{"read", "overview"}, {"--json", "read", "overview"},
		} {
			got := x.run(dir, args...)
			combined := got.out + got.err
			if strings.Contains(combined, sentinelKey) || strings.Contains(combined, sentinelVal) {
				t.Errorf("%v leaked symlinked knowledge content: out=%q err=%q", args, got.out, got.err)
			}
		}
		// read overview specifically must fail (not return outside content).
		if got := x.run(dir, "read", "overview"); got.code == 0 {
			t.Errorf("read overview succeeded on symlinked knowledge file: out=%q", got.out)
		}
		// doctor must fail its "store" check when .rwiki/.txn is a symlink.
		doc := x.run(dir, "--json", "doctor")
		if doc.code == 0 {
			t.Errorf("doctor succeeded despite symlinked .rwiki/.txn: out=%q err=%q", doc.out, doc.err)
		}
		if strings.Contains(doc.out+doc.err, sentinelKey) || strings.Contains(doc.out+doc.err, sentinelVal) {
			t.Errorf("doctor leaked outside sentinel: %q", doc.out+doc.err)
		}
		// External sentinel must remain untouched.
		if data, err := os.ReadFile(outsideEntry); err != nil || string(data) != outsideBody {
			t.Fatalf("outsideEntry modified: %q, %v", data, err)
		}
	})
}
