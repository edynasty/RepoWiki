---
schema: 1
id: storage-and-policy/ignore-policy-and-secrets
kind: module
title: Ignore Policy, Globbing, and Secrets
summary: Implements internal/fsx's os.Root confinement, two-phase Universal Ignore Policy Engine (non-overridable Phase 1 hard limits and 10-tier Phase 2 rules), non-blocking open wrappers, compiled glob matching, and internal/secrets credential scanning. Read it before changing file-access boundaries, ignore discovery or precedence, rule-file safety checks, glob syntax, or secret redaction.
tags:
  - fsx
  - ignore-policy
  - os-root
  - glob
  - secrets
  - gitignore
  - security
scope:
  - /internal/fsx/
  - /internal/secrets/
sources:
  - path: internal/fsx/policy.go
    lines: 10-52
    hash: 743c2ea4cf96bba5
    anchor: 7df49d17ad54e606
  - path: internal/fsx/policy.go
    lines: 345-388
    hash: 743c2ea4cf96bba5
    anchor: 3665f7c43279f776
  - path: internal/fsx/root.go
    lines: 53-76
    hash: d2bd094928bb8662
    anchor: eab2a187cfdfc48b
  - path: internal/fsx/root.go
    lines: 81-127
    hash: d2bd094928bb8662
    anchor: 1953b0c54da674c8
  - path: internal/fsx/root.go
    lines: 142-186
    hash: d2bd094928bb8662
    anchor: 6601500deb17bcf8
  - path: internal/fsx/root.go
    lines: 548-592
    hash: d2bd094928bb8662
    anchor: 516f0c3764ac5833
  - path: internal/fsx/root.go
    lines: 650-712
    hash: d2bd094928bb8662
    anchor: c2e33f6ccf93491a
  - path: internal/fsx/open_unix.go
    lines: 1-28
    hash: 9d35df51b0686b3f
    anchor: df3536fe6e215ec3
  - path: internal/fsx/open_other.go
    lines: 1-17
    hash: e69a393b1804058f
    anchor: 0ebc29dcfd4268fc
  - path: internal/fsx/policy.go
    lines: 290-344
    hash: 743c2ea4cf96bba5
    anchor: 8955551e5a4c86a5
  - path: internal/fsx/ignore.go
    lines: 1001-1056
    hash: 56c9e6e39ad1ba08
    anchor: 3ea25095161e45c6
  - path: internal/fsx/ignore.go
    lines: 22-69
    hash: 56c9e6e39ad1ba08
    anchor: 4443478708f597f8
  - path: internal/fsx/policy.go
    lines: 73-108
    hash: 743c2ea4cf96bba5
    anchor: 1f63eada63a7a4c3
  - path: internal/fsx/ignore.go
    lines: 191-265
    hash: 56c9e6e39ad1ba08
    anchor: 5a47092f7149ba89
  - path: internal/fsx/ignore.go
    lines: 268-321
    hash: 56c9e6e39ad1ba08
    anchor: 2237bc1d0211ab04
  - path: internal/fsx/ignore.go
    lines: 322-358
    hash: 56c9e6e39ad1ba08
    anchor: 3ea950ad652d39ab
  - path: internal/fsx/ignore.go
    lines: 360-423
    hash: 56c9e6e39ad1ba08
    anchor: da55be3623f2eeb1
  - path: internal/fsx/ignore.go
    lines: 426-481
    hash: 56c9e6e39ad1ba08
    anchor: 38094b30466a10ca
  - path: internal/fsx/ignore.go
    lines: 674-743
    hash: 56c9e6e39ad1ba08
    anchor: 647a6d68fe9920ef
  - path: internal/fsx/ignore.go
    lines: 761-825
    hash: 56c9e6e39ad1ba08
    anchor: d0ef9dce0c246114
  - path: internal/fsx/ignore.go
    lines: 828-888
    hash: 56c9e6e39ad1ba08
    anchor: 492129e3d5f2c5bd
  - path: internal/fsx/ignore.go
    lines: 890-970
    hash: 56c9e6e39ad1ba08
    anchor: 5cfca3349e50443f
  - path: internal/fsx/policy.go
    lines: 113-180
    hash: 743c2ea4cf96bba5
    anchor: cbd8df6861a27ce4
  - path: internal/fsx/policy.go
    lines: 240-290
    hash: 743c2ea4cf96bba5
    anchor: 7a7d484684f55f75
  - path: internal/fsx/ignore.go
    lines: 483-547
    hash: 56c9e6e39ad1ba08
    anchor: f15c315a46da3198
  - path: internal/fsx/ignore.go
    lines: 564-632
    hash: 56c9e6e39ad1ba08
    anchor: 837eb9a0d36ca890
  - path: internal/fsx/ignore.go
    lines: 72-135
    hash: 56c9e6e39ad1ba08
    anchor: bf9dcc00bd9a1ab3
  - path: internal/fsx/glob.go
    lines: 28-73
    hash: 2140c8e4ea2d429e
    anchor: 8953bb0967e00744
  - path: internal/fsx/glob.go
    lines: 75-177
    hash: 2140c8e4ea2d429e
    anchor: 038f41a20b627487
  - path: internal/secrets/secrets.go
    lines: 13-109
    hash: 2412c2a84c2775dc
    anchor: 66a29321b39598ce
