# Benchmarks

What it costs to use RepoWiki, measured, with the decisions the numbers
support. Real-model generation cost and the agent A/B study are reported in
[EVALUATION.md](EVALUATION.md).

Environment for every number below unless stated: Apple M1 Pro (10 cores),
macOS (darwin/arm64), APFS SSD, Go 1.26.5, `CGO_ENABLED=0`, 2026-12-01.
Linux and Windows timings were not measured (**UNVERIFIED**); CI runs the
benchmark suite once per push on Linux as a smoke test only.

## 1. Engine micro-benchmarks

`go test -run '^$' -bench . -benchmem -benchtime 3x ./tests/bench/`
(`tests/bench/bench_test.go`). The synthetic project is a plain directory
with Go files of 60 lines in 50 directories; each entry is about 3.2 KB with
four sections and cites three files with line ranges. Sizes:
1,000 files / 100 entries and 5,000 files / 1,000 entries.

| Benchmark | What it measures | 100 entries | 1,000 entries |
|---|---|---:|---:|
| `LoadIndex` | parse every entry file and build the BM25F index | 26 ms | 161 ms |
| `Search` | one ranked query on a loaded index, incl. freshness of the hits | 4.0 ms | 3.8 ms |
| `ColdSearch` | open + load + index + rank + check hits (a whole `search` minus process start) | 31 ms | 135 ms |
| `Status` | freshness of every entry from a cold engine (reads and hashes every cited file) plus plan summary | 64 ms | 673 ms |
| `Plan` (1,000 / 5,000 files) | module discovery and task list over the file tree | 144 ms | 635 ms |
| `IgnoreWalk` (1,000 / 5,000 files, 2026-12-02, `benchtime=2x`) | Universal Ignore Policy Engine tree walk with root + nested `.gitignore`, `.rwikiignore`, and `!` negations | ~65 ms | ~258 ms |
| `KnowledgeSize` | entry files on disk (`.rwiki/knowledge/`) | 320 KiB | 3,200 KiB |

Universal Ignore Policy Engine benchmarks (Apple M1 Pro, Go 1.26, `benchtime=2x`,
2026-12-02):

- `BenchmarkIgnoreWalk` (`tests/bench/bench_test.go`): ~65 ms at `files=1000`
  and ~258 ms at `files=5000` with root and nested `.gitignore`, `.rwikiignore`,
  and `!` negation rules (pure-Go `doublestar/v4`, no external `rg` binary).
- `BenchmarkIgnoreEngineExplain` (`internal/fsx/ignore_test.go`): ~125 µs per
  `Root.Explain` path evaluation against a 400-rule `.gitignore` (100×4
  patterns).

Memory: `ColdSearch` at 1,000 entries allocates 50 MB in total
(580 k allocations) and releases it on exit.

Repeated runs vary by up to about 2x for the file-heavy benchmarks
(`Status`: 305-673 ms across runs at 1,000 entries) because they are
dominated by `openat` system calls; compare orders of magnitude, not digits.

### Optimisation made from these numbers

Profiling `LoadIndex` showed 57% of its CPU in the tokenizer (per-rune
`strings.Builder` copies and Unicode table lookups for ASCII text). The
tokenizer now slices the input instead of copying, takes an ASCII fast path
and skips identifier splitting for plain lower-case words. Output is
unchanged (checked against the previous implementation on 200,000 random
strings mixing ASCII, accented Latin, CJK, Hangul, digits and identifiers).

| 1,000 entries | Before | After |
|---|---:|---:|
| `LoadIndex` time | 230 ms | 161 ms |
| `LoadIndex` allocations | 1.76 M (84.8 MB) | 0.58 M (49.8 MB) |
| `ColdSearch` time | 247 ms | 135 ms |

The index is also built lazily now: `read`, `sources`, `overview` and
`status` no longer tokenize anything.

## 2. CLI end to end

The `rwiki` binary on the same 5,000-file / 1,000-entry project, process
start included, mean of 5 runs, output captured to a file:

