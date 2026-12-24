---
schema: 1
id: architecture
kind: architecture
title: System Architecture & Design Decisions
summary: 'How RepoWiki''s subsystems cooperate: Markdown+YAML entry files as the store (ADR-0002), an in-memory BM25F index per invocation (ADR-0003), content-hash freshness (ADR-0004), atomic publication, pluggable executors (ADR-0005, 0009), record-only hooks (ADR-0006), pure-Go minimal dependencies (ADR-0007), and the Universal Ignore Policy Engine (ADR-0010). Read this before changing any subsystem boundary, the entry contract, or the cache/security model.'
tags:
  - architecture
  - knowledge-model
  - bm25f
  - freshness
  - executors
  - hooks
  - ignore-policy
  - cache
  - security
scope:
  - /docs/adr/
  - /docs/
sources:
  - path: docs/ARCHITECTURE.md
    lines: 3-44
    hash: a31be9652d9e3349
    anchor: 492192404c596f67
  - path: docs/ARCHITECTURE.md
    lines: 3-6
    hash: a31be9652d9e3349
    anchor: ea4aa7bc47f199ec
  - path: docs/ARCHITECTURE.md
    lines: 8-44
    hash: a31be9652d9e3349
    anchor: 520f382aa68d107c
  - path: docs/ARCHITECTURE.md
    lines: 227-240
    hash: a31be9652d9e3349
    anchor: 3bedba0119a31b6c
  - path: docs/ARCHITECTURE.md
    lines: 184-204
    hash: a31be9652d9e3349
    anchor: 5b4d17808b2e80bc
  - path: docs/adr/0002-files-as-the-knowledge-store.md
    lines: 34-43
    hash: 83e50fa79f82f903
    anchor: 0f4526f0a1f1ece5
  - path: docs/KNOWLEDGE_MODEL.md
    lines: 1-8
    hash: cf837e9572312dee
    anchor: 3625cfa1990e6523
  - path: docs/KNOWLEDGE_MODEL.md
    lines: 61-77
    hash: cf837e9572312dee
    anchor: 66f4c197aab4c8fe
  - path: docs/KNOWLEDGE_MODEL.md
    lines: 78-99
    hash: cf837e9572312dee
    anchor: c98614bace451920
  - path: docs/ARCHITECTURE.md
    lines: 60-79
    hash: a31be9652d9e3349
    anchor: d433fd09ada4351c
  - path: docs/adr/0003-in-memory-bm25f-no-embeddings.md
    lines: 17-38
    hash: a37015bc2b980f94
    anchor: 72c5c3345fc181fe
  - path: docs/KNOWLEDGE_MODEL.md
    lines: 132-150
    hash: cf837e9572312dee
    anchor: 3811172fc9a958df
  - path: docs/adr/0004-content-hash-freshness.md
    lines: 14-24
    hash: 201a110e3b8cc8e1
    anchor: dbcb381aa6e47871
  - path: docs/ARCHITECTURE.md
    lines: 146-157
    hash: a31be9652d9e3349
    anchor: 5182ffdb902e0a7b
  - path: docs/adr/0005-executors-decoupled-from-the-engine.md
    lines: 10-35
    hash: 4a1f804037497dd7
    anchor: 80ac07b2580d43ac
  - path: docs/ARCHITECTURE.md
    lines: 159-182
    hash: a31be9652d9e3349
    anchor: 494b9cc44fafbc4a
  - path: docs/ARCHITECTURE.md
    lines: 161-171
    hash: a31be9652d9e3349
    anchor: a6605cd4e87c622b
  - path: docs/adr/0006-hooks-record-updates-run-elsewhere.md
    lines: 14-32
    hash: e4d4de705dace373
    anchor: 01590a62b46bc7b1
  - path: docs/adr/0007-pure-go-minimal-dependencies.md
    lines: 11-30
    hash: 54339031b3dd4084
    anchor: 7f467b8ca13a59f3
  - path: docs/ARCHITECTURE.md
    lines: 206-214
    hash: a31be9652d9e3349
    anchor: d92234911e7595fb
  - path: docs/ARCHITECTURE.md
    lines: 81-118
    hash: a31be9652d9e3349
    anchor: 5b19180fa929074b
  - path: docs/ARCHITECTURE.md
    lines: 89-111
    hash: a31be9652d9e3349
    anchor: b3d7ae6509edc86c
  - path: docs/SECURITY_MODEL.md
    lines: 97-116
    hash: f37065778f26df4e
    anchor: f4baf16b632ba773
  - path: docs/SECURITY_MODEL.md
    lines: 163-174
    hash: f37065778f26df4e
    anchor: e5ad9e4289b158f6
  - path: docs/CACHE_ARCHITECTURE.md
    lines: 61-93
    hash: f71df587850007bb
    anchor: c559a205e83f6a0b
  - path: docs/CACHE_ARCHITECTURE.md
    lines: 78-79
    hash: f71df587850007bb
    anchor: c0b950d6e9082542
  - path: docs/ARCHITECTURE.md
    lines: 242-246
    hash: a31be9652d9e3349
    anchor: 925cbc3e582c91c2
  - path: docs/CACHE_ARCHITECTURE.md
    lines: 28-35
    hash: f71df587850007bb
    anchor: fc641cca3eadd9ea
  - path: docs/SECURITY_MODEL.md
    lines: 8-38
    hash: f37065778f26df4e
    anchor: 5c3e9b661d28b778
  - path: docs/ARCHITECTURE.md
    lines: 216-225
    hash: a31be9652d9e3349
    anchor: b1ded9d61657fe42
  - path: docs/SECURITY_MODEL.md
    lines: 40-72
    hash: f37065778f26df4e
    anchor: d18bd0f699f1bc3d
  - path: docs/SECURITY_MODEL.md
    lines: 188-228
    hash: f37065778f26df4e
    anchor: c000344c0a43373d
  - path: docs/SECURITY_MODEL.md
    lines: 84-95
    hash: f37065778f26df4e
    anchor: e9d33d31689e2cb8
  - path: docs/SECURITY_MODEL.md
    lines: 416-425
    hash: f37065778f26df4e
    anchor: 6e19cec29a35ccf7
  - path: docs/SECURITY_MODEL.md
    lines: 121-143
    hash: f37065778f26df4e
    anchor: 7891ed6cbed1b4e9
  - path: docs/SECURITY_MODEL.md
    lines: 230-241
    hash: f37065778f26df4e
    anchor: 0d41be4127cb6692
  - path: docs/SECURITY_MODEL.md
    lines: 243-299
    hash: f37065778f26df4e
    anchor: e3afdd6f6515d326
  - path: docs/SECURITY_MODEL.md
    lines: 302-365
    hash: f37065778f26df4e
    anchor: 09671678172a0020
  - path: docs/adr/README.md
    lines: 3-14
    hash: b3600c866ea1bf33
    anchor: 267bf36525b2ba4c
  - path: docs/ARCHITECTURE.md
    lines: 248-258
    hash: a31be9652d9e3349
    anchor: "6694660119053908"
related:
  - modules/engine
  - modules/store
  - modules/fsx
  - modules/evidence
  - modules/index
  - modules/knowledge
  - modules/generate
  - modules/llm
  - modules/hooks
  - modules/observe
basis: documented
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T115934Z-e12b5c
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T12:01:06Z"
scope_state:
  files: 34
  hash: 84ee4c73962cbaaa
---

## Shape of the system

RepoWiki is one Go binary with no daemon, no database server, and no runtime other than the OS and optionally git; every command is a short-lived process that reads the project's knowledge files, computes what it needs, and exits (`docs/ARCHITECTURE.md:3-6`). Coding agents reach it through the `rwiki` CLI (with `--json`) and the `rwiki` Agent Skill, plus git hooks as triggers only (`docs/ARCHITECTURE.md:8-44`).

Package dependency direction is strictly downward and layered: `cli -> engine/generate/hooks/...`; `generate -> engine, plan, llm, observe, knowledge, evidence, fsx, userconfig, store, flock`; `engine -> store, index, evidence, knowledge, plan, project, fsx, secrets`; `store -> fsx, atomicfs, flock, knowledge` (`docs/ARCHITECTURE.md:227-240`). Lower packages never import their callers.

```mermaid
flowchart LR
  A["project.Discover (git top / .rwiki)"] --> B["fsx.Root + fsx.Policy (Universal Ignore Policy Engine)"]
  B --> C["engine.load: store.Store.Read pinned os.Root boundary"]
  C --> D["index: in-memory BM25F (title/id/tags/summary/heading weights)"]
  D --> E["evidence.Checker: hash + anchor freshness per source"]
  subgraph write ["Writing (only path entries are written)"]
    X["executors: Direct API (internal/llm) | Agent CLI presets | Interactive Skill"] --> Y["knowledge.Parse + Validate, citation resolution"]
    Y --> Z["store.Publish: .rwiki/.txn manifest, flock + atomicfs rename"]
  end
  H["git hooks (record-only journal; detached auto update)"] -.schedule.-> X
```

## Knowledge store and entry contract

Entries live at `<project>/.rwiki/knowledge/<id>.md` (YAML header + Markdown body), written only through atomic multi-file publications with transaction directory `.rwiki/.txn`, crash recovery, and OS file locking; readers never lock and see whole old or whole new files (`docs/ARCHITECTURE.md:184-204`, `docs/adr/0002-files-as-the-knowledge-store.md:34-43`). The entry contract is defined in `internal/knowledge` (`entry.go`, `validate.go`, `body.go`) and is model- and agent-independent; ids are stable lowercase path segments and omitted ids are derived from kind and title (`docs/KNOWLEDGE_MODEL.md:1-8`).

**Kinds** (closed set; unknown kind is a validation error): `overview`, `architecture` (one entry each, fixed ids), `module`, `interface`, `workflow`, `invariant`, `decision`, `testing`, `troubleshooting`, `lesson` (`docs/KNOWLEDGE_MODEL.md:61-77`).

**Basis** declares what the content rests on and never self-upgrades: `source` (needs at least one file source), `documented` (needs the document named, code alone insufficient), `confirmed` (only with `submit --confirmed`), `inferred` (allowed; no sources at all draws a warning). A `decision` must have basis `documented` or `confirmed`; external `url`/`note` sources are shown as `external` and never count as checkable evidence (`docs/KNOWLEDGE_MODEL.md:78-99`).

## Retrieval flow and BM25F

Per query command: `project.Discover` finds the root, `fsx.Root` opens it with `os.Root` and the ignore policy, `engine.load` reads entries strictly through `store.Store.Read` (pinned `*os.Root`, regular-file/size/`O_NONBLOCK`/`SameFile` checks), and the BM25F index is built lazily in memory; freshness is evaluated only for returned entries. There is no persistent index, so nothing to migrate, lock, or corrupt between concurrent readers (`docs/ARCHITECTURE.md:60-79`).

ADR-0003 chose an in-memory BM25F index per invocation with field weights (title 4, id 3, tags 3, summary 2, headings 2, paths 1.5, body 1), identifier splitting, and CJK bigrams; no embeddings, no persistence. Measured cost is 0.1–0.2 s to load 1,000 entries; embeddings were not better for same-language queries. Above roughly 10,000 entries a persistent index would be needed (`docs/adr/0003-in-memory-bm25f-no-embeddings.md:17-38`).

## Evidence and freshness (ADR-0004)

Each file source records the file's content hash and, for line ranges, an anchor hash of the cited block normalised for trailing whitespace and line endings. Freshness is recomputed on every read from bytes on disk: `ok`, `in_place`, `moved`, `changed`, `missing` (plus `excluded`, `unhashed`, `external` in the full state table, `docs/KNOWLEDGE_MODEL.md:132-150`). Git history is used only to explain changes and schedule work, never to decide freshness, so correctness holds across rebases, uncommitted edits, and non-git projects; a generation task whose cited files changed mid-write is rejected with `source_changed` (`docs/adr/0004-content-hash-freshness.md:14-24`, `docs/ARCHITECTURE.md:146-157`).

## Executors (ADR-0005, 0009) and hooks (ADR-0006)

The engine never runs a model: it plans, validates, stamps, and publishes; writing is done by three interchangeable producers — an interactive agent in the user's session piping entries to `rwiki submit`, a headless agent CLI invoked once per task in read-only/plan mode, or an embedded Direct API client (`openai-chat` / `openai-responses`). All three share the same generation contract, evidence validation, atomic publication, and crash recovery; nothing an executor returns is trusted (`docs/adr/0005-executors-decoupled-from-the-engine.md:10-35`, `docs/ARCHITECTURE.md:159-182`). User configuration defines named `ExecutorProfile` entries plus `default_executor`; budgets are composable (CLI flag > profile > global > defaults) with honest metering (`docs/ARCHITECTURE.md:161-171`).

Git hooks are record-only: `post-commit`/`post-merge`/`post-checkout`/`post-rewrite` append a deduplicated event to a local journal and exit (lazy mode). Auto mode is an opt-in per clone that starts a detached, coalesced, budget-bounded `update` after a delay; hooks never fail the git operation, and correctness never depends on them — missed hooks only delay scheduling (`docs/adr/0006-hooks-record-updates-run-elsewhere.md:14-32`).

## Dependencies and isolation (ADR-0007)

Pure Go, `CGO_ENABLED=0`, exactly three direct third-party modules with zero transitive dependencies: `go.yaml.in/yaml/v3` (headers/config), `github.com/bmatcuk/doublestar/v4` (glob matching for the ignore engine, no external `rg`), `golang.org/x/sys` (Windows-only locking). Confinement uses the standard library's `os.Root`; heavy-dependency features (embeddings, SQLite, tree-sitter) are out of scope until an experiment shows they are needed (`docs/adr/0007-pure-go-minimal-dependencies.md:11-30`). Isolation: each branch and work tree has its own knowledge files and state dir; one `language` per project; `rwiki workspace` groups repositories with per-member confinement (`docs/ARCHITECTURE.md:206-214`).

## Universal Ignore Policy Engine (ADR-0010)

All file reads, listings, discovery, LLM tool calls, citation checks, freshness checks, and drift inventories evaluate one compiled pure-Go `fsx.Policy` (`docs/ARCHITECTURE.md:81-118`). Phase 1 hard limits are non-overridable by any `!` negation, ignore file, or tracking status: `outside` (confinement), `symlink`, `internal` (`.git`, `.hg`, `.svn`, `.jj`, `.rwiki`, legacy `.repowiki`), and `secret` (`.env*`, `*.pem`, `*.key`, `id_rsa*`, `.npmrc`, credential directories). Phase 2 is a 10-tier ordered ignore evaluation (generated → git_global → git_local → gitignore → ignore_file → dot_ignore → rgignore → repowikiignore → rwikiignore → configured), last match wins, with full gitignore/ripgrep semantics; git-only tiers do not exclude tracked files, RepoWiki tiers do (`docs/ARCHITECTURE.md:89-111`, `docs/SECURITY_MODEL.md:97-116`). `rwiki explain-path` reports the exact verdict, winning rule, and tier; a newly excluded cited source immediately marks entries stale and fails `rwiki verify` with `source_excluded` (`docs/SECURITY_MODEL.md:163-174`).

## Cache-aware execution layer

