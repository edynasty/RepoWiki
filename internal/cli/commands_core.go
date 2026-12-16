package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/evidence"
	"github.com/edynasty/RepoWiki/internal/knowledge"
	"github.com/edynasty/RepoWiki/internal/project"
)

func cmdInit(ctx context.Context, env *Env, args []string) error {
	f := newFlags("init", 0, 0)
	lang := f.String("language", "", "natural language of generated knowledge (BCP 47, default en)")
	private := f.Bool("private", "keep .rwiki out of version control (adds it to .git/info/exclude)")
	if _, err := f.Parse(args); err != nil {
		return err
	}
	p, err := project.Discover(ctx, env.Dir)
	if err != nil {
		return err
	}
	if !p.Initialized && p.Git != nil && p.Root != env.Dir {
		// Initialise at the git top unless the user is inside a project.
		p.Root = p.Git.Top
	}
	res, err := p.Init(project.InitOptions{Language: *lang, Private: *private})
	if err != nil {
		return err
	}
	out := map[string]any{"root": p.Root, "created": res.Created, "private": res.Private, "knowledgeDir": p.KnowledgeDir()}
	output(env, out, func(w io.Writer) {
		if len(res.Created) == 0 {
			fmt.Fprintf(w, "RepoWiki is already initialised in %s\n", p.Root)
		} else {
			fmt.Fprintf(w, "Initialised RepoWiki in %s\n", p.Root)
			for _, c := range res.Created {
				fmt.Fprintf(w, "  created %s\n", c)
			}
		}
		if res.Private {
			fmt.Fprintln(w, "  .rwiki/ is excluded from git via .git/info/exclude")
		} else {
			fmt.Fprintln(w, "  commit .rwiki/ to share knowledge with your team and other agents")
		}
		fmt.Fprintln(w, "Next: rwiki generate   (or have your coding agent run: rwiki plan)")
	})
	return nil
}

func cmdStatus(ctx context.Context, env *Env, args []string) error {
	f := newFlags("status", 0, 0)
	if _, err := f.Parse(args); err != nil {
		return err
	}
	eng, err := openEngine(ctx, env)
	if err != nil {
		return err
	}
	defer eng.Close()
	res, err := eng.Status(ctx)
	if err != nil {
		return err
	}
	addStatusExtras(ctx, eng, res)
	output(env, res, func(w io.Writer) {
		printProjectLine(w, res.Project, res.Knowledge)
		if !res.Project.Initialized {
			fmt.Fprintln(w, "RepoWiki is not initialised here.")
		}
		if res.Plan != nil && (res.Plan.Missing > 0 || res.Plan.Drifted > 0) {
			fmt.Fprintf(w, "plan: %d planned entries missing, %d entries drifted (files added/removed in scope); details: rwiki plan\n", res.Plan.Missing, res.Plan.Drifted)
		}
		if res.Dirty > 0 {
			fmt.Fprintf(w, "work tree: %s outside .rwiki/", plural(res.Dirty, "uncommitted file change"))
			if len(res.Uncommitted) > 0 {
				fmt.Fprintf(w, "; entries they make stale: %s", strings.Join(res.Uncommitted, ", "))
			}
			fmt.Fprintln(w)
		}
		if len(res.Stale) > 0 {
			fmt.Fprintln(w, "stale:")
			for _, s := range res.Stale {
				tag := ""
				if !s.Managed {
					tag = " (curated)"
				}
				fmt.Fprintf(w, "  %s%s  changed: %s\n", s.ID, tag, strings.Join(s.StaleSources, ", "))
			}
		}
		if len(res.Unknown) > 0 {
			fmt.Fprintf(w, "unknown freshness: %s\n", strings.Join(res.Unknown, ", "))
		}
		for _, i := range res.Invalid {
			fmt.Fprintf(w, "invalid: %s: %s\n", i.ID, i.Message)
		}
		if h, ok := res.Hooks.(interface{ Line() string }); ok {
			fmt.Fprintln(w, h.Line())
		}
		if res.Pending > 0 {
			fmt.Fprintf(w, "recorded changes since the last update: %d\n", res.Pending)
		}
		for _, n := range res.Next {
			fmt.Fprintf(w, "next: %s\n", n)
		}
	})
	return nil
}

