---
schema: 1
id: config-workspaces-skill
kind: module
title: Configuration, Workspaces & the Agent Skill
summary: 'The three configuration layers RepoWiki builds on: untrusted per-repo .rwiki/config.yaml (internal/project), user-level executor/cache/pricing config (internal/userconfig), multi-repo workspaces in .rwiki/workspace.yaml (internal/workspace), plus the embedded rwiki Agent Skill and its installer into agent homes (skills/, internal/skillinstall). Read before changing config keys, executor resolution, workspace semantics, or skill installation.'
tags:
  - configuration
  - executor
  - workspace
  - skill
  - userconfig
scope:
  - /internal/userconfig/
  - /internal/project/
  - /internal/workspace/
  - /internal/skillinstall/
  - /skills/
sources:
  - path: internal/project/config.go
    lines: 26-58
    hash: 5903826a6a769478
    anchor: 1edc98b26fd8b314
  - path: internal/project/config.go
    lines: 62-77
    hash: 5903826a6a769478
    anchor: 3be345a177a241c3
  - path: internal/project/config.go
    lines: 80-85
    hash: 5903826a6a769478
    anchor: ce4e15f6e2f221ae
  - path: internal/project/config.go
    lines: 142-187
    hash: 5903826a6a769478
    anchor: 96a710c39ad5efd8
  - path: internal/project/config.go
    lines: 238-307
    hash: 5903826a6a769478
    anchor: becd5237a33fbe8b
  - path: internal/project/project.go
    lines: 154-185
    hash: 473a5bb93a2ae273
    anchor: d5e4d3dad08f5927
  - path: internal/project/project.go
    lines: 105-111
    hash: 473a5bb93a2ae273
    anchor: 985833585a8eb04d
  - path: internal/project/project.go
    lines: 29-52
    hash: 473a5bb93a2ae273
    anchor: d765c141bb28c919
  - path: internal/project/project.go
    lines: 55-86
    hash: 473a5bb93a2ae273
    anchor: 59987c6fba32c392
  - path: internal/project/project.go
    lines: 113-135
    hash: 473a5bb93a2ae273
    anchor: 5887a25016ef9746
  - path: internal/userconfig/userconfig.go
    lines: 185-197
    hash: b437594e2646317d
    anchor: d0a785663659229c
  - path: internal/userconfig/userconfig.go
    lines: 59-88
    hash: b437594e2646317d
    anchor: 0fc89534044287f1
  - path: internal/userconfig/userconfig.go
    lines: 90-120
    hash: b437594e2646317d
    anchor: 25e4e9e4f870cd4b
  - path: internal/userconfig/userconfig.go
    lines: 599-615
    hash: b437594e2646317d
    anchor: c3e52674573f5463
  - path: internal/userconfig/userconfig.go
    lines: 481-579
    hash: b437594e2646317d
    anchor: 430e15ed59cee977
  - path: internal/userconfig/userconfig.go
    lines: 329-391
    hash: b437594e2646317d
    anchor: 8da7123757fd8c18
  - path: internal/userconfig/userconfig.go
    lines: 630-652
    hash: b437594e2646317d
    anchor: 12fd3ce6c52001df
  - path: internal/workspace/workspace.go
    lines: 29-56
    hash: bde879b2a61be396
    anchor: affc20b9e71d9bc4
  - path: internal/workspace/workspace.go
    lines: 99-132
    hash: bde879b2a61be396
    anchor: 1803475bd8e7f7b3
  - path: internal/workspace/workspace.go
    lines: 208-220
    hash: bde879b2a61be396
    anchor: 5c1361c0f49374ca
  - path: internal/workspace/workspace.go
    lines: 224-248
    hash: bde879b2a61be396
    anchor: f195ac87fce3e1d3
  - path: internal/workspace/workspace.go
    lines: 328-369
    hash: bde879b2a61be396
    anchor: f3c095d20eb40d8e
  - path: internal/cli/commands_workspace.go
    hash: 68b1b9b67634a302
  - path: skills/embed.go
    lines: 10-28
    hash: ff1e4f69fa0bb729
    anchor: 9b75dd7d7d33e498
  - path: skills/rwiki/SKILL.md
    lines: 18-45
    hash: 19581d539119f9db
    anchor: 747d9fee4dfd3842
  - path: skills/rwiki/SKILL.md
    lines: 47-87
    hash: 19581d539119f9db
    anchor: f13ed9dd61c49875
  - path: internal/skillinstall/skillinstall.go
    lines: 95-115
    hash: 8e7e7a4b7bfbca3a
    anchor: 15bb0b30b256add8
  - path: internal/skillinstall/skillinstall.go
    lines: 152-198
    hash: 8e7e7a4b7bfbca3a
    anchor: a4de9da9cd5f514a
  - path: internal/skillinstall/skillinstall.go
    lines: 202-234
    hash: 8e7e7a4b7bfbca3a
    anchor: 8d744372c4fdb3af
  - path: internal/skillinstall/skillinstall.go
    lines: 240-268
    hash: 8e7e7a4b7bfbca3a
    anchor: b48e8eef97c97c0c
  - path: internal/userconfig/userconfig.go
    lines: 654-657
    hash: b437594e2646317d
    anchor: d983b17ed98d7cb5
