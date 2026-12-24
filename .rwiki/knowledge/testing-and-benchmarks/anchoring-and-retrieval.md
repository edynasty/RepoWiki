---
schema: 1
id: testing-and-benchmarks/anchoring-and-retrieval
kind: testing
title: Anchoring and Retrieval Benchmarks
summary: Documents the two offline quality harnesses under benchmarks/anchoring/ and benchmarks/retrieval/ that measure citation freshness across git history and BM25F retrieval against local embedding models. Read before modifying either harness, interpreting docs/BENCHMARKS.md sections 4-5, or revisiting ADR-0003 or anchor-based line citations.
tags:
  - testing
  - benchmarks
  - anchoring
  - freshness
  - retrieval
  - bm25f
  - embeddings
  - rrf
scope:
  - /benchmarks/anchoring/
  - /benchmarks/retrieval/
sources:
  - path: benchmarks/anchoring/main.go
    lines: 79-105
    hash: fbb9b05ad00acdd0
    anchor: 4b6e4f1af8038547
  - path: benchmarks/anchoring/main.go
    lines: 107-116
    hash: fbb9b05ad00acdd0
    anchor: 8f833fd391316d01
  - path: benchmarks/anchoring/main.go
    lines: 119-165
    hash: fbb9b05ad00acdd0
    anchor: e141214d84263055
  - path: benchmarks/anchoring/main.go
    lines: 203-216
    hash: fbb9b05ad00acdd0
    anchor: cf21fc85dc05c554
  - path: benchmarks/anchoring/main.go
    lines: 218-246
    hash: fbb9b05ad00acdd0
    anchor: 8e406af788b45e30
  - path: benchmarks/anchoring/main.go
    lines: 40-45
    hash: fbb9b05ad00acdd0
    anchor: 95f2208eb369a879
  - path: benchmarks/anchoring/main.go
    lines: 248-259
    hash: fbb9b05ad00acdd0
    anchor: bc3e497d97077d87
  - path: benchmarks/anchoring/main.go
    lines: 260-322
    hash: fbb9b05ad00acdd0
    anchor: b4e960b430f9d526
  - path: benchmarks/anchoring/main.go
    lines: 268-276
    hash: fbb9b05ad00acdd0
    anchor: 7a649b33d498d261
  - path: benchmarks/anchoring/main.go
    lines: 323-330
    hash: fbb9b05ad00acdd0
    anchor: f36209599507559b
  - path: benchmarks/anchoring/main.go
    lines: 335-343
    hash: fbb9b05ad00acdd0
    anchor: e95d3a3d1b2f99df
  - path: benchmarks/anchoring/main.go
    lines: 167-201
    hash: fbb9b05ad00acdd0
    anchor: 619ea0e1612e8d8f
  - path: benchmarks/anchoring/main.go
    lines: 53-63
    hash: fbb9b05ad00acdd0
    anchor: 5c8a8f8eba0e5524
  - path: benchmarks/anchoring/main.go
    lines: 344-400
    hash: fbb9b05ad00acdd0
    anchor: 6f0cfde62d8713b4
  - path: benchmarks/anchoring/main.go
    lines: 409-436
    hash: fbb9b05ad00acdd0
    anchor: 2f0f571c47b093ae
  - path: benchmarks/anchoring/results/sub2api.json
    lines: 1-27
    hash: b42cdad6788525e7
    anchor: f194f02a6568f080
  - path: benchmarks/anchoring/results/sub2api.json
    lines: 115-117
    hash: b42cdad6788525e7
    anchor: be6795362c944a56
  - path: docs/BENCHMARKS.md
    lines: 191-265
    hash: 5da706900f6d9516
    anchor: e697c5c4fb5d0d4a
  - path: benchmarks/retrieval/eval.py
    lines: 96-101
    hash: d57707447574378c
    anchor: 535d0b6969dfe961
  - path: benchmarks/retrieval/eval.py
    lines: 40-52
    hash: d57707447574378c
    anchor: 32d642fcbc7fd4e3
  - path: benchmarks/retrieval/eval.py
    lines: 55-66
    hash: d57707447574378c
    anchor: d258b9a5d6438797
  - path: benchmarks/retrieval/eval.py
    lines: 69-73
    hash: d57707447574378c
    anchor: 8484329ab02294b0
  - path: benchmarks/retrieval/eval.py
    lines: 113-114
    hash: d57707447574378c
    anchor: e5bec10ffecbc6b5
  - path: benchmarks/retrieval/eval.py
    lines: 116-117
    hash: d57707447574378c
    anchor: 7f8966a8511e997f
  - path: benchmarks/retrieval/eval.py
    lines: 30-37
    hash: d57707447574378c
    anchor: 7345c3c97a2ff3df
  - path: benchmarks/retrieval/eval.py
    lines: 119-143
    hash: d57707447574378c
    anchor: 29a3fbff1d31f0c8
  - path: benchmarks/retrieval/eval.py
    lines: 76-81
    hash: d57707447574378c
    anchor: ff97c34d1f0413a9
  - path: benchmarks/retrieval/eval.py
    lines: 139-140
    hash: d57707447574378c
    anchor: 33631e650b83a6e4
  - path: benchmarks/retrieval/queries.json
    lines: 1-30
    hash: 1b39b07e90c710e2
    anchor: 72ed28ce516d68b2
  - path: benchmarks/retrieval/queries.json
    lines: 348-413
    hash: 1b39b07e90c710e2
    anchor: 62728630d929577e
  - path: benchmarks/retrieval/eval.py
    lines: 84-93
    hash: d57707447574378c
    anchor: 2247e8e3dcb1334b
  - path: benchmarks/retrieval/eval.py
    lines: 106-166
    hash: d57707447574378c
    anchor: 9fe522a76d807a6e
  - path: benchmarks/retrieval/results.json
    lines: 1-60
    hash: 10b363b00a0a4393
    anchor: 3157539a27dfe4e9
  - path: benchmarks/retrieval/results.json
    lines: 210-306
    hash: 10b363b00a0a4393
    anchor: 21637fbb362f0e42
  - path: docs/BENCHMARKS.md
    lines: 116-189
    hash: 5da706900f6d9516
    anchor: 974523efd2bda28b
  - path: benchmarks/retrieval/results.json
    lines: 210-235
    hash: 10b363b00a0a4393
    anchor: c1dfd27a1c4310cd
  - path: docs/BENCHMARKS.md
    lines: 149-156
    hash: 5da706900f6d9516
    anchor: 3853946e7b591266
  - path: benchmarks/retrieval/results.json
    lines: 236-254
    hash: 10b363b00a0a4393
    anchor: a826f8a1a5d34953
  - path: docs/BENCHMARKS.md
    lines: 166-172
    hash: 5da706900f6d9516
    anchor: cf4e12768d5c4766
  - path: docs/adr/0003-in-memory-bm25f-no-embeddings.md
    lines: 17-55
    hash: a37015bc2b980f94
    anchor: 36a73dd94a5a4646
  - path: docs/BENCHMARKS.md
    lines: 186-188
    hash: 5da706900f6d9516
    anchor: f211de9dc0561fb4
  - path: docs/BENCHMARKS.md
    lines: 277-279
    hash: 5da706900f6d9516
    anchor: aabbd6bcbc6850be
  - path: docs/BENCHMARKS.md
    lines: 260-264
    hash: 5da706900f6d9516
    anchor: 55b868e9a410d665
  - path: benchmarks/anchoring/main.go
    lines: 431-433
    hash: fbb9b05ad00acdd0
    anchor: 73273fc79f596273
  - path: docs/BENCHMARKS.md
    lines: 179-185
    hash: 5da706900f6d9516
    anchor: 053bad91d19301bd
