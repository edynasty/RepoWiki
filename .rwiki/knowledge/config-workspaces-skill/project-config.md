---
schema: 1
id: config-workspaces-skill/project-config
kind: interface
title: Per-Repo Project Config (.rwiki/config.yaml)
summary: The Config schema (version, name, language, exclude/include globs, ignore_files, modules, sync) and the confined load/save lifecycle of .rwiki/config.yaml. Read before touching internal/project, project discovery, or the trust boundary between repo content and user config.
tags:
  - config
  - project
  - trust-boundary
  - glob
  - ignore-files
  - sync
scope:
  - /internal/project/
sources:
  - path: internal/project/config.go
    lines: 33-58
    hash: 5903826a6a769478
    anchor: 75ee366d70711256
  - path: internal/project/config.go
    lines: 20-24
    hash: 5903826a6a769478
    anchor: 63dca90ae48e9a5f
  - path: internal/project/config.go
    lines: 169-171
    hash: 5903826a6a769478
    anchor: 574b2318f1723f94
  - path: internal/project/project.go
    lines: 94-100
    hash: 473a5bb93a2ae273
    anchor: 8551c8f155227eaa
  - path: internal/project/config.go
    lines: 172-174
    hash: 5903826a6a769478
    anchor: 2bee481023e09354
  - path: internal/project/config.go
    lines: 87-90
    hash: 5903826a6a769478
    anchor: 1ec6836ab8d2563f
  - path: internal/project/config.go
    lines: 180-185
    hash: 5903826a6a769478
    anchor: e4cdd45dd5afa53c
  - path: internal/project/config.go
    lines: 54-77
    hash: 5903826a6a769478
    anchor: 5cca5f6ec4507794
  - path: internal/project/config.go
    lines: 79-85
    hash: 5903826a6a769478
    anchor: cc29062a89e42d92
  - path: internal/project/config.go
    lines: 175-179
    hash: 5903826a6a769478
    anchor: bc21fd17b3c267c8
  - path: internal/project/config.go
    lines: 142-187
    hash: 5903826a6a769478
    anchor: 96a710c39ad5efd8
  - path: internal/project/config.go
    lines: 161-168
    hash: 5903826a6a769478
    anchor: acf7ab08431e895b
  - path: internal/project/config.go
    lines: 113-137
    hash: 5903826a6a769478
    anchor: 07c26db1457139f2
  - path: internal/project/config.go
    lines: 191-216
    hash: 5903826a6a769478
    anchor: 2c1e583dcf9b73df
  - path: internal/project/config.go
    lines: 234-307
    hash: 5903826a6a769478
    anchor: ec806b7d90118ac0
  - path: internal/project/config.go
    lines: 239-241
    hash: 5903826a6a769478
    anchor: fde8ffae376ba98c
  - path: internal/project/config.go
    lines: 300-304
    hash: 5903826a6a769478
    anchor: 11f2da451462c145
  - path: internal/project/project.go
    lines: 316-332
    hash: 473a5bb93a2ae273
    anchor: 109fa29d0c6bc879
  - path: internal/project/config.go
    lines: 95-109
    hash: 5903826a6a769478
    anchor: d95e9e256db78da0
  - path: internal/project/config.go
    lines: 26-32
    hash: 5903826a6a769478
    anchor: 35097b01b853610e
  - path: internal/project/config.go
    lines: 42-45
    hash: 5903826a6a769478
    anchor: 34a63416d6b685ab
  - path: internal/project/project_test.go
    lines: 532-551
    hash: 603efa08571f604c
    anchor: 99e1c97eae86a4e1
  - path: internal/project/project.go
    lines: 151-186
    hash: 473a5bb93a2ae273
    anchor: ddaa5e40cd06886c
  - path: internal/project/project.go
    lines: 212-220
    hash: 473a5bb93a2ae273
    anchor: 39fe3917774aa9ed
  - path: internal/project/project.go
    lines: 222-287
    hash: 473a5bb93a2ae273
    anchor: ea49ecfa96cce14c
  - path: internal/project/project.go
    lines: 25-26
    hash: 473a5bb93a2ae273
    anchor: fc27808c010b68c2
  - path: internal/project/project.go
    lines: 289-295
    hash: 473a5bb93a2ae273
    anchor: cc8b3fb851a32374
  - path: internal/project/project_test.go
    lines: 553-594
    hash: 603efa08571f604c
    anchor: cf44a76d1c564a03
  - path: internal/project/config.go
    lines: 142-159
    hash: 5903826a6a769478
    anchor: 2a699970984a4c69
  - path: internal/project/config.go
    lines: 204-215
    hash: 5903826a6a769478
    anchor: c4c6cc619b5570dc
