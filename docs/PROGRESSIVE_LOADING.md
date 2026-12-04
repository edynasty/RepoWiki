# Progressive loading

RepoWiki is read in layers so an agent pays only for the knowledge it needs.
Each layer is one budgeted command; JSON and human output carry the same data.
Commands and flags are in `docs/CLI.md`.

| Level | What it costs | What it returns |
|---|---|---|
| L0 skill | ~100 tokens at agent startup | the skill's `name` and `description` only |
| L1 `overview` | ~1500 estimated tokens | project line, freshness counts, overview/architecture summaries, catalog of ids and titles by kind |
| L2 `search` | ~2000 estimated tokens | ranked entries: summary, freshness, up to two matching sections |
| L3 `read` | ~4000 estimated tokens | the body, or one section and its subsections |
| L4 `sources` | ~3000 estimated tokens | each cited file and line range with its state, optional cited text and git diff |

The budgets are defaults; `--budget` changes them (`0` = default, negative =
unlimited). They bound text the agent is given, never correctness, and they
are selective rather than hard maxima: L1 always includes the overview and
architecture summaries and bounds only the catalog (`omitted` counts the
rest); L2 always returns the first hit; L3 cuts between whole sections (or
the first oversized section at a line); L4 always lists every source state
and bounds only the cited text and diffs. A cut result sets `truncated` (`L1`
reports `omitted`) and says where to continue.

## L0: skill discovery

The Agent Skill (`skills/rwiki/SKILL.md`, name `rwiki`) is installed into the
skills directories agents scan (`docs/AGENT_INTEGRATION.md`). Agent runtimes
list a skill by `name` and `description` at startup and load the body only
when a task needs it; supporting files (`references/retrieval.md`,
`evidence.md`, `entry-format.md`, `maintenance.md`, `generation.md`) are
loaded individually. `rwiki help <topic>` serves the same references from the
embedded copy, so an agent without file access can fetch them
(`internal/cli/help.go`).

The skill's instructions are the loading rules: start with `status`; use
`overview` once per session; then `search`; then `read`; then `sources`; stop
as soon as the question is answered.

## L1: overview

`rwiki overview` prints the project line (name, branch, HEAD, root), the
freshness counts, then:

- summaries of the `overview` and `architecture` entries (if they exist);
- a catalog grouped by kind, one `id  title` line per entry, in kind order
  (`overview`, `architecture`, `module`, `interface`, `workflow`, `invariant`,
  `decision`, `testing`, `troubleshooting`, `lesson`);
- `(N more entries; ...)` when the budget cut the catalog.

The catalog adds entries while the budget lasts; entries that do not fit are
counted in `omitted` and left out. Overview is a
map, not a summary of everything: bodies stay unread until `read`.

## L2: search

`rwiki search "<terms>"` or `rwiki search --path <file-or-dir>` ranks
entries and returns `id`, `title`, `kind`, `summary`, `freshness`, `score`
and up to two matching sections (`#anchor L<line>: <snippet>`).

### Ranking: BM25F over weighted fields

The index is rebuilt in memory per process. Per entry, weights
(`internal/index/index.go`):

| Field | Weight |
|---|---|
| id (with `/` replaced by spaces) | 3.0 |
| title | 4.0 |
| tags | 3.0 |
| summary | 2.0 |
| section headings | 2.0 |
| cited paths + scope globs | 1.5 |
| body | 1.0 |

Term frequency for a term is the sum of the weights of the fields it appears
in, so a title hit outweighs a body hit; the document length is the same sum,
so long bodies do not dominate. Scoring is BM25 with `k1 = 1.2`, `b = 0.75`,
`idf = log(1 + (N - df + 0.5)/(df + 0.5))`, multiplied by
`0.5 + 0.5*matched/len(terms)` so entries that cover more query terms rank
above entries that repeat one. Ties are broken by id. Only entries with at
least one term match are returned.

### Tokenizer

`internal/index/tokenize.go`:

- lower-case runs of letters, digits and `_`;
- identifier parts are also emitted: `parseHTTPRequest` yields
  `parsehttprequest`, `parse`, `http`, `request` (splits at `_`, at
  lower-to-upper transitions, at acronym ends such as `HTTPServer`, and at
  letter/digit boundaries);
- CJK runs become overlapping character bigrams (`知识库` → `知识`, `识库`),
  one character alone stays a unigram; no dictionary is needed;
- a fixed stop-word list is dropped (`the`, `and`, `of`, `how`, ...).

Queries use the same tokenizer, so identifiers and Chinese/Japanese/Korean
text both match. Terms are deduplicated for scoring.

### Section hits