related:
  - testing-and-benchmarks
  - knowledge-engine/evidence-and-freshness
  - knowledge-engine/bm25f-search-index
  - architecture
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T061529Z-02d487
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:16:33Z"
scope_state:
  files: 9
  hash: d81b953f2ce6437e
---

## Overview

Two standalone offline harnesses back RepoWiki's freshness and search policies
in `docs/BENCHMARKS.md` (see `testing-and-benchmarks` for the rest of the test
and benchmark suite):

- `benchmarks/anchoring/main.go` replays real git history read-only and checks
  sampled line-range citations via `internal/evidence.Checker` against `file`,
  `lines`, and `anchor` staleness policies.
- `benchmarks/retrieval/eval.py` evaluates the real `rwiki search --json`
  command (`bm25` and `bm25:translated`) against three CPU
  `sentence-transformers` embedding models and Reciprocal Rank Fusion hybrids.

```mermaid
flowchart LR
  Repo["Target git repo (read-only)"] --> Anchor["benchmarks/anchoring/main.go"]
  Anchor -->|"internal/evidence.Checker"| AOut["benchmarks/anchoring/results/*.json"]
  KB[".rwiki/knowledge/*.md + queries.json"] --> Eval["benchmarks/retrieval/eval.py"]
  Bin["rwiki search --json"] --> Eval
  Emb["CPU sentence-transformers + RRF_K=60"] --> Eval
  Eval --> ROut["benchmarks/retrieval/results.json"]
  AOut --> Docs["docs/BENCHMARKS.md §5 (anchor policy)"]
  ROut --> Docs4["docs/BENCHMARKS.md §4 (ADR-0003 BM25F)"]
```

