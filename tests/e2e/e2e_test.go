// Package e2e drives the real repowiki binary the way users and agents do:
// separate processes, real git repositories and hooks, an isolated RepoWiki
// home, and a fake coding agent (this test binary) as the executor. No model
// or network is used.
package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

var bin string // the repowiki binary built by TestMain

func TestMain(m *testing.M) {
	if mode := os.Getenv("RWIKI_E2E_AGENT"); mode != "" {
		os.Exit(fakeAgent(mode))
	}
	dir, err := os.MkdirTemp("", "rwiki-e2e-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	bin = filepath.Join(dir, "rwiki")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	out, err := exec.Command("go", "build", "-o", bin, "github.com/edynasty/RepoWiki/cmd/rwiki").CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "building rwiki: %v\n%s", err, out)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

var (
	taskRe = regexp.MustCompile(`the entry id: (\S+), kind: (\S+)`)
	readRe = regexp.MustCompile(`(?m)^Read first:\n- (\S+)`)
)

// fakeAgent answers a RepoWiki task prompt with an entry citing lines 1-3
// of the first file the task lists. Modes: ok; slow:<id> sleeps before
// answering task <id>.
func fakeAgent(mode string) int {
	if mode == "unsafe-diagnostic" {
		fmt.Fprintln(os.Stderr, auditPayload)
		return 17
	}
	prompt := os.Args[len(os.Args)-1]
	m := taskRe.FindStringSubmatch(prompt)
	if m == nil {
		fmt.Fprintln(os.Stderr, "no task in prompt")
		return 2
	}
	if id, ok := strings.CutPrefix(mode, "slow:"); ok && id == m[1] {
		time.Sleep(60 * time.Second)
	}
	path := "go.mod"
	if rm := readRe.FindStringSubmatch(prompt); rm != nil {
		path = rm[1]
	}
	fmt.Printf("=== BEGIN RWIKI ENTRY ===\n---\nid: %s\nkind: %s\ntitle: Entry %s\nsummary: Knowledge about %s.\nbasis: source\n---\n\n## Purpose\n\nSee `%s:1-3`.\n=== END RWIKI ENTRY ===\n", m[1], m[2], m[1], m[1], path)
	return 0
}

// h is one isolated RepoWiki installation.
type h struct {
	t    *testing.T
	home string // RWIKI_HOME
	user string // HOME (agent skill directories)
	env  []string
}

func newH(t *testing.T) *h {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	x := &h{t: t, home: t.TempDir(), user: t.TempDir()}
	x.env = append(os.Environ(),
		"RWIKI_HOME="+x.home,
		"RWIKI_CONFIG="+filepath.Join(x.home, "config.yaml"),
		"RWIKI_LLM_BASE_URL=", "RWIKI_LLM_MODEL=", "RWIKI_LLM_API_KEY=", "RWIKI_EXECUTOR=",
		"RWIKI_HOOK_ACTIVE=", "RWIKI_HOOK_DISABLE=",
		"HOME="+x.user, "USERPROFILE="+x.user, "XDG_CONFIG_HOME="+filepath.Join(x.user, ".config"),
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
	)
	return x
}

// agent configures the fake agent as the default executor.
func (x *h) agent(mode string) {
	self, err := os.Executable()
	if err != nil {
		x.t.Fatal(err)
	}
	cfg := fmt.Sprintf("version: 1\nexecutor: agent:fake\nagents:\n  fake:\n    command: [%q, \"{prompt}\"]\n    env:\n      RWIKI_E2E_AGENT: %q\n", filepath.ToSlash(self), mode)
	if err := os.WriteFile(filepath.Join(x.home, "config.yaml"), []byte(cfg), 0o644); err != nil {
		x.t.Fatal(err)
	}
}

type result struct {
	out, err string
	code     int
}

func (x *h) cmd(dir string, stdin string, args ...string) *exec.Cmd {
	c := exec.Command(bin, args...)
	c.Dir = dir
	c.Env = x.env
	c.Stdin = strings.NewReader(stdin)
	return c
}

func (x *h) run(dir string, args ...string) result {
	x.t.Helper()
	return x.runIn(dir, "", args...)
}

func (x *h) runIn(dir, stdin string, args ...string) result {
	x.t.Helper()
	c := x.cmd(dir, stdin, args...)
	var o, e bytes.Buffer
	c.Stdout, c.Stderr = &o, &e
	err := c.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		x.t.Fatalf("rwiki %s: %v", strings.Join(args, " "), err)
	}
	return result{o.String(), e.String(), code}
}

// ok runs repowiki and fails the test on a non-zero exit.
func (x *h) ok(dir string, args ...string) string {
	x.t.Helper()
	r := x.run(dir, args...)
	if r.code != 0 {
		x.t.Fatalf("rwiki %s: exit %d\nstdout: %s\nstderr: %s", strings.Join(args, " "), r.code, r.out, r.err)
	}
	return r.out
}

// json runs repowiki --json and decodes stdout.
func (x *h) json(dir string, v any, args ...string) {
	x.t.Helper()
	out := x.ok(dir, append([]string{"--json"}, args...)...)
	if err := json.Unmarshal([]byte(out), v); err != nil {
		x.t.Fatalf("rwiki %s: bad JSON: %v\n%s", strings.Join(args, " "), err, out)
	}
}

func (x *h) git(dir string, args ...string) string {
	x.t.Helper()
	c := exec.Command("git", args...)
	c.Dir = dir
	c.Env = x.env
	out, err := c.CombinedOutput()
	if err != nil {
		x.t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, dir string, files map[string]string) {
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

func tempDir(t *testing.T) string {
	d := t.TempDir()
	if r, err := filepath.EvalSymlinks(d); err == nil {
		d = r
	}
	return d
}

func goFile(pkg string, n int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "package %s\n\n", pkg)
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "// F%d returns %d.\nfunc F%d() int { return %d }\n\n", i, i, i, i)
	}
	return b.String()
}

