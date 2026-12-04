<!-- Research snapshot produced 2026-12-01 by a read-only survey agent; claims cite upstream sources. Not a design contract. -->
# OSS Survey: Repository-Knowledge / Codebase-Context Projects

Scope: verified from GitHub trees, key source files, LICENSE files, and commit metadata (2026-12-01). Star counts and dates are GitHub API values as observed. Anything not read from source is marked **UNVERIFIED**.

## 0. Ambiguity resolutions (important)

| Asked name | Resolution | Evidence |
|---|---|---|
| **OpenWiki** | `langchain-ai/openwiki` — the real, mature one. Alternatives: `vercel-labs/openwiki` (147★, last push 2026-07-02, stalled), `kdsz001/OpenWiki` (Mac clipboard wiki app, unrelated), `iii-experimental/openwiki` (9★ worker). | https://github.com/langchain-ai/openwiki |
| **RepoDocs** | `aryrabelo/repodocs` (source-cited wiki driven by agent CLIs) — closest to RepoWiki. Also `parbhatkapila4/RepoDocs` (embeddings SaaS RAG, 4★), `blck-snwmn/repodocs` (archived Go MCP doc server). | https://github.com/aryrabelo/repodocs |
| **AgentWiki** | **No canonical project.** Candidates: `tidusvn05/agentwiki` (3★, Rust, C4 docs via agent CLI, license NOASSERTION), `tonbistudio/agentwikis-mcp` (15★, read-only MCP to hosted wikis), commercial agentwiki.cc. No mature OSS implementation → category **UNVERIFIED**. | — |
| **CodeWiki** | `FSoft-AI4Code/CodeWiki` (ACL 2026 Findings, 1,890★). Others are unrelated small repos. | https://github.com/FSoft-AI4Code/CodeWiki |
| **Graphify** | `Graphify-Labs/graphify` (Apache-2.0, Python, skill+MCP). `kbastani/graphify` (2014 Neo4j, archived) unrelated. | https://github.com/Graphify-Labs/graphify |
| **Name collision** | **`he-yufeng/RepoWiki` already exists** (MIT, Python, 315★, PyPI `repowiki`, CLI `repowiki scan`, DeepWiki alternative, TF-IDF RAG, `.repowiki-state.json`). This is a hard naming/positioning conflict to resolve before launch. | https://github.com/he-yufeng/RepoWiki |

---

## 1. Per-project findings

### 1.1 OpenWiki (`langchain-ai/openwiki`)
- **Meta:** MIT · TypeScript · Node ≥22.22 · 18,199★ · last commit **2026-11-27** (`c6cac5e`, v0.9.0) · actively maintained (multi-agent integrations, changesets, evals).
- **Produced:** a linked Markdown wiki under `openwiki/`, written either by its Deep Agents agent (CLI, 15 model providers) **or** by a host coding agent through an MCP lifecycle: `openwiki_begin → submit_plan → next_page → submit_page → … → finish` (+ `inspect_page_claims`). Durable page queue in `openwiki/.run.json`, per-page `.page-manifest.json`, page-level durability boundaries, resumable runs, optional parallel page workers.
- **Stored:** Markdown with OKF v0.2 frontmatter (`type`, `sources`, `verified`, `generated`, `status`) + JSON claim sidecars `openwiki/.claims/**/*.json` (`schemaVersion`, `pageVersion: sha256:…`, `claims[]`, optional `verification{by,at}`).
- **Freshness:** **per-evidence content-hash versions.** A claim is `{id, statement, evidence[]}` where each evidence is `{resource: repo://path#L40-L82, version}`; version = `repo-file-v1:sha256:<hash>` (whole file) or `repo-lines-v1:sha256:<contentHash>:<base64url relocation metadata>` (selected-line hash + first/last line hashes + 3 context lines each side). `runClaimsPreflight` resolves every evidence version before planning and classifies **`stale`** (version changed) vs **`unresolved`** (missing/contained-out), per page/claim. Range relocation finds the moved range by hashing; ambiguity ⇒ unresolved.
- **Retrieval:** model-free, read-only, local. `searchWiki` builds an **in-memory SQLite FTS5** index (`fts5(title,description,heading,prose,identifiers, tokenize='porter unicode61')`), BM25 weights `(8,4,6,1,3)`, term-coverage + source-path-hint re-ranking, returns compact 600-char excerpts + `ref: page#anchor`; `readWikiSections` returns exact heading sections (GitHub-compatible slugs) and optionally provenance (sources + claim evidence versions). **No embeddings.**
- **Evidence/citation:** `repo://` URIs, verified stamps only after a full claim set reconciles + evidence recheck; `.openwikiignore` read boundary; symlink/alias escape checks in the resolver and store.
- **Agent surface:** MCP tools + one skill per host (Codex, Claude Code, OpenCode, Cursor, Bob, Kiro, OMP, Antigravity, Copilot CLI, Pi), `integrations install`, CLI (`--init/--update/visualize/link/workspace/ingest/auth`). Runtime: Node only (no daemon, no DB server). Optional `mermaid`/`jsdom` peer deps. Telemetry on by default (opt-out).
- **Files inspected:** `README.md`, `package.json`, `src/claims/core/types.ts`, `src/claims/evidence/repository/resolver.ts`, `src/claims/brains/code/{store.ts,preflight.ts,prompts…}`, `src/retrieval/wiki.ts`.