`MatchSections` scores each section by the query terms in the lines it owns
(a section's range includes its subsections, so a parent is not credited with
a child's text). A heading line counts double. The best line becomes the
snippet (leading `#`, `>`, `-`, `*`, `|` stripped, 160-character cap), and its
1-based line within the body is reported. Up to two sections are returned,
best first.

### `--path` ranking

With `--path`, only entries that cite the path or something under it, or
whose `scope` covers it, are kept (`coverage`, `internal/engine/retrieve.go`).
With no query, hits are ordered by coverage: 3 = cites the path itself,
2 = scope covers it, 1 = cites something below it or a scope prefix under it.
This is the "before editing this file, what must stay true" query.

### Filters, limits, budgets

`--kind` accepts one or more kinds (comma or repetition); an unknown kind is
`invalid_input`. `--limit` caps hits (default 8). `total` counts matches
before the limit. The output budget stops adding hits once spent, but the
first hit is always returned (its sections are dropped when it alone exceeds
the budget); `truncated` marks both cases. Stale hits carry
`staleSources` and a `changed since written:` line in human output.

## L3: read

`rwiki read <id>` returns the body within the budget; `read <id>#anchor`
or `read <id> --section anchor` returns one section and its subsections.
`--toc` returns the section list instead (`anchor`, heading, level, estimated
tokens).

Sections are split at ATX headings outside fenced code blocks; a section runs
until the next heading of the same or a higher level. Anchors are GitHub-style
slugs of the heading; duplicates get `-1`, `-2` suffixes
(`internal/knowledge/body.go`).

When the content exceeds the budget, whole sections are returned in order and
`next` names the first section left out; human output prints
`[continues: rwiki read <id>#<anchor>]`. If even the first section is too
large it is cut at a line and the marker
`[… truncated; raise --budget to read more]` is appended. Because a section's
text includes its subsections, consecutive parts are joined without
duplicating overlapping lines (`fit`, `internal/engine/retrieve.go`).

The header line always carries `id`, kind, basis and freshness; stale entries
print a warning naming the changed sources, and drifting entries a note with
`filesBefore → filesNow`.

## L4: sources

`rwiki sources <id>` lists each source with its state
(`internal/evidence/freshness.go`):

| State | Meaning |
|---|---|
| `ok` | file content identical to the recorded hash |
| `in_place` | file changed elsewhere; the cited block's anchor is still at the recorded lines |
| `moved` | cited block unchanged, now at `current` lines |
| `changed` | the cited block or the file changed in a way the anchor cannot match |
| `missing` | file gone or unreadable |
| `excluded` | file now off limits by policy (security hard limit or Universal Ignore Policy Engine); marks the entry `stale` and fails `rwiki verify` (`source_excluded`) |
| `unhashed` | source has no recorded version (hand-written or old entry) |
| `external` | a URL or note source, not checkable |

`--show` adds the cited lines at their current position, numbered; a
whole-file source shows the first 40 lines. `--diff` adds `git diff -U3`
from the entry's `origin.commit` to the work tree, for `changed` and
`missing` sources only, capped at 12 KB. Both are subject to the budget; text
dropped for budget sets `truncated` while the states are always listed.

## Token estimation

Budgets are counted with `index.EstimateTokens` (`internal/index/tokenize.go`):
one token per CJK character, and one token per four bytes of everything else
(rounded up per rune). It is a deliberate over/under approximation used only
to size output, not a model tokenizer. The model meter uses a different,
coarser estimate for a serialized request: `len(body)/4 + 1`
(`internal/llm/client.go`), replaced by the endpoint's reported usage
when present.

## Freshness on every result

Every entry reference carries `freshness`: `fresh`, `stale`, `unknown`
(`internal/evidence/freshness.go`). Stale results also name the changed
sources; read results add drift; overview/status/search carry counts. The
states are computed at query time from file contents and recorded hashes, so
they are correct across branch switches, rebases, uncommitted edits and
clones, with or without git hooks. The algorithm is in
`docs/INCREMENTAL_UPDATE.md`.

## Why no embeddings and no persistent index

This is a design decision, not a missing feature:

- The corpus is a repository's own knowledge, from tens to a few thousand
  entries. Building the in-memory BM25F index takes about 26 ms for 100
  entries and 161 ms for 1,000; a ranked query is about 4 ms. The measured
  numbers and their method are in `docs/BENCHMARKS.md`.
- A persistent index would add state that can be stale, corrupted, migrated or
  locked between concurrent agents, and would have to be repaired after
  crashes. Rebuilding per process removes that class of failure entirely; the
  only durable state is the entry files, and the publication protocol already
  makes those crash-safe (`internal/store/store.go`).
- Embeddings would require a model or an embedding service at query time,
  i.e. a network dependency and non-determinism in a tool whose value is
  offline, deterministic retrieval. Exact identifiers, paths and CJK bigrams
  are what agents actually query.
- Lexical ranking is testable and explainable: scores are field weights, term
  statistics and a query-coverage factor, and the same query gives the same
  order (`internal/index/index_test.go`).

## Trust rules

**Knowledge never replaces the source.** Entries point at code; the code is
the authority. The skill states this, and the tooling enforces the parts it
can: citations must resolve, line ranges must exist, basis `source` needs file
sources, and secrets are rejected.

**Stale or missing knowledge never blocks work.** `rwiki status` exits 0
even in an uninitialised project and reports `project.initialized: false`; if
that flag is false, or a hit is stale/unknown, the agent reads the code and
continues. Freshness measures whether evidence changed, not whether the entry
is complete; drift flags new files in a scope. `rwiki verify --strict` (exit
5) is for CI gates, not for agents deciding whether they may work.