related:
  - storage-and-policy
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T055322Z-7d8408
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:13:33Z"
scope_state:
  files: 12
  hash: 6749b827c682083f
---

## Responsibility and Evaluation Flow

`internal/fsx` gates repository access behind `os.Root` confinement and a two-phase Universal Ignore Policy Engine, while `internal/secrets` scans text for credential patterns before content enters knowledge entries or prompts (`storage-and-policy`).

```mermaid
flowchart TD
    CALL["Caller (Root.Explain / Policy.Excluded / Files)"]
    CLEAN["Phase 1a: Clean (outside)"]
    SYM["Phase 1b: Lstat walk + os.Root (symlink)"]
    HARD["Phase 1c: normalizeSecurityPath + hardLimit (internal, secret)"]
    BUILD["buildIgnoreEngine (readConfinedIgnoreFile / readTrustedGitIgnoreFile)"]
    EVAL["Phase 2: ignoreEngine.evaluate (Tier 1-10, dirCache, nonGitRules)"]
    GLOB["glob.go (CompileGlob, globToRegexp, MatchAny)"]
    SEC["internal/secrets (Scan, looksRandom, redact)"]

    CALL --> CLEAN --> SYM --> HARD
    HARD -->|pass| EVAL
    HARD -->|deny, non-overridable| DENY["Allowed=false, HardLimit=true"]
    BUILD -->|sorted rules| EVAL
    HARD -.->|reused by| BUILD
    GLOB -.->|secretAllow, DefaultSecretPatterns, Include| HARD
    GLOB -.->|Include & Exclude fallback| EVAL
    SEC -.->|text scan| CALL
```

## Phase 1: Confinement and Non-Overridable Hard Limits

Phase 1 runs before every soft rule and cannot be bypassed by Git tracking, ignore negations, or `.rwiki/config.yaml` `include` entries (`internal/fsx/policy.go:10-52`, `internal/fsx/policy.go:345-388`):

- **`outside` (`Clean`):** `Open` resolves the root directory and opens it with `os.OpenRoot`, attaching `LoadIgnore` if `policy.ignore == nil` (`internal/fsx/root.go:53-76`). `Clean` rejects NUL bytes, backslashes, leading slashes, absolute or drive-prefixed paths, `..` escapes, and—when `windowsNames` is active—`aliasesOnWindows` forms (alternate data streams `:`, trailing dots or spaces, and 8.3 short names matching `~[0-9]`). Failures report `Reason: "outside"` with `HardLimit: true` in `Root.Explain` (`internal/fsx/root.go:81-127`, `internal/fsx/root.go:142-186`).
- **`symlink` (`os.Root` + `Lstat`):** `os.Root` blocks links escaping the project root, but policy checks run on path names, so `Root.Explain` also `Lstat`s every existing segment and rejects `fs.ModeSymlink|fs.ModeIrregular` with `ReasonSymlink` (`internal/fsx/root.go:142-186`). `OpenRealDir` and `ReadRegularStateInRoot` verify real directories/regular files via `Lstat`, open non-blockingly, re-check `IsRegular` and `os.SameFile`, and read bounded by `maxBytes` (`internal/fsx/root.go:548-592`, `internal/fsx/root.go:650-712`).
- **Non-blocking open wrappers:** On Unix, `openRootNoBlock` and `openFileNoBlock` pass `os.O_RDONLY|syscall.O_NONBLOCK`, and `openRootDirNoBlock` adds `syscall.O_DIRECTORY` so a file swapped for a FIFO or device cannot hang `openat` (`internal/fsx/open_unix.go:1-28`). Under `//go:build !unix`, `internal/fsx/open_other.go:1-17` falls back to `root.Open` for `openRootNoBlock` and `openRootDirNoBlock`, and `os.Open` for `openFileNoBlock`.
- **`internal` and `secret` (`hardLimit`):** `normalizeSecurityPath` lowercases paths, converts `\`, strips `//?/`, `//?/unc/`, `//./`, leading slashes, and drive letters, runs `path.Clean`, removes `:stream` suffixes, and trims trailing dots and spaces per segment (`internal/fsx/policy.go:290-344`). `hardLimit` then rejects segments matching `isInternalSegment` (`.git`, `.hg`, `.svn`, `.jj`, `.rwiki`, `.repowiki`) with `ReasonInternal`, and matches `DefaultSecretPatterns` (`.env*`, private keys, keystores, credential/secret files, agent auth files, Terraform state/vars, `.aws/`, `.ssh/`, `.gnupg/`, kubeconfig, service-account JSON) minus `secretAllow` (`.env.example`, `.env.sample`, `.env.template`, `.env.dist`, `*.example.env`) with `ReasonSecret` (`internal/fsx/policy.go:10-52`, `internal/fsx/policy.go:345-388`, `internal/fsx/ignore.go:1001-1056`). `IsSecretPath` exposes `matchedSecretPattern`.

