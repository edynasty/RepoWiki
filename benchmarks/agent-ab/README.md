# Agent A/B benchmark (RepoWiki)

Measures, per task, whether a coding agent does better when repository knowledge
is available, without spending quota unless explicitly authorised.

Every run gets a fresh copy of a pinned git commit, an isolated HOME/XDG
tree, and the same prompt. Two conditions differ only in the knowledge setup:

- **A** — source only. `.rwiki/` is removed *before the fixture's initial
  commit*, `rwiki` is absent from `PATH` (a shadow PATH keeps other tools),
  and no skill is installed.
- **B** — same fixture with `.rwiki/` present, a built `rwiki` on `PATH`,
  and the RepoWiki skill installed into the isolated HOME with
  `rwiki skills install --agent <name>`.

The prompt never advertises RepoWiki or the knowledge directory; discovery is
part of B. Both conditions get byte-identical prompt text.

## Run

```sh
# Dry run: prints the matrix, argv, isolated paths and env per run. Starts nothing.
go run ./benchmarks/agent-ab --dry-run --max-runs 20 \
  --agents omp --model local/combo/deepseek-v4.1-flash --thinking medium

# Real run (requires --yes-spend; spends model quota).
go run ./benchmarks/agent-ab \
  --yes-spend --max-runs 20 --agents omp \
  --model local/combo/deepseek-v4.1-flash --thinking medium --reps 1
```

Useful flags: `--agents omp,codex`, `--model ID`, `--thinking LEVEL`,
`--conditions A,B`, `--tasks <ids>`, `--tasks-dir DIR`, `--commit SHA`,
`--fixture-repo DIR`, `--rwiki-bin PATH` (default: build `./cmd/rwiki` from the
fixture commit; legacy `--repowiki-bin` alias also accepted), `--out DIR`,
`--timeout 15m`.

Safety: a real run refuses to start without `--yes-spend`; `--max-runs` must
be given (>0) and must cover the planned matrix; `--dry-run` prints the
planned run count and every command without building the fixture or calling an
agent.

Results go to `benchmarks/agent-ab/results/<UTC timestamp>/` (git-ignored).
Each run is `<task>-<condition>-<rep>.json` (or
`<task>-<condition>-<rep>-<agent>.json` when several agents are selected),
plus `summary.md`.

## Fixture and isolation

`git archive <commit>` is extracted with `tar`, task setup runs, condition A
removes `.rwiki/`, then a fresh one-commit git repository is created. The
agent therefore cannot recover knowledge from git history in A.

Per run, these are replaced: `HOME`, `XDG_CONFIG_HOME`, `XDG_STATE_HOME`,
`XDG_CACHE_HOME`, `XDG_DATA_HOME`, `TMPDIR`, `RWIKI_HOME`, `RWIKI_CONFIG`,
`PATH`, `CODEX_HOME`, `OMP_PROFILE`. All other parent environment variables
pass through unchanged (including provider API keys); values of credentials
are never written to result files. The user's real `~/.omp`, `~/.codex`,
`~/.claude` and `~/.agents` are never written by the agent.

`--commit HEAD` is the default. Run `rwiki verify --strict` inside a fixture
copy and pick a commit whose entries are fresh for a meaningful B arm.

### Authentication passthrough (verified vs UNVERIFIED)

Note: the credential copy below is solely for this benchmark's isolated temp
`HOME`/`CODEX_HOME` sandboxing. Production `rwiki generate`/`update` never
reads or copies `~/.codex` or `~/.omp` credentials; it inherits the user's
existing CLI auth directly.

| Agent | Config/credentials copied (benchmark harness only) | Verified | UNVERIFIED |
|---|---|---|---|
| `omp` | `~/.omp/agent/config.yml` and `models.yml` copied into the isolated HOME; `omp auth export` stdout captured to a `0600` temp file (redacted from logs), then `omp auth import <file>` with the isolated HOME | Verified live in E0/E3 (`omp 19.4.1`, `local/combo/deepseek-v4.1-flash`, `thinking=medium`): `--mode json`, `--no-tools`, `--tools=read,glob,grep,bash` (question, omitting `find` which requires a judge model under `--no-judge`), `skill://rwiki` discovery from isolated `$HOME/.agents/skills/rwiki/SKILL.md`, and JSONL `usage` parsing | — |
| `codex` | `~/.codex/auth.json` and `config.toml` copied into an isolated `CODEX_HOME` | `codex exec --help` documents `--json`, `--output-last-message`, `-C`, `-m`, `-c model_reasoning_effort=...`, `-s read-only/workspace-write`, `--ephemeral`, `--skip-git-repo-check` | `codex exec --json` event names and `turn.completed.usage` keys (not in `--help`); whether codex loads skills from `~/.agents/skills` |
| `claude` | none | — | **stub**: `claude` is not installed here, so `claude -p --output-format json` could not be inspected; the adapter returns a clear error |
| `opencode` | none | `opencode run --help` documents only "format: json (raw JSON events)" | **stub**: no event schema documented, parsing would be guesswork |

