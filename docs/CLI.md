# RepoWiki CLI contract

This document is the command-line contract: invocation, flags, human and
machine output, exit codes, project discovery, entry ids, budgets and the
commands that deliberately do not exist. It matches `internal/cli` (the
command table in `internal/cli/cli.go`), `internal/engine` (results and
error codes, `internal/engine/engine.go`) and the help text in
`internal/cli/help.go`.

## Invocation

```
rwiki [--json] [-C DIR] <command> [arguments]
```

Global flags are read only before the command name:

| Flag | Meaning |
|---|---|
| `--json` | machine-readable output (also accepted anywhere after the command, as `--json` only: `--json=false` is not supported) |
| `-C DIR`, `-C=DIR`, `--dir=DIR` | run as if started in `DIR` (discovery follows from there; relative file arguments such as `submit <file>` and `export --to` resolve against `DIR`, like `git -C`) |
| `-h`, `--help` | same as `rwiki help` |
| `--version` | same as `rwiki version` |

An unknown command or flag before the command is a usage error (exit 2) and
goes through the same formatter as command errors, so `rwiki --json nope`
prints the JSON error object on stdout. Two cases deliberately stay text:
with no command at all the command list is printed and the exit is 0, and
`help` without a topic prints that same text, `--json` or not.

Every command's flags may appear anywhere among its positional arguments
(`internal/cli/cli.go`):

- `--name value` and `--name=value` are equivalent;
- boolean flags accept `--flag` or `--flag=false`;
- list flags (`--kind`, `--only`, `--member`) split on commas and may be
  repeated;
- `--` ends flag parsing, so the rest are positional;
- `-` alone is positional (used by `submit` to read one entry from stdin);
- an unknown flag, a missing value, too few or too many positionals is a
  usage error (exit 2);
- `-h`/`--help` prints the command's usage to stdout and exits 0.

## Output conventions

Human output is the default and is written to stdout. `--json` replaces the
human rendering with one JSON document per invocation, two-space indented,
HTML escaping off, optional keys omitted when empty (`writeJSON`,
`internal/cli/cli.go`). The JSON shapes below are the ones the binary
actually emits; field sets are stable, and new optional fields may be added.
A command that renders its result and then fails (`skills install` with a
conflict, `verify --strict` with stale entries) prints only its result
document, which carries the failure, and exits non-zero.

`generate` and `update` write progress lines to stderr in human mode; their
result (and `--json`) goes to stdout.

Errors in JSON mode print one object on stdout, while the human message and
hint also go to stderr:

```json
{
  "error": {
    "code": "not_found",
    "hint": "did you mean modules/store?",
    "message": "no knowledge entry \"modules/stor\""
  }
}
```

The `hint` is `""` when there is none. Codes come from `engine.Error` or
`CodeOf` (`internal/engine/engine.go`); usage errors use `usage`.

## Exit codes

Defined as `Exit*` constants in `internal/cli/cli.go`:

| Code | Meaning | Typical trigger |
|---|---|---|
| 0 | success | also `--help`, `version` |
| 1 | failure | invalid input or entry, validation failure, conflict, `verify` found errors, rejected submission |
| 2 | usage | unknown command or flag, missing or extra argument |
| 3 | not initialised | project has no `.rwiki/config.yaml` |
| 4 | not found | unknown entry id or section |
| 5 | stale | `verify --strict` found stale entries |
| 6 | busy | another `generate`/`update` holds the run lock |
| 7 | executor | no executor, executor failure, timeout, budget exhausted |

Mapping (`report`, `internal/cli/cli.go`): `not_initialized`→3,
`not_found`→4, `busy`→6, `no_executor`/`executor_failed`/`budget_exhausted`→7;
`usage`→2; every other engine code (`invalid_entry`, `invalid_input`,
`validation_failed`, `conflict`, `internal`)→1. Commands can override the code
(see each command).

## Stable error codes

| Code | Meaning |
|---|---|
| `not_initialized` | `.rwiki/config.yaml` missing; hint `run: rwiki init` |
| `not_found` | no such entry or section (workspace commands report absent members as `invalid_input`) |
| `invalid_entry` | the entry file does not parse |
| `invalid_input` | bad argument value (unknown kind, no git for hooks, ...) |
| `validation_failed` | a submission was rejected; nothing was published |
| `conflict` | a curated entry was replaced/deleted without `--force`, a skill directory RepoWiki does not own, a workspace already exists, `config init` on an existing file, export into a non-empty directory |
| `busy` | store publication lock or run lock held; retry |
| `no_executor` | no `--executor` and none configured |
| `budget_exhausted` | a run stopped because a request/token budget was reached |
| `executor_failed` | the model endpoint or coding agent failed or changed the work tree |
| `internal` | anything else, including plain `fmt.Errorf` errors and `store.ErrUnsafe` (a knowledge directory or entry path that is a symlink, which the store refuses to read or write) |