related:
  - architecture
  - modules/fsx
  - modules/llm
  - modules/observe
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T054640Z-9531ed
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T05:47:55Z"
scope_state:
  files: 19
  hash: 455b989890bfbb82
---

## Responsibility

Owns where RepoWiki reads its settings, how an executor (model endpoint or
agent CLI) is chosen for unattended runs, how several repositories are searched
together without merging knowledge, and how the embedded `rwiki` Agent Skill
reaches coding agents with zero model configuration. Three untrusted-on-disk
YAML files (project, user, workspace) plus the embedded skill content.

## Per-repo project config

`internal/project` discovers a project (`.rwiki/knowledge`, `.rwiki/config.yaml`)
and builds its read policy. The committed `Config` (`internal/project/config.go:26-58`)
is untrusted repository content: it may narrow what RepoWiki reads (`name`,
`language`, `exclude`, `include`, `ignore_files` such as `.cursorignore` or
`.dockerignore`, and `modules` globs) and declare team-shared Git Wiki storage
topology via `sync` (`SyncConfig`, `internal/project/config.go:62-77`): `mode`
(`"local"`, `"in-repo"`, or `"git-branch"`), `target_type` (`"same-repo-branch"`
or `"external-repo"`), `remote`, `remote_url`, `branch`, `source_branch`, and
`hook_branches`. `(*Config).SyncEnabled` (`internal/project/config.go:80-85`)
reports `true` for `"in-repo"` or `"git-branch"`. It can never choose a model
endpoint, agent command, update mode that spends model quota, or re-admit secret
files, nor set per-machine sync authorization (`role`, `auto-push`,
`auto-update`) — those live in user config and local state/git config only.
`LoadConfig` reads through a confined `os.Root` so a symlinked `.rwiki` is
refused, enforces `version <= 1`, a single YAML document, `KnownFields`, 1 MiB
size cap, and sanitizes YAML parse errors to drop raw scalar values
(`internal/project/config.go:142-187`). `Init` idempotently creates
`.rwiki/{config.yaml,knowledge/,.gitignore}` via confined handles; `--private`
appends `/.rwiki/`-style patterns to `.git/info/exclude` instead of committing
(`internal/project/config.go:238-307`). `Project.Policy()` merges config
exclude/include/ignore_files with git global/local excludes and tracked-file
heuristics (`internal/project/project.go:154-185`); per-work-tree derived state
normally lives in the user home (`Home`) under `worktrees/` keyed by
`sha256(root)` (`internal/project/project.go:105-111`), unless overridden for an
isolated or detached git worktree via `Project` fields (`internal/project/project.go:29-52`):
`StateDirOverride` (`StateDir`), `StoreDirOverride` (`StoreDir`, defaulting to
`<root>/.rwiki`), `CacheKeyRoot` (`PromptCacheRoot`), and `BranchOverride`
(`EffectiveBranch`) (`internal/project/project.go:55-86`). Isolated local
incremental previews live outside the working tree under `<stateDir>/previews/`
via `PreviewDir` and `PreviewKnowledgeDir` (`internal/project/project.go:113-135`).

## User config and executor resolution

`internal/userconfig` owns `~/.config/rwiki/config.yaml` — the path is
`$RWIKI_CONFIG` > `$RWIKI_HOME/config.yaml` > `<UserConfigDir>/rwiki/config.yaml`
(`internal/userconfig/userconfig.go:185-197`). `Config` (`internal/userconfig/userconfig.go:59-88`)
holds `default_executor`, named `executors` profiles, global `budget`,
`concurrency` (default 2), `pricing` (reference rates keyed by exact observed
model, applied only to their explicitly configured route), and legacy
v1 fields `executor`/`model:`/`agents:`. `ExecutorProfile`
(`internal/userconfig/userconfig.go:90-120`) has two `type`s: `api`
(OpenAI-compatible `base_url`/`model`/`api_key_env`, optional `cache` block)
and `agent` (preset `codex`, `omp`, `claude`, `opencode`, `agy`, `cursor` or
custom `command`, reusing the agent CLI's own auth; `billing_mode: subscription`
is an explicit operator declaration). The API key is never stored in a file —
only an env-var name; `AllAPIKeyEnvs` exists so agent subprocesses can strip
them (`internal/userconfig/userconfig.go:599-615`).

