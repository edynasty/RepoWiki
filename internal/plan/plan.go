package plan

import (
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/edynasty/RepoWiki/internal/fsx"
	"github.com/edynasty/RepoWiki/internal/knowledge"
)

// Task actions.
const (
	ActionCreate  = "create"  // the planned entry does not exist
	ActionRefresh = "refresh" // a managed entry is stale
	ActionExtend  = "extend"  // files were added or removed in the entry's scope
)

// Task is one unit of knowledge work, executable by a model, an agent or a
// person. It carries everything needed to do it without the whole plan.
type Task struct {
	ID     string         `json:"id"`
	Kind   knowledge.Kind `json:"kind"`
	Action string         `json:"action"`
	Title  string         `json:"title"`
	Scope  []string       `json:"scope,omitempty"`
	// Read lists the files to read first, most important first.
	Read []string `json:"read,omitempty"`
	// Files is the number of files in scope (the agent may list them).
	Files int `json:"files,omitempty"`
	// Stale lists the sources that changed (refresh tasks).
	Stale []string `json:"stale,omitempty"`
	// Uses lists entries whose content this task should build on.
	Uses  []string `json:"uses,omitempty"`
	Brief string   `json:"brief"`
	// Phase orders tasks: lower phases first (modules before the
	// architecture that summarises them).
	Phase int `json:"phase"`
}

// Existing describes an entry already in the knowledge base.
type Existing struct {
	ID      string
	Kind    knowledge.Kind
	Scope   []string
	Managed bool
	Stale   []string
	Drifted bool
	// Cited lists the files the entry cites.
	Cited []string
}

// Inputs feed Build.
type Inputs struct {
	Files    []File
	Existing []Existing
	Modules  Options
	// IncludeCurated also plans refreshes for curated (unmanaged) entries;
	// they are never executed automatically, only reported.
	IncludeCurated bool
}

// Result is a plan.
type Result struct {
	Modules  []Module `json:"modules"`
	Tasks    []Task   `json:"tasks"`
	Coverage Coverage `json:"coverage"`
}

// Coverage measures how much code the module entries cover.
type Coverage struct {
	CodeFiles   int `json:"codeFiles"`
	CoveredCode int `json:"coveredFiles"`
	Percent     int `json:"percent"`
}

