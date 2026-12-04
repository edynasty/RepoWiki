package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/project"
	"github.com/edynasty/RepoWiki/internal/workspace"
)

// rootMember names the optional project at the workspace root.
const rootMember = "(workspace)"

func cmdWorkspace(ctx context.Context, env *Env, args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		return newFlags("workspace", 0, 0).helpErr()
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "init":
		return workspaceInit(ctx, env, rest)
	case "add", "remove":
		return workspaceEdit(ctx, env, sub, rest)
	case "status":
		return workspaceStatus(ctx, env, rest)
	case "search":
		return workspaceSearch(ctx, env, rest)
	}
	return usagef("workspace: want init, add, remove, status or search, got %q", sub)
}

func workspaceInit(ctx context.Context, env *Env, args []string) error {
	f := newFlags("workspace", 0, 0)
	depth := f.Int("depth", 2, "how many directory levels to search for git repositories")
	name := f.String("name", "", "workspace name (default: the directory name)")
	withKnowledge := f.Bool("knowledge", "also set up a project at the workspace root for knowledge that spans members")
	if _, err := f.Parse(args); err != nil {
		return err
	}
	root, err := filepath.Abs(env.Dir)
	if err != nil {
		return err
	}
	if r, err := filepath.EvalSymlinks(root); err == nil {
		root = r
	}
	exists, err := workspace.Exists(root)
	if err != nil {
		return err
	}
	if exists {
		return &engine.Error{Code: engine.CodeConflict, Msg: "this directory is already a workspace", Hint: "rwiki workspace add <dir> adds members"}
	}
	found, err := workspace.Scan(root, *depth)
	if err != nil {
		return err
	}
	w := &workspace.Workspace{Version: 1, Name: *name, Root: root}
	if _, err := w.Add(root, found...); err != nil {
		return err
	}
	if err := w.Save(); err != nil {
		return err
	}
	var knowledgeRoot string
	if *withKnowledge {
		if err := initWorkspaceProject(ctx, w); err != nil {
			return err
		}
		knowledgeRoot = root
	}
	out := map[string]any{"root": root, "file": workspace.FileName, "members": w.Members, "knowledgeProject": knowledgeRoot}
	output(env, out, func(wr io.Writer) {
		fmt.Fprintf(wr, "Created workspace %s with %d members:\n", filepath.Join(root, workspace.FileName), len(w.Members))
		for _, m := range w.Members {
			fmt.Fprintf(wr, "  %-20s %s\n", w.MemberName(m), m.Path)
		}
		if knowledgeRoot != "" {
			fmt.Fprintln(wr, "Workspace-level knowledge: a project at the workspace root with one module per member;")
			fmt.Fprintln(wr, "its entries may cite files of any member (rwiki plan / generate there).")
		}
		fmt.Fprintln(wr, "next: rwiki workspace status; initialise members with 'rwiki -C <member> init'")
	})
	return nil
}

// initWorkspaceProject sets up the root project: members are its modules,
// and top-level directories that are not members are excluded so planning
// and citations stay within the workspace's projects.
func initWorkspaceProject(ctx context.Context, w *workspace.Workspace) error {
	p, err := project.Discover(ctx, w.Root)
	if err != nil {
		return err
	}
	p.Root = w.Root
	if _, err := p.Init(project.InitOptions{}); err != nil {
		return err
	}
	cfg, err := project.LoadConfig(p.ConfigPath())
	if err != nil {
		return err
	}
	top := map[string]bool{}
	for _, m := range w.Members {
		cfg.Modules = appendUnique(cfg.Modules, "/"+m.Path+"/")
		top[strings.SplitN(m.Path, "/", 2)[0]] = true
	}
	entries, err := os.ReadDir(w.Root)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") && !top[e.Name()] {
			cfg.Exclude = appendUnique(cfg.Exclude, "/"+e.Name()+"/")
		}
	}
	return project.SaveConfig(p.ConfigPath(), cfg)
}

func appendUnique(list []string, s string) []string {
	for _, x := range list {
		if x == s {
			return list
		}
	}
	return append(list, s)
}

func workspaceEdit(ctx context.Context, env *Env, sub string, args []string) error {
	f := newFlags("workspace", 1, -1)
	pos, err := f.Parse(args)
	if err != nil {
		return err
	}
	w, err := findWorkspace(env)
	if err != nil {
		return err
	}
	var changed []workspace.Member
	if sub == "add" {
		changed, err = w.Add(env.Dir, pos...)
	} else {
		changed, err = w.Remove(pos...)
	}
	if err != nil {
		return &engine.Error{Code: engine.CodeInvalidInput, Msg: err.Error()}
	}
	if err := w.Save(); err != nil {
		return err
	}
	var removed []workspace.Member
	if sub == "remove" {
		removed = changed
	}
	if err := syncRootConfig(ctx, w, removed); err != nil {
		return err
	}
	output(env, map[string]any{"action": sub, "changed": changed, "members": w.Members}, func(wr io.Writer) {
		verb := map[string]string{"add": "added", "remove": "removed"}[sub]
		if len(changed) == 0 {
			fmt.Fprintln(wr, "nothing changed")
		}
		for _, m := range changed {
			fmt.Fprintf(wr, "%s %s (%s)\n", verb, w.MemberName(m), m.Path)
		}
	})
	return nil
}