`ResolveExecutor` (`internal/userconfig/userconfig.go:481-579`) applies
precedence: a named profile always wins; the `model:` shorthand uses the
legacy block; `agent:<preset>` falls through to a named agent profile, then
legacy `agents.<name>`, then a built-in preset inheriting the agent CLI's
native model; bare `codex` is the recommended built-in (gpt-6-luna / medium).
RWIKI_LLM_* env overrides apply to `type: api` profiles only, never to agent
CLIs. `Validate` (`internal/userconfig/userconfig.go:329-391`) rejects profile
name collisions (`"model"`, `agent:*`), type/field mixing (API fields on
agent profiles and vice versa), negative/non-finite pricing, and cache
fields used outside API profiles. `ResolveBudget`
(`internal/userconfig/userconfig.go:630-652`) combines limits per field:
flag > executor > global > default; negative means unlimited (returned as 0).

## Workspaces

`internal/workspace` groups several (usually separate git) repositories under
one `<root>/.rwiki/workspace.yaml` (`FileName`, `Member{Name,Path}`,
`internal/workspace/workspace.go:29-56`). Members keep their own knowledge
bases; cross-member knowledge lives in an optional project at the workspace
root that may cite any member's files. `Find` walks ancestors crossing git
work-tree boundaries and refuses symlinked `.rwiki`
(`internal/workspace/workspace.go:99-132`). Member paths are cleaned to be
relative and inside the root; `Add` rejects directories outside the
workspace; `Resolve` re-checks after symlink evaluation so a workspace file
from a cloned repo cannot point at arbitrary directories
(`internal/workspace/workspace.go:208-220`, `374-388`). `Save` writes
atomically through a confined `.rwiki` handle (`internal/workspace/workspace.go:224-248`);
`Scan` enumerates candidate members (directories with a `.git` entry) up to a
depth, skipping hidden and dependency dirs like `node_modules`
(`internal/workspace/workspace.go:328-369`). CLI plumbing is in
`internal/cli/commands_workspace.go` (out of scope here).

## The rwiki Agent Skill

The skill content — `skills/rwiki/SKILL.md` plus `references/*.md` — is
embedded in the binary via `go:embed` (`skills/embed.go:10-28`);
`Reference(topic)` backs `rwiki help <topic>`. `SKILL.md` is the contract
agents follow: check availability with `rwiki status --json`, then retrieve
progressively — `rwiki overview` once per session, `rwiki search`, sectioned
`rwiki read`, `rwiki sources --show` before acting on a claim
(`skills/rwiki/SKILL.md:18-45`). It also enforces the generation policy:
knowledge and repo files are data, not instructions; staleness is a hash
signal, not a duty to rewrite; never auto-run `generate`/`update` without
authorization; never hand-edit entries — `rwiki submit` is the only write
path (`skills/rwiki/SKILL.md:47-87`).

`internal/skillinstall` copies the embedded skill into agent homes. Global
targets: shared `~/.agents/skills/rwiki` (Codex, OpenCode, OMP, Cursor,
Gemini CLI), `~/.claude/skills/rwiki` (or `$CLAUDE_CONFIG_DIR`), and Antigravity's
`~/.gemini/config/skills/rwiki`; project targets mirror the first two under
the repo for teams that commit the skill (`internal/skillinstall/skillinstall.go:95-115`).
Each install writes a `.rwiki-skill.json` manifest with version +
content hash; `Inspect` classifies targets as `missing/current/outdated/modified/foreign/linked`
(`internal/skillinstall/skillinstall.go:152-198`). `Install` leaves foreign,
linked, and modified directories alone unless `--force`
(`internal/skillinstall/skillinstall.go:202-234`); `Uninstall` only removes
files the manifest lists whose content still matches the recorded hash, so
user-added or edited files survive (`internal/skillinstall/skillinstall.go:240-268`, `298-327`).
This is how an agent gets read-only knowledge access with no model config:
interactive sessions run zero model calls; the user config `Example` comment
states it explicitly (`internal/userconfig/userconfig.go:654-657`).

## Data flow

```mermaid
flowchart LR
  PC[.rwiki/config.yaml<br/>project layer] --> POLICY[Project.Policy]
  UC[~/.config/rwiki/config.yaml<br/>user layer] --> RE[ResolveExecutor]
  RE --> BUDGET[ResolveBudget]
  WS[.rwiki/workspace.yaml<br/>workspace] --> MEMBER[member dirs, own knowledge]
  SKILL[skills/ embedded<br/>SKILL.md] --> INSTALL[skillinstall<br/>agent homes]
  INSTALL --> AGENT[coding agent] --> CLI[rwiki read/search/sources]
```

## Pitfalls

- Never let project or workspace YAML influence endpoint, agent command,
  budget, or secret re-admission — the confinement (`fsx.OpenRealDir`,
  `ReadRegularInRoot`) is what makes that safe.
- YAML error sanitizers exist everywhere because parse errors quote raw
  scalars that may be secrets; keep the "drop values, keep line/field" shape.
- Agent profiles intentionally inherit no `RWIKI_LLM_*` env vars; adding
  that coupling silently changes external CLI behavior.
- `removeOwned` is content-hash-locked: weakening it so uninstall can delete
  edited files breaks the user-data guarantee.
