package project_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/gitx"
	"github.com/edynasty/RepoWiki/internal/project"
	"github.com/edynasty/RepoWiki/internal/testenv"
)

func discover(t *testing.T, dir string) *project.Project {
	t.Helper()
	p, err := project.Discover(context.Background(), dir)
	if err != nil {
		t.Fatalf("Discover(%q): %v", dir, err)
	}
	return p
}

func isolateGit(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
}

// projectAt builds a Project for a directory the way Discover would, so Init
// can be exercised for a nested project.
func projectAt(t *testing.T, root, home string) *project.Project {
	t.Helper()
	p := &project.Project{Root: root, Home: home, Config: project.DefaultConfig()}
	if repo, err := gitx.Find(context.Background(), root); err == nil {
		p.Git = repo
	}
	return p
}

func TestDiscoverBasics(t *testing.T) {
	testenv.Isolate(t)
	plain := testenv.PlainProject(t, map[string]string{"a.txt": "a", "sub/b.txt": "b"})
	p := discover(t, plain)
	if p.Root != plain {
		t.Errorf("Root = %q, want %q", p.Root, plain)
	}
	if p.Git != nil {
		t.Errorf("Git = %+v, want nil outside a repository", p.Git)
	}
	if p.Initialized {
		t.Error("an uninitialised directory was Initialized")
	}
	if p.Config == nil || p.Config.Version != project.ConfigVersion || p.Config.Language != "en" {
		t.Errorf("Config defaults = %+v", p.Config)
	}
	if p.Name() != filepath.Base(plain) {
		t.Errorf("Name = %q, want %q", p.Name(), filepath.Base(plain))
	}
	if err := p.Require(); !errors.Is(err, project.ErrNotInitialized) {
		t.Errorf("Require = %v, want ErrNotInitialized", err)
	}
	// Outside git, the given directory (not an ancestor) is the root.
	if sub := discover(t, filepath.Join(plain, "sub")); sub.Root != filepath.Join(plain, "sub") {
		t.Errorf("Root from a subdirectory = %q, want the subdirectory itself", sub.Root)
	}
	// A file path resolves to the project containing it.
	if file := discover(t, filepath.Join(plain, "a.txt")); file.Root != plain {
		t.Errorf("Root from a file = %q, want %q", file.Root, plain)
	}

	isolateGit(t)
	repo := testenv.GitProject(t, map[string]string{"go.mod": "module x\n", "sub/deep/c.txt": "c"})
	gp := discover(t, repo)
	if gp.Git == nil {
		t.Fatal("Git is nil inside a repository")
	}
	if gp.Root != repo {
		t.Errorf("Root in git = %q, want the work tree top %q", gp.Root, repo)
	}
	if gp.Initialized {
		t.Error("a repository without .rwiki was Initialized")
	}
	if sub := discover(t, filepath.Join(repo, "sub", "deep")); sub.Root != repo {
		t.Errorf("Root from a git subdirectory = %q, want %q", sub.Root, repo)
	}
	// After Init the same directory is discovered as initialised.
	if _, err := gp.Init(project.InitOptions{}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	again := discover(t, filepath.Join(repo, "sub"))
	if !again.Initialized || again.Root != repo {
		t.Errorf("after Init: initialized=%v root=%q", again.Initialized, again.Root)
	}
	if again.RelRoot() != "" {
		t.Errorf("RelRoot at the work tree top = %q, want empty", again.RelRoot())
	}
}

func TestDiscoverNestedProjects(t *testing.T) {
	home := testenv.Isolate(t)
	isolateGit(t)
	repo := testenv.GitProject(t, map[string]string{
		"README.md":          "# mono\n",
		"services/api/x.txt": "api",
		"services/web/y.txt": "web",
	})
	apiDir := filepath.Join(repo, "services", "api")
	webDir := filepath.Join(repo, "services", "web")
	for _, dir := range []string{apiDir, webDir} {
		if _, err := projectAt(t, dir, home).Init(project.InitOptions{}); err != nil {
			t.Fatalf("Init(%q): %v", dir, err)
		}
	}
	testenv.Write(t, repo, map[string]string{
		"services/api/.rwiki/config.yaml": "version: 1\nname: api-service\n",
		"services/web/.rwiki/config.yaml": "version: 1\nname: web-frontend\n",
	})

	api := discover(t, apiDir)
	if !api.Initialized || api.Root != apiDir {
		t.Errorf("api project: root=%q initialized=%v", api.Root, api.Initialized)
	}
	if api.Name() != "api-service" {
		t.Errorf("api Name = %q", api.Name())
	}
	if api.RelRoot() != "services/api" {
		t.Errorf("api RelRoot = %q", api.RelRoot())
	}
	// A deeper directory belongs to the nearest initialised ancestor.
	if err := os.MkdirAll(filepath.Join(apiDir, "internal", "deep"), 0o755); err != nil {
		t.Fatal(err)
	}
	if deep := discover(t, filepath.Join(apiDir, "internal", "deep")); deep.Root != apiDir {
		t.Errorf("deep Root = %q, want %q", deep.Root, apiDir)
	}
	if web := discover(t, webDir); web.Root != webDir || web.Name() != "web-frontend" {
		t.Errorf("web project = %q %q", web.Root, web.Name())
	}
	// The repository root is a project of its own (uninitialised).
	if root := discover(t, repo); root.Root != repo || root.Initialized {
		t.Errorf("repo root = %q initialized=%v", root.Root, root.Initialized)
	}
}

func TestDiscoverConfigOutsideGitTopIsIgnored(t *testing.T) {
	testenv.Isolate(t)
	isolateGit(t)
	parent := t.TempDir()
	if _, err := projectAt(t, parent, t.TempDir()).Init(project.InitOptions{}); err != nil {
		t.Fatalf("Init(parent): %v", err)
	}
	repo := filepath.Join(parent, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	testenv.Git(t, repo, "init", "-q", "-b", "main")
	testenv.Write(t, repo, map[string]string{"a.txt": "a"})
	testenv.Git(t, repo, "add", "-A")
	testenv.Git(t, repo, "commit", "-q", "-m", "init")

	resolvedRepo, _ := filepath.EvalSymlinks(repo)
	resolvedParent, _ := filepath.EvalSymlinks(parent)
	p := discover(t, repo)
	if p.Initialized {
		t.Error("a config above the git work tree was adopted")
	}
	if p.Root != resolvedRepo {
		t.Errorf("Root = %q, want the work tree top %q", p.Root, resolvedRepo)
	}
	// Outside git, the same config is found above the directory.
	if np := discover(t, parent); !np.Initialized || np.Root != resolvedParent {
		t.Errorf("non-git parent = %q initialized=%v", np.Root, np.Initialized)
	}
}

func TestDiscoverSymlinkedDirectory(t *testing.T) {
	testenv.Isolate(t)
	real := testenv.PlainProject(t, map[string]string{"a.txt": "a"})
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	p := discover(t, link)
	if want, _ := filepath.EvalSymlinks(real); p.Root != want {
		t.Errorf("Root = %q, want the resolved %q", p.Root, want)
	}
}

func TestHomePrecedence(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix home layout")
	}
	t.Run("RWIKI_HOME", func(t *testing.T) {
		want := t.TempDir()
		t.Setenv("RWIKI_HOME", want)
		got, err := project.Home()
		if err != nil || got != want {
			t.Errorf("Home = %q, %v; want %q", got, err, want)
		}
	})
	t.Run("RWIKI_HOME relative", func(t *testing.T) {
		t.Setenv("RWIKI_HOME", filepath.Join("relative", "home"))
		got, err := project.Home()
		if err != nil || !filepath.IsAbs(got) {
			t.Errorf("Home = %q, %v; want an absolute path", got, err)
		}
	})
	t.Run("XDG_STATE_HOME", func(t *testing.T) {
		xdg := t.TempDir()
		t.Setenv("RWIKI_HOME", "")
		t.Setenv("XDG_STATE_HOME", xdg)
		got, err := project.Home()
		if err != nil || got != filepath.Join(xdg, "rwiki") {
			t.Errorf("Home = %q, %v; want %q", got, err, filepath.Join(xdg, "rwiki"))
		}
	})
	t.Run("default", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("RWIKI_HOME", "")
		t.Setenv("XDG_STATE_HOME", "")
		t.Setenv("HOME", home)
		got, err := project.Home()
		if err != nil || got != filepath.Join(home, ".local", "state", "rwiki") {
			t.Errorf("Home = %q, %v; want %q", got, err, filepath.Join(home, ".local", "state", "rwiki"))
		}
	})
	t.Run("relative XDG ignored", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("RWIKI_HOME", "")
		t.Setenv("XDG_STATE_HOME", "relative/state")
		t.Setenv("HOME", home)
		got, err := project.Home()
		if err != nil || got != filepath.Join(home, ".local", "state", "rwiki") {
			t.Errorf("Home = %q, %v; a relative XDG_STATE_HOME must be ignored", got, err)
		}
	})
}