related:
  - architecture
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T050821Z-ab472a
  commit: 0de7839b6b4d882402f51b0d8d205e513d95de43
  at: "2026-12-23T05:09:34Z"
scope_state:
  files: 4
  hash: 9b242e0e78257108
---

## Schema

`Config` (`internal/project/config.go:33-58`) is a flat YAML document, format
`ConfigVersion = 1` with a 1 MiB bound `maxConfigBytes = 1 << 20`
(`internal/project/config.go:20-24`):

- `version` — must not exceed the build's `ConfigVersion`; newer files error
  with "upgrade rwiki" (`internal/project/config.go:169-171`).
- `name` — display override; `Project.Name()` falls back to the root's base
  dir name when empty (`internal/project/project.go:94-100`).
- `language` — BCP 47 tag for generated knowledge, defaulting to `"en"`
  (`internal/project/config.go:172-174`, `internal/project/config.go:87-90`).
- `exclude` — path globs RepoWiki must never read or cite.
- `include` — re-admits paths under default generated directories or ignore
  files.
- `ignore_files` — extra ecosystem/custom ignore files (`.cursorignore`,
  `.dockerignore`, …) or a confined project-relative path; each entry passes
  `fsx.Clean` and `.` is rejected (`internal/project/config.go:180-185`).
- `modules` — explicit path globs that override automatic module discovery.
- `sync` — optional `*SyncConfig` holding team-shared Git Wiki storage
  topology: `mode` (`"local"`, `"in-repo"`, or `"git-branch"`), `target_type`
  (`"same-repo-branch"` or `"external-repo"` for `git-branch` mode), `remote`
  (for `same-repo-branch`; comment default `"origin"`), `remote_url` (for
  `external-repo` mode), `branch` (comment default `"rwiki-docs"`),
  `source_branch` (comment default `"main"`), and `hook_branches` (recommended
  branch patterns for auto-updates) (`internal/project/config.go:54-77`).
  `(*Config).SyncEnabled()` returns `true` only when `c != nil`,
  `c.Sync != nil`, and `c.Sync.Mode` is `"in-repo"` or `"git-branch"`
  (`internal/project/config.go:79-85`).

All `exclude`/`include`/`modules` globs are compiled with `fsx.CompileGlob`
during load and a bad glob fails the whole load
(`internal/project/config.go:175-179`).

## Load: a confined, untrusted read

`LoadConfig` (`internal/project/config.go:142-187`) opens the parent
directory through `fsx.OpenRealDir`, so a **symlinked `.rwiki` directory or
symlinked `config.yaml` is refused before any read** — missing directory or
file silently yields `DefaultConfig()` instead of an error. The decoder runs
with `KnownFields(true)` and accepts exactly one YAML document
(`internal/project/config.go:161-168`); parse failures are passed through
`sanitizeConfigYAMLError`, which keeps line numbers and unknown field names
but discards raw scalar values from untrusted input
(`internal/project/config.go:113-137`).

## Save & init: atomic writes

`SaveConfig` (`internal/project/config.go:191-216`) re-serializes with a
fixed comment header, re-validates the parent via `fsx.OpenRealDir`, and
writes through `atomicfs.WriteFileInRoot` (0o644), refusing linked parents or
targets. `Project.Init` (`internal/project/config.go:234-307`) creates
`.rwiki/{config.yaml,knowledge/,.gitignore}` idempotently only through
confined `os.OpenRoot`/`fsx.EnsureRealDir` handles so a symlinked `.rwiki`
or child cannot redirect writes; `InitOptions.Private` additionally appends
`/<rel>/.rwiki/` to git's `info/exclude` (needs a git repo,
`internal/project/config.go:239-241`, `internal/project/config.go:300-304`).
`checkDirs` (`internal/project/project.go:316-332`) refuses a symlinked or
non-directory `.rwiki`/`knowledge` before anything is created below it.
`hasProjectConfig` (`internal/project/config.go:95-109`) applies the same
rule during discovery.

