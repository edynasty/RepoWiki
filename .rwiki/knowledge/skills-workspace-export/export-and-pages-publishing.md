---
schema: 1
id: skills-workspace-export/export-and-pages-publishing
kind: workflow
title: Snapshot Export and GitHub Pages Publishing
summary: 'Walks through both derived publishing pipelines built on top of .rwiki/knowledge/: the Go snapshot exporter (internal/export) with os.Root pinning and digest-verified pruning, and the standalone Node.js GitHub Pages static Wiki publisher (scripts/publish-github-pages.mjs). Read this before changing snapshot formats, export filesystem safety, static site rendering, or gh-pages deployment.'
tags:
  - export
  - github-pages
  - os-root
  - pruning
  - static-site
  - mermaid
  - search-index
  - publishing
scope:
  - /internal/export/
  - /scripts/
sources:
  - path: internal/export/export.go
    lines: 23-78
    hash: 4457eff518177d45
    anchor: b90e674548a8b17d
  - path: scripts/publish-github-pages.mjs
    lines: 1221-1269
    hash: 2c757086a0c50bea
    anchor: 1ce1d18cca9732e5
  - path: internal/export/export.go
    lines: 80-160
    hash: 4457eff518177d45
    anchor: 777529b5644b5332
  - path: internal/export/export.go
    lines: 236-312
    hash: 4457eff518177d45
    anchor: cece92b35af44a6f
  - path: internal/export/export.go
    lines: 161-235
    hash: 4457eff518177d45
    anchor: ac9e69a8ea0fa956
  - path: internal/export/root.go
    lines: 27-48
    hash: fbef69db739f7fd8
    anchor: 3787b06aa03e6f75
  - path: internal/export/root.go
    lines: 56-116
    hash: fbef69db739f7fd8
    anchor: 89ed3b1171d486b7
  - path: internal/export/root.go
    lines: 121-154
    hash: fbef69db739f7fd8
    anchor: e665a0baef967a0d
  - path: internal/export/root.go
    lines: 158-208
    hash: fbef69db739f7fd8
    anchor: c6a6b53871d3eeee
  - path: internal/export/root.go
    lines: 214-267
    hash: fbef69db739f7fd8
    anchor: 758cc2f5e30c09d8
  - path: internal/export/root.go
    lines: 533-557
    hash: fbef69db739f7fd8
    anchor: c8073c57accaf739
  - path: internal/export/root.go
    lines: 273-300
    hash: fbef69db739f7fd8
    anchor: 28168c95fa1aa73d
  - path: internal/export/root.go
    lines: 306-373
    hash: fbef69db739f7fd8
    anchor: 329f953658555125
  - path: internal/export/root.go
    lines: 380-433
    hash: fbef69db739f7fd8
    anchor: c1906217699d793e
  - path: internal/export/root.go
    lines: 435-463
    hash: fbef69db739f7fd8
    anchor: a314c555fabb660d
  - path: internal/export/root.go
    lines: 472-531
    hash: fbef69db739f7fd8
    anchor: 8314d09a5dd3c308
  - path: scripts/publish-github-pages.mjs
    lines: 85-155
    hash: 2c757086a0c50bea
    anchor: 604971ab1c188b88
  - path: scripts/publish-github-pages.mjs
    lines: 1329-1408
    hash: 2c757086a0c50bea
    anchor: faf4a1d74cd2198c
  - path: scripts/publish-github-pages.mjs
    lines: 170-245
    hash: 2c757086a0c50bea
    anchor: 81956336193ad9e5
  - path: scripts/publish-github-pages.mjs
    lines: 275-349
    hash: 2c757086a0c50bea
    anchor: 4699a4b418f16657
  - path: scripts/publish-github-pages.mjs
    lines: 645-724
    hash: 2c757086a0c50bea
    anchor: 5de47ea5957aaec0
  - path: scripts/publish-github-pages.mjs
    lines: 350-400
    hash: 2c757086a0c50bea
    anchor: bc80e136515e2be3
  - path: scripts/publish-github-pages.mjs
    lines: 525-595
    hash: 2c757086a0c50bea
    anchor: 33020d9208dd43b5
  - path: scripts/publish-github-pages.mjs
    lines: 596-643
    hash: 2c757086a0c50bea
    anchor: e3140761a64652ad
  - path: scripts/publish-github-pages.mjs
    lines: 1146-1219
    hash: 2c757086a0c50bea
    anchor: f719dbce9394906e
  - path: scripts/publish-github-pages.mjs
    lines: 740-819
    hash: 2c757086a0c50bea
    anchor: 02c5cef9dff8a803
  - path: scripts/publish-github-pages.mjs
    lines: 907-941
    hash: 2c757086a0c50bea
    anchor: 16b48de13f64a656
  - path: scripts/publish-github-pages.mjs
    lines: 945-1005
    hash: 2c757086a0c50bea
    anchor: bb59211c8f8dc1a5
  - path: scripts/publish-github-pages.mjs
    lines: 1071-1144
    hash: 2c757086a0c50bea
    anchor: 65b4b609f4e8b720
  - path: scripts/publish-github-pages.mjs
    lines: 1270-1310
    hash: 2c757086a0c50bea
    anchor: 226144694c4f894b
  - path: scripts/publish-github-pages.mjs
    lines: 1006-1070
    hash: 2c757086a0c50bea
    anchor: 1ec15e997de87c1f
  - path: scripts/publish-github-pages.mjs
    lines: 1409-1457
    hash: 2c757086a0c50bea
    anchor: 337c9e90857bb12f