## Anchoring harness (`benchmarks/anchoring/`)

### CLI flags and read-only git replay

`main` exposes seven flags: `-repo` (default `.`), `-depth` (default `2000`,
capped to `len(list)/2`), `-n` (default `200` files sampled per horizon),
`-sizes` (default `"10,30,80"`), `-horizons` (default `"1,5,20"`), `-seed`
(default `1`), and `-json` (default `""`), parsing positive integer lists with
`ints` (`benchmarks/anchoring/main.go:79-105`).

All git calls pass `-C <repo>` with `GIT_OPTIONAL_LOCKS=0` so the target
repository is never mutated (`benchmarks/anchoring/main.go:107-116`). To avoid
spawning a process per file version, `newBlobs` keeps one persistent
`git cat-file --batch` pipe; `(*blobs).get` requests `<rev>:<path>`, validates
the `blob` header, and reads `size+1` bytes including the trailing newline
(`benchmarks/anchoring/main.go:119-165`).

`run` builds the replay window with:

1. `git rev-list --first-parent HEAD` to pick `base = list[depth]` and
   `head = list[0]` (`benchmarks/anchoring/main.go:203-216`).
2. `git log --first-parent --reverse --no-renames --format=>%H --name-status base..HEAD`
   to record `M` (modify) and `D` (delete) events per path; events after a
   file's first `D` are ignored so re-adds do not overwrite deletions, and
   renames appear as deletions (`benchmarks/anchoring/main.go:218-246`).
3. `git ls-tree -r --name-only base` filtered by the 20 extensions in
   `sourceExt` (`.go`, `.py`, `.java`, `.kt`, `.scala`, `.c`, `.cc`, `.cpp`,
   `.h`, `.hpp`, `.ts`, `.tsx`, `.js`, `.jsx`, `.vue`, `.rs`, `.cs`, `.rb`,
   `.php`, `.swift`) (`benchmarks/anchoring/main.go:40-45`,
   `benchmarks/anchoring/main.go:248-259`).

### Sampling, stamping, and policy comparison

For each horizon `h`, `run` shuffles candidate files with at least `h` changes
using a deterministic PCG generator (`rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)`),
reads the base blob, skips non-text blobs via `fsx.IsText`, counts normalized
lines (`fsx.Normalize` trimming a final `\n`), and samples one random contiguous
range per `s` in `sizes` where `lines >= s`
(`benchmarks/anchoring/main.go:260-322`). It writes the blob to a temp file
opened through `fsx.Open(tmp, nil, nil)` and calls
`(&evidence.Checker{Root: root}).Stamp(ctx, e)`
(`benchmarks/anchoring/main.go:268-276`, `benchmarks/anchoring/main.go:323-330`).

If the `h`-th change deleted the file, each sampled range increments
`c.N` and `c.Missing` (`deleted`) and skips diffing and timing
(`benchmarks/anchoring/main.go:335-343`). Otherwise `gitTouched` runs
`git diff -U0 --no-color --ignore-space-at-eol <old>:<path> <new>:<path>` and
matches `hunkRe`: pure insertions (`b == 0`) mark a range touched only when
`r.From <= a && a < r.To` (between two lines of the block), while edits or
deletions (`b > 0`) mark it touched when `a <= r.To && a+b-1 >= r.From`
(`benchmarks/anchoring/main.go:167-201`).

`run` then writes the new blob, times
`(&evidence.Checker{Root: root}).Check(ctx, e)`, and classifies every citation
in `cell` (`benchmarks/anchoring/main.go:53-63`,
`benchmarks/anchoring/main.go:344-400`):

- `fileStale`: `fsx.HashBytes(old) != fsx.HashBytes(now)`.
- `SourceOK` / `SourceInPlace`: fresh for both `lines` and `anchor`.
- `SourceMoved`: increments `anchorMoved` and `linesStale`; stays fresh for
  `anchor`.
- Any other state: increments `anchorStale` and `linesStale`; sets
  `fresh = false`.
- `relocated`: `touched[i] && fresh` (git diff touched the range, yet anchor
  still found identical text elsewhere).
- `anchorFalseStale`: `!touched[i] && !fresh` (git diff left the range
  untouched, yet anchor reported it changed).
- `checkNsPerCitation`: total `Check` duration divided by non-deleted citation
  checks.

