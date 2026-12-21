package plan

import (
	"reflect"
	"strings"
	"testing"

	"github.com/edynasty/RepoWiki/internal/knowledge"
)

func file(path string, size int64) File { return File{Path: path, Size: size} }

func moduleIDs(mods []Module) []string {
	var out []string
	for _, m := range mods {
		out = append(out, m.ID)
	}
	return out
}

func moduleDirs(mods []Module) []string {
	var out []string
	for _, m := range mods {
		out = append(out, m.Dir)
	}
	return out
}

// goLayout is a project with two substantial trees under internal/, a cmd
// tree and a test file that must not become a module.
func goLayout() []File {
	return []File{
		file("cmd/tool/main.go", 10000),
		file("go.mod", 50),
		file("README.md", 100),
		file("internal/alpha/a1.go", 10000),
		file("internal/alpha/a2.go", 10000),
		file("internal/alpha/a_test.go", 5000),
		file("internal/beta/b.go", 10000),
		file("internal/gamma/c.go", 10000),
	}
}

func TestDiscoverGoLayout(t *testing.T) {
	mods := DiscoverModules(goLayout(), Options{})
	if got := moduleDirs(mods); strings.Join(got, ",") != "cmd,internal/alpha,internal/beta,internal/gamma" {
		t.Fatalf("dirs = %v", got)
	}
	checks := []struct {
		dir   string
		id    string
		files int
		bytes int64
		scope string
	}{
		{"cmd", "modules/cmd", 1, 10000, "/cmd/"},
		{"internal/alpha", "modules/alpha", 2, 20000, "/internal/alpha/"},
		{"internal/beta", "modules/beta", 1, 10000, "/internal/beta/"},
		{"internal/gamma", "modules/gamma", 1, 10000, "/internal/gamma/"},
	}
	for i, c := range checks {
		m := mods[i]
		if m.Dir != c.dir || m.ID != c.id || m.Files != c.files || m.Bytes != c.bytes {
			t.Errorf("module %d = {dir:%q id:%q files:%d bytes:%d}, want %+v", i, m.Dir, m.ID, m.Files, m.Bytes, c)
		}
		if len(m.Scope) != 1 || m.Scope[0] != c.scope {
			t.Errorf("%s scope = %v, want [%s]", m.ID, m.Scope, c.scope)
		}
		if m.Shallow {
			t.Errorf("%s is shallow, want a subtree module", m.ID)
		}
		if m.Title != c.dir {
			t.Errorf("%s title = %q", m.ID, m.Title)
		}
	}
}

func TestDiscoverMonorepoLayouts(t *testing.T) {
	cases := []struct {
		name  string
		files []File
		dirs  []string
		ids   []string
	}{
		{
			name: "js-monorepo",
			files: []File{
				file("package.json", 50),
				file("packages/a/src/index.ts", 30000),
				file("packages/b/src/index.ts", 30000),
				file("packages/c/src/index.ts", 30000),
			},
			dirs: []string{"packages/a/src", "packages/b/src", "packages/c/src"},
			ids:  []string{"modules/a", "modules/b", "modules/c"},
		},
		{
			name: "python-src-layout",
			files: []File{
				file("pyproject.toml", 50),
				file("src/app/one.py", 30000),
				file("src/app/two.py", 30000),
			},
			dirs: []string{"src/app"},
			ids:  []string{"modules/app"},
		},
		{
			name: "java-maven",
			files: []File{
				file("pom.xml", 50),
				file("src/main/java/com/acme/a/A.java", 30000),
				file("src/main/java/com/acme/b/B.java", 30000),
			},
			dirs: []string{"src/main/java/com/acme/a", "src/main/java/com/acme/b"},
			ids:  []string{"modules/a", "modules/b"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mods := DiscoverModules(c.files, Options{})
			if got := moduleDirs(mods); strings.Join(got, ",") != strings.Join(c.dirs, ",") {
				t.Errorf("dirs = %v, want %v", got, c.dirs)
			}
			if got := moduleIDs(mods); strings.Join(got, ",") != strings.Join(c.ids, ",") {
				t.Errorf("ids = %v, want %v", got, c.ids)
			}
			for _, m := range mods {
				if len(m.Scope) != 1 || !strings.HasPrefix(m.Scope[0], "/") || !strings.HasSuffix(m.Scope[0], "/") {
					t.Errorf("%s scope = %v, want a directory scope", m.ID, m.Scope)
				}
			}
		})
	}
}

