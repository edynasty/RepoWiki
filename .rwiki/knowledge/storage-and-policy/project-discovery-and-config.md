---
schema: 1
id: storage-and-policy/project-discovery-and-config
kind: module
title: Project Discovery and Configuration
summary: Locates project roots, per-user state and preview directories, and .rwiki/config.yaml; validates untrusted YAML strictly, initializes .rwiki/ through os.Root handles, and builds fsx.IgnoreOptions for confined policy-checked reads. Read it before changing discovery, state keying, config schema, or ignore wiring.
tags:
  - project
  - discovery
  - config
  - yaml
  - state-dir
  - worktree
  - ignore-policy
  - os-root
scope:
  - /internal/project/
sources:
  - path: internal/project/project.go
    lines: 22-52
    hash: 473a5bb93a2ae273
    anchor: d22dd9e4c5247100
  - path: internal/project/project.go
    lines: 54-100
    hash: 473a5bb93a2ae273
    anchor: 896197b261cabab4
  - path: internal/project/project.go
    lines: 137-148
    hash: 473a5bb93a2ae273
    anchor: 42a6ce2d9561f0f7
  - path: internal/project/project.go
    lines: 286-292
    hash: 473a5bb93a2ae273
    anchor: 12bc71f166900c6b
  - path: internal/project/project.go
    lines: 220-238
    hash: 473a5bb93a2ae273
    anchor: 5d531c3eea717c33
  - path: internal/project/project.go
    lines: 239-249
    hash: 473a5bb93a2ae273
    anchor: fa142486e68a95b7
  - path: internal/project/project.go
    lines: 250-267
    hash: 473a5bb93a2ae273
    anchor: fc6db1659349d497
  - path: internal/project/config.go
    lines: 92-109
    hash: 5903826a6a769478
    anchor: 12ff723d60d6a622
  - path: internal/project/project.go
    lines: 268-277
    hash: 473a5bb93a2ae273
    anchor: f3a5ed56a89e925d
  - path: internal/project/project.go
    lines: 333-336
    hash: 473a5bb93a2ae273
    anchor: 92a4ef1a26e221a1
  - path: internal/project/project.go
    lines: 278-284
    hash: 473a5bb93a2ae273
    anchor: 7d158848c53c763a
  - path: internal/project/project.go
    lines: 294-313
    hash: 473a5bb93a2ae273
    anchor: bd2abe7aabc1a52f
  - path: internal/project/project.go
    lines: 102-111
    hash: 473a5bb93a2ae273
    anchor: 38d1cb1f0caa472c
  - path: internal/project/project.go
    lines: 338-352
    hash: 473a5bb93a2ae273
    anchor: 412e0bb7f9a78adf
  - path: internal/project/project.go
    lines: 113-135
    hash: 473a5bb93a2ae273
    anchor: 5887a25016ef9746
  - path: internal/project/project.go
    lines: 40-52
    hash: 473a5bb93a2ae273
    anchor: b63167ddc8e4647c
  - path: internal/project/project.go
    lines: 57-86
    hash: 473a5bb93a2ae273
    anchor: 79524bb9d4bfe17f
  - path: internal/project/project.go
    lines: 105-108
    hash: 473a5bb93a2ae273
    anchor: e8776d6ff03636c4
  - path: internal/project/config.go
    lines: 20-58
    hash: 5903826a6a769478
    anchor: 11e9df988f98969a
  - path: internal/project/config.go
    lines: 60-85
    hash: 5903826a6a769478
    anchor: 751fab29a68c79fd
  - path: internal/project/config.go
    lines: 87-90
    hash: 5903826a6a769478
    anchor: 1ec6836ab8d2563f
  - path: internal/project/config.go
    lines: 139-187
    hash: 5903826a6a769478
    anchor: 115f5de4b38e13b7
  - path: internal/project/config.go
    lines: 111-137
    hash: 5903826a6a769478
    anchor: 89fbead30343ab8b
  - path: internal/project/config.go
    lines: 189-216
    hash: 5903826a6a769478
    anchor: 6d6ce2156b4c2c15
  - path: internal/project/config.go
    lines: 218-307
    hash: 5903826a6a769478
    anchor: f553f109dc127c32
  - path: internal/project/project.go
    lines: 315-331
    hash: 473a5bb93a2ae273
    anchor: a9e871507e41ed20
  - path: internal/project/config.go
    lines: 326-332
    hash: 5903826a6a769478
    anchor: a970d480c16fb231
  - path: internal/project/config.go
    lines: 300-324
    hash: 5903826a6a769478
    anchor: 615eff789b97034e
  - path: internal/project/project.go
    lines: 150-185
    hash: 473a5bb93a2ae273
    anchor: a2415d44d6a4bb82
  - path: internal/fsx/ignore.go
    lines: 109-135
    hash: 56c9e6e39ad1ba08
    anchor: 75f3d4e455b9e59d
  - path: internal/project/project.go
    lines: 187-209
    hash: 473a5bb93a2ae273
    anchor: b21f7188ff2b1f3c
  - path: internal/fsx/ignore.go
    lines: 206-278
    hash: 56c9e6e39ad1ba08
    anchor: 0866fbdc7a46448a
  - path: internal/fsx/ignore.go
    lines: 564-632
    hash: 56c9e6e39ad1ba08
    anchor: 837eb9a0d36ca890
  - path: internal/fsx/ignore.go
    lines: 828-938
    hash: 56c9e6e39ad1ba08
    anchor: 446f484b8ed8a0a4
  - path: internal/fsx/ignore.go
    lines: 1001-1028
    hash: 56c9e6e39ad1ba08
    anchor: e105611b414668a1
  - path: internal/project/project.go
    lines: 211-218
    hash: 473a5bb93a2ae273
    anchor: 31f77b3d950a0b2b
  - path: internal/project/project.go
    lines: 154-163
    hash: 473a5bb93a2ae273
    anchor: d9a3c02275815b23
  - path: internal/project/config.go
    lines: 95-109
    hash: 5903826a6a769478
    anchor: d95e9e256db78da0
  - path: internal/project/config.go
    lines: 169-171
    hash: 5903826a6a769478
    anchor: 574b2318f1723f94
  - path: internal/project/project.go
    lines: 55-65
    hash: 473a5bb93a2ae273
    anchor: 64a25683f6a9862e
  - path: internal/project/project.go
    lines: 216-218
    hash: 473a5bb93a2ae273
    anchor: c4d7629d8f0ff053
