package generate

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

// rc03Fingerprint returns the current work-tree fingerprint, failing the test
// when the check cannot be taken.
func rc03Fingerprint(t *testing.T, e *engine.Engine) func() string {
	t.Helper()
	fp := WorkTreeFingerprint(e)
	return func() string {
		t.Helper()
		v, err := fp(context.Background(), nil)
		if err != nil {
			t.Fatalf("fingerprint: %v", err)
		}
		return v
	}
}

// rc03WriteHook creates a hook file with an exact mode, independent of the
// process umask, so executable-bit changes are meaningful.
func rc03WriteHook(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

func rc03FileMode(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode()
}

// A hook directory configured through core.hooksPath is outside git status,
// so the fingerprint itself must cover its identity, contents and the
// executable bit. It must also keep covering the default hooks directory and
// must not write or restore anything it inspected.
func TestWorkTreeFingerprintTracksEffectiveHooksDir(t *testing.T) {
	if testing.Short() {
		t.Skip("shells out to git")
	}
	testenv.Isolate(t)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	dir := testenv.GitProject(t, map[string]string{"README.md": "# rc03\n"})

	hooks := filepath.Join(t.TempDir(), "shared-hooks")
	hook := filepath.Join(hooks, "pre-commit")
	rc03WriteHook(t, hook, "#!/bin/sh\nexit 0\n", 0o755)
	testenv.Git(t, dir, "config", "core.hooksPath", hooks)

	e := testenv.Open(t, dir)
	fp := rc03Fingerprint(t, e)
	base := fp()
	if again := fp(); again != base {
		t.Fatal("two fingerprints of an unchanged tree differ")
	}

	// The configured directory is hashed even though it is not in the work
	// tree and git status cannot see it.
	rc03WriteHook(t, hook, "#!/bin/sh\nexit 1\n", 0o755)
	contentChanged := fp()
	if contentChanged == base {
		t.Fatal("a hook content change outside the work tree was not detected")
	}

	// Git only runs an executable hook. A permission change is a behaviour
	// change even when the bytes stay the same.
	permChanged := contentChanged
	if runtime.GOOS != "windows" {
		if err := os.Chmod(hook, 0o644); err != nil {
			t.Fatal(err)
		}
		if permChanged = fp(); permChanged == contentChanged {
			t.Fatal("a hook executable-bit change was not detected")
		}
	}

	// Adding another hook changes what git might run.
	rc03WriteHook(t, filepath.Join(hooks, "pre-push"), "#!/bin/sh\nexit 0\n", 0o755)
	withPrePush := fp()
	if withPrePush == permChanged {
		t.Fatal("a newly added hook was not detected")
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	withoutHook := fp()
	if withoutHook == withPrePush {
		t.Fatal("deleting an individual hook did not change the fingerprint")
	}

	// The default hooks directory stays covered while core.hooksPath points
	// elsewhere, so a dormant hook cannot be planted unnoticed.
	rc03WriteHook(t, filepath.Join(dir, ".git", "hooks", "post-commit"), "#!/bin/sh\nexit 0\n", 0o755)
	if got := fp(); got == withoutHook {
		t.Fatal("a write to the default hooks directory was not detected")
	}

	// Missing is a state: removing the configured directory changes the
	// fingerprint instead of quietly hashing nothing.
	beforeRemove := fp()
	if err := os.RemoveAll(hooks); err != nil {
		t.Fatal(err)
	}
	if removed := fp(); removed == beforeRemove {
		t.Fatal("a removed hooks directory was not detected")
	}
	beforeSwitch := fp()
	testenv.Git(t, dir, "config", "core.hooksPath", filepath.Join(t.TempDir(), "other-missing"))
	if fp() == beforeSwitch {
		t.Fatal("switching the effective hooks path did not change the fingerprint")
	}
}

// core.hooksPath can live in global, local or worktree config and can be
// relative or absolute. The fingerprint must use the directory git would
// actually run, including a linked worktree's own override.
func TestWorkTreeFingerprintResolvesHooksPathScopes(t *testing.T) {
	if testing.Short() {
		t.Skip("shells out to git")
	}
	testenv.Isolate(t)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)

	t.Run("default directory", func(t *testing.T) {
		dir := testenv.GitProject(t, map[string]string{"README.md": "# rc03\n"})
		e := testenv.Open(t, dir)
		fp := rc03Fingerprint(t, e)
		base := fp()
		rc03WriteHook(t, filepath.Join(dir, ".git", "hooks", "pre-commit"), "#!/bin/sh\nexit 0\n", 0o755)
		if got := fp(); got == base {
			t.Fatal("a default-directory hook was not detected")
		}
	})

	t.Run("relative and ignored local path", func(t *testing.T) {
		dir := testenv.GitProject(t, map[string]string{
			".gitignore": "team-hooks/\n",
			"README.md":  "# rc03\n",
		})
		testenv.Git(t, dir, "config", "core.hooksPath", "team-hooks")
		hook := filepath.Join(dir, "team-hooks", "pre-commit")
		rc03WriteHook(t, hook, "#!/bin/sh\nexit 0\n", 0o755)
		e := testenv.Open(t, dir)
		fp := rc03Fingerprint(t, e)
		base := fp()
		// team-hooks is ignored, so git status does not report this write.
		rc03WriteHook(t, hook, "#!/bin/sh\nexit 1\n", 0o755)
		if got := fp(); got == base {
			t.Fatal("a relative core.hooksPath directory was not resolved from the work tree root")
		}
	})

	t.Run("global config", func(t *testing.T) {
		dir := testenv.GitProject(t, map[string]string{"README.md": "# rc03\n"})
		hooks := filepath.Join(t.TempDir(), "global-hooks")
		hook := filepath.Join(hooks, "pre-commit")
		rc03WriteHook(t, hook, "#!/bin/sh\nexit 0\n", 0o755)
		global := filepath.Join(t.TempDir(), "gitconfig")
		testenv.Git(t, dir, "config", "--file", global, "core.hooksPath", hooks)
		t.Setenv("GIT_CONFIG_GLOBAL", global)
		e := testenv.Open(t, dir)
		fp := rc03Fingerprint(t, e)
		base := fp()
		rc03WriteHook(t, hook, "#!/bin/sh\nexit 1\n", 0o755)
		if got := fp(); got == base {
			t.Fatal("a user-level core.hooksPath directory was not covered")
		}
	})

	t.Run("linked worktree override", func(t *testing.T) {
		main := testenv.GitProject(t, map[string]string{
			".gitignore": "main-hooks/\nwt-hooks/\n",
			"README.md":  "# rc03\n",
		})
		testenv.Git(t, main, "config", "extensions.worktreeConfig", "true")
		testenv.Git(t, main, "config", "--worktree", "core.hooksPath", "main-hooks")
		mainHook := filepath.Join(main, "main-hooks", "pre-commit")
		rc03WriteHook(t, mainHook, "#!/bin/sh\nexit 0\n", 0o755)

		wt := filepath.Join(t.TempDir(), "linked")
		cmd := exec.Command("git", "worktree", "add", "-q", "-b", "rc03-wt", wt)
		cmd.Dir = main
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull,
			"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Skipf("git worktree add is unavailable here: %v\n%s", err, out)
		}
		testenv.Git(t, wt, "config", "--worktree", "core.hooksPath", "wt-hooks")
		wtHook := filepath.Join(wt, "wt-hooks", "pre-commit")
		rc03WriteHook(t, wtHook, "#!/bin/sh\nexit 0\n", 0o755)

		e := testenv.Open(t, wt)
		fp := rc03Fingerprint(t, e)
		base := fp()
		// The main worktree's hooks are not what git runs here.
		rc03WriteHook(t, mainHook, "#!/bin/sh\nexit 1\n", 0o755)
		if got := fp(); got != base {
			t.Fatal("a change to the main worktree's hooks changed the linked worktree fingerprint")
		}
		// This worktree's own override is.
		rc03WriteHook(t, wtHook, "#!/bin/sh\nexit 1\n", 0o755)
		if got := fp(); got == base {
			t.Fatal("the linked worktree's worktree-config hooks were not covered")
		}
	})
}