| Command | Time | Output |
|---|---:|---:|
| `overview` | 0.43-0.51 s | 3.9 KB |
| `search retry budget session` | 0.13 s | 4.0 KB (8 hits) |
| `read modules/m0007` | 0.10 s | 2.7 KB |
| `sources modules/m0007` | 0.10 s | 0.2 KB |
| `status` | 0.90 s | 0.2 KB |
| `verify` | 0.91 s | 0.1 KB |

`overview` and `status` evaluate the freshness of every entry, which reads
every cited file; the other commands evaluate only what they return. A
1,000-entry knowledge base is far above what the planner produces for real
projects (RepoWiki itself: 28 planned entries for 56 Go files; see section 4).

Output sizes are bounded by the default token budgets, so the cost an agent
pays per call does not grow with the knowledge base: `search` returns
summaries and section pointers, not bodies.

## 3. Storage and search choices

The decision to keep knowledge as files and build the index per process
([ADR-0002](adr/0002-files-as-the-knowledge-store.md),
[ADR-0003](adr/0003-in-memory-bm25f-no-embeddings.md)) was taken against
this driver experiment (5,000 FTS5 documents of 400 words, 200 two-term BM25
queries; programs in [benchmarks/sqlite/](../benchmarks/sqlite/)):

| Driver | CGO | Binary | FTS5 in default build | 200 queries |
|---|---|---:|---|---:|
| mattn/go-sqlite3 | required | 7.0 MB | no | - |
| mattn/go-sqlite3 `-tags sqlite_fts5` | required | 7.6 MB | yes | 0.90 s |
| mattn/go-sqlite3, `CGO_ENABLED=0` | - | 3.2 MB | runtime stub only | - |
| modernc.org/sqlite (pure Go, 26 modules) | no | 9.8 MB | yes | 1.57 s |
| ncruces/go-sqlite3 (Wasm) | no | 13.0 MB | no | - |

Per query, FTS5 costs 4.5-7.9 ms on a database that is already built; the
in-memory index answers in about 4 ms once built and needs about 0.13 s to
build for 1,000 entries. A persistent FTS5 index would save that build time
per command at the cost of CGO or a 10 MB pure-Go driver, index
maintenance on every publish, branch switch and merge, and a second copy of
the knowledge that can disagree with the files. At the knowledge sizes
RepoWiki produces, the in-memory index is the simpler correct choice. The
crossover where a persistent index would pay off is above roughly 10,000
entries (an estimate from the linear `LoadIndex` growth, not measured).

## 4. Retrieval quality: BM25F against embeddings

Question: does RepoWiki need embeddings (and with them a model runtime) to
find the right knowledge? Measured on RepoWiki's own knowledge base (28
entries written by coding agents through the skill, 239 sections) with 48
queries and hand-labelled relevant entries
([benchmarks/retrieval/queries.json](../benchmarks/retrieval/queries.json)):

- `ident` (20): identifiers, error codes and file-level terms an agent copies
  from code or output (`ExtractEntry BEGIN marker`, `Retry-After`).