func TestDiscoverTinyProjectHasNoModules(t *testing.T) {
	cases := [][]File{
		nil,
		{file("main.go", 100)},
		{file("README.md", 100), file("a/x.go", 100)},
		{file("docs/guide.md", 100)},
	}
	for _, files := range cases {
		if mods := DiscoverModules(files, Options{}); len(mods) != 0 {
			t.Errorf("DiscoverModules(%v) = %v, want no modules", files, moduleDirs(mods))
		}
	}
}

func TestDiscoverIgnoresDocsExamplesAndTests(t *testing.T) {
	files := []File{
		file("docs/guide.md", 5000),
		file("docs/deep/code.go", 5000),
		file("examples/demo/main.go", 5000),
		file("testdata/fixture.go", 5000),
		file("internal/real/r.go", 30000),
		file("internal/real/r_test.go", 5000),
	}
	mods := DiscoverModules(files, Options{})
	if len(mods) != 1 || mods[0].Dir != "internal/real" {
		t.Fatalf("modules = %v, want internal/real", moduleDirs(mods))
	}
	if mods[0].Files != 1 {
		t.Errorf("files = %d, want 1 (the test file must not count)", mods[0].Files)
	}
}

func TestDiscoverExplicitModules(t *testing.T) {
	files := []File{
		file("packages/a/x.ts", 100),
		file("packages/b/y.ts", 100),
		file("standalone/z.ts", 100),
	}
	mods := DiscoverModules(files, Options{Explicit: []string{"packages/*"}})
	if got := moduleDirs(mods); strings.Join(got, ",") != "packages/a,packages/b" {
		t.Fatalf("dirs = %v", got)
	}
	if got := moduleIDs(mods); strings.Join(got, ",") != "modules/a,modules/b" {
		t.Errorf("ids = %v", got)
	}
	// A directory glob with a trailing slash works too.
	mods2 := DiscoverModules(files, Options{Explicit: []string{"packages/"}})
	if len(mods2) != 1 || mods2[0].Dir != "packages" {
		t.Errorf("trailing-slash explicit modules = %v", moduleDirs(mods2))
	}
}

func TestDiscoverMaxModules(t *testing.T) {
	files := []File{
		file("a/x.go", 30000),
		file("b/x.go", 30000),
		file("c/x.go", 30000),
	}
	// MaxModules also raises the target size, so use enough siblings that the
	// root still splits and the cap actually bites.
	files = []File{
		file("a/x.go", 30000), file("b/x.go", 30000), file("c/x.go", 30000),
		file("d/x.go", 30000), file("e/x.go", 30000), file("f/x.go", 30000), file("g/x.go", 30000),
	}
	mods := DiscoverModules(files, Options{MaxModules: 5})
	if len(mods) != 5 {
		t.Fatalf("modules = %v, want 5", moduleDirs(mods))
	}
	// Equal sizes, so the stable cap keeps the first five in directory order.
	if got := moduleDirs(mods); strings.Join(got, ",") != "a,b,c,d,e" {
		t.Errorf("dirs = %v, want a,b,c,d,e", got)
	}
}

func TestModuleIDsDisambiguateWrapperSuffixes(t *testing.T) {
	// app/ and lib/ are wrapper names; both contain a subtree called foo.
	// Their ids must still be distinct, or one publication would collide.
	files := []File{
		file("app/foo/a.go", 30000),
		file("lib/foo/b.go", 30000),
	}
	mods := DiscoverModules(files, Options{})
	if got := moduleDirs(mods); strings.Join(got, ",") != "app/foo,lib/foo" {
		t.Fatalf("dirs = %v", got)
	}
	if got := moduleIDs(mods); strings.Join(got, ",") != "modules/app-foo,modules/lib-foo" {
		t.Errorf("ids = %v, want distinct ids that include the wrapper", got)
	}
}

func TestDiscoverDeterministic(t *testing.T) {
	files := goLayout()
	first := DiscoverModules(files, Options{})
	reversed := make([]File, 0, len(files))
	for i := len(files) - 1; i >= 0; i-- {
		reversed = append(reversed, files[i])
	}
	second := DiscoverModules(reversed, Options{})
	if !reflect.DeepEqual(first, second) {
		t.Errorf("module discovery depended on file order:\n%+v\n%+v", first, second)
	}
}