func printProjectLine(w io.Writer, p engine.ProjectInfo, c engine.Counts) {
	loc := ""
	if p.Branch != "" || p.Head != "" {
		loc = fmt.Sprintf(" (%s", p.Branch)
		if p.Head != "" {
			if p.Branch != "" {
				loc += " @ "
			}
			loc += p.Head
		}
		loc += ")"
	}
	fmt.Fprintf(w, "%s%s  %s\n", p.Name, loc, p.Root)
	if p.Initialized {
		fmt.Fprintf(w, "knowledge: %d entries: %d fresh, %d stale, %d unknown", c.Total, c.Fresh, c.Stale, c.Unknown)
		if c.Invalid > 0 {
			fmt.Fprintf(w, ", %d invalid", c.Invalid)
		}
		if p.Language != "" {
			fmt.Fprintf(w, "; written in %s (search in that language)", p.Language)
		}
		fmt.Fprintln(w)
	}
}

func cmdOverview(ctx context.Context, env *Env, args []string) error {
	f := newFlags("overview", 0, 0)
	budget := f.Int("budget", 0, "output budget in estimated tokens (default 1500, -1 unlimited)")
	if _, err := f.Parse(args); err != nil {
		return err
	}
	eng, err := openEngine(ctx, env)
	if err != nil {
		return err
	}
	defer eng.Close()
	res, err := eng.Overview(ctx, *budget)
	if err != nil {
		return err
	}
	output(env, res, func(w io.Writer) {
		printProjectLine(w, res.Project, res.Knowledge)
		if res.Knowledge.Total == 0 {
			fmt.Fprintln(w, "\nNo knowledge yet. Create it with 'rwiki generate', or let your agent follow 'rwiki plan'.")
			return
		}
		for _, r := range res.Intro {
			fmt.Fprintf(w, "\n%s  %s  [%s]\n", r.ID, r.Title, r.Freshness)
			fmt.Fprintf(w, "  %s\n", wrap(r.Summary, 100, "  "))
		}
		for _, g := range res.Catalog {
			fmt.Fprintf(w, "\n%s:\n", g.Kind)
			width := 0
			for _, e := range g.Entries {
				width = max(width, len(e.ID))
			}
			for _, e := range g.Entries {
				fmt.Fprintf(w, "  %-*s  %s%s\n", width, e.ID, e.Title, freshTag(e.Freshness))
			}
		}
		if res.Omitted > 0 {
			fmt.Fprintf(w, "\n(%d more entries; use 'rwiki search' or raise --budget)\n", res.Omitted)
		}
		fmt.Fprintln(w, "\nnext: rwiki search \"<topic or task>\" | rwiki read <id>")
	})
	return nil
}

func freshTag(s evidence.State) string {
	if s == evidence.Fresh {
		return ""
	}
	return "  [" + string(s) + "]"
}