Validation issues inside a rejected entry carry their own codes (part of the
entry contract, `internal/knowledge/validate.go`): `schema_unsupported`,
`id_invalid`, `id_path_mismatch`, `kind_invalid`, `title_invalid`,
`summary_invalid`, `body_invalid`, `body_too_large`, `basis_invalid`,
`decision_needs_record`, `source_required`, `source_invalid`, `source_missing`,
`source_excluded`, `source_lines_out_of_range`, `citation_unresolved`,
`scope_invalid`, `scope_matches_nothing`, `related_invalid`, `tags_invalid`,
`merge_conflict_markers`, `secret_detected`, `parse_failed`, `id_duplicate`,
`source_unhashed`, and `source_changed` (a cited file changed between the
author's read and the submission).

## Project discovery

Discovery is `project.Discover` (`internal/project/project.go`):

1. If `DIR` is a file, start at its parent directory.
2. Find the enclosing git work tree (`git rev-parse --show-toplevel`).
3. Walk up from `DIR` to the work-tree top. The nearest ancestor containing
   `.rwiki/config.yaml` is the project root (a monorepo can hold several
   projects).
4. With no such directory, the work-tree top is the root; outside git, `DIR`
   itself is the root.
5. A root outside the enclosing work tree drops the git association.

`init` creates the project at the work-tree top when you are not already
inside an initialised project (`internal/cli/commands_core.go`), so a
nested project must be created by writing `.rwiki/config.yaml` itself
(or by a tool that does). Verified: with `nested/.rwiki/config.yaml`,
`rwiki status` from `nested/` reports `nested` as root; without it the
repository top is the root.

Non-git directories are supported: knowledge, freshness, search, read,
sources, plan, submit, verify, generate/update and export work; hook
installation returns `invalid_input` with a hint; `--private` (git exclude)
fails. Freshness needs no git because it hashes file contents.

## Entry ids and references

An id is a slash-separated path of lowercase segments matching
`^[a-z0-9]+(?:[-_.][a-z0-9]+)*(?:/[a-z0-9]+(?:[-_.][a-z0-9]+)*)*$`, at most
120 characters (`internal/knowledge/entry.go`). The file is
`<knowledge-dir>/<id>.md`, so ids nest directories. Examples:
`overview`, `architecture`, `modules/store`, `decisions/adopt-grpc`.
`<id>#<anchor>` selects a section; the anchor is a GitHub-style slug of the
heading (`internal/knowledge/body.go`).

## Budgets and limits

Output budgets are estimated tokens (`--budget`), not exact model tokens and
not hard maxima; see `docs/PROGRESSIVE_LOADING.md` for the estimator. `0`
means the command default, a negative value means unlimited:

| Command | Default budget | What the budget bounds |
|---|---|---|
| `overview` | 1500 | the catalog only: `overview` and `architecture` summaries are always included, and entries that do not fit are counted in `omitted` |
| `search` | 2000 | the hit list: `--limit` defaults to 8; the first hit is always returned |
| `read` | 4000 | the body, cut between whole sections (or, for a single oversized first section, at a line) |
| `sources` | 3000 | `--show`/`--diff` text only: states are always listed, dropped text sets `truncated` |

`truncated` in a result means the budget changed the output: results were
omitted by `--limit`/`--budget`, or the one hit that is always returned had
its sections dropped because it alone exceeded the budget. A result with
nothing omitted and nothing cut has no `truncated` key. `overview` reports
omissions as `omitted` instead, because its catalog is the budgeted part.

A budget too small for even one section still returns it: `read` cuts the
first section at a line and appends
`[… truncated; raise --budget to read more]`; `search` keeps the hit without
its sections and sets `truncated`. `read --toc` sets the content budget to 1
and clears `content`/`truncated`/`next` in the result, returning only the
section list.

Generation budgets (`--max-requests`, `--max-tokens`) are separate: built-in
defaults are 300 requests and 3,000,000 tokens per run. Precedence per field
is CLI flag > executor profile `budget` > global user-config `budget` >
built-in default; `0` inherits from the next level and `-1` means unlimited
(`userconfig.ResolveBudget`, `internal/userconfig/userconfig.go`). Each HTTP
attempt (retries included) or external agent invocation counts as one request.

Token metering honesty depends on the executor (`internal/llm/meter.go`):

- **Direct API (`type: api` / `model`)**: before every HTTP attempt, RepoWiki
  reserves the estimated prompt (`len(body)/4 + 1`) plus the maximum completion
  (`max_output_tokens`, default 8192). A request whose reservation would exceed
  the remaining budget is not sent. Complete usage (including explicit zero)
  is recorded as reported. Missing or partial usage is charged at least the
  full reservation (`tokenMetering: "estimated"`). If the remaining budget
  cannot be bounded, further requests are blocked and `tokenBudgetEnforced`
  is false. This is local accounting, not a provider billing guarantee.
- **External Agent CLI with structured JSONL usage (`codex`, `omp`)**: RepoWiki
  cannot pre-gate internal model turns inside the external process, so
  `tokenBudgetEnforced` is always `false`. Usage parsed from JSONL stdout is
  recorded post-hoc (`tokenMetering: "observed"`, `observed: true`) and checked
  between tasks; `max_requests` bounds invocations.
- **External Agent CLI without structured usage (`claude`, `opencode`, `agy`,
  `cursor`, plain custom commands)**: token counts are unavailable
  (`tokenMetering: "unmeasured"`, `unmetered: true`, `tokenBudgetEnforced:
  false`); only `--max-requests` and `--max-tasks` bound the run.

## Commands

### `init [--language TAG] [--private]`

Creates `.rwiki/config.yaml`, `.rwiki/knowledge/` (with `.gitkeep`) and
`.rwiki/.gitignore` (ignoring `.txn/` and `.tmp-*`). Existing files are
kept, so repeated runs are idempotent. `--language` is a BCP 47 tag written
into the project configuration (default `en`). `--private` adds `.rwiki/`
to `.git/info/exclude` and requires git; without git it fails before writing
anything.

```json
{"root": "/path/repo", "created": [".rwiki/config.yaml", ".rwiki/.gitignore"],
 "private": false, "knowledgeDir": "/path/repo/.rwiki/knowledge"}
```

### `status`

Reports project identity, freshness counts, stale entries with their changed
sources, unknown entries, invalid entries, uncommitted changes that made
entries stale, the plan summary, hook/journal state, pending recorded events
and suggested next steps. Never fails for missing knowledge.

```json
{"project": {"name": "repo", "root": "/path/repo", "language": "en",
             "initialized": true, "branch": "main", "head": "a53e72c94d72"},
 "knowledge": {"total": 7, "fresh": 1, "stale": 0, "unknown": 6, "invalid": 0},
 "plan": {"missing": 2, "stale": 0, "drifted": 0},
 "hooks": {"mode": "lazy", "complete": true, "coversProject": true,
           "dir": "/path/repo/.git/hooks", "lastEvent": {"seq": 1, "...": "..."}},
 "unknown": ["widgets/w1"], "next": ["rwiki update"]}
```

Optional keys: `stale` (entries with `staleSources`, `drift`), `uncommitted`,
`dirtyFiles`, `invalid`, `pendingEvents`, `next`. `hooks` is the summary from
`internal/hooks` (mode, complete, coversProject, dir, lastEvent, lastUpdate,
lastAuto).

### `overview`

L1 view: project line, freshness counts, summaries of `overview` and
`architecture` entries, a catalog grouped by kind (ids and titles only), and
the number of entries left out by the budget.

```json
{"project": {"...": "..."}, "knowledge": {"...": "..."},
 "intro": [{"id": "overview", "kind": "overview", "title": "Project overview",
            "summary": "...", "basis": "source", "freshness": "fresh"}],
 "catalog": [{"kind": "module",
              "entries": [{"id": "modules/store", "kind": "module",
                           "title": "Store", "basis": "source",
                           "freshness": "stale"}]}],
 "omitted": 3}
```

`intro` is absent when no overview/architecture entry exists. Entries are
listed only while the budget lasts, in kind order; entries of a kind that
was cut are fully omitted.

### `search <query...> [--kind K] [--path P] [--limit N] [--budget N]`

Positional words are joined with spaces into one query; with no query,
`--path` alone is required. `--kind` filters to one or more kinds.
`--path` keeps only entries that cite the file or something under the
directory, or whose `scope` covers it; with no query they are ordered by how
directly they concern the path (cite=3, scope=2, cites below=1).

```json
{"query": "widget", "hits": [
   {"id": "widgets/w1", "kind": "module", "title": "Widget 1",
    "summary": "Widget subsystem number 1 handles widget jobs.",
    "basis": "inferred", "freshness": "unknown", "score": 0.912,
    "sections": [{"anchor": "widget-1", "heading": "Widget 1", "line": 1,
                  "snippet": "Widget 1"}]}],
 "total": 3, "truncated": true}
```

`total` counts matches before `--limit`/budget; stale hits carry
`staleSources`. Human output numbers the hits and prints
`#anchor L<line>: <snippet>` for up to two sections.

### `read <id[#section]> [--section A] [--toc] [--budget N] [--editable]`

Reads the whole body or one section (with its subsections). `--toc` lists
sections with estimated token counts instead. When the content exceeds the
budget, whole sections are returned in order; `next` names the first omitted
section and the human rendering prints
`[continues: rwiki read <id>#<anchor>]`. Reading an unknown entry is exit
4 with `did you mean ...?` hints from edit distance; an unknown section is
exit 4 with a `--toc` hint.

```json
{"id": "widgets/w1", "kind": "module", "title": "Widget 1", "summary": "...",
 "basis": "inferred", "freshness": "unknown", "managed": true,
 "tags": ["widget"], "scope": ["cmd/app/"],
 "origin": {"by": "agent", "commit": "a53e72c9...", "at": "2026-12-01T11:17:54Z"},
 "sections": [{"anchor": "widget-1", "heading": "Widget 1", "level": 1, "tokens": 7}],
 "content": "", "section": "", "truncated": true, "next": "widget-1"}
```

Optional keys: `related`, `staleSources`, `drift` (`filesBefore`, `filesNow`),
`section`, `truncated`, `next`. `content` is empty for `--toc`.

`--editable` prints the whole entry file instead, ready to change and submit
again: the header and body as an author writes them, without what `submit`
computes (source `hash`/`anchor`, `scope_state`, `origin`) and without header
sources that only repeat a body citation, because `submit` folds body
citations in again. Editing a citation in the body therefore edits the
evidence; a citation removed from the body does not survive as a stale header
source. It does not combine with a section, `--toc` or `--budget` (exit 2).
JSON: `{"id", "freshness", "managed", "entry"}`.

### `sources <id> [--show] [--diff] [--budget N]`

L4 evidence: each source with its state (`ok`, `in_place`, `moved`, `changed`,
`missing`, `excluded`, `unhashed`, `external`), the current line range for
`moved`, the cited text for `--show`, and the git diff since the entry's
origin commit for `--diff` (only for `changed`/`missing`, 12 KB cap). A file's
diff is attached once, to its first changed source that fits the budget. The
diff starts at the origin commit, so a file that was uncommitted when the
entry was written shows as a new file.

```json
{"id": "modules/store", "freshness": "fresh", "basis": "source",
 "origin": {"by": "agent", "commit": "01070983..."},
 "sources": [{"ref": "internal/store/store.go:3-4",
              "path": "internal/store/store.go", "state": "moved",
              "lines": "3-4", "current": "5-6"}]}
```

`--show` adds `excerpt` (numbered lines; a whole-file source shows the first
40). The budget applies to the evidence text only; text that does not fit is
left out, sets `truncated` and lists the source in `omitted` (the human
output names them and suggests `--budget -1`). `drift` is included when the
scope's file set changed.

### `plan [--all]`

Deterministic task list: missing planned entries (`create`) and stale managed
entries (`refresh`), plus drifted ones (`extend`). Phases order modules
before architecture before overview; refresh/extend tasks are phase 0.
`--all` also plans `refresh` for curated entries, which are never executed
automatically.

```json
{"modules": [{"id": "modules/store", "dir": "internal/store", "scope": ["internal/store/"], "files": 3,
              "title": "Store", "phase": 1}],
 "tasks": [{"id": "modules/store", "kind": "module", "action": "refresh",
            "scope": ["internal/store/"], "stale": ["internal/store/store.go:3-4"],
            "brief": "Some cited sources changed. ...", "phase": 0}],
 "coverage": {"codeFiles": 2, "coveredFiles": 0, "percent": 0}}
```

Task fields: `id`, `kind`, `action`, `title`, `scope`, `read`, `files`,
`stale`, `uses`, `brief`, `phase`.

### `submit <file|->... [--by WHO] [--curated] [--force] [--confirmed] [--dry-run] [--run ID]`

Each positional is an entry file or `-` for stdin (limited to 4 MB). A
relative file resolves against `-C` when it is given. Input may be Markdown
(one entry), or JSON: one entry object, an array, or `{"entries": [...]}`
(`engine.ParseSubmission`, `internal/engine/submit.go`). The JSON input
must be exactly one complete value: whitespace and key order are free, but
unknown fields, a `null` element and any trailing text after the value are
rejected (exit 1, `invalid_input`) instead of being silently dropped. All
entries are validated and stamped first; nothing is published unless every
entry is accepted. `--by` defaults to `agent`; `--curated` makes new entries
unmanaged (never rewritten automatically, only flagged); `--by human` marks a
new entry curated too, because knowledge written by a person is never
regenerated; `--force` replaces a curated entry; `--confirmed` is required to
submit `basis: confirmed`; `--dry-run` validates and prints without
publishing; `--run` records the generation run id in `origin`. Resubmitting
byte-identical content is `unchanged`, does not need `--force` on a curated
entry, and keeps its previous `origin`.

```json
{"items": [{"id": "modules/store", "action": "created", "freshness": "fresh",
            "sources": 1}],
 "published": true, "publication": "20261201T111439.879653000Z-84b3dab9"}
```

`action` is `created`, `updated`, `unchanged` or `rejected`. Rejections carry
`issues` (`{code, severity, field, message}`); `field` is `sources[i]` for a
header source and `body` for a body citation, whose message starts with
`line N:` (the body line). Rejections exit 1 with
`validation_failed` (`nothing was published`). In JSON mode the result
document is printed and the command exits 1 without a stderr message. An
entry that is `unchanged` keeps its previous `origin`.

### `delete <id>... [--force]`

Removes entries in one atomic publication; curated entries need `--force`.
`{"deleted": ["x/y"], "publication": "..."}`. Unknown id is exit 4.

### `verify [<id>...] [--strict]`

Checks that files parse, headers are valid, sources are allowed by policy,
references resolve, and referenced ids exist, and reports entries whose
freshness is stale or unknown. The policy for evidence is one rule:

- a reference that **never resolved** (a source or citation with no recorded
  version, or an unresolvable citation) or a source that is **excluded by
  policy** (`source_excluded`) is an integrity error (exit 1);
- evidence that **resolved once and has since changed, moved or disappeared**
  is staleness. A relocated block is accepted at its anchor-found lines, and
  a deleted header source and a deleted inline citation are reported the
  same way: listed in `stale`, failing only with `--strict` (exit 5). A file
  source that is now excluded by ignore or security policy also marks the
  entry `stale` (and appears in `staleSources`) in addition to the
  `source_excluded` integrity error, so newly ignored files immediately
  invalidate citations.

Verify therefore never restamps an entry and does not fail a strict CI gate
because a cited block merely moved.

```json
{"checked": 7, "errors": 1, "warnings": 4,
 "counts": {"total": 7, "fresh": 1, "stale": 0, "unknown": 6, "invalid": 0},
 "unknown": [{"id": "widgets/w1", "title": "Widget 1", "freshness": "unknown", "managed": true}],
 "issues": [{"id": "modules/wrong", "code": "id_path_mismatch", "severity": "error",
             "field": "id", "message": "..."}]}
```

`stale` and `unknown` are arrays of entry-state objects (`id`, `title`,
`freshness`, `managed`, optional `staleSources`, optional `drift`), not ids;
`stale` is omitted when empty, `unknown` likewise. `issues` items carry the
entry `id` plus the validation issue (`code`, `severity`, `field` when set,
`message`). Unknown entry ids on the command line are exit 4.

### `generate` / `update`

Both run planned tasks through an executor (`internal/generate`):
`generate` runs every action; `update` runs only `refresh` and `extend`, plus
`create` with `--create`. Executors return each entry between
`=== BEGIN RWIKI ENTRY ===` and `=== END RWIKI ENTRY ===` markers; RepoWiki
extracts, validates, stamps and publishes it atomically.

Flags (both): `--executor <profile|codex|agent:<name>|model>`,
`--model <id>`, `--reasoning-effort <level>`, `--max-requests N`,
`--max-tokens N`, `--only IDS`, `--max-tasks N`, `--concurrency N`,
`--dry-run`. `update` also accepts `--create`.

`--executor` resolves against:
1. Named profiles in `executors:` (from user configuration — `profileSource: "profile"`; always wins over built-in defaults).
2. Legacy `model` (uses legacy `model:` block or falls back to `default_executor` when it is a `type: api` profile).
3. `agent:<name>` (named agent profile, legacy `agents.<name>`, or built-in preset `codex`, `claude`, `opencode`, `omp`, `agy`, `cursor` inheriting the agent CLI's native defaults — `profileSource: "agent-native"`).
4. Unconfigured shorthand `codex` (when no `executors.codex` or `agents.codex` exists): RepoWiki's recommended low-cost Codex default (`gpt-6-luna`, `reasoning_effort: medium`, `timeout_seconds: 300`, `profileSource: "recommended"`).
5. Unknown names fail loudly with exit 2 (no silent fallback). When omitted, `default_executor` (or `RWIKI_EXECUTOR`) is used.

**Frozen model & reasoning-effort precedence:**
1. Explicit CLI flags (`--model`, `--reasoning-effort`).
2. Applicable explicit env overrides (`RWIKI_LLM_MODEL`, `RWIKI_LLM_REASONING_EFFORT` — applied **only** to `type: api` profiles, never leaking into `type: agent` CLIs).
3. Selected Executor Profile (`executors.<name>`).
4. Global default profile / legacy `model:` block.
5. Built-in recommended default (only for unconfigured `codex` shorthand) or Agent CLI native default (`codex-native` / `agent:<preset>`).

Unsupported overrides (such as `--reasoning-effort` on `claude`/`opencode`, `profile` on `agy`, `--model`/`--reasoning-effort` on `cursor` or custom `command:` profiles, or values starting with `-`) fail explicitly with exit 2 rather than being silently ignored.

```json
{"run": "20261202T060309Z-2b742a", "operation": "update",
 "executor": "agent:codex", "profileSource": "recommended",
 "requestedModel": "gpt-6-luna", "requestedReasoningEffort": "medium",
 "started": "2026-12-02T06:03:09Z", "seconds": 53.76,
 "tasks": [{"id": "modules/export", "action": "refresh", "status": "published", "attempts": 1}],
 "usage": {"requests": 1, "failed": 0, "promptTokens": 82688, "cachedTokens": 64896,
           "completionTokens": 1911, "observed": true, "tokenMetering": "observed",
           "tokenBudgetEnforced": false, "observedModelRequests": 1, "toolCalls": 3},
 "budgetNote": "token usage is observed post-hoc from the external agent CLI; max_tokens is checked between tasks, not strictly enforced mid-task",
 "planned": 1, "published": 1, "failed": 0, "pending": 1,
 "coverage": {"codeFiles": 75, "coveredFiles": 50, "percent": 66}}
```

Honest metering & model provenance fields (`generate.Report` and `llm.Stats`):

- `profileSource`: `"profile"`, `"recommended"`, `"agent-native"`, or `"legacy"`.
- `requestedModel` / `requestedReasoningEffort`: what RepoWiki explicitly requested (empty means Agent CLI native default).
- `observedModel`: model identifier returned back by the API response or CLI JSONL stream; omitted when unreported (never guessed or copied from `requestedModel`).
- `usage.requests`: HTTP API attempts (Direct API) or external Agent CLI subprocess invocations (Agent CLI).
- `usage.observedModelRequests`: inner model turns observed in an external CLI's JSONL stream (`turn.completed` for `codex-json`, assistant `message_end` for `omp-json`); omitted when unavailable. One CLI invocation is **not** equated with one model request.
- `usage.cachedTokens`: prompt/input tokens served from cache when reported by the API (`cached_tokens`) or CLI (`cached_input_tokens` / `cacheRead`).
- `tokenMetering`: `"exact"`, `"estimated"`, `"observed"`, or `"unmeasured"`.
- `usage.usageMissing`, `usage.usagePartial`, `usage.usageUnknownFailures`: counts of missing usage, incomplete usage, and failed attempts with uncertain billing, respectively.
- `tokenBudgetEnforced`: `true` only for a positive, locally enforced API cap; `usage.budgetUncertain` means the reservation could no longer bound settlement and further requests were blocked. Always `false` for external Agent CLIs.
- `budgetNote`: explains estimated or uncertain settlement and external CLI limits when a token cap is configured.
- Task accounting: `planned == published + unchanged + rejected + failed + skipped`, plus post-run `pending` and `coverage` for resumable partial generation.

Statuses: `published`, `unchanged`, `rejected`, `failed`, `skipped`,
`planned` (dry run). `stopped` is `budget exhausted` (exit 7) or
`interrupted` (exit 1); any `failed` also exits 7. `--dry-run` lists the tasks
that would run and calls no model or agent. A run that plans no task reports
`tasks: []` and exits 0 — including a plain `update` in a project with no
stale or drifted entry and no executor configured (nothing to do does not
need one); `generate` with planned creation still needs an executor.
See `docs/AGENT_INTEGRATION.md` for executors and
`docs/INCREMENTAL_UPDATE.md` for resume semantics.

Runtime failures of an executor (model HTTP error, agent timeout, exhausted
budget) are not top-level `error` objects: the command prints one run report,
fills `tasks[].error` and `stopped` where applicable, and exits 7. A
top-level error appears only when the run cannot start (`busy`, exit 6;
`no_executor` when a named or configured executor is missing and there is
work, exit 7; a plan or usage error). Agents that script these commands must
read `tasks`/`stopped`/`failed`, not only `error`.

`--output jsonl` emits only JSON lines. A nonempty dry run includes the task
IDs and actions in its `run.completed` record (`status: "dry_run"`); an empty
update emits `status: "noop"`. Early errors are `run.failed` records. An
executed run ends with its terminal event and a separate `run.evidence` receipt.
Do not combine global `--json` with `--output jsonl` or `--output plain`.
`runs watch` and `logs --follow` follow only the selected run, not other runs
in the same worktree. They do not create state, recover transactions, or run
an executor. See [runtime observability](RUNTIME_OBSERVABILITY.md).

### `hooks install|uninstall|status [--mode lazy|auto] [--force]`

Installs or removes RepoWiki's marked block (`# >>> rwiki >>>` /
`# <<< rwiki <<<`) in `post-commit`, `post-merge`,
`post-checkout` and `post-rewrite`. `--mode auto` also requires a configured
default executor and is refused for any hooks directory other than the
repository's own (`$GIT_COMMON_DIR/hooks`), even with `--force`: such a
directory is shared with other repositories. `--force` is only for installing
the lazy block into a hooks directory inside the work tree. The authoritative
mode is repository-local git config `rwiki.autoupdate`, written by
`install` and cleared by `install --mode lazy` and `uninstall`; `status`
reports the effective mode.
`--mode` and `--force` are install options. `uninstall` and `status` reject
them only when they differ from the install defaults (`--mode lazy`,
`--force false`); passing their default values is accepted because the
command checks the resulting values, not whether the flag was present.
Non-git projects get `invalid_input`.

```json
{"action": "install",
 "hooks": {"dir": "/path/repo/.git/hooks",
           "hooks": [{"event": "post-commit", "path": "...", "installed": true,
                      "mode": "lazy", "projects": ["."], "otherContent": true,
                      "executable": true}]},
 "summary": {"mode": "lazy", "complete": true, "coversProject": true,
             "dir": "/path/repo/.git/hooks"},
 "pendingEvents": 0}
```

Details: `docs/GIT_HOOKS.md`.

### `skills install|uninstall|status [--agent A] [--project] [--force]`

`--agent` is `auto` (the shared directory plus detected agents; default for
`install` and `uninstall`), `all` (default for `status`), or a comma list of
target/agent names (`claude`, `codex`, `opencode`, `omp`, `cursor`, `agy`,
`gemini`, `agents`, `antigravity`). `--project`
targets this repository's `.agents/skills` and `.claude/skills` instead of
the user directories. RepoWiki records what it wrote (manifest
`.rwiki-skill.json`); foreign, linked or user-edited directories are left
alone unless `--force`. A failure exits 1: in human mode with a `conflict`
error on stderr, in JSON mode as the `error` field of the one result
document, which still lists every target.

`uninstall` removes only the files the manifest lists whose content still
matches the recorded hash, then empty directories; a file a user added next to
them is kept. A manifest name that is not a clean relative path inside the
skill directory makes the target `modified` (it is never followed), so
`--force` is required and even then only the skill directory is removed.
`--force` also removes a `modified` directory and a symlink itself without
following it.

```json
{"action": "install", "skill": "rwiki", "contentHash": "185cee0fe2375a6f",
 "targets": [{"name": "agents", "agents": ["codex", "opencode", "omp", "cursor", "gemini"],
              "dir": "/home/u/.agents/skills/rwiki", "detected": true,
              "state": "current"}]}
```

Optional `version`, `changed` (first edited file), and top-level `error`.
States: `missing`, `current`, `outdated`, `modified`, `foreign`, `linked`.

### `workspace init|add|remove|status|search`

A workspace is `<root>/.rwiki/workspace.yaml` with member directories
relative to the root; members keep their own knowledge. `init` scans for git
work trees `--depth` levels down (default 2, skipping hidden and dependency
directories), takes `--name`, and with `--knowledge` also creates a project at
the workspace root whose modules are the members (top-level non-member
directories are added to `exclude`).

- `workspace init [--depth N] [--knowledge] [--name NAME]`
  → `{"root": ..., "file": ".rwiki/workspace.yaml", "members": [...], "knowledgeProject": ""}`
- `workspace add <dir>... | remove <name>...`
  → `{"action": "add", "changed": [...], "members": [...]}`; a directory
  outside the workspace is `invalid_input`; removing a name that is not a
  member is also `invalid_input` (exit 1), not `not_found`.
- `workspace status` → `{"workspace": ..., "name": ..., "members": [{"name",
  "path", "initialized", "project", "knowledge", "stale", "dirtyFiles",
  "error"}]}`; uninitialised members are reported, not failed.
- `workspace search <query...> [--member M] [--kind K] [--limit N] [--budget T]` →
  `{"query": ..., "hits": [{"member", "dir", ...search hit}], "total",
  "uninitialised": [...]}`. A `--member` that names no member filters
  everything out (`total: 0`) without an error; check the member list first.

Workspace search runs each member's search and merges hits by score; scores
from different knowledge bases are only roughly comparable. `--limit` and
`--budget` (default 2000 estimated tokens) apply to the merged list; `total`
counts matches in all members. The human footer shows
`read: rwiki -C <dir> read <id>`. Member paths are resolved and refused
when they leave the workspace (`internal/workspace/workspace.go`).
`workspace` discovery crosses git work-tree boundaries.

`workspace add` and `workspace remove` also synchronise the optional root
project's generated policy on every edit: each member gets a module glob and
is removed from the top-level `exclude` list (a nested member widens its
top-level directory to that directory's non-member subdirectories), and a
removed member loses its module glob while its top-level directory is
excluded again when no member remains below it. A member added after
initialisation is therefore citable by root entries without a manual
config edit.

### `export --to DIR [--format markdown|json] [--force]`

Writes a derived snapshot outside `.rwiki`: `markdown` writes one page per
entry plus `index.md`; `json` writes `knowledge.json`; both write
`rwiki-export.json` (marker with project, time, counts, output names and
digests). A target inside `.rwiki` is refused; a non-empty directory without
a valid marker requires `--force`. Re-export prunes obsolete output paths
only when the previous marker records their unchanged bytes. Legacy markers
without digests do not authorize pruning. `--force` permits writing current
output paths, but does not allow writing through links. Entries are checked as
`verify` checks them: an entry with any structural or evidence error, and a
file whose name is not a valid entry id, is skipped and listed in `invalid`.

```json
{"dir": "/path/out", "format": "json", "entries": 0,
 "files": ["knowledge.json", "rwiki-export.json"]}
```

### `config [show|path|init]`

`show` (default) prints the resolved per-user configuration (default executor,
named `executors:` profiles, global budget, legacy `model:` when set, and
available agent presets); `path` prints the configuration file location; `init`
writes a commented example with mode `0600` (covering `default_executor`,
global `budget`, `codex` / `omp` Agent CLI profiles, and `openai-chat` /
`openai-responses` Direct API profiles) and refuses to overwrite an existing
file (exit 1, `conflict`), even if the existing file is invalid. `path` and
`init` honor `--json`: `{"path": "..."}` and `{"path": "...", "created": true}`.

Invalid user configuration fails `config show` with exit 1 (`invalid_input` in
JSON); `doctor` exits 1 with its regular `checks` output, including a failed
`config` check. It still reports independent diagnostics. Neither command
starts an executor or changes configuration. Key status reports only its
environment variable and whether it is set; configured headers and agent
arguments are not printed. For example:

```json
{"path": "/home/u/.config/rwiki/config.yaml",
 "defaultExecutor": "codex-default",
 "executor": "codex-default",
 "executors": [
   {"name": "api-chat", "type": "api", "protocol": "openai-chat",
    "baseURL": "https://api.openai.com/v1", "model": "gpt-4.1-mini",
    "reasoningEffort": "", "apiKeyFrom": "OPENAI_API_KEY", "apiKeySet": true,
    "budget": {"maxRequests": 150, "maxTokens": 1500000},
    "summary": "protocol=openai-chat model=gpt-4.1-mini at https://api.openai.com/v1 (key: set via OPENAI_API_KEY)"},
   {"name": "codex-default", "type": "agent", "preset": "codex",
    "model": "", "reasoningEffort": "", "available": "on PATH",
    "command": "codex exec --sandbox read-only ...",
    "budget": {"maxRequests": 50, "maxTokens": 0},
    "summary": "preset=codex (on PATH)"}
 ],
 "model": {"protocol": "", "baseURL": "", "name": "", "reasoningEffort": "",
           "apiKeyFrom": "", "apiKeySet": false,
           "contextTokens": 0, "maxOutputTokens": 0},
 "budget": {"maxRequests": 300, "maxTokens": 3000000}, "concurrency": 0,
 "agents": [{"name": "codex", "available": "on PATH", "command": "codex"}]}
```

A zero budget field means "inherit from the next level (or use the built-in
default)", which the human rendering prints as
`300 (default) requests, 3000000 (default) tokens`.

### `explain-path <path>... [--json]`

Diagnostic command that evaluates one or more repository-relative paths
through path confinement, symlink checks, security hard limits, and the
10-tier Universal Ignore Policy Engine (`internal/fsx/ignore.go`,
`internal/fsx/root.go`). Works in any discovered project or plain directory
(does not require `.rwiki/config.yaml`).

Exit codes: `0` on success (whether paths evaluate to `ALLOW` or `DENY`), `2`
on usage errors (missing path or unknown flag), `1` if opening the project
fails (for example, malformed `.rwiki/config.yaml`).

Human output prints one verdict line per path (`ALLOW` or `DENY`), optional
`[reason]` / `[reason, hard limit]` and `(git tracked)` tags, followed by
indented `rule:`, `parent:`, `note:` lines when applicable, and `active:`
(active ignore sources) after the last path:

```text
DENY  dist/bundle.js  [ignored]
      rule:   dist/  (.gitignore:3, tier=gitignore, base=.)
      parent: dist
      note:   parent directory dist is excluded
      active: .gitignore, .rwikiignore
```

JSON output emits a single `fsx.PathExplanation` object when given one path,
or `{"paths": [...]}` when given multiple paths:

```json
{
  "path": ".env",
  "allowed": false,
  "reason": "secret",
  "hardLimit": true,
  "matchedRule": {
    "tier": "hard_limit",
    "source": "built-in (DefaultSecretPatterns)",
    "pattern": ".env",
    "baseDir": "."
  },
  "note": "security hard limit: secret-like paths cannot be overridden by git tracking, ignore negation, or include rules",
  "activeSources": [".gitignore", ".rwikiignore"]
}
```

`PathExplanation` fields (`internal/fsx/ignore.go`):

| Field | Meaning |
|---|---|
| `path` | normalized project-relative path (or raw input when `reason` is `"outside"`) |
| `allowed` | whether RepoWiki may read, list and cite the path |
| `reason` | optional exclusion reason: `outside`, `symlink`, `internal`, `secret`, `generated`, `ignored`, `configured` |
| `hardLimit` | `true` for non-overridable Phase 1 security limits (`outside`, `symlink`, `internal`, `secret`) |
| `isDir` | `true` when evaluated as a directory (trailing `/` or existing directory) |
| `gitTracked` | `true` when the file is tracked in Git's index |
| `parentExcluded` | ancestor directory that excluded this path, when applicable |
| `matchedRule` | winning rule object: `tier` (`hard_limit`, `generated`, `git_global`, `git_local`, `gitignore`, `ignore_file`, `dot_ignore`, `rgignore`, `repowikiignore`, `rwikiignore`, `configured`), `source`, optional `line`, `pattern`, optional `negated`, optional `dirOnly`, optional `baseDir` |
| `note` | human explanation (for example, hard-limit notice, parent exclusion, or why a Git-tracked file stays allowed despite `.gitignore`) |
| `activeSources` | ignore files and config sources active for this project |

### `doctor`

Diagnoses the installation and the current project: `rwiki` version,
git availability, state directory writability (`RWIKI_HOME`), user
configuration (`default_executor` and named profiles), resolved default
executor (or legacy `model`), agents on PATH, installed skills, project and
work-tree kind, pending/damaged publications, knowledge verification, active
ignore sources (`ignore` area), an active run, and hook state. Statuses are
`ok`, `warn`, `fail`, `info`; any `fail` exits 1.

```json
{"checks": [{"area": "git", "status": "ok", "detail": "git version 2.54.0"},
             {"area": "knowledge", "status": "warn", "detail": "3 entries: ...",
              "hint": "rwiki verify; rwiki update"}]}
```

### `version`, `help [command|topic]`

`version` prints `rwiki <version>` (or `{"version": "..."}`); the build
version is injected with `-ldflags -X .../cli.Version`. `version --help`
prints its usage and any other argument is a usage error (exit 2), like a
normal command.
`help` with no argument prints the command list; `help --help` and
`help help` print that same usage and exit 0; `help <command>` runs the
command with `--help`; `help <topic>` prints one embedded skill reference:
`entry`, `retrieval`, `evidence`, `maintenance`, `generation`.

### `hook <event> [--mode M] [--project P] -- [gitargs...]` (hidden)

The entry point installed git hooks call. It records a journal event and,
when this repository's local git config (`rwiki.autoupdate`) authorises
auto mode, starts the detached updater. A `--mode` argument is accepted for
compatibility but is not authoritative: hook files come from the repository,
so only local config may start updates that spend quota. It takes its arguments
positionally and does not parse `--help`, so `hook --help` prints nothing and
exits 0, and an unknown event name is recorded rather than rejected. It is
documented in `docs/GIT_HOOKS.md` and is not intended for direct use.

## Configuration

Two configurations exist, and they are not interchangeable:

- **Project** `.rwiki/config.yaml` is committed repository content and
  therefore untrusted (`internal/project/config.go`). Allowed keys are
  strictly `version`, `name`, `language`, `exclude`, `include`,
  `ignore_files`, and `modules`. Unknown fields are rejected
  (`KnownFields(true)`), symbolic links are refused, and a config version
  newer than the build is refused. Project configuration can narrow what
  RepoWiki reads or opt into additional confined ignore files, but it can
  never configure executors, shell commands, model URLs, API keys, or
  auto-update authorization, and it can never re-admit security hard limits
  (secret files, internal directories `.git`/`.rwiki`/`.repowiki`/`.hg`/`.svn`/`.jj`,
  symlinks, or paths outside the project).
  - `include` re-admits paths under default generated directories or ignore
    files (never security hard limits).
  - `ignore_files` is an opt-in list of additional ecosystem or custom ignore
    files inside the project (evaluated at tier `ignore_file`). Bare filenames
    such as `.cursorignore`, `.cursorindexingignore`, `.aiderignore`,
    `.geminiignore`, `.codeiumignore`, `.dockerignore`, and `.npmignore` are
    discovered at the project root, monorepo ancestors (up to Git top), and
    nested directories; project-relative paths containing `/` (such as
    `config/custom.ignore`) load that single confined file without following
    symlinks. `.gitignore`, Git global/local excludes, `.ignore`, `.rgignore`,
    `.repowikiignore`, and `.rwikiignore` are loaded automatically.
- **User** configuration (`$RWIKI_CONFIG`, else `$RWIKI_HOME/config.yaml`
  when `RWIKI_HOME` is set, else `<UserConfigDir>/rwiki/config.yaml`) holds
  trusted workstation settings (`internal/userconfig/userconfig.go`, also
  strict `KnownFields(true)`):
  - `version` (`1`), `default_executor`, global `budget` (`max_requests`,
    `max_tokens`), `concurrency` (default `2`), and named `executors:`
    profiles (profile names cannot be empty, `"model"`, or start with
    `"agent:"`):
    - `type: api`: Direct API profile with `protocol` (`openai-chat` default
      for `/chat/completions`, or `openai-responses` for `/responses`),
      `base_url`, `model`, `api_key_env` (env var name; key itself is never
      stored in config), `headers`, `context_tokens` (default 64000),
      `max_output_tokens` (default 8192), `temperature`, `reasoning_effort`,
      `max_steps` (default 24), `timeout_seconds` (default 300), and optional
      per-profile `budget`. Must not set `preset`, `profile`, or `command`.
    - `type: agent`: External Agent CLI profile with `preset` (`codex`, `omp`,
      `claude`, `opencode`, `agy`, `cursor`) and/or custom `command` (slice
      with `{dir}`, `{out}`, `{prompt}` placeholders), optional `model`,
      `reasoning_effort` (for `codex`/`omp`), `profile` (CLI profile flag:
      `codex -p`, `omp --profile`), `env`, `timeout_seconds` (default 1800),
      and optional per-profile `budget`. Must not set `base_url`,
      `api_key_env`, `protocol`, or `headers` — Agent CLIs reuse their own
      existing CLI authentication while RepoWiki strips `RWIKI_LLM_*`,
      `REPOWIKI_LLM_*`, and all configured `api_key_env` variables from
      subprocess environments. Built-in `codex` and `omp` presets run in
      read-only JSONL modes (`codex-json` / `omp-json`) to parse post-hoc
      observed usage.
  - Legacy v1 single-executor fields (`executor`, `model`, `agents`) remain
    supported as backward-compatible fallbacks.
  - Environment overrides: `RWIKI_HOME`, `RWIKI_CONFIG`, `RWIKI_EXECUTOR`,
    `RWIKI_LLM_BASE_URL`, `RWIKI_LLM_MODEL`, `RWIKI_LLM_API_KEY`,
    `RWIKI_LLM_PROTOCOL`, `RWIKI_LLM_REASONING_EFFORT` (plus hook runtime
    variables `RWIKI_HOOK_ACTIVE`, `RWIKI_HOOK_DISABLE`, `RWIKI_AUTO_DELAY`).

Project knowledge is in the repository (`.rwiki/knowledge/`); derived state
(journals, run records, backups) is in the per-user state home (`$RWIKI_HOME`,
else `$XDG_STATE_HOME/rwiki`, else `~/.local/state/rwiki`, or
`%LocalAppData%\rwiki` on Windows) keyed by the work-tree path. The layout is
in `docs/SECURITY_MODEL.md`.

## Multi-repository workspaces

One process works on one project. `workspace` is the only cross-project
surface: it lists members, sums their status and searches each index, printing
how to read a hit in its member (`rwiki -C <member dir> read <id>`). An
optional root project may cite files of members, because its root contains
them. Member knowledge is never merged or copied.

## Commands intentionally not provided

- **`diff`.** Evidence comparison is part of `sources`: `rwiki sources
  <id> --diff` shows the git diff of changed sources since the entry's origin
  commit, with per-source states (`moved`, `in_place`, `changed`, `missing`).
  A separate `diff` would duplicate that and would have to guess whether you
  mean entry text or cited files.
- **`lint`.** `verify` is the checker: structure, citations, allowed paths,
  line ranges, related ids, duplicate/hidden problems, plus freshness
  reporting. A separate lint command would split the same validation across
  two code paths; `verify --strict` and the exit codes make it CI-friendly.
- **`import`.** `submit` already accepts an entry file, one JSON entry object,
  a JSON array, or `{"entries": [...]}`, and validates and stamps everything
  before publishing. A bulk importer would either skip validation or be a
  second implementation of it.
- **No daemon, server, or persistent index command.** The index is rebuilt in
  memory per process and there is no state to serve or reindex
  (`internal/index/tokenize.go`); see `docs/PROGRESSIVE_LOADING.md`.

## Runtime Observability & Cache-Aware Flags

### `generate` and `update` flags

- `--output auto|plain|json|jsonl` (default `auto`): `auto` uses the terminal dashboard or plain progress in pipes/CI. `jsonl` streams redacted events including a terminal frame on dry runs, no-ops and failures; `json` (or global `--json`) prints a single report. Conflicting explicit modes are rejected.
- `--strategy prefix-affinity|module-group|independent` (default `prefix-affinity`): affinity queues allow tail work-stealing and bounded startup staggering; this does not guarantee provider-cache warmth. See [cache architecture](CACHE_ARCHITECTURE.md).

### Read-only monitoring commands (`runs`, `logs`)

Strictly read-only (never starts a model, agent CLI, or spends quota):

- `rwiki runs [list] [--limit N] [--json]`: list historical and active runs (reads both `<StateDir>/runs/<run-id>/` and legacy `<run-id>.json`).
- `rwiki runs show [latest|<run-id>] [--json]`: show full usage, token-weighted cache hit rates (`overall`/`cold`/`hot`), cost basis, worker breakdown, and `events.jsonl` parse diagnostics.
- `rwiki runs watch [latest|<run-id>] [--output auto|plain|jsonl] [--interval MS]`: tail an active run's live dashboard from its persisted `events.jsonl`.
- `rwiki logs [--run latest|<id>] [--task <id>] [--worker <1|W1>] [--type <prefix>] [--follow] [--limit N] [--json]`: filter and stream redacted runtime events.

See [RUNTIME_OBSERVABILITY.md](RUNTIME_OBSERVABILITY.md) for event schema, redaction rules, and pricing basis definitions.

