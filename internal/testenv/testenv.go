// Package testenv builds throwaway projects for tests: a temporary git (or
// plain) directory with files, an isolated RepoWiki home, and an open engine.
package testenv

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/project"
)

// Isolate points RepoWiki's home and user configuration at a temporary
// directory for the rest of the test.
func Isolate(t testing.TB) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("RWIKI_HOME", home)
	t.Setenv("RWIKI_CONFIG", filepath.Join(home, "config.yaml"))
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	for _, k := range []string{"RWIKI_LLM_BASE_URL", "RWIKI_LLM_MODEL", "RWIKI_LLM_API_KEY", "RWIKI_LLM_PROTOCOL", "RWIKI_LLM_REASONING_EFFORT", "RWIKI_EXECUTOR"} {
		t.Setenv(k, "")
	}
	return home
}

// Write creates files (slash paths) under dir.
func Write(t testing.TB, dir string, files map[string]string) {
	t.Helper()
	for p, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// Git runs git in dir and returns trimmed stdout.
func Git(t testing.TB, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull,
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com", "GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// GitProject creates a committed git repository with files.
func GitProject(t testing.TB, files map[string]string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	dir := t.TempDir()
	if r, err := filepath.EvalSymlinks(dir); err == nil {
		dir = r
	}
	Git(t, dir, "init", "-q", "-b", "main")
	Write(t, dir, files)
	Git(t, dir, "add", "-A")
	Git(t, dir, "commit", "-q", "-m", "initial")
	return dir
}

// PlainProject creates a directory with files and no version control.
func PlainProject(t testing.TB, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	if r, err := filepath.EvalSymlinks(dir); err == nil {
		dir = r
	}
	Write(t, dir, files)
	return dir
}

// Open initialises RepoWiki in dir (idempotent) and opens an engine.
func Open(t testing.TB, dir string) *engine.Engine {
	t.Helper()
	ctx := context.Background()
	p, err := project.Discover(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Initialized {
		if _, err := p.Init(project.InitOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	e, err := engine.OpenProject(p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e.Close() })
	return e
}
