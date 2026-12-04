# Progressive retrieval

Each level is a separate, budgeted command. Go one level deeper only when the
current one does not answer your question.

| Level | Command | Typical size | Returns |
|---|---|---|---|
| L1 project | `rwiki overview` | ~1.5k tokens | project, freshness counts, overview and architecture summaries, catalog of ids and titles |
| L2 topic | `rwiki search "<terms>"` | ~2k tokens | ranked entries: summary, freshness, best sections with line snippets |
| L2 path | `rwiki search --path <file-or-dir>` | ~2k tokens | entries that cite or cover that path, most direct first |
| L3 content | `rwiki read <id>[#section]` | ~4k tokens | entry body or one section; `--toc` lists sections with sizes |
| L4 evidence | `rwiki sources <id> [--show] [--diff]` | ~3k tokens | each cited file and line range with its state; cited text; diff since written |

Sizes are estimates and selective budgets, not hard caps: the overview
summaries, the first search hit and every source state are always returned;
the catalog, later hits, the body and the evidence text are what the budget
bounds. A cut result sets `truncated` (the overview reports `omitted`) and
names where to continue.

## Search tips

- Search in the language the knowledge is written in (`rwiki overview`
  shows it, for example "written in en"). Search matches words, not
  meanings: translate the task's terms first. In RepoWiki's own evaluation,
  Chinese questions against English knowledge found the right entry in the
  top five 0% of the time as asked and 86% after translation.
- Use the words of the task and the identifiers involved:
  `rwiki search "retry budget http client"`. Identifiers are split at
  camelCase and snake_case, so `parseConfig` also finds "parse config".
- No good hit? Search again with synonyms or the names of the mechanism
  ("lock", "concurrent", "atomic" rather than "two agents overwrite"), or
  search by path. Two cheap searches beat reading the whole tree.
- Filter by kind: `--kind workflow`, `--kind invariant,decision`.
- Before editing a file: `rwiki search --path src/auth/session.ts` shows
  entries whose evidence or scope includes it, including invariants to keep.
- Knowledge written in Chinese, Japanese or Korean is searchable in that
  language (character bigrams).

## Output control

- `--budget <tokens>` raises or lowers the size limit (`-1` = unlimited).
- `--limit <n>` caps search results.
- `--json` returns the same data as stable JSON; errors are
  `{"error": {"code", "message", "hint"}}` with a non-zero exit code.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | success |
| 1 | failure, validation failed, or `verify` found errors |
| 2 | usage error |
| 3 | project not initialised |
| 4 | entry or section not found |
| 5 | `verify --strict` found stale entries |
| 6 | another process is publishing; retry |
| 7 | model or agent executor failed, or budget exhausted |