func TestBuildTasksAreDeterministicAndComplete(t *testing.T) {
	files := append(goLayout(), file("docs/adr/0001-use-go.md", 100))
	in := Inputs{Files: files}
	res := Build(in)
	ret := Build(in)
	if !reflect.DeepEqual(res, ret) {
		t.Error("Build is not deterministic for identical input")
	}
	var got []string
	for _, task := range res.Tasks {
		got = append(got, task.ID+":"+task.Action)
	}
	want := []string{
		"modules/cmd:create", "modules/alpha:create", "modules/beta:create", "modules/gamma:create",
		"architecture:create", "overview:create", "testing:create", "decisions/0001-use-go:create",
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("tasks = %v, want %v", got, want)
	}
	phases := []int{1, 1, 1, 1, 2, 3, 3, 4}
	for i, p := range phases {
		if res.Tasks[i].Phase != p {
			t.Errorf("task %s phase = %d, want %d", res.Tasks[i].ID, res.Tasks[i].Phase, p)
		}
	}
	arch := res.Tasks[4]
	if arch.Kind != knowledge.KindArchitecture || len(arch.Uses) != 4 || arch.Uses[0] != "modules/cmd" {
		t.Errorf("architecture task = %+v", arch)
	}
	if !strings.Contains(strings.Join(arch.Read, ","), "cmd/tool/main.go") || !strings.Contains(strings.Join(arch.Read, ","), "go.mod") {
		t.Errorf("architecture Read = %v, want entry points", arch.Read)
	}
	overview := res.Tasks[5]
	if overview.Kind != knowledge.KindOverview || len(overview.Uses) != 5 || overview.Uses[0] != "architecture" {
		t.Errorf("overview task = %+v", overview)
	}
	if got := strings.Join(overview.Read, ","); got != "go.mod,README.md" {
		t.Errorf("overview Read = %q", got)
	}
	testingTask := res.Tasks[6]
	if testingTask.Kind != knowledge.KindTesting || testingTask.Files != 1 || len(testingTask.Read) != 1 {
		t.Errorf("testing task = %+v", testingTask)
	}
	decision := res.Tasks[7]
	if decision.Kind != knowledge.KindDecision || decision.Title != "Decision record 0001-use-go.md" || decision.Read[0] != "docs/adr/0001-use-go.md" {
		t.Errorf("decision task = %+v", decision)
	}
	for _, task := range res.Tasks {
		if task.Brief == "" {
			t.Errorf("task %s has no brief", task.ID)
		}
	}
	// Coverage counts existing module entries, not discovered modules.
	if res.Coverage.CodeFiles != 5 || res.Coverage.CoveredCode != 0 || res.Coverage.Percent != 0 {
		t.Errorf("coverage = %+v, want 5 code files, none covered", res.Coverage)
	}
}

func TestBuildSuppressesExistingWork(t *testing.T) {
	existing := []Existing{
		{ID: "architecture", Kind: knowledge.KindArchitecture, Managed: true},
		{ID: "overview", Kind: knowledge.KindOverview, Managed: true},
		{ID: "testing", Kind: knowledge.KindTesting, Managed: true},
		{ID: "modules/beta", Kind: knowledge.KindModule, Scope: []string{"/internal/beta/"}, Managed: true},
		// A differently named module entry already covers alpha.
		{ID: "custom/alpha", Kind: knowledge.KindModule, Scope: []string{"/internal/alpha/"}, Managed: true},
	}
	res := Build(Inputs{Files: goLayout(), Existing: existing})
	var got []string
	for _, task := range res.Tasks {
		if task.Action == ActionCreate {
			got = append(got, task.ID)
		}
	}
	if strings.Join(got, ",") != "modules/cmd,modules/gamma" {
		t.Errorf("create tasks = %v, want only uncovered modules", got)
	}
}

func TestBuildCoverage(t *testing.T) {
	files := []File{
		file("a.go", 100),
		file("b.go", 100),
		file("c_test.go", 100),
		file("README.md", 100),
		file("config.json", 100),
	}
	cases := []struct {
		name    string
		scopes  []string
		code    int
		covered int
		percent int
	}{
		{"nothing", nil, 2, 0, 0},
		{"one", []string{"/a.go"}, 2, 1, 50},
		{"all", []string{"*.go"}, 2, 2, 100},
		{"partial", []string{"/a.go", "/b.go", "/README.md"}, 2, 2, 100},
	}
	for _, c := range cases {
		var existing []Existing
		if c.scopes != nil {
			existing = []Existing{{ID: "modules/x", Kind: knowledge.KindModule, Scope: c.scopes, Managed: true}}
		}
		res := Build(Inputs{Files: files, Existing: existing})
		if res.Coverage.CodeFiles != c.code || res.Coverage.CoveredCode != c.covered || res.Coverage.Percent != c.percent {
			t.Errorf("%s: coverage = %+v, want %d/%d %d%%", c.name, res.Coverage, c.covered, c.code, c.percent)
		}
	}
}

