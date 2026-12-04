package gitx

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestTrimGitPathLine(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		windows bool
		want    string
	}{
		{"unix LF", "/tmp/repo/.git/hooks\n", false, "/tmp/repo/.git/hooks"},
		{"unix preserves trailing space", "/tmp/repo/hooks with space \n", false, "/tmp/repo/hooks with space "},
		{"unix preserves legal trailing CR", "/tmp/repo/hooks-cr\r\n", false, "/tmp/repo/hooks-cr\r"},
		{"unix strips only one LF", "/tmp/repo/hooks\n\n", false, "/tmp/repo/hooks\n"},
		{"windows CRLF", "C:\\repo\\.git\\hooks\r\n", true, "C:\\repo\\.git\\hooks"},
		{"windows LF", "C:\\repo\\.git\\hooks\n", true, "C:\\repo\\.git\\hooks"},
		{"windows preserves trailing space before CRLF", "C:\\repo\\hooks \r\n", true, "C:\\repo\\hooks "},
		{"empty", "", false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := trimGitPathLine(tc.in, tc.windows); got != tc.want {
				t.Errorf("trimGitPathLine(%q, win=%v) = %q, want %q", tc.in, tc.windows, got, tc.want)
			}
		})
	}
}

// Contract B & C (FINAL-02 + FINAL-03): gitx.HooksDir and gitx.GlobalExcludesFile
// must preserve legal trailing spaces and Unix legal trailing CRs, and resolve
// relative paths against the work tree root identically to native git.
func TestGitPathSemanticsPreservesSpecialChars(t *testing.T) {
	if testing.Short() || !Available() {
		t.Skip("requires git")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)

	base := t.TempDir()
	repoDir := filepath.Join(base, "repo")
	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repoDir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("init", "-q")

	ctx := context.Background()
	repo, err := Find(ctx, repoDir)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}

	if runtime.GOOS != "windows" {
		// Trailing space in hooksPath
		spHooks := filepath.Join(base, "hooks-space ")
		if err := os.MkdirAll(spHooks, 0o755); err != nil {
			t.Fatal(err)
		}
		runGit("config", "core.hooksPath", spHooks)
		got, err := repo.HooksDir(ctx)
		if err != nil {
			t.Fatalf("HooksDir(space): %v", err)
		}
		if got != filepath.Clean(spHooks) {
			t.Errorf("HooksDir(space) = %q, want %q", got, filepath.Clean(spHooks))
		}

		// Legal Unix trailing CR in absolute & relative hooksPath
		crHooks := filepath.Join(base, "hooks-cr\r")
		if err := os.MkdirAll(crHooks, 0o755); err != nil {
			t.Fatal(err)
		}
		runGit("config", "core.hooksPath", crHooks)
		got, err = repo.HooksDir(ctx)
		if err != nil {
			t.Fatalf("HooksDir(abs CR): %v", err)
		}
		if got != filepath.Clean(crHooks) {
			t.Errorf("HooksDir(abs CR) = %q, want %q", got, filepath.Clean(crHooks))
		}

		runGit("config", "core.hooksPath", "rel-hooks\r")
		got, err = repo.HooksDir(ctx)
		if err != nil {
			t.Fatalf("HooksDir(rel CR): %v", err)
		}
		wantRelCR := filepath.Join(repo.Top, "rel-hooks\r")
		if got != wantRelCR {
			t.Errorf("HooksDir(rel CR) = %q, want %q", got, wantRelCR)
		}
	}

	// Empty core.hooksPath resolves to work tree root (matching `git rev-parse --git-path hooks`).
	runGit("config", "core.hooksPath", "")
	got, err := repo.HooksDir(ctx)
	if err != nil {
		t.Fatalf("HooksDir(empty): %v", err)
	}
	if got != filepath.Clean(repo.Top) {
		t.Errorf("HooksDir(empty) = %q, want %q", got, filepath.Clean(repo.Top))
	}
}