related:
  - skills-workspace-export
  - knowledge-engine/engine-and-retrieval
  - knowledge-engine/knowledge-entry-contract
  - knowledge-engine/evidence-and-freshness
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T055322Z-7d8408
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:12:03Z"
scope_state:
  files: 7
  hash: 9267d5098c0f4ab9
---

## Source of Truth and Pipelines

Both pipelines produce derived read-only output while keeping `.rwiki/knowledge/` as the source of truth: neither modifies stored entries (`internal/export/export.go:23-78`, `scripts/publish-github-pages.mjs:1221-1269`).

```mermaid
flowchart LR
  Store[".rwiki/knowledge/**/*.md"] --> Engine["engine.Engine (Items, Verify, Freshness)"]
  Engine --> Export["export.Export (internal/export/export.go)"]
  Export --> Root["exportRoot (os.Root pin, writeFile, prune)"]
  Root --> Out["markdown (<id>.md + index.md) or knowledge.json + rwiki-export.json"]
  Store --> Pages["scripts/publish-github-pages.mjs (renderSite)"]
  Git["git ls-files"] --> Pages
  Pages --> Static["HTML + style.css + app.js + search-index.{json,js} + .nojekyll"]
  Static --> DryRun["--dry-run outDir"]
  Static --> Branch["temp dir -> origin/gh-pages -> optional gh api"]
```

For the surrounding external-contract boundary, see `skills-workspace-export`.

## Go Snapshot Export Flow

`internal/export` exposes `MarkerName` (`"rwiki-export.json"`), `FormatMarkdown` (`"markdown"`), `FormatJSON` (`"json"`), `ErrNotEmpty`, `Entry`, `Snapshot`, `Options{Dir, Format, Force}`, and `Result{Dir, Format, Entries, Files, Invalid}` (`internal/export/export.go:23-78`). `Export(ctx, eng, o)` runs these steps:

1. **Format and target checks:** Defaults empty `o.Format` to `FormatMarkdown`, rejects unknown formats, resolves symlink prefixes on `o.Dir` and `eng.P.Dir()` with `resolve`, and refuses exporting inside `.rwiki` via case-insensitive `within(stateDir, dir) || within(eng.P.Dir(), dir)` (`internal/export/export.go:80-160`, `internal/export/export.go:236-312`).
2. **Existing-directory guard:** Opens `openExportRoot(dir)` and calls `readMarker()`. If no valid marker is found and `!o.Force`, a non-empty directory fails with `ErrNotEmpty` (`internal/export/export.go:80-160`).
3. **Verification gating:** Loads `eng.Items()` and runs `eng.Verify(ctx, nil)`. Any entry with a load error (`it.Err != nil`) or a `knowledge.Error` issue is skipped and appended once to `Invalid`; `stale` and `unknown` freshness remain snapshot metadata rather than rejections, counted in `Snapshot.Counts` (`json:"freshness"`) (`internal/export/export.go:80-160`).
4. **Snapshot rendering:** For `FormatJSON`, writes indented `knowledge.json`. For `FormatMarkdown`, writes each entry as `<id>.md` via `renderPage` (preserving YAML front matter found by `splitHeader` and inserting `> Freshness when exported: **<state>**` plus any changed source paths; if `knowledge.Render` fails it returns `nil`, and if no `---\n...\n---\n` header exists it returns raw bytes) plus `index.md` via `renderIndex` (grouped by `kindOrder` from `overview` to `lesson`, plus any unlisted kinds, sorted by `ID`, marking non-`fresh` entries `_(<state>)_`) (`internal/export/export.go:161-235`, `internal/export/export.go:236-312`).
5. **Marker and pruning:** Stamps each emitted file with `stampFile` (`OwnedFile{Path, Size, SHA256}`), writes `rwiki-export.json` with `marker.Entries = nil` and `Files` including `MarkerName`, and calls `target.prune(res.Files, previous.Owned)` (`internal/export/export.go:161-235`). Note that the marker `json.MarshalIndent` error is ignored.

