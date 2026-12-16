package hooks_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/edynasty/RepoWiki/internal/gitx"
	"github.com/edynasty/RepoWiki/internal/hooks"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func openRepo(t *testing.T) (string, *gitx.Repo) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	dir := testenv.GitProject(t, map[string]string{"README.md": "readme\n"})
	r, err := gitx.Find(context.Background(), dir)
	if err != nil {
		t.Fatalf("Find(%q): %v", dir, err)
	}
	return dir, r
}

// A hook holding a shebang and a comment is user text: install must keep it
// byte for byte and uninstall must not delete it.
func TestInstallPreservesCommentOnlyHook(t *testing.T) {
	dir, r := openRepo(t)
	ctx := context.Background()
	path := filepath.Join(dir, ".git", "hooks", "post-commit")
	original := "#!/bin/sh\n# kept for the user\n"
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(original), 0o755); err != nil {
		t.Fatal(err)
	}

	st, err := hooks.Install(ctx, r, hooks.InstallOptions{Mode: hooks.ModeLazy, Project: ".", Binary: "rwiki"})
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if st.Mode() != hooks.ModeLazy {
		t.Errorf("mode = %q, want lazy", st.Mode())
	}
	installed, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(installed, []byte("# kept for the user")) {
		t.Fatalf("install dropped the user comment:\n%s", installed)
	}
	if !bytes.Contains(installed, []byte("# >>> rwiki >>>")) {
		t.Fatalf("install wrote no block:\n%s", installed)
	}

	if _, err := hooks.Uninstall(ctx, r); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	restored, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("comment-only hook was deleted: %v", err)
	}
	if string(restored) != original {
		t.Fatalf("uninstall changed the user hook:\ngot  %q\nwant %q", restored, original)
	}
}

// Auto mode is per repository: any hooks directory other than the
// repository's own is shared and must be refused, even with --force.
func TestAutoModeNeedsOwnHooksDir(t *testing.T) {
	dir, r := openRepo(t)
	ctx := context.Background()

	shared := filepath.Join(t.TempDir(), "hooks")
	testenv.Git(t, dir, "config", "core.hooksPath", shared)
	if _, err := hooks.Install(ctx, r, hooks.InstallOptions{Mode: hooks.ModeAuto, Project: ".", Binary: "rwiki"}); !errors.Is(err, hooks.ErrAutoSharedHooksDir) {
		t.Fatalf("auto install in a shared hooks dir: err = %v, want ErrAutoSharedHooksDir", err)
	}
	if _, err := hooks.Install(ctx, r, hooks.InstallOptions{Mode: hooks.ModeAuto, Project: ".", Binary: "rwiki", Force: true}); !errors.Is(err, hooks.ErrAutoSharedHooksDir) {
		t.Fatalf("auto install with --force in a shared hooks dir: err = %v, want ErrAutoSharedHooksDir", err)
	}
	if _, err := os.Stat(shared); !os.IsNotExist(err) {
		t.Fatalf("a refused auto install wrote into %s", shared)
	}
	testenv.Git(t, dir, "config", "--unset", "core.hooksPath")

	st, err := hooks.Install(ctx, r, hooks.InstallOptions{Mode: hooks.ModeAuto, Project: ".", Binary: "rwiki"})
	if err != nil {
		t.Fatalf("auto install in the repository's own hooks dir: %v", err)
	}
	if st.Mode() != hooks.ModeAuto {
		t.Errorf("mode = %q, want auto", st.Mode())
	}
	if !hooks.AutoUpdateConfigured(ctx, r) {
		t.Error("auto install did not record the authoritative mode in local git config")
	}

	if _, err := hooks.Install(ctx, r, hooks.InstallOptions{Mode: hooks.ModeLazy, Project: ".", Binary: "rwiki"}); err != nil {
		t.Fatalf("lazy install: %v", err)
	}
	if hooks.AutoUpdateConfigured(ctx, r) {
		t.Error("lazy install left auto mode enabled in local git config")
	}
	if _, err := hooks.Uninstall(ctx, r); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if hooked := hooks.AutoUpdateConfigured(ctx, r); hooked {
		t.Error("uninstall left auto mode enabled in local git config")
	}
	// Clearing an unset key is idempotent.
	if err := hooks.SetAutoUpdate(ctx, r, false); err != nil {
		t.Errorf("SetAutoUpdate(false) on an unset key: %v", err)
	}
}

