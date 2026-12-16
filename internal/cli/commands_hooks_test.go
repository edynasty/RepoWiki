package cli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/generate"
	"github.com/edynasty/RepoWiki/internal/hooks"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/testenv"
	"github.com/edynasty/RepoWiki/internal/userconfig"
	"go.yaml.in/yaml/v3"
)

// The detached auto updater must not inherit git's hook location variables:
// with GIT_DIR set, git treats the updater's working directory as the work
// tree top and ignores the real top-level .gitignore.
func TestAutoEnvironStripsGitLocation(t *testing.T) {
	base := []string{
		"GIT_DIR=/repo/.git/worktrees/wt",
		"GIT_WORK_TREE=/repo/wt",
		"GIT_INDEX_FILE=/repo/.git/worktrees/wt/index",
		"GIT_PREFIX=sub/",
		"GIT_COMMON_DIR=/repo/.git",
		"PATH=/usr/bin",
		"HOME=/home/u",
	}
	env := autoEnviron(base)
	for _, drop := range []string{"GIT_DIR=", "GIT_WORK_TREE=", "GIT_INDEX_FILE=", "GIT_PREFIX=", "GIT_COMMON_DIR="} {
		if slices.ContainsFunc(env, func(kv string) bool { return len(kv) >= len(drop) && kv[:len(drop)] == drop }) {
			t.Errorf("auto updater environment kept %s: %v", drop, env)
		}
	}
	for _, keep := range []string{"PATH=/usr/bin", "HOME=/home/u"} {
		if !slices.Contains(env, keep) {
			t.Errorf("auto updater environment dropped %s", keep)
		}
	}
	if !slices.Contains(env, envHookActive+"=1") {
		t.Errorf("auto updater environment lacks %s=1", envHookActive)
	}
}