func cmdSearch(ctx context.Context, env *Env, args []string) error {
	f := newFlags("search", 0, -1)
	kinds := f.List("kind", "only these kinds (repeatable or comma-separated)")
	path := f.String("path", "", "only entries citing or covering this file or directory")
	limit := f.Int("limit", 0, "maximum results (default 8)")
	budget := f.Int("budget", 0, "output budget in estimated tokens (default 2000, -1 unlimited)")
	pos, err := f.Parse(args)
	if err != nil {
		return err
	}
	query := strings.TrimSpace(strings.Join(pos, " "))
	if query == "" && *path == "" {
		return usagef("search: give a query, --path, or both")
	}
	eng, err := openEngine(ctx, env)
	if err != nil {
		return err
	}
	defer eng.Close()
	var ks []knowledge.Kind
	for _, k := range *kinds {
		ks = append(ks, knowledge.Kind(k))
	}
	res, err := eng.Search(ctx, engine.SearchOptions{Query: query, Kinds: ks, Path: *path, Limit: *limit, Budget: *budget})
	if err != nil {
		return err
	}
	output(env, res, func(w io.Writer) {
		if len(res.Hits) == 0 {
			fmt.Fprintln(w, "No matching knowledge. Read the source directly; consider recording what you learn with 'rwiki submit'.")
			return
		}
		for i, h := range res.Hits {
			fmt.Fprintf(w, "%d. %s  %s  [%s, %s]\n", i+1, h.ID, h.Title, h.Kind, h.Freshness)
			fmt.Fprintf(w, "   %s\n", wrap(h.Summary, 100, "   "))
			for _, s := range h.Sections {
				fmt.Fprintf(w, "   #%s  L%d: %s\n", s.Anchor, s.Line, s.Snippet)
			}
			if len(h.StaleSources) > 0 {
				fmt.Fprintf(w, "   changed since written: %s\n", strings.Join(h.StaleSources, ", "))
			}
		}
		if res.Truncated {
			fmt.Fprintf(w, "(%d matches in total; showing %d)\n", res.Total, len(res.Hits))
		}
		fmt.Fprintln(w, "next: rwiki read <id>[#section]")
	})
	return nil
}

func cmdRead(ctx context.Context, env *Env, args []string) error {
	f := newFlags("read", 1, 1)
	section := f.String("section", "", "read one section (heading anchor)")
	toc := f.Bool("toc", "list sections only")
	budget := f.Int("budget", 0, "content budget in estimated tokens (default 4000, -1 unlimited)")
	noDrift := f.Bool("no-drift", "skip full-repo scope drift scan for faster interactive reads")
	editable := f.Bool("editable", "print the whole entry file (header and body) to edit and submit again")
	pos, err := f.Parse(args)
	if err != nil {
		return err
	}
	id, anchor := engine.SplitRef(pos[0])
	if *section != "" {
		anchor = *section
	}
	if *editable && (anchor != "" || *toc || *budget != 0) {
		return usagef("read: --editable prints the whole entry; it does not combine with a section, --toc or --budget")
	}
	eng, err := openEngine(ctx, env)
	if err != nil {
		return err
	}
	defer eng.Close()
	if *editable {
		res, err := eng.Editable(ctx, id)
		if err != nil {
			return err
		}
		output(env, res, func(w io.Writer) { fmt.Fprint(w, res.Entry) })
		return nil
	}
	b := *budget
	if *toc {
		b = 1
	}
	res, err := eng.Read(ctx, id, engine.ReadOptions{Section: anchor, Budget: b, NoDrift: *noDrift})
	if err != nil {
		return err
	}
	if *toc {
		res.Content, res.Truncated, res.Next = "", false, ""
	}
	output(env, res, func(w io.Writer) {
		state := string(res.Freshness)
		if res.Drift != nil {
			state += ", scope drifted"
		}
		fmt.Fprintf(w, "[%s · %s · basis %s · %s]\n", res.ID, res.Kind, res.Basis, state)
		if len(res.StaleSources) > 0 {
			fmt.Fprintf(w, "WARNING: written against older versions of: %s. Verify against the source (rwiki sources %s --diff).\n", strings.Join(res.StaleSources, ", "), res.ID)
		}
		if res.Drift != nil {
			fmt.Fprintf(w, "NOTE: files in this entry's scope changed (%d -> %d files); its cited sources are unchanged but it may not cover new code (rwiki plan lists the uncited files).\n", res.Drift.FilesBefore, res.Drift.FilesNow)
		}
		if *toc {
			fmt.Fprintf(w, "%s\n\n%s\n", res.Title, res.Summary)
			for _, s := range res.Sections {
				fmt.Fprintf(w, "%s#%s  %s (~%d tokens)\n", strings.Repeat("  ", max(s.Level-1, 0)), s.Anchor, s.Heading, s.Tokens)
			}
			return
		}
		if res.Section == "" {
			fmt.Fprintf(w, "%s\n\n", res.Summary)
		}
		fmt.Fprintln(w, res.Content)
		if res.Truncated && res.Next != "" {
			fmt.Fprintf(w, "\n[continues: rwiki read %s#%s]\n", res.ID, res.Next)
		}
		if len(res.Related) > 0 {
			fmt.Fprintf(w, "\nrelated: %s\n", strings.Join(res.Related, ", "))
		}
	})
	return nil
}