related:
  - storage-and-policy
  - storage-and-policy/ignore-policy-and-secrets
  - storage-and-policy/atomic-io-and-file-locking
  - git-sync-and-hooks/git-plumbing-and-worktrees
  - generation-and-runtime/executor-config-and-budgets
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T055322Z-7d8408
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:14:08Z"
scope_state:
  files: 4
  hash: 9b242e0e78257108
---

## Responsibility and Boundaries

Package `project` (`internal/project/`) resolves a repository's project root, its per-user derived state layout, its untrusted `.rwiki/config.yaml`, and the `fsx.Policy` used to read project files. Derived artifacts (index, caches, run records, previews) stay under the per-user RepoWiki home rather than in the repository working tree. All reads and writes inside `.rwiki/` delegate confinement and atomic replacement to `internal/fsx` and `internal/atomicfs`, while Git work-tree and global-excludes lookups go through `internal/gitx`.

```mermaid
flowchart TD
    D["Discover(ctx, dir)"] --> H["Home()"]
    D --> GF["gitx.Find(ctx, abs)"]
    D --> HPC["hasProjectConfig(d)"]
    D --> LC["LoadConfig(p.ConfigPath())"]
    LC --> FSR["fsx.OpenRealDir / ReadRegularInRoot"]
    LC --> SAN["sanitizeConfigYAMLError"]
    P["Project.Init / SaveConfig"] --> AT["atomicfs.WriteFileInRoot"]
    POL["Project.Policy()"] --> RGG["resolveGitGlobalIgnore"]
    POL --> LI["fsx.Policy.LoadIgnore(IgnoreOptions)"]
    OR["Project.OpenRoot()"] --> POL
    OR --> FO["fsx.Open(p.Root, policy, nil)"]
    LI --> BIE["fsx.buildIgnoreEngine"]
```