// TestAutoUpdateFakeAgent is a cross-platform test helper subprocess invoked as
// a fake agent CLI when RWIKI_FAKE_HOOK_AGENT is set.
func TestAutoUpdateFakeAgent(t *testing.T) {
	mode := os.Getenv("RWIKI_FAKE_HOOK_AGENT")
	if mode == "" {
		return
	}
	// Track invocations in a counter file when requested.
	count := 1
	if cf := os.Getenv("RWIKI_FAKE_COUNT_FILE"); cf != "" {
		if raw, err := os.ReadFile(cf); err == nil {
			fmt.Sscanf(strings.TrimSpace(string(raw)), "%d", &count)
			count++
		}
		_ = os.WriteFile(cf, []byte(fmt.Sprintf("%d\n", count)), 0o600)
	}

	gitRun := func(dir string, args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_CONFIG_GLOBAL="+os.DevNull,
			"GIT_CONFIG_SYSTEM="+os.DevNull,
			"GIT_AUTHOR_NAME=test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "git %v failed: %v\n%s\n", args, err, out)
			os.Exit(2)
		}
	}

	switch mode {
	case "concurrent-main-commit":
		mainDir := os.Getenv("RWIKI_MAIN_REPO")
		if mainDir == "" {
			fmt.Fprintln(os.Stderr, "RWIKI_MAIN_REPO missing")
			os.Exit(2)
		}
		// Simulate the developer formatting/editing and making a new commit
		// in the main worktree while auto-update is running.
		target := filepath.Join(mainDir, "pkg", "alpha.go")
		if err := os.WriteFile(target, []byte("package pkg\n\n// Version 3 committed mid-run.\nfunc Alpha() int { return 3 }\n"), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		gitRun(mainDir, "add", "pkg/alpha.go")
		gitRun(mainDir, "commit", "-q", "-m", "commit during auto-update")
	case "modify-own-cwd":
		if err := os.WriteFile("rogue.txt", []byte("agent wrote here\n"), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	case "fail-first-then-succeed":
		if count == 1 {
			if stateDir := os.Getenv("RWIKI_FAKE_STATE_DIR"); stateDir != "" {
				j := hooks.Journal{Dir: stateDir}
				_, _, _ = j.Record(hooks.Event{
					Event:  "post-commit",
					Head:   os.Getenv("RWIKI_FAKE_NEW_HEAD"),
					Branch: "main",
				})
			}
			os.Exit(1)
		}
	case "always-fail":
		os.Exit(1)
	}

	// Emit a valid refreshed entry citing pkg/alpha.go (lines 1-4).
	fmt.Print(`<<<RWIKI_ENTRY>>>
---
id: modules/pkg
title: Package pkg
kind: module
summary: Alpha helper module.
scope:
  - pkg/**
sources:
  - path: pkg/alpha.go
    lines: 1-4
---
# Package pkg

Alpha returns the module value in ` + "`pkg/alpha.go:1-4`" + `.
<<<END_RWIKI_ENTRY>>>
`)
	os.Exit(0)
}

func TestAgentExecutorDefaultBudgetDoesNotImposeAPITokenCap(t *testing.T) {
	testenv.Isolate(t)
	dir := testenv.GitProject(t, map[string]string{"pkg/alpha.go": "package pkg\n"})
	eng := testenv.Open(t, dir)

	t.Run("agent_default_unlimited_tokens", func(t *testing.T) {
		cfg := &userconfig.Config{
			Version:         1,
			DefaultExecutor: "my-agent",
			Executors: map[string]userconfig.ExecutorProfile{
				"my-agent": {
					Type:    userconfig.ExecutorAgent,
					Command: []string{os.Args[0], "-test.run=^TestAutoUpdateFakeAgent$"},
				},
			},
		}
		ex, err := buildExecutor(eng, cfg, filepath.Join(t.TempDir(), "config.yaml"), runFlags{})
		if err != nil {
			t.Fatalf("buildExecutor(agent): %v", err)
		}
		bud := ex.Meter().Budget()
		if bud.MaxTokens != 0 {
			t.Fatalf("agent default MaxTokens = %d, want 0 (unlimited)", bud.MaxTokens)
		}
		if bud.MaxRequests != defaultMaxRequests {
			t.Fatalf("agent default MaxRequests = %d, want %d", bud.MaxRequests, defaultMaxRequests)
		}
	})

	t.Run("agent_honors_explicit_global_and_flag_budget", func(t *testing.T) {
		cfg := &userconfig.Config{
			Version:         1,
			DefaultExecutor: "my-agent",
			Budget:          userconfig.Budget{MaxTokens: 5_000_000},
			Executors: map[string]userconfig.ExecutorProfile{
				"my-agent": {
					Type:    userconfig.ExecutorAgent,
					Command: []string{os.Args[0], "-test.run=^TestAutoUpdateFakeAgent$"},
				},
			},
		}
		ex, err := buildExecutor(eng, cfg, filepath.Join(t.TempDir(), "config.yaml"), runFlags{})
		if err != nil {
			t.Fatalf("buildExecutor(agent global): %v", err)
		}
		if got := ex.Meter().Budget().MaxTokens; got != 5_000_000 {
			t.Fatalf("agent explicit global MaxTokens = %d, want 5000000", got)
		}

		ex2, err := buildExecutor(eng, cfg, filepath.Join(t.TempDir(), "config.yaml"), runFlags{maxTokens: 1_234_567})
		if err != nil {
			t.Fatalf("buildExecutor(agent flag): %v", err)
		}
		if got := ex2.Meter().Budget().MaxTokens; got != 1_234_567 {
			t.Fatalf("agent explicit flag MaxTokens = %d, want 1234567", got)
		}
	})

	t.Run("api_retains_default_3m_token_cap", func(t *testing.T) {
		cfg := &userconfig.Config{
			Version:         1,
			DefaultExecutor: "my-api",
			Executors: map[string]userconfig.ExecutorProfile{
				"my-api": {
					Type:     userconfig.ExecutorAPI,
					Protocol: "openai-chat",
					BaseURL:  "https://example.invalid/v1",
					Model:    "test-model",
				},
			},
		}
		t.Setenv("OPENAI_API_KEY", "test-key")
		ex, err := buildExecutor(eng, cfg, filepath.Join(t.TempDir(), "config.yaml"), runFlags{})
		if err != nil {
			t.Fatalf("buildExecutor(api): %v", err)
		}
		bud := ex.Meter().Budget()
		if bud.MaxTokens != defaultMaxTokens {
			t.Fatalf("API default MaxTokens = %d, want %d", bud.MaxTokens, defaultMaxTokens)
		}
		if bud.MaxRequests != defaultMaxRequests {
			t.Fatalf("API default MaxRequests = %d, want %d", bud.MaxRequests, defaultMaxRequests)
		}
	})
}

func setupStaleHookRepo(t *testing.T, trackRwiki bool) (dir string, headC1 string, stateDir string) {
	t.Helper()
	dir = testenv.GitProject(t, map[string]string{
		"go.mod":       "module example.com/test\n\ngo 1.24\n",
		"pkg/alpha.go": "package pkg\n\n// Version 1.\nfunc Alpha() int { return 1 }\n",
	})
	e := testenv.Open(t, dir)
	en := &knowledge.Entry{
		ID:      "modules/pkg",
		Title:   "Package pkg",
		Kind:    knowledge.KindModule,
		Summary: "Initial alpha module.",
		Scope:   []string{"pkg/**"},
		Sources: []knowledge.Source{{Path: "pkg/alpha.go", Lines: knowledge.Lines{From: 1, To: 4}}},
		Body:    "# Package pkg\n\nInitial version in `pkg/alpha.go:1-4`.\n",
	}
	if _, err := e.Submit(context.Background(), []*knowledge.Entry{en}, engine.SubmitOptions{By: "test"}); err != nil {
		t.Fatalf("seed submit: %v", err)
	}
	stateDir = e.P.StateDir()
	e.Close()

	if trackRwiki {
		testenv.Git(t, dir, "add", ".rwiki")
		testenv.Git(t, dir, "commit", "-q", "-m", "track rwiki")
	}

	// Commit C1 changes pkg/alpha.go, making modules/pkg stale.
	testenv.Write(t, dir, map[string]string{
		"pkg/alpha.go": "package pkg\n\n// Version 2.\nfunc Alpha() int { return 2 }\n",
	})
	testenv.Git(t, dir, "add", "pkg/alpha.go")
	testenv.Git(t, dir, "commit", "-q", "-m", "update alpha to v2")
	headC1 = testenv.Git(t, dir, "rev-parse", "HEAD")
	return dir, headC1, stateDir
}

func writeFakeAgentConfig(t *testing.T, envMap map[string]string) {
	t.Helper()
	cfgPath := os.Getenv("RWIKI_CONFIG")
	if cfgPath == "" {
		t.Fatal("RWIKI_CONFIG not set; call testenv.Isolate(t) first")
	}
	cfg := &userconfig.Config{
		Version:         1,
		DefaultExecutor: "fake-hook-agent",
		Concurrency:     1,
		Executors: map[string]userconfig.ExecutorProfile{
			"fake-hook-agent": {
				Type:    userconfig.ExecutorAgent,
				Command: []string{os.Args[0], "-test.run=^TestAutoUpdateFakeAgent$"},
				Env:     envMap,
			},
		},
	}
	raw, err := yaml.Marshal(cfg)
	if err != nil {
		t.Fatalf("marshal user config: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o700); err != nil {
		t.Fatalf("mkdir user config: %v", err)
	}
	if err := os.WriteFile(cfgPath, raw, 0o600); err != nil {
		t.Fatalf("save user config: %v", err)
	}
}

func TestAutoUpdateIsolatedFromConcurrentMainWorktreeChanges(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("process-group handling differs on Windows")
	}
	for _, trackRwiki := range []bool{false, true} {
		name := "untracked_rwiki"
		if trackRwiki {
			name = "tracked_rwiki"
		}
		t.Run(name, func(t *testing.T) {
			testenv.Isolate(t)
			dir, headC1, stateDir := setupStaleHookRepo(t, trackRwiki)
			writeFakeAgentConfig(t, map[string]string{
				"RWIKI_FAKE_HOOK_AGENT": "concurrent-main-commit",
				"RWIKI_MAIN_REPO":       dir,
			})

			j := hooks.Journal{Dir: stateDir}
			env := &Env{Dir: dir, Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}
			res := runAutoOnce(context.Background(), env, dir, 1, &hooks.Event{
				Event:  "post-commit",
				Head:   headC1,
				Branch: "main",
			}, j)

			if !res.OK || res.Published != 1 || res.Failed != 0 || res.Stopped != "" {
				t.Fatalf("runAutoOnce failed during concurrent main commit: %+v", res)
			}

			// Verify main repo advanced to C2 (our fake agent really committed in main).
			headAfter := testenv.Git(t, dir, "rev-parse", "HEAD")
			if headAfter == headC1 {
				t.Fatalf("expected concurrent commit in main worktree, HEAD still %s", headC1)
			}

			// Verify published entry landed in main repo's .rwiki/knowledge and records C1.
			e := testenv.Open(t, dir)
			it, err := e.Item("modules/pkg")
			if err != nil {
				t.Fatalf("read published entry from main repo: %v", err)
			}
			if !strings.Contains(it.Entry.Body, "Alpha returns the module value") {
				t.Fatalf("main repo entry was not updated: %q", it.Entry.Body)
			}
			if it.Entry.Origin == nil || it.Entry.Origin.Commit != headC1 {
				t.Fatalf("origin commit = %+v, want %s", it.Entry.Origin, headC1)
			}

			// Verify run summary was recorded in main project's StateDir.
			last := generate.LastRun(e)
			if last == nil || last.Run != res.Run {
				t.Fatalf("LastRun = %+v, want run %s", last, res.Run)
			}

			// Verify detached worktree was cleaned up.
			wtList := testenv.Git(t, dir, "worktree", "list", "--porcelain")
			if strings.Count(wtList, "worktree ") != 1 {
				t.Fatalf("expected temporary detached worktree to be removed, got:\n%s", wtList)
			}
			if entries, err := os.ReadDir(filepath.Join(stateDir, "auto-worktrees")); err == nil && len(entries) > 0 {
				t.Fatalf("leftover directories in auto-worktrees: %v", entries)
			}
		})
	}

	t.Run("still_catches_agent_write_inside_worktree", func(t *testing.T) {
		testenv.Isolate(t)
		dir, headC1, stateDir := setupStaleHookRepo(t, false)
		writeFakeAgentConfig(t, map[string]string{
			"RWIKI_FAKE_HOOK_AGENT": "modify-own-cwd",
		})

		j := hooks.Journal{Dir: stateDir}
		env := &Env{Dir: dir, Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}
		res := runAutoOnce(context.Background(), env, dir, 1, &hooks.Event{
			Event:  "post-commit",
			Head:   headC1,
			Branch: "main",
		}, j)

		if res.OK || res.Failed != 1 {
			t.Fatalf("expected agent write inside its own cwd to fail, got: %+v", res)
		}
		if len(res.FailedTasks) == 0 || !strings.Contains(res.FailedTasks[0], "modified the work tree") {
			t.Fatalf("expected agent_tree_modified failure, got: %+v", res.FailedTasks)
		}
	})
}

func TestAutoUpdateContinuesOnNewEventAfterTaskFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("process-group handling differs on Windows")
	}
	t.Run("retries_when_newer_event_arrives_during_failed_round", func(t *testing.T) {
		testenv.Isolate(t)
		t.Setenv(envAutoDelay, "10ms")
		dir, headC1, stateDir := setupStaleHookRepo(t, false)
		testenv.Git(t, dir, "config", "--local", hooks.AutoUpdateKey, hooks.ModeAuto)

		countFile := filepath.Join(t.TempDir(), "count.txt")
		writeFakeAgentConfig(t, map[string]string{
			"RWIKI_FAKE_HOOK_AGENT": "fail-first-then-succeed",
			"RWIKI_FAKE_COUNT_FILE": countFile,
			"RWIKI_FAKE_STATE_DIR":  stateDir,
			"RWIKI_FAKE_NEW_HEAD":   "2222222222222222222222222222222222222222",
		})

		j := hooks.Journal{Dir: stateDir}
		if _, _, err := j.Record(hooks.Event{Event: "post-commit", Head: headC1, Branch: "main"}); err != nil {
			t.Fatal(err)
		}

		env := &Env{Dir: dir, Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}
		if err := autoUpdate(context.Background(), env, []string{dir}); err != nil {
			t.Fatalf("autoUpdate error: %v", err)
		}

		rawCount, err := os.ReadFile(countFile)
		if err != nil {
			t.Fatalf("read count file: %v", err)
		}
		if got := strings.TrimSpace(string(rawCount)); got != "2" {
			t.Fatalf("fake agent invocations = %s, want 2 (round 2 should run for newer event)", got)
		}
		last := j.LoadAuto()
		if last == nil || !last.OK || last.Published != 1 {
			t.Fatalf("LoadAuto = %+v, want OK=true Published=1", last)
		}
	})

	t.Run("stops_after_task_failure_when_no_newer_event", func(t *testing.T) {
		testenv.Isolate(t)
		t.Setenv(envAutoDelay, "10ms")
		dir, headC1, stateDir := setupStaleHookRepo(t, false)
		testenv.Git(t, dir, "config", "--local", hooks.AutoUpdateKey, hooks.ModeAuto)

		countFile := filepath.Join(t.TempDir(), "count.txt")
		writeFakeAgentConfig(t, map[string]string{
			"RWIKI_FAKE_HOOK_AGENT": "always-fail",
			"RWIKI_FAKE_COUNT_FILE": countFile,
		})

		j := hooks.Journal{Dir: stateDir}
		if _, _, err := j.Record(hooks.Event{Event: "post-commit", Head: headC1, Branch: "main"}); err != nil {
			t.Fatal(err)
		}

		env := &Env{Dir: dir, Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}
		if err := autoUpdate(context.Background(), env, []string{dir}); err != nil {
			t.Fatalf("autoUpdate error: %v", err)
		}

		rawCount, err := os.ReadFile(countFile)
		if err != nil {
			t.Fatalf("read count file: %v", err)
		}
		if got := strings.TrimSpace(string(rawCount)); got != "1" {
			t.Fatalf("fake agent invocations = %s, want 1 (should not spin without new event)", got)
		}
	})
}