// Build plans the knowledge tasks for a project.
func Build(in Inputs) *Result {
	res := &Result{Modules: DiscoverModules(in.Files, in.Modules)}
	byID := map[string]*Existing{}
	for i := range in.Existing {
		byID[in.Existing[i].ID] = &in.Existing[i]
	}
	have := func(id string) bool { return byID[id] != nil }
	var existingScopes []string
	for _, e := range in.Existing {
		if isCoveringEntry(e) {
			existingScopes = append(existingScopes, e.Scope...)
		}
	}
	coveredByModuleEntry := func(m Module) bool {
		if len(existingScopes) == 0 {
			return false
		}
		codeInMod := 0
		for _, f := range in.Files {
			if !inModule(m, f.Path) || !IsCode(f.Path) || IsTest(f.Path) {
				continue
			}
			codeInMod++
			if !fsx.MatchAny(existingScopes, f.Path) {
				return false
			}
		}
		if codeInMod > 0 {
			return true
		}
		probe := m.Dir + "/x.go"
		if m.Dir == "" {
			probe = "x.go"
		}
		return fsx.MatchAny(existingScopes, probe)
	}
	var moduleIDs []string
	for _, m := range res.Modules {
		moduleIDs = append(moduleIDs, m.ID)
		if have(m.ID) || coveredByModuleEntry(m) {
			continue
		}
		res.Tasks = append(res.Tasks, Task{
			ID: m.ID, Kind: knowledge.KindModule, Action: ActionCreate, Title: m.Title,
			Scope: m.Scope, Files: m.Files, Read: rankFiles(in.Files, m, 12), Phase: 1,
			Brief: moduleBrief(m),
		})
	}
	if !have("architecture") {
		res.Tasks = append(res.Tasks, Task{
			ID: "architecture", Kind: knowledge.KindArchitecture, Action: ActionCreate, Title: "Architecture",
			Read: entryPoints(in.Files, 12), Uses: moduleIDs, Phase: 2,
			Brief: "Describe the system structure: components (link the module entries), their boundaries and dependency direction, the main runtime and data flows from the entry points, and cross-cutting concerns (configuration, errors, concurrency, persistence, security). Build on the module entries listed in uses (rwiki read <id>) instead of re-reading every file; open source files only to confirm flows. Cite entry points and the code that wires components together.",
		})
	}
	if !have("overview") {
		res.Tasks = append(res.Tasks, Task{
			ID: "overview", Kind: knowledge.KindOverview, Action: ActionCreate, Title: "Project overview",
			Read: overviewFiles(in.Files), Uses: append([]string{"architecture"}, moduleIDs...), Phase: 3,
			Brief: "Explain what the project is and does, for whom, its technology stack (from the manifests), the top-level layout (one line per main directory), and how to build, run and test it (exact commands from manifests, Makefiles or CI). Keep it to what a newcomer needs in the first ten minutes; link the architecture and module entries.",
		})
	}
	if tests := testFiles(in.Files); len(tests) > 0 && !have("testing") {
		res.Tasks = append(res.Tasks, Task{
			ID: "testing", Kind: knowledge.KindTesting, Action: ActionCreate, Title: "Testing",
			Read: append(ciFiles(in.Files), sample(tests, 6)...), Files: len(tests), Phase: 3,
			Brief: "Describe how the project is tested: test layout and naming, frameworks, fixtures and helpers, the exact commands for unit, integration and end-to-end tests, what CI runs, and how to verify a typical change. Cite the CI configuration and representative tests.",
		})
	}
	decisionIDs := map[string]bool{}
	for _, adr := range decisionRecords(in.Files) {
		id := decisionID(adr, decisionIDs)
		decisionIDs[id] = true
		if have(id) {
			continue
		}
		res.Tasks = append(res.Tasks, Task{
			ID: id, Kind: knowledge.KindDecision, Action: ActionCreate, Title: "Decision record " + path.Base(adr),
			Read: []string{adr}, Phase: 4,
			Brief: "Summarise this decision record with basis documented: context, the decision, consequences, and its status (accepted, superseded ...). Cite the record. Then check whether the code still follows it and say so, citing the code; never invent rationale the record does not state.",
		})
	}
	for _, e := range in.Existing {
		if !e.Managed && !in.IncludeCurated {
			continue
		}
		switch {
		case len(e.Stale) > 0:
			res.Tasks = append(res.Tasks, Task{
				ID: e.ID, Kind: e.Kind, Action: ActionRefresh, Scope: e.Scope, Stale: e.Stale, Phase: 0,
				Brief: "Some cited sources changed. Take the entry (rwiki read " + e.ID + " --editable) and the changes (rwiki sources " + e.ID + " --diff), correct only what is no longer true, update moved line ranges in the body citations, keep the id and still-valid content, and resubmit the whole entry.",
			})
		case e.Drifted:
			n, uncited := scopeFiles(in.Files, e)
			res.Tasks = append(res.Tasks, Task{
				ID: e.ID, Kind: e.Kind, Action: ActionExtend, Scope: e.Scope, Files: n, Read: uncited, Phase: 0,
				Brief: "Files were added to or removed from this entry's scope since it was written. The files to read are in scope but not cited by the entry (new files are among them): check what is new or gone and extend or trim the entry so it still covers its scope; resubmit the whole entry.",
			})
		}
	}
	sort.SliceStable(res.Tasks, func(i, j int) bool { return res.Tasks[i].Phase < res.Tasks[j].Phase })
	res.Coverage = coverage(in.Files, in.Existing)
	return res
}

// scopeFiles counts the files in an entry's scope and lists up to 12 that
// the entry does not cite.
func scopeFiles(files []File, e Existing) (int, []string) {
	cited := make(map[string]bool, len(e.Cited))
	for _, c := range e.Cited {
		cited[c] = true
	}
	n := 0
	var uncited []string
	for _, f := range files {
		if !fsx.MatchAny(e.Scope, f.Path) {
			continue
		}
		n++
		if !cited[f.Path] && len(uncited) < 12 {
			uncited = append(uncited, f.Path)
		}
	}
	return n, uncited
}