- `task` (21): questions in an agent's own words with little shared
  vocabulary ("what stops two agents from overwriting each other's
  knowledge at the same time").
- `zh` (7): Chinese questions against the English knowledge base.

Methods: `bm25` is the real `rwiki search --json`; `bm25:translated`
issues, for the `zh` queries only, the literal English translation an agent
following the skill would search for; embeddings rank entries by their best
section chunk (cosine, sentence-transformers 2.5.1 on CPU); `hybrid` is
reciprocal rank fusion (k = 60) of `bm25` and that model. Program:
[benchmarks/retrieval/eval.py](../benchmarks/retrieval/eval.py); raw
results: [benchmarks/retrieval/results.json](../benchmarks/retrieval/results.json).

Cells are hit@1 / recall@5 / MRR.

| Method | all (48) | ident (20) | task (21) | zh (7) |
|---|---|---|---|---|
| **bm25** (shipped) | 0.58 / 0.76 / 0.69 | 0.80 / **0.95** / 0.88 | 0.57 / 0.84 / 0.73 | 0.00 / 0.00 / 0.02 |
| **bm25:translated** (shipped + skill rule) | **0.73 / 0.89 / 0.83** | 0.80 / 0.95 / 0.88 | 0.57 / 0.84 / 0.73 | **1.00 / 0.86 / 1.00** |
| bge-small-en-v1.5 (136 MB) | 0.62 / 0.78 / 0.73 | 0.85 / 0.85 / 0.89 | 0.62 / 0.86 / 0.77 | 0.00 / 0.36 / 0.16 |
| hybrid bm25 + bge-small-en | 0.62 / 0.82 / 0.73 | 0.85 / 0.93 / 0.90 | 0.62 / 0.86 / 0.76 | 0.00 / 0.36 / 0.17 |
| multilingual-e5-small (476 MB) | 0.62 / 0.82 / 0.74 | 0.65 / 0.88 / 0.76 | 0.62 / 0.79 / 0.75 | 0.57 / 0.71 / 0.69 |
| hybrid bm25 + e5-small | 0.62 / 0.87 / 0.77 | 0.70 / 0.93 / 0.82 | 0.57 / 0.86 / 0.74 | 0.57 / 0.71 / 0.69 |
| paraphrase-multilingual-MiniLM-L12-v2 (463 MB) | 0.52 / 0.70 / 0.65 | 0.55 / 0.60 / 0.64 | 0.57 / 0.78 / 0.69 | 0.29 / 0.79 / 0.52 |
| hybrid bm25 + MiniLM | 0.58 / 0.87 / 0.70 | 0.60 / 0.93 / 0.72 | 0.67 / 0.84 / 0.77 | 0.29 / 0.79 / 0.48 |

Cost: `rwiki search` took 68 ms per query including process start.
Embedding the 239 sections took 3.8-10.2 s per model on the M1 Pro CPU and a
query 3.4-3.7 ms after the model was loaded; the models need a Python or
ONNX runtime and 136-476 MB of weights.

Findings:

1. Same-language queries do not justify embeddings. On `task` queries the
   best embedding or hybrid reaches recall@5 0.86 against BM25F's 0.84, a
   difference smaller than one query out of 21; on identifiers BM25F is best
   (0.95), and the multilingual models lose up to 0.35 there.
2. The one large gap is cross-language: BM25F cannot match Chinese words to
   English text (recall@5 0.00), multilingual embeddings recover 0.71-0.79.
   An agent translating its query closes the gap without any model in
   RepoWiki (0.86), because the agent is itself a multilingual model.
3. BM25F misses only two queries entirely (nothing relevant in the top five).
   The `task` one is a vocabulary gap that a rephrased query fixes: "lock
   concurrent publish" ranks `modules/store` first. The `ident` one
   (`decision_needs_record`) misses with every method because no entry
   mentions that code: a coverage gap, not a ranking problem.

Decision: keep BM25F without embeddings
([ADR-0003](adr/0003-in-memory-bm25f-no-embeddings.md)). `overview` and
`status` now print the language the knowledge is written in, and the skill
tells agents to search in that language and to rephrase once before giving
up.

Limits of this experiment: one knowledge base, 48 queries, written and
labelled by the RepoWiki authors after reading the knowledge (which favours
lexical overlap for `ident`; the `task` queries were written to avoid it).
Differences of one or two queries are within noise. Re-run on another
project with `python benchmarks/retrieval/eval.py --rwiki <binary>
--project <dir> --queries <file>`.

## 5. Citation anchoring on real history

Question: does checking the cited block (an anchor hash that can be found
again at other lines) instead of the whole file actually keep correct
knowledge fresh as code evolves, and is it ever wrong?

[benchmarks/anchoring/](../benchmarks/anchoring/main.go) replays the git
history of five public repositories (read only). At a base commit it picks
source files that are modified later, cites a random 10-, 30- and 80-line
range in each, and stamps the citations with RepoWiki's own code
(`internal/evidence`, as `rwiki submit` does). It then checks them
against the 1st, 5th and 20th later first-parent commit that modified the
file, and compares three policies with git's own line diff
(`git diff -U0 --ignore-space-at-eol`):

- file: stale when the file's content hash changed (what whole-file
  citations, and hash-per-file tools, do);
- lines: stale unless the same line numbers still hold the same text;
- anchor: RepoWiki's policy (`in_place` or `moved` is fresh).

Repositories (base .. head, first-parent commits, source files at base):
sub2api (Go; 2026-06-30 .. 2026-12-01, 1,348, 2,155), llama.cpp (C/C++;
2023-09-13 .. 2024-03-15, 1,218, 90), DB-GPT (Python; 2023-10-10 ..
2024-03-14, 241, 363), nifi (Java; 2022-10-11 .. 2024-05-12, 2,000, 8,282),
ant-design-pro (TypeScript; 2018-08-30 .. 2020-11-05, 882, 196). Up to 200
files per horizon and repository; 4,038 citation checks in total. Per-repo
tables: [benchmarks/anchoring/results/](../benchmarks/anchoring/results/).

Pooled over the five repositories, share of citations reported stale:

| Citation | After the k-th change of the file | n | git: block touched or file gone | file | lines | anchor |
|---|---|---:|---:|---:|---:|---:|
| 10 lines | 1st | 853 | 45% (19% + 26% gone) | 100% | 70% | 44% |
| 10 lines | 5th | 531 | 47% | 100% | 94% | 47% |
| 10 lines | 20th | 126 | 43% | 100% | 98% | 41% |
| 30 lines | 1st | 742 | 57% | 100% | 77% | 56% |
| 30 lines | 5th | 518 | 64% | 100% | 96% | 64% |
| 30 lines | 20th | 126 | 61% | 100% | 98% | 59% |
| 80 lines | 1st | 529 | 61% | 100% | 79% | 60% |
| 80 lines | 5th | 487 | 82% | 100% | 98% | 81% |
| 80 lines | 20th | 126 | 77% | 100% | 100% | 75% |

"Gone" is a file deleted or renamed at that commit (renames are not
followed: the citation's path no longer exists, so RepoWiki reports it
`missing`). The 20th-change rows come mostly from sub2api (101 of 126 files).

Findings:

1. Anchors were never wrong in the unsafe direction and never raised a
   false alarm: in 4,038 checks, no citation git considered untouched was
   reported changed, and every citation reported fresh had its exact text
   (14 of them, 0.3%, were blocks git shows as deleted and re-inserted
   elsewhere: the text moved verbatim, which anchors find).
2. Whole-file freshness marks every citation stale after any edit; anchors
   cut that to the citations that really changed: after the next change of
   a file, 44-60% instead of 100%, and 19-44% when renames are excluded.
3. Line numbers alone are not enough: after five changes, 94-98% of blocks
   are no longer at their recorded lines although only 47-82% changed.
   Relocating the block (`moved`) is what keeps the rest fresh.
4. Smaller citations survive longer: after one change, 19% of 10-line
   blocks but 44% of 80-line blocks were touched. The skill's entry-format
   guidance now says so.
5. Renames and deletions are the largest single cause of staleness in the
   Java and Python projects (up to 51% of citations after one change in
   DB-GPT, during a package restructuring). RepoWiki reports them as
   `missing`; following a rename automatically is not implemented
   (see IMPLEMENTATION_PLAN.md).

Cost: a check takes 53-204 µs per citation (file read, hash, block search)
on the M1 Pro, so a full `verify` of a knowledge base with 1,000 citations
stays well under a second.

Limits: random ranges are not the ranges an agent would choose (agents cite
whole functions, which are probably more stable than random windows);
"touched" is git's line diff, so a block that git reports as unchanged can
still have lost its meaning through edits elsewhere. Freshness detects
changed evidence, not changed semantics.

## 6. Real project: RepoWiki itself

See [EVALUATION.md](EVALUATION.md) for the knowledge base RepoWiki keeps
about itself and what writing it cost the agents that did.

## Reproducing

```bash
go test -run '^$' -bench . -benchmem -benchtime 3x ./tests/bench/
go test -run '^$' -bench 'BenchmarkIgnoreWalk' -benchmem -benchtime 2x ./tests/bench/
go test -run '^$' -bench 'BenchmarkIgnoreEngineExplain' -benchmem -benchtime 2x ./internal/fsx/
go test -run '^$' -bench 'LoadIndex|ColdSearch' -cpuprofile cpu.out ./tests/bench/
go tool pprof -top -cum cpu.out
```

```bash
go run ./benchmarks/anchoring -repo /path/to/any/git/repo -json out.json
```