// syncRootConfig keeps the optional root project's generated read policy in
// step with workspace membership. Without it, adding a member leaves the
// directory excluded at initialisation time (its files cannot be cited) and
// removing one leaves a stale module declaration. Only RepoWiki's generated
// declarations are edited: one module glob per member path and top-level
// excludes for directories that hold no member.
func syncRootConfig(ctx context.Context, w *workspace.Workspace, removed []workspace.Member) error {
	p, err := project.Discover(ctx, w.Root)
	if err != nil {
		return err
	}
	if !p.Initialized || !sameDir(p.Root, w.Root) {
		return nil // no root knowledge project to synchronise
	}
	cfg, err := project.LoadConfig(p.ConfigPath())
	if err != nil {
		return err
	}
	memberTop := func(top string) bool {
		for _, m := range w.Members {
			if strings.SplitN(m.Path, "/", 2)[0] == top {
				return true
			}
		}
		return false
	}
	// Every current member is a module and must be citable, including one
	// added after initialisation (the generated policy excluded its top-level
	// directory back then). A nested member widens its top-level directory to
	// the non-member subdirectories of that directory: membership is
	// directory-based, so there is no narrower glob.
	for _, m := range w.Members {
		cfg.Modules = appendUnique(cfg.Modules, "/"+m.Path+"/")
		top := strings.SplitN(m.Path, "/", 2)[0]
		cfg.Exclude = slices.DeleteFunc(cfg.Exclude, func(g string) bool { return g == "/"+top+"/" })
	}
	for _, m := range removed {
		cfg.Modules = slices.DeleteFunc(cfg.Modules, func(g string) bool { return g == "/"+m.Path+"/" })
		top := strings.SplitN(m.Path, "/", 2)[0]
		if !memberTop(top) {
			cfg.Exclude = appendUnique(cfg.Exclude, "/"+top+"/")
		}
	}
	return project.SaveConfig(p.ConfigPath(), cfg)
}

func findWorkspace(env *Env) (*workspace.Workspace, error) {
	w, err := workspace.Find(env.Dir)
	if errors.Is(err, workspace.ErrNoWorkspace) {
		return nil, &engine.Error{Code: engine.CodeNotFound, Msg: err.Error()}
	}
	return w, err
}

// memberEngine is an opened member (or the workspace root project).
type memberEngine struct {
	Name string
	Path string
	Dir  string
	Eng  *engine.Engine
	Err  error
}

// openMembers opens every member plus an initialised root project.
func openMembers(ctx context.Context, w *workspace.Workspace) []memberEngine {
	var out []memberEngine
	if p, err := project.Discover(ctx, w.Root); err == nil && p.Initialized && sameDir(p.Root, w.Root) {
		eng, err := engine.OpenProject(p)
		out = append(out, memberEngine{Name: rootMember, Path: ".", Dir: w.Root, Eng: eng, Err: err})
	}
	for _, m := range w.Members {
		me := memberEngine{Name: w.MemberName(m), Path: m.Path}
		me.Dir, me.Err = w.Resolve(m)
		if me.Err == nil {
			me.Eng, me.Err = engine.Open(ctx, me.Dir)
			if me.Err == nil && !sameDir(me.Eng.P.Root, me.Dir) {
				// The member directory is inside another project; report
				// it as uninitialised rather than showing that project.
				me.Eng.Close()
				me.Eng, me.Err = nil, project.ErrNotInitialized
			}
		}
		out = append(out, me)
	}
	return out
}

func closeMembers(ms []memberEngine) {
	for _, m := range ms {
		if m.Eng != nil {
			m.Eng.Close()
		}
	}
}

type memberStatus struct {
	Name        string              `json:"name"`
	Path        string              `json:"path"`
	Initialized bool                `json:"initialized"`
	Project     *engine.ProjectInfo `json:"project,omitempty"`
	Knowledge   *engine.Counts      `json:"knowledge,omitempty"`
	Stale       []string            `json:"stale,omitempty"`
	Dirty       int                 `json:"dirtyFiles,omitempty"`
	Error       string              `json:"error,omitempty"`
}