## Trust boundary

The doc comment on `Config` states the contract
(`internal/project/config.go:26-32`): project config is repository content
and therefore **untrusted**. It can narrow what RepoWiki reads (via
`exclude`, `ignore_files`) but can never pick a model endpoint, an agent
command, an update mode that spends model quota, or re-admit secret files —
those live in user configuration and local git config only. Similarly, `sync`
holds only shared storage topology; per-machine authorization (role,
auto-push, auto-update) stays strictly in local state/git config, never in
`.rwiki/config.yaml` (`internal/project/config.go:54-77`). `include`
"can never override security hard limits (secrets, internal dirs, symlinks,
path traversal)" (`internal/project/config.go:42-45`). This is pinned by
`TestProjectConfigRejectsUntrustedExecutorAndPaidFields`
(`internal/project/project_test.go:532-551`): YAML with `executor`,
`default_executor`, `executors`, `model.base_url`, `command`, or
`autoupdate` keys is rejected by `KnownFields(true)`; a
`../outside.ignore` entry in `ignore_files` is rejected by the
`fsx.Clean` check.

## How the config feeds the read policy

`Project.Policy()` (`internal/project/project.go:151-186`) merges
`Config.Exclude/Include/IgnoreFiles` into an `fsx.Policy`, layers Git
global/local excludes, `.gitignore`/`.ignore`/`.rgignore`/
`.rwikiignore` etc. through the Universal Ignore Policy Engine, and resolves
tracked-file semantics; `OpenRoot` (`internal/project/project.go:212-220`)
returns the resulting confined, policy-checked view. `Discover`
(`internal/project/project.go:222-287`) walks upward from a directory, and
the **nearest** ancestor with a real `.rwiki/config.yaml` inside the git
work tree wins (monorepos can hold several projects); a config above the
git top is ignored. Uninitialised projects use `DefaultConfig()` and fail
`Project.Require()` with `ErrNotInitialized`
(`internal/project/project.go:25-26`, `internal/project/project.go:289-295`).
`TestWorktreeAndOptionalIgnoreFiles`
(`internal/project/project_test.go:553-594`) shows `ignore_files:
[.cursorignore]` saved via `SaveConfig` excluding a matching file with tier
`ignore_file`, while git `info/exclude` rules apply in linked worktrees.

```mermaid
flowchart LR
  D["Discover (project.go:222-287)"] -->|nearest .rwiki/config.yaml| L["LoadConfig (config.go:142-187)"]
  L -->|parent via OpenRealDir, 1 MiB, KnownFields| C["Config"]
  C --> P["Policy() (project.go:151-186)"]
  P --> R["fsx.Open → OpenRoot (project.go:212-220)"]
  S["SaveConfig / Init (config.go:191-307)"] -->|OpenRealDir / EnsureRealDir| A["atomicfs.WriteFileInRoot"]
```

## Pitfalls

- Symlinked `.rwiki` or `config.yaml` is refused with an error on both load
  and write, never followed; only a missing directory or file yields
  `DefaultConfig()` (`internal/project/config.go:142-159`,
  `internal/project/config.go:204-215`, `internal/project/project.go:316-332`).
- A `config version N is newer` error means the committed file was written
  by a newer build; the fix is upgrading `rwiki`, not editing the file.
- `ignore_files` entries must stay project-relative; absolute or
  `..`-escaping paths are rejected at load
  (`internal/project/config.go:180-185`).
- `LoadConfig` does not populate `SyncConfig`'s comment defaults (`"origin"`,
  `"rwiki-docs"`, `"main"`) or validate `sync` field values beyond YAML
  decoding and `KnownFields(true)` (`internal/project/config.go:54-77`,
  `internal/project/config.go:142-187`).
