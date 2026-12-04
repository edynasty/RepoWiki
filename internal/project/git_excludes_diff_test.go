package project_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/project"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

// gitCheckIgnored runs native `git check-ignore -q` as the ground-truth oracle
// for whether Git itself excludes rel under repoDir.
func gitCheckIgnored(t *testing.T, repoDir, rel string) bool {
	t.Helper()
	cmd := exec.Command("git", "check-ignore", "-q", "--", rel)
	cmd.Dir = repoDir
	err := cmd.Run()
	if err == nil {
		return true
	}
	var ee *exec.ExitError
	if ok := execErrAs(err, &ee); ok && ee.ExitCode() == 1 {
		return false
	}
	t.Fatalf("git check-ignore %q in %s failed unexpectedly: %v", rel, repoDir, err)
	return false
}

func execErrAs(err error, target **exec.ExitError) bool {
	if ee, ok := err.(*exec.ExitError); ok {
		*target = ee
		return true
	}
	return false
}

// Contract B (FINAL-02): Differential test comparing native Git ignore behavior
// against RepoWiki's project.Discover + Project.OpenRoot across relative
// core.excludesFile, trailing spaces, Unix trailing CR, empty-string override,
// XDG fallback, worktrees, and explicit security-policy divergences.
func TestContractBGitExcludesDifferential(t *testing.T) {
	if testing.Short() {
		t.Skip("shells out to git")
	}

	initRepo := func(t *testing.T) (base, repo string) {
		t.Helper()
		testenv.Isolate(t)
		t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
		base = t.TempDir()
		repo = filepath.Join(base, "repo")
		if err := os.MkdirAll(filepath.Join(repo, "sub"), 0o755); err != nil {
			t.Fatal(err)
		}
		testenv.Git(t, repo, "init", "-q")
		testenv.Git(t, repo, "config", "user.email", "t@example.com")
		testenv.Git(t, repo, "config", "user.name", "tester")
		if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("# test\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		testenv.Git(t, repo, "add", "README.md")
		testenv.Git(t, repo, "commit", "-q", "-m", "init")
		return base, repo
	}

	checkAgreement := func(t *testing.T, discoverDir, repoDir, rel string, wantIgnored bool) {
		t.Helper()
		gitIgnored := gitCheckIgnored(t, repoDir, rel)
		if gitIgnored != wantIgnored {
			t.Fatalf("native git check-ignore(%q) = %v, want %v", rel, gitIgnored, wantIgnored)
		}
		p, err := project.Discover(context.Background(), discoverDir)
		if err != nil {
			t.Fatalf("Discover(%s): %v", discoverDir, err)
		}
		r, err := p.OpenRoot()
		if err != nil {
			t.Fatalf("OpenRoot: %v", err)
		}
		defer r.Close()
		ex := r.Explain(rel)
		rwikiIgnored := !ex.Allowed
		if rwikiIgnored != gitIgnored {
			t.Errorf("RepoWiki vs native Git mismatch for %q (discover=%s): rwiki ignored=%v (reason=%q rule=%+v sources=%v), git ignored=%v",
				rel, discoverDir, rwikiIgnored, ex.Reason, ex.MatchedRule, ex.ActiveSources, gitIgnored)
		}
	}

	t.Run("relative core.excludesFile from repo root and subdirectory", func(t *testing.T) {
		_, repo := initRepo(t)
		cfgDir := filepath.Join(repo, "cfg")
		if err := os.MkdirAll(cfgDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(cfgDir, "rel-ignore"), []byte("*.relign\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, "a.relign"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, "sub", "b.relign"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		testenv.Git(t, repo, "config", "core.excludesFile", "cfg/rel-ignore")

		// Even when Discover runs from a different CWD or subdirectory, relative
		// core.excludesFile resolves against the Git work tree root.
		checkAgreement(t, repo, repo, "a.relign", true)
		checkAgreement(t, filepath.Join(repo, "sub"), repo, "sub/b.relign", true)
	})

	t.Run("parent-relative ../sibling core.excludesFile", func(t *testing.T) {
		base, repo := initRepo(t)
		if err := os.WriteFile(filepath.Join(base, "sibling-ignore"), []byte("*.sibign\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, "s.sibign"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		testenv.Git(t, repo, "config", "core.excludesFile", "../sibling-ignore")
		checkAgreement(t, repo, repo, "s.sibign", true)
	})

	t.Run("absolute core.excludesFile with internal and trailing spaces", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("trailing spaces in filenames are disallowed on Windows")
		}
		base, repo := initRepo(t)
		spaceDir := filepath.Join(base, "dir with spaces")
		if err := os.MkdirAll(spaceDir, 0o755); err != nil {
			t.Fatal(err)
		}
		excl := filepath.Join(spaceDir, "ignore file ")
		if err := os.WriteFile(excl, []byte("*.spign\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, "f.spign"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		testenv.Git(t, repo, "config", "core.excludesFile", excl)
		checkAgreement(t, repo, repo, "f.spign", true)
	})

	t.Run("unix legal trailing CR in core.excludesFile", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("CR is illegal in Windows filenames")
		}
		base, repo := initRepo(t)
		excl := filepath.Join(base, "ignore-cr\r")
		if err := os.WriteFile(excl, []byte("*.crign\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, "f.crign"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		testenv.Git(t, repo, "config", "core.excludesFile", excl)
		checkAgreement(t, repo, repo, "f.crign", true)
	})

	t.Run("unset vs explicitly empty core.excludesFile with XDG ignore", func(t *testing.T) {
		base, repo := initRepo(t)
		xdg := filepath.Join(base, "xdg")
		if err := os.MkdirAll(filepath.Join(xdg, "git"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(xdg, "git", "ignore"), []byte("*.xdgign\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, "x.xdgign"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Setenv("XDG_CONFIG_HOME", xdg)
		t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(base, "empty.gitconfig"))

		// Unset core.excludesFile -> XDG fallback active in both Git and RepoWiki.
		checkAgreement(t, repo, repo, "x.xdgign", true)

		// Explicitly empty core.excludesFile -> disables XDG fallback in both.
		testenv.Git(t, repo, "config", "core.excludesFile", "")
		checkAgreement(t, repo, repo, "x.xdgign", false)
	})

	t.Run("missing XDG file does not fall back to HOME", func(t *testing.T) {
		base, repo := initRepo(t)
		home := filepath.Join(base, "home")
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(base, "xdg"))
		t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(base, "empty.gitconfig"))
		testenv.Write(t, home, map[string]string{".config/git/ignore": "probe\n"})
		testenv.Write(t, repo, map[string]string{"probe": "fixture\n"})
		checkAgreement(t, repo, repo, "probe", false)
	})

	t.Run("directory alias before parent component", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Unix symlink parent resolution")
		}
		_, repo := initRepo(t)
		testenv.Write(t, repo, map[string]string{"real/child/keep": "fixture", "real/rules": "probe\n", "probe": "fixture"})
		if err := os.Symlink("real/child", filepath.Join(repo, "bridge")); err != nil {
			t.Fatal(err)
		}
		testenv.Git(t, repo, "config", "core.excludesFile", "bridge/../rules")
		checkAgreement(t, repo, repo, "probe", true)
	})

	t.Run("failed expansion is not unset or an alternate source", func(t *testing.T) {
		base, repo := initRepo(t)
		home := filepath.Join(base, "home")
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		t.Setenv("XDG_CONFIG_HOME", "")
		t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(base, "empty.gitconfig"))
		testenv.Write(t, home, map[string]string{".config/git/ignore": "probe\n"})
		testenv.Write(t, repo, map[string]string{"probe": "fixture"})
		const invalid = "~rwiki_review_no_such_account/rules"
		testenv.Git(t, repo, "config", "core.excludesFile", invalid)
		for _, args := range [][]string{{"config", "--path", "--null", "--get", "core.excludesFile"}, {"check-ignore", "-q", "--", "probe"}} {
			cmd := exec.Command("git", args...)
			cmd.Dir = repo
			var ee *exec.ExitError
			if err := cmd.Run(); !execErrAs(err, &ee) || ee.ExitCode() != 128 {
				t.Fatalf("native git %v = %v, want exit 128", args, err)
			}
		}
		p, err := project.Discover(context.Background(), repo)
		if err != nil {
			t.Fatal(err)
		}
		r, err := p.OpenRoot()
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		ex := r.Explain("probe")
		if !ex.Allowed || len(ex.RefusedSources) != 1 || ex.RefusedSources[0].Tier != "git_global" || ex.RefusedSources[0].Reason != "git_config_path_error" {
			t.Fatalf("want a sanitized refusal without fallback: %+v", ex)
		}
		wire, err := json.Marshal(ex)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(wire), invalid) || strings.Contains(r.Policy.PromptSummary(), invalid) {
			t.Fatal("invalid raw Git path leaked")
		}
	})

	t.Run("linked worktree with worktree-specific relative excludesFile and local info/exclude", func(t *testing.T) {
		base, repo := initRepo(t)
		if err := os.WriteFile(filepath.Join(repo, ".git", "info", "exclude"), []byte("*.locign\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		wt := filepath.Join(base, "wt")
		testenv.Git(t, repo, "worktree", "add", "-q", "-b", "wt-branch", wt)
		testenv.Git(t, repo, "config", "extensions.worktreeConfig", "true")
		if err := os.WriteFile(filepath.Join(wt, "wt-ignore"), []byte("*.wtign\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		testenv.Git(t, wt, "config", "--worktree", "core.excludesFile", "wt-ignore")
		if err := os.WriteFile(filepath.Join(wt, "a.wtign"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(wt, "b.locign"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		checkAgreement(t, wt, wt, "a.wtign", true)
		checkAgreement(t, wt, wt, "b.locign", true)
	})

	t.Run("symlinked excludesFile: legitimate target allowed, secret target intentionally refused", func(t *testing.T) {
		base, repo := initRepo(t)
		realIgnore := filepath.Join(base, "dotfiles", "git-ignore")
		if err := os.MkdirAll(filepath.Dir(realIgnore), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(realIgnore, []byte("*.symok\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		symOK := filepath.Join(base, "ok-link")
		if err := os.Symlink(realIgnore, symOK); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		if err := os.WriteFile(filepath.Join(repo, "f.symok"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		testenv.Git(t, repo, "config", "core.excludesFile", symOK)
		checkAgreement(t, repo, repo, "f.symok", true)

		// Intentional security divergence: Git reads a symlink pointing to a
		// synthetic .aws/credentials file as ignore patterns, whereas RepoWiki
		// refuses it under Phase 1 hard limits so secret content never enters
		// ExplainPath or PromptSummary.
		awsDir := filepath.Join(base, "home", ".aws")
		if err := os.MkdirAll(awsDir, 0o755); err != nil {
			t.Fatal(err)
		}
		const synthRule = "*.SYNTH_AWS_SECRET_MARKER"
		secretTarget := filepath.Join(awsDir, "credentials")
		if err := os.WriteFile(secretTarget, []byte(synthRule+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		symSecret := filepath.Join(base, "innocent-link")
		if err := os.Symlink(secretTarget, symSecret); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, "probe.SYNTH_AWS_SECRET_MARKER"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		testenv.Git(t, repo, "config", "core.excludesFile", symSecret)

		if !gitCheckIgnored(t, repo, "probe.SYNTH_AWS_SECRET_MARKER") {
			t.Fatal("expected native git to read symlinked excludesFile")
		}
		p, err := project.Discover(context.Background(), repo)
		if err != nil {
			t.Fatalf("Discover: %v", err)
		}
		r, err := p.OpenRoot()
		if err != nil {
			t.Fatalf("OpenRoot: %v", err)
		}
		defer r.Close()
		ex := r.Explain("probe.SYNTH_AWS_SECRET_MARKER")
		if !ex.Allowed {
			t.Fatalf("RepoWiki loaded secret-targeted excludesFile symlink: %+v", ex)
		}
		if len(ex.RefusedSources) == 0 || ex.RefusedSources[0].Tier != "git_global" || !strings.Contains(ex.RefusedSources[0].Reason, "secret") {
			t.Fatalf("expected explicit sanitized refusal reason for secret excludesFile, got %+v", ex.RefusedSources)
		}
		if summary := r.Policy.PromptSummary(); strings.Contains(summary, "SYNTH_AWS_SECRET_MARKER") || strings.Contains(summary, "credentials") {
			t.Fatalf("PromptSummary leaked refused secret excludesFile: %s", summary)
		}
	})
}
