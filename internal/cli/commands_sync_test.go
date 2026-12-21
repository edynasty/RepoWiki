package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/hooks"
	"github.com/edynasty/RepoWiki/internal/merge"
	"github.com/edynasty/RepoWiki/internal/project"
	wikisync "github.com/edynasty/RepoWiki/internal/sync"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func runCLI(t *testing.T, dir string, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	full := append([]string{"-C", dir}, args...)
	code := Main(full, strings.NewReader(stdin), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func runCLIJSON[T any](t *testing.T, dir string, args ...string) T {
	t.Helper()
	code, stdout, stderr := runCLI(t, dir, "", append([]string{"--json"}, args...)...)
	if code != 0 {
		t.Fatalf("rwiki %v exited %d\nstdout:\n%s\nstderr:\n%s", args, code, stdout, stderr)
	}
	var out T
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatalf("unmarshal json for %v: %v\nraw:\n%s", args, err, stdout)
	}
	return out
}

func TestCLI_HooksBranchFilterAndWikiOnlySkip(t *testing.T) {
	ctx := context.Background()
	testenv.Isolate(t)

	dir := testenv.GitProject(t, map[string]string{
		"main.go": "package main\nfunc main() {}\n",
	})
	testenv.Git(t, dir, "config", "user.name", "Test")
	testenv.Git(t, dir, "config", "user.email", "test@example.com")
	if code, _, stderr := runCLI(t, dir, "", "init"); code != 0 {
		t.Fatalf("rwiki init failed (%d): %s", code, stderr)
	}

	// Install lazy hooks limited to main.
	if code, _, stderr := runCLI(t, dir, "", "hooks", "install", "--mode", "lazy", "--branches", "main"); code != 0 {
		t.Fatalf("hooks install failed (%d): %s", code, stderr)
	}
	// Disable live git hook execution while constructing test commits so we test
	// cmdHookEvent directly and deterministically.
	t.Setenv("RWIKI_HOOK_DISABLE", "1")

	p, err := project.Discover(ctx, dir)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	j := hooks.Journal{Dir: p.StateDir()}

	// Commit on feature/a must be skipped by branch filter.
	testenv.Git(t, dir, "checkout", "-b", "feature/a")
	testenv.Write(t, dir, map[string]string{"feat.go": "package main\n"})
	testenv.Git(t, dir, "add", "feat.go")
	testenv.Git(t, dir, "commit", "-q", "-m", "feat commit")

	t.Setenv("RWIKI_HOOK_DISABLE", "")
	if code, _, stderr := runCLI(t, dir, "", "hook", "post-commit", "--project", "."); code != 0 {
		t.Fatalf("hook event on feature/a failed (%d): %s", code, stderr)
	}
	if j.LastSeq() != 0 {
		t.Fatalf("expected feature/a event to be skipped, got LastSeq=%d", j.LastSeq())
	}

	// Wiki-only commit on main must also be skipped.
	t.Setenv("RWIKI_HOOK_DISABLE", "1")
	testenv.Git(t, dir, "checkout", "main")
	testenv.Write(t, dir, map[string]string{
		".rwiki/knowledge/overview.md": "---\nid: overview\ntitle: Overview\nkind: overview\nmanaged: true\n---\n\nBody\n",
	})
	testenv.Git(t, dir, "add", "-f", ".rwiki/knowledge/overview.md")
	testenv.Git(t, dir, "commit", "-q", "-m", "wiki only")

	t.Setenv("RWIKI_HOOK_DISABLE", "")
	if code, _, stderr := runCLI(t, dir, "", "hook", "post-commit", "--project", "."); code != 0 {
		t.Fatalf("hook event on wiki-only commit failed (%d): %s", code, stderr)
	}
	if j.LastSeq() != 0 {
		t.Fatalf("expected wiki-only commit on main to be skipped, got LastSeq=%d", j.LastSeq())
	}

	// Real code commit on main must be recorded with branch, head, and sourceTree.
	t.Setenv("RWIKI_HOOK_DISABLE", "1")
	testenv.Write(t, dir, map[string]string{"main.go": "package main\nfunc main() { println(1) }\n"})
	testenv.Git(t, dir, "add", "main.go")
	testenv.Git(t, dir, "commit", "-q", "-m", "code change on main")

	t.Setenv("RWIKI_HOOK_DISABLE", "")
	if code, _, stderr := runCLI(t, dir, "", "hook", "post-commit", "--project", "."); code != 0 {
		t.Fatalf("hook event on main code commit failed (%d): %s", code, stderr)
	}
	if j.LastSeq() != 1 {
		t.Fatalf("expected main code commit to be recorded, got LastSeq=%d", j.LastSeq())
	}
	pending, _, err := j.Pending()
	if err != nil || len(pending) != 1 {
		t.Fatalf("Pending: %v len=%d", err, len(pending))
	}
	if pending[0].Branch != "main" || pending[0].Head == "" || pending[0].SourceTree == "" {
		t.Fatalf("unexpected recorded event: %+v", pending[0])
	}
}

func TestCLI_SyncConfigPushPullHistoryAndPreview(t *testing.T) {
	ctx := context.Background()
	testenv.Isolate(t)

	bare := filepath.Join(t.TempDir(), "origin.git")
	dir := testenv.GitProject(t, map[string]string{
		"main.go": "package main\nfunc main() {}\n",
	})
	testenv.Git(t, dir, "config", "user.name", "Alice")
	testenv.Git(t, dir, "config", "user.email", "alice@example.com")
	testenv.Git(t, dir, "init", "--bare", bare)
	testenv.Git(t, dir, "remote", "add", "origin", bare)
	testenv.Git(t, dir, "push", "-u", "origin", "main")
	if code, _, stderr := runCLI(t, dir, "", "init"); code != 0 {
		t.Fatalf("rwiki init failed (%d): %s", code, stderr)
	}

	testenv.Write(t, dir, map[string]string{
		".rwiki/knowledge/overview.md": "---\nid: overview\ntitle: 项目概览\nkind: overview\nmanaged: true\n---\n\n内容\n",
	})

	// Configure git-branch mode via CLI.
	cfgResp := runCLIJSON[struct {
		OK     bool                     `json:"ok"`
		Config wikisync.EffectiveConfig `json:"config"`
	}](t, dir, "sync", "config", "set",
		"--mode", "git-branch",
		"--target-type", "same-repo-branch",
		"--remote", "origin",
		"--branch", "rwiki-docs",
		"--source-branch", "main",
		"--hook-branches", "main",
		"--role", "publisher",
		"--auto-pull", "true",
		"--auto-push", "true",
		"--exclude-locally", "true",
	)
	if !cfgResp.OK || cfgResp.Config.Mode != wikisync.ModeGitBranch || cfgResp.Config.Role != wikisync.RolePublisher {
		t.Fatalf("unexpected config save response: %+v", cfgResp)
	}

	// Test connection.
	testResp := runCLIJSON[wikisync.TestResult](t, dir, "sync", "test")
	if !testResp.OK {
		t.Fatalf("sync test failed: %+v", testResp)
	}

	// Push to rwiki-docs.
	pushResp := runCLIJSON[wikisync.PushResult](t, dir, "sync", "push")
	if !pushResp.OK || pushResp.Commit == "" {
		t.Fatalf("sync push failed: %+v", pushResp)
	}

	// History should contain our pushed commit.
	histResp := runCLIJSON[wikisync.HistoryResult](t, dir, "sync", "history", "--limit", "5")
	if len(histResp.Commits) == 0 {
		t.Fatalf("expected non-empty sync history, got %+v", histResp)
	}

	// Status should report git-branch & 1 page.
	stResp := runCLIJSON[wikisync.StatusReport](t, dir, "sync", "status")
	if stResp.WikiStorage != wikisync.ModeGitBranch || stResp.Pages != 1 {
		t.Fatalf("unexpected sync status: %+v", stResp)
	}

	// Migrate check should succeed with zero tracked files.
	migResp := runCLIJSON[wikisync.MigrationCheck](t, dir, "sync", "migrate-check", "--to", "git-branch")
	if !migResp.Safe {
		t.Fatalf("expected safe migration check: %+v", migResp)
	}

	// Feature branch local preview overlay + clean.
	testenv.Git(t, dir, "checkout", "-b", "feature/order")
	p, err := project.Discover(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	prevDir := project.PreviewKnowledgeDir(p.StateDir(), "feature/order")
	if err := os.MkdirAll(prevDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prevDir, "order.md"), []byte("---\nid: order\ntitle: 订单预览\nkind: module\nmanaged: true\n---\n\nPreview\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	prevStatus := runCLIJSON[struct {
		Branch         string   `json:"branch"`
		PreviewEntries []string `json:"previewEntries"`
	}](t, dir, "sync", "preview", "--status")
	if len(prevStatus.PreviewEntries) != 1 || prevStatus.PreviewEntries[0] != "order" {
		t.Fatalf("unexpected preview status: %+v", prevStatus)
	}
	cleanResp := runCLIJSON[struct {
		OK bool `json:"ok"`
	}](t, dir, "sync", "preview", "--clean")
	if !cleanResp.OK {
		t.Fatalf("preview clean failed: %+v", cleanResp)
	}
}

func TestCLI_GitSetupMergeAndMergeResolve(t *testing.T) {
	testenv.Isolate(t)

	dir := testenv.GitProject(t, map[string]string{
		"main.go": "package main\nfunc main() {}\n",
	})
	testenv.Git(t, dir, "config", "user.name", "Alice")
	testenv.Git(t, dir, "config", "user.email", "alice@example.com")
	if code, _, stderr := runCLI(t, dir, "", "init"); code != 0 {
		t.Fatalf("rwiki init failed (%d): %s", code, stderr)
	}

	// Setup merge driver via CLI.
	setupResp := runCLIJSON[merge.Status](t, dir, "git", "setup-merge")
	if !setupResp.MergeDriverInstalled || !setupResp.GitattributesConfigured {
		t.Fatalf("expected merge driver installed: %+v", setupResp)
	}

	// Uninstall merge driver to simulate pre-driver conflict on both managed & unmanaged files.
	unResp := runCLIJSON[merge.Status](t, dir, "git", "setup-merge", "--uninstall")
	if unResp.MergeDriverInstalled || unResp.GitattributesConfigured {
		t.Fatalf("expected merge driver uninstalled: %+v", unResp)
	}

	testenv.Write(t, dir, map[string]string{
		".rwiki/knowledge/overview.md":  "---\nid: overview\ntitle: Overview\nkind: overview\nmanaged: true\n---\n\nBase\n",
		".rwiki/knowledge/decisions.md": "---\nid: decisions\ntitle: Decisions\nkind: guide\nmanaged: false\n---\n\nBase decision\n",
	})
	testenv.Git(t, dir, "add", "-f", ".rwiki/knowledge/overview.md", ".rwiki/knowledge/decisions.md")
	testenv.Git(t, dir, "commit", "-q", "-m", "base wiki")

	testenv.Git(t, dir, "checkout", "-b", "feat/conflict")
	testenv.Write(t, dir, map[string]string{
		".rwiki/knowledge/overview.md":  "---\nid: overview\ntitle: Overview\nkind: overview\nmanaged: true\n---\n\nTheirs\n",
		".rwiki/knowledge/decisions.md": "---\nid: decisions\ntitle: Decisions\nkind: guide\nmanaged: false\n---\n\nTheirs decision\n",
	})
	testenv.Git(t, dir, "add", "-f", ".rwiki/knowledge/overview.md", ".rwiki/knowledge/decisions.md")
	testenv.Git(t, dir, "commit", "-q", "-m", "feat wiki")

	testenv.Git(t, dir, "checkout", "main")
	testenv.Write(t, dir, map[string]string{
		".rwiki/knowledge/overview.md":  "---\nid: overview\ntitle: Overview\nkind: overview\nmanaged: true\n---\n\nOurs\n",
		".rwiki/knowledge/decisions.md": "---\nid: decisions\ntitle: Decisions\nkind: guide\nmanaged: false\n---\n\nOurs decision\n",
	})
	testenv.Git(t, dir, "add", "-f", ".rwiki/knowledge/overview.md", ".rwiki/knowledge/decisions.md")
	testenv.Git(t, dir, "commit", "-q", "-m", "main wiki")

	cmd := exec.Command("git", "merge", "feat/conflict")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("expected git merge conflict, got clean merge:\n%s", out)
	}

	// Inspect git status via CLI.
	stResp := runCLIJSON[merge.Status](t, dir, "git", "status")
	if len(stResp.ConflictedManaged) != 1 || len(stResp.ConflictedUnmanaged) != 1 {
		t.Fatalf("unexpected git status conflicts: %+v", stResp)
	}

	// Run merge-resolve: managed file auto-resolved & queued; manual file reported.
	resResp := runCLIJSON[merge.ResolveResult](t, dir, "merge-resolve")
	if len(resResp.Resolved) != 1 || len(resResp.ForceRegenerate) != 1 || len(resResp.ManualRequired) != 1 {
		t.Fatalf("unexpected merge-resolve result: %+v", resResp)
	}

	// Apply confirmed manual resolution via stdin.
	mergedManual := "---\nid: decisions\ntitle: Decisions\nkind: guide\nmanaged: false\n---\n\nCombined Ours + Theirs decision\n"
	if code, stdout, stderr := runCLI(t, dir, mergedManual, "--json", "merge-resolve", "--apply-path", ".rwiki/knowledge/decisions.md", "--file", "-"); code != 0 {
		t.Fatalf("merge-resolve --apply-path failed (%d):\nstdout:%s\nstderr:%s", code, stdout, stderr)
	}

	afterSt := runCLIJSON[merge.Status](t, dir, "git", "status")
	if len(afterSt.ConflictedManaged) != 0 || len(afterSt.ConflictedUnmanaged) != 0 {
		t.Fatalf("expected all conflicts cleared, got %+v", afterSt)
	}
}