## Project Discovery, Home, and State Layouts

`Project` holds `Root`, `Git` (`*gitx.Repo`, nil outside Git), `Config`, `Initialized`, and `Home`, alongside constants `DirName = ".rwiki"` and sentinel `ErrNotInitialized` (`internal/project/project.go:22-52`). Helper methods `Dir`, `KnowledgeDir`, `ConfigPath`, `Name`, and `RelRoot` derive project-relative paths and display metadata; `Require` returns `ErrNotInitialized` when `Initialized` is false (`internal/project/project.go:54-100`, `internal/project/project.go:137-148`, `internal/project/project.go:286-292`).

`Discover(ctx, dir)` resolves `dir` with `filepath.Abs` and (best-effort) `filepath.EvalSymlinks`, calls `os.Stat`, and steps up to `filepath.Dir(abs)` when given a file path (`internal/project/project.go:220-238`). After resolving `Home()`, it calls `gitx.Find(ctx, abs)` and best-effort evaluates symlinks on `repo.Top` (`internal/project/project.go:239-249`). It then walks upward from `abs`, calling `hasProjectConfig(d)` at each ancestor, stopping at `p.Git.Top` when inside Git or at the filesystem root outside Git (`internal/project/project.go:250-267`). `hasProjectConfig` opens `<d>/.rwiki` via `fsx.OpenRealDir` (refusing symlinked or non-directory `.rwiki`) and checks `root.Lstat("config.yaml")` for `!info.IsDir()` (`internal/project/config.go:92-109`). The nearest matching ancestor wins so monorepos can host multiple independent projects. If no ancestor matches, `Root` defaults to `p.Git.Top` inside Git or `abs` outside Git (uninitialized); if `within(p.Git.Top, p.Root)` is false, `p.Git` is cleared (`internal/project/project.go:268-277`, `internal/project/project.go:333-336`). Finally, `Discover` calls `LoadConfig(p.ConfigPath())` (`internal/project/project.go:278-284`).

`Home()` chooses the first usable state root in order (`internal/project/project.go:294-313`):
1. `$RWIKI_HOME`, converted with `filepath.Abs`.
2. `%LocalAppData%\rwiki` on Windows (`runtime.GOOS == "windows"`).
3. `$XDG_STATE_HOME/rwiki`, only when `XDG_STATE_HOME` is non-empty and absolute.
4. `~/.local/state/rwiki` via `os.UserHomeDir()`.

`StateDir()` keys derived state by `filepath.Join(p.Home, "worktrees", sanitize(filepath.Base(p.Root))+"-"+hex.EncodeToString(sum[:6]))`, using the first 6 bytes of SHA-256 over `p.Root` so a moved checkout gets fresh state (`internal/project/project.go:102-111`, `internal/project/project.go:338-352`). `PreviewDir(stateDir, branch)` isolates branch previews outside the working tree under `<stateDir>/previews/<slug>-<hex[:8]>`, replacing `/` with `-`, sanitizing characters, capping `slug` at 32 bytes, and appending the first 4 bytes of SHA-256 over the trimmed branch name; `PreviewKnowledgeDir` appends `knowledge` (`internal/project/project.go:113-135`).

