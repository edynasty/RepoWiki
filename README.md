# RepoWiki

**An agent-native repository knowledge engine.**

> A local-first repository knowledge engine that helps coding agents build,
> maintain, verify, and progressively load project knowledge.

Coding agents start every session knowing nothing about your project. They
re-read the same files, rediscover the same architecture and forget the
pitfalls they found yesterday. RepoWiki keeps what they (and you) learn as
small, typed, evidence-linked knowledge entries next to the code, serves them
in pieces sized for an agent's context, and tells the agent which pieces are
out of date because the code they cite has changed.

RepoWiki is a single Go binary (`rwiki`) with no runtime dependencies: no
database server, no vector store, no daemon, no Node or Python, no MCP server.
It is not a coding agent and not a documentation site generator. It works with
the agent you already use (Codex, Claude Code, OpenCode, OMP, Antigravity,
Cursor and others) through the `rwiki` CLI and one `rwiki` Agent Skill.

```text
 Coding agent ──skill──▶ rwiki CLI ──▶ knowledge engine ──▶ .rwiki/knowledge/*.md
 (any vendor)            overview       plan · validate       (Markdown + YAML,
                         search         stamp evidence         committed with
                         read           freshness              the code)
                         sources        BM25F search
                         explain-path   ignore policy
                         submit         atomic publish
                               ▲
           git hooks ──────────┘  record changes only; updates run elsewhere
```

## What it does

- **Typed knowledge.** Entries are `overview`, `architecture`, `module`,
  `interface`, `workflow`, `invariant`, `decision`, `testing`,
  `troubleshooting` or `lesson`, each with a stable id, a summary, a body in
  sections and a declared **basis**: `source` (backed by cited code),
  `documented` (from the project's own docs or ADRs), `confirmed` (a
  maintainer said so) or `inferred` (synthesis). Decisions cannot rest on
  inference. See [docs/KNOWLEDGE_MODEL.md](docs/KNOWLEDGE_MODEL.md).
- **Evidence and freshness.** Every cited file, or cited line range, is
  hashed when an entry is published. Each query compares those hashes with the
  working tree, uncommitted changes included, and reports the entry as
  `fresh`, `stale` (with the sources that changed or became excluded) or
  `unknown`. Cited blocks that merely moved are relocated, not reported stale.
  No hook, daemon or index has to be up to date for this to be correct.
- **Progressive loading.** `overview` → `search` → `read <id>#<section>` →
  `sources <id>`: each step returns a bounded amount of text (token budgets),
  so an agent pays for what it needs, and the source files stay the final
  authority. See [docs/PROGRESSIVE_LOADING.md](docs/PROGRESSIVE_LOADING.md).
- **Unified Executor Profiles.** All three modes share the exact same
  knowledge contract, evidence validation, atomic publication, and crash
  recovery: (1) Interactive Skill in your current agent session with zero
  model config, (2) Agent CLI executors (`codex`, `omp`, `claude`, or custom
  CLIs) reusing your existing CLI login without copying credentials, and
  (3) Direct API executors supporting both `openai-chat` and
  `openai-responses` protocols independent of vendor. Configure multiple named
  profiles in `<UserConfigDir>/rwiki/config.yaml` and switch with
  `--executor <profile>`. See [docs/AGENT_INTEGRATION.md](docs/AGENT_INTEGRATION.md).
- **Universal Ignore Policy Engine.** Zero-config support for `.gitignore`
  (root, nested, and Monorepo parent), Git local/global excludes (including
  worktrees), `.ignore`, `.rgignore`, `.repowikiignore`, and `.rwikiignore`,
  plus opt-in `ignore_files:` (`.cursorignore`, `.aiderignore`, `.geminiignore`,
  `.dockerignore`, etc.) — pure Go with no `rg` binary required. Inspect any
  path with `rwiki explain-path <path>`. Security hard limits (confinement,
  symlinks, internal dirs, secrets) can never be overridden.
