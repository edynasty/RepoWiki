---
schema: 1
id: storage-and-safety/export-and-secret-redaction
kind: workflow
title: Export Pipeline and Secret Redaction
summary: 'End-to-end flow of `export`: confined target root, entry acceptance via Verify, markdown/json serialization, atomic file writes, marker-based pruning, and how `internal/secrets` keeps credentials out of exported artifacts. Read it before changing export output layout, marker pruning, or secret detection rules.'
tags:
  - export
  - secrets
  - redaction
  - atomic-write
  - marker
  - pruning
  - os.root
scope:
  - /internal/export/
  - /internal/secrets/
sources:
  - path: internal/export/export.go
    lines: 1-60
    hash: 4457eff518177d45
    anchor: 0ba5f6cd9ce629ab
  - path: internal/export/export.go
    lines: 79-192
    hash: 4457eff518177d45
    anchor: 0c65718198225563
  - path: internal/export/export.go
    lines: 288-292
    hash: 4457eff518177d45
    anchor: 58e094c23e174286
  - path: internal/export/export.go
    lines: 116-148
    hash: 4457eff518177d45
    anchor: 6f7cce4da68e041c
  - path: internal/export/export.go
    lines: 139-148
    hash: 4457eff518177d45
    anchor: f67f23cb78da1090
  - path: internal/export/export.go
    lines: 160-168
    hash: 4457eff518177d45
    anchor: d1a9a74fedd4dfca
  - path: internal/export/export.go
    lines: 202-217
    hash: 4457eff518177d45
    anchor: 3c005aebcf6beb77
  - path: internal/export/export.go
    lines: 219-230
    hash: 4457eff518177d45
    anchor: 2529cbb87431ffff
  - path: internal/export/export.go
    lines: 232-268
    hash: 4457eff518177d45
    anchor: b53ecae70db75abd
  - path: internal/export/export.go
    lines: 151-159
    hash: 4457eff518177d45
    anchor: c378aa6fb3e4df44
  - path: internal/export/root.go
    lines: 56-116
    hash: fbef69db739f7fd8
    anchor: 89ed3b1171d486b7
  - path: internal/export/root.go
    lines: 118-154
    hash: fbef69db739f7fd8
    anchor: 80127d80639aba2b
  - path: internal/export/root.go
    lines: 306-373
    hash: fbef69db739f7fd8
    anchor: 329f953658555125
  - path: internal/export/root.go
    lines: 380-433
    hash: fbef69db739f7fd8
    anchor: c1906217699d793e
  - path: internal/export/root.go
    lines: 435-451
    hash: fbef69db739f7fd8
    anchor: c7846b87f120fb3a
  - path: internal/export/root.go
    lines: 472-531
    hash: fbef69db739f7fd8
    anchor: 8314d09a5dd3c308
  - path: internal/export/root.go
    lines: 542-557
    hash: fbef69db739f7fd8
    anchor: 7ef5477a171f0236
  - path: internal/secrets/secrets.go
    lines: 1-19
    hash: 2412c2a84c2775dc
    anchor: 5ab03db4704d8866
  - path: internal/secrets/secrets.go
    lines: 28-45
    hash: 2412c2a84c2775dc
    anchor: 33db44d822cfdcce
  - path: internal/secrets/secrets.go
    lines: 68-87
    hash: 2412c2a84c2775dc
    anchor: 61cfe5b6492088ee
  - path: internal/secrets/secrets.go
    lines: 104-109
    hash: 2412c2a84c2775dc
    anchor: aca508b2f44b5a5d
  - path: internal/knowledge/validate.go
    lines: 200-238
    hash: b1578991a8234719
    anchor: f2c7310b00606a26
  - path: internal/fsx/policy.go
    lines: 111-154
    hash: 743c2ea4cf96bba5
    anchor: deceb99b0d596e34
  - path: internal/fsx/policy.go
    lines: 340-388
    hash: 743c2ea4cf96bba5
    anchor: 7e39028aafe67f89
  - path: internal/fsx/policy.go
    lines: 19-40
    hash: 743c2ea4cf96bba5
    anchor: c57b1ea60c74d22f
  - path: internal/export/root.go
    lines: 3-8
    hash: fbef69db739f7fd8
    anchor: 0cccecb975d9936b
related:
  - modules/engine
  - modules/knowledge
  - modules/fsx
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261216T082411Z-85e10e
  commit: 5326c2ee9439b46130245aad6eba65f59ce558e4
  at: "2026-12-16T08:31:10Z"
scope_state:
  files: 8
  hash: 6da199464d1dfac1
---

## Pipeline overview

`Export` (`internal/export/export.go:79-192`) is the single entry point. Ordered steps: validate `Format` (markdown/json, default markdown) → resolve target and project paths → refuse targets inside `.rwiki` state or project dir (`within`, `internal/export/export.go:288-292`) → `openExportRoot` → read the previous marker; a non-empty target that is not a previous export fails with `ErrNotEmpty` unless `Force` → `eng.Items()` + `eng.Verify` builds the acceptance policy → serialize → write the marker → `prune` stale outputs.

```mermaid
flowchart LR
  A[Export] --> B[openExportRoot\npinned os.Root]
  B --> C{valid marker?}
  C -- no --> D{empty?}
  D -- no, no Force --> E[ErrNotEmpty]
  B --> F[Items + Verify\nacceptance policy]
  F --> G[render: md pages / index.md\nor knowledge.json]
  G --> H[writeFile: temp+sync+rename\n+ OwnedFile stamp]
  H --> I[write rwiki-export.json marker]
  I --> J[prune previous OwnedFile\nnot in keep set]
```

## Content selection