## Phase 2: 10-Tier Universal Ignore Policy Engine

`IgnoreTier` orders layered sources from lowest to highest precedence (`internal/fsx/ignore.go:22-69`):

| Tier | Constant | `String()` | Source | Git-only? |
|---|---|---|---|---|
| 1 | `TierGenerated` | `generated` | `DefaultGeneratedDirs` | No |
| 2 | `TierGitGlobal` | `git_global` | `core.excludesFile` | Yes |
| 3 | `TierGitLocal` | `git_local` | `<git-common-dir>/info/exclude` | Yes |
| 4 | `TierGitignore` | `gitignore` | `.gitignore` | Yes |
| 5 | `TierOptionalFile` | `ignore_file` | `.rwiki/config.yaml` `ignore_files` | No |
| 6 | `TierDotIgnore` | `dot_ignore` | `.ignore` | No |
| 7 | `TierRgIgnore` | `rgignore` | `.rgignore` | No |
| 8 | `TierRepowikiIgnore` | `repowikiignore` | `.repowikiignore` | No |
| 9 | `TierRwikiIgnore` | `rwikiignore` | `.rwikiignore` | No |
| 10 | `TierConfig` | `configured` | `.rwiki/config.yaml` `exclude` / `include` | No |

### Rule Discovery and Precedence (`buildIgnoreEngine`)

`Policy.LoadIgnore` clones the receiver and calls `buildIgnoreEngine` (`internal/fsx/policy.go:73-108`, `internal/fsx/ignore.go:191-265`):

- **Git state and tracked files:** Sets `inGit` when `GitTop`, `GitCommonDir`, or `TrackedFiles != nil`, populating `tracked` and ancestor `trackedDirs`.
- **Git global and local rules:** Loads Tier 2 from `GitGlobalIgnore` (recording `git_config_path_error` if `GitGlobalConfigError` is set) and Tier 3 from `GitCommonDir` as `".git/info/exclude"` (`internal/fsx/ignore.go:268-321`).
- **Optional `ignore_files`:** Splits cleaned entries into `bareOptional` (no `/`, discovered recursively) and `explicitOptional` (contains `/`, loaded once at project root). `DefaultOptionalIgnoreNames` lists `.cursorignore`, `.cursorindexingignore`, `.aiderignore`, `.geminiignore`, `.codeiumignore`, `.dockerignore`, and `.npmignore` (`internal/fsx/ignore.go:191-265`, `internal/fsx/ignore.go:268-321`).
- **Monorepo ancestors:** Walks from `GitTop` down to (excluding) `ProjectRoot` via a separate `os.OpenRoot(opts.GitTop)`, reading `defaultAutoIgnoreFiles` and `bareOptional` with negative `depth = -(len(segs) - i)`, `matchPrefix` set to the relative project path, and `../`-prefixed display sources (`internal/fsx/ignore.go:322-358`).
- **Project tree walk:** Reads `explicitOptional` and runs `filepath.WalkDir`, skipping symlink dirs, internal or `.aws`/`.ssh`/`.gnupg` dirs, and `DefaultGeneratedDirs` unless `hasIncludeUnder(p.Include, rel)`. Loads `.gitignore`, `.ignore`, `.rgignore`, `.repowikiignore`, `.rwikiignore`, and `bareOptional` (`internal/fsx/ignore.go:360-423`).
- **Config rules and ordering:** Appends `p.Exclude` (`order = i + 1`) and `p.Include` (prefixed with `!`, `negated = true`, `order = 10000 + i + 1`) at `TierConfig`. Sorts ascending with `sort.SliceStable` by `tier`, `depth`, `order`, `source`, and `line` (last match wins), then extracts `nonGitRules` and allocates `dirCache` (`internal/fsx/ignore.go:426-481`).