`printReport` prints a Markdown table where `stale: file`, `stale: lines`, and
`stale: anchor` percentages add `c.Missing` to each policy's counter, while the
raw JSON written via `-json` keeps `deleted` separate
(`benchmarks/anchoring/main.go:409-436`).

### Recorded results layout

Per-repository JSON files live under `benchmarks/anchoring/results/`. Each
report records `repo`, `base`, `head`, `baseDate`, `headDate`, `windowCommits`,
`sourceFilesAtBase`, `sourceFilesModified`, `filesSampledPerHorizon`, `cells`
(keyed `"<size> lines @ +<horizon>"`), and `checkNsPerCitation` — for example
`sub2api` covers 1,348 commits (`2026-06-30` to `2026-12-01`), 2,155 base files,
1,234 modified files, and `183903.1` ns (~183.9 µs) per citation
(`benchmarks/anchoring/results/sub2api.json:1-27`,
`benchmarks/anchoring/results/sub2api.json:115-117`).

Pooled across five repositories (`sub2api`, `llama.cpp`, `DB-GPT`, `nifi`,
`ant-design-pro`; 4,038 citation checks in `docs/BENCHMARKS.md:191-265`):

- `file` marks 100% stale across all sizes and horizons.
- `lines` drifts to 70–79% stale after the 1st change and 94–98% after the 5th.
- `anchor` tracks git closely (44–60% after 1st, 47–81% after 5th, 41–75%
  after 20th), with 0 false-stale alarms and 14 relocated verbatim blocks (0.3%).
- Smaller ranges survive longer: after 1 change, 19% of 10-line blocks vs. 44%
  of 80-line blocks were touched (excluding renames/deletions, which account
  for up to 51% in `DB-GPT`).
- Check latency spans 53–204 µs per citation on Apple M1 Pro.

These findings directly justify RepoWiki's anchor-based line-range citations
and guidance to prefer compact line ranges (`knowledge-engine/evidence-and-freshness`).

## Retrieval harness (`benchmarks/retrieval/`)

### Entry chunking, CLI invocation, and models

`eval.py` takes `--rwiki` (alias `--repowiki`), `--project` (default `.`),
`--queries` (default `queries.json`), and `--out` (default `results.json`)
(`benchmarks/retrieval/eval.py:96-101`). `load_entries` walks
`.rwiki/knowledge`, splits each `.md` file on `"---\n"` into header and body,
and parses YAML `id`, `title`, `summary`, and `tags`
(`benchmarks/retrieval/eval.py:40-52`). `chunks` emits one metadata chunk
(`"{title}. {summary} {tags}"`) followed by one chunk per `'## '` section
prefixed with `"{title}: "` (any preamble before the first `'## '` also forms
a chunk) (`benchmarks/retrieval/eval.py:55-66`).

For `bm25`, `bm25` executes:

```text
<binary> -C <project> search --json --limit <len(ids)> --budget -1 <query>
```

with `RWIKI_HOME` defaulting to `/tmp/rwh/eval-home` so every entry is ranked
(`benchmarks/retrieval/eval.py:69-73`, `benchmarks/retrieval/eval.py:113-114`).
`bm25:translated` re-runs `bm25` using `q["translation"]` when present and
reuses the `bm25` ranking otherwise (`benchmarks/retrieval/eval.py:116-117`).

For dense retrieval, `MODELS` defines three CPU `SentenceTransformer` models
(`device="cpu"`, `normalize_embeddings=True`, `batch_size=32` for chunks) with
their model-specific prefixes (`benchmarks/retrieval/eval.py:30-37`,
`benchmarks/retrieval/eval.py:119-143`):

| Model | Query prefix | Passage prefix |
|---|---|---|
| `BAAI/bge-small-en-v1.5` | `"Represent this sentence for searching relevant passages: "` | `""` |
| `sentence-transformers/paraphrase-multilingual-MiniLM-L12-v2` | `""` | `""` |
| `intfloat/multilingual-e5-small` | `"query: "` | `"passage: "` |

Each entry scores as its highest-similarity chunk via dot product `cv @ v` and
`np.maximum.at(best, owner, sim)`. Hybrid runs (`hybrid:<short>`) fuse `bm25`
and each model's ranking with `rrf` using `RRF_K = 60`, adding
`1.0 / (RRF_K + i + 1)` per 0-indexed rank `i`
(`benchmarks/retrieval/eval.py:76-81`, `benchmarks/retrieval/eval.py:139-140`).

### Queries, metrics, and ADR-0003 justification