func TestExtendTaskListsUncitedScopeFiles(t *testing.T) {
	files := []File{{Path: "b/new.go", Size: 10}, {Path: "b/old.go", Size: 10}, {Path: "c/other.go", Size: 10}}
	existing := []Existing{{ID: "modules/b", Kind: knowledge.KindModule, Managed: true, Scope: []string{"/b/"}, Cited: []string{"b/old.go"}, Drifted: true}}
	for _, task := range Build(Inputs{Files: files, Existing: existing}).Tasks {
		if task.ID != "modules/b" {
			continue
		}
		if task.Action != ActionExtend || task.Files != 2 || len(task.Read) != 1 || task.Read[0] != "b/new.go" {
			t.Errorf("extend task = %+v, want 2 files in scope and the uncited b/new.go to read", task)
		}
		return
	}
	t.Fatal("no extend task for a drifted entry")
}

func TestBuildRefreshExtendAndCurated(t *testing.T) {
	existing := []Existing{
		{ID: "architecture", Kind: knowledge.KindArchitecture, Managed: true, Stale: []string{"go.mod:1"}},
		{ID: "overview", Kind: knowledge.KindOverview, Managed: true},
		{ID: "testing", Kind: knowledge.KindTesting, Managed: true},
		{ID: "modules/a", Kind: knowledge.KindModule, Managed: true, Scope: []string{"/a/"}, Stale: []string{"a.go:1-2"}},
		{ID: "modules/b", Kind: knowledge.KindModule, Managed: true, Scope: []string{"/b/"}, Drifted: true},
		{ID: "curated/x", Kind: knowledge.KindLesson, Managed: false, Stale: []string{"x.go:1"}},
		{ID: "curated/y", Kind: knowledge.KindLesson, Managed: false, Drifted: true},
	}
	res := Build(Inputs{Files: nil, Existing: existing})
	kinds := map[string]string{}
	for _, task := range res.Tasks {
		kinds[task.ID] = task.Action
		if task.Phase != 0 {
			t.Errorf("%s phase = %d, want maintenance first", task.ID, task.Phase)
		}
	}
	want := map[string]string{"architecture": ActionRefresh, "modules/a": ActionRefresh, "modules/b": ActionExtend}
	if len(kinds) != len(want) {
		t.Errorf("maintenance tasks = %v, want %v", kinds, want)
	}
	for id, action := range want {
		if kinds[id] != action {
			t.Errorf("%s action = %q, want %q", id, kinds[id], action)
		}
	}
	for _, id := range []string{"curated/x", "curated/y"} {
		if _, ok := kinds[id]; ok {
			t.Errorf("curated entry %s was planned without IncludeCurated", id)
		}
	}
	refresh := res.Tasks[0]
	if refresh.Stale[0] != "go.mod:1" || refresh.ID != "architecture" {
		t.Errorf("refresh task = %+v", refresh)
	}

	res = Build(Inputs{Files: nil, Existing: existing, IncludeCurated: true})
	curated := map[string]string{}
	for _, task := range res.Tasks {
		if strings.HasPrefix(task.ID, "curated/") {
			curated[task.ID] = task.Action
		}
	}
	if curated["curated/x"] != ActionRefresh || curated["curated/y"] != ActionExtend {
		t.Errorf("curated tasks = %v", curated)
	}
}