### Parsing, Tracked Semantics, and Pruning

`parseSingleRule` implements `gitignore(5)` line parsing: strips unescaped trailing spaces/tabs (retaining `\ `), skips blank lines and `#` comments, handles `\!`, `\#`, and `!` negation, detects unescaped trailing `/` for `dirOnly`, marks leading or interior `/` as `anchored`, collapses `//`, and rejects patterns failing `doublestar.ValidatePattern` (`internal/fsx/ignore.go:674-743`). `ignoreRule.matches` enforces `dirOnly`, applies `matchPrefix` or strips `baseDir`, and matches `target` (anchored) or `path.Base(target)` (unanchored) via `doublestar.Match` (`internal/fsx/ignore.go:761-825`).

In `evaluate` and `evalSingle` (`internal/fsx/ignore.go:828-888`, `internal/fsx/ignore.go:890-970`):

- Ancestor directories are checked shallowest-first through `dirCache` (guarded by `dirCacheMu sync.RWMutex`, keyed by `{dir, tracked}`).
- For Git-tracked files (`e.inGit && !isDir && e.tracked[rel]`), `evalSingle` iterates `nonGitRules` rather than `rules`, so `isGitOnlyTier()` (`git_global`, `git_local`, `gitignore`) never excludes tracked files while `DefaultGeneratedDirs` and RepoWiki tiers (`ignore_file` through `configured`) still apply.
- An excluded ancestor stays transparent if `ancReason == ReasonGenerated` and `MatchAny(p.Include, rel)` matches, or if `higherTierInclude` finds a strictly higher-tier negation that is not later re-excluded.
- When `wantNote` is set and a tracked file stays allowed despite a Git-only match, `lastGitIgnoreMatch` attaches an explanatory `Note`.
- `shouldPruneDir` evaluates `dir` with `tracked = false` and stays conservative when a Git-only match has `e.trackedDirs[dir]`, a `ReasonGenerated` match has `hasIncludeUnder(p.Include, dir)`, or `e.hasNegations` and any negation exists at a strictly higher tier (`internal/fsx/ignore.go:1001-1056`).
- `Policy.Excluded` and `Policy.ExplainPath` also fall back to `matchAnyFold` on `p.Exclude` when Phase 2 allows with `matched == nil`, and evaluate `p.Exclude`/`DefaultGeneratedDirs` directly when `p.ignore == nil` (`internal/fsx/policy.go:113-180`). `ExcludedDir` checks `isInternalSegment` and `.aws/`, `.ssh/`, `.gnupg/` before `shouldPruneDir` (`internal/fsx/policy.go:240-290`).

### Rule-File Safety and Bounds

All rule-file reads enforce `maxIgnoreRuleFileBytes` (2 MiB) both before opening and on the opened handle via `readBoundedRegular` (`io.LimitReader(f, maxIgnoreRuleFileBytes+1)`) (`internal/fsx/ignore.go:483-547`):

- **`readConfinedIgnoreFile`** handles repository-controlled files (explicit `ignore_files`, nested discovered files, monorepo ancestor files). It runs `Clean` and `hardLimit(strings.ToLower(c))`, `Lstat`s every parent directory and the leaf inside the confining `*os.Root`, opens via `openRootNoBlock`, and confirms `IsRegular`, `os.SameFile`, and size `<= 2 MiB` (`internal/fsx/ignore.go:483-547`).
- **`readTrustedGitIgnoreFile`** handles Git-designated paths (`readGitGlobalIgnoreFile` and `readGitLocalExcludeFile`). It permits symlinks as Git does, but validates both the raw path and `filepath.EvalSymlinks` target: only canonical `<resolved-git-common-dir>/info/exclude` is exempt from the internal-metadata check (never from `matchedSecretPattern`), while `core.excludesFile` must pass full `hardLimit` on both. It then checks `os.Lstat(resolved)`, `openFileNoBlock(resolved)`, `IsRegular`, `os.SameFile`, and `readBoundedRegular`, returning sanitized refusal codes: `security_hard_limit:<reason>`, `unresolvable_ignore_source`, `unreadable_ignore_source`, `non_regular_file`, `exceeds_size_limit`, or `file_changed_during_open` (`internal/fsx/ignore.go:564-632`).

