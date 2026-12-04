package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/edynasty/RepoWiki/skills"
)

// helpTopics map "rwiki help <topic>" to skill references.
var helpTopics = map[string]string{
	"entry":       "entry-format",
	"retrieval":   "retrieval",
	"evidence":    "evidence",
	"maintenance": "maintenance",
	"generation":  "generation",
}

// commandDetails extends a command's one-line summary in its help.
var commandDetails = map[string]string{
	"search": `
Ranks entries by BM25 over ids, titles, tags, summaries, headings, cited paths
and bodies. With --path, only entries that cite the file (or something under
the directory) or whose scope covers it are returned; with --path and no
query they are ordered by how directly they concern the path.`,
	"read": `
<id>#<section> reads one section (and its subsections). When the content
exceeds the budget, whole sections are returned in order and the output names
the next section to read.

--editable prints the whole entry file to change and submit again: header
and body, without the hashes and the body citations submit records itself.`,
	"sources": `
States: ok (unchanged), in_place (file changed elsewhere, cited lines
unchanged), moved (cited lines unchanged at another position), changed,
missing, excluded (now off limits), unhashed (no recorded version), external
(url or note).

--diff shows each changed file's diff once, since the commit the entry was
written at; later citations of the same file point to it. Text over the
budget is left out and named; --budget -1 shows all.`,
	"submit": `
Input is an entry file (Markdown with a YAML header) or JSON: one entry
object, an array, or {"entries": [...]}. All entries are validated and
stamped first; nothing is published unless every entry is accepted.
See: rwiki help entry`,
	"verify": `
Errors: unparsable files, invalid headers, citations that do not resolve,
sources that are excluded or out of range, credentials. Stale entries are
reported but only fail with --strict.`,
	"plan": `
Lists the knowledge tasks: planned entries that do not exist yet (overview,
architecture, testing, one per discovered module, one per decision record)
and existing managed entries that are stale or whose scope gained or lost
files. Each task carries a brief and the files to read first, for an agent
or for 'rwiki generate'.

--json prints {"modules": [...], "tasks": [...], "coverage": {...}}; each
task has id, kind, action (create, refresh, extend), title, scope, read,
files, stale, uses, brief and phase (do lower phases first).`,
	"hooks": `
Hooks only record the change (a few milliseconds) and never call a model,
except in auto mode, which the user enables per repository and which starts
'rwiki update' detached and bounded by its budget. Existing hooks are
preserved: RepoWiki adds a marked block and removes only that block.`,
	"workspace": `
  workspace init [--depth N] [--knowledge] [--name NAME]
      make this directory a workspace; git repositories found below it
      become members (.rwiki/workspace.yaml)
  workspace add <dir>... | remove <name>...
  workspace status                      knowledge health of every member
  workspace search <query> [--member M] [--kind K] [--limit N]

Members keep their own knowledge. --knowledge also sets up a project at the
workspace root (one module per member) for knowledge that spans members; its
entries may cite files of any member.`,
	"skills": `
Installs one Agent Skill (SKILL.md plus references) where agents load
skills from: ~/.agents/skills/rwiki (Codex, OpenCode, OMP, Cursor, Gemini CLI),
~/.claude/skills/rwiki (Claude Code) and ~/.gemini/config/skills/rwiki
(Antigravity). --agent auto installs the shared directory and the agents
detected on this machine. RepoWiki records what it wrote (.rwiki-skill.json)
and never replaces or removes a skill directory it did not install or that was
edited, unless --force.`,
	"explain-path": `
Evaluates one or more repository-relative paths through the Universal Ignore
Policy Engine (security hard limits, Git global/local excludes, .gitignore,
optional ignore_files, .ignore, .rgignore, .repowikiignore, .rwikiignore, and
.rwiki/config.yaml exclude/include) and prints whether the path is allowed,
the matched rule, source file/line, and whether Git tracking or a hard limit
applied.`,
	"config": `
Shows or initialises the per-user configuration (executor profiles, global and
per-executor budgets, and available agent CLIs). Project configuration
(.rwiki/config.yaml) can never choose an executor, model URL or paid update
mode.

  rwiki config [show]   print resolved default_executor, named executors, budgets and agent CLIs
  rwiki config path     print the user configuration file path ($RWIKI_CONFIG / $RWIKI_HOME)
  rwiki config init     write a commented example user configuration`,
	"runs": `
Strictly read-only inspection of recorded generate/update runs under the user
state directory (never starts a model, agent CLI, or spends quota).

  rwiki runs list [--limit N]            list recent runs with status, cache hit rate and duration
  rwiki runs show [latest|<run-id>]      show detailed usage, cache telemetry, cost basis and worker stats
  rwiki runs watch [latest|<run-id>]     tail an active run's live dashboard (--output auto|plain|jsonl)`,
	"logs": `
Strictly read-only query over redacted structured runtime events (events.jsonl)
recorded for a run. Raw prompts, source code, tool outputs and API keys are
never stored in default logs.

  rwiki logs [--run latest|<id>] [--task ID] [--worker W] [--type PREFIX] [--follow] [--limit N]`,
}

func cmdHelp(ctx context.Context, env *Env, args []string) error {
	if len(args) == 0 {
		printUsage(env.Stdout)
		fmt.Fprintln(env.Stdout, "\nTopics: "+strings.Join(topicNames(), ", "))
		return nil
	}
	if args[0] == "-h" || args[0] == "--help" {
		// `help --help` asks for the help command's usage, not an unknown topic.
		return cmdHelp(ctx, env, nil)
	}
	name := args[0]
	if ref, ok := helpTopics[name]; ok {
		data, _ := skills.Reference(ref)
		_, err := env.Stdout.Write(data)
		return err
	}
	for _, c := range commands {
		if c.name == name {
			return c.run(ctx, env, []string{"--help"})
		}
	}
	return usagef("help: unknown command or topic %q (topics: %s)", name, strings.Join(topicNames(), ", "))
}

func topicNames() []string {
	return []string{"entry", "retrieval", "evidence", "maintenance", "generation"}
}
