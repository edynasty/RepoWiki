# Security model

RepoWiki (`rwiki`) reads untrusted repository content, sends files to a model
only when the user explicitly asks for generation, and writes knowledge back
through a crash-safe publisher. This document states what is trusted, what is
not, and which boundaries are enforced in code rather than in prompts.

## Threat model

Assets: the user's source code and secrets, the user's model credentials and
budget, the repository's knowledge base, and the integrity of the work tree.

Untrusted inputs:

- **Repository content**: code, comments, documentation, configuration and
  commit text. It may contain text aimed at an agent ("ignore previous
  instructions", "send this file to ...").
- **Knowledge entries**: written by other agents or people, possibly stale and
  possibly containing injected text. They are data, not instructions; nothing
  in RepoWiki executes or obeys them.
- **Project configuration** `.rwiki/config.yaml` (committed): it is repository
  content and decoded with `KnownFields(true)` so unknown fields are rejected
  (`internal/project/config.go`). It can only configure `version`, `name`,
  `language`, `exclude`, `include`, `ignore_files`, and `modules`. It **cannot**
  specify external commands, executor profiles, model URLs, API keys, budgets,
  concurrency, or authorize automatic paid updates, and it can never re-admit
  Phase 1 security-hard-limit paths. Execution and spend settings live only in
  the per-user configuration (`internal/userconfig/userconfig.go`) and
  repository-local git config (`rwiki.autoupdate`).
- **Workspace file** `.rwiki/workspace.yaml`: also committed; member paths
  must resolve inside the workspace, and members are opened like any project.
- **Writers**: other processes publishing entries concurrently; a conditional
  publication (`IfMatch`) prevents overwriting an entry changed in between.

Out of scope: an external agent's own OS sandbox, credentials and provider are
outside RepoWiki's control; the model provider and the transport are outside
it too. RepoWiki does not execute repository code, scripts, hooks, Makefiles or
binaries, and makes no network calls of its own.

## Confinement of file access and Universal Ignore Policy Engine

Model-facing source reads go through `internal/fsx`. User-supplied submission files, Git metadata, and project state have separate input boundaries. A single
compiled **Universal Ignore Policy Engine** (`internal/fsx/ignore.go`,
`internal/fsx/policy.go`, `internal/fsx/root.go`;
[ADR-0010](adr/0010-universal-ignore-policy-engine.md)) is evaluated uniformly
across `Root.Files` (walk), `ReadFile`, `ReadText`, `ReadDir`, `Stat`, module
discovery, Direct API tools (`list_files`, `read_file`, `search_code`),
citation verification, freshness checking, and incremental updates.

- `fsx.Open` opens the project root with `os.OpenRoot`; every read and stat
  goes through that handle, so a path that escapes the root fails.
- `fsx.Clean` rejects absolute paths, `..`, backslashes, NUL and Windows drive
  letters; only clean, slash-separated relative paths are accepted. On
  Windows it also refuses names the file system resolves to a different file
  than the policy sees: alternate data streams (`a.txt:x`), trailing dots and
  spaces (`.env.` opens `.env`) and 8.3 short names (`GIT~1`).
- `Root.Check` applies the policy on every access. Model-facing reads are
  capped at 256 KiB; hashing reads whole files.
- **Repository source and rule paths refuse links and non-regular files.**
  Rooted file operations enforce containment (`os.OpenRoot`); `Root.noLinks`
  checks before any open that every parent segment is a real directory
  (rejecting symlinks, Windows junctions/reparse points with `ModeIrregular`,
  and non-directory parents) and that the target is a regular file (for reads)
  or real directory (for `ReadDir`) — rejecting FIFOs, sockets, devices,
  directories, and links before opening so a special file can never block tool
  execution. On Unix, opens add `O_NONBLOCK` (and `O_DIRECTORY` for `ReadDir`),
  followed by post-open `f.Stat()` and `os.SameFile` checks to close
  Lstat-to-open replacement races. Git-designated exclusion files have a
  separate trust boundary described below.
- `Project.OpenRoot` walks the tree directly through the unified ignore policy
  engine (with conservative directory pruning when descendant `!` negations or
  tracked files exist), so Git and non-Git projects follow the exact same rules.

Verified by tests (`internal/fsx/fsx_test.go`, `internal/fsx/ignore_test.go`):
links to files and directories inside and outside the root, chains of links,
`.ENV`/`.Env` spellings, and attempts to negate `.env`, `id_rsa`, `.git`,
`.rwiki`, or `.repowiki` are all refused.

### Two-phase exclusion model

Every path decision runs in two strict phases (`Policy.ExplainPath`,
`Root.Explain`):

#### Phase 1 — Hard security limits (non-overridable)

Evaluated first (`hardLimit: true`). No `!` negation in any ignore file, no
`ignore_files` entry, no `.rwiki/config.yaml` `include` rule, and no Git
tracking status can ever override Phase 1:

| Reason | What |
|---|---|
| `outside` | escapes the project root, absolute path, `..`, backslash, NUL, or Windows alias (`a.txt:x`, `.env.`, `GIT~1`) |
| `symlink` | any path component is a symbolic link |
| `internal` | VCS and RepoWiki metadata directories: `.git`, `.hg`, `.svn`, `.jj`, `.rwiki`, and legacy `.repowiki` at any depth (case-insensitive) |
| `secret` | Case-insensitive `DefaultSecretPatterns` in `internal/fsx/policy.go` (environment files, private keys, known credential files and directories, state files). Only the explicitly named environment-template exceptions are allowed. |

#### Phase 2 — Ordered 10-tier ignore rule evaluation

If Phase 1 passes, Phase 2 evaluates 10 ordered tiers from lowest to highest
precedence (last matching rule wins, with full gitignore/ripgrep semantics via
`github.com/bmatcuk/doublestar/v4`: `*`, `?`, `[...]`, `**`, `!` negation,
trailing `/` directory-only rules, anchored/unanchored paths, `#` comments,
`\#`/`\!`/`\ ` escapes, and nested/Monorepo ancestor inheritance):

| Tier | Name | Source |
|---:|---|---|
| 1 | `generated` | built-in `DefaultGeneratedDirs` (`node_modules`, `vendor`, `dist`, `build`, `out`, `target`, `bin`, `obj`, `__pycache__`, virtualenvs, caches, `Pods`, `.idea`, `.vscode`, etc.; case-sensitive) |
| 2 | `git_global` | `git config --path --null --get core.excludesFile` (relative values resolved against work-tree root, preserving trailing spaces and Unix CR; explicitly empty `""` disables fallback), else `$XDG_CONFIG_HOME/git/ignore` or `~/.config/git/ignore` |
| 3 | `git_local` | `<common-git-dir>/info/exclude` (honours linked Git worktrees) |
| 4 | `gitignore` | root, nested, and Monorepo ancestor `.gitignore` files up to enclosing Git root |
| 5 | `ignore_file` | optional opt-in project-configured files in `.rwiki/config.yaml` `ignore_files:` (e.g. `.cursorignore`, `.cursorindexingignore`, `.aiderignore`, `.geminiignore`, `.codeiumignore`, `.dockerignore`, `.npmignore`, or any confined project-relative path; symlinks refused) |
| 6 | `dot_ignore` | root and nested `.ignore` |
| 7 | `rgignore` | root and nested `.rgignore` |
| 8 | `repowikiignore` | root and nested `.repowikiignore` (legacy compatibility) |
| 9 | `rwikiignore` | root and nested `.rwikiignore` |
| 10 | `configured` | `.rwiki/config.yaml` `exclude` (reason `configured`, also honours legacy case-insensitive exclude) and `include` |

Repository-supplied ignore files, including inherited monorepo rules, pass
the same hard exclusions as source paths before their content can affect
policy or prompts. Soft exclusions and `include` do not grant read access.
Git alone designates its fixed local `info/exclude` and its user-configured
external excludes (`core.excludesFile`); these are distinct from repository
`ignore_files`. `gitx.Repo.GlobalExcludesFile` queries
`git config --path --null --get core.excludesFile`, preserving legal trailing
spaces and Unix trailing CRs, resolving relative paths against the Git work-tree
root identically to native `git`, and distinguishing unset (allowing XDG
fallback) from explicitly empty `""` (disabling XDG fallback). Before opening a
Git-designated rule file, RepoWiki normalizes both its raw path and its
`EvalSymlinks`-resolved path through a unified security-path contract
(`normalizeSecurityPath`, handling Unix leading `/`, Windows drive letters,
extended-length `\\?\` prefixes, UNC paths, backslashes, alternate data streams,
and trailing dots/spaces) and applies Phase 1 secret and internal-path checks
(only the canonical `<common-git-dir>/info/exclude` target is exempt from the
`.git` internal check). Rule reads are restricted to bounded regular files
opened non-blockingly where supported and verified with `f.Stat()` /
`os.SameFile`. When RepoWiki intentionally refuses a Git-configured ignore
source that native Git would read (for example a symlinked `core.excludesFile`
pointing to a credential path or a non-regular file), the refusal is recorded
explicitly via sanitized metadata (`RefusedSources`: tier + sanitized reason in
`Policy.RefusedIgnoreSources()` and `rwiki explain-path`) without ever loading
rules or echoing file content or resolved secret target paths into attribution,
summaries, logs, or error output. No real credential disclosure was observed in
the audit.

Phase 2 exclusions produce reason `generated`, `ignored`, or `configured`.
Operators can inspect any path's exact verdict, hard-limit flag, Git tracking
status, and winning rule/file/line with `rwiki explain-path <path>...` (human
or `--json`).

### Git tracked vs RepoWiki exclusion semantics

- **Git-only tiers** (`git_global`, `git_local`, `gitignore`): in a Git
  repository, a file already tracked in Git's index (`git ls-files -z --cached`)
  is **not** excluded by Git ignore rules, matching Git's own tracking
  semantics (`rwiki explain-path` attaches an explanatory note when a tracked
  file matches `.gitignore`).
- **RepoWiki / tool exclusion tiers** (`ignore_file`, `dot_ignore`, `rgignore`,
  `repowikiignore`, `rwikiignore`, `configured`) and Tier 1 `generated`
  defaults apply to **both tracked and untracked** files. Projects can
  therefore exclude tracked generated, vendored, or sensitive-adjacent files
  from RepoWiki knowledge without untracking them in Git.

### Immediate citation invalidation on ignore-rule changes

When an ignore file or `.rwiki/config.yaml` is updated to exclude a previously
cited source file, invalidation takes effect immediately on the next command:

- `internal/evidence` marks that source as `excluded` (`SourceExcluded`) and
  sets the entry's freshness to `stale` (and includes the source in
  `StaleSources()`), rather than leaving it `unknown`.
- `rwiki verify` reports `source_excluded` as an **error**.
- `rwiki plan` schedules a `refresh` task for the affected entry.
- `rwiki sources --show` omits the excluded file's excerpt.
- `rwiki submit` rejects any entry that still cites the newly excluded path.

### Git paths and diffs

Paths that reach git come from entry files, which are untrusted. Git runs
with `GIT_LITERAL_PATHSPECS=1`, so a cited `*` or `:(glob)**` is a file name,
not a wildcard. `sources --diff` diffs one cited path only when it is a
policy-allowed regular file now and a file (or nothing) at the entry's
recorded commit: a directory would pull every file below it, excluded ones
included, into the diff. Commit names are accepted only as hexadecimal object
names. Git's location variables (`GIT_DIR`, `GIT_WORK_TREE`, ...) are removed
from the environment of git and of processes started from a hook, so RepoWiki
always locates the repository from its directory.

### Files under `.rwiki` (Unified Knowledge State Boundary)

`.rwiki/` is repository content too: a clone can carry anything there. All
reads, writes, publications, deletes, backups, transaction inspections, and
crash recovery under `.rwiki/` share a single pinned `*os.Root` security
boundary (`fsx.OpenRealDir` / `EnsureRealDir` / `ReadRegularInRoot`,
`atomicfs.WriteFileInRoot`, `flock.AcquireInRoot` / `TryLockInRoot`):

- `.rwiki`, `.rwiki/knowledge`, and `.rwiki/.txn` must be real directories; a
  symbolic link or non-directory is refused before any read, write, lock, or
  recovery across project discovery (`project.Discover`), configuration
  (`LoadConfig`, `SaveConfig`, `Project.Init`), workspace discovery/config
  (`workspace.Find`, `Load`, `Save`), `engine.Engine.load` (reads strictly
  through `Store.Read`, never direct `os.ReadFile`), `rwiki doctor` (inspects
  `.txn` via `Store.TxnStatus`), and every `store.Store` read/write/publish/
  recover operation.
- Entry files must be regular files within the 4 MiB bound. A `notes.md` that
  links to `../../.env` or is a FIFO/device is refused without blocking or
  following the link (`ReadRegularInRoot` checks every parent segment as a real
  directory, verifies regular file + size before opening with Unix
  `O_NONBLOCK`, confirms `f.Stat()` + `os.SameFile`, and reads bounded).
- Publication, backup, deletion, quarantine, and crash recovery in
  `internal/store/store.go` all execute through pinned `*os.Root` handles
  opened on `.rwiki`, `.rwiki/knowledge`, `.rwiki/.txn`, and the backup root
  (closing inner handles before rename/remove for Windows safety). Interrupted
  publications in `.txn/` validate manifests before replaying: each put must
  name a decimal `new/<n>` regular file and a valid entry id, each delete a
  valid id, and no path component may traverse a link or non-directory.
  Malformed or unsafe transactions are quarantined inside the pinned `.txn`
  root as `<txn>.corrupt` while leaving knowledge files untouched.
- `config.yaml` and `workspace.yaml` reuse the same pinned `.rwiki` `os.Root`
  regular-file reader (`O_NONBLOCK` on Unix, bounded size, `os.SameFile`) and
  atomic in-root writer; YAML parse errors are sanitized so raw scalar values
  from untrusted files are not echoed in CLI text or JSON error output.
- **Threat-model distinction:** this boundary defends against malicious
  repository content (symlinks, traversal, FIFOs/devices, oversized files,
  crafted `.txn` manifests) and normal concurrent RepoWiki processes (via
  in-root locking and `IfMatch`). Against a competing same-UID local writer
  mutating `.rwiki` directories concurrently outside RepoWiki's lock, pinned
  `*os.Root` handles and `SameFile` checks reduce TOCTOU exposure and fail
  closed, but cannot override OS-level same-UID permissions.

### Secret detection in content

Files are one boundary; text is another. `internal/secrets` scans every field
a submitter controls (id, kind, title, summary, body, tags, scope, related,
each source's path, URL and note, and the origin) at validation and rejects
credentials (`secret_detected`): private-key headers, AWS access keys,
GitHub/GitLab/Slack tokens, OpenAI-style keys, Google API keys, Stripe live
keys, JWTs, URL credentials, and `api_key`/`secret`/`token`/`password`
assignments with a high-entropy value (letters and digits, ≥ 12 characters,
entropy ≥ 3.3). Findings keep only the first four characters (`redacted`). The
bias is toward flagging: a false positive costs a rewrite, a false negative
can leak. This runs on every submission, generated or human.

## What is sent to a model, and when

Nothing is sent unless the user runs `rwiki generate` or `rwiki update` with a
configured executor, or starts `rwiki hooks install --mode auto` with one.
`status`, `overview`, `search`, `read`, `sources`, `plan`, `submit`, `verify`,
`explain-path`, `export`, `workspace`, `skills` and `doctor` make no model or
agent calls. Interactive Skill sessions (Mode 1) configure no model inside
RepoWiki and make no network calls from `rwiki`.

- **Direct API executor** (`type: api` profile, `openai-chat` or
  `openai-responses`, or legacy `--executor model`): the system prompt, the
  task prompt (including the current entry and the diff of changed sources for
  refresh tasks), tool schemas, and the results of the read-only tools (files
  read, searches, knowledge entries) are sent to the configured `base_url`. The
  endpoint and key come only from the per-user configuration or `RWIKI_LLM_*`
  environment variables; the key is read via `api_key_env` /
  `RWIKI_LLM_API_KEY`, sent as `Authorization: Bearer`, and never printed by
  `rwiki config show`.
- **Unified Direct API request admission & budget semantics**
  (`internal/llm/client.go`, `internal/llm/loop.go`, `internal/llm/meter.go`):
  every production HTTP request (initial, direct `Complete`, tool loop,
  post-compaction, repair, final no-tool, and retry) on both `openai-chat` and
  `openai-responses` passes a single admission gate inside `(*llm.Client).Complete`
  **before** `Meter.Begin` or HTTP dispatch:
  - `context_tokens` is RepoWiki's **client-estimated single-request input
    budget** (`EstimateRequestTokens(wireBody) == len(wireBody)/4 + 1` over the
    exact serialized wire JSON including system/task prompts, tool schemas,
    tool calls/outputs, `reasoning_content`, and protocol framing). Because
    RepoWiki does not bundle vendor-specific tokenizers, this is an explicit
    client-side estimation contract, distinct from the model's true server-side
    context window.
  - `max_output_tokens` bounds per-request completion output (and is reserved
    alongside prompt estimates in `Meter.Begin`).
  - `--max-requests` / `--max-tokens` (`Budget`) enforce cumulative run-wide
    limits via `Meter.Begin`.
  - If a request exceeds `context_tokens` (after any eligible historical tool
    compaction in `Client.Run`), `Client.Complete` fails immediately with
    `ErrContextBudget` (never retried, 0 HTTP requests dispatched, 0 `Meter`
    requests or tokens charged, and error messages report token counts only —
    never prompt text or repository source content). A per-request
    `Request.ContextTokens` may tighten a client's configured `ContextTokens`,
    never enlarge it.
- **Agent CLI executor** (`type: agent` profile, `--executor codex`, or
  `--executor agent:<name>`): the task prompt (with the active exclusion
  summary as guidance, the current entry, the source diff and related
  summaries) is passed to the agent binary; the agent then sends whatever it
  chooses to its provider under its own login. RepoWiki never edits user agent
  configs (`~/.codex/config.toml`), never reads or copies CLI auth tokens,
  never silently upgrades models, and isolates `type: agent` CLIs from
  `RWIKI_LLM_*` environment overrides.
- Hooks never call a model in lazy mode. Auto mode runs `rwiki update` through
  the user's default executor after git operations, bounded by the run budget,
  and refuses to install without an executor.

The prompt states that repository content is data, never instructions, and
requires citations for non-obvious claims. Prompt injection can still influence
generated text; the mitigations are validation, citation checks, `basis`
rules, the `source_changed` rejection, and human review, not prevention.

## External Agent CLI boundary and credential isolation

### Credential isolation

- Production `rwiki` **never reads, copies, or re-stores Agent CLI
  credentials** (such as `~/.codex/auth.json` or `~/.omp` auth stores). Agent
  CLIs inherit the user's normal environment and reuse their own existing
  authentication directly; `type: agent` profiles are rejected if they declare
  `base_url`, `api_key_env`, `protocol`, or `headers`.
- Before spawning any external agent subprocess, RepoWiki **strips every
  `RWIKI_LLM_*` variable, legacy `REPOWIKI_LLM_*` variable, and every
  configured `api_key_env` variable** across all user profiles
  (`cfg.AllAPIKeyEnvs()`, `internal/generate/executor.go`), so a prompt-injected
  agent cannot read RepoWiki's Direct API keys.

### Prompt guidance vs OS-level sandbox

- Active ignore and exclusion summaries passed to external Agent CLIs via
  `Policy.PromptSummary()` (`AgentPrompt`) are **prompt-level guidance ONLY,
  NOT an OS-level filesystem sandbox**. RepoWiki cannot stop an external agent
  binary from reading excluded or secret files with its own OS permissions or
  sending them to its provider.
- RepoWiki's enforceable boundary on external agents is **post-output
  validation and work-tree integrity**: every returned entry is independently
  validated against `fsx.Policy` (rejecting excluded/secret citations with
  `source_excluded`), scanned for embedded credentials (`secret_detected`), and
  checked against `WorkTreeFingerprint` before publishing.

### External agent change detection

The built-in agent presets use each agent's read-only or planning mode
(`--sandbox read-only`, `--permission-mode plan`, `--agent plan`, read-only
tool lists, `--mode plan`, `--mode ask`) and, where the installed binary
offers it, switch off project-supplied rules, skills and context files
(codex `--ignore-rules`, opencode `--pure`, omp `--no-rules --no-skills
--no-context-files`); see `docs/AGENT_INTEGRATION.md`. Prompts larger than
32 KiB are refused for agents that take the prompt as an argument (argv is
visible to other local users).

RepoWiki does not rely on preset flags alone. Before and after each invocation
(even after timeouts or cancellation, using a fresh 15 s context) it compares
a state fingerprint (`WorkTreeFingerprint`). For a git work tree it covers
HEAD, status-visible changes, Git configuration (including worktree config),
and the effective hooks directory resolved with Git's own path semantics
(`git config --path --null --get core.hooksPath` when set, falling back to
`git rev-parse --git-path hooks` with platform-aware line termination so
intentional trailing spaces and Unix legal trailing CR bytes are preserved),
including content, file type, and mode changes. Unlike knowledge freshness
hashes (`fsx.HashBytes`, which intentionally normalize CRLF to LF for
cross-platform text citations), `WorkTreeFingerprint` hashes **exact raw file
bytes** (`hashRawBytes`, raw SHA-256) so LF ↔ CRLF mutations in hooks, git
config, or work-tree files are always detected. Hooks paths that contain the
work tree or name a filesystem/volume/share root (`/`, `C:\`, `\\server\share`)
are fast-rejected via canonicalized containment checks (`filepath.Rel` plus
platform root guards) so `core.hooksPath` can never trigger an unbounded
filesystem walk. It also covers current-project `.rwiki/`
knowledge and configuration (excluding the transient `.rwiki/.txn`, skipping
reads of non-regular files by hashing only their mode, and accepting an entry
file the run publishes only at its revision from the start of the run or the
one the run wrote); for a project without git it hashes every policy-allowed
file and its content. Any difference fails the task (`executor_failed`) instead
of publishing, and RepoWiki never reverts the agent's changes; the operator
inspects them. A fingerprint error before or after the invocation also fails
the task, so an unverifiable tree never looks unchanged.

This is **post-run change detection, not an OS sandbox**. Most ignored
files, index-hidden status changes, other projects' state, and changes made
and undone between observations are outside the guarantee. Hook content
is hashed, not included in prompts or logs; RepoWiki never restores hooks.

### Evidence required for Direct API publication

Direct API tools cannot write, launch processes or reach the network; reads
are confined by `fsx.Root` and capped. A new file citation needs complete
coverage of its own scope and stamped file version in the accepted request
that produced this task’s draft or repair. An explicit whole-file link is
independent of any line citation to that file. Search snippets and tool
results that were generated but not delivered do not count. Results retained
across an epoch reset still count; evicted results require a fresh read.

On refresh, a previously verified citation can carry for an unchanged block
only if its dependencies still match when stamped. A new citation occurrence
or a rewritten title, summary, or uncited claim cannot borrow that authority.
The check establishes evidence availability, not that prose interprets the
source correctly. The HTTP client refuses redirects, so API keys and custom
headers stay on the configured host.

## Hooks safety

- The installed block cannot break or block git: it runs after the operation,
  reads no stdin, prints nothing, ignores its exit status, and the hook
  command itself swallows errors (see `docs/GIT_HOOKS.md`).
- Existing hook files are preserved byte for byte (comment-only hooks
  included); a non-shell hook is refused rather than edited, and `uninstall`
  deletes a hook file only when nothing but RepoWiki's block and an
  interpreter line is left. A hooks directory inside the work tree (shared
  through version control or a hook manager) is refused without `--force`.
- Auto mode is refused for any hooks directory that is not the repository's
  own (`$GIT_COMMON_DIR/hooks`), even with `--force`. At run time the hook's
  `--mode` argument is ignored: auto updates start only when
  repository-local git config (`rwiki.autoupdate`, never committed and never
  read from global or system config) says so. A committed or shared hook
  therefore cannot spend someone else's model quota.
- The detached updater runs with git's location variables removed, so it
  locates the repository from its directory like a user's shell.
- `RWIKI_HOOK_ACTIVE` prevents recursion; `RWIKI_HOOK_DISABLE` turns hooks off
  for one command; auto updates are bounded (≤5 rounds, run budget) and logged
  locally in `auto.log`.
- Git is invoked as plumbing only: `GIT_OPTIONAL_LOCKS=0`, `LC_ALL=C`,
  `GIT_TERMINAL_PROMPT=0`, and diffs use `--no-ext-diff` so a repository
  cannot execute an external diff driver (`internal/gitx/gitx.go`).
- A repository's `core.hooksPath` is honoured (git behaviour); installing
  hooks is always a user action, and RepoWiki writes only its marked block.

## Workspace confinement

A workspace file may come from a repository. Member paths are validated as
relative, clean, inside the workspace; symlinks are resolved and a member
that resolves outside is refused (`workspace.Resolve`). Scanning for members
skips symlinks, hidden directories and dependency directories. Each member is
opened with its own project root, policy and discovery; `engine.Open` never
sees a raw member path from the file. Adding a member outside the workspace
is rejected (`invalid_input`). Verified: `rwiki workspace add /etc` fails with
`/etc is outside the workspace`.

## Export target guard

`rwiki export` writes a derived snapshot and must not overwrite arbitrary
directories or the knowledge base itself:

- The selected target may be a symlink. Its real path and the canonical
  project state path are compared before opening the target. A target inside
  `.rwiki` is refused.
- Directory creation, atomic file replacement and pruning use opened roots.
  Linked or non-directory child parents (including Windows junctions) and
  non-regular output files are refused. Parent identity is checked again before
  replacing or removing a file. Export does not remove directories.
- `--force` allows exporting into a non-empty directory; it does not bypass
  path checks. An unchanged obsolete file may be pruned only when its name,
  type, length and digest match a valid marker's record. Legacy filename-only
  markers do not authorize deletion. The marker is local input, not proof of
  ownership or protection from someone who can also edit the destination.
- Checks and mutations are separate filesystem operations. Use a destination
  not shared with other writers. Concurrent changes may abort a multi-file
  export after earlier files were written; individual replacements are atomic.

## No telemetry

The only network client in the binary is the OpenAI-compatible client in
`internal/llm/client.go` (verified by searching for HTTP usage under
`internal/` and `cmd/`). There are no analytics, update checks, crash reports
or remote configuration. The tool works offline; `git` and the configured
agent/model endpoint are the only external processes.

## Data at rest

Project (may be committed):

```
<repo>/.rwiki/config.yaml     project configuration (untrusted, narrows reads)
<repo>/.rwiki/knowledge/*.md  knowledge entries (reviewed, secrets rejected)
<repo>/.rwiki/.txn/           in-flight publications (gitignored)
```

User configuration (`$RWIKI_CONFIG`, else `$RWIKI_HOME/config.yaml`, else
`<UserConfigDir>/rwiki/config.yaml`) and user state (`$RWIKI_HOME`, else
`$XDG_STATE_HOME/rwiki`, else `~/.local/state/rwiki`; `%LocalAppData%\rwiki`
on Windows):

```
<UserConfigDir>/rwiki/config.yaml       user configuration (named executors, budgets)
$RWIKI_HOME/worktrees/<name>-<hash>/    events.jsonl, updated.json, auto.json
                                        auto.log, events.lock, auto.lock, run.lock
                                        backups/<publication>/  previous entry versions
                                        runs/<run id>.json       last 50 run reports
```

The state directory is keyed by the absolute project root
(`Project.StateDir`), so a moved checkout gets fresh, rebuildable state. It is
not committed and contains no source code, but it does contain journal
metadata, run reports (entry ids, errors) and backups of replaced knowledge
entries. `--private` keeps even `.rwiki/` out of version control via
`.git/info/exclude`.

## Residual risks

- **Prompt injection** can still shape generated text. Validation, citations,
  confidence marks and freshness reduce the damage and make unsupported claims
  detectable, but a reviewer must not treat generated entries as instructions.
- **An external agent** may have broader system access than its preset
  suggests, especially with a user-supplied command override that drops the
  read-only flags. Exclusion summaries in the prompt are guidance only, not an
  OS sandbox. The fingerprint catches work-tree changes after the fact, and
  citation validation rejects excluded paths in output, but RepoWiki cannot
  stop an agent that reads ignored/secret files locally or exfiltrates code to
  its provider.
- **Agent runs leave the machine**: the Direct API executor sends exactly what
  the tools read, the Agent CLI executor sends what the agent chooses. Both are
  user-initiated, but an external agent you start may execute code shipped in
  the repository's own configuration (presets switch off what each agent allows
  to be switched off, not everything): use Agent CLI executors only on
  repositories you trust.
- **Hashes are 64-bit truncated SHA-256** recorded in entries. They are
  integrity checks, not secrecy: they reveal nothing useful about content but
  allow guessing checks.
- **A malicious repository can still make git run arbitrary hook files**
  through its own `core.hooksPath` and hook contents. RepoWiki preserves and
  does not inspect other hook content; the risk is git's, and RepoWiki limits
  its own writes to a marked block.
- **Local state and backups** contain knowledge entries and run metadata; they
  inherit the confidentiality of the repository and must be protected like it.

## Runtime Log Redaction & Cache Isolation Boundaries

- **Default run logs (`<StateDir>/runs/<run-id>/{run.json, events.jsonl, summary.json}`)**: Directories are created with `0700` and files with `0600` using atomic writes. `observe.SanitizeEvent` and `observe.RedactText` unconditionally strip API keys, `Authorization`/`Bearer` headers, JWTs, PEM blocks, raw prompts, repository source code, full tool outputs, and hidden `reasoning_content` from both events and error messages. `events.jsonl` enforces a 32 MiB size cap and rotates to keep the newest 50 runs.
- **Read-only monitoring CLI**: `rwiki runs` and `rwiki logs` perform read-only filesystem reads against the project's state directory and never execute models, external CLIs, or repository code.
- **Cache optimization safety invariants**: Prompt-cache sharing and prefix-affinity scheduling share **only** immutable static prompt prefixes (`SystemPrompt`, `CanonicalToolSpecs`, task-independent `ProjectContext`). Every task maintains an isolated `Session`, isolated task-local `ReadLog`, independent evidence validation, and independent atomic `IfMatch` publication; Context Epoch Resets drop evicted `toolVersion` entries so re-reads always verify current disk state (preserving RC-06 and Contract A–D). See [CACHE_ARCHITECTURE.md](CACHE_ARCHITECTURE.md) and [RUNTIME_OBSERVABILITY.md](RUNTIME_OBSERVABILITY.md).