### Diagnostics

`PathExplanation`, `RuleMatch`, and `RefusedIgnoreSource` capture decision, `HardLimit`, `GitTracked`, `ParentExcluded`, matched rule metadata, `Note`, `ActiveSources`, and sanitized `RefusedSources` (`internal/fsx/ignore.go:72-135`). `ActiveIgnoreSources` and `RefusedIgnoreSources` return defensive copies (`internal/fsx/policy.go:73-108`). `PromptSummary` formats active sources plus at most 12 `p.Exclude` patterns as agent guidance only (`internal/fsx/ignore.go:1001-1056`).

## Glob Compilation (`internal/fsx/glob.go`)

`CompileGlob` caches compiled `*Glob` values in `globCache` (`sync.Map`, keyed by source pattern without eviction); `MustGlob` panics on error, and `MatchAny` skips invalid patterns (`internal/fsx/glob.go:28-73`).

`globToRegexp` trims whitespace, rejects empty strings and `\`, handles trailing `/` (`(?:/.*)?`) and leading `/` or `./`, and prepends `(?:.*/)?` when an unanchored pattern has no `/` (`internal/fsx/glob.go:75-177`). Supported syntax:

- `*` matches `[^/]*`.
- `**` matches `(?:[^/]+/)*` for `**/`, `.*` at start/end of a segment, `(?:/.*)?` for trailing `/**` (so `a/**` also matches `a`), and `[^/]*` mid-segment.
- `?` matches `[^/]`.
- `[abc]` matches a character class (`[!abc]` translates to `[^abc]`; rejects unterminated classes).
- `{a,b}` compiles non-nested alternatives to `(?:a|b)` (rejects nested `{`, unmatched `}`, and unterminated `{`).

## Content Credential Scanning (`internal/secrets/secrets.go`)

`Scan` splits input on `"\n"` and runs 11 compiled rules per line, returning `Finding{Rule, Line, Redacted}` (`internal/secrets/secrets.go:13-109`):

- **Unconditional rules (9):** `private-key`, `aws-access-key`, `github-token`, `gitlab-token`, `slack-token`, `openai-style-key`, `google-api-key`, `stripe-key`, and `jwt`.
- **Entropy-filtered rules (2):** `url-credentials` (group 1) and `assigned-secret` (group 1) apply `looksRandom`, which requires `len(s) >= 12`, at least one ASCII letter (`a-z`/`A-Z`) and one ASCII digit (`0-9`), and Shannon `entropy(s) >= 3.3` to suppress placeholders.
- **Redaction:** `redact` returns `"****"` when `len(s) <= 4`, otherwise the first 4 bytes followed by 8 asterisks (`s[:4] + "********"`).

## Pitfalls

- `IgnoreOptions.CaseInsensitive` is declared on the options struct, but `buildIgnoreEngine` and `ignoreRule.matches` do not read it (`internal/fsx/ignore.go:72-135`, `internal/fsx/ignore.go:761-825`); case-insensitive matching only applies to Phase 1 hard limits and the `matchAnyFold` `p.Exclude` fallback.
- Git-tracked files ignore Tier 2–4 rules; add tracked files to `.rwikiignore`, `.repowikiignore`, or `.rwiki/config.yaml` `exclude` to keep them out of RepoWiki (`internal/fsx/ignore.go:828-888`, `internal/fsx/ignore.go:890-970`).
- `url-credentials` matches passwords starting at 6 characters, but `looksRandom` drops anything shorter than 12 characters (`internal/secrets/secrets.go:13-109`).
- `globToRegexp` rejects backslashes, nested `{a,{b,c}}`, and uses `CompileGlob` caching without a size cap; `parseSingleRule` uses `doublestar` instead of `glob.go`, so rule-file syntax differs slightly from `Policy.Include`/`DefaultSecretPatterns` (`internal/fsx/ignore.go:674-743`, `internal/fsx/glob.go:28-73`, `internal/fsx/glob.go:75-177`).
- `open_other.go` falls back to blocking opens on `!unix` platforms, relying on pre-open `Lstat` and post-open `f.Stat()`/`os.SameFile` checks (`internal/fsx/open_other.go:1-17`, `internal/fsx/root.go:650-712`).