// A hooks directory that does not exist yet is a state of its own: creating
// it later must change the fingerprint, not appear from nowhere.
func TestWorkTreeFingerprintRecordsMissingHooksDir(t *testing.T) {
	if testing.Short() {
		t.Skip("shells out to git")
	}
	testenv.Isolate(t)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	dir := testenv.GitProject(t, map[string]string{"README.md": "# rc03\n"})
	hooks := filepath.Join(t.TempDir(), "late-hooks")
	testenv.Git(t, dir, "config", "core.hooksPath", hooks)
	e := testenv.Open(t, dir)
	fp := rc03Fingerprint(t, e)
	base := fp()
	rc03WriteHook(t, filepath.Join(hooks, "pre-commit"), "#!/bin/sh\nexit 0\n", 0o755)
	if got := fp(); got == base {
		t.Fatal("a created hooks directory was not detected")
	}
}

// Symbolic links cannot be verified from their identity alone: their target
// can change without the link changing, and following it can read outside the
// tree. The fingerprint therefore fails closed instead of certifying them.
func TestWorkTreeFingerprintFailsClosedOnLinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating symbolic links is not reliable on Windows")
	}
	testenv.Isolate(t)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)

	t.Run("hooks directory", func(t *testing.T) {
		dir := testenv.GitProject(t, map[string]string{"README.md": "# rc03\n"})
		target := filepath.Join(t.TempDir(), "real-hooks")
		rc03WriteHook(t, filepath.Join(target, "pre-commit"), "#!/bin/sh\nexit 0\n", 0o755)
		link := filepath.Join(t.TempDir(), "linked-hooks")
		if err := os.Symlink(target, link); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		testenv.Git(t, dir, "config", "core.hooksPath", link)
		e := testenv.Open(t, dir)
		if _, err := WorkTreeFingerprint(e)(context.Background(), nil); err == nil ||
			!strings.Contains(err.Error(), "symbolic link") {
			t.Fatalf("symlinked hooks directory error = %v, want a refusal", err)
		}
	})

	t.Run("hook entry", func(t *testing.T) {
		dir := testenv.GitProject(t, map[string]string{"README.md": "# rc03\n"})
		target := filepath.Join(t.TempDir(), "hook-target")
		if err := os.WriteFile(target, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(dir, ".git", "hooks", "pre-commit")
		if err := os.Symlink(target, link); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		e := testenv.Open(t, dir)
		if _, err := WorkTreeFingerprint(e)(context.Background(), nil); err == nil ||
			!strings.Contains(err.Error(), "symbolic link") {
			t.Fatalf("symlinked hook error = %v, want a refusal", err)
		}
	})

	t.Run("config file", func(t *testing.T) {
		dir := testenv.GitProject(t, map[string]string{"README.md": "# rc03\n"})
		config := filepath.Join(dir, ".git", "config")
		data, err := os.ReadFile(config)
		if err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(t.TempDir(), "config-target")
		if err := os.WriteFile(target, data, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(config); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, config); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		e := testenv.Open(t, dir)
		if _, err := WorkTreeFingerprint(e)(context.Background(), nil); err == nil ||
			!strings.Contains(err.Error(), "symbolic link") {
			t.Fatalf("symlinked config error = %v, want a refusal", err)
		}
	})
}

// A hook whose contents cannot be read cannot be certified as unchanged.
func TestWorkTreeFingerprintFailsClosedOnUnreadableHook(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission bits are not meaningful on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root can read a mode-0000 file")
	}
	testenv.Isolate(t)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	dir := testenv.GitProject(t, map[string]string{"README.md": "# rc03\n"})
	hook := filepath.Join(dir, ".git", "hooks", "pre-commit")
	rc03WriteHook(t, hook, "#!/bin/sh\nexit 0\n", 0o755)
	e := testenv.Open(t, dir)
	if err := os.Chmod(hook, 0o000); err != nil {
		t.Fatal(err)
	}
	_, err := WorkTreeFingerprint(e)(context.Background(), nil)
	if err == nil {
		t.Fatal("an unreadable hook was accepted as unchanged")
	}
	if info, statErr := os.Lstat(hook); statErr != nil || info.Mode().Perm() != 0 {
		t.Fatalf("fingerprint changed the unreadable hook: %v %v", info, statErr)
	}
}

// core.hooksPath can name a directory that contains the work tree (".", "",
// an ancestor, or the filesystem root "/"), for which walking everything as
// hooks is neither cheap nor a check RepoWiki can certify. It is refused
// immediately rather than traversing the filesystem or partly hashing.
func TestWorkTreeFingerprintRefusesHooksDirContainingWorkTree(t *testing.T) {
	if testing.Short() {
		t.Skip("shells out to git")
	}
	testenv.Isolate(t)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	dir := testenv.GitProject(t, map[string]string{"README.md": "# rc03\n"})
	values := []string{".", "", filepath.Dir(dir)}
	if runtime.GOOS != "windows" {
		values = append(values, "/")
	} else {
		values = append(values, filepath.VolumeName(dir)+`\`)
	}
	for _, value := range values {
		t.Run("core.hooksPath="+value, func(t *testing.T) {
			testenv.Git(t, dir, "config", "core.hooksPath", value)
			e := testenv.Open(t, dir)
			_, err := WorkTreeFingerprint(e)(context.Background(), nil)
			if err == nil || !strings.Contains(err.Error(), "contains the work tree") {
				t.Fatalf("core.hooksPath %q error = %v, want immediate 'contains the work tree' refusal", value, err)
			}
		})
	}
}

// NEW-03 / RC-03 regression: containsPath / pathContains must handle Unix root,
// Windows drive roots, UNC roots, same path, parent/child, prefix-without-containment,
// different drives, relative paths, trailing separators, and case/alias folding.
func TestContainsPathEdgeCases(t *testing.T) {
	unixCases := []struct {
		name         string
		outer, inner string
		want         bool
	}{
		{"unix root contains child", "/", "/tmp/repo", true},
		{"unix root contains root", "/", "/", true},
		{"unix root trailing slashes", "///", "/tmp/repo/", true},
		{"same path", "/a/b", "/a/b", true},
		{"parent contains child", "/a/b", "/a/b/c/d", true},
		{"trailing separators", "/a/b/", "/a/b/c/", true},
		{"child does not contain parent", "/a/b/c", "/a/b", false},
		{"same prefix no containment", "/a/foo", "/a/foobar", false},
		{"relative dot contains sub", ".", "sub/dir", true},
		{"relative dotdot contains dot", "..", ".", false}, // caller resolves via Abs first; pure rel ".." vs "."
		{"relative parent contains child", "a", "a/b", true},
		{"relative sibling no containment", "a", "ab", false},
	}
	for _, tc := range unixCases {
		t.Run("unix/"+tc.name, func(t *testing.T) {
			if got := pathContains(tc.outer, tc.inner, false); got != tc.want {
				t.Errorf("pathContains(%q, %q, unix) = %v, want %v", tc.outer, tc.inner, got, tc.want)
			}
		})
	}

	winCases := []struct {
		name         string
		outer, inner string
		want         bool
	}{
		{"drive root contains repo", `C:\`, `C:\repo`, true},
		{"drive root slash case-insensitive", `c:/`, `C:\Users\Alice\Repo`, true},
		{"drive root equals self", `C:\`, `c:\`, true},
		{"extended-length drive root", `\\?\C:\`, `C:\repo\sub`, true},
		{"different drives", `C:\`, `D:\repo`, false},
		{"different drive subdirs", `C:\repo`, `D:\repo\sub`, false},
		{"same path case-insensitive", `C:\Repo`, `c:\repo`, true},
		{"parent contains child with trailing slash", `C:\Repo\`, `C:\Repo\Sub\`, true},
		{"same prefix no containment", `C:\repo`, `C:\repo2`, false},
		{"child does not contain parent", `C:\repo\sub`, `C:\repo`, false},
		{"UNC root contains repo", `\\server\share`, `\\server\share\repo`, true},
		{"UNC root trailing slash", `\\server\share\`, `\\server\share\repo\sub`, true},
		{"UNC extended-length root", `\\?\UNC\server\share`, `\\server\share\repo`, true},
		{"UNC case-insensitive", `\\SERVER\Share`, `\\server\share\repo`, true},
		{"UNC different share", `\\server\share1`, `\\server\share2\repo`, false},
		{"UNC different server", `\\server1\share`, `\\server2\share\repo`, false},
		{"UNC vs drive", `\\server\share`, `C:\share\repo`, false},
		{"relative backslash", `a\b`, `a\b\c`, true},
		{"relative prefix no containment", `a\foo`, `a\foobar`, false},
	}
	for _, tc := range winCases {
		t.Run("windows/"+tc.name, func(t *testing.T) {
			if got := pathContains(tc.outer, tc.inner, true); got != tc.want {
				t.Errorf("pathContains(%q, %q, windows) = %v, want %v", tc.outer, tc.inner, got, tc.want)
			}
		})
	}

	rootCases := []struct {
		p       string
		windows bool
		want    bool
	}{
		{"/", false, true},
		{"///", false, true},
		{"/tmp", false, false},
		{`C:\`, true, true},
		{`c:/`, true, true},
		{`\\?\C:\`, true, true},
		{`\\server\share`, true, true},
		{`\\server\share\`, true, true},
		{`\\?\UNC\server\share`, true, true},
		{`C:\hooks`, true, false},
		{`\\server\share\hooks`, true, false},
	}
	for _, tc := range rootCases {
		if got := isFilesystemRoot(tc.p, tc.windows); got != tc.want {
			t.Errorf("isFilesystemRoot(%q, win=%v) = %v, want %v", tc.p, tc.windows, got, tc.want)
		}
	}

	// Native containsPath checks including relative paths and symlinked parents.
	base := t.TempDir()
	child := filepath.Join(base, "repo")
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if !containsPath("/", child) {
			t.Fatalf("containsPath(\"/\", %q) = false, want true", child)
		}
		alias := filepath.Join(t.TempDir(), "alias")
		if err := os.Symlink(base, alias); err == nil {
			if !containsPath(alias, child) {
				t.Errorf("containsPath(symlinked-parent %q, %q) = false, want true", alias, child)
			}
		}
	}
	if !containsPath(base, child) {
		t.Errorf("containsPath(%q, %q) = false, want true", base, child)
	}
	if containsPath(child, base) {
		t.Errorf("containsPath(%q, %q) = true, want false", child, base)
	}
	sibling := filepath.Join(base, "repo2")
	if containsPath(child, sibling) {
		t.Errorf("containsPath(%q, %q) = true, want false", child, sibling)
	}
	// Relative path resolution via containsPath.
	origWD, err := os.Getwd()
	if err == nil {
		if err := os.Chdir(child); err == nil {
			defer os.Chdir(origWD)
			if !containsPath("..", ".") {
				t.Error("containsPath(\"..\", \".\") = false, want true")
			}
			if !containsPath(".", ".") {
				t.Error("containsPath(\".\", \".\") = false, want true")
			}
		}
	}
}

func TestWorkTreeFingerprintFailsClosedOnUnreadableDirAndGlobalSwitch(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("unix non-root permission check")
	}
	if testing.Short() {
		t.Skip("shells out to git")
	}
	testenv.Isolate(t)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)

	t.Run("unreadable hooks directory fails closed", func(t *testing.T) {
		dir := testenv.GitProject(t, map[string]string{"README.md": "# rc03\n"})
		hooksDir := filepath.Join(t.TempDir(), "unreadable-hooks")
		if err := os.MkdirAll(hooksDir, 0o755); err != nil {
			t.Fatal(err)
		}
		testenv.Git(t, dir, "config", "core.hooksPath", hooksDir)
		if err := os.Chmod(hooksDir, 0o000); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(hooksDir, 0o755) })
		e := testenv.Open(t, dir)
		if _, err := WorkTreeFingerprint(e)(context.Background(), nil); err == nil {
			t.Fatal("unreadable hooks directory succeeded instead of failing closed")
		}
	})

	t.Run("global core.hooksPath switch detected", func(t *testing.T) {
		dir := testenv.GitProject(t, map[string]string{"README.md": "# rc03\n"})
		globalCfg := filepath.Join(t.TempDir(), "gitconfig")
		if err := os.WriteFile(globalCfg, []byte(""), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Setenv("GIT_CONFIG_GLOBAL", globalCfg)
		e := testenv.Open(t, dir)
		fp := rc03Fingerprint(t, e)
		before := fp()
		newHooks := filepath.Join(t.TempDir(), "switched-hooks")
		if err := os.WriteFile(globalCfg, []byte("[core]\n\thooksPath = "+newHooks+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if after := fp(); after == before {
			t.Fatal("switching global core.hooksPath was not detected")
		}
	})

	t.Run("regular file replaced by hooks dir detected", func(t *testing.T) {
		dir := testenv.GitProject(t, map[string]string{"README.md": "# rc03\n"})
		hp := filepath.Join(t.TempDir(), "hooks-target")
		if err := os.WriteFile(hp, []byte("placeholder\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		testenv.Git(t, dir, "config", "core.hooksPath", hp)
		e := testenv.Open(t, dir)
		fp := rc03Fingerprint(t, e)
		before := fp()
		if err := os.Remove(hp); err != nil {
			t.Fatal(err)
		}
		rc03WriteHook(t, filepath.Join(hp, "post-commit"), "#!/bin/sh\necho hi\n", 0o755)
		if after := fp(); after == before {
			t.Fatal("replacing regular file hooksPath with hooks dir was not detected")
		}
	})
}

// The fingerprint is taken repeatedly around an invocation; the check itself
// must leave the tree exactly as it found it.
func TestWorkTreeFingerprintDoesNotMutateHooks(t *testing.T) {
	if testing.Short() {
		t.Skip("shells out to git")
	}
	testenv.Isolate(t)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	dir := testenv.GitProject(t, map[string]string{"README.md": "# rc03\n"})
	hook := filepath.Join(dir, ".git", "hooks", "pre-commit")
	rc03WriteHook(t, hook, "#!/bin/sh\nexit 0\n", 0o755)
	e := testenv.Open(t, dir)
	fp := rc03Fingerprint(t, e)
	before := fp()
	beforeData, err := os.ReadFile(hook)
	if err != nil {
		t.Fatal(err)
	}
	mode := rc03FileMode(t, hook).Perm()
	const changed = "#!/bin/sh\nexit 1\n"
	rc03WriteHook(t, hook, changed, mode)
	if fp() == before {
		t.Fatal("a hook content change was not detected")
	}
	data, err := os.ReadFile(hook)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != changed || rc03FileMode(t, hook).Perm() != mode {
		t.Fatalf("fingerprint restored a detected change: content %q (original %q), mode %v", data, beforeData, rc03FileMode(t, hook))
	}
}

// A hooks directory can be reached through a symlinked parent component
// (/tmp on macOS, a dotfiles-managed directory). Git follows those; the
// fingerprint resolves the real directory, detects content changes there and
// changes identity when the component is repointed, while a symlink as the
// hooks directory itself is still refused (see the link test above).
func TestWorkTreeFingerprintResolvesSymlinkedHooksParent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating symbolic links is not reliable on Windows")
	}
	if testing.Short() {
		t.Skip("shells out to git")
	}
	testenv.Isolate(t)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	dir := testenv.GitProject(t, map[string]string{"README.md": "# rc03\n"})

	parent1 := filepath.Join(t.TempDir(), "parent1")
	hook1 := filepath.Join(parent1, "hooks", "pre-commit")
	rc03WriteHook(t, hook1, "#!/bin/sh\nexit 0\n", 0o755)
	link := filepath.Join(t.TempDir(), "link-parent")
	if err := os.Symlink(parent1, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	testenv.Git(t, dir, "config", "core.hooksPath", filepath.Join(link, "hooks"))

	e := testenv.Open(t, dir)
	fp := rc03Fingerprint(t, e)
	base := fp()
	// The resolved directory is hashed: a content change through the symlink
	// is detected.
	rc03WriteHook(t, hook1, "#!/bin/sh\nexit 1\n", 0o755)
	changed := fp()
	if changed == base {
		t.Fatal("a hook reached through a symlinked parent was not detected")
	}

	// Repointing the parent symlink to another directory with identical
	// contents and modes is a different real identity, so it must not look
	// unchanged.
	parent2 := filepath.Join(t.TempDir(), "parent2")
	rc03WriteHook(t, filepath.Join(parent2, "hooks", "pre-commit"), "#!/bin/sh\nexit 1\n", 0o755)
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(parent2, link); err != nil {
		t.Fatal(err)
	}
	if got := fp(); got == changed {
		t.Fatal("a repointed intermediate symlink was not detected")
	}
}

// The hooks path git reports must be a regular file or a directory. A FIFO
// cannot be read without blocking, so the check fails closed instead of
// certifying a state it cannot inspect.
func TestWorkTreeFingerprintFailsClosedOnNonRegularHooksPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("named pipes are not created this way on Windows")
	}
	if testing.Short() {
		t.Skip("shells out to git")
	}
	if _, err := exec.LookPath("mkfifo"); err != nil {
		t.Skip("mkfifo is unavailable")
	}
	testenv.Isolate(t)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	dir := testenv.GitProject(t, map[string]string{"README.md": "# rc03\n"})
	path := filepath.Join(t.TempDir(), "hook-fifo")
	if out, err := exec.Command("mkfifo", path).CombinedOutput(); err != nil {
		t.Skipf("mkfifo failed: %v\n%s", err, out)
	}
	testenv.Git(t, dir, "config", "core.hooksPath", path)
	e := testenv.Open(t, dir)
	if _, err := WorkTreeFingerprint(e)(context.Background(), nil); err == nil ||
		!strings.Contains(err.Error(), "not a regular file or directory") {
		t.Fatalf("non-regular hooks path error = %v, want a refusal", err)
	}
}

// Contract C (FINAL-03): WorkTreeFingerprint must preserve legal trailing
// spaces and Unix legal trailing CRs in hooks directories and must detect raw
// byte changes (including LF <-> CRLF) in hooks, git config, and worktree files
// without altering fsx.HashBytes CRLF normalization for knowledge freshness.
func TestContractCFingerprintFidelityRawBytesAndSpecialPaths(t *testing.T) {
	if testing.Short() {
		t.Skip("shells out to git")
	}

	t.Run("hook LF to CRLF and CRLF to LF raw byte mutations change fingerprint", func(t *testing.T) {
		testenv.Isolate(t)
		t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
		dir := testenv.GitProject(t, map[string]string{"README.md": "# rc03\n"})
		e := testenv.Open(t, dir)
		fp := WorkTreeFingerprint(e)

		hook := filepath.Join(dir, ".git", "hooks", "pre-commit")
		lf := "#!/bin/sh\nexit 0\n"
		crlf := "#!/bin/sh\r\nexit 0\r\n"

		rc03WriteHook(t, hook, lf, 0o755)
		hLF, err := fp(context.Background(), nil)
		if err != nil {
			t.Fatalf("fp(LF): %v", err)
		}

		// Verify knowledge freshness hash (fsx.HashBytes) intentionally stays equal
		// while security fingerprint MUST change on LF -> CRLF.
		if fsx.HashBytes([]byte(lf)) != fsx.HashBytes([]byte(crlf)) {
			t.Fatal("sanity: fsx.HashBytes must remain CRLF-normalized for knowledge freshness")
		}

		rc03WriteHook(t, hook, crlf, 0o755)
		hCRLF, err := fp(context.Background(), nil)
		if err != nil {
			t.Fatalf("fp(CRLF): %v", err)
		}
		if hLF == hCRLF {
			t.Fatal("WorkTreeFingerprint missed LF -> CRLF raw byte change in hook file")
		}

		rc03WriteHook(t, hook, lf, 0o755)
		hBack, err := fp(context.Background(), nil)
		if err != nil {
			t.Fatalf("fp(back to LF): %v", err)
		}
		if hBack != hLF || hBack == hCRLF {
			t.Fatal("WorkTreeFingerprint did not track CRLF -> LF revert accurately")
		}
	})

	t.Run("hooks directory with trailing space and unix trailing CR tracks mutations", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("trailing spaces and CR are illegal in Windows directory names")
		}
		for _, suffix := range []string{"hooks-space ", "hooks-cr\r"} {
			t.Run(strings.ReplaceAll(suffix, "\r", "<CR>"), func(t *testing.T) {
				testenv.Isolate(t)
				t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
				dir := testenv.GitProject(t, map[string]string{"README.md": "# rc03\n"})
				hooksDir := filepath.Join(t.TempDir(), suffix)
				if err := os.MkdirAll(hooksDir, 0o755); err != nil {
					t.Fatal(err)
				}
				testenv.Git(t, dir, "config", "core.hooksPath", hooksDir)
				e := testenv.Open(t, dir)
				fp := WorkTreeFingerprint(e)

				h0, err := fp(context.Background(), nil)
				if err != nil {
					t.Fatalf("fp(empty): %v", err)
				}
				hook := filepath.Join(hooksDir, "post-commit")
				rc03WriteHook(t, hook, "#!/bin/sh\nexit 0\n", 0o755)
				h1, err := fp(context.Background(), nil)
				if err != nil {
					t.Fatalf("fp(added): %v", err)
				}
				if h1 == h0 {
					t.Fatalf("fingerprint missed new hook in %q", hooksDir)
				}

				rc03WriteHook(t, hook, "#!/bin/sh\r\nexit 0\r\n", 0o755)
				h2, err := fp(context.Background(), nil)
				if err != nil {
					t.Fatalf("fp(crlf): %v", err)
				}
				if h2 == h1 {
					t.Fatalf("fingerprint missed LF->CRLF in %q", hooksDir)
				}

				if err := os.Chmod(hook, 0o644); err != nil {
					t.Fatal(err)
				}
				h3, err := fp(context.Background(), nil)
				if err != nil {
					t.Fatalf("fp(chmod): %v", err)
				}
				if h3 == h2 {
					t.Fatalf("fingerprint missed chmod in %q", hooksDir)
				}

				if err := os.Remove(hook); err != nil {
					t.Fatal(err)
				}
				h4, err := fp(context.Background(), nil)
				if err != nil {
					t.Fatalf("fp(deleted): %v", err)
				}
				if h4 != h0 {
					t.Fatalf("fingerprint after deleting hook did not match initial empty state")
				}
			})
		}
	})
}

func TestWorkTreeFingerprintSplitStoreDirCoversBothAndExemptsRunWrites(t *testing.T) {
	if testing.Short() {
		t.Skip("shells out to git")
	}
	testenv.Isolate(t)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	mainDir := testenv.GitProject(t, map[string]string{"pkg/a.go": "package pkg\n"})
	mainEng := testenv.Open(t, mainDir)
	head := mainEng.P.Git.Head(context.Background())

	wtTree := filepath.Join(t.TempDir(), "tree")
	wtRepo, err := mainEng.P.Git.AddDetachedWorktree(context.Background(), wtTree, head)
	if err != nil {
		t.Fatalf("AddDetachedWorktree: %v", err)
	}
	t.Cleanup(func() { _ = mainEng.P.Git.RemoveWorktree(context.Background(), wtTree) })

	wtProj := *mainEng.P
	wtProj.Root = wtRepo.Top
	wtProj.Git = wtRepo
	wtProj.StateDirOverride = mainEng.P.StateDir()
	wtProj.StoreDirOverride = mainEng.P.Dir()
	wtProj.CacheKeyRoot = mainEng.P.Root
	wtEng, err := engine.OpenProject(&wtProj)
	if err != nil {
		t.Fatalf("OpenProject(wt): %v", err)
	}
	t.Cleanup(func() { wtEng.Close() })

	fp := WorkTreeFingerprint(wtEng)
	writes := newRunWrites(wtEng, nil)
	base, err := fp(context.Background(), writes)
	if err != nil {
		t.Fatalf("fp(base): %v", err)
	}

	// Sibling publication tracked in RunWrites into StoreDirOverride must not
	// trip the work-tree fingerprint.
	knowPath := wtEng.Store.Path("overview")
	if err := os.MkdirAll(filepath.Dir(knowPath), 0o755); err != nil {
		t.Fatal(err)
	}
	content := []byte("---\nid: overview\n---\n# Overview\n")
	if err := os.WriteFile(knowPath, content, 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := wtEng.Store.CurrentEntryState("overview")
	if err != nil {
		t.Fatal(err)
	}
	writes.mu.Lock()
	writes.expect[filepath.Clean(knowPath)] = st
	writes.mu.Unlock()
	if got, err := fp(context.Background(), writes); err != nil || got != base {
		t.Fatalf("tracked sibling publication changed split-store fingerprint (err=%v)", err)
	}

	// Untracked tamper in StoreDirOverride MUST be detected.
	rogueStore := filepath.Join(mainEng.P.Dir(), "rogue.txt")
	if err := os.WriteFile(rogueStore, []byte("tamper\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := fp(context.Background(), writes); err != nil || got == base {
		t.Fatalf("unauthorized write in StoreDirOverride was not detected (err=%v)", err)
	}
	_ = os.Remove(rogueStore)

	// Untracked tamper in detached worktree's own .rwiki MUST also be detected.
	rogueWT := filepath.Join(wtEng.P.Dir(), "rogue.txt")
	if err := os.MkdirAll(filepath.Dir(rogueWT), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rogueWT, []byte("tamper\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := fp(context.Background(), writes); err != nil || got == base {
		t.Fatalf("unauthorized write in detached worktree .rwiki was not detected (err=%v)", err)
	}
}