## Confined Filesystem Safety (`os.Root`)

`internal/export/root.go` confines every read, write, and delete to an `os.Root` handle (`maxMarkerBytes = 8 << 20`, 8 MiB) (`internal/export/root.go:27-48`). Because checks and mutations are separate syscalls, the package notes it does not isolate against simultaneous writes by another process (a verified directory can still be moved).

- **Opening and pinning:** `openExportRoot` rejects symlink or non-directory targets via `os.Lstat`. If `dir` exists, `openVerifiedRoot` opens `os.OpenRoot(dir)` and checks `filepath.EvalSymlinks(dir) == dir`, `IsDir()`, and `os.SameFile` against `os.Stat(dir)`. If `dir` is missing, `deepestExistingDir` finds the deepest existing non-symlink ancestor, `ensureDirChain` creates missing segments with `root.Mkdir(..., 0o755)` (re-checking `Lstat` on races), and `ar.OpenRoot(rel)` is re-verified with `EvalSymlinks` and `SameFile` (`internal/export/root.go:56-116`, `internal/export/root.go:121-154`, `internal/export/root.go:158-208`, `internal/export/root.go:214-267`).
- **Output allowlist:** `checkOutputName` rejects empty strings, NUL bytes, backslashes, leading `/`, absolute paths, and uncleaned paths, accepting only `MarkerName`, `index.md`, `knowledge.json`, or `<id>.md` where `knowledge.ValidID(id)` is true (`internal/export/root.go:533-557`).
- **Marker validation:** `readMarker` accepts a previous `rwiki-export.json` only if it is regular, non-symlinked, `<= maxMarkerBytes`, matches `sameRegular` across `Lstat` and opened `Stat`, reads within `io.LimitReader(f, maxMarkerBytes+1)`, parses as JSON with `FormatMarkdown` or `FormatJSON`, and has a non-nil `Files` slice (`internal/export/root.go:273-300`).
- **Atomic writes:** `writeFile` validates the name, calls `checkPinned("", r.root)`, runs `ensureDirChain`, and pins the parent via `pinDir` (which validates every segment with `checkDirChain` and confirms `SameFile` via `checkPinned`). Existing non-regular targets are refused. It allocates `.tmp-<base>-<16-hex>` via `createTempIn` (`O_WRONLY|O_CREATE|O_EXCL`, mode `0o644`, up to 10 attempts), writes, calls `f.Sync()` and `f.Close()`, re-runs `checkPinned` and destination `sameRegular` (or confirms non-existence), calls `pinned.Rename`, and runs best-effort `syncRoot` (`internal/export/root.go:306-373`, `internal/export/root.go:380-433`, `internal/export/root.go:435-463`).
- **Conservative pruning:** `prune` skips paths in `keep`, `MarkerName`, negative `Size`, digest lengths other than `2*sha256.Size`, and invalid `checkOutputName` entries, so legacy digestless markers authorize no deletions. `pruneFile` leaves files untouched when `pinDir` fails, the file is missing/non-regular/wrong size, `sameRegular` fails, or the streaming SHA-256 over `io.LimitReader(f, rec.Size)` mismatches; it returns an error only if `checkPinned` detects a changed directory before `pinned.Remove` (`internal/export/root.go:472-531`, `internal/export/root.go:533-557`).

## GitHub Pages Publisher

`scripts/publish-github-pages.mjs` is a standalone Node.js CLI invoked as `node scripts/publish-github-pages.mjs [repoPath] [--branch <name>] [--dry-run <outDir>] [--no-api]` (`-h`/`--help` prints usage). Invalid `--branch` values rejected by `sanitizeBranchName` silently fall back to `"gh-pages"` (`scripts/publish-github-pages.mjs:85-155`, `scripts/publish-github-pages.mjs:1329-1408`).

