---
schema: 1
id: cli-commands/cli-core-commands
kind: interface
title: Core Knowledge & Status Commands
summary: 'The day-to-day rwiki commands agents and people use to read and maintain knowledge: init, status, overview, search, read, sources, explain-path, update, submit, verify. Read this before adding or changing a command, its flags, its JSON shape, or the exit-code contract documented in docs/CLI.md.'
tags:
  - cli
  - commands
  - rwiki
  - json
  - exit-codes
  - contract
scope:
  - /cmd/rwiki/
  - /internal/cli/
sources:
  - path: cmd/rwiki/main.go
    lines: 1-12
    hash: 644d79d79743438d
    anchor: 543b6fa4546f2906
  - path: internal/cli/cli.go
    lines: 94-143
    hash: 6c514156b8b0affe
    anchor: dbff716f2f30d4d7
  - path: internal/cli/cli.go
    lines: 59-91
    hash: 6c514156b8b0affe
    anchor: 7ebe40a639d20f04
  - path: internal/cli/cli.go
    lines: 38-47
    hash: 6c514156b8b0affe
    anchor: 63e0ffbc2aa379e5
  - path: internal/cli/cli.go
    lines: 308-323
    hash: 6c514156b8b0affe
    anchor: 8a90b1441aabccae
  - path: internal/cli/cli.go
    lines: 298-305
    hash: 6c514156b8b0affe
    anchor: da3599232b6eb7d7
  - path: internal/cli/commands_core.go
    lines: 17-54
    hash: ab433d1fc8edbf8b
    anchor: e7f24220e832e2d4
  - path: internal/cli/commands_core.go
    lines: 28-31
    hash: ab433d1fc8edbf8b
    anchor: 6a9c0482d1036b43
  - path: internal/cli/commands_core.go
    lines: 56-113
    hash: ab433d1fc8edbf8b
    anchor: ced61d9de84cfe65
  - path: internal/cli/commands_plan.go
    lines: 81-89
    hash: a3e423a86ba9b377
    anchor: 05af6c23c8705da4
  - path: internal/cli/commands_core.go
    lines: 115-138
    hash: ab433d1fc8edbf8b
    anchor: b8c74b69702522d6
  - path: internal/cli/commands_core.go
    lines: 140-181
    hash: ab433d1fc8edbf8b
    anchor: 9d36b4b48f1a0590
  - path: internal/cli/commands_core.go
    lines: 183-188
    hash: ab433d1fc8edbf8b
    anchor: de0ab69863893a64
  - path: internal/cli/commands_core.go
    lines: 190-238
    hash: ab433d1fc8edbf8b
    anchor: c7135cc4f232e675
  - path: internal/cli/commands_core.go
    lines: 240-313
    hash: ab433d1fc8edbf8b
    anchor: 71373d8f1ce64399
  - path: internal/cli/commands_core.go
    lines: "251"
    hash: ab433d1fc8edbf8b
    anchor: ad0be05459fc200b
  - path: internal/cli/commands_core.go
    lines: 305-307
    hash: ab433d1fc8edbf8b
    anchor: 92ff9a2ddc556eab
  - path: internal/cli/commands_core.go
    lines: 315-366
    hash: ab433d1fc8edbf8b
    anchor: 93e516e34b0c5f32
  - path: internal/cli/commands_doctor.go
    lines: 291-349
    hash: dda7f40c5abb7f87
    anchor: 7b7983d9180f71e6
  - path: internal/cli/commands_generate.go
    lines: 94-106
    hash: 884ced665ec308f6
    anchor: 6d8fd3520e2616fc
  - path: internal/cli/commands_generate.go
    lines: 126-293
    hash: 884ced665ec308f6
    anchor: 7148614b05ac611a
  - path: internal/cli/commands_generate.go
    lines: 150-164
    hash: 884ced665ec308f6
    anchor: dd73471a67a887a6
  - path: internal/cli/commands_generate.go
    lines: 260-273
    hash: 884ced665ec308f6
    anchor: 67bd68b7079270cf
  - path: internal/cli/commands_generate.go
    lines: 55-86
    hash: 884ced665ec308f6
    anchor: 0f7ced81cfcef89d
  - path: internal/cli/commands_generate.go
    lines: "53"
    hash: 884ced665ec308f6
    anchor: 57957d0b22bee5b9
  - path: internal/cli/commands_generate.go
    lines: 740-767
    hash: 884ced665ec308f6
    anchor: 6091578e19e76d1e
  - path: internal/cli/commands_generate.go
    lines: 377-394
    hash: 884ced665ec308f6
    anchor: db8b9d736107fdbd
  - path: internal/cli/commands_generate.go
    lines: 194-218
    hash: 884ced665ec308f6
    anchor: e58d4c1ff3e81b27
  - path: internal/cli/commands_generate.go
    lines: 413-452
    hash: 884ced665ec308f6
    anchor: d3c991f10eee87e8
  - path: internal/cli/commands_generate.go
    lines: 330-346
    hash: 884ced665ec308f6
    anchor: a71f41cb7263614c
  - path: internal/cli/commands_generate.go
    lines: 176-190
    hash: 884ced665ec308f6
    anchor: 9add977b758072b3
  - path: internal/cli/commands_core.go
    lines: 368-434
    hash: ab433d1fc8edbf8b
    anchor: 876a366b5b5d9825
  - path: internal/cli/commands_core.go
    lines: 384-392
    hash: ab433d1fc8edbf8b
    anchor: ab0eefd3ddaa209d
  - path: internal/cli/commands_core.go
    lines: 429-432
    hash: ab433d1fc8edbf8b
    anchor: c2ea4b87c8d0fd2b
  - path: internal/cli/commands_core.go
    lines: 458-490
    hash: ab433d1fc8edbf8b
    anchor: 48531d0731a58a57
  - path: internal/cli/cli.go
    lines: 291-305
    hash: 6c514156b8b0affe
    anchor: 36559c1ae9f8e905
  - path: internal/cli/cli.go
    lines: 25-35
    hash: 6c514156b8b0affe
    anchor: dba7b9d39ebc235e
  - path: docs/CLI.md
    lines: 74-93
    hash: 435a6c8d1220bbd0
    anchor: e36ecf5f08efb93c
  - path: internal/cli/cli.go
    lines: 174-227
    hash: 6c514156b8b0affe
    anchor: 7d25f46bb33b3824
  - path: docs/CLI.md
    lines: 10-43
    hash: 435a6c8d1220bbd0
    anchor: 1bb304b7f08ddeef
  - path: docs/CLI.md
    lines: 16-43
    hash: 435a6c8d1220bbd0
    anchor: 6a8d35d6b64dbdcb
  - path: internal/cli/cli.go
    lines: "135"
    hash: 6c514156b8b0affe
    anchor: 0a8359af886494ba
