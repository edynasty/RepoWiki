---
schema: 1
id: config-workspaces-skill/project-config
kind: interface
title: Per-Repo Project Config (.rwiki/config.yaml)
summary: The Config schema (version, name, language, exclude/include globs, ignore_files, modules) and the confined load/save lifecycle of .rwiki/config.yaml. Read before touching internal/project, project discovery, or the trust boundary between repo content and user config.
tags:
  - config
  - project
  - trust-boundary
  - glob
  - ignore-files
scope:
  - /internal/project/
sources:
  - path: internal/project/config.go
    lines: 33-54
    hash: 80d5f14324632546
    anchor: b3316f68fa1324c5
  - path: internal/project/config.go
    lines: 20-24
    hash: 80d5f14324632546
    anchor: 63dca90ae48e9a5f
  - path: internal/project/config.go
    lines: 138-140
    hash: 80d5f14324632546
    anchor: 574b2318f1723f94
  - path: internal/project/project.go
    lines: 51-57
    hash: 3951a0e2346feef1
    anchor: 8551c8f155227eaa
  - path: internal/project/config.go
    lines: 141-143
    hash: 80d5f14324632546
    anchor: 2bee481023e09354
  - path: internal/project/config.go
    lines: 149-154
    hash: 80d5f14324632546
    anchor: e4cdd45dd5afa53c
  - path: internal/project/config.go
    lines: 144-148
    hash: 80d5f14324632546
    anchor: bc21fd17b3c267c8
  - path: internal/project/config.go
    lines: 111-156
    hash: 80d5f14324632546
    anchor: 96a710c39ad5efd8
  - path: internal/project/config.go
    lines: 130-137
    hash: 80d5f14324632546
    anchor: acf7ab08431e895b
  - path: internal/project/config.go
    lines: 82-106
    hash: 80d5f14324632546
    anchor: 07c26db1457139f2
  - path: internal/project/config.go
    lines: 160-185
    hash: 80d5f14324632546
    anchor: 2c1e583dcf9b73df
  - path: internal/project/config.go
    lines: 203-276
    hash: 80d5f14324632546
    anchor: ec806b7d90118ac0
  - path: internal/project/config.go
    lines: 208-210
    hash: 80d5f14324632546
    anchor: fde8ffae376ba98c
  - path: internal/project/project.go
    lines: 246-262
    hash: 3951a0e2346feef1
    anchor: 109fa29d0c6bc879
  - path: internal/project/config.go
    lines: 64-78
    hash: 80d5f14324632546
    anchor: d95e9e256db78da0
  - path: internal/project/config.go
    lines: 26-32
    hash: 80d5f14324632546
    anchor: 35097b01b853610e
  - path: internal/project/config.go
    lines: 42-45
    hash: 80d5f14324632546
    anchor: 34a63416d6b685ab
  - path: internal/project/project_test.go
    lines: 532-551
    hash: 603efa08571f604c
    anchor: 99e1c97eae86a4e1
  - path: internal/project/project.go
    lines: 80-115
    hash: 3951a0e2346feef1
    anchor: a2415d44d6a4bb82
  - path: internal/project/project.go
    lines: 141-148
    hash: 3951a0e2346feef1
    anchor: 31f77b3d950a0b2b
  - path: internal/project/project.go
    lines: 150-215
    hash: 3951a0e2346feef1
    anchor: 6fb76a5f86d6223a
  - path: internal/project/project.go
    lines: 25-26
    hash: 3951a0e2346feef1
    anchor: fc27808c010b68c2
  - path: internal/project/project_test.go
    lines: 553-594
    hash: 603efa08571f604c
    anchor: cf44a76d1c564a03
  - path: internal/project/config.go
    lines: 111-119
    hash: 80d5f14324632546
    anchor: 72a05e1d32db27fb
related:
  - architecture
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T105555Z-2af228
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T11:07:48Z"
scope_state:
  files: 4
  hash: 9b242e0e78257108
---

## Schema

`Config` (`internal/project/config.go:33-54`) is a flat YAML document, format
`ConfigVersion = 1` with a 1 MiB bound `maxConfigBytes = 1 << 20`
(`internal/project/config.go:20-24`):

- `version` — must not exceed the build's `ConfigVersion`; newer files error
  with "upgrade rwiki" (`internal/project/config.go:138-140`).
- `name` — display override; `Project.Name()` falls back to the root's base
  dir name when empty (`internal/project/project.go:51-57`).
- `language` — BCP 47 tag for generated knowledge, defaulting to `"en"`
  (`internal/project/config.go:141-143`, `56-59`).
- `exclude` — path globs RepoWiki must never read or cite.
- `include` — re-admits paths under default generated directories or ignore
  files.
- `ignore_files` — extra ecosystem/custom ignore files (`.cursorignore`,
  `.dockerignore`, …) or a confined project-relative path; each entry passes
  `fsx.Clean` and `.` is rejected (`internal/project/config.go:149-154`).