### 1.2 DeepWiki-open (`AsyncFuncAI/deepwiki-open`)
- **Meta:** MIT (© Sheing Ng) · Python + Next.js · 18,529★ · last commit **2026-11-26** (`327da97`) · active.
- **Produced:** LLM wiki. `DatabaseManager` reads every file (skips >10× embedding limit) → `LineTrackingTextSplitter` (token chunks annotated with real `start_line`/`end_line`) → embeddings (OpenAI/Google/Ollama/Bedrock) → FAISS. Generation = 2-stage: LLM returns an **XML wiki structure** (`<wiki_structure><page id importance><file_path>… <section>`) from file tree + README, then one LLM call per page over RAG-retrieved context; XML parse has regex salvage for truncated output.
- **Stored:** `~/.adalflow/databases/<owner>_<repo>.pkl` (adalflow `LocalDB` state, embeddings included); `wikicache` JSON per owner/repo/type/language.
- **Freshness:** **none** — existence check on `.pkl` only; cache keyed by repo identity; no hashes, no graph diff.
- **Evidence:** citations resolved by `_ground_citations` in `codemap.py`: the LLM's line numbers are discarded and the **verbatim snippet is searched in the real file** to recover the true range (falls back to first non-blank line); file URLs generated per branch.
- **Agent surface:** REST API + web UI; no MCP server. Runtime: Python 3.12, Docker Compose, external embedding model + LLM key.
- **Files inspected:** `api/rag/pipeline.py`, `api/rag/rag.py`, `api/services/codemap.py`, `api/services/wiki/{tasks.py,structure.py}`, `LICENSE`.

### 1.3 RepoDocs (`aryrabelo/repodocs`)
- **Meta:** MIT · Python (stdlib only, "zero runtime deps") · 9★ · created **2026-07-21**, last push **2026-07-22** → **very low maturity** despite CI/tests.
- **Produced:** `graphify → scan → plan → generate → html`. Deterministic `scan` (source files, line counts, manifests, CI, tests, README headings); `plan.json` pages (slug, title, purpose, candidate files); each page written by a **subprocess of the user's agent CLI** (Claude Code default / OMP / Codex), read-only tools, no session persistence; bounded parallelism (`REPODOCS_JOBS`).
- **Stored:** `repo-docs/*.md` + `index.md` + `.hashes.json` + offline `wiki.html`.
- **Freshness:** `.hashes.json` = `{slug: {files: {relpath: sha256}}}`; pure `generate_decision(md_exists, stored, current)` → regenerate on file added/removed/content-changed; per-file hash memoized across pages; hashes persisted after each page (crash-resume). `--force` bypasses. No git hooks (suggests CI/post-commit trigger).
- **Evidence:** strict citation discipline. Generated links are `[path:La-Lb](path#La-Lb)`; `repair_citations` canonicalizes honest-but-malformed ones (missing `L`, suffix-unique path, clamp end to file length); `citation_problems` **blocks publish**: label path must equal href path, ranges must match, path must resolve inside repo, `b <= line_count`, bare `[path:La-Lb]` without href is a violation, HTML comments/fenced+inline code are stripped first, and a content page with **zero valid citations** is itself a violation.
- **Agent surface:** CLI only (agents call it); zero deps; optional Bun+playwright diagram tool. Prereq: uv + a logged-in agent CLI + (strongly recommended) graphify.
- **Files inspected:** `README.md`, `src/repodocs/{citations.py,generate.py,scan.py,}.`, tree.

### 1.4 AgentWiki — no canonical project (**UNVERIFIED**)
- `tidusvn05/agentwiki`: Rust, 3★, pushed 2026-09-27, C4-style docs via authenticated devin/claude/codex CLI, GitHub license = **NOASSERTION**.
- `tonbistudio/agentwikis-mcp`: MIT, JS, 15★, read-only MCP server for hosted "Agent Wikis" (not a generator).
- `agentwiki.cc` + `nextlevelbuilder/agentwiki-skills` (6★) are a commercial product's skill wrapper.
- **Conclusion:** treat as a *concept* (agent-maintained wiki + MCP read path), not a benchmark. No hash/freshness/verification mechanism verified anywhere under this name.