func cmdSources(ctx context.Context, env *Env, args []string) error {
	f := newFlags("sources", 1, 1)
	show := f.Bool("show", "include the cited lines at their current location")
	diff := f.Bool("diff", "include the diff of changed sources since the entry was written (git)")
	budget := f.Int("budget", 0, "budget for --show/--diff text in estimated tokens (default 3000, -1 unlimited)")
	pos, err := f.Parse(args)
	if err != nil {
		return err
	}
	id, _ := engine.SplitRef(pos[0])
	eng, err := openEngine(ctx, env)
	if err != nil {
		return err
	}
	defer eng.Close()
	res, err := eng.Sources(ctx, id, engine.SourcesOptions{Show: *show, Diff: *diff, Budget: *budget})
	if err != nil {
		return err
	}
	output(env, res, func(w io.Writer) {
		fmt.Fprintf(w, "%s  [%s, basis %s]", res.ID, res.Freshness, res.Basis)
		if res.Origin != nil {
			fmt.Fprintf(w, "  written by %s", res.Origin.By)
			if res.Origin.Commit != "" {
				fmt.Fprintf(w, " at %.12s", res.Origin.Commit)
			}
		}
		fmt.Fprintln(w)
		diffShown := map[string]string{} // path -> ref whose diff is printed
		for _, s := range res.Sources {
			where := ""
			if s.State == evidence.SourceMoved {
				where = " now at " + s.Path + ":" + s.Current.String()
			}
			fmt.Fprintf(w, "  %-9s %s%s\n", s.State, s.Ref, where)
			if s.Excerpt != "" {
				fmt.Fprint(w, indent(s.Excerpt, "      "))
			}
			switch {
			case s.Diff != "":
				fmt.Fprint(w, indent(s.Diff, "      "))
				diffShown[s.Path] = s.Ref
			case diffShown[s.Path] != "" && (s.State == evidence.SourceChanged || s.State == evidence.SourceMissing):
				fmt.Fprintf(w, "      (diff shown above, under %s)\n", diffShown[s.Path])
			}
		}
		if res.Truncated {
			fmt.Fprintf(w, "(excerpts or diffs left out for %s: over the budget; rerun with --budget -1)\n", strings.Join(res.Omitted, ", "))
		}
	})
	return nil
}

func cmdSubmit(ctx context.Context, env *Env, args []string) error {
	f := newFlags("submit", 1, -1)
	by := f.String("by", "", "author: human, agent:<name> (default agent)")
	curated := f.Bool("curated", "mark new entries as curated: flagged when stale, never rewritten automatically")
	force := f.Bool("force", "replace curated entries")
	confirmed := f.Bool("confirmed", "accept basis: confirmed (only when a maintainer explicitly confirmed the content)")
	dry := f.Bool("dry-run", "validate and show the result without publishing")
	run := f.String("run", "", "generation run id to record")
	pos, err := f.Parse(args)
	if err != nil {
		return err
	}
	var entries []*knowledge.Entry
	for _, p := range pos {
		var data []byte
		if p == "-" {
			data, err = io.ReadAll(io.LimitReader(env.Stdin, 4<<20))
		} else {
			// Relative submission files resolve against -C, like git -C and
			// like the other file arguments (export --to).
			path := p
			if !filepath.IsAbs(path) {
				path = filepath.Join(env.Dir, path)
			}
			data, err = os.ReadFile(path)
		}
		if err != nil {
			return err
		}
		es, err := engine.ParseSubmission(data)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		entries = append(entries, es...)
	}
	eng, err := openEngine(ctx, env)
	if err != nil {
		return err
	}
	defer eng.Close()
	res, serr := eng.Submit(ctx, entries, engine.SubmitOptions{By: *by, Curated: *curated, Force: *force, AllowConfirmed: *confirmed, DryRun: *dry, Run: *run})
	if res != nil {
		output(env, res, func(w io.Writer) {
			for _, it := range res.Items {
				fmt.Fprintf(w, "%-9s %s", it.Action, it.ID)
				if it.Action != "rejected" {
					fmt.Fprintf(w, "  (%s, %s)", plural(it.Sources, "source"), it.Freshness)
				}
				fmt.Fprintln(w)
				for _, is := range it.Issues {
					fmt.Fprintf(w, "  %s\n", is)
				}
			}
			switch {
			case res.Published:
				fmt.Fprintf(w, "published: publication %s\n", res.Publication)
			case *dry && serr == nil:
				fmt.Fprintln(w, "dry run: nothing published; the lines above are what submit would do")
			}
		})
	}
	if serr != nil && res != nil && env.JSON {
		// The JSON result already lists the issues; signal failure by exit code.
		return exitError{ExitFailure}
	}
	return serr
}