// decisionID names a decision record. Ids come from the file's base name; when
// two records share a base name in different directories, the nearest parent
// directory (then more of the path) disambiguates them, so no two planned tasks
// share an id and one record cannot overwrite the other's entry.
func decisionID(adr string, taken map[string]bool) string {
	base := slug(strings.TrimSuffix(path.Base(adr), path.Ext(adr)))
	id := "decisions/" + base
	if !taken[id] && base != "" {
		return id
	}
	var prefix []string
	dirs := strings.Split(path.Dir(adr), "/")
	for i := len(dirs) - 1; i >= 0; i-- {
		seg := slug(dirs[i])
		if seg == "" {
			continue
		}
		prefix = append([]string{seg}, prefix...)
		id = "decisions/" + strings.Join(append(prefix, base), "/")
		if !taken[id] {
			return id
		}
	}
	// Same base name and no directory left to distinguish it (for example
	// the same file listed twice): a numeric suffix keeps ids unique.
	for n := 2; ; n++ {
		cand := "decisions/" + base + "-" + strconv.Itoa(n)
		if !taken[cand] {
			return cand
		}
	}
}

func moduleBrief(m Module) string {
	b := "Document this module concisely: its responsibility in one paragraph, the key files and types or functions (cite cohesive 15-80 line ranges), how it interacts with neighbouring parts (link other modules in related instead of reading or citing their internals), important mechanisms and data structures, configuration, error handling, and pitfalls for someone changing it. Read the listed files in scope first; stay within scope unless one immediate caller/interface file is strictly needed, and keep total citations around 12-30 (hard limit 128)."
	if m.Shallow {
		b += " Only the files directly in " + m.Dir + " belong to this module; its subdirectories have their own entries."
	}
	return b
}

var entryNames = map[string]int{
	"main": 10, "index": 8, "app": 8, "server": 7, "cli": 7, "cmd": 6, "mod": 6, "lib": 6, "api": 6,
	"service": 5, "handler": 5, "handlers": 5, "router": 5, "routes": 5, "client": 5, "engine": 5, "core": 5,
	"types": 5, "model": 5, "models": 5, "config": 4, "store": 4, "schema": 4, "interface": 4, "interfaces": 4,
	"init": 4, "__init__": 4, "manager": 3, "controller": 3, "provider": 3, "registry": 3, "doc": 3,
}

// rankFiles picks the files to read first in a module: entry-like names,
// then the module README, then the largest files (where the logic usually
// is), skipping tests.
func rankFiles(files []File, m Module, n int) []string {
	type cand struct {
		p     string
		score float64
	}
	var cs []cand
	for _, f := range files {
		if !inModule(m, f.Path) || IsTest(f.Path) {
			continue
		}
		base := strings.ToLower(path.Base(f.Path))
		stem := strings.TrimSuffix(base, path.Ext(base))
		var s float64
		switch {
		case base == "readme.md":
			s = 9
		case IsManifest(f.Path):
			s = 7
		case IsCode(f.Path):
			s = float64(entryNames[stem]) + min(float64(f.Size)/4096, 6)
			// Shallow files near the module root explain it best.
			s -= float64(strings.Count(strings.TrimPrefix(f.Path, m.Dir), "/")) * 0.5
		default:
			continue
		}
		cs = append(cs, cand{f.Path, s})
	}
	sort.SliceStable(cs, func(i, j int) bool {
		if cs[i].score != cs[j].score {
			return cs[i].score > cs[j].score
		}
		return cs[i].p < cs[j].p
	})
	var out []string
	for i := 0; i < len(cs) && i < n; i++ {
		out = append(out, cs[i].p)
	}
	return out
}

func inModule(m Module, p string) bool {
	if m.Shallow {
		return path.Dir(p) == m.Dir || (m.Dir == "" && !strings.Contains(p, "/"))
	}
	return m.Dir == "" || strings.HasPrefix(p, m.Dir+"/")
}