// repo creates a committed git repository with two substantial modules.
func (x *h) repo() string {
	dir := tempDir(x.t)
	x.git(dir, "init", "-q", "-b", "main")
	write(x.t, dir, map[string]string{
		"go.mod":                  "module example.com/sample\n\ngo 1.22\n",
		"README.md":               "# Sample\n\nA sample service.\n",
		"cmd/tool/main.go":        "package main\n\nfunc main() {}\n",
		"internal/alpha/alpha.go": goFile("alpha", 260),
		"internal/beta/beta.go":   goFile("beta", 260),
	})
	x.git(dir, "add", "-A")
	x.git(dir, "commit", "-q", "-m", "initial")
	return dir
}

const entryTmpl = `---
id: %s
kind: module
title: %s
summary: %s
basis: source
---

## Details

The function is defined at ` + "`%s`" + `.
`

func entry(id, title, summary, cite string) string {
	return fmt.Sprintf(entryTmpl, id, title, summary, cite)
}

type status struct {
	Project struct {
		Initialized bool   `json:"initialized"`
		Branch      string `json:"branch"`
	} `json:"project"`
	Knowledge struct {
		Total, Fresh, Stale, Unknown, Invalid int
	} `json:"knowledge"`
	Stale []struct {
		ID           string   `json:"id"`
		StaleSources []string `json:"staleSources"`
	} `json:"stale"`
	Uncommitted []string `json:"uncommitted"`
	Pending     int      `json:"pendingEvents"`
}

type runReport struct {
	Tasks []struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	} `json:"tasks"`
	Usage struct {
		Requests int `json:"requests"`
	} `json:"usage"`
	Published int    `json:"published"`
	Failed    int    `json:"failed"`
	Stopped   string `json:"stopped"`
}

type errorOut struct {
	Error struct {
		Code, Message, Hint string
	} `json:"error"`
}

func ids[T any](list []T, f func(T) string) []string {
	var out []string
	for _, v := range list {
		out = append(out, f(v))
	}
	return out
}

func has(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// TestQuickStartLifecycle is the README flow: init, plan, generate, the
// progressive loading commands, an uncommitted edit that makes one entry
// stale, and an update that refreshes only that entry.
func TestQuickStartLifecycle(t *testing.T) {
	x := newH(t)
	x.agent("ok")
	dir := x.repo()

	var st status
	x.json(dir, &st, "status")
	if st.Project.Initialized {
		t.Fatal("initialised before init")
	}
	x.ok(dir, "init")
	if _, err := os.Stat(filepath.Join(dir, ".rwiki", "config.yaml")); err != nil {
		t.Fatal(err)
	}

	var pl struct {
		Tasks []struct{ ID, Action string }
	}
	x.json(dir, &pl, "plan")
	planned := ids(pl.Tasks, func(t struct{ ID, Action string }) string { return t.ID })
	for _, want := range []string{"overview", "architecture", "modules/alpha", "modules/beta"} {
		if !has(planned, want) {
			t.Fatalf("plan %v lacks %s", planned, want)
		}
	}

	var gen runReport
	x.json(dir, &gen, "generate")
	if gen.Published != len(pl.Tasks) || gen.Failed != 0 || gen.Usage.Requests != len(pl.Tasks) {
		t.Fatalf("generate: %+v", gen)
	}
	x.json(dir, &st, "status")
	if st.Knowledge.Total != len(pl.Tasks) || st.Knowledge.Fresh != st.Knowledge.Total {
		t.Fatalf("after generate: %+v", st.Knowledge)
	}

	// L1-L4.
	var ov struct {
		Catalog []any `json:"catalog"`
	}
	x.json(dir, &ov, "overview", "--budget", "500")
	if len(ov.Catalog) == 0 {
		t.Fatal("empty overview catalog")
	}
	var sr struct {
		Hits []struct {
			ID        string `json:"id"`
			Freshness string `json:"freshness"`
			Content   string `json:"content"`
		} `json:"hits"`
	}
	x.json(dir, &sr, "search", "--path", "internal/alpha/alpha.go")
	if len(sr.Hits) == 0 || sr.Hits[0].ID != "modules/alpha" || sr.Hits[0].Freshness != "fresh" {
		t.Fatalf("path search: %+v", sr.Hits)
	}
	var rd struct {
		ID        string `json:"id"`
		Freshness string `json:"freshness"`
		Content   string `json:"content"`
		Sections  []struct {
			Anchor string `json:"anchor"`
		} `json:"sections"`
	}
	x.json(dir, &rd, "read", "modules/alpha#purpose")
	if !strings.Contains(rd.Content, "internal/alpha/alpha.go:1-3") || rd.Freshness != "fresh" {
		t.Fatalf("read: %+v", rd)
	}
	var src struct {
		Freshness string `json:"freshness"`
		Sources   []struct {
			Path, State string
		} `json:"sources"`
	}
	x.json(dir, &src, "sources", "modules/alpha")
	if len(src.Sources) != 1 || src.Sources[0].State != "ok" {
		t.Fatalf("sources: %+v", src)
	}

	// An edit of cited lines, not committed: the entry is stale at once,
	// without any hook, and status names the uncommitted change.
	alpha := filepath.Join(dir, "internal", "alpha", "alpha.go")
	data, _ := os.ReadFile(alpha)
	if err := os.WriteFile(alpha, bytes.Replace(data, []byte("package alpha"), []byte("package alpha // edited"), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	x.json(dir, &st, "status")
	if st.Knowledge.Stale != 1 || len(st.Stale) != 1 || st.Stale[0].ID != "modules/alpha" || !has(st.Uncommitted, "modules/alpha") {
		t.Fatalf("after edit: %+v stale=%+v uncommitted=%v", st.Knowledge, st.Stale, st.Uncommitted)
	}
	x.json(dir, &sr, "search", "alpha")
	for _, hit := range sr.Hits {
		if hit.ID == "modules/alpha" && hit.Freshness != "stale" {
			t.Fatalf("search reports %s for an edited source", hit.Freshness)
		}
	}
	if r := x.run(dir, "verify", "--strict"); r.code != 5 {
		t.Fatalf("verify --strict with stale knowledge: exit %d\n%s%s", r.code, r.out, r.err)
	}

	var up runReport
	x.json(dir, &up, "update")
	if up.Published != 1 || up.Usage.Requests != 1 || up.Tasks[0].ID != "modules/alpha" {
		t.Fatalf("update: %+v", up)
	}
	x.json(dir, &st, "status")
	if st.Knowledge.Stale != 0 || st.Knowledge.Fresh != st.Knowledge.Total {
		t.Fatalf("after update: %+v", st.Knowledge)
	}
	x.json(dir, &up, "update")
	if up.Published != 0 || up.Usage.Requests != 0 {
		t.Fatalf("second update did work: %+v", up)
	}
	x.ok(dir, "verify", "--strict")

	// Export is derived output and does not disturb freshness.
	exp := filepath.Join(tempDir(t), "site")
	x.ok(dir, "export", "--to", exp)
	if _, err := os.Stat(filepath.Join(exp, "modules", "alpha.md")); err != nil {
		t.Fatal(err)
	}
	if r := x.run(dir, "export", "--to", filepath.Join(dir, ".rwiki", "out")); r.code == 0 {
		t.Fatal("export into .rwiki was accepted")
	}
}

// TestErrorContract checks exit codes and JSON error payloads agents rely on.
func TestErrorContract(t *testing.T) {
	x := newH(t)
	dir := x.repo()
	cases := []struct {
		args []string
		exit int
		code string
	}{
		{[]string{"search", "x"}, 3, "not_initialized"},
		{[]string{"read", "overview"}, 3, "not_initialized"},
		{[]string{"search", "--bogus"}, 2, "usage"},
	}
	for _, c := range cases {
		r := x.run(dir, append([]string{"--json"}, c.args...)...)
		var e errorOut
		if r.code != c.exit || json.Unmarshal([]byte(r.out), &e) != nil || e.Error.Code != c.code {
			t.Errorf("%v: exit %d (want %d) out %q", c.args, r.code, c.exit, r.out)
		}
	}
	x.ok(dir, "init")
	r := x.run(dir, "--json", "read", "modules/nope")
	var e errorOut
	if r.code != 4 || json.Unmarshal([]byte(r.out), &e) != nil || e.Error.Code != "not_found" {
		t.Fatalf("missing entry: exit %d %q", r.code, r.out)
	}
	if r := x.run(dir, "--json", "generate"); r.code != 7 || !strings.Contains(r.out, "no_executor") {
		t.Fatalf("generate without an executor: exit %d %q", r.code, r.out)
	}
	if r := x.run(dir, "frobnicate"); r.code != 2 {
		t.Fatalf("unknown command: exit %d", r.code)
	}
	// The command works from a subdirectory: the root is discovered.
	var st status
	x.json(filepath.Join(dir, "internal", "alpha"), &st, "status")
	if !st.Project.Initialized {
		t.Fatal("subdirectory did not find the project")
	}
}

// TestPlainDirectory: no git at all.
func TestPlainDirectory(t *testing.T) {
	x := newH(t)
	dir := tempDir(t)
	write(t, dir, map[string]string{"lib/calc.py": "def add(a, b):\n    return a + b\n\n\ndef sub(a, b):\n    return a - b\n"})
	x.ok(dir, "init")
	x.runIn(dir, "", "status")
	r := x.runIn(dir, entry("modules/calc", "Calculator", "Adds and subtracts numbers.", "lib/calc.py:1-2"), "submit", "-")
	if r.code != 0 {
		t.Fatalf("submit: %d %s %s", r.code, r.out, r.err)
	}
	var sr struct {
		Hits []struct{ ID, Freshness string }
	}
	x.json(dir, &sr, "search", "subtracts numbers")
	if len(sr.Hits) != 1 || sr.Hits[0].Freshness != "fresh" {
		t.Fatalf("search: %+v", sr)
	}
	// Moving the cited block keeps the entry fresh (the block is found);
	// changing it makes the entry stale.
	write(t, dir, map[string]string{"lib/calc.py": "import math\n\n\ndef add(a, b):\n    return a + b\n\n\ndef sub(a, b):\n    return a - b\n"})
	x.json(dir, &sr, "search", "subtracts numbers")
	if sr.Hits[0].Freshness != "fresh" {
		t.Fatalf("moved block: %+v", sr)
	}
	write(t, dir, map[string]string{"lib/calc.py": "def add(a, b):\n    return b + a\n"})
	x.json(dir, &sr, "search", "subtracts numbers")
	if sr.Hits[0].Freshness != "stale" {
		t.Fatalf("changed block: %+v", sr)
	}
}

func journal(t *testing.T, home string) []map[string]any {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(home, "worktrees", "*", "events.jsonl"))
	var out []map[string]any
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			if l == "" {
				continue
			}
			var ev map[string]any
			if err := json.Unmarshal([]byte(l), &ev); err != nil {
				t.Fatalf("journal line %q: %v", l, err)
			}
			out = append(out, ev)
		}
	}
	return out
}

func events(evs []map[string]any) []string {
	var out []string
	for _, e := range evs {
		out = append(out, fmt.Sprint(e["event"]))
	}
	return out
}

// TestGitLifecycle installs hooks next to an existing user hook and checks
// commits, branch switches, renames, amends, worktrees and uninstall.
func TestGitLifecycle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("hook scripts are exercised on Unix")
	}
	x := newH(t)
	dir := x.repo()
	userHook := "#!/bin/sh\necho user-hook >> \"$(git rev-parse --git-dir)/user-hook.log\"\n"
	hookPath := filepath.Join(dir, ".git", "hooks", "post-commit")
	if err := os.WriteFile(hookPath, []byte(userHook), 0o755); err != nil {
		t.Fatal(err)
	}
	x.ok(dir, "init")
	if r := x.runIn(dir, entry("modules/alpha", "Alpha", "The alpha functions.", "internal/alpha/alpha.go:3-4"), "submit", "-"); r.code != 0 {
		t.Fatalf("submit: %s %s", r.out, r.err)
	}
	x.git(dir, "add", "-A")
	x.git(dir, "commit", "-q", "-m", "knowledge")
	x.ok(dir, "hooks", "install")

	start := time.Now()
	write(t, dir, map[string]string{"cmd/tool/main.go": "package main\n\nfunc main() { println() }\n"})
	x.git(dir, "commit", "-qam", "c1")
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("commit with hooks took %v", d)
	}
	if log, _ := os.ReadFile(filepath.Join(dir, ".git", "user-hook.log")); strings.Count(string(log), "user-hook") != 2 {
		t.Fatalf("user hook ran %q", log)
	}
	if ev := events(journal(t, x.home)); !has(ev, "post-commit") {
		t.Fatalf("journal %v", ev)
	}
	var st status
	x.json(dir, &st, "status")
	if st.Pending == 0 || st.Knowledge.Fresh != 1 {
		t.Fatalf("status after commit: %+v", st)
	}

	// A branch changes the cited function; freshness follows the checkout.
	x.git(dir, "checkout", "-q", "-b", "feature")
	alpha := filepath.Join(dir, "internal", "alpha", "alpha.go")
	data, _ := os.ReadFile(alpha)
	write(t, dir, map[string]string{"internal/alpha/alpha.go": strings.Replace(string(data), "return 0", "return -1", 1)})
	x.git(dir, "commit", "-qam", "change F0")
	x.json(dir, &st, "status")
	if st.Knowledge.Stale != 1 || st.Project.Branch != "feature" {
		t.Fatalf("feature branch: %+v", st)
	}
	x.git(dir, "checkout", "-q", "main")
	x.json(dir, &st, "status")
	if st.Knowledge.Stale != 0 {
		t.Fatalf("back on main: %+v", st)
	}
	if ev := events(journal(t, x.home)); !has(ev, "post-checkout") {
		t.Fatalf("journal %v", ev)
	}

	// Amend triggers post-rewrite; a rename leaves the citation missing.
	x.git(dir, "commit", "-q", "--amend", "-m", "c1 amended")
	if ev := events(journal(t, x.home)); !has(ev, "post-rewrite") {
		t.Fatalf("journal %v", ev)
	}
	x.git(dir, "mv", "internal/alpha/alpha.go", "internal/alpha/funcs.go")
	x.git(dir, "commit", "-qm", "rename")
	var src struct {
		Freshness string
		Sources   []struct{ Path, State string }
	}
	x.json(dir, &src, "sources", "modules/alpha")
	if src.Freshness != "stale" || src.Sources[0].State != "missing" {
		t.Fatalf("after rename: %+v", src)
	}

	// A linked worktree has its own state and sees its own files.
	wt := filepath.Join(tempDir(t), "wt")
	x.git(dir, "worktree", "add", "-q", wt, "feature")
	x.json(wt, &st, "status")
	if !st.Project.Initialized || st.Project.Branch != "feature" || st.Knowledge.Stale != 1 {
		t.Fatalf("worktree: %+v", st)
	}
	states, _ := filepath.Glob(filepath.Join(x.home, "worktrees", "*"))
	if len(states) < 2 {
		t.Fatalf("worktree shares state: %v", states)
	}

	// Uninstall restores the user's hook byte for byte.
	x.ok(dir, "hooks", "uninstall")
	if got, _ := os.ReadFile(hookPath); string(got) != userHook {
		t.Fatalf("hook after uninstall:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git", "hooks", "post-merge")); !os.IsNotExist(err) {
		t.Fatalf("post-merge left behind: %v", err)
	}
}

// TestHooksPathPolicy: core.hooksPath outside the work tree is used; inside
// the work tree (shared through version control) it needs --force and never
// allows auto mode.
func TestHooksPathPolicy(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("hook scripts are exercised on Unix")
	}
	x := newH(t)
	dir := x.repo()
	x.ok(dir, "init")
	shared := filepath.Join(tempDir(t), "hooks")
	x.git(dir, "config", "core.hooksPath", shared)
	x.ok(dir, "hooks", "install")
	if _, err := os.Stat(filepath.Join(shared, "post-commit")); err != nil {
		t.Fatal(err)
	}
	x.ok(dir, "hooks", "uninstall")

	x.git(dir, "config", "core.hooksPath", ".githooks")
	if r := x.run(dir, "hooks", "install"); r.code == 0 {
		t.Fatal("installed into a versioned hooks directory without --force")
	}
	if r := x.run(dir, "hooks", "install", "--force", "--mode", "auto"); r.code == 0 {
		t.Fatal("auto mode allowed in a versioned hooks directory")
	}
	if _, err := os.Stat(filepath.Join(dir, ".githooks")); !os.IsNotExist(err) {
		t.Fatal("a refused install left files behind")
	}
	x.ok(dir, "hooks", "install", "--force")
	if _, err := os.Stat(filepath.Join(dir, ".githooks", "post-commit")); err != nil {
		t.Fatal(err)
	}
}