### 1.5 CodeWiki (`FSoft-AI4Code/CodeWiki`)
- **Meta:** MIT · Python 3.12+, Node at install · 1,890★ · ACL 2026 Findings · last commit **2026-11-27** · active (v2.0).
- **Produced:** dependency graph (per-language analyzers incl. scope/include-aware C/C++/Java/C#, external symbol filtering) → **recursive clustering into a module tree** → one recursive agent per leaf module writes a page (parent pages composed from child pages), Mermaid validated before save; artifacts (build files, CI, Dockerfiles, schemas) become graph nodes. Output `docs/{overview.md, module pages mirroring tree}` + `module_tree.json` + `metadata.json` (model/version/**commit**/stats).
- **Stored:** files + `temp/dependency_graphs/*_dependency_graph.json` (graph reused by `--update`).
- **Freshness:** `--update` snapshots the previous graph (`*.prev.json`), diffs it against the current build (`graph_diff.py`), repairs the module tree (`tree_repair.py`), routes affected pages (`routing.py`, `ownership.py`), asks an agent per affected page for a patch, then `stale_scan.py` scans *unwritten* pages for stale node ids/names and broken `.md` links and issues targeted fixes. Every decision is recorded in `update_record.json` (per call cost, page verdicts). Falls back to a full build if too much changed. Reported cost: $0.34 vs $21.48 full build on svelte.
- **Evidence:** line-anchored file links per page (`filePaths`), stale-id/name/link repair; no per-claim hash versioning.
- **Agent surface:** CLI, `codewiki mcp` (IDE model writes), Docker jobs, Backstage TechDocs export; providers incl. Claude/Codex subscription.
- **Files inspected:** `README.md`, `codewiki/src/be/updater/{stale_scan.py,graph_store.py,}` listing, tree.

### 1.6 Repomix (`yamadashy/repomix`)
- **Meta:** MIT (badge; LICENSE not opened → **UNVERIFIED**) · TypeScript · 29,545★ · pushed **2026-12-01** · very active.
- **Produced:** one packed artifact (XML/Markdown/JSON/plain) of the repo with directory tree, file contents, git diff/log, token metrics (gpt-tokenizer, worker pool, token cache). Optional **`--compress`** using tree-sitter **WASM** queries to keep signatures/definitions only, joined by `⋮----`, with per-language parse strategies, dedupe, adjacent merge, and best-effort fallback to raw content on any parse failure. Security check (secretlint), `.repomixignore`, MCP server, and a `--skill-generate` skill package.
- **Stored:** the single output file (+ token-count cache). No knowledge model.
- **Freshness:** stateless repack; no invalidation.
- **Evidence:** embedded `path` headers and line-oriented markers only.
- **Files inspected:** `src/core/packager.ts`, `src/core/treeSitter/parseFile.ts`, tree.

### 1.7 Aider repo map (`Aider-AI/aider`, `aider/repomap.py`)
- **Meta:** Apache-2.0 (`LICENSE.txt`) · Python · 50,330★ · active.
- **Produced:** a ranked, token-budgeted **symbol map** (not prose). tree-sitter "tags" queries (`*-tags.scm`) emit `def`/`ref` tags per file (pygments backfill when a grammar only gives defs), cached in `.aider.tags.cache.v{3,4}/` keyed by **file mtime**; builds a `MultiDiGraph` of ident definitions/references with weight multipliers (mentioned idents ×10, snake/camel ≥8 chars ×10, leading `_` 0.1, >5 definers 0.1, chat-file referencer ×50, `num_refs` sqrt-scaled); **PageRank with personalization**; then binary search over ranked tags calling `to_tree`/`render_tree` until token count ≈ `max_map_tokens` (±15%).
- **Stored:** tag cache only.
- **Freshness:** mtime-keyed cache; repo map result cached by (chat files, other files, token budget, mentions) with `refresh=auto` timing heuristic.
- **Evidence:** rendered snippets retain `rel_fname` + line numbers; no claims.
- **Agent surface:** internal to Aider (no MCP/CLI export).

### 1.8 Serena (`oraios/serena`)
- **Meta:** **split license** — `src/solidlsp` MIT, rest **GPL-3.0-or-later** (combined distributions GPL) · Python · 31,866★ · active (v2 REPL interface).
- **Produced:** no docs; it is **live semantic retrieval/editing**: find symbol, symbol overview, find references, find declaration/implementations, diagnostics, rename, replace/insert symbol body, safe delete — via **LSP** (40+ languages) or a paid JetBrains plugin (types/moves/inline/debug). Plus a memory system.
- **Stored:** `.serena/memories/**.md` (+ global memories dir), atomic writes, `mem:<name>` references with referential-integrity validation, read-only/ignored patterns, symlink-following listing.
- **Freshness:** none (LSP queries live state; memory files have no hashes).
- **Evidence:** no citation layer.
- **Agent surface:** MCP (stdio/HTTP), REPL, CLI. Runtime: `uv` + language servers.
- **Files inspected:** `README.md`, `src/serena/memories/memory_manager.py`, tree.

### 1.9 Context7 (`upstash/context7`)
- **Meta:** MIT · TypeScript · 65,718★ · active.
- **Produced:** **library documentation** context (not repo knowledge): `resolve-library-id` + `query-docs` MCP tools, `ctx7` CLI (`library`/`docs`), skill, SDKs.
- **Stored:** server-side (private). **Explicitly:** "API backend, parsing engine, and crawling engine are private and not part of this repository" → only clients are OSS.
- **Freshness:** server-side version-aware doc snapshots; no repo hashes (**UNVERIFIED** internally).
- **Agent surface:** MCP, CLI+skill, Vercel AI SDK tools. Runtime: Node ≥22.13 (CLI), or remote MCP URL.
- **Files inspected:** `README.md`.

### 1.10 Graphify (`Graphify-Labs/graphify`)
- **Meta:** Apache-2.0 + `LICENSE-MIT` (dual) · Python · **155,604★** (as reported by API on 2026-12-01; unusually high — treat as a signal, not a guarantee) · last commit **2026-11-30** (`d249de3`, 0.9.124) · extremely active.
- **Produced:** `detect → extract → build → cluster(Leiden) → analyze → report/export/wiki`. **Deterministic tree-sitter AST** for code (many languages, receiver/import/scope resolution, `EXTRACTED|INFERRED|AMBIGUOUS` edges, rationale attributes); LLM **only** for docs/papers/images (Gemini if key present, else host agent subagents), with per-chunk coverage verification and partial-file retry semantics. Outputs `graph.json`, `GRAPH_REPORT.md`, HTML/SVG/GraphML/Cypher/Obsidian/wiki.
- **Stored:** `graphify-out/graph.json` (NetworkX node-link; directedness encoded in arc order + `_src/_tgt`), `cache/ast/v{pkg}-s{schema}-g{grammars}/` (content-hash keyed, **namespaced by extractor version/schema/grammar** so parser fixes never serve stale results), semantic cache (content-hash + prompt fingerprint, **unversioned** by design since it's LLM output), manifest, `.graphify_root`, `cost.json`.
- **Freshness:** manifest with per-file content hashes drives `detect_incremental`; `--update`; `--watch`; **git hooks** (`post-commit`, `post-checkout`, `post-merge`, `post-rewrite`) that spawn a **detached** rebuild (never blocks the commit) + a `graph.json` union merge driver; shrink guards + "partial" markers that keep unread/truncated files re-queueable.
- **Evidence:** every node has `source_file`/`source_location`; `get_section` re-reads a Markdown heading's body **at read time** from the live file (never stores stale ranges), redacting secrets.
- **Agent surface:** skill for ~15 hosts, MCP stdio/HTTP (`query_graph`, `affected`, `get_node`, `get_neighbors`, `get_community`, `get_section`, `graph_stats`, `shortest_path`, `import_cycles`, `god_nodes`, PR triage), CLI. **No vector store** (explicit).
- **Files inspected:** `ARCHITECTURE.md`, `graphify/{manifest.py,cache.py,hooks.py,serve.py,skill.md}`, `LICENSE`.

### 1.11 RepoAgent (`OpenBMB/RepoAgent`)
- **Meta:** Apache-2.0 · Python · 1,061★ · active (paper arXiv 2402.16667).
- **Produced:** per-file/per-object Markdown docs. `ChangeDetector` reads **staged git diff**, parses hunks (`@@ -a,b +c,d @@`), maps changed lines onto AST structures (functions/classes incl. parents) via `FileHandler`, regenerates only affected doc sections; project hierarchy JSON (`.project_doc_record`).
- **Freshness:** git diff per commit; **pre-commit hook runs it synchronously** and re-stages generated `.md` before the commit lands.
- **Evidence:** structure names/parents as anchors; no line-level provenance.
- **Agent surface:** CLI (`run/diff/clean`, `--print-hierarchy`), GitHub Action, `chat-with-repo` server.
- **Files inspected:** `README.md`, `repo_agent/change_detector.py`, tree.

### 1.12 gitingest (`coderamp-labs/gitingest`)
- **Meta:** MIT · Python ≥3.8 · 16,215★ · active.
- **Produced:** `(summary, tree, content)` text digest with token counts, `.gitignore` awareness, submodules, private-repo token, URL or local path; web service + CLI + Python API (`ingest`, `ingest_async`).
- **Stored/freshness/evidence:** none (stateless digest).
- **Files inspected:** `README.md`, `pyproject.toml`, `LICENSE`, `src/gitingest/` tree.

### 1.13 code2prompt (`mufeedvh/code2prompt`)
- **Meta:** MIT · Rust · 7,773★ · pushed 2026-11-27 · active.
- **Produced:** codebase → single templated prompt (Handlebars), source tree, git diff/log/branch compare, token estimates, TUI; MCP server; Python SDK (`code2prompt-rs`); an agent skill with a function/class "entity map" (`sem-core`, optional `entity-map`).
- **Stored/freshness:** none.
- **Files inspected:** `README.md`.

### 1.14 zoekt (`sourcegraph/zoekt`)
- **Meta:** Apache-2.0 · Go · 2,103★ · active (2026-11-30).
- **Produced:** **trigram index** shards over git repos/dirs; substring+regexp search, boolean query language, ranking that boosts **symbol matches** (recommends **universal-ctags**), JSON + gRPC APIs, indexserver that syncs from a code host, webserver.
- **Freshness:** reindex per repo (shard-based delta); `zoekt-local-sync` reconciles the index root set (preview by default, `-f` to apply).
- **Evidence:** file:line match snippets only.
- **Files inspected:** `README.md`, `LICENSE`.

### 1.15 universal-ctags (`universal-ctags/ctags`)
- **Meta:** **GPL-2.0** (`COPYING`) · C · the de-facto symbol indexer used by zoekt.
- **Produced:** `tags` file (symbol, kind, file, pattern/line). No knowledge/claims; regenerate to refresh.
- **License note:** GPL-2.0 means **no code reuse** in Apache-2.0 RepoWiki; usable only as an *optional external binary* invoked by the user.

### 1.16 tree-sitter (`tree-sitter/tree-sitter`)
- **Meta:** MIT (badge; not opened → **UNVERIFIED**) · Rust/C · 27,640★ · active.
- **Role:** incremental parser underpinning Aider repomap, Repomix `--compress`, Graphify AST extraction, CodeWiki analyzers, Serena-adjacent tooling. Storage/freshness/evidence: N/A (a library).

### 1.17 Conventions (non-code, cite docs)
| Convention | Status | Mechanism | Gap vs RepoWiki |
|---|---|---|---|
| **AGENTS.md** (https://agents.md/) | Adopted by 60k+ repos, stewarded by Agentic AI Foundation (Linux Foundation) | freeform Markdown, nearest-file-wins, nested per package | no schema, no freshness, no citations — exactly what RepoWiki should *feed*, not replace |
| **llms.txt v2.1** (https://llmstxt.org/) | proposal, widely adopted by doc platforms (Mintlify/GitBook/Wix), Lighthouse audit | H1 + blockquote + `Base URL:` + H2 link lists to `.md` pages | web-docs discovery only; no repo knowledge entries |
| **Cline Memory Bank** (https://docs.cline.bot/best-practices/memory-bank) | docs-only methodology | 6 fixed `.md` files in `memory-bank/`, "read ALL at task start", manual "update memory bank" | full-document always-loaded (no progressive disclosure), no hashes/verification |
| **Continue** (https://docs.continue.dev/guides/codebase-documentation-awareness) | docs | `.continue/rules` Markdown; `@Codebase`/`@Docs` **deprecated** in favor of agent tools + MCP (Context7/DeepWiki MCP) | rules are static text; no repo knowledge engine |
| **OpenHands microagents** | **UNVERIFIED current state**: `All-Hands-AI/OpenHands` tree has no `microagent` dir; search returns nothing; repo now uses `.agents/skills` + `AGENTS.md`. Historical `.openhands/microagents/*.md` (trigger-scoped knowledge) could not be confirmed in the current tree. | — | trigger-scoped snippets ≈ a read-only knowledge layer |

---

## 2. Cross-comparison

| Project | License | Lang | ★ (2026-12-01) | Last activity | Produces | Stores | Retrieval | Freshness | Evidence/citation | Agent surface | Runtime burden |
|---|---|---|---|---|---|---|---|---|---|---|---|
| OpenWiki | MIT | TS | 18.2k | 2026-11-27 | linked wiki + claims | Markdown + JSON sidecars | **FTS5 BM25** sections → read section | **per-evidence SHA-256 version + preflight stale/unresolved** | `repo://path#L..` + verified frontmatter | MCP+skills (10 hosts), CLI | Node ≥22 only |
| DeepWiki-open | MIT | Py/TS | 18.5k | 2026-11-26 | LLM wiki | pickle LocalDB + JSON cache | **FAISS embeddings** | none (pkl presence) | snippet-grounded line numbers | REST/web | Docker+embeddings+LLM |
| RepoDocs | MIT | Py | 9 | 2026-07-22 | source-cited wiki | md + `.hashes.json` | none (browse HTML) | **per-file SHA-256 per page** | **blocking citation gate** `path:La-Lb` | CLI (agent-driven) | Python + agent CLI |
| CodeWiki | MIT | Py | 1.9k | 2026-11-27 | module wiki | docs + graph json | none (MCP tools for analysis) | **graph diff + tree repair + stale scan** | file links per page | CLI, MCP, Docker | Py + Node at install |
| Repomix | MIT* | TS | 29.5k | 2026-12-01 | packed prompt | single file | N/A (grep by agent) | none | path+line markers | CLI, MCP, skill | Node only |
| Aider repomap | Apache-2.0 | Py | 50.3k | active 2026-12-01 | ranked symbol map | tag cache | **PageRank over def/ref graph** | mtime cache | file:line snippets | internal to Aider | Py |
| Serena | GPL-3.0 / MIT(SolidLSP) | Py | 31.9k | active 2026-12-01 | live symbol ops + memories | `.serena/memories/*.md` | **LSP** (symbols/refs/hierarchy) | none | none | MCP, REPL | uv + language servers |
| Context7 | MIT (client only) | TS | 65.7k | active 2026-12-01 | library docs context | private server | server-side | server-side (**UNVERIFIED**) | doc snippets | MCP, CLI+skill | Node or remote |
| Graphify | Apache-2.0+MIT | Py | 155.6k | 2026-11-30 | knowledge graph + reports | `graph.json` + caches + manifest | graph query/path/explain, `get_section` | **content-hash manifest + versioned AST cache + detached git hooks** | `source_file`/`source_location`, EXTRACTED/INFERRED/AMBIGUOUS | skill(15 hosts), MCP, CLI | Py ≥3.11 |
| RepoAgent | Apache-2.0 | Py | 1.1k | 2026-11 (active) | per-object docs | md + hierarchy json | none | **staged git diff → AST structures** | structure names | CLI, pre-commit | Py + OpenAI key |
| gitingest | MIT | Py | 16.2k | active 2026-12-01 | text digest | file | none | none | none | CLI/API/web | Py |
| code2prompt | MIT | Rust | 7.8k | 2026-11-27 | templated prompt | file | none | none | path headers | CLI, MCP, SDK | single binary |
| zoekt | Apache-2.0 | Go | 2.1k | 2026-11-30 | trigram index | shards | **trigram/regex + ctags symbol boost** | reindex | file:line | CLI, HTTP, gRPC | Go service |
| ctags | **GPL-2.0** | C | — | active | symbol tags | tags file | grep | regenerate | line refs | CLI | binary |
| tree-sitter | MIT* | Rust/C | 27.6k | 2026-12-01 | AST | — | — | — | — | library | — |
| he-yufeng/RepoWiki | MIT | Py | 315 | 2026-11-30 | wiki + static maps | md + SQLite cache | **TF-IDF** | `.repowiki-state.json` + content-hash cache | `file:start-end` footers | CLI, web | Python+litellm |

`*` license badge seen, LICENSE file not opened → **UNVERIFIED**.

---

## 3. Three lists for RepoWiki

### (1) Adopt directly (license-compatible: MIT/Apache-2.0, attribution kept)
| Mechanism | Source (license) | Why it fits |
|---|---|---|
| **Per-evidence opaque version token** = `algo:sha256:<hash>` + line-range relocation metadata (selected-line count, first/last line hashes, ±3 context hashes) | OpenWiki, MIT (`resolver.ts`) | Exactly "per-source hash freshness"; survives line moves without false staleness; ambiguity ⇒ `unknown` instead of a guess |
| **Deterministic preflight** resolving every evidence version → `stale` / `unresolved` before any planning | OpenWiki, MIT (`preflight.ts`) | Lazy invalidation without model calls; maps 1:1 onto RepoWiki `fresh/stale/unknown` |
| **Claim sidecar schema** (`schemaVersion`, `pageVersion`, `claims[{id,statement,evidence[]}]`, optional `verification{by,at}`) with zod-strict validation + duplicate-id/resource rejection | OpenWiki, MIT (`store.ts`) | Typed entries + evidence + verification state, JSON-portable |
| **Blocking citation gate**: label↔href agreement, path containment, `b <= line_count`, strip code/HTML comments, "content page needs ≥1 citation", deterministic `repair_citations` for honest-but-malformed | RepoDocs, MIT (`citations.py`) | Validation of external-agent submissions; converts "citations" from prose into a gate |
| **Pure page-decision function** over `{path: sha256}` + crash-resume persistence per page | RepoDocs, MIT (`generate.py`) | Minimal, testable incremental engine |
| **FTS5 section index** with BM25 weights, term-coverage + path-hint re-ranking, compact excerpt → section-addressed read (GitHub-compatible anchor slugging incl. duplicate suffixes) | OpenWiki, MIT (`retrieval/wiki.ts`) | L2→L3 progressive disclosure with `database/sqlite` + FTS5, zero new deps |
| **MCP generation lifecycle** `begin → submit_plan → next_page → submit_page → finish` with sparse per-page claim operations (`add/confirm/update/retract`) | OpenWiki, MIT (`run.json` + README) | The transaction shape for External-Agent mode, including "refuse to finish until durable" |
| **Managed instruction block** `<!-- OPENWIKI:START -->…<!-- END -->` in AGENTS.md/CLAUDE.md, leaving user text untouched | OpenWiki, MIT | Non-destructive AGENTS.md integration |
| **AST cache namespaced by extractor version + schema + grammar**; semantic cache unversioned but content-hash + prompt-fingerprinted; `partial` markers keep truncated files re-queueable | Graphify, Apache-2.0 (`cache.py`) | Prevents "parser fix serves stale results" — a class of bug RepoWiki will hit |
| **Content-hash manifest → `detect_incremental`** + **detached** git-hook rebuild with shrink guard | Graphify, Apache-2.0 (`hooks.py`) | RepoWiki wants *mark-only* hooks; take the detached-launch + guard patterns, drop the rebuild |
| **`get_section` re-reads the heading body from the live file at read time** (never stores ranges) | Graphify, Apache-2.0 (`sections.py` per `ARCHITECTURE.md`) | Evidence range drift solved at L4 with zero storage |
| **Edge confidence vocabulary** `EXTRACTED / INFERRED / AMBIGUOUS` + `rationale` attributes | Graphify, Apache-2.0 | Evidence state for structural facts; honesty without an LLM |
| **Tree-sitter tags → def/ref graph → PageRank with personalization → binary-search token budget** | Aider, Apache-2.0 (`repomap.py`) | Ranked L2 candidates; deterministic, no model |
| **Snippet-anchored line recovery** (search verbatim snippet in the real file; ignore LLM line numbers) | DeepWiki-open, MIT (`codemap.py`) | Cheap correctness win for LLM citations |
| **OKF-style frontmatter** (`type`, `sources`, `verified{by,at}`, `generated{by,at}`) for export | OpenWiki + Google OKF spec | Optional portability layer; do not make it the storage format |

### (2) Reference the design, re-implement independently (GPL, closed backend, or too LLM-coupled)
| Mechanism | Source | Why not copy, and what to take |
|---|---|---|
| LSP symbol semantics + `mem:` reference-integrity memory graph | Serena (**GPL-3.0** app) | GPL forbids reuse. Take the idea: optional LSP layer for `interfaces`/`invariants` verification; reference integrity for cross-entry links |
| Recursive module clustering + graph-diff page routing + tree repair + stale-name scan | CodeWiki, MIT | MIT allows reuse, but the implementation is welded to "graph = module tree = page". Re-implement as `modules`/`architecture` entry routing keyed by symbol/entry ids |
| Diff-hunk → AST structure mapping | RepoAgent, Apache-2.0 | Trivial to write (30 lines): map changed line ranges to enclosing symbols; use it to compute *which entries* are affected |
| Versioned library-docs index | Context7 (backend private) | Concept only: dependency-version-aware docs are a separate knowledge namespace in RepoWiki (e.g. `interfaces` entries citing a pinned dep version) |
| Trigram index | zoekt, Apache-2.0 | Only if FTS5 + symbol index measurably fails; a Go n-gram index is a large detour |
| Memory-bank-shaped "always read everything" | Cline (docs) | Take the *file taxonomy* as a naming prior, reject the load-everything behavior |

### (3) Does not fit RepoWiki's goals
| Mechanism | Source | Reason |
|---|---|---|
| Embeddings + FAISS + pickled LocalDB | DeepWiki-open | Needs an embedding model/key, vector artifact, full re-embed on change; violates "no vector DB / minimal deps"; empirically unnecessary (see §5) |
| Docker/Postgres/Next.js stack, hosted SaaS | DeepWiki, `parbhatkapila4/RepoDocs`, Context7, DeepWiki SaaS | Violates single-binary/local-first |
| Packing the whole repo into one prompt | Repomix, gitingest, code2prompt | Token blow-up, no freshness, no progressive disclosure; at best an *export* target |
| Synchronous pre-commit doc generation that rewrites and commits docs | RepoAgent | Violates "git hooks only mark invalidation"; makes commits slow and model-dependent |
| LLM semantic extraction of docs/PDFs/images into the graph | Graphify semantic path | Out of scope for v1; costs tokens per file and is not repo-knowledge-critical |
| Paid JetBrains plugin / REPL / debugger surfaces | Serena | Different product; complementary, not core |
| Freeform always-loaded memory files | Cline Memory Bank | No schema, no verification, no freshness — anti-thesis |
| GPL-2.0 ctags as a linked dependency | universal-ctags | License-incompatible; may be an *optional external binary* only |

---

## 4. Does anything already do "typed entries + per-source hash freshness + progressive disclosure CLI for agents"?

**Closest: OpenWiki.** Scorecard:

| RepoWiki pillar | OpenWiki | RepoDocs | CodeWiki | Graphify |
|---|---|---|---|---|
| Typed knowledge entries | ~ (`type` frontmatter is OKF concept type, not a 12-class taxonomy) | ✗ (pages by slug) | ~ (modules only) | ✗ (nodes/edges) |
| Per-source hash freshness | **✓** (per-evidence SHA-256 + relocation) | **✓** (per-file SHA-256 per page) | ✗ (graph diff) | **✓** (manifest hashes) |
| fresh / stale / unknown as first-class state | ~ (internal `stale`/`unresolved` issues; no public status field) | ~ (regenerate/skip only) | ✗ | ✗ |
| Progressive disclosure (L0→L4) | **✓** (skill → search → section read → provenance on request) | ✗ | ✗ | ~ (skill → graph query → section) |
| Evidence verification command | ~ (preflight; no user-facing `verify`) | **✓** (`lint` reports; gate blocks publish) | ✗ | ~ (health check) |
| Local-first, no service | ~ (Node, but no daemon) | ~ (needs agent CLI) | ✗ (needs LLM/subscription) | ✓ |
| Single static binary | ✗ (Node) | ✗ | ✗ | ✗ |
| External-agent task validation + provenance ledger + snapshot publish | ~ (MCP lifecycle + claims; no publishable snapshot/provenance ledger) | ✗ | ✗ | ✗ |
| Dual mode (embedded model *and* external agent) | **✓** (native CLI agent + host agent) | ~ (agent only) | ~ (API key or subscription or MCP) | ~ (AST free; semantic via host agent) |

**Verdict:** no project combines (a) a **fixed typed-entry taxonomy**, (b) **per-source hash versions with an explicit fresh/stale/unknown state machine**, (c) **progressive disclosure as a CLI contract with L0–L4**, and (d) **single-binary Go/local-first/no-daemon**. OpenWiki is the closest and is the one project that could be read as "already doing RepoWiki's thesis in Node". That is the single biggest strategic risk: RepoWiki must win on (a)+(d) plus a **verifiable submission pipeline** (validate → record provenance → publish snapshot), which OpenWiki explicitly does not do (it validates claims, but has no snapshot/publish ledger).

**Real gap RepoWiki can fill:**
1. **Typed entries as the storage primitive** — overview/architecture/modules/interfaces/workflows/invariants/decisions/testing/troubleshooting/lessons as first-class rows with per-type validation, not freeform Markdown pages. Everyone else stores prose and hopes structure emerges.
2. **Freshness as a queryable state machine** (`fresh|stale|unknown`) with **partial** staleness (one of three sources changed), exposed to agents ("give me only entries that are `fresh` and cite `testing`"), and to git hooks as *mark-only* invalidation. Only OpenWiki has the hash machinery; nobody exposes it as a filterable state.
3. **Single Go binary + SQLite, zero Node/Python/Docker/vector-DB** — every verified competitor fails this.
4. **External-agent submission protocol with validation + provenance ledger + snapshot publish** — RepoDocs gets as far as gating citations; nobody validates *typed entries* and records *who/what model/which source versions* produced them, then publishes an addressable snapshot.
5. **Ops/agent knowledge that prose wikis miss**: `invariants`, `decisions`, `lessons`, `troubleshooting` — no surveyed project models these at all (CodeWiki's artifact-aware generation is the nearest analogue, and only for build/deploy).

---

## 5. Is embedding/vector retrieval demonstrably necessary?

**No — not for agent use at repo scale, and the highest-maturity projects prove it.**

Evidence:
- **OpenWiki** (18.2k★, 10 agent hosts): FTS5 BM25 over sections; explicitly "local, read-only, model-free" retrieval. **No embeddings.**
- **Graphify** (155.6k★ observed): "local deterministic AST parsing, every edge explained, **no vector store**"; retrieval = graph traversal + trigram-ish label matching + `get_section`.
- **Aider** (50.3k★): PageRank over a def/ref graph rendered into a token budget — the canonical "repo map" result, no embeddings.
- **zoekt** (Sourcegraph scale): trigram index + ctags symbol boost; production search for enormous monorepos.
- **Serena** (31.9k★): LSP symbol/reference queries, no index at all.
- **he-yufeng/RepoWiki**: deliberately TF-IDF with persisted per-file chunks, "no embeddings service".
- **DeepWiki-open** and RepoDocs-RAG SaaS are the *only* surveyed embedding users, and both pay for it: mandatory embedding model/key, multi-GB pickles, full re-embed on any change, no incremental freshness.

Counter-evidence worth noting (**UNVERIFIED** as a measured claim): Graphify's `benchmark.py` compares corpus tokens vs subgraph tokens (token reduction, not retrieval quality); CodeWiki reports rubric-score gains from *graph completeness*, not from embeddings. No surveyed project publishes a head-to-head "BM25 vs embeddings" retrieval eval for agent tasks.

**Recommendation for RepoWiki:** SQLite FTS5 (BM25) + symbol/section index + PageRank-style graph ranking covers L2. Keep embedding retrieval as an **optional, pluggable, pre-computed** index (never a runtime dependency, never required for freshness), and only add it if a measured eval shows FTS5 misses paraphrase queries that matter. Also note RepoDocs' `REPODOCS_BACKEND` and OpenWiki's 10-host integrations confirm the real bottleneck is *citation honesty and freshness*, not semantic recall.

---

## 6. UNVERIFIED / limitations

- `local://research/oss-survey.md` **was not written**: no file-write or shell tool in this agent's toolset (read-only role). Content above is the intended file.
- **AgentWiki**: no canonical OSS project; all candidates low-maturity or proprietary → claims **UNVERIFIED**.
- **OpenHands microagents**: not present in the current `All-Hands-AI/OpenHands` tree (`.agents/skills` + `AGENTS.md` instead); historical behavior **UNVERIFIED**.
- **Context7** freshness/parsing internals: backend is private per README → **UNVERIFIED**.
- Licenses marked `*` (Repomix, tree-sitter) read from badges only, LICENSE file not opened → **UNVERIFIED**.
- **Graphify 155.6k★** is an API-reported value on 2026-12-01; plausibility not independently corroborated → treat as a trend signal.
- Star counts/dates are snapshots; `adapters`/mirror metrics were not cross-checked against a second source.
- DeepWiki-open's Postgres/Docker requirement is from its README comparison table, not from `docker-compose.yml` inspection.
- No runtime benchmarks were executed (read-only, no shell); all performance/cost figures quoted (e.g. CodeWiki `$0.34` vs `$21.48`) are **the projects' own claims**, not measured here.
- Aider last-commit date not fetched (SHA only: `5dc9490`); activity inferred from `updated_at`.