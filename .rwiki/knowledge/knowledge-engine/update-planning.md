---
schema: 1
id: knowledge-engine/update-planning
kind: workflow
title: Incremental Update Planning & Module Discovery
summary: How RepoWiki decides, deterministically and without a model, which knowledge entries are missing, stale or drifted and what to read first for each task. Read before changing module discovery, task generation, ordering, or how `rwiki plan` / `rwiki status` reports outstanding work.
tags:
  - planning
  - module-discovery
  - incremental-update
  - determinism
  - tasks
scope:
  - /internal/plan/
  - /internal/engine/
sources:
  - path: internal/plan/layout.go
    lines: 122-203
    hash: 877b410714d97757
    anchor: 5960b3c1b10e2539
  - path: internal/plan/plan.go
    lines: 78-165
    hash: 48c98a3a40a8e8f9
    anchor: 66ede43528c0cc0e
  - path: internal/plan/layout.go
    lines: 1-5
    hash: 877b410714d97757
    anchor: e08f869e7808bd1f
  - path: internal/plan/layout.go
    lines: "41"
    hash: 877b410714d97757
    anchor: ad56f2379a0404b0
  - path: internal/plan/layout.go
    lines: 22-31
    hash: 877b410714d97757
    anchor: d970c166918345d0
  - path: internal/plan/layout.go
    lines: 52-62
    hash: 877b410714d97757
    anchor: 7d8588bc6a1602bb
  - path: internal/plan/plan_test.go
    lines: 428-433
    hash: fe246e8b8e58ba93
    anchor: b6421ad1c0c9260b
  - path: internal/plan/layout.go
    lines: 44-47
    hash: 877b410714d97757
    anchor: 580f5d03321adb20
  - path: go.mod
    hash: efe628a25faa9dba
  - path: internal/plan/layout.go
    lines: "64"
    hash: 877b410714d97757
    anchor: 3a7dfbf59b0da0e0
  - path: internal/plan/layout.go
    lines: 141-143
    hash: 877b410714d97757
    anchor: 4d0c71b80f96f2bc
  - path: internal/plan/layout.go
    lines: 129-203
    hash: 877b410714d97757
    anchor: 7d84121bf42f2e34
  - path: internal/plan/layout.go
    lines: 133-156
    hash: 877b410714d97757
    anchor: 614100bf24809967
  - path: internal/plan/layout.go
    lines: 163-165
    hash: 877b410714d97757
    anchor: e8cd128ba943aa4b
  - path: internal/plan/layout.go
    lines: 167-194
    hash: 877b410714d97757
    anchor: 657f85f210514db4
  - path: internal/plan/layout.go
    lines: 213-234
    hash: 877b410714d97757
    anchor: 8e24722dfc761bbf
  - path: internal/plan/layout.go
    lines: 196-202
    hash: 877b410714d97757
    anchor: 28870553e2e8b600
  - path: internal/plan/layout.go
    lines: 160-162
    hash: 877b410714d97757
    anchor: 0efa0a33d76b013e
  - path: internal/plan/layout.go
    lines: 236-258
    hash: 877b410714d97757
    anchor: 2a2f4ad77d44f356
  - path: internal/plan/plan_test.go
    lines: 225-236
    hash: fe246e8b8e58ba93
    anchor: b2b04e37ea72655d
  - path: internal/plan/layout.go
    lines: 262-323
    hash: 877b410714d97757
    anchor: 69ad1e32b4dbbec1
  - path: internal/plan/plan_test.go
    lines: 209-223
    hash: fe246e8b8e58ba93
    anchor: 12fae699f8b1ea86
  - path: internal/plan/layout.go
    lines: 297-299
    hash: 877b410714d97757
    anchor: ebedd45965967f19
  - path: internal/plan/layout.go
    lines: 325-342
    hash: 877b410714d97757
    anchor: 390d33fa1600dff7
  - path: internal/plan/plan.go
    lines: 79-165
    hash: 48c98a3a40a8e8f9
    anchor: 263d4ef5b89907f1
  - path: internal/plan/plan.go
    lines: 42-52
    hash: 48c98a3a40a8e8f9
    anchor: 8c9bd34b6ef5f997
  - path: internal/plan/plan.go
    lines: 86-109
    hash: 48c98a3a40a8e8f9
    anchor: 95353788fcf212fd
  - path: internal/plan/plan.go
    lines: 110-130
    hash: 48c98a3a40a8e8f9
    anchor: f2b8c3cc47a056d1
  - path: internal/plan/plan.go
    lines: 360-381
    hash: 48c98a3a40a8e8f9
    anchor: 85ce4594aa2c39c0
  - path: internal/plan/plan.go
    lines: 192-219
    hash: 48c98a3a40a8e8f9
    anchor: 21f59bd9ca7c6288
  - path: internal/plan/plan.go
    lines: 144-161
    hash: 48c98a3a40a8e8f9
    anchor: 55d9c4021ec4b157
  - path: internal/plan/plan.go
    lines: 169-186
    hash: 48c98a3a40a8e8f9
    anchor: 97720ff6b0451d9c
  - path: internal/plan/plan.go
    lines: 59-61
    hash: 48c98a3a40a8e8f9
    anchor: 3a4968773860cc64
  - path: internal/plan/plan_test.go
    lines: 364-411
    hash: fe246e8b8e58ba93
    anchor: 844bc4861b269e1c
  - path: internal/plan/plan.go
    lines: "162"
    hash: 48c98a3a40a8e8f9
    anchor: e8d5dde9de49d06a
  - path: internal/plan/plan.go
    lines: 383-404
    hash: 48c98a3a40a8e8f9
    anchor: 66541d36eae0abe8
  - path: internal/plan/plan_test.go
    lines: 390-393
    hash: fe246e8b8e58ba93
    anchor: bad223e22ddc62e0
  - path: internal/plan/plan.go
    lines: 239-277
    hash: 48c98a3a40a8e8f9
    anchor: 4f654780c1525f97
  - path: internal/plan/plan.go
    lines: 286-306
    hash: 48c98a3a40a8e8f9
    anchor: 1bab6c84fd517706
  - path: internal/plan/plan.go
    lines: 334-357
    hash: 48c98a3a40a8e8f9
    anchor: 8e8c71b66aef9993
  - path: internal/plan/plan_test.go
    lines: 522-528
    hash: fe246e8b8e58ba93
    anchor: 1eac008310bb1248
  - path: internal/plan/plan.go
    lines: 313-322
    hash: 48c98a3a40a8e8f9
    anchor: de7398d71c917763
  - path: internal/plan/plan_test.go
    lines: 238-294
    hash: fe246e8b8e58ba93
    anchor: 0e418e6e987948ca
  - path: internal/engine/plan.go
    lines: 11-25
    hash: 42d4e2ad9e16ae6f
    anchor: 87848c30a5ed1f4d
  - path: internal/engine/plan.go
    lines: 28-63
    hash: 42d4e2ad9e16ae6f
    anchor: 4e9bf97206ce7d83
  - path: internal/engine/plan.go
    lines: 32-34
    hash: 42d4e2ad9e16ae6f
    anchor: 25a218b3c9aab978
  - path: internal/engine/plan.go
    lines: "60"
    hash: 42d4e2ad9e16ae6f
    anchor: 7541b92f18ad7271
  - path: internal/engine/plan.go
    lines: 65-90
    hash: 42d4e2ad9e16ae6f
    anchor: 22662d8ef1fd8874
  - path: internal/engine/plan.go
    lines: 92-106
    hash: 42d4e2ad9e16ae6f
    anchor: e57e4cf57f760336
  - path: internal/engine/status.go
    lines: 36-93
    hash: ba70ba130ed1d113
    anchor: fc7aebf75bcb6289
  - path: internal/engine/status.go
    lines: 83-91
    hash: ba70ba130ed1d113
    anchor: bd4ca13797ac1ab9
  - path: internal/plan/plan.go
    lines: 383-390
    hash: 48c98a3a40a8e8f9
    anchor: 6cdf96e31f8c4bd0
related:
  - modules/plan
  - modules/engine
  - architecture
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T114750Z-640b36
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T12:04:00Z"
scope_state:
  files: 14
  hash: 9ed2730a2a3f569a
---

## Responsibility

RepoWiki's knowledge base is sized and shaped by a purely deterministic planner
(`internal/plan/layout.go:1-5`: "decides, deterministically and without a
model, which knowledge entries a project should have"). The flow is:
discover modules from file paths and sizes, generate `create`/`refresh`/`extend`
tasks against entries that already exist, rank the files each task should read
first, and surface the result as a plan a model or agent can execute.

```mermaid
flowchart LR
  files["ProjectFiles (engine/plan.go)"] --> disc["DiscoverModules (plan/layout.go)"]
  disc --> build["Build (plan/plan.go)"]
  existing["Existing entries + freshness (engine/plan.go)"] --> build
  build --> result["Result: Modules, Tasks, Coverage"]
  result --> summary["Summary → PlanSummary (engine/plan.go)"]
  summary --> status["Status: Stale/Uncommitted/Next (engine/status.go)"]
  result --> resolver["relatedResolver.known (engine/plan.go)"]
```

## Step 1: Module discovery (`DiscoverModules`)

Classification of files is pure extension/directory matching:
- `IsCode` (`internal/plan/layout.go:41`) — a static map of ~50 extensions
  (`internal/plan/layout.go:22-31`).
- `IsTest` (`internal/plan/layout.go:52-62`) — test-like directory segments
  (`test`, `__tests__`, `testdata`, ...) or test file name patterns
  (`_test.go`, `test_*.py`, `*.spec.ts`...); the test suite pins that
  `contestant.go` and `src/contest/main.go` are **not** tests
  (`internal/plan/plan_test.go:428-433`).
- `IsManifest` (`internal/plan/layout.go:44-47`) — `go.mod`, `Cargo.toml`,
  `package.json`, ... used later for entry-point ranking.
- `nonModuleDirs` (`internal/plan/layout.go:64`) — top-level `docs/`,
  `examples/`, `benchmarks/`, `.github/`, etc. are excluded from module
  discovery entirely (`internal/plan/layout.go:141-143`).

`DiscoverModules` (`internal/plan/layout.go:129-203`) then splits the
directory tree **top-down by target size**:
1. Builds a `dirNode` tree with per-node `bytes`/`count`
   (`internal/plan/layout.go:133-156`), then sets
   `target = total/max(MaxModules,15)` clamped to ≥8 KiB and
   `minSize = max(target/8, 32 KiB)` (`internal/plan/layout.go:163-165`).
2. A directory is split when its bytes exceed `target*5/2` **and** it has ≥2
   substantial children; wrapper directories (one big child, few own files)
   are passed through; a directory's own files become a **shallow** module
   (`Shallow: true`, scope `/dir/*`) alongside its child subtree modules
   (`internal/plan/layout.go:167-194`, `internal/plan/layout.go:213-234`).
3. The result is capped at `MaxModules` (default 30) by stable sort on bytes
   descending, then sorted by dir for stable output
   (`internal/plan/layout.go:196-202`).
4. `Options.Explicit` globs bypass auto-discovery entirely
   (`internal/plan/layout.go:160-162`, `explicitModules` at
   `internal/plan/layout.go:236-258`).

Determinism is tested directly: reversed file order must yield identical
modules (`internal/plan/plan_test.go:225-236`).

### Stable kebab ids (`assignIDs`)

`assignIDs` (`internal/plan/layout.go:262-323`) derives `modules/<slug>` ids
from the directory path: the last segment when unique, else more segments.
Common wrapper segments (`src`, `internal`, `pkg`, `lib`, `app`, `java`,
`com`, `org`, ...) are dropped for readable ids, but when depth exceeds the
kept segments the **raw** path is used so `app/foo` and `lib/foo` stay
distinct — verified by `TestModuleIDsDisambiguateWrapperSuffixes`, which
expects `modules/app-foo` and `modules/lib-foo`
(`internal/plan/plan_test.go:209-223`). Shallow modules get a `-core` suffix
(`internal/plan/layout.go:297-299`). `slug` lowercases, keeps only
`a-z0-9`/dashes, and falls back to `module` (`internal/plan/layout.go:325-342`).

## Step 2: Task generation (`Build`)

`Build` (`internal/plan/plan.go:79-165`) turns discovered modules plus
`Inputs.Existing` (entries already in the knowledge base, with their `Stale`
sources and `Drifted` flag — `internal/plan/plan.go:42-52`) into tasks:

- **create**: one per discovered module not already covered — an entry
  exists by id, or some module-kind entry's scope glob matches a probe path
  (`internal/plan/plan.go:86-109`). Each carries `Read: rankFiles(...)`
  and `Phase: 1`.
- **singletons**: `architecture` (phase 2, `Read: entryPoints`,
  `Uses: moduleIDs`), `overview` (phase 3, `Uses` leads with
  `architecture`, `Read: overviewFiles`), and `testing` (phase 3, only when
  test files exist, `Read` = CI files + a sample of tests)
  (`internal/plan/plan.go:110-130`).
- **decisions**: one task per ADR found by `decisionRecords`
  (`internal/plan/plan.go:360-381` — files in `adr`/`adrs`/`decisions`
  dirs or named `adr-*`, excluding readmes/templates, capped at the last
  30), ids resolved by `decisionID` (`internal/plan/plan.go:192-219`):
  `decisions/<slugged-base>`, with the nearest parent directory prepended
  on collision and a `-2`, `-3`... numeric suffix when even that is
  exhausted, so one record can never overwrite another's entry.
- **refresh / extend** (phase 0, so maintenance runs first): an existing
  entry with `Stale` sources becomes an `ActionRefresh` task listing those
  sources; a `Drifted` entry becomes `ActionExtend` with `Read` = in-scope
  files the entry does not cite (`internal/plan/plan.go:144-161`,
  `scopeFiles` at `internal/plan/plan.go:169-186`). Unmanaged ("curated")
  entries are included only when `Inputs.IncludeCurated` is set
  (`internal/plan/plan.go:59-61`, tested at
  `internal/plan/plan_test.go:364-411`).
- Tasks are stable-sorted by `Phase` (`internal/plan/plan.go:162`).

Coverage is measured against **existing** module entries, not discovered
modules: percentage of non-test code files matched by module scopes
(`internal/plan/plan.go:383-404`; test pins "coverage counts existing module
entries" at `internal/plan/plan_test.go:390-393`).

### File selection helpers (all deterministic)

- `rankFiles` (`internal/plan/plan.go:239-277`): scores in-scope files —
  README (9), manifest (7), code files by an `entryNames` weight table
  (`main` 10, `index`/`app` 8, ...) plus size/4 KiB capped at 6, minus 0.5
  per path depth for shallow modules — then takes the top `n` with
  path-order tiebreak.
- `entryPoints` (`internal/plan/plan.go:286-306`): shallow manifests,
  depth-≤3 code files named `main`/`app`/`server`/`index`/`__main__` or
  under `cmd/`, plus architecture/design docs.
- `ciFiles`/`sample` (`internal/plan/plan.go:334-357`): CI config
  (`GitHub workflows`, `.gitlab-ci.yml`, `tox.ini`, ...) trimmed to 4 by
  `sample`, which picks evenly-spaced indices (`len/n` step — test
  `internal/plan/plan_test.go:522-528` pins `sample(10,4) = 0,2,5,7`).
- `overviewFiles` (`internal/plan/plan.go:313-322`): root-only
  `README*`, manifests, `Makefile`, `Dockerfile`, `contributing*`.

The complete task set for a Go layout (4 modules + architecture + overview +
testing + 1 decision, phases `1,1,1,1,2,3,3,4`) is pinned by
`TestBuildTasksAreDeterministicAndComplete`
(`internal/plan/plan_test.go:238-294`), including re-`Build` identity.

## Step 3: Engine wiring (`internal/engine`)

- `Engine.ProjectFiles` (`internal/engine/plan.go:11-25`) lists
  policy-allowed files with sizes — the `plan.File` input for everything
  above.
- `Engine.Plan` (`internal/engine/plan.go:28-63`): the freshness-conditional
  plan. With `freshness: true` it runs `e.Freshness` per entry to fill
  `Existing.Stale`/`Drifted` (hashing every cited file); without it,
  `existing` entries carry only id/kind/scope/managed/cited — enough for
  `create` tasks, skipping the hash work since "create tasks do not depend on
  it, refresh and extend tasks do"
  (`internal/engine/plan.go:32-34`). `Modules` options come from project
  config (`internal/engine/plan.go:60`).
- `relatedResolver` (`internal/engine/plan.go:65-90`): during a build, a
  `related:` link to an entry the plan will create is expected, not an error.
  `known(id)` first checks published ids and an `extra` hook, then lazily
  runs the no-freshness plan (`r.e.plan(ctx, true, false)`) and accepts any
  `ActionCreate` task id.
- `Summary` (`internal/engine/plan.go:92-106`) condenses a `Result` into
  `PlanSummary{Missing, Stale, Drifted}` by counting tasks per action — the
  "how much work remains" number callers surface.
- `Engine.Status` (`internal/engine/status.go:36-93`) reports per-entry
  freshness (`Stale`, `Unknown`), the `Uncommitted` case (stale source whose
  file is dirty but not committed — "agent finished but did not commit"),
  and `Next` hints: an empty knowledge base suggests `rwiki generate` or
  "`rwiki plan`, then `rwiki submit`"; stale entries suggest `rwiki update`
  (`internal/engine/status.go:83-91`). So a caller reads the plan summary
  counts plus the next-action hints to know exactly which tasks `rwiki
  update` will execute.

## Pitfalls

- Changing `codeExt`, `testDirs` or `nonModuleDirs` changes module ids and
  scopes — downstream entries cite `modules/<slug>` ids, so keep the
  disambiguation rules in `assignIDs` intact (wrapper-drop then raw-path
  fallback, `-core` suffix for shallow).
- `Build` must stay a pure function of `Inputs` for the determinism tests;
  do not introduce randomness or clock dependence.
- `IncludeCurated` entries are **never executed automatically**, only
  reported (`internal/plan/plan.go:59-61`) — do not wire them into the
  automatic update runner.
- `Coverage` intentionally ignores discovered-but-unwritten modules
  (`internal/plan/plan.go:383-390`), so a fresh repo reports 0% even though
  a plan exists.