The acceptance policy is computed before any byte is written (`internal/export/export.go:116-148`): an entry is exported only when `Verify` reports no `knowledge.Error` for it; every rejected file (including unparseable names) lands in `Snapshot.Invalid`. Freshness is recorded per entry (`Freshness`, `StaleSources`, `snapshot.Counts`) but stale is a snapshot property, never a rejection (`internal/export/export.go:139-148`).

## Serialization

JSON: `knowledge.json` = indented `Snapshot` (`internal/export/export.go:160-168`). Markdown: one `<id>.md` per entry via `renderPage` (`internal/export/export.go:202-217`), which splices a freshness note right after the YAML front matter using `splitHeader` (`internal/export/export.go:219-230`), plus `index.md` grouped by kind in fixed `kindOrder` (`internal/export/export.go:232-268`). The marker `rwiki-export.json` (constant `MarkerName`) carries the `Files` list and `Owned []OwnedFile` stamps — per-file size + SHA256 from `stampFile` (`internal/export/export.go:151-159`, `194-198`) — used only for the next export's conservative pruning.

## Confined, atomic writes

All target mutations go through an `os.Root` handle pinned by `openExportRoot` (`internal/export/root.go:56-116`): the dir is Lstat-checked against symlinks, created through the deepest existing ancestor when missing, and verified with `os.SameFile` that the handle and the path name the same directory (`internal/export/root.go:118-154`). `writeFile` (`internal/export/root.go:306-373`): `checkOutputName` gate → pin the parent via `pinDir`/`checkPinned` (real-directory chain, no symlinks, `internal/export/root.go:380-433`) → create a unique `.tmp-*` file (`createTempIn`, `internal/export/root.go:435-451`) → write, `Sync`, re-check pinned identity, confirm the destination did not change, then rename over it; failed writes remove the temp. Existing non-regular objects at the target are refused, not replaced. `prune` (`internal/export/root.go:472-531`) deletes only previous-export files still byte-identical to their `OwnedFile` record and named by `checkOutputName` (`internal/export/root.go:542-557`: marker, `index.md`, `knowledge.json`, or `<valid-id>.md`); symlinks, edited files, legacy digest-less records, and out-of-scope names are left in place.

## Secret detection

`internal/secrets` (`internal/secrets/secrets.go:1-19`) is a deliberately over-flagging scanner: `Scan` runs every rule per line and returns `Finding{Rule, Line, Redacted}`. Detected shapes (`internal/secrets/secrets.go:28-45`): PEM private-key headers; AWS access-key prefixes (`AKIA|ASIA|AGPA|AIDA|AROA|ANPA` + 16 alphanumerics); GitHub (`gh[pousr]_…`, `github_pat_…`); GitLab `glpat-`; Slack `xox[abposr]-`; OpenAI-style `sk-(proj|ant|or-v1)?…`; Google `AIza…(35)`; Stripe `sk_live_`/`rk_live_`; two-part JWTs; URL `user:password@` credentials; and an `assigned-secret` rule matching `api_key|secret|access_token|auth_token|password|passwd|client_secret = <value>`. The last two plus URL credentials require `looksRandom`: ≥12 chars, mixed letters and digits, character entropy ≥ 3.3 — so placeholders like `your-password-here` don't fire (`internal/secrets/secrets.go:68-87`). The placeholder shown in findings is the first 4 chars plus eight `*`s (`****` for values ≤4 chars) via `redact` (`internal/secrets/secrets.go:104-109`); that placeholder appears in error text, not in exported bytes.

## Where redaction gates the export

`internal/export` never calls `secrets` directly. The gate is entry-level: `ValidateStructure` scans every submitter-controlled field — `id`, `kind`, `title`, `summary`, `body`, `tags`, `scope`, `related`, source URLs/notes/paths, and `origin` fields, joined by `secretText` (`internal/knowledge/validate.go:200-238`) — and any finding is a `knowledge.Error`. Since `Export` refuses entries with any `knowledge.Error` (`internal/export/export.go:116-148`), an entry that still contains a detected secret is dropped from the snapshot and listed in `Invalid` rather than rewritten. Separately, Phase 1 hard limits in `Policy.Excluded` and `Policy.ExplainPath` (`internal/fsx/policy.go:111-154`) invoke `hardLimit` and `matchedSecretPattern` (`internal/fsx/policy.go:340-388`) so `DefaultSecretPatterns` (`internal/fsx/policy.go:19-40`) keep credential files (`.env*`, `*.pem`/`*.key`/key stores, `.netrc`/`.git-credentials`, `secrets.*`, cloud auth JSONs, `.aws/`, `.ssh/`, `*.tfstate`, …) out of discovery, model reads, and citations; projects can only add patterns, never remove or override built-in secret exclusions via ignore negation, git tracking, or `Include`, with a `secretAllow` exception limited to `.env.example`, `.env.sample`, `.env.template`, `.env.dist`, and `*.example.env` templates (see `modules/fsx`).

## The no-leak guarantee

A credential reaches an exported artifact only through an entry's own fields, so three layers cover it: (1) the ignore engine prevents secret-file content from ever entering entries; (2) entry validation rejects any entry whose fields match a secret rule, and `Export` publishes only verified entries, so the guarantee holds for both `knowledge.json` and markdown pages alike; (3) atomicity (`temp + sync + identity checks + rename`) ensures no partially written or diverted file can carry bytes into the target — the final scheduling window between checks and the rename is documented as accepted in `internal/export/root.go:3-8`. The `OwnedFile` digest record then bounds pruning to files RepoWiki itself wrote byte-for-byte. Caveat: detection is regex/entropy based and over-flags; a genuinely novel credential shape that no rule and the entropy check catch will pass validation — the pipeline's guarantee is "no unredacted secret of a known shape", not a proof of absence.