For model calls, RepoWiki owns a layered prefix layout: canonical sorted tool definitions, stable program instructions, and a stable untrusted project data message shared across tasks, followed by the task prompt and strictly append-only conversation history; context compaction is an explicit Context Epoch Reset that keeps the immutable prefix, task, and latest tool batch while dropping earlier drafts (`docs/CACHE_ARCHITECTURE.md:61-93`). Agent presets have their own cache behavior: the built-in `agy` preset may continue only the current entry's verified conversation for validator feedback (not another entry's session or the most recent global conversation), with `cache.enabled: off` requesting independent invocations; the built-in OMP preset passes a stable `--prompt-cache-key` for sibling entries, separate from catalog planning, while keeping sessions ephemeral and independent, and skips that hint and its startup stagger when caching is disabled. Provider cache hits are reported only from native usage (`docs/CACHE_ARCHITECTURE.md:78-79`). The cache-aware parallel scheduler adds module/prefix-affinity worker queues with tail work-stealing and bounded startup staggering, and `internal/observe` provides bounded events, run history, and token-weighted cache/cost metering without altering the knowledge base (`docs/ARCHITECTURE.md:242-246`, `docs/CACHE_ARCHITECTURE.md:28-35`).

## Security model (high level)

The threat model treats repository content, committed `.rwiki/config.yaml`, knowledge entries, and agent output as untrusted; execution and spend settings (`executors:`, model URLs, API-key env vars, budgets, `rwiki.autoupdate`) come only from per-user configuration or repository-local git config, never from the repository (`docs/SECURITY_MODEL.md:8-38`, `docs/ARCHITECTURE.md:216-225`).

Confinement: the project root is opened via `os.OpenRoot`; `fsx.Clean` rejects absolute paths, `..`, NUL, backslashes, and Windows name aliases; `Root.noLinks` verifies every parent segment is a real directory and the target a regular file, closing Lstat-to-open races with `f.Stat()` + `os.SameFile` and `O_NONBLOCK`; model-facing reads are capped at 256 KiB (`docs/SECURITY_MODEL.md:40-72`). The `.rwiki/` state directory is one unified pinned `*os.Root` boundary shared by all reads, writes, publications, and crash recovery; entry files must be regular files under 4 MiB, and interrupted transactions are quarantined as `<txn>.corrupt` (`docs/SECURITY_MODEL.md:188-228`).

Symlink handling: any path component that is a symlink, junction, or reparse point is refused at Phase 1 (`docs/SECURITY_MODEL.md:84-95`); workspace members that resolve outside the workspace are refused (`docs/SECURITY_MODEL.md:416-425`); a symlinked `core.excludesFile` pointing at a credential is refused and recorded only as sanitized `RefusedSources` metadata, never loading the target (`docs/SECURITY_MODEL.md:121-143`).

Secret redaction: `internal/secrets` scans every submitter-controlled field at validation and rejects credentials with `secret_detected` — private-key headers, cloud and SaaS token formats, JWTs, URL credentials, and high-entropy `api_key`/`password`/`token`/`secret` assignments; findings keep only the first four characters (`redacted`), and the bias is toward flagging (`docs/SECURITY_MODEL.md:230-241`). Nothing is sent to a model unless the user explicitly runs `generate`/`update` with a configured executor; external agent CLIs are spawned with all `RWIKI_LLM_*` and configured `api_key_env` variables stripped, and a before/after `WorkTreeFingerprint` (raw SHA-256 of HEAD, status-visible changes, git config, effective hooks path) rejects any task in which the work tree changed (`docs/SECURITY_MODEL.md:243-299`, `docs/SECURITY_MODEL.md:302-365`).

## Design decision index

The full decision set is `docs/adr/README.md:3-14`: 0001 clean-room rewrite; 0002 files as the knowledge store; 0003 in-memory BM25F; 0004 content-hash freshness; 0005 executors decoupled from the engine; 0006 hooks record-only; 0007 pure-Go minimal dependencies; 0008 `rwiki` CLI/runtime namespace; 0009 unified executor profiles; 0010 universal ignore policy engine. Supporting references from `docs/ARCHITECTURE.md:248-258`: knowledge model, progressive loading, agent integration, cache architecture, runtime observability, incremental updates, and the CLI contract.