func TestLayoutClassifiers(t *testing.T) {
	code := []string{"a.go", "A.TS", "b.py", "c.java", "d.rs", "e.sh", "f.sql", "g.tf", "h.vue", "noext", "i.md", "j.json"}
	for _, p := range code {
		want := p != "noext" && p != "i.md" && p != "j.json"
		if got := IsCode(p); got != want {
			t.Errorf("IsCode(%q) = %v, want %v", p, got, want)
		}
	}
	manifests := []string{"go.mod", "package.json", "Cargo.toml", "pom.xml", "build.gradle", "build.gradle.kts", "pyproject.toml", "x.csproj", "y.gemspec", "a.txt"}
	for _, p := range manifests {
		want := p != "a.txt"
		if got := IsManifest(p); got != want {
			t.Errorf("IsManifest(%q) = %v, want %v", p, got, want)
		}
	}
	tests := []string{"test/a.go", "tests/b.go", "__tests__/c.js", "src/spec/d.ts", "testdata/e.go", "x_test.go", "test_y.py", "a.test.ts", "FooTest.java", "z_tests.cs", "q_spec.rb", "contestant.go", "src/contest/main.go"}
	for _, p := range tests {
		want := p != "contestant.go" && p != "src/contest/main.go"
		if got := IsTest(p); got != want {
			t.Errorf("IsTest(%q) = %v, want %v", p, got, want)
		}
	}
}

func TestRankFiles(t *testing.T) {
	m := Module{Dir: "internal/alpha"}
	files := []File{
		file("internal/alpha/alpha.go", 4096),
		file("internal/alpha/zeta.go", 100),
		file("internal/alpha/alpha_test.go", 99999),
		file("internal/alpha/README.md", 100),
		file("internal/alpha/go.mod", 10),
		file("external/other.go", 5000),
	}
	got := rankFiles(files, m, 3)
	want := []string{"internal/alpha/README.md", "internal/alpha/go.mod", "internal/alpha/alpha.go"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("rankFiles = %v, want %v", got, want)
	}
	// Shallow modules only see their own directory's files.
	shallow := Module{Dir: "internal/alpha", Shallow: true}
	got = rankFiles(files, shallow, 10)
	for _, p := range got {
		if strings.Count(p, "/") != 2 {
			t.Errorf("shallow rank included a subdirectory file: %q", p)
		}
	}
	if files := rankFiles(nil, m, 5); len(files) != 0 {
		t.Errorf("rankFiles(empty) = %v", files)
	}
}

func TestEntryPoints(t *testing.T) {
	files := []File{
		file("go.mod", 10),
		file("README.md", 10),
		file("docs/architecture.md", 10),
		file("cmd/tool/main.go", 10),
		file("internal/svc/server.go", 10),
		file("a/b/c/d/main.go", 10),
		file("internal/svc/server_test.go", 10),
	}
	got := entryPoints(files, 12)
	joined := strings.Join(got, ",")
	for _, want := range []string{"go.mod", "docs/architecture.md", "cmd/tool/main.go", "internal/svc/server.go"} {
		if !strings.Contains(joined, want) {
			t.Errorf("entryPoints = %v, missing %q", got, want)
		}
	}
	if strings.Contains(joined, "a/b/c/d/main.go") || strings.Contains(joined, "server_test.go") {
		t.Errorf("entryPoints = %v includes a deep or test file", got)
	}
	if got := entryPoints(files, 2); len(got) != 2 {
		t.Errorf("entryPoints cap = %v", got)
	}
}

func TestOverviewFiles(t *testing.T) {
	files := []File{
		file("README.md", 1), file("README.zh.md", 1), file("go.mod", 1), file(".github/workflows/ci.yml", 1),
		file("Makefile", 1), file("Dockerfile", 1), file("contributing.md", 1), file("package.json", 1),
		file("docs/index.md", 1), file("internal/main.go", 1),
	}
	got := overviewFiles(files)
	want := []string{"README.md", "README.zh.md", "go.mod", "Makefile", "Dockerfile", "contributing.md", "package.json"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("overviewFiles = %v, want %v", got, want)
	}
}

func TestCiFilesAndSample(t *testing.T) {
	files := []File{
		file(".github/workflows/ci.yml", 1), file(".gitlab-ci.yml", 1), file("Makefile", 1), file("justfile", 1),
		file("Jenkinsfile", 1), file(".circleci/config.yml", 1), file("azure-pipelines.yml", 1), file("tox.ini", 1),
		file("noxfile.py", 1), file("random.txt", 1),
	}
	got := ciFiles(files)
	if len(got) != 4 {
		t.Errorf("ciFiles = %v, want at most 4", got)
	}
	allowed := map[string]bool{}
	for _, f := range files {
		allowed[f.Path] = true
	}
	for _, f := range got {
		if !allowed[f] {
			t.Errorf("ciFiles returned %q, not a CI file", f)
		}
	}
	if got := sample([]string{"a", "b", "c"}, 5); strings.Join(got, ",") != "a,b,c" {
		t.Errorf("sample(short) = %v", got)
	}
	ten := []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"}
	if got := sample(ten, 4); len(got) != 4 || strings.Join(got, ",") != "0,2,5,7" {
		t.Errorf("sample(10,4) = %v, want 0,2,5,7", got)
	}
}