Four override fields support temporary detached worktrees (`internal/project/project.go:40-52`, `internal/project/project.go:57-86`, `internal/project/project.go:105-108`):
- `StateDirOverride`: returned by `StateDir()` to pin derived state to the canonical checkout.
- `StoreDirOverride`: returned by `StoreDir()` so knowledge reads and publishes target the canonical `.rwiki` directory instead of `Dir()`.
- `CacheKeyRoot`: returned by `PromptCacheRoot()` to keep prompt cache keys stable across temporary worktree paths.
- `BranchOverride`: returned by `EffectiveBranch(ctx)` when detached `HEAD` yields an empty `gitx.Repo.Branch(ctx)`.

## Configuration Schema, Validation, and Persistence

`Config` models `.rwiki/config.yaml` at `ConfigVersion = 1` with `maxConfigBytes = 1 << 20` (1 MiB) (`internal/project/config.go:20-58`). Because the file is committed repository content, it is treated as untrusted: it may set `Version`, `Name`, `Language`, `Exclude`, `Include`, `IgnoreFiles`, `Modules`, and `Sync`, but cannot select model endpoints, agent commands, quota-spending update modes, or re-admit secret files. `SyncConfig` stores shared Git sync topology (`Mode`, `TargetType`, `Remote`, `RemoteURL`, `Branch`, `SourceBranch`, `HookBranches`); `SyncEnabled()` returns true only when `Mode` is `"in-repo"` or `"git-branch"` (`internal/project/config.go:60-85`). `DefaultConfig()` returns `Version: 1` and `Language: "en"` (`internal/project/config.go:87-90`).

`LoadConfig(path)` enforces confined reads and strict decoding (`internal/project/config.go:139-187`):
- Opens `filepath.Dir(path)` with `fsx.OpenRealDir` (missing dir returns `DefaultConfig()`) and reads `filepath.Base(path)` with `fsx.ReadRegularInRoot(root, base, maxConfigBytes)` (missing file returns `DefaultConfig()`).
- Decodes into `DefaultConfig()` using `yaml.NewDecoder` with `KnownFields(true)`, ignoring `io.EOF` for empty files.
- Runs a second `dec.Decode(new(any))` and rejects any result other than `io.EOF` so multi-document YAML fails.
- Passes decode errors through `sanitizeConfigYAMLError`, which retains `yaml.TypeError` line numbers and alphanumeric/`_`/`-` unknown field names while dropping raw scalar values (`internal/project/config.go:111-137`).
- Rejects `cfg.Version > ConfigVersion` and defaults empty `cfg.Language` to `"en"`.
- Compiles every entry in `Exclude`, `Include`, and `Modules` with `fsx.CompileGlob`, and validates every `IgnoreFiles` entry with `fsx.Clean` (rejecting errors and `"."`).

`SaveConfig(path, cfg)` prepends the config comment header, encodes 2-space indented YAML, opens the parent directory with `fsx.OpenRealDir` (requiring it to exist), and writes atomically with `atomicfs.WriteFileInRoot` at mode `0o644` (`internal/project/config.go:189-216`).

`Project.Init(opts)` idempotently creates `.rwiki/knowledge/.gitkeep`, `.rwiki/config.yaml`, and `.rwiki/.gitignore` (`gitignoreBody`: `.txn/` and `.tmp-*`) (`internal/project/config.go:218-307`). It rejects `opts.Private` outside Git, calls `checkDirs()` (`os.Lstat` rejecting non-directory or symlinked `.rwiki` and `knowledge`; `internal/project/project.go:315-331`), opens `p.Root` via `os.OpenRoot`, creates `.rwiki` and `knowledge` via `fsx.EnsureRealDir` (`0o755`), and writes only missing files via `atomicfs.WriteFileInRoot` (`0o644`), recording created relative paths in `InitResult.Created` via `rel` (`internal/project/config.go:326-332`). When `opts.Private` is true, `addExclude` appends `"/"+strings.TrimPrefix(p.RelRoot()+"/"+DirName+"/", "/")` (deduplicated by trimmed line) to `<Git.CommonDir>/info/exclude` via `os.ReadFile` and `atomicfs.WriteFile` (`internal/project/config.go:300-324`).