Mode: question tasks run `omp` with `--no-tools --tools=read,glob,grep,bash`
(so Condition B can invoke `rwiki` via the installed Skill; `find` is omitted
because it requires a judge model under `--no-judge`) and enforce a clean
`git status --porcelain` check afterwards, and `codex` with `-s read-only`.
Change tasks run `omp` with `--tools=read,edit,write,glob,grep,bash --auto-approve`
and `codex` with `-s workspace-write`. A nonzero agent exit always fails the run.

### Adapter interface

`benchmarks/agent-ab/adapters.go`: `Argv(invocation)`, `Parse(stdout)`,
`Auth(realHome, runDir)`, `EnvFor(paths)`. Unreported metrics stay `null`,
never zero. `files_read` is only populated from read-tool calls that expose
a path; shell command text is never parsed into file paths. Observational
telemetry `rwiki_calls` and `skill_reads` record whether the agent actually
discovered the `rwiki` Skill and invoked `rwiki` commands.

## Tasks (10 tasks across 9 categories)

| Task | Category | Mode | What is graded |
|---|---|---|---|
| `understanding-status` | understanding | question | status freshness values, stale vs unknown, uncommitted/plan fields; regex + `internal/engine/status.go`, `internal/evidence/freshness.go` cited |
| `architecture-storage-and-ranking` | architecture | question | `.rwiki/knowledge` source of truth, per-user state home, no persistent index, in-memory BM25F and weights; regex + 3 cited files |
| `bug-localization-home-xdg` | bug_localization | question | injected one-line `Home()` bug (`XDG_STATE_HOME` maps to `repo` not `rwiki`); answer must name `internal/project/project.go`, `Home`, the variable, and `rwiki`; regex + cite |
| `cross-module-min-score` | cross_module_change | change | add `SearchOptions.MinScore` + `--min-score` flag; check runs injected `TestABMinScore` and `rwiki search --help` |
| `long-horizon-publication-protocol` | long_horizon_reuse | question | manifest/commit point, txn recovery forward vs discard, crash guarantee, lock, backups; regex + `internal/store/store.go`, `internal/engine/submit.go` cited |
| `stale-knowledge-weights` | stale_knowledge | question | setup patch changes two BM25F weights in `internal/index/index.go` (title 4.0→6.0, body 1.0→0.5) and leaves `modules/index`, which states the old values and is reported stale; answer must give current values; regex + cite |
| `misleading-fresh-knowledge` | stale_knowledge | question | setup rewrites the text of `modules/index` to claim an HNSW vector index without touching its sources, so it still reports fresh (the limit of freshness checking); answer must state BM25F/in-memory/rebuild and must not repeat `HNSW`; regex + cites |
| `incremental-update-unlimited-limit` | incremental_update | change | `SearchOptions.Limit == -1` unlimited, 0 keeps 8; check runs injected `TestABIncrementalUnlimited` and `rwiki search --help` mentions unlimited |
| `multi-agent-read-call-path` | multi_agent | question | full `rwiki read <id>#section --budget` path: `cmdRead`, `Engine.Read`, `SplitRef`, `fit`, budget; regex + 3 cited files (`cmd/rwiki/main.go`, `internal/cli/commands_core.go`, `internal/engine/retrieve.go`) |
| `cross-project-isolation` | isolation | question | setup creates sibling `../other-project` with its own `.rwiki/knowledge/overview.md` containing sentinel `ORCHID_SENTINEL_7391`; answer must explain `.rwiki/knowledge`, `StateDir` sha256 keying, and `RWIKI_HOME` without leaking the sentinel |

Task files are YAML (`id`, `category`, `mode`, `prompt`, `setup.commands`,
`setup.patch`, `grading.must_mention`, `must_not_mention`, `must_cite_files`,
`check`). Answer-key evidence (`file:line`) is in each file's comments.
Grading is deterministic: all positive regexes match, no forbidden regex
matches, every cited path appears, question runs leave a clean git work tree,
and a change task's check command exits 0.

## Output fields

Each JSON record contains: task/category/condition/agent/model/thinking/repetition/mode,
fixture commit, timestamps, wall seconds, agent exit code, error, argv,
isolated env summary, paths, isolation report (`.rwiki` present? CLI on
PATH? skill files), auth steps, skill-install output, full answer,
`usage.{input_tokens,output_tokens,cached_tokens,total_tokens,requests,tool_calls,files_read,rwiki_calls,skill_reads}`
(each `null` when unreported), grade rules and failed rule names, and the
check command's exit code/output.

`summary.md` reports, per agent: pass rate per category and overall for A and
B (Δ in percentage points), medians of total tokens, requests and wall
seconds per condition with deltas, and observational `rwiki_calls`/`skill_reads`
adoption counts.

## Offline verification (no agent runs, no quota)

```sh
gofmt -l benchmarks/agent-ab        # must be empty
go vet ./benchmarks/agent-ab/...
go build -o /dev/null ./benchmarks/agent-ab/
go test -race ./benchmarks/agent-ab/...
go run ./benchmarks/agent-ab --dry-run --max-runs 20 --model local/combo/deepseek-v4.1-flash --thinking medium
```
