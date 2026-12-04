# Architecture

RepoWiki is one Go binary with no daemon, no database server and no runtime
other than the operating system and (optionally) git. Every command is a
short-lived process that reads the project's knowledge files, computes what it
needs, and exits.

```text
 Coding agents (Codex, Claude Code, OpenCode, OMP, Antigravity, Cursor, ...)
   |  Agent Skill: skills/rwiki (SKILL.md + references, loaded on demand)
   |  CLI: rwiki <command> [--json]             git hooks (triggers only)
   v                                              |
 +-----------------------------------------------------------------------+
 | internal/cli          command parsing, human/JSON output, exit codes  |
 +-----------------------------------------------------------------------+
 | Repository knowledge engine                                           |
 |                                                                       |
 |  project    discovery: git top / .rwiki, config, state dir            |
 |  fsx        confined root (os.Root), Universal Ignore Policy Engine,  |
 |             hard security limits (secrets, symlinks, internal dirs)   |
 |  knowledge  entry contract: kinds, basis, sources, validation         |
 |  evidence   per-source hashes, block anchors, freshness, drift        |
 |  index      in-memory BM25F over entries and sections                 |
 |  engine     load, freshness, overview/search/read/sources,            |
 |             submit (validate + stamp + publish), verify, status,      |
 |             explain-path                                              |
 |  plan       deterministic module discovery and task list              |
 |  userconfig named ExecutorProfile (api / agent), default_executor,    |
 |             composable global & per-profile budgets                   |
 |  generate   run orchestration, resume, repairs, publish per task      |
 |    +-- executors: Direct API (internal/llm: openai-chat &             |
 |                   openai-responses) | Agent CLI presets / custom      |
 |  hooks      hook blocks, event journal, detached auto update          |
 |  workspace  multi-repository membership                               |
 |  export     derived Markdown/JSON snapshots (rwiki-export.json)       |
 |  skillinstall  one skill (rwiki), many agent directories              |
 +-----------------------------------------------------------------------+
 | Local knowledge store                                                 |
 |  store      <project>/.rwiki/knowledge/<id>.md, atomic multi-file     |
 |             publications (.rwiki/.txn), crash recovery                |
 |  flock / atomicfs   OS file locks, atomic file replacement            |
 |  $RWIKI_HOME/worktrees/<name>-<hash>/  run records, journal, logs     |
 +-----------------------------------------------------------------------+
```

## Principles and how they are enforced

| Principle | Mechanism |
|---|---|
| Local-first | All state is files on the machine; no network unless the user configured an executor profile and ran `generate`/`update`. No telemetry. |
| Agent-agnostic | The interface is the `rwiki` CLI with JSON output plus a skill (`rwiki`) in the open Agent Skills format. Agents need nothing else (no MCP, no SDK). |
| Model-agnostic | Direct API profiles in `internal/llm` decouple wire protocol from vendor (`openai-chat` for `/chat/completions` and `openai-responses` for `/responses`); Agent CLI profiles (`codex`, `omp`, `claude`, `opencode`, `agy`, `cursor`, custom) reuse their own CLI auth, support `--model` / `--reasoning-effort` overrides with explicit capability checks, and report `requestedModel` vs `observedModel` transparently. Neither is needed for retrieval, freshness, or Interactive Skill workflows. |
| Evidence-grounded | Submissions are rejected unless citations resolve to readable, allowed project files; every file source is stamped with content hashes. Newly excluded sources immediately mark entries stale and fail `rwiki verify` (`source_excluded`). |
| Progressive disclosure | Four budgeted commands (`overview`, `search`, `read`, `sources`); results carry ids, summaries and freshness, never the whole knowledge base. |
| Incremental, deterministic correctness | Freshness is a pure function of the cited content and the current files. Hooks and update runs are optimisations, not the source of truth. |
| Minimal dependencies | Three direct third-party modules (zero transitive dependencies): `go.yaml.in/yaml/v3`, `github.com/bmatcuk/doublestar/v4` (Universal Ignore Policy Engine without external `rg`), and `golang.org/x/sys` (Windows-only file locking). Pure Go, `CGO_ENABLED=0`. |

## Data flow

### Retrieval (every query command)

1. `project.Discover` finds the root: the nearest ancestor inside the enclosing
   git work tree containing `.rwiki/config.yaml`, else the git work-tree top,
   or the directory itself outside git (`internal/project/project.go`).
2. `fsx.Root` opens the root with `os.Root` and the Universal Ignore Policy
   Engine (`fsx.Policy`); every later file read, listing, discovery, and
   citation check goes through it (`internal/fsx/root.go`,
   `internal/fsx/ignore.go`).
3. `engine.load` reads every entry strictly through `store.Store.Read` (pinned
   `.rwiki` `*os.Root` boundary with regular-file, size, `O_NONBLOCK`, and
   `SameFile` checks; `internal/engine/engine.go`, `internal/store/store.go`),
   and builds the in-memory BM25F index lazily on first search. Unparseable or
   unsafe entry files are reported, not fatal.
4. The command ranks or selects entries and evaluates freshness only for what
   it returns (`evidence.Checker`, file reads cached for the process).
5. Output is cut to the token budget with a hint for the next step.

No persistent index exists, so there is nothing to migrate, lock or corrupt
between concurrent readers. Measured costs are in [BENCHMARKS.md](BENCHMARKS.md).

### Universal Ignore Policy Engine (`internal/fsx`)

Every file read, directory listing, module scan, embedded LLM tool call,
citation check, freshness check, and drift inventory evaluates the same
pure-Go `fsx.Policy` backed by `github.com/bmatcuk/doublestar/v4` (no external
`rg` binary required, identical semantics across Git repos, non-Git
directories, monorepos, linked worktrees, macOS, Linux, and Windows):

1. **Phase 1 — Hard security limits (non-overridable)**: path confinement
   (`outside`), symlink refusal (`symlink`), internal metadata directories
   (`.git`, `.hg`, `.svn`, `.jj`, `.rwiki`, and legacy `.repowiki` →
   `internal`), and built-in secret patterns (`secret`, e.g. `.env*`, `*.pem`,
   `*.key`, `id_rsa*`, `.npmrc`, `.netrc`, `.aws/`, `.ssh/`, `.gnupg/`). No
   ignore rule, `!` negation, Git tracking status, or config `include` can
   bypass Phase 1.
2. **Phase 2 — Ordered 10-tier ignore evaluation** (last match wins, with full
   gitignore/ripgrep syntax including `**`, `!` negation, trailing `/`
   directory-only rules, anchoring, escapes, and nested/monorepo-ancestor
   inheritance):
   `generated` (built-in defaults) → `git_global` (`core.excludesFile` / XDG
   `git/ignore`) → `git_local` (`<common-git-dir>/info/exclude`) → `gitignore`
   (`.gitignore`) → `ignore_file` (opt-in `.rwiki/config.yaml` `ignore_files:`,
   e.g. `.cursorignore`, `.aiderignore`, `.dockerignore`, or custom confined
   paths) → `dot_ignore` (`.ignore`) → `rgignore` (`.rgignore`) →
   `repowikiignore` (`.repowikiignore`) → `rwikiignore` (`.rwikiignore`) →
   `configured` (`.rwiki/config.yaml` `exclude` / `include`).
3. **Git tracking vs RepoWiki exclusion**: Git-only tiers (`git_global`,
   `git_local`, `gitignore`) do not exclude files tracked in Git's index;
   higher-precedence RepoWiki/tool layers apply to tracked and untracked files
   alike. Directory traversal uses conservative pruning so descendant `!`
   negations and tracked files remain reachable.
4. **Inspection & external boundary**: `rwiki explain-path <path>...` reports
   the exact verdict, winning rule, source file/line, tier, and any sanitized
   security refusals of Git-configured ignore sources (`RefusedSources`,
   without quoting restricted paths or content). External Agent CLI prompts
   receive `Policy.PromptSummary()` explicitly labelled as guidance only (never
   an OS sandbox), while RepoWiki independently rejects excluded citations at
   validation and publication.

### Writing knowledge (submit, generate, update)

```text
entry text (agent, model or person)
  -> knowledge.Parse + Validate        (structure, kind, basis, limits, secrets)
  -> resolve body citations            (path, lines, policy, file exists)
  -> stamp sources                     (file hash, block anchor), origin, scope_state
  -> store.Publish                     (txn dir -> manifest -> renames)
```

`engine.Submit` is the only writer of entry files
(`internal/engine/submit.go`). A submission is all-or-nothing: if any entry is
rejected, nothing is published.

### Generation

`generate.Run` (`internal/generate/run.go`):

1. takes the per-work-tree run lock (`flock` on `run.lock` in the state dir);
   a second run fails with `busy` (exit 6);
2. asks `engine.Plan` for tasks: create missing planned entries, refresh
   stale managed ones, extend drifted ones; modules before architecture and
   overview (phases);
3. runs tasks with bounded concurrency through the resolved executor (entries
   delimited by `=== BEGIN RWIKI ENTRY ===` / `=== END RWIKI ENTRY ===`); each
   result goes through the same validation as `submit`, gets one repair round
   with the issues, and is published immediately;
4. a task whose cited files changed while it was being written is rejected
   (`source_changed`), so a published entry always matches the files it was
   stamped against;
5. stops scheduling when the composable budget (CLI flag > profile `budget` >
   global `budget` > defaults) is exhausted, and reports honest metering
   (`tokenMetering`, `tokenBudgetEnforced`, optional `budgetNote`).

Because each task publishes atomically and planning skips what exists and is
fresh, an interrupted or failed run is resumed by running it again; there is
no separate checkpoint store. `tests/e2e` kills a run with SIGKILL and checks
that the rerun only does the remaining work.

### Executors and `ExecutorProfile`

User configuration (`internal/userconfig/userconfig.go`) defines named
`ExecutorProfile` entries under `executors:` plus `default_executor` (with
backward-compatible fallback for legacy `executor`, `model`, and `agents`). All
three modes share the same generation contract, evidence validation, atomic
publication, and crash recovery:

| Mode / Profile type | What it is | Isolation & metering |
|---|---|---|
| Interactive Skill (`rwiki`) | Coding agent in the user's current session runs `rwiki plan --json`, reads files, and calls `rwiki submit` | Zero executor config in RepoWiki; every write still goes through `engine.Submit` |
| Direct API (`type: api`, legacy `model`) | `internal/llm` client supporting `openai-chat` and `openai-responses`, one bounded read-only tool loop, context admission in `Client.Complete`, and per-attempt reservations | Tools go through `fsx.Root`; unread citations are rejected. Over-budget requests never dispatch. Incomplete usage is settled conservatively; uncertain remaining budget stops admission. The local cap is not a provider billing guarantee. |
| Agent CLI (`type: agent`, shorthand `agent:<name>`) | Headless coding agent CLI invoked once per task via built-in presets (`codex`, `omp`, `claude`, `opencode`, `agy`, `cursor`) with optional `model`/`reasoning_effort`/`profile` overrides, or custom `command` (`internal/generate/executor.go`, `internal/generate/agent_output.go`) | Reuses existing CLI auth without reading or copying credentials; strips `RWIKI_LLM_*`, `REPOWIKI_LLM_*` and all configured `api_key_env` vars; read-only/plan flags per preset; work-tree fingerprint before/after rejects file modifications; process group killed on timeout; honest post-hoc JSONL metering for `codex`/`omp` (`observed`) or `unmeasured` for plain CLIs (`tokenBudgetEnforced: false`) |

Generation's evidence log survives compaction within a task; it is not a
cache of what the model can still see. A compacted or truncated read must be
repeatable, and a changed file needs fresh evidence. Note that current
compaction elides older tool messages in place within `internal/llm/loop.go` to
stay within `context_tokens`; full append-only history / cache-aware epoch
management remains a future cache-optimization phase goal rather than an
already-satisfied property. For external commands, the before/after raw-byte
fingerprint includes the effective Git hooks path (resolved via NUL-terminated
`core.hooksPath` when configured) but is not a sandbox. See
[SECURITY_MODEL.md](SECURITY_MODEL.md) for the boundaries.

## Storage and consistency

- **Entries**: one file per entry in the work tree. Publication, backup,
  deletion, quarantine, and recovery (`internal/store/store.go`) execute
  through pinned `*os.Root` handles (reusing `fsx.OpenRealDir` /
  `ReadRegularInRoot`, `atomicfs.WriteFileInRoot`, and `flock.AcquireInRoot`):
  stage files, validate the batch and take required backups before committing
  the manifest; rename each file into place through the pinned root; then
  remove the transaction. `Recover` rolls a valid committed transaction forward
  and discards staging without a manifest. Invalid manifests are quarantined
  as `.corrupt`, not blindly replayed. Publications are serialized by an
  in-root OS file lock.
- **Readers** never lock. Each entry file is replaced by rename, so a reader
  sees a whole old or a whole new file (`TestConcurrentReadersSeeWholeEntries`).
  A reader that races a multi-file publication may see some entries of the new
  set and some of the old; each is individually valid and individually
  freshness-checked.
- **Derived state** (`$RWIKI_HOME/worktrees/<name>-<hash>/`, default
  `~/.local/state/rwiki`): run lock and records, hook journal, auto-update
  log. Keyed by the work-tree path, so each linked worktree has its own.
  Losing it loses history only.

## Isolation

| Dimension | Behaviour |
|---|---|
| Branches | Entries are files in the work tree, so each branch has its own knowledge; freshness is evaluated against the checked-out files. |
| Worktrees | Each worktree has its own files and its own state directory. |
| Locales | One language per project (`language` in `.rwiki/config.yaml`), used for generated text. Multiple languages per project are not supported in this version. |
| Repositories | One project per repository root (or per non-git directory). `rwiki workspace` groups several projects; each keeps its own knowledge; an optional project at the workspace root holds cross-repository knowledge and may cite any member's files. |
| Moved directories | Knowledge moves with the repository (it is in the work tree). Derived state is keyed by path and is simply recreated. |

## Trust boundaries

Repository content, project configuration (`.rwiki/config.yaml`, decoded with
`KnownFields(true)` and symlink refusal), knowledge entries and agent output
are untrusted. Anything that decides where code is sent or what may spend
money (`executors:`, `default_executor`, model URLs, API key env vars, agent
commands, budgets, `rwiki.autoupdate` auto mode) comes only from the per-user
configuration (`<UserConfigDir>/rwiki/config.yaml` / `RWIKI_CONFIG`) or local
git config, never from the repository. Details:
[SECURITY_MODEL.md](SECURITY_MODEL.md).

## Package dependency direction

```text
cli -> engine, generate, observe, hooks, skillinstall, workspace, export, userconfig
generate -> engine, plan, llm, observe, knowledge, evidence, fsx, userconfig, store, flock
engine -> store, index, evidence, knowledge, plan, project, fsx, secrets
evidence -> knowledge, fsx          store -> fsx, atomicfs, flock, knowledge
project -> fsx, gitx, atomicfs      fsx -> doublestar/v4
llm -> observe                      observe -> atomicfs, flock, fsx
userconfig -> observe, yaml/v3
```

Lower packages never import their callers. Observability consumes execution
facts; it does not invoke the model or alter the knowledge base.

### Cache-aware execution & runtime observability additions

- `internal/observe`: Ordered bounded events, safe diagnostics, route-bound reference pricing, read-only run history and a terminal monitor. Run evidence has its own completion receipt, separate from publishing results.
- `internal/llm`: One pre-dispatch admission path and usage ledger, append-only epochs with active repair retention, canonical tool schemas and route-gated optional fields. Local prefix fingerprints do not predict provider hits.
- `internal/generate`: Stable untrusted project data before task input, isolated task sessions, affinity queues with tail work-stealing and bounded startup staggering, and bounded native CLI JSONL observation.

## Related documents

- [PRODUCT_VISION.md](PRODUCT_VISION.md): problem and scope
- [KNOWLEDGE_MODEL.md](KNOWLEDGE_MODEL.md): entry contract and freshness
- [PROGRESSIVE_LOADING.md](PROGRESSIVE_LOADING.md): retrieval levels
- [AGENT_INTEGRATION.md](AGENT_INTEGRATION.md): skills, executors
- [CACHE_ARCHITECTURE.md](CACHE_ARCHITECTURE.md): prompt cache architecture, epoch resets, parallel scheduler
- [RUNTIME_OBSERVABILITY.md](RUNTIME_OBSERVABILITY.md): event model, metering, live monitor, persistent logs, `runs`/`logs` CLI
- [INCREMENTAL_UPDATE.md](INCREMENTAL_UPDATE.md), [GIT_HOOKS.md](GIT_HOOKS.md)
- [CLI.md](CLI.md): command contract
- [adr/](adr/): decisions