func entryPoints(files []File, n int) []string {
	var out []string
	for _, f := range files {
		base := strings.ToLower(path.Base(f.Path))
		stem := strings.TrimSuffix(base, path.Ext(base))
		depth := strings.Count(f.Path, "/")
		if IsTest(f.Path) {
			continue
		}
		if IsManifest(f.Path) && depth <= 1 ||
			(IsCode(f.Path) && depth <= 3 && (stem == "main" || stem == "app" || stem == "server" || stem == "index" || stem == "__main__" || strings.HasPrefix(f.Path, "cmd/"))) ||
			isArchDoc(f.Path) {
			out = append(out, f.Path)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.Count(out[i], "/") < strings.Count(out[j], "/") })
	if len(out) > n {
		out = out[:n]
	}
	return out
}

func isArchDoc(p string) bool {
	l := strings.ToLower(p)
	return strings.HasSuffix(l, ".md") && (strings.Contains(l, "architecture") || strings.Contains(l, "design"))
}

func overviewFiles(files []File) []string {
	var out []string
	for _, f := range files {
		l := strings.ToLower(f.Path)
		if !strings.Contains(f.Path, "/") && (strings.HasPrefix(l, "readme") || IsManifest(f.Path) || l == "makefile" || l == "justfile" || l == "dockerfile" || strings.HasPrefix(l, "contributing")) {
			out = append(out, f.Path)
		}
	}
	return out
}

func testFiles(files []File) []string {
	var out []string
	for _, f := range files {
		if IsCode(f.Path) && IsTest(f.Path) {
			out = append(out, f.Path)
		}
	}
	return out
}

func ciFiles(files []File) []string {
	var out []string
	for _, f := range files {
		l := strings.ToLower(f.Path)
		if strings.HasPrefix(l, ".github/workflows/") || l == ".gitlab-ci.yml" || l == "makefile" || l == "justfile" ||
			l == "jenkinsfile" || strings.HasPrefix(l, ".circleci/") || l == "azure-pipelines.yml" || l == "tox.ini" || l == "noxfile.py" {
			out = append(out, f.Path)
		}
	}
	return sample(out, 4)
}

// sample keeps n items spread over the list (deterministic).
func sample(list []string, n int) []string {
	if len(list) <= n {
		return list
	}
	out := make([]string, 0, n)
	step := float64(len(list)) / float64(n)
	for i := 0; i < n; i++ {
		out = append(out, list[int(float64(i)*step)])
	}
	return out
}

// decisionRecords finds architecture decision records by common layouts.
func decisionRecords(files []File) []string {
	var out []string
	for _, f := range files {
		l := strings.ToLower(f.Path)
		if !strings.HasSuffix(l, ".md") {
			continue
		}
		dir := path.Dir(l)
		base := path.Base(l)
		if strings.HasSuffix(dir, "/adr") || dir == "adr" || strings.HasSuffix(dir, "/adrs") || strings.HasSuffix(dir, "/decisions") || dir == "decisions" ||
			strings.HasPrefix(base, "adr-") || strings.HasPrefix(base, "adr_") {
			if base == "readme.md" || base == "index.md" || strings.Contains(base, "template") {
				continue
			}
			out = append(out, f.Path)
		}
	}
	if len(out) > 30 {
		out = out[len(out)-30:]
	}
	return out
}

func isCoveringEntry(e Existing) bool {
	if len(e.Scope) == 0 {
		return false
	}
	if e.ID == "overview" || e.ID == "architecture" {
		return false
	}
	return true
}

func coverage(files []File, existing []Existing) Coverage {
	var c Coverage
	var scopes []string
	for _, e := range existing {
		if isCoveringEntry(e) {
			scopes = append(scopes, e.Scope...)
		}
	}
	for _, f := range files {
		if !IsCode(f.Path) || IsTest(f.Path) {
			continue
		}
		c.CodeFiles++
		if len(scopes) > 0 && fsx.MatchAny(scopes, f.Path) {
			c.CoveredCode++
		}
	}
	if c.CodeFiles > 0 {
		c.Percent = c.CoveredCode * 100 / c.CodeFiles
	}
	return c
}