1. **Discovery and frontmatter parsing:** `renderSite` queries `git ls-files` into `knownFiles`, walks `.rwiki/knowledge` (max depth 6, skipping symlinks), and throws if zero `.md` files exist (`scripts/publish-github-pages.mjs:1221-1269`). `parseEntryMarkdown` parses YAML frontmatter (`id`, `kind`, `title`, `summary`, `tags`, `related`, `origin.at`, `origin.commit`), including block scalars (`|`, `>`, `|-`, `>-`) and inline/indented lists, falling back to the first H1 then `relId` for title and `"module"` for kind (`scripts/publish-github-pages.mjs:170-245`).
2. **Navigation tree and slugs:** `sortEntries` places `overview`, `architecture`, then entries ordered by `KIND_ORDER` and `id`. `buildNavTree` and `renderNavHtml` emit collapsible `<details>`/`<summary>` groups (opening `depth === 0` and active ancestor branches). `slugifyEntryId` replaces `/` with `--` and prefixes reserved slugs (`index`, `404`, `assets`) with `doc-`; `home` (`overview`, else `architecture`, else first sorted entry) renders as `index.html` (`scripts/publish-github-pages.mjs:275-349`, `scripts/publish-github-pages.mjs:645-724`, `scripts/publish-github-pages.mjs:1221-1269`).
3. **Markdown, citations, and HTML:** `renderInline` links backticked `path:line(-end)` citations to GitHub blob line anchors only when `ctx.knownFiles.has(path)`, resolves backticked entry IDs, `[[label|id]]`, and relative `.md` links (`resolveWikiHref`), and guards URL schemes via `sanitizeHref` (`scripts/publish-github-pages.mjs:85-155`, `scripts/publish-github-pages.mjs:275-349`, `scripts/publish-github-pages.mjs:350-400`). `renderMarkdownToHtml` handles fenced code blocks with copy buttons, `mermaid` cards, heading anchors (capturing `h2`/`h3` for the TOC), GFM tables, alerts (`NOTE`/`TIP`/`IMPORTANT`/`WARNING`/`CAUTION`), and task lists (`scripts/publish-github-pages.mjs:525-595`, `scripts/publish-github-pages.mjs:596-643`). `renderHtmlPage` wraps content with `lang="zh-CN"` and localized `KIND_LABELS_ZH` labels, tags, related cards, and prev/next pager links (`scripts/publish-github-pages.mjs:1146-1219`).
4. **Styling, drawer, and Mermaid:** `buildStaticCss` supports light/dark theming via `color-scheme: light dark`, `prefers-color-scheme`, `:root:has(> head > meta[name="color-scheme"])`, and `light-dark()`, plus a mobile scroll-snap `<dialog id="mobile-drawer" class="Drawer">` with `scroll-timeline` backdrop fade (`scripts/publish-github-pages.mjs:740-819`, `scripts/publish-github-pages.mjs:907-941`). `buildStaticAppJs` manages `localStorage` (`rwiki-color-scheme`), sidebar filtering, copy-code, TOC `IntersectionObserver`, scroll-fallback drawer close, and lazy Mermaid v11 rendering from `cdn.jsdelivr.net/npm/mermaid@11/dist/mermaid.esm.min.mjs` with `securityLevel: "strict"` (`scripts/publish-github-pages.mjs:945-1005`, `scripts/publish-github-pages.mjs:1071-1144`).
5. **Search index:** `renderSite` emits `.nojekyll`, `404.html`, `assets/search-index.json`, and `assets/search-index.js` (`window.__RWIKI_SEARCH_INDEX__` with `<` escaped as `\u003c`), truncating plain-text bodies to 2600 chars (`scripts/publish-github-pages.mjs:1270-1310`). Cmd/Ctrl+K or `/` opens `dialog.SearchDialog`; `renderSearch` requires every whitespace-separated term, scores with weights `[12, 6, 5, 4, 2]` across `title`, `headings`, `tags`, `summary`, and `text`, and returns the top 16 hits (first 10 on empty query) with arrow/Enter navigation (`scripts/publish-github-pages.mjs:1006-1070`).
6. **Commit, push, and Pages API:** In `--dry-run <outDir>`, `main` wipes and writes `outDir` without needing a GitHub remote. Otherwise it requires a `github.com`/`*.github.com` `origin` (`parseGithubRemoteUrl`), renders into a temp `rwiki-gh-pages-cli-*` dir, shallow-clones an existing target branch (deleting non-`.git` files via `clearDirExceptGit`) or runs `git init` + `checkout -b`, copies output, commits/pushes only when `git status --porcelain` is non-empty, and removes the temp dir in `finally` (`scripts/publish-github-pages.mjs:1329-1408`). Unless `--no-api` is set, it checks `GET repos/<owner>/<repo>/pages` or `POST`s `build_type=legacy`, `source[branch]=<pagesBranch>`, `source[path]=/` via `gh api`, warning without failing if activation errors after push, and prints `LIVE_URL=` (`deriveExpectedPagesUrl` fallback) (`scripts/publish-github-pages.mjs:1409-1457`).
