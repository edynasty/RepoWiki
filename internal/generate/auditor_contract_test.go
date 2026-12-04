package generate

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func TestIndependentFingerprintFaithfulness(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix path and mode controls")
	}
	t.Run("native hook path uses filesystem parent resolution", func(t *testing.T) {
		testenv.Isolate(t)
		dir := testenv.GitProject(t, map[string]string{"README.md": "fixture\n"})
		real := filepath.Join(dir, ".git", "fixture")
		hooks := filepath.Join(real, "hooks")
		for _, d := range []string{hooks, filepath.Join(real, "child")} {
			if err := os.MkdirAll(d, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Symlink("fixture/child", filepath.Join(dir, ".git", "hook-alias")); err != nil {
			t.Fatal(err)
		}
		testenv.Git(t, dir, "config", "core.hooksPath", ".git/hook-alias/../hooks")
		hook := filepath.Join(hooks, "pre-commit")
		rc03WriteHook(t, hook, "#!/bin/sh\nexit 0\n", 0o755)
		e := testenv.Open(t, dir)
		ctx := context.Background()
		gitPath, err := e.P.Git.Run(ctx, "rev-parse", "--git-path", "hooks")
		if err != nil {
			t.Fatal(err)
		}
		fp := WorkTreeFingerprint(e)
		before, err := fp(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		rc03WriteHook(t, hook, "#!/bin/sh\n# changed fixture\nexit 0\n", 0o755)
		after, err := fp(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("native hook path: %q; fingerprint changed=%t", gitPath, before != after)
		if before == after {
			t.Fatal("fingerprint missed changes at the native hook directory")
		}
	})
	t.Run("mode of a tracked knowledge entry", func(t *testing.T) {
		testenv.Isolate(t)
		dir := testenv.GitProject(t, map[string]string{"README.md": "fixture\n", ".rwiki/knowledge/test.md": "fixture\n"})
		e := testenv.Open(t, dir)
		fp := WorkTreeFingerprint(e)
		before, err := fp(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(e.Store.Path("test"), 0o755); err != nil {
			t.Fatal(err)
		}
		after, err := fp(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf(".rwiki entry executable-bit change observed=%t", before != after)
		if before == after {
			t.Fatal("fingerprint missed the knowledge entry's mode-only change")
		}
	})
}

func TestIndependentFingerprintRejectsOversizedState(t *testing.T) {
	testenv.Isolate(t)
	dir := testenv.PlainProject(t, map[string]string{"README.md": "fixture"})
	e := testenv.Open(t, dir)
	testenv.Write(t, dir, map[string]string{".rwiki/knowledge/test.md": "fixture"})
	if err := os.Truncate(e.Store.Path("test"), (4<<20)+1); err != nil {
		t.Fatal(err)
	}
	if _, err := WorkTreeFingerprint(e)(context.Background(), nil); !errors.Is(err, fsx.ErrTooLarge) {
		t.Fatalf("oversized internal state: want a bounded read error, got %v", err)
	}
}
