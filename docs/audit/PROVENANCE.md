# Provenance audit

Date: 2026-12-01. Scope: every file in this repository at the time of the
first public release candidate.

## 1. Baseline and its origin

RepoWiki started as an experiment inside another project
(`LumenCortex/RepoWiki`, about 8,500 lines of Go). That baseline's own README
stated that it was "reverse-engineered from the installed Qoder client (its
engine bundle and its on-disk knowledge database)", and its design notes
recorded schema names, stage names, prompt output tags, parameter values,
export layouts and error codes observed in that proprietary product. The
baseline audit ([BASELINE_AUDIT.md](BASELINE_AUDIT.md), "Provenance audit"
section) classifies each of those contracts.

The baseline is preserved read-only outside this repository:

| Item | Value |
|---|---|
| Original location (not modified) | `LumenCortex/RepoWiki` |
| Archive | `repowiki-baseline-20261201.tar.gz` (105,402 bytes), stored beside this repository in `.repowiki-baseline/` with a per-file SHA-256 manifest and the baseline's own test run output |
| Baseline tests at archive time | `go build`, `go vet`, `go test ./...` all passed |

## 2. Decision: clean-room reimplementation

Rather than renaming identifiers in the baseline, RepoWiki was rewritten
from its own product requirements ([ADR-0001](../adr/0001-clean-room-rewrite.md)):

- No baseline source file, prompt text, schema, stage or tool name, output
  tag, parameter value, export layout or error code was carried over.
- The independent design was written first from public, generic sources:
  the problem statement, the open Agent Skills format, the OpenAI
  Chat Completions protocol, git documentation, and the open-source survey in
  [docs/research/OSS_SURVEY.md](../research/OSS_SURVEY.md). Ideas taken from
  surveyed open-source projects are listed in section 4; no code was copied
  from them.
- The storage model changed completely (SQLite partitions and snapshots →
  Markdown entry files with atomic multi-file publications), so none of the
  baseline's persistence code or vocabulary could apply.

## 3. Verification

### 3.1 Shared lines

All `.go` files of the baseline and of this repository were reduced to
distinct trimmed lines of 40 or more characters and intersected:

```text
baseline distinct lines (>= 40 chars):   2,549
RepoWiki distinct lines (>= 40 chars):   5,000
shared:                                     16
```

All 16 shared lines are generic: field declarations of the public
Chat Completions wire format (`PromptTokens int \`json:"prompt_tokens"\``,
`ToolCallID string \`json:"tool_call_id,omitempty"\``, ...), standard library
idioms (`if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {`,
`return hex.EncodeToString(h.Sum(nil)), nil`), and one test helper name
(`func newFakeModel(t *testing.T) *fakeModel {`). Reproduce with:

```bash
B=<baseline dir>
find "$B" -name '*.go' -exec cat {} + | sed 's/^[[:space:]]*//;s/[[:space:]]*$//' | awk 'length>=40' | sort -u > base.txt
find . -name '*.go' -exec cat {} + | sed 's/^[[:space:]]*//;s/[[:space:]]*$//' | awk 'length>=40' | sort -u > new.txt
comm -12 base.txt new.txt
```

### 3.2 Derived vocabulary

A case-insensitive search of everything outside `docs/audit/` and
`docs/research/` for the vocabulary the baseline audit classified as
product-derived returned no matches:

```text
qoder knowledgecard knowledge_card wiki_page_audit stage_output run_lease
catalogue dependent_file <cite> <docs> W00[0-9] wiki_plan kk_meta
commit_summary documentation_structure REPOWIKI_BASE_URL REPOWIKI_STATE_DIR
```

The embedded executor's tools are named `list_files`, `read_file`,
`search_code` and `read_knowledge` (baseline: `Read`, `ListDir`, `Glob`,
`Grep`). Prompts were written new (`internal/generate/prompt.go`); entry
delimiters, citation syntax, error codes, file layout and configuration names
are RepoWiki's own and are specified in [KNOWLEDGE_MODEL.md](../KNOWLEDGE_MODEL.md)
and [CLI.md](../CLI.md).

The only remaining mentions of the proprietary product are in this audit,
the baseline audit and the research survey, where they document origin.

## 4. Ideas from public projects

Mechanisms that RepoWiki shares with surveyed open-source projects were
implemented from their published descriptions and general engineering
practice, without copying code:

| Mechanism in RepoWiki | Comparable public project(s) | What was reused |
|---|---|---|
| Per-source content hash → stale/fresh at read time | OpenWiki (MIT), RepoDocs (MIT) | the idea of versioning evidence per cited file |
| Line-range citations validated before publishing | RepoDocs (MIT) | the idea of a blocking citation gate |
| BM25 ranking with field weights | general IR literature (Robertson & Zaragoza, BM25F) | algorithm |
| Identifier splitting for code search | common practice (Aider repo map, many code search tools) | idea |
| Skill with a short `SKILL.md` and on-demand references | Agent Skills open format | file format |
| Headless agent invocation | each agent's public CLI documentation | command-line flags |

See [docs/research/OSS_SURVEY.md](../research/OSS_SURVEY.md) and
[docs/research/AGENT_MECHANISMS.md](../research/AGENT_MECHANISMS.md) for
sources and licenses.

## 5. Third-party code in the build

Only two modules outside the Go standard library are linked:
`go.yaml.in/yaml/v3` and `golang.org/x/sys`. Their licenses and
compatibility with Apache-2.0 are recorded in
[OPEN_SOURCE_READINESS.md](../OPEN_SOURCE_READINESS.md).

## 6. Policy for contributions

New code must not be copied from third-party projects unless the license is
compatible and attribution is kept in the file and in this document.
Behaviour observed in proprietary products must not be reproduced as
RepoWiki's data contracts. See [CONTRIBUTING.md](../../CONTRIBUTING.md).

## 7. Addendum (2026-12-02)

- **Runtime namespace separation ([ADR-0008](../adr/0008-rwiki-cli-and-runtime-namespace.md))**:
  To prevent CLI, config, environment-variable, skill, and Git-hook collisions
  with the unrelated public open-source project `he-yufeng/RepoWiki` (which
  uses `repowiki`, `~/.repowiki/`, and `REPOWIKI_*`), the project retains the
  **RepoWiki** brand and `github.com/edynasty/RepoWiki` module path while
  standardising its entire runtime surface on `rwiki`: binary `cmd/rwiki` →
  `rwiki`, committed project directory `.rwiki/`, per-user config/state under
  `rwiki/`, Skill `skills/rwiki/` (`.rwiki-skill.json`), environment variables
  `RWIKI_*`, Git hook markers `# >>> rwiki >>>` / `# <<< rwiki <<<`, local git
  config key `rwiki.autoupdate`, export marker `rwiki-export.json`, and entry
  delimiters `=== BEGIN RWIKI ENTRY ===` / `=== END RWIKI ENTRY ===`.
- **New third-party module ([ADR-0010](../adr/0010-universal-ignore-policy-engine.md))**:
  Added `github.com/bmatcuk/doublestar/v4 v4.10.7` (MIT license, zero
  transitive dependencies) to power the pure-Go Universal Ignore Policy Engine.
  Its full license notice is recorded in
  [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md).