`queries.json` holds 48 labelled queries across three categories: 20 `ident`
(code symbols, error codes, config keys), 21 `task` (agent-worded questions),
and 7 `zh` (Chinese questions carrying a literal English `translation` field)
(`benchmarks/retrieval/queries.json:1-30`,
`benchmarks/retrieval/queries.json:348-413`). `eval.py` verifies every
`relevant` entry ID exists, computes `hit@1`, `recall@3`, `recall@5`, and
`mrr` per category plus `all`, records `cost` and `misses@5` (queries with no
relevant entry in the top five), writes JSON, and prints a summary table
(`benchmarks/retrieval/eval.py:84-93`, `benchmarks/retrieval/eval.py:106-166`).

Recorded results on RepoWiki's 28-entry, 239-chunk knowledge base
(`benchmarks/retrieval/results.json:1-60`,
`benchmarks/retrieval/results.json:210-306`,
`docs/BENCHMARKS.md:116-189`):

| Method | `all` (h@1 / R@5 / MRR) | `ident` | `task` | `zh` |
|---|---|---|---|---|
| `bm25` | 0.58 / 0.76 / 0.69 | 0.80 / 0.95 / 0.88 | 0.57 / 0.84 / 0.73 | 0.00 / 0.00 / 0.02 |
| `bm25:translated` | 0.73 / 0.89 / 0.83 | 0.80 / 0.95 / 0.88 | 0.57 / 0.84 / 0.73 | 1.00 / 0.86 / 1.00 |
| `bge-small-en-v1.5` | 0.62 / 0.78 / 0.73 | 0.85 / 0.85 / 0.89 | 0.62 / 0.86 / 0.77 | 0.00 / 0.36 / 0.16 |
| `multilingual-e5-small` | 0.62 / 0.82 / 0.74 | 0.65 / 0.88 / 0.76 | 0.62 / 0.79 / 0.75 | 0.57 / 0.71 / 0.69 |
| `hybrid:multilingual-e5-small` | 0.62 / 0.87 / 0.77 | 0.70 / 0.93 / 0.82 | 0.57 / 0.86 / 0.74 | 0.57 / 0.71 / 0.69 |

Latency and footprint: `bm25` averaged `67.9` ms per CLI invocation including
process start-up; the embedding models indexed 239 chunks in `3.84`–`10.21` s
and queried in `3.4`–`3.7` ms post-load (`max_seq_length` 512 for `bge`/`e5`,
128 for `MiniLM`), requiring 136–476 MB of weights plus a Python/ONNX runtime
(`benchmarks/retrieval/results.json:210-235`, `docs/BENCHMARKS.md:149-156`).

In `misses@5`, `bm25` misses 9 queries (all 7 `zh`, one `task`, and
`decision_needs_record`); `bm25:translated` cuts that to 2:
`decision_needs_record` (missed by every method, a coverage gap) and
`"what stops two agents from overwriting each other's knowledge at the same time"`
(a vocabulary gap resolved by rephrasing) (`benchmarks/retrieval/results.json:236-254`,
`docs/BENCHMARKS.md:166-172`).

Because same-language `task` recall@5 differs by less than one query (`0.84`
vs. `0.86`), BM25F leads on `ident` (`0.95`), and agent-side translation closes
the cross-language gap (`0.86` recall@5), these results underpin ADR-0003: keep
in-memory BM25F with no embeddings or persistent index
(`docs/adr/0003-in-memory-bm25f-no-embeddings.md:17-55`,
`knowledge-engine/bm25f-search-index`).

## Running and caveats

```bash
go run ./benchmarks/anchoring -repo /path/to/any/git/repo -json out.json
python benchmarks/retrieval/eval.py --rwiki /path/to/rwiki --project .
```

(`docs/BENCHMARKS.md:186-188`, `docs/BENCHMARKS.md:277-279`).

Caveats:

- **Anchoring**: random line windows are not agent-chosen function blocks;
  `git diff` detects changed text, not semantic breakage from edits elsewhere
  (`docs/BENCHMARKS.md:260-264`). Also note that the raw JSON `fileStale`,
  `linesStale`, and `anchorStale` counts exclude `deleted`, whereas
  `printReport` adds `deleted` into each policy's stale percentage
  (`benchmarks/anchoring/main.go:335-343`,
  `benchmarks/anchoring/main.go:431-433`).
- **Retrieval**: `eval.py` requires `sentence-transformers`, `numpy`, and
  `PyYAML` and downloads weights on first run; `load_entries` assumes every
  `.md` file under `.rwiki/knowledge` has YAML frontmatter delimited by
  `"---\n"` (`benchmarks/retrieval/eval.py:40-52`). The recorded dataset is
  one 28-entry, 48-query author-labelled corpus, so 1–2 query differences fall
  within noise (`docs/BENCHMARKS.md:179-185`).