// TestInterruptedGenerateResumes kills generate while the agent works and
// checks the rerun reuses what was published and releases the run lock.
func TestInterruptedGenerateResumes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses SIGKILL")
	}
	x := newH(t)
	dir := x.repo()
	x.ok(dir, "init")
	x.agent("slow:architecture")
	c := x.cmd(dir, "", "generate", "--concurrency", "1")
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(30 * time.Second)
	var st status
	for {
		x.json(dir, &st, "status")
		if st.Knowledge.Total >= 2 { // modules published; architecture is sleeping
			break
		}
		if time.Now().After(deadline) {
			c.Process.Kill()
			t.Fatalf("no progress: %+v", st)
		}
		time.Sleep(100 * time.Millisecond)
	}
	// A concurrent generate is refused while the first one runs.
	if r := x.run(dir, "generate"); r.code != 6 {
		t.Fatalf("concurrent generate: exit %d %s", r.code, r.err)
	}
	c.Process.Kill()
	c.Wait()
	published := st.Knowledge.Total

	x.agent("ok")
	var rep runReport
	x.json(dir, &rep, "generate")
	x.json(dir, &st, "status")
	if rep.Failed != 0 || st.Knowledge.Fresh != st.Knowledge.Total || rep.Usage.Requests != st.Knowledge.Total-published {
		t.Fatalf("rerun did not resume: report %+v status %+v (published before kill: %d)", rep, st.Knowledge, published)
	}
}

// TestConcurrentReadersSeeWholeEntries runs readers while a writer keeps
// replacing an entry; every read must succeed and return one whole version.
func TestConcurrentReadersSeeWholeEntries(t *testing.T) {
	x := newH(t)
	dir := x.repo()
	x.ok(dir, "init")
	versions := []string{
		entry("modules/alpha", "Alpha", "Version one of the alpha entry.", "internal/alpha/alpha.go:3-4"),
		entry("modules/alpha", "Alpha", "Version two of the alpha entry.", "internal/alpha/alpha.go:6-7"),
	}
	if r := x.runIn(dir, versions[0], "submit", "-"); r.code != 0 {
		t.Fatal(r.err)
	}
	stop := make(chan struct{})
	werr := make(chan error, 1)
	go func() {
		defer close(werr)
		for i := 1; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			c := x.cmd(dir, versions[i%2], "submit", "-")
			if out, err := c.CombinedOutput(); err != nil {
				werr <- fmt.Errorf("submit %d: %v %s", i, err, out)
				return
			}
		}
	}()
	errs := make(chan error, 64)
	done := make(chan struct{})
	for g := 0; g < 4; g++ {
		go func() {
			defer func() { done <- struct{}{} }()
			for i := 0; i < 15; i++ {
				c := x.cmd(dir, "", "--json", "read", "modules/alpha")
				out, err := c.Output()
				if err != nil {
					errs <- fmt.Errorf("read: %v", err)
					return
				}
				var rd struct{ Summary, Content string }
				if err := json.Unmarshal(out, &rd); err != nil {
					errs <- fmt.Errorf("read output: %v %q", err, out)
					return
				}
				if !strings.Contains(rd.Content, "alpha.go:3-4") && !strings.Contains(rd.Content, "alpha.go:6-7") {
					errs <- fmt.Errorf("partial entry: %q", rd.Content)
					return
				}
			}
		}()
	}
	for g := 0; g < 4; g++ {
		<-done
	}
	close(stop)
	if err := <-werr; err != nil {
		t.Fatal(err)
	}
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	x.ok(dir, "verify", "--strict")
}

