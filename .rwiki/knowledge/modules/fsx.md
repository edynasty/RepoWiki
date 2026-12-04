---
schema: 1
id: modules/fsx
kind: module
title: internal/fsx — confined project access, universal ignore engine and hashing
summary: 'The only way RepoWiki reads project files: `os.Root`-confined access that refuses any symbolic link, the layered Universal Ignore Policy Engine with unoverridable security hard limits and path-explanation diagnostics, glob matching, and the content hashes freshness rests on. Read it before adding a file read, an ignore tier, a glob feature, or an exclusion reason.'
tags:
  - filesystem
  - policy
  - ignore
  - glob
  - security
  - hashing
scope:
  - internal/fsx/**
sources:
  - path: internal/fsx/root.go
    lines: 1-5
    hash: 147e4a3d2a8adf99
    anchor: 5054fda5d3fe5f62
  - path: internal/fsx/policy.go
    lines: 52-53
    hash: 9b2c1ad43a228ecf
    anchor: 8b2913c0544bb291
  - path: internal/fsx/root.go
    lines: 36-49
    hash: 147e4a3d2a8adf99
    anchor: fb4ff51618aa8019
  - path: internal/fsx/policy.go
    lines: 54-95
    hash: 9b2c1ad43a228ecf
    anchor: 6099abd997153933
  - path: internal/fsx/ignore.go
    lines: 21-134
    hash: 8350b835e97a07b7
    anchor: 68fca756634d7064
  - path: internal/fsx/glob.go
    lines: 24-47
    hash: 2140c8e4ea2d429e
    anchor: a88c81eccbc5019c
  - path: internal/fsx/root.go
    lines: 51-73
    hash: 147e4a3d2a8adf99
    anchor: 1d198ad866b0d659
  - path: internal/fsx/root.go
    lines: 78-100
    hash: 147e4a3d2a8adf99
    anchor: cb7c14688d587c87
  - path: internal/fsx/root.go
    lines: 102-125
    hash: 147e4a3d2a8adf99
    anchor: b5e9d1bd9cb67af9
  - path: internal/fsx/root.go
    lines: 127-137
    hash: 147e4a3d2a8adf99
    anchor: e2df0c917e474c35
  - path: internal/fsx/root.go
    lines: 139-196
    hash: 147e4a3d2a8adf99
    anchor: 938f755e77f8660a
  - path: internal/fsx/root.go
    lines: 198-234
    hash: 147e4a3d2a8adf99
    anchor: ebdf6b47a0915d6a
  - path: internal/fsx/root.go
    lines: 236-317
    hash: 147e4a3d2a8adf99
    anchor: f5585ea64cc44fa6
  - path: internal/fsx/root.go
    lines: 319-329
    hash: 147e4a3d2a8adf99
    anchor: eac129c32e85c8d0
  - path: internal/fsx/root.go
    lines: 331-395
    hash: 147e4a3d2a8adf99
    anchor: 8c68693fbd83fe5c
  - path: internal/fsx/root.go
    lines: 397-480
    hash: 147e4a3d2a8adf99
    anchor: 2d10e1afdc4c618d
  - path: internal/fsx/policy.go
    lines: 101-104
    hash: 9b2c1ad43a228ecf
    anchor: a93b3e55c2011fd5
  - path: internal/fsx/policy.go
    lines: 8-17
    hash: 9b2c1ad43a228ecf
    anchor: c5b0551a316ff240
  - path: internal/fsx/policy.go
    lines: 278-343
    hash: 9b2c1ad43a228ecf
    anchor: d9bf853959b28a32
  - path: internal/fsx/ignore.go
    lines: 958-960
    hash: 8350b835e97a07b7
    anchor: 0868ef56f6e4f313
  - path: internal/fsx/policy.go
    lines: 19-39
    hash: 9b2c1ad43a228ecf
    anchor: e085d3c19b6e76ab
  - path: internal/fsx/policy.go
    lines: 344-364
    hash: 9b2c1ad43a228ecf
    anchor: ee3b2a8ddeca9730
  - path: internal/fsx/ignore.go
    lines: 16-32
    hash: 8350b835e97a07b7
    anchor: fee832ef4740dbc1
  - path: internal/fsx/ignore.go
    lines: 758-843
    hash: 8350b835e97a07b7
    anchor: c520865b65256367
  - path: internal/fsx/ignore.go
    lines: 415-435
    hash: 8350b835e97a07b7
    anchor: f94a5cac520c9181
  - path: internal/fsx/policy.go
    lines: 43-50
    hash: 9b2c1ad43a228ecf
    anchor: a0c1ddd161c56607
  - path: internal/fsx/ignore.go
    lines: 161-172
    hash: 8350b835e97a07b7
    anchor: cf5f3f84d176a17d
  - path: internal/fsx/ignore.go
    lines: 276-302
    hash: 8350b835e97a07b7
    anchor: a34f84ad854a98f2
  - path: internal/fsx/ignore.go
    lines: 61-66
    hash: 8350b835e97a07b7
    anchor: a1c2c23b3674ab8e
  - path: internal/fsx/ignore.go
    lines: 844-861
    hash: 8350b835e97a07b7
    anchor: e81f93c0f7445b00
  - path: internal/fsx/ignore.go
    lines: 467-632
    hash: 8350b835e97a07b7
    anchor: 2092b122d6345209
  - path: internal/fsx/policy.go
    lines: 100-125
    hash: 9b2c1ad43a228ecf
    anchor: f46bef68329d683a
  - path: internal/fsx/root.go
    lines: 515-679
    hash: 147e4a3d2a8adf99
    anchor: 00fce67e3d8b0c8e
  - path: internal/fsx/policy.go
    lines: 240-262
    hash: 9b2c1ad43a228ecf
    anchor: f86d26b37ab6bf53
  - path: internal/fsx/policy.go
    lines: 260-277
    hash: 9b2c1ad43a228ecf
    anchor: 1fdcc86bfcfe881b
  - path: internal/fsx/glob.go
    lines: 76-176
    hash: 2140c8e4ea2d429e
    anchor: 1d1b43314dde0ab6
  - path: internal/fsx/glob.go
    lines: 64-74
    hash: 2140c8e4ea2d429e
    anchor: 3f8b5e7b95880a26
  - path: internal/fsx/root.go
    lines: 482-489
    hash: 147e4a3d2a8adf99
    anchor: f3c329ecde07f8b9
  - path: internal/fsx/root.go
    lines: 491-498
    hash: 147e4a3d2a8adf99
    anchor: a5eea017105cbbe2
  - path: internal/fsx/root.go
    lines: 500-512
    hash: 147e4a3d2a8adf99
    anchor: 507d3c69d39fac72
  - path: internal/fsx/root.go
    lines: 25-36
    hash: 147e4a3d2a8adf99
    anchor: 25e4282809c18fc2
  - path: internal/fsx/root.go
    lines: 296-306
    hash: 147e4a3d2a8adf99
    anchor: bc1e7ffa51a10b7b
  - path: internal/project/project.go
    lines: 84-152
    hash: 3951a0e2346feef1
    anchor: 2ee033a2650ae43a
  - path: internal/engine/engine.go
    lines: 62-81
    hash: bbbf80f0b2b9231b
    anchor: 3cfa904a6ef22cb5
  - path: internal/engine/engine.go
    lines: 86-90
    hash: bbbf80f0b2b9231b
    anchor: ebbb8a3a982921e8
  - path: internal/generate/tools.go
    lines: 774-795
    hash: 70b05de44f8a4df2
    anchor: 5ea6be4ea8ac240b
  - path: internal/evidence/freshness.go
    lines: 103-122
    hash: 7ebbae774c8c92a1
    anchor: ae21f3217e13cf0b
  - path: internal/fsx/fsx_test.go
    lines: 432-488
    hash: 2cd1944b3e3d2478
    anchor: 7f973969d1b6c417
  - path: internal/fsx/fsx_test.go
    lines: 140-209
    hash: 2cd1944b3e3d2478
    anchor: 0a930b52971c771f
  - path: internal/fsx/fsx_test.go
    lines: 59-73
    hash: 2cd1944b3e3d2478
    anchor: 135746ed2eb39b2e
related:
  - modules/evidence
  - modules/project
  - modules/index
basis: source
managed: true
origin:
  by: agent:neon
  commit: 86e03c2d0be7b2f65e2c704dc17b6a7b84ef907e
  at: "2026-12-03T09:18:31Z"
scope_state:
  files: 10
  hash: cbe029f9a92c5007
---

## Responsibility

`internal/fsx` is RepoWiki's single entry point for reading a project. It
confines every access to the project root with `os.Root`, refuses any path
that goes through a symbolic link, enforces security hard limits and a
layered Universal Ignore Policy Engine in code rather than in prompts,
explains allow/deny decisions with rule attribution, and computes the content
hashes that knowledge freshness rests on (`internal/fsx/root.go:1-5`,
`internal/fsx/policy.go:52-53`).

## Key types

- `Root` holds the resolved project dir, a `*Policy`, a read size limit and
  the underlying `*os.Root`, with an optional `Lister` candidate supplier for
  `Files` (`internal/fsx/root.go:36-49`).
- `Policy{Exclude, Include, IgnoreFiles}` holds project patterns and optional
  ignore file names plus a compiled `*ignoreEngine` attached via `LoadIgnore`
  (which clones the receiver rather than mutating it)
  (`internal/fsx/policy.go:54-95`).
- `IgnoreTier`, `RuleMatch`, `RefusedIgnoreSource`, `PathExplanation` and
  `IgnoreOptions` model the 10-tier ignore engine, sanitized security refusals,
  and diagnostics (`internal/fsx/ignore.go:21-134`).
- `Glob` is a compiled pattern with a `sync.Map` cache
  (`internal/fsx/glob.go:24-47`).

## Opening, path cleaning and explanation

`Open` makes the dir absolute, resolves symlinks of the root directory itself,
calls `os.OpenRoot`, defaults `MaxReadBytes` to 256 KiB, and — when `policy`
does not already have an ignore engine attached — calls
`policy.LoadIgnore(IgnoreOptions{ProjectRoot: abs})` so standalone callers
get uniform ignore handling (`internal/fsx/root.go:51-73`).

`Clean` normalises a caller path to slash-separated form and rejects absolute
paths, backslashes, Windows drive letters, NUL bytes and anything escaping
with `..` (`internal/fsx/root.go:78-100`). On Windows (`windowsNames`, a
variable tests flip on) `aliasesOnWindows` also rejects names Windows resolves
differently from the policy's view: alternate data streams (`a.txt:x`),
trailing dots or spaces (`.env.` opens `.env`) and 8.3 short names (`GIT~1`
may be `.git`) (`internal/fsx/root.go:102-125`). `Check` cleans then applies
`Policy.Excluded` (`internal/fsx/root.go:127-137`).

`Root.Explain` runs the full diagnostic pipeline for `rwiki explain-path`:
path cleaning (`reason: "outside"`, `hardLimit: true` on failure), symlink
confinement along existing path segments (`reason: "symlink"`,
`hardLimit: true`), directory detection (trailing `/` or `Lstat` `IsDir`), and
`Policy.ExplainPath` (`internal/fsx/root.go:139-196`).

## Reads

Every read, stat and directory listing first runs `noLinks`, which `Lstat`s
each path component through the confined root, requires every parent segment
to be a real directory (rejecting symlinks, Windows junctions/reparse points
with `ModeIrregular`, and non-directory parents), and fails with `ErrExcluded`,
reason `symlink`, when any component is a symbolic link or irregular link
(`internal/fsx/root.go:198-234`). `os.Root` alone only stops links that leave
the project; a link inside could make an allowed name read an excluded file
(`docs/notes.txt` -> `.env`).

`ReadFile` goes through `open` (`Check`, `noLinks`, pre-open regular-file and
size verification so FIFOs/sockets/devices/directories never block in open,
non-blocking `O_NONBLOCK` open on Unix, and post-open `f.Stat()`/`os.SameFile`
identity confirmation), maps an `os.Root` "escapes" error to `ErrOutside`, and
enforces `limit` with `io.LimitReader` when positive (`limit <= 0` means no
size limit, used for hashing; model-facing reads pass a limit); `Stat`
returns `Lstat` information after the same policy and link checks
(`internal/fsx/root.go:236-317`). `ReadText` reads with `MaxReadBytes` and
rejects non-text (`internal/fsx/root.go:319-329`). `ReadDir` evaluates
non-root directories with `ExplainPath(c, true)` (refusing excluded pruned
dirs and hard limits), runs `noLinks`, lists one level omitting excluded
children, and sorts by name (`internal/fsx/root.go:331-395`).

`Files` returns every allowed regular file, sorted: with a lister it uses that
list; otherwise it walks with `filepath.WalkDir` pruning via `ExcludedDir`
without following symlinks. Either way, every candidate is cleaned, filtered
with `Policy.Excluded`, and `Lstat`ed to drop non-regular files and symlinks
(`internal/fsx/root.go:397-480`).

## Exclusion policy and Universal Ignore Policy Engine

`Policy.Excluded` delegates to `Policy.ExplainPath(rel, false)`
(`internal/fsx/policy.go:101-104`). Reason codes are `secret`, `internal`,
`generated`, `ignored`, `configured` and `symlink` — stable codes that appear
in JSON output and validation issues (`internal/fsx/policy.go:8-17`).

Evaluation runs in two phases (`internal/fsx/policy.go`):

1. **Phase 1 — Security hard limits** (`internal/fsx/policy.go:278-343`),
   evaluated case-insensitively and never overridable by Git tracking, ignore
   negations or `include`:
   - any path segment matching `isInternalSegment` (`.git`, `.hg`, `.svn`,
     `.jj`, `.rwiki`, `.repowiki`) → `internal`
     (`internal/fsx/ignore.go:958-960`);
   - built-in `DefaultSecretPatterns` (minus template names in `secretAllow`
     such as `.env.example`) → `secret` (`internal/fsx/policy.go:19-39`,
     `internal/fsx/policy.go:344-364`).
2. **Phase 2 — Layered ignore and config rules** (`internal/fsx/policy.go`,
   `internal/fsx/ignore.go:16-32`, `internal/fsx/ignore.go:758-843`):
   When loaded with `LoadIgnore`, `ignoreEngine` evaluates 10 ascending
   precedence tiers (last match wins; within a tier, shallower directory
   before deeper directory, then explicit order and line number,
   `internal/fsx/ignore.go:415-435`):
   - Tier 1 `generated`: `DefaultGeneratedDirs` (`vendor`, `dist`, `.venv`,
     `.idea`, etc., matched case-sensitively, `internal/fsx/policy.go:43-50`);
   - Tier 2 `git_global`: `core.excludesFile` / XDG `git/ignore`; path
     expansion failures are reported without printing the raw path;
   - Tier 3 `git_local`: `<GitCommonDir>/info/exclude`;
   - Tier 4 `gitignore`: `.gitignore` (monorepo ancestor dirs up to `GitTop`,
     project root and nested dirs);
   - Tier 5 `ignore_file`: opt-in `ignore_files` from `.rwiki/config.yaml`
     (bare names like `DefaultOptionalIgnoreNames` — `.cursorignore`,
     `.aiderignore`, `.dockerignore`, etc. — discovered recursively, or
     confined relative paths loaded once, `internal/fsx/ignore.go:161-172`,
     `internal/fsx/ignore.go:276-302`);
   - Tier 6 `dot_ignore`: `.ignore`;
   - Tier 7 `rgignore`: `.rgignore`;
   - Tier 8 `repowikiignore`: `.repowikiignore`;
   - Tier 9 `rwikiignore`: `.rwikiignore`;
   - Tier 10 `configured`: `.rwiki/config.yaml` `exclude` and `include`.

Git tracking semantics (`internal/fsx/ignore.go:61-66`,
`internal/fsx/ignore.go:758-843`): Git-only tiers (`git_global`, `git_local`,
`gitignore`) do not exclude Git-tracked files (and `ExplainPath` attaches a
note when a tracked file matches `.gitignore`), whereas RepoWiki knowledge
tiers (`ignore_file` through `configured`) and built-in generated directories
apply to tracked files too. Ancestor directories are checked shallowest to
deepest: an excluded parent excludes its descendants unless `config.include`
re-admits a `generated` path or a strictly higher-tier negation re-includes
the descendant (`higherTierInclude`, `internal/fsx/ignore.go:844-861`). A
legacy case-insensitive `config.exclude` fallback runs when no layered rule
matched, and a standalone `Policy` without `LoadIgnore` falls back to
case-insensitive `Exclude` and `DefaultGeneratedDirs` + `Include`
(`internal/fsx/policy.go`).

`parseSingleRule` implements `gitignore(5)` line parsing — stripping unescaped
trailing spaces, ignoring comments, handling `!` negation and `\!`/`\#`
escapes, trailing `/` dir-only flags, and leading/interior `/` anchoring — and
validates/matches patterns with `github.com/bmatcuk/doublestar/v4`
(`internal/fsx/ignore.go`). Rule files are bounded to 2 MiB. Project and
ancestor loads use confined paths, hard limits and rooted reads without
child links. Git-designated files use a separate loader (`readTrustedGitIgnoreFile`) that normalizes both the raw path and its
`EvalSymlinks`-resolved path through `normalizeSecurityPath` (handling Unix `/`,
Windows drive/UNC/extended-length paths, ADS, and trailing dots/spaces) before
opening non-blockingly, exempting only canonical `<GitCommonDir>/info/exclude`
from the `.git` internal check, and recording intentional security refusals via
sanitized `RefusedIgnoreSource` metadata (`Policy.RefusedIgnoreSources()` and
`PathExplanation.RefusedSources`, without quoting restricted target paths or
content) (`internal/fsx/ignore.go:467-632`, `internal/fsx/policy.go:100-125`).
Shared pinned-root directory and regular-file helpers (`OpenRealDir`,
`EnsureRealDir`, `ReadRegularInRoot`, `OpenRootReadOnly`, `OpenRootDirReadOnly`)
at the bottom of `root.go` are reused across `project`, `workspace`, `store`,
and runtime history (`internal/fsx/root.go:515-679`).

`ExcludedDir` (`internal/fsx/policy.go:240-262`) delegates to
`shouldPruneDir` (`internal/fsx/ignore.go`) when an ignore engine is
loaded. Pruning is intentionally conservative: it never prunes a Git-ignored
directory containing tracked files (`trackedDirs`), a generated directory
with a matching `hasIncludeUnder` (`internal/fsx/policy.go:260-277`), or any
directory when a strictly higher-tier negation exists. `PromptSummary`
(`internal/fsx/ignore.go`) produces a bounded summary of active
ignore sources and up to 12 project excludes as guidance for external coding
agents.

## Glob syntax

`globToRegexp` compiles config/scope/secret globs
(`internal/fsx/glob.go:76-176`) with: `*` = any run except `/`; `**` = any
number of whole segments, including none (a trailing `**` after `/` also
matches the directory itself); `?` = one character except `/`;
`[abc]`/`[!abc]` classes; `{a,b}` alternatives with no nesting. A pattern
without `/` matches the base name at any depth via a `(?:.*/)?` prefix, and a
trailing `/` matches the directory and everything below it. Empty patterns,
backslash separators, unterminated classes or alternatives, nested
alternatives, and unmatched `}` fail compilation. `MatchAny` ignores invalid
patterns (`internal/fsx/glob.go:64-74`), so a malformed project glob silently
matches nothing.

## Hashing and text detection

`IsText` checks for no NUL byte anywhere in the data and valid UTF-8, scanning
the whole input (`internal/fsx/root.go:482-489`). `Normalize` converts CRLF
to LF (`internal/fsx/root.go:491-498`). `HashBytes` is the first 64 bits of
SHA-256 over normalised content, hex encoded, and `HashFile` reads a whole
file with no size limit and hashes it (`internal/fsx/root.go:500-512`).

## Error values

`ErrOutside`, `ErrExcluded`, `ErrNotText`, `ErrTooLarge`, `ErrUnsafePath` are
sentinel errors callers match with `errors.Is` (`internal/fsx/root.go:25-36`). A
symbolic link anywhere on the path is `ErrExcluded` carrying reason `symlink`;
`ReadFile` still wraps `os.Root` escape errors into `ErrOutside` for the
non-link case (`internal/fsx/root.go:296-306`).

## How it is used

`project.Policy` constructs the loaded ignore policy with Git metadata and
`project.OpenRoot` opens `fsx.Open(p.Root, p.Policy(), nil)`
(`internal/project/project.go:84-152`). `engine` opens the root once, passes
`Inventory: root.Files` to `evidence.Checker`
(`internal/engine/engine.go:62-81`), and exposes `ExplainPath`
(`internal/engine/engine.go:86-90`). The generate tools use `root.Check`,
`ReadFile`, `Stat` and `CompileGlob` (`internal/generate/tools.go`),
recording file snapshot hashes for TOCTOU tracking on returned search matches
(`internal/generate/tools.go:774-795`). `evidence` uses `Root.ReadFile`,
`IsText`, `Normalize` and `HashBytes` (`internal/evidence/freshness.go:103-122`).

## Pitfalls

- Never bypass `Root` with `os.ReadFile` for project files: that would skip
  confinement and the policy.
- Symlinks are refused, not resolved: resolving one would let an allowed
  name reach an excluded file, which is why `noLinks` runs before every open
  (`internal/fsx/root.go:198-234`, `internal/fsx/fsx_test.go:432-488`).
- `Clean` is not the same as `filepath.Clean`; it rejects backslashes so a
  Windows-shaped path can never address a project file, and on Windows also
  alias names the policy cannot see (`internal/fsx/root.go:78-100`).
- `Files` always filters candidates through `Policy.Excluded` and `Lstat`,
  dropping deleted tracked files and symlinks even when a lister is supplied
  (`internal/fsx/root.go:397-480`).
- Security hard limits (Phase 1) must stay ahead of Phase 2 so no `.rwikiignore`
  negation or `config.include` can ever expose `.env`, `.git` or `.rwiki`.
- The glob cache is process-global and unbounded; patterns come from
  configuration and citations, not arbitrary per-request input.

## Change checklist

1. Adding an exclusion reason or tier means updating CLI diagnostics and docs
   because reason strings are contract (`internal/fsx/policy.go:8-17`).
2. New read helpers must call `Check` and then `noLinks` before touching
   `os.Root`, and must handle directories/non-regular files.
3. If glob syntax or ignore precedence changes, update the tests in
   `internal/fsx` (`internal/fsx/fsx_test.go:140-209`, Windows name rules at
   `internal/fsx/fsx_test.go:59-73`, and the ignore engine unit tests).