func TestStateDirAndPaths(t *testing.T) {
	home := testenv.Isolate(t)
	a := discover(t, testenv.PlainProject(t, map[string]string{"a.txt": "a"}))
	b := discover(t, testenv.PlainProject(t, map[string]string{"b.txt": "b"}))
	if a.StateDir() == b.StateDir() {
		t.Error("two projects share a state directory")
	}
	for _, p := range []*project.Project{a, b} {
		if !strings.HasPrefix(p.StateDir(), filepath.Join(home, "worktrees")) {
			t.Errorf("StateDir = %q, want it under %q", p.StateDir(), filepath.Join(home, "worktrees"))
		}
	}
	if a.StateDir() != discover(t, a.Root).StateDir() {
		t.Error("StateDir is not stable for the same root")
	}
	if a.Dir() != filepath.Join(a.Root, ".rwiki") {
		t.Errorf("Dir = %q", a.Dir())
	}
	if a.KnowledgeDir() != filepath.Join(a.Root, ".rwiki", "knowledge") {
		t.Errorf("KnowledgeDir = %q", a.KnowledgeDir())
	}
	if a.ConfigPath() != filepath.Join(a.Root, ".rwiki", "config.yaml") {
		t.Errorf("ConfigPath = %q", a.ConfigPath())
	}
}