// TestSecurityBoundaries: secrets, symlinks out of the root, traversal and
// the project exclusion policy hold for planning and for submitted entries.
func TestSecurityBoundaries(t *testing.T) {
	x := newH(t)
	dir := x.repo()
	outside := filepath.Join(tempDir(t), "outside.go")
	write(t, filepath.Dir(outside), map[string]string{"outside.go": "package outside\n\nvar Token = 1\n"})
	write(t, dir, map[string]string{
		".env":                    "API_KEY=sk-live-0123456789abcdef0123456789abcdef\n",
		"deploy/id_rsa":           "-----BEGIN OPENSSH PRIVATE KEY-----\nAAAA\n-----END OPENSSH PRIVATE KEY-----\n",
		"private/notes.go":        "package private\n\n// internal only\nvar X = 1\n",
		"internal/alpha/extra.go": "package alpha\n\n// Extra is extra.\nfunc Extra() {}\n",
	})
	if runtime.GOOS != "windows" {
		if err := os.Symlink(outside, filepath.Join(dir, "internal", "alpha", "link.go")); err != nil {
			t.Fatal(err)
		}
	}
	x.ok(dir, "init")
	cfgPath := filepath.Join(dir, ".rwiki", "config.yaml")
	cfg, _ := os.ReadFile(cfgPath)
	if err := os.WriteFile(cfgPath, append(cfg, []byte("exclude:\n  - /private/\n")...), 0o644); err != nil {
		t.Fatal(err)
	}

	var pl struct {
		Tasks []struct {
			Read []string `json:"read"`
		}
	}
	x.json(dir, &pl, "plan")
	for _, task := range pl.Tasks {
		for _, f := range task.Read {
			if f == ".env" || strings.Contains(f, "id_rsa") || strings.HasPrefix(f, "private/") || strings.HasSuffix(f, "link.go") {
				t.Fatalf("plan asks agents to read %s", f)
			}
		}
	}

	// Sources named in the header: each is refused with its reason.
	reject := func(path, want string) {
		t.Helper()
		e := strings.Replace(entry("modules/bad", "Bad", "A bad entry.", "internal/alpha/extra.go:3-4"),
			"basis: source\n", "basis: source\nsources:\n  - path: "+path+"\n    lines: 1-1\n", 1)
		r := x.runIn(dir, e, "--json", "submit", "-")
		if r.code == 0 {
			t.Fatalf("entry citing %s accepted", path)
		}
		if !strings.Contains(r.out, want) {
			t.Fatalf("entry citing %s: want %q, got %s", path, want, r.out)
		}
	}
	reject(".env", "excluded by policy (secret)")
	reject("deploy/id_rsa", "excluded by policy (secret)")
	reject("private/notes.go", "excluded by policy")
	reject("../outside.go", "outside the project")
	reject("/etc/passwd", "outside the project")
	if runtime.GOOS != "windows" {
		// A symbolic link is never followed, wherever it points.
		reject("internal/alpha/link.go", "excluded by policy (symlink)")
	}
	// Citations in the body go through the same policy.
	if r := x.runIn(dir, entry("modules/bad", "Bad", "A bad entry.", ".env:1"), "--json", "submit", "-"); r.code == 0 || !strings.Contains(r.out, "excluded by policy") {
		t.Fatalf("body citation of .env: exit %d %s", r.code, r.out)
	}
	// A secret pasted into an entry body is refused.
	body := entry("modules/leak", "Leak", "Leaks a key.", "internal/alpha/extra.go:3-4") + "\nkey: sk-live-0123456789abcdef0123456789abcdef\n"
	if r := x.runIn(dir, body, "--json", "submit", "-"); r.code == 0 || !strings.Contains(r.out, "secret_detected") {
		t.Fatalf("secret in body: exit %d %s", r.code, r.out)
	}
	// Ids cannot traverse out of the knowledge directory.
	if r := x.run(dir, "read", "../../etc/passwd"); r.code == 0 {
		t.Fatal("read accepted a traversing id")
	}
	if r := x.runIn(dir, strings.Replace(entry("x", "X", "X.", "internal/alpha/extra.go:3-4"), "id: x", "id: ../../escape", 1), "submit", "-"); r.code == 0 {
		t.Fatal("submit accepted a traversing id")
	}
	if matches, _ := filepath.Glob(filepath.Join(filepath.Dir(dir), "escape*")); len(matches) > 0 {
		t.Fatalf("file written outside the project: %v", matches)
	}
}