func workspaceStatus(ctx context.Context, env *Env, args []string) error {
	if _, err := newFlags("workspace", 0, 0).Parse(args); err != nil {
		return err
	}
	w, err := findWorkspace(env)
	if err != nil {
		return err
	}
	ms := openMembers(ctx, w)
	defer closeMembers(ms)
	var rows []memberStatus
	for _, m := range ms {
		row := memberStatus{Name: m.Name, Path: m.Path}
		switch {
		case errors.Is(m.Err, project.ErrNotInitialized):
		case m.Err != nil:
			row.Error = m.Err.Error()
		default:
			res, err := m.Eng.Status(ctx)
			if err != nil {
				row.Error = err.Error()
				break
			}
			row.Initialized = res.Project.Initialized
			row.Project = &res.Project
			if row.Initialized {
				row.Knowledge = &res.Knowledge
			}
			for _, s := range res.Stale {
				row.Stale = append(row.Stale, s.ID)
			}
			row.Dirty = res.Dirty
		}
		rows = append(rows, row)
	}
	output(env, map[string]any{"workspace": w.Root, "name": w.Name, "members": rows}, func(wr io.Writer) {
		name := w.Name
		if name == "" {
			name = filepath.Base(w.Root)
		}
		fmt.Fprintf(wr, "workspace %s  %s  (%d members)\n", name, w.Root, len(w.Members))
		for _, r := range rows {
			loc := ""
			if r.Project != nil && (r.Project.Branch != "" || r.Project.Head != "") {
				loc = r.Project.Branch
				if r.Project.Head != "" {
					loc += "@" + r.Project.Head
				}
			}
			state := "not initialised"
			switch {
			case r.Error != "":
				state = "error: " + r.Error
			case r.Knowledge != nil:
				k := r.Knowledge
				state = fmt.Sprintf("%d entries: %d fresh, %d stale, %d unknown", k.Total, k.Fresh, k.Stale, k.Unknown)
			}
			fmt.Fprintf(wr, "  %-18s %-28s %-22s %s\n", r.Name, r.Path, loc, state)
		}
	})
	return nil
}

type workspaceHit struct {
	Member string `json:"member"`
	Dir    string `json:"dir"`
	engine.SearchHit
}

func workspaceSearch(ctx context.Context, env *Env, args []string) error {
	f := newFlags("workspace", 1, -1)
	kinds := f.List("kind", "only these kinds")
	limit := f.Int("limit", 0, "maximum results (default 8)")
	budget := f.Int("budget", 0, "output budget in estimated tokens (default 2000, -1 unlimited)")
	members := f.List("member", "only these members")
	pos, err := f.Parse(args)
	if err != nil {
		return err
	}
	w, err := findWorkspace(env)
	if err != nil {
		return err
	}
	if *limit <= 0 {
		*limit = engine.DefaultSearchLimit
	}
	if *budget == 0 {
		*budget = engine.DefaultSearchBudget
	}
	var ks []knowledge.Kind
	for _, k := range *kinds {
		ks = append(ks, knowledge.Kind(k))
	}
	ms := openMembers(ctx, w)
	defer closeMembers(ms)
	query := strings.Join(pos, " ")
	var hits []workspaceHit
	var skipped []string
	total := 0
	for _, m := range ms {
		if len(*members) > 0 && !contains(*members, m.Name) {
			continue
		}
		if m.Err != nil || m.Eng == nil || !m.Eng.P.Initialized {
			skipped = append(skipped, m.Name)
			continue
		}
		res, err := m.Eng.Search(ctx, engine.SearchOptions{Query: query, Kinds: ks, Limit: *limit, Budget: -1})
		if err != nil {
			return err
		}
		total += res.Total
		for _, h := range res.Hits {
			hits = append(hits, workspaceHit{Member: m.Name, Dir: m.Dir, SearchHit: h})
		}
	}
	// BM25 scores of separate knowledge bases are only roughly comparable
	// (term statistics differ); good enough to order a short list.
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	kept, used := hits[:0], 40
	for _, h := range hits {
		cost := h.Cost() + 8 // member name and read command
		if len(kept) >= *limit || (*budget > 0 && used+cost > *budget && len(kept) > 0) {
			break
		}
		used += cost
		kept = append(kept, h)
	}
	hits = kept
	out := map[string]any{"query": query, "hits": hits, "total": total, "uninitialised": skipped}
	output(env, out, func(wr io.Writer) {
		if len(hits) == 0 {
			fmt.Fprintln(wr, "No matching knowledge in the workspace.")
		}
		for i, h := range hits {
			fmt.Fprintf(wr, "%d. %s:%s  %s  [%s, %s]\n", i+1, h.Member, h.ID, h.Title, h.Kind, h.Freshness)
			fmt.Fprintf(wr, "   %s\n", wrap(h.Summary, 100, "   "))
			fmt.Fprintf(wr, "   read: rwiki -C %s read %s\n", shellArg(h.Dir), h.ID)
		}
		if total > len(hits) {
			fmt.Fprintf(wr, "(%d matches in total; showing %d)\n", total, len(hits))
		}
		if len(skipped) > 0 {
			fmt.Fprintf(wr, "no knowledge yet in: %s\n", strings.Join(skipped, ", "))
		}
	})
	return nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func shellArg(s string) string {
	if strings.ContainsAny(s, " \t'\"$`\\") {
		return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
	}
	return s
}