// Hooks RepoWiki created hold nothing but an interpreter line and are
// deleted; an existing hook with any user text (commands or comments) stays.
func TestUninstallDeletesOnlyBareHooks(t *testing.T) {
	dir, r := openRepo(t)
	ctx := context.Background()
	user := filepath.Join(dir, ".git", "hooks", "post-commit")
	original := "#!/bin/sh\necho user-hook\n"
	if err := os.MkdirAll(filepath.Dir(user), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(user, []byte(original), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := hooks.Install(ctx, r, hooks.InstallOptions{Mode: hooks.ModeLazy, Project: ".", Binary: "rwiki"}); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if _, err := hooks.Uninstall(ctx, r); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if got, _ := os.ReadFile(user); string(got) != original {
		t.Fatalf("user hook changed:\ngot  %q\nwant %q", got, original)
	}
	for _, ev := range []string{"post-merge", "post-checkout", "post-rewrite"} {
		p := filepath.Join(dir, ".git", "hooks", ev)
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("%s created only for the block was left behind", ev)
		}
	}
}

// A user-wide git config must not enable auto updates for every repository:
// only the repository's local scope authorises them.
func TestAutoModeIgnoresGlobalConfig(t *testing.T) {
	_, r := openRepo(t)
	ctx := context.Background()
	global := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(global, []byte("[rwiki]\n\tautoupdate = auto\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	if hooks.AutoUpdateConfigured(ctx, r) {
		t.Error("a global git config enabled auto mode")
	}
	if err := hooks.SetAutoUpdate(ctx, r, false); err != nil {
		t.Errorf("clearing with only a global setting: %v", err)
	}
}

func TestJournalAutoHistoryAndLogTail(t *testing.T) {
	j := hooks.Journal{Dir: t.TempDir()}
	for i := 0; i < 3; i++ {
		if _, _, err := j.Record(hooks.Event{
			Event:  "post-commit",
			Head:   "head-" + string(rune('a'+i)),
			Branch: "main",
		}); err != nil {
			t.Fatal(err)
		}
	}
	evs, err := j.Events(2)
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 2 || evs[0].Head != "head-b" || evs[1].Head != "head-c" {
		t.Fatalf("Events(2) = %+v", evs)
	}

	t0 := time.Now().UTC().Add(-2 * time.Minute)
	if err := j.SaveAuto(hooks.AutoResult{
		Time: t0, OK: true, Run: "run-1", Published: 2, TriggerEvent: "post-commit", Executor: "omp",
	}); err != nil {
		t.Fatal(err)
	}
	if err := j.SaveAuto(hooks.AutoResult{
		Time: t0.Add(time.Minute), OK: false, Run: "run-2", Failed: 1, FailedTasks: []string{"entry-a: boom"}, Error: "boom",
	}); err != nil {
		t.Fatal(err)
	}
	hist, err := j.AutoHistory(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 2 || hist[0].Run != "run-1" || hist[1].Run != "run-2" || len(hist[1].FailedTasks) != 1 {
		t.Fatalf("AutoHistory = %+v", hist)
	}
	last := j.LoadAuto()
	if last == nil || last.Run != "run-2" {
		t.Fatalf("LoadAuto = %+v", last)
	}

	if err := os.WriteFile(j.LogPath(), []byte("line1\nline2\nline3\nline4\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tail := j.LogTail(2, 1024)
	if strings.TrimSpace(tail) != "line3\nline4" {
		t.Fatalf("LogTail = %q, want line3\\nline4", tail)
	}
}