## Ignore Policy Construction and Confined Root Access

`Project.Policy()` constructs an `*fsx.Policy` seeded with `Config.Exclude`, `Config.Include`, and `Config.IgnoreFiles`, then populates `fsx.IgnoreOptions` (`internal/project/project.go:150-185`, `internal/fsx/ignore.go:109-135`):
- When `p.Git != nil`, sets `GitTop`, `GitCommonDir`, `GitGlobalIgnore`/`GitGlobalConfigError` from `resolveGitGlobalIgnore(ctx, p.Git)`, and `TrackedFiles` from `p.Git.TrackedFiles(ctx, p.Root)` (if error is nil).
- When `p.Git == nil` and `gitx.Available()`, probes `(&gitx.Repo{Top: p.Root}).GlobalExcludesFile(context.Background())` so invalid Git config paths set `GitGlobalConfigError = true` rather than falling back to a default file; otherwise calls `resolveGitGlobalIgnore(ctx, nil)`.

`resolveGitGlobalIgnore` queries `g.GlobalExcludesFile(ctx)` when `g != nil`, returning `("", true)` on error (never falling back) or `(p, false)` when explicitly configured (`internal/project/project.go:187-209`). Otherwise it returns `("", false)` when `GIT_CONFIG_GLOBAL` equals `os.DevNull`, else `<XDG_CONFIG_HOME>/git/ignore` when `XDG_CONFIG_HOME` is absolute, else `~/.config/git/ignore`.

Inside `internal/fsx/ignore.go`, `buildIgnoreEngine` turns `GitGlobalConfigError: true` into `RefusedIgnoreSource{Tier: "git_global", Reason: "git_config_path_error"}`, loads `GitGlobalIgnore` and `<GitCommonDir>/info/exclude` via `readTrustedGitIgnoreFile` (recording sanitized refusal reasons without exposing content), and loads project/monorepo-ancestor rule files under `os.Root` (`internal/fsx/ignore.go:206-278`, `internal/fsx/ignore.go:564-632`). `evaluate`, `evalSingle`, and `shouldPruneDir` keep RepoWiki ignore tiers active on `TrackedFiles` while exempting them from Git-only tiers (`internal/fsx/ignore.go:828-938`, `internal/fsx/ignore.go:1001-1028`). `Project.OpenRoot()` passes `p.Policy()` directly to `fsx.Open(p.Root, p.Policy(), nil)`, enforcing uniform ignore semantics across discovery, reads, citations, and verification rather than delegating listing to `git ls-files --exclude-standard` (`internal/project/project.go:211-218`).

## Pitfalls

- `Project.Policy()` dereferences `p.Config` directly (`internal/project/project.go:154-163`); callers constructing a `Project` without `Discover` must populate `Config` (for example with `DefaultConfig()`).
- `hasProjectConfig` only verifies `.rwiki` is a real directory and checks `!info.IsDir()` on `config.yaml` (`internal/project/config.go:95-109`), so a symlinked `config.yaml` is detected and rejected in `LoadConfig` via `fsx.ReadRegularInRoot`, not skipped during ancestor traversal.
- `LoadConfig` silently ignores `cfg.Version < ConfigVersion` (including omitted `version: 0`) and only rejects `cfg.Version > ConfigVersion` (`internal/project/config.go:169-171`).
- `Project.OpenRoot()` returns a view anchored at `p.Root`, while `StoreDir()` honors `StoreDirOverride`; callers working with detached worktrees must not confuse `Dir()` with `StoreDir()` (`internal/project/project.go:55-65`, `internal/project/project.go:216-218`).
- `addExclude` uses `os.ReadFile` and `atomicfs.WriteFile` directly on `<Git.CommonDir>/info/exclude` rather than a project `os.Root` handle because `CommonDir` can reside outside `p.Root` in linked worktrees (`internal/project/config.go:300-324`).