- `modules` — explicit path globs that override automatic module discovery.

All `exclude`/`include`/`modules` globs are compiled with `fsx.CompileGlob`
during load and a bad glob fails the whole load
(`internal/project/config.go:144-148`).

## Load: a confined, untrusted read

`LoadConfig` (`internal/project/config.go:111-156`) opens the parent
directory through `fsx.OpenRealDir`, so a **symlinked `.rwiki` directory or
symlinked `config.yaml` is refused before any read** — missing directory or
file silently yields `DefaultConfig()` instead of an error. The decoder runs
with `KnownFields(true)` and accepts exactly one YAML document
(`internal/project/config.go:130-137`); parse failures are passed through
`sanitizeConfigYAMLError`, which keeps line numbers and unknown field names
but discards raw scalar values from untrusted input
(`internal/project/config.go:82-106`).

## Save & init: atomic writes

`SaveConfig` (`internal/project/config.go:160-185`) re-serializes with a
fixed comment header, re-validates the parent via `fsx.OpenRealDir`, and
writes through `atomicfs.WriteFileInRoot` (0o644), refusing linked parents or
targets. `Project.Init` (`internal/project/config.go:203-276`) creates
`.rwiki/{config.yaml,knowledge/,.gitignore}` idempotently only through
confined `os.OpenRoot`/`fsx.EnsureRealDir` handles so a symlinked `.rwiki`
or child cannot redirect writes; `InitOptions.Private` additionally appends
`/<rel>/.rwiki/` to git's `info/exclude` (needs a git repo,
`internal/project/config.go:208-210`, `269-273`). `checkDirs`
(`internal/project/project.go:246-262`) refuses a symlinked or non-directory
`.rwiki`/`knowledge` before anything is created below it. `hasProjectConfig`
(`internal/project/config.go:64-78`) applies the same rule during discovery.

## Trust boundary

The doc comment on `Config` states the contract
(`internal/project/config.go:26-32`): project config is repository content
and therefore **untrusted**. It can narrow what RepoWiki reads (via
`exclude`, `ignore_files`) but can never pick a model endpoint, an agent
command, an update mode that spends model quota, or re-admit secret files —
those live in user configuration and local git config only. `include`
"can never override security hard limits (secrets, internal dirs, symlinks,
path traversal)" (`internal/project/config.go:42-45`). This is pinned by
`TestProjectConfigRejectsUntrustedExecutorAndPaidFields`
(`internal/project/project_test.go:532-551`): YAML with `executor`,
`default_executor`, `executors`, `model.base_url`, `command`, or
`autoupdate` keys is rejected by `KnownFields(true)`; a
`../outside.ignore` entry in `ignore_files` is rejected by the
`fsx.Clean` check.

## How the config feeds the read policy

`Project.Policy()` (`internal/project/project.go:80-115`) merges
`Config.Exclude/Include/IgnoreFiles` into an `fsx.Policy`, layers Git
global/local excludes, `.gitignore`/`.ignore`/`.rgignore`/
`.rwikiignore` etc. through the Universal Ignore Policy Engine, and resolves
tracked-file semantics; `OpenRoot` (`internal/project/project.go:141-148`)
returns the resulting confined, policy-checked view. `Discover`
(`internal/project/project.go:150-215`) walks upward from a directory, and
the **nearest** ancestor with a real `.rwiki/config.yaml` inside the git
work tree wins (monorepos can hold several projects); a config above the
git top is ignored. Uninitialised projects use `DefaultConfig()` and fail
`Project.Require()` with `ErrNotInitialized`
(`internal/project/project.go:25-26`, `217-223`).
`TestWorktreeAndOptionalIgnoreFiles`
(`internal/project/project_test.go:553-594`) shows `ignore_files:
[.cursorignore]` saved via `SaveConfig` excluding a matching file with tier
`ignore_file`, while git `info/exclude` rules apply in linked worktrees.

```mermaid
flowchart LR
  D["Discover (project.go:150-215)"] -->|nearest .rwiki/config.yaml| L["LoadConfig (config.go:111-156)"]
  L -->|parent via OpenRealDir, 1 MiB, KnownFields| C["Config"]
  C --> P["Policy() (project.go:80-115)"]
  P --> R["fsx.Open → OpenRoot (project.go:146-148)"]
  S["SaveConfig / Init (config.go:160-276)"] -->|fsx.OpenRealDir parent| A["atomicfs.WriteFileInRoot"]
```

## Pitfalls

- Symlinked `.rwiki` or `config.yaml` is an error on write and treated as
  absent on load, never followed (`internal/project/config.go:111-119`,
  `internal/project/project.go:246-262`).
- A `config version N is newer` error means the committed file was written
  by a newer build; the fix is upgrading `rwiki`, not editing the file.
- `ignore_files` entries must stay project-relative; absolute or
  `..`-escaping paths are rejected at load
  (`internal/project/config.go:149-154`).