func TestDecisionRecords(t *testing.T) {
	files := []File{
		file("docs/adr/0001-use-go.md", 1),
		file("docs/adr/README.md", 1),
		file("docs/adr/template.md", 1),
		file("adr/0002-db.md", 1),
		file("docs/decisions/0003-api.md", 1),
		file("adr-0004-cli.md", 1),
		file("docs/other.md", 1),
	}
	got := decisionRecords(files)
	joined := strings.Join(got, ",")
	for _, want := range []string{"docs/adr/0001-use-go.md", "adr/0002-db.md", "docs/decisions/0003-api.md", "adr-0004-cli.md"} {
		if !strings.Contains(joined, want) {
			t.Errorf("decisionRecords = %v, missing %q", got, want)
		}
	}
	for _, not := range []string{"README.md", "template.md", "docs/other.md"} {
		if strings.Contains(joined, not) {
			t.Errorf("decisionRecords = %v includes %q", got, not)
		}
	}
}

func TestSlug(t *testing.T) {
	cases := []struct{ in, want string }{
		{"alpha", "alpha"},
		{"Alpha Beta", "alpha-beta"},
		{"a_b", "a-b"},
		{"---", "module"},
		{"", "module"},
	}
	for _, c := range cases {
		if got := slug(c.in); got != c.want {
			t.Errorf("slug(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// Same-named decision records in different directories must not share a task
// id: generation would publish both to one entry and overwrite the first.
func TestBuildDecisionIDsAreUnique(t *testing.T) {
	files := []File{
		file("a/adr/0001-lang.md", 10),
		file("b/adr/0001-lang.md", 10),
		file("go.mod", 10),
	}
	res := Build(Inputs{Files: files})
	var ids, reads []string
	seen := map[string]bool{}
	for _, task := range res.Tasks {
		if task.Kind != knowledge.KindDecision {
			continue
		}
		if seen[task.ID] {
			t.Errorf("duplicate decision task id %q", task.ID)
		}
		seen[task.ID] = true
		ids = append(ids, task.ID)
		reads = append(reads, task.Read...)
	}
	if len(ids) != 2 {
		t.Fatalf("decision task ids = %v, want two", ids)
	}
	if ids[0] != "decisions/0001-lang" || ids[1] != "decisions/adr/0001-lang" {
		t.Errorf("decision task ids = %v", ids)
	}
	if reads[0] == reads[1] {
		t.Errorf("both tasks read %q", reads[0])
	}
}

func TestBuildNonModuleAndSubdirScopeCoversModule(t *testing.T) {
	// Progressive catalog entries often use kinds like architecture/workflow/interface
	// on child chapters and tighter scopes like /cmd/tool/ that cover every real code file in cmd/.
	existing := []Existing{
		{ID: "overview", Kind: knowledge.KindOverview, Scope: []string{"/internal/beta/"}, Managed: true},
		{ID: "architecture", Kind: knowledge.KindArchitecture, Scope: []string{"/internal/gamma/"}, Managed: true},
		{ID: "testing", Kind: knowledge.KindTesting, Managed: true},
		{ID: "daemon-core/cli-lifecycle", Kind: knowledge.KindArchitecture, Scope: []string{"/cmd/tool/"}, Managed: true},
		{ID: "core/alpha-api", Kind: knowledge.KindInterface, Scope: []string{"/internal/alpha/"}, Managed: true},
	}
	res := Build(Inputs{Files: goLayout(), Existing: existing})
	var createIDs []string
	for _, task := range res.Tasks {
		if task.Action == ActionCreate {
			createIDs = append(createIDs, task.ID)
		}
	}
	if strings.Join(createIDs, ",") != "modules/beta,modules/gamma" {
		t.Fatalf("create tasks = %v, want only modules/beta,modules/gamma (cmd and alpha are already covered)", createIDs)
	}
	if res.Coverage.CoveredCode != 3 {
		t.Fatalf("coverage = %+v, want 3 covered code files (cmd/tool/main.go + 2 alpha files)", res.Coverage)
	}
}