- **Incremental maintenance.** `status` lists stale and drifted entries;
  `update` refreshes only those. Ignore-rule changes immediately invalidate
  affected citations. Optional git hooks record commits, merges, checkouts and
  rebases in milliseconds and never call a model unless you enable auto mode.
  See [docs/INCREMENTAL_UPDATE.md](docs/INCREMENTAL_UPDATE.md) and
  [docs/GIT_HOOKS.md](docs/GIT_HOOKS.md).
- **Workspaces.** Several repositories can be searched together without
  merging their knowledge. See [docs/CLI.md](docs/CLI.md).

## Install

From source (Go 1.25 or later; no C toolchain needed):

```bash
git clone https://github.com/edynasty/RepoWiki && cd RepoWiki
go install ./cmd/rwiki
```

Or install a tagged release without cloning (prebuilt binaries for Linux, macOS
and Windows — amd64 and arm64 — are also attached to
[GitHub Releases](https://github.com/edynasty/RepoWiki/releases)):

```bash
go install github.com/edynasty/RepoWiki/cmd/rwiki@v0.4.1
```

Then make the skill available to your agents (once per machine):

```bash
rwiki skills install      # ~/.agents/skills, ~/.claude/skills, ... for agents found on PATH
rwiki doctor              # checks the binary, the skill and the current project
```

## Quick start

```bash
cd your-project
rwiki init                     # creates .rwiki/ (config + knowledge/)
rwiki plan                     # what knowledge this project needs
rwiki explain-path src/app.go  # inspect ignore/security policy for a path
```

Build the knowledge base in one of three modes — all three share the exact
same knowledge engine, Markdown+YAML format, evidence validation, and atomic
publication (RepoWiki does **not** require Codex or any specific model):

1. **Mode A — In your current agent session (Interactive Skill, zero model config).**
   ```bash
   rwiki skills install
   cd your-project
   rwiki init
   ```
   Ask your agent: *"Build the RepoWiki knowledge base for this project."* The
   `rwiki` skill uses your existing agent session via `rwiki plan --json` and
   `rwiki submit` — no API key, no extra model config, no subprocess spawned.
2. **Mode B — With an Agent CLI Executor (e.g. Codex CLI or OMP).**
   Reuses your existing CLI login without reading, copying, or modifying CLI
   credentials. For Codex CLI, RepoWiki's recommended low-cost default is
   **GPT-6 Luna (`gpt-6-luna`, `reasoning_effort: medium`)**:
   ```bash
   rwiki generate --executor codex                                          # recommended default: gpt-6-luna / medium
   rwiki generate --executor codex --model gpt-6-luna --reasoning-effort medium
   rwiki update --executor codex --model gpt-6-luna --reasoning-effort low
   rwiki generate --executor agent:codex                                    # inherit Codex CLI's own ~/.codex/config.toml
   ```
   You can also define named `codex`, `codex-native`, or `omp` profiles in
   `rwiki config init`; your explicit profiles always take precedence over
   RepoWiki's recommended defaults.
3. **Mode C — With a Direct API Executor (`openai-chat` or `openai-responses`).**
   Run `rwiki config init`, configure a named `type: api` profile with your
   `base_url`, `api_key_env`, `model`, and `protocol` (decoupled from vendor),
   then run (profile names below match the examples in
   [docs/AGENT_INTEGRATION.md](docs/AGENT_INTEGRATION.md); `<model-id>` and
   `<effort>` are placeholders for what your endpoint actually accepts):
   ```bash
   rwiki generate --executor deepseek-gateway --max-requests 200
   rwiki generate --executor api-responses --model <model-id> --reasoning-effort <effort>
   rwiki runs list                # list redacted run history, cache hit rate and duration
   rwiki logs --run latest        # inspect persisted runtime events for the latest run
   ```
   Direct API requests send explicit `"stream": false`. On `openai-chat`, a
   gateway that still answers with `text/event-stream` is aggregated natively:
   a reply is accepted only after the selected choice reports a terminal
   `finish_reason` (`stop` or `tool_calls`) and the stream ends with `[DONE]`,
   with every tool call's ID, name and JSON-object arguments complete. Once an
   HTTP 2xx body has arrived, a truncated or malformed stream, an in-stream
   error or a conflicting usage frame is rejected rather than retried.
   `openai-responses` stays JSON-only and rejects a streamed body. Cache counts
   are reported only when the provider's fields are self-consistent; a non-zero
   disagreement fails closed as `cache_anomaly`.

Use it (this is what the `rwiki` skill teaches agents to do):

```bash
rwiki overview                                  # L1: summary + catalog
rwiki search "how does publishing survive a crash"
rwiki search --path internal/store/             # before editing a file
rwiki read modules/store#publication            # L3: one section
rwiki sources modules/store --show              # L4: the cited code
```

Keep it current:

```bash
rwiki hooks install            # optional: record git changes (lazy mode)
rwiki status                   # fresh / stale / drifted, incl. uncommitted edits
rwiki update --dry-run         # what a refresh would rewrite; needs no executor
rwiki update                   # refresh what is stale (needs an executor)
rwiki verify --strict          # CI gate: integrity errors or stale entries fail
```

`update` only refreshes or extends entries that already exist; missing
entries are created by `rwiki generate` or `update --create`. It needs a
configured executor (option 2 or 3 above) only when it has work: with nothing
stale it prints `Nothing to do` and exits 0, and `--dry-run` always works
without one. In an agent session the skill can do the same refresh itself:
`rwiki sources <id> --diff`, `rwiki read <id> --editable`, rewrite what is no
longer true and `rwiki submit` the file.

Every command accepts `--json` and returns stable error codes and exit codes
([docs/CLI.md](docs/CLI.md)).

## What goes into git

`.rwiki/config.yaml` and `.rwiki/knowledge/` are meant to be committed: they
are plain Markdown with YAML headers, reviewable in pull requests and shared
by every agent and teammate. Indexes are rebuilt in memory on every call, so
there is no cache to commit or corrupt. Machine-local state (the hook event
journal, run checkpoints, logs) lives under the user's state directory
(`$RWIKI_HOME`, `$XDG_STATE_HOME/rwiki`, or `~/.local/state/rwiki`).
`rwiki init --private` keeps `.rwiki/` out of git instead.

## Security and privacy

- No telemetry, no network access except to a model endpoint or agent CLI you
  explicitly invoke.
- All reads go through a confined project root (`os.Root`) and the Universal
  Ignore Policy Engine: no path traversal, no symlinks out of the project, and
  secret-looking files (`.env`, keys, credentials) and internal directories
  (`.git`, `.rwiki`, `.repowiki`) can never be read, cited, or re-included by
  any ignore negation.
- Repository-local `.rwiki/config.yaml` cannot specify external commands,
  model URLs, API keys, or authorize automatic paid updates.
- Entries containing credentials are rejected. Production `rwiki` never reads
  or copies external agent credentials (`~/.codex/auth.json`, etc.).
- Prompt-level exclusion summaries sent to external Agent CLIs are explicitly
  documented as guidance only (not an OS sandbox); RepoWiki independently
  validates every submitted citation and rejects excluded or modified paths.
- Git hooks never block or fail a git operation and never call a model in
  the default lazy mode.

Details and residual risks: [docs/SECURITY_MODEL.md](docs/SECURITY_MODEL.md).
Report vulnerabilities as described in [SECURITY.md](SECURITY.md).

## Status

Current release: **`v0.4.1`** (see [CHANGELOG.md](CHANGELOG.md) for details).
What has and has not been verified:

- Unit, integration, CLI end-to-end, multi-process concurrency, crash
  recovery, git lifecycle (branch switch, amend, rename, worktrees), ignore
  policy, executor profile, Chat forced-SSE compatibility, and security regression
  tests run offline with `-race`, alongside 6-target `CGO_ENABLED=0`
  cross-platform builds ([docs/TEST_STRATEGY.md](docs/TEST_STRATEGY.md),
  [docs/OPEN_SOURCE_READINESS.md](docs/OPEN_SOURCE_READINESS.md)).
- Performance and retrieval quality were measured
  ([docs/BENCHMARKS.md](docs/BENCHMARKS.md)).
- RepoWiki's own knowledge base in [.rwiki/knowledge/](.rwiki/knowledge/)
  is maintained through `rwiki submit` and passes `rwiki verify --strict`
  (`32/32 fresh`).
- Live DeepSeek V4.1 Flash evaluations (R4 and R5b) and Codex CLI compatibility
  checks were executed ([docs/EVALUATION.md](docs/EVALUATION.md)). The cache
  optimization program is formally closed on the independently accepted Phase II
  candidate (`21bb59bb`): R5b observed a `45.71%` hot cache hit rate on the
  third-party gateway (the `≥99%` target was not reached and was cancelled as a
  release gate by the Owner), incremental `update` achieved real-world token,
  cost, and latency gains, and knowledge factual quality equivalence is not yet
  proven.

## Documentation & Ecosystem

- **Online Wiki:** Browse RepoWiki's self-generated architecture, CLI, and module documentation on the [GitHub Wiki](https://github.com/edynasty/RepoWiki/wiki), or publish a zero-click static Wiki site to GitHub Pages with [`scripts/publish-github-pages.mjs`](scripts/publish-github-pages.mjs).
- **Paseo Plugin:** Browse, search, chat with an inline Wiki Assistant, inspect token/cache analytics and trigger history, and publish to GitHub Pages inside Paseo with [paseo-plugin-repowiki](https://github.com/edynasty/paseo-plugin-repowiki).

| Document | Contents |
|---|---|
| [PRODUCT_VISION](docs/PRODUCT_VISION.md) | the problem, principles, scope and non-goals |
| [ARCHITECTURE](docs/ARCHITECTURE.md) | components, data flow, dependency rules |
| [KNOWLEDGE_MODEL](docs/KNOWLEDGE_MODEL.md) | entry format, kinds, basis, evidence, freshness |
| [PROGRESSIVE_LOADING](docs/PROGRESSIVE_LOADING.md) | L0-L4 loading, ranking, budgets |
| [AGENT_INTEGRATION](docs/AGENT_INTEGRATION.md) | skill, unified executor profiles, Agent CLIs, Direct API |
| [CACHE_ARCHITECTURE](docs/CACHE_ARCHITECTURE.md) | cache-aware prompt layering, append-only epochs, gap reads, targeted repair |
| [RUNTIME_OBSERVABILITY](docs/RUNTIME_OBSERVABILITY.md) | live monitor modes, persisted run logs, `rwiki runs` / `rwiki logs` |
| [INCREMENTAL_UPDATE](docs/INCREMENTAL_UPDATE.md) | stamping, staleness, ignore invalidation, update runs |
| [GIT_HOOKS](docs/GIT_HOOKS.md) | lazy and auto modes, journal, worktrees |
| [SECURITY_MODEL](docs/SECURITY_MODEL.md) | threat model, ignore hard limits, defenses |
| [CLI](docs/CLI.md) | command contract, JSON shapes, error and exit codes |
| [TEST_STRATEGY](docs/TEST_STRATEGY.md) | test layers and how to run them |
| [BENCHMARKS](docs/BENCHMARKS.md) | performance and retrieval measurements |
| [EVALUATION](docs/EVALUATION.md) | dogfooding, R4/R5b live evaluation records and limits |
| [OPEN_SOURCE_READINESS](docs/OPEN_SOURCE_READINESS.md) | release checklist and evidence |
| [ADRs](docs/adr/README.md) | architecture decisions (0001-0010) |
| [IMPLEMENTATION_PLAN](IMPLEMENTATION_PLAN.md) | phases, status, open items |

## Contributing and license

See [CONTRIBUTING.md](CONTRIBUTING.md). RepoWiki is licensed under the
[Apache License 2.0](LICENSE).