func cmdDelete(ctx context.Context, env *Env, args []string) error {
	f := newFlags("delete", 1, -1)
	force := f.Bool("force", "delete curated entries too")
	pos, err := f.Parse(args)
	if err != nil {
		return err
	}
	eng, err := openEngine(ctx, env)
	if err != nil {
		return err
	}
	defer eng.Close()
	pub, err := eng.Delete(ctx, pos, *force)
	if err != nil {
		return err
	}
	output(env, map[string]any{"deleted": pos, "publication": pub}, func(w io.Writer) {
		fmt.Fprintf(w, "deleted %s\n", strings.Join(pos, ", "))
	})
	return nil
}

func cmdVerify(ctx context.Context, env *Env, args []string) error {
	f := newFlags("verify", 0, -1)
	strict := f.Bool("strict", "also fail (exit 5) when any entry is stale")
	pos, err := f.Parse(args)
	if err != nil {
		return err
	}
	eng, err := openEngine(ctx, env)
	if err != nil {
		return err
	}
	defer eng.Close()
	res, err := eng.Verify(ctx, pos)
	if err != nil {
		return err
	}
	output(env, res, func(w io.Writer) {
		for _, i := range res.Issues {
			fmt.Fprintf(w, "%s: %s\n", i.ID, i.Issue)
		}
		for _, s := range res.Stale {
			fmt.Fprintf(w, "%s: stale (changed: %s)\n", s.ID, strings.Join(s.StaleSources, ", "))
		}
		fmt.Fprintf(w, "checked %d entries: %d errors, %d warnings, %d stale, %d unknown\n", res.Checked, res.Errors, res.Warnings, len(res.Stale), len(res.Unknown))
	})
	switch {
	case res.Errors > 0:
		return exitError{ExitFailure}
	case *strict && len(res.Stale) > 0:
		return exitError{ExitStale}
	}
	return nil
}

func cmdVersion(ctx context.Context, env *Env, args []string) error {
	// Parsing flags makes `version --help` print usage and keeps a stray
	// argument a usage error instead of silently ignoring it.
	if _, err := newFlags("version", 0, 0).Parse(args); err != nil {
		return err
	}
	output(env, map[string]string{"version": Version}, func(w io.Writer) { fmt.Fprintln(w, "rwiki", Version) })
	return nil
}

func wrap(s string, width int, prefix string) string {
	words := strings.Fields(s)
	var b strings.Builder
	line := 0
	for i, w := range words {
		if i > 0 {
			if line+1+len(w) > width {
				b.WriteString("\n" + prefix)
				line = 0
			} else {
				b.WriteByte(' ')
				line++
			}
		}
		b.WriteString(w)
		line += len(w)
	}
	return b.String()
}

func indent(s, prefix string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i, l := range lines {
		lines[i] = prefix + l
	}
	return strings.Join(lines, "\n") + "\n"
}