related:
  - architecture
  - modules/engine
  - docs/cli
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T050821Z-ab472a
  commit: 0de7839b6b4d882402f51b0d8d205e513d95de43
  at: "2026-12-23T05:11:18Z"
scope_state:
  files: 18
  hash: e976f048fa4d9cdb
---

## Responsibility

`cmd/rwiki/main.go:1-12` is a one-line entry point: `os.Exit(cli.Main(...))`. All behavior lives in `internal/cli`. `Main` parses the global flags (`--json`, `-C DIR`, `-h`, `--version`) before the command name (`internal/cli/cli.go:94-143`), then dispatches through the `commands` table registered in `init()` (`internal/cli/cli.go:59-91`), where each command is a `{name, args, summary, run}` (optionally `hidden`, e.g., `merge-driver` and `hook`) with `run` = `func(ctx, *Env, []string) error`; alongside the core commands, the table also registers `hooks` (`install|uninstall|status|trigger [--mode lazy|auto] [--branches B]`), `sync`, `git`, and `merge-resolve`. `Env` carries `Stdin/Stdout/Stderr`, `Dir` (working dir, overridable via `-C`), and the `JSON`/`JSONL` output switches (`internal/cli/cli.go:38-47`).

Every read-side command follows the same shape: parse flags with the tiny `flags` parser (flags may appear anywhere among positionals; `internal/cli/cli.go:308-323`), `openEngine` to get an `*engine.Engine`, call one engine method, then `output(env, res, humanRenderer)` which writes either the human rendering or the indented JSON document (`internal/cli/cli.go:298-305`).

```mermaid
flowchart LR
  main["cmd/rwiki main()"] --> Main["cli.Main: global flags + dispatch table"]
  Main --> cmd["cmdStatus / cmdSearch / cmdRead / cmdSources / cmdSubmit / cmdVerify"]
  cmd --> OE["openEngine"]
  OE --> ENG["internal/engine: Status Search Read Sources Submit Verify ExplainPath"]
  cmd --> OUT["output: human or --json"]
  cmd --> ERR["report: engine error code + exit code"]
  UPD["cmdUpdate"] --> GEN["internal/generate.Run via runTasks"]
```

## Command-by-command