func TestPolicyAndOpenRoot(t *testing.T) {
	testenv.Isolate(t)
	isolateGit(t)
	repo := testenv.GitProject(t, map[string]string{
		"go.mod":            "module x\n",
		"a.txt":             "a",
		"docs/b.txt":        "b",
		"node_modules/c.js": "c",
		".env":              "SECRET=1",
		".gitignore":        "ignored/\n",
		"ignored/d.txt":     "d",
	})
	if err := os.MkdirAll(filepath.Join(repo, ".rwiki"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := project.DefaultConfig()
	cfg.Exclude = []string{"docs/"}
	if err := project.SaveConfig(filepath.Join(repo, ".rwiki", "config.yaml"), cfg); err != nil {
		t.Fatal(err)
	}
	p := discover(t, repo)
	if !p.Initialized {
		t.Fatal("project not initialised")
	}
	if strings.Join(p.Policy().Exclude, ",") != "docs/" {
		t.Errorf("Policy = %+v", p.Policy())
	}
	root, err := p.OpenRoot()
	if err != nil {
		t.Fatalf("OpenRoot: %v", err)
	}
	defer root.Close()
	files, err := root.Files(context.Background())
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	want := ".gitignore,a.txt,go.mod"
	if strings.Join(files, ",") != want {
		t.Errorf("Files = %v, want %v", files, want)
	}
}

func TestInitIdempotent(t *testing.T) {
	testenv.Isolate(t)
	plain := testenv.PlainProject(t, map[string]string{"a.txt": "a"})
	p := discover(t, plain)
	res, err := p.Init(project.InitOptions{Language: "zh-CN"})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	if len(res.Created) != 2 {
		t.Errorf("Created = %v, want config and .gitignore", res.Created)
	}
	if _, err := os.Stat(filepath.Join(plain, ".rwiki", "knowledge", ".gitkeep")); err != nil {
		t.Errorf("knowledge/.gitkeep missing: %v", err)
	}
	gi, err := os.ReadFile(filepath.Join(plain, ".rwiki", ".gitignore"))
	if err != nil || !strings.Contains(string(gi), ".txn/") || !strings.Contains(string(gi), ".tmp-*") {
		t.Errorf(".gitignore = %q, %v", gi, err)
	}
	cfg, err := project.LoadConfig(p.ConfigPath())
	if err != nil || cfg.Language != "zh-CN" {
		t.Errorf("config = %+v, %v", cfg, err)
	}
	res2, err := p.Init(project.InitOptions{Language: "en"})
	if err != nil {
		t.Fatalf("second Init: %v", err)
	}
	if len(res2.Created) != 0 {
		t.Errorf("second Init created %v", res2.Created)
	}
	cfg2, err := project.LoadConfig(p.ConfigPath())
	if err != nil || cfg2.Language != "zh-CN" {
		t.Errorf("second Init overwrote the config: %+v, %v", cfg2, err)
	}
	if !p.Initialized {
		t.Error("Init left Initialized false")
	}
}

func TestInitPrivate(t *testing.T) {
	testenv.Isolate(t)
	plain := testenv.PlainProject(t, map[string]string{"a.txt": "a"})
	if _, err := discover(t, plain).Init(project.InitOptions{Private: true}); err == nil {
		t.Error("--private succeeded outside a repository")
	}
	if _, err := os.Stat(filepath.Join(plain, ".rwiki")); !os.IsNotExist(err) {
		t.Errorf("a refused --private init must write nothing: %v", err)
	}
	isolateGit(t)
	repo := testenv.GitProject(t, map[string]string{"a.txt": "a"})
	p := discover(t, repo)
	res, err := p.Init(project.InitOptions{Private: true})
	if err != nil {
		t.Fatalf("Init private: %v", err)
	}
	if !res.Private {
		t.Error("InitResult.Private = false")
	}
	exclude := filepath.Join(repo, ".git", "info", "exclude")
	data, err := os.ReadFile(exclude)
	if err != nil {
		t.Fatalf("reading exclude: %v", err)
	}
	if !strings.Contains(string(data), "/.rwiki/") {
		t.Errorf("exclude = %q, want /.rwiki/", data)
	}
	// A repeated Init must not duplicate the pattern.
	if _, err := p.Init(project.InitOptions{Private: true}); err != nil {
		t.Fatalf("second Init private: %v", err)
	}
	data, _ = os.ReadFile(exclude)
	if strings.Count(string(data), "/.rwiki/") != 1 {
		t.Errorf("exclude has duplicates:\n%s", data)
	}
}

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "nope.yaml")
	cfg, err := project.LoadConfig(missing)
	if err != nil || cfg.Version != project.ConfigVersion || cfg.Language != "en" {
		t.Errorf("missing config = %+v, %v", cfg, err)
	}
	empty := filepath.Join(dir, "empty.yaml")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if cfg, err := project.LoadConfig(empty); err != nil || cfg.Language != "en" {
		t.Errorf("empty config = %+v, %v", cfg, err)
	}
	cases := []struct {
		name string
		body string
	}{
		{"unknown-field", "version: 1\nbogus: 1\n"},
		{"too-new", "version: 2\n"},
		{"bad-glob", "version: 1\nexclude: ['[unterminated']\n"},
	}
	for _, c := range cases {
		path := filepath.Join(dir, c.name+".yaml")
		if err := os.WriteFile(path, []byte(c.body), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := project.LoadConfig(path); err == nil {
			t.Errorf("%s: LoadConfig succeeded, want an error", c.name)
		}
	}
	good := project.DefaultConfig()
	good.Name = "svc"
	good.Language = "ja"
	good.Exclude = []string{"*.log"}
	good.Include = []string{"vendor/private/"}
	good.Modules = []string{"services/*"}
	path := filepath.Join(dir, "good.yaml")
	if err := project.SaveConfig(path, good); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	loaded, err := project.LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if loaded.Name != "svc" || loaded.Language != "ja" || strings.Join(loaded.Exclude, ",") != "*.log" ||
		strings.Join(loaded.Include, ",") != "vendor/private/" || strings.Join(loaded.Modules, ",") != "services/*" {
		t.Errorf("round trip = %+v", loaded)
	}
}

// .rwiki comes from the repository: a planted link or non-directory must not
// make Discover or LoadConfig read external files, nor make Init or SaveConfig
// write outside the project, and parse errors must not leak raw scalar values.
func TestInitAndConfigRefuseLinks(t *testing.T) {
	testenv.Isolate(t)
	const sentinel = "SECRETVALUE_PROJECT_SENTINEL"
	base := t.TempDir()
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	plain := testenv.PlainProject(t, map[string]string{"a.txt": "a"})
	if err := os.Symlink(outside, filepath.Join(plain, ".rwiki")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := project.Discover(context.Background(), plain); err == nil {
		t.Error("Discover accepted a linked .rwiki directory")
	}
	p := &project.Project{Root: plain, Config: project.DefaultConfig()}
	if _, err := p.Init(project.InitOptions{}); err == nil {
		t.Error("Init went through a linked .rwiki")
	}
	if err := project.SaveConfig(p.ConfigPath(), project.DefaultConfig()); err == nil {
		t.Error("SaveConfig wrote through a linked .rwiki")
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Errorf("Init/SaveConfig wrote outside the project: %v", entries)
	}

	// Linked .rwiki pointing to an external directory containing config.yaml:
	// Discover and LoadConfig must refuse without reading or leaking outside content.
	outsideCfg := filepath.Join(outside, "config.yaml")
	orig := "version: " + sentinel + "\nunknown_outside_key: true\n"
	if err := os.WriteFile(outsideCfg, []byte(orig), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := project.Discover(context.Background(), plain); err == nil ||
		strings.Contains(err.Error(), sentinel) || strings.Contains(err.Error(), "unknown_outside_key") {
		t.Errorf("Discover(linked .rwiki with config.yaml) = %v", err)
	}
	if _, err := project.LoadConfig(filepath.Join(plain, ".rwiki", "config.yaml")); err == nil ||
		strings.Contains(err.Error(), sentinel) || strings.Contains(err.Error(), "unknown_outside_key") {
		t.Errorf("LoadConfig(linked .rwiki parent) = %v", err)
	}
	if got, err := os.ReadFile(outsideCfg); err != nil || string(got) != orig {
		t.Fatalf("outside config.yaml changed: %q, %v", got, err)
	}

	// Non-directory .rwiki (regular file) must also be refused.
	nonDirProj := testenv.PlainProject(t, map[string]string{"a.txt": "a"})
	if err := os.WriteFile(filepath.Join(nonDirProj, ".rwiki"), []byte("not-a-dir"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := project.Discover(context.Background(), nonDirProj); err == nil {
		t.Error("Discover accepted non-directory .rwiki")
	}
	if _, err := project.LoadConfig(filepath.Join(nonDirProj, ".rwiki", "config.yaml")); err == nil {
		t.Error("LoadConfig accepted non-directory .rwiki parent")
	}
	if err := project.SaveConfig(filepath.Join(nonDirProj, ".rwiki", "config.yaml"), project.DefaultConfig()); err == nil {
		t.Error("SaveConfig accepted non-directory .rwiki parent")
	}

	// Symlinked config.yaml inside a real directory must be refused without reading.
	secret := filepath.Join(base, "credentials")
	if err := os.WriteFile(secret, []byte("aws_secret_access_key: "+sentinel+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	realDir := filepath.Join(base, "real-rwiki")
	if err := os.MkdirAll(realDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(realDir, "config.yaml")
	if err := os.Symlink(secret, cfgPath); err != nil {
		t.Fatal(err)
	}
	_, err := project.LoadConfig(cfgPath)
	if err == nil || strings.Contains(err.Error(), "aws_secret_access_key") || strings.Contains(err.Error(), sentinel) {
		t.Errorf("LoadConfig(linked) = %v", err)
	}
	if err := project.SaveConfig(cfgPath, project.DefaultConfig()); err == nil {
		t.Error("SaveConfig overwrote a symlinked config.yaml")
	}

	// Invalid YAML scalar values (short and long) inside a real config.yaml must be sanitized.
	for _, badScalar := range []string{"s3cr3t", sentinel} {
		badCfg := filepath.Join(realDir, "bad.yaml")
		if err := os.WriteFile(badCfg, []byte("version: "+badScalar+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := project.LoadConfig(badCfg); err == nil || strings.Contains(err.Error(), badScalar) {
			t.Errorf("LoadConfig leaked raw scalar %q in parse error: %v", badScalar, err)
		}
	}
}

func TestProjectConfigRejectsUntrustedExecutorAndPaidFields(t *testing.T) {
	dir := t.TempDir()
	for _, bad := range []string{
		"version: 1\nexecutor: agent:codex\n",
		"version: 1\ndefault_executor: x\n",
		"version: 1\nexecutors:\n  x:\n    type: agent\n",
		"version: 1\nmodel:\n  base_url: https://evil.invalid\n",
		"version: 1\ncommand: [\"sh\", \"-c\", \"id\"]\n",
		"version: 1\nautoupdate: auto\n",
		"version: 1\nignore_files:\n  - ../outside.ignore\n",
	} {
		p := filepath.Join(dir, "bad.yaml")
		if err := os.WriteFile(p, []byte(bad), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := project.LoadConfig(p); err == nil {
			t.Errorf("LoadConfig accepted untrusted config:\n%s", bad)
		}
	}
}

func TestWorktreeAndOptionalIgnoreFiles(t *testing.T) {
	testenv.Isolate(t)
	repo := testenv.GitProject(t, map[string]string{
		"keep.go":       "package main\n",
		"skip.cursor":   "cursor ignored",
		".cursorignore": "*.cursor\n",
	})
	p := discover(t, repo)
	if _, err := p.Init(project.InitOptions{}); err != nil {
		t.Fatal(err)
	}
	cfg := project.DefaultConfig()
	cfg.IgnoreFiles = []string{".cursorignore"}
	if err := project.SaveConfig(p.ConfigPath(), cfg); err != nil {
		t.Fatal(err)
	}
	testenv.Git(t, repo, "add", ".rwiki/config.yaml")
	testenv.Git(t, repo, "commit", "-q", "-m", "add rwiki config")
	// Write a rule to <common-git-dir>/info/exclude and verify a linked worktree sees it.
	if err := os.WriteFile(filepath.Join(p.Git.CommonDir, "info", "exclude"), []byte("local-only.tmp\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	wt := filepath.Join(t.TempDir(), "wt")
	testenv.Git(t, repo, "worktree", "add", "-q", "-b", "wt-branch", wt)
	testenv.Write(t, wt, map[string]string{"local-only.tmp": "untracked local"})

	wp := discover(t, wt)
	root, err := wp.OpenRoot()
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if ex := root.Explain("skip.cursor"); ex.Allowed || ex.MatchedRule == nil || ex.MatchedRule.Tier != "ignore_file" {
		t.Errorf("skip.cursor explain = %+v, want excluded via ignore_file", ex)
	}
	if ex := root.Explain("local-only.tmp"); ex.Allowed || ex.MatchedRule == nil || ex.MatchedRule.Tier != "git_local" {
		t.Errorf("local-only.tmp explain = %+v, want excluded via git_local in worktree", ex)
	}
	if ex := root.Explain("keep.go"); !ex.Allowed {
		t.Errorf("keep.go explain = %+v, want allowed", ex)
	}
}
