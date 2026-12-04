package cli

import (
	"slices"
	"testing"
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