- **init** (`cmdInit`, `internal/cli/commands_core.go:17-54`): first-run setup. Discovers the project, and if not yet initialized and the CWD is not the git top, initialises at the git top instead (`internal/cli/commands_core.go:28-31`). Creates `.rwiki/config.yaml`, `.rwiki/knowledge/.gitkeep`, `.rwiki/.gitignore`; existing files are kept, so re-runs are idempotent and print "already initialised" with an empty `created` list. `--language` (BCP 47, default `en`) and `--private` (adds `.rwiki/` to `.git/info/exclude`) are the only flags. JSON shape: `{root, created[], private, knowledgeDir}`.
- **status** (`cmdStatus`, `internal/cli/commands_core.go:56-113`): `eng.Status()` plus `addStatusExtras` (`internal/cli/commands_plan.go:81-89`). Human output: project line with branch/HEAD and freshness counts (`printProjectLine`, `internal/cli/commands_core.go:115-138`), then plan missing/drifted counts, uncommitted changes that made entries stale, per-entry `stale`/`unknown`/`invalid` lists, hook state, pending recorded events, and `next:` suggestions. Never exits non-zero for missing knowledge.
- **overview** (`cmdOverview`, `internal/cli/commands_core.go:140-181`): L1 view. `--budget N` is estimated tokens (default 1500, `-1` unlimited), passed to `eng.Overview(ctx, *budget)`. Renders the project line, summaries of `overview`/`architecture` entries (`Intro`), a catalog grouped by kind with `[stale]`/`[unknown]` tags via `freshTag` (`internal/cli/commands_core.go:183-188`), and an `omitted` count pointing the reader to `search`. With zero entries it prints a pointer to `rwiki generate` / `rwiki plan`.
- **search** (`cmdSearch`, `internal/cli/commands_core.go:190-238`): L2. Positional words join into the query; `--kind` (repeatable, comma-separated), `--path` (entries citing/covering the path), `--limit` (default 8), `--budget` (default 2000). `eng.Search(ctx, engine.SearchOptions{...})`. Hits carry section anchors with line-numbered snippets; stale hits print "changed since written". No hits → suggestion to read the source directly and `rwiki submit` what you learn.
- **read** (`cmdRead`, `internal/cli/commands_core.go:240-313`): L3. Takes `id` or `id#section` (split by `engine.SplitRef`, `internal/cli/commands_core.go:251`); `--section`, `--toc`, `--budget` (default 4000), `--no-drift` (skips the full-repo scope drift scan via `engine.ReadOptions.NoDrift` for faster interactive reads), `--editable`. Budget truncation returns whole sections in order and prints `[continues: rwiki read id#anchor]` (`internal/cli/commands_core.go:305-307`). Stale and scope-drifted entries print a WARNING/NOTE line pointing to `rwiki sources --diff` and `rwiki plan`. `--editable` (mutually exclusive with `--section`, `--toc`, `--budget`, exit 2 on conflict) calls `eng.Editable` and prints the entry file as an author writes it, ready to edit and resubmit.
- **sources** (`cmdSources`, `internal/cli/commands_core.go:315-366`): L4 evidence. `--show` (cited lines at their current location), `--diff` (git diff since the entry's origin commit, only for `changed`/`missing` states; a file's diff is attached once, under its first changed source that fits budget), `--budget` (default 3000). Human output lists each source with state (`ok`, `in_place`, `moved`, `changed`, `missing`, ...) plus moved-location hints; over-budget text sets `truncated` and names the omitted sources.
- **explain-path** (`cmdExplainPath`, `internal/cli/commands_doctor.go:291-349`): diagnoses why a path is allowed or excluded from knowledge. For each path, prints `ALLOW`/`DENY`, the matched ignore rule (pattern, source file:line, tier, base dir), whether a parent dir is excluded, and whether the path is git-tracked. JSON: single-path object, or `{"paths": [...]}` for several.
- **update** (`cmdUpdate`, `internal/cli/commands_generate.go:94-106`): refreshes stale and drifted entries by running planned `refresh`+`extend` tasks through `internal/generate` (`runTasks`, `internal/cli/commands_generate.go:126-293`); `--create` or `--evolve-catalog` also plans missing entries (`plan.ActionCreate`). When `op == "update"` and `len(rf.only) == 0`, `runTasks` passes `merge.ForceRegenerateIDs(eng.P.StateDir())` as `ForceIDs` along with `EvolveCatalog` and `NoEvolveCatalog` on `generate.Options` (`internal/cli/commands_generate.go:150-164`), and after a non-dry-run with published or unchanged tasks it calls `merge.RemoveForceRegenerate` for tasks with status `StatusPublished` or `StatusUnchanged` and `wikisync.RefreshManifest` when `rep.Published > 0` (errors discarded; `internal/cli/commands_generate.go:260-273`). Shares the run and executor flags with `generate` (`--executor`, `--model`, `--reasoning-effort`, `--max-requests`, `--max-tokens`, `--only`, `--max-tasks`, `--concurrency`, `--output auto|plain|json|jsonl`, `--dry-run`, `--overview-first`, `--progressive-catalog`, `--catalog-depth` (default 3), `--replan-catalog`, `--evolve-catalog`, `--no-evolve-catalog`, `--context-tokens`, `--max-read-lines`, `--max-tool-bytes`, `--prompt`, `--prompt-file`; defaults and help text in `addRunFlags`, `internal/cli/commands_generate.go:55-86`). `resolveCustomPrompt` enforces a 16 KiB cap (`maxCustomPromptBytes`, `internal/cli/commands_generate.go:53`) and rejects setting both `--prompt` and `--prompt-file` with a usage error (`internal/cli/commands_generate.go:740-767`). `resolveProfileWithOverrides` rejects negative `--context-tokens`, `--max-read-lines`, or `--max-tool-bytes` as usage errors and overrides the resolved profile (`internal/cli/commands_generate.go:377-394`), while `runTasks` backfills unset (`<= 0`) values onto `generate.Options` from the built executor (`internal/cli/commands_generate.go:194-218`). `buildExecutor` passes `resolved.Profile.Type` to `budgetFrom` (`internal/cli/commands_generate.go:413-452`), which omits the default 3M Direct-API token cap for `userconfig.ExecutorAgent` unless `max_tokens` is explicitly configured (via flag, profile, or global config) while keeping the default 300-request cap (`internal/cli/commands_generate.go:330-346`). A run with zero tasks needs no executor and succeeds without one (`internal/cli/commands_generate.go:176-190`). Progress lines go to stderr in human mode; the result document to stdout.
- **submit** (`cmdSubmit`, `internal/cli/commands_core.go:368-434`): validates, stamps and publishes entries written by an agent or person. Positionals are entry files or `-` for stdin (4 MB cap); relative files resolve against `-C` (`internal/cli/commands_core.go:384-392`). Input is one Markdown entry or a JSON entry/array/`{"entries":[...]}` via `engine.ParseSubmission` (trailing text and unknown fields rejected as `invalid_input`). All-or-nothing: nothing is published unless every entry is accepted. Flags: `--by` (default `agent`), `--curated`, `--force`, `--confirmed` (required for `basis: confirmed`), `--dry-run`, `--run` (record a generation run id in `origin`). Per-entry actions: `created`, `updated`, `unchanged` (byte-identical resubmit; keeps its old `origin`), `rejected` (with `issues`). In JSON mode with any rejection, the full result document is printed and the exit code is 1 with no stderr noise (`internal/cli/commands_core.go:429-432`).
- **verify** (`cmdVerify`, `internal/cli/commands_core.go:458-490`): CI gate. `eng.Verify(ctx, ids)` checks that entries parse, headers are valid, sources are allowed by policy, references resolve, and referenced ids exist; reports `stale` and `unknown` states. `--strict` makes staleness a failure. Exit outcomes: any integrity error → `ExitFailure` (1); `--strict` with stale entries → `ExitStale` (5); clean → 0. Unknown ids on the command line are exit 4.