// TestSkillsLifecycle installs into a scratch HOME, refuses to touch a
// foreign skill and uninstalls cleanly.
func TestSkillsLifecycle(t *testing.T) {
	x := newH(t)
	dir := x.repo()
	foreign := filepath.Join(x.user, ".claude", "skills", "rwiki")
	write(t, foreign, map[string]string{"SKILL.md": "---\nname: rwiki\ndescription: someone else's\n---\n"})

	r := x.run(dir, "skills", "install", "--agent", "codex,claude")
	if r.code == 0 {
		t.Fatalf("installed over a foreign skill: %s", r.out)
	}
	if data, _ := os.ReadFile(filepath.Join(foreign, "SKILL.md")); !strings.Contains(string(data), "someone else") {
		t.Fatal("foreign skill modified")
	}
	x.ok(dir, "skills", "install", "--agent", "codex")
	skill := filepath.Join(x.user, ".agents", "skills", "rwiki", "SKILL.md")
	data, err := os.ReadFile(skill)
	if err != nil || !strings.HasPrefix(string(data), "---\nname: rwiki\n") {
		t.Fatalf("installed skill: %v %.80q", err, data)
	}
	refs, _ := filepath.Glob(filepath.Join(filepath.Dir(skill), "references", "*.md"))
	if len(refs) < 4 {
		t.Fatalf("references: %v", refs)
	}
	// Reinstalling is a no-op; an edited copy is kept.
	x.ok(dir, "skills", "install", "--agent", "codex")
	if err := os.WriteFile(skill, append(data, []byte("\nlocal note\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := x.run(dir, "skills", "uninstall", "--agent", "codex"); r.code == 0 {
		t.Fatal("uninstall removed an edited skill")
	}
	x.ok(dir, "skills", "uninstall", "--agent", "codex", "--force")
	if _, err := os.Stat(filepath.Dir(skill)); !os.IsNotExist(err) {
		t.Fatal("skill directory left behind")
	}
	// Project-scoped install.
	x.ok(dir, "skills", "install", "--project", "--agent", "claude")
	if _, err := os.Stat(filepath.Join(dir, ".claude", "skills", "rwiki", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
}

// TestWorkspace: members are discovered, reported and searched together;
// a member path cannot leave the workspace.
func TestWorkspace(t *testing.T) {
	x := newH(t)
	root := tempDir(t)
	for _, name := range []string{"core", "desktop"} {
		d := filepath.Join(root, name)
		write(t, d, map[string]string{"src/auth.go": "package src\n\n// Auth checks tokens.\nfunc Auth(t string) bool { return t != \"\" }\n"})
		x.git(d, "init", "-q", "-b", "main")
		x.git(d, "add", "-A")
		x.git(d, "commit", "-qm", "i")
	}
	x.ok(root, "workspace", "init")
	x.ok(filepath.Join(root, "core"), "init")
	if r := x.runIn(filepath.Join(root, "core"), entry("modules/auth", "Authentication", "Token checks for the core service.", "src/auth.go:3-4"), "submit", "-"); r.code != 0 {
		t.Fatal(r.err)
	}
	var ws struct {
		Members []struct {
			Name        string
			Initialized bool
		}
	}
	x.json(root, &ws, "workspace", "status")
	if len(ws.Members) != 2 || !ws.Members[0].Initialized || ws.Members[1].Initialized {
		t.Fatalf("workspace status: %+v", ws)
	}
	var sr struct {
		Hits []struct{ Member, ID string }
	}
	x.json(filepath.Join(root, "desktop"), &sr, "workspace", "search", "token")
	if len(sr.Hits) != 1 || sr.Hits[0].Member != "core" {
		t.Fatalf("workspace search: %+v", sr)
	}
	evil := filepath.Join(root, ".rwiki", "workspace.yaml")
	if err := os.WriteFile(evil, []byte("version: 1\nmembers:\n  - path: ../elsewhere\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := x.run(root, "workspace", "status"); r.code == 0 {
		t.Fatal("workspace member outside the root accepted")
	}
}

// TestDoctor runs the diagnostics on a healthy project.
func TestDoctor(t *testing.T) {
	x := newH(t)
	dir := x.repo()
	x.ok(dir, "init")
	var d struct {
		Checks []struct{ Area, Status string }
	}
	x.json(dir, &d, "doctor")
	for _, c := range d.Checks {
		if c.Status == "fail" {
			t.Fatalf("doctor: %+v", d.Checks)
		}
	}
}