## Output and error contract

Human output goes to stdout by default; `--json` replaces it with one two-space-indented JSON document per invocation, optional empty keys omitted (`internal/cli/cli.go:291-305`). Exit codes are the CLI contract (`internal/cli/cli.go:25-35`, table in `docs/CLI.md:74-93`): 0 ok, 1 failure/validation, 2 usage, 3 not initialized, 4 not found, 5 stale (`verify --strict`), 6 busy, 7 executor/budget. `report` maps engine error codes to these (`internal/cli/cli.go:174-227`): `not_initialized`→3 with a "run: rwiki init" hint, `not_found`→4, `busy`→6, executor codes→7, `usage`→2, everything else→1. In JSON mode the error object also lands on stdout; in JSONL mode a single `run_failed` event is written instead.

## Pitfalls

- `-C DIR` changes the working dir for discovery *and* the resolution base for relative file arguments (`submit`, `export --to`), like `git -C` (`docs/CLI.md:10-43`).
- `--json` is accepted both before and after the command name, but only as the bare boolean; `--json=false` is not supported (`docs/CLI.md:16-43`, `internal/cli/cli.go:135`).
- `read --editable` conflicts with `--section`, `--toc`, `--budget` (exit 2); `verify --strict` is the only path to exit 5; `update`/`generate` are the only commands that may exit 6 or 7.
- `status` never fails for missing knowledge; it reports what needs work. `verify` is the CI-facing check; `status` is the human-facing one.
