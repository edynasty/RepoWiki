---
schema: 1
id: modules/plan
kind: module
title: internal/plan — deterministic module discovery and knowledge task planning
summary: 'Decides which entries a project should have without calling a model: splits code into comparable module directories, derives stable entry ids, and emits phased tasks (modules, architecture, overview, testing, one per ADR) plus refresh/extend maintenance. Read it before changing module boundaries, task phases or coverage accounting.'
tags:
  - planning
  - modules
  - discovery
  - coverage
  - tasks
scope:
  - internal/plan/**
sources:
  - path: internal/plan/layout.go
    lines: 1-6
    hash: 877b410714d97757
    anchor: 7dd8c2a99925eb4b
  - path: internal/plan/plan.go
    lines: 79-165
    hash: bcf1553bc5b2d841
    anchor: 263d4ef5b89907f1
  - path: internal/plan/plan.go
    lines: 43-57
    hash: bcf1553bc5b2d841
    anchor: 123c08303faa3689
  - path: internal/plan/layout.go
    lines: 22-31
    hash: 877b410714d97757
    anchor: d970c166918345d0
  - path: internal/plan/layout.go
    lines: 129-156
    hash: 877b410714d97757
    anchor: 6f13690ecf91e2bf
  - path: internal/plan/layout.go
    lines: 49-64
    hash: 877b410714d97757
    anchor: 6ff7e46fe26c9fd9
  - path: internal/plan/layout.go
    lines: 135-143
    hash: 877b410714d97757
    anchor: f114d00a125e12d3
  - path: internal/plan/layout.go
    lines: 113-120
    hash: 877b410714d97757
    anchor: 949d02d4bc21d897
  - path: internal/plan/layout.go
    lines: 163-165
    hash: 877b410714d97757
    anchor: e8cd128ba943aa4b
  - path: internal/plan/layout.go
    lines: 167-195
    hash: 877b410714d97757
    anchor: 6544c8bfc4ab5f22
  - path: internal/plan/layout.go
    lines: 176-190
    hash: 877b410714d97757
    anchor: 2cf420eac06d0af8
  - path: internal/plan/layout.go
    lines: 213-234
    hash: 877b410714d97757
    anchor: 8e24722dfc761bbf
  - path: internal/plan/layout.go
    lines: 113-131
    hash: 877b410714d97757
    anchor: ee90a114aacd2ede
  - path: internal/plan/layout.go
    lines: 196-202
    hash: 877b410714d97757
    anchor: 28870553e2e8b600
  - path: internal/plan/layout.go
    lines: 117-120
    hash: 877b410714d97757
    anchor: e42c22f4a5704ea3
  - path: internal/plan/layout.go
    lines: 236-258
    hash: 877b410714d97757
    anchor: 2a2f4ad77d44f356
  - path: internal/plan/layout.go
    lines: 260-312
    hash: 877b410714d97757
    anchor: 5dc6d0dc19544514
  - path: internal/plan/layout.go
    lines: 285-300
    hash: 877b410714d97757
    anchor: 19f21c8c521bc360
  - path: internal/plan/plan_test.go
    lines: 209-223
    hash: fe246e8b8e58ba93
    anchor: 12fae699f8b1ea86
  - path: internal/plan/layout.go
    lines: 296-299
    hash: 877b410714d97757
    anchor: 6a81d45afe4f7c6d
  - path: internal/plan/layout.go
    lines: 313-322
    hash: 877b410714d97757
    anchor: c0c0e5478538cc46
  - path: internal/plan/plan.go
    lines: 192-219
    hash: bcf1553bc5b2d841
    anchor: 21f59bd9ca7c6288
  - path: internal/plan/plan.go
    lines: 137-142
    hash: bcf1553bc5b2d841
    anchor: 620e78cbd4dcd531
  - path: internal/plan/plan.go
    lines: 100-163
    hash: bcf1553bc5b2d841
    anchor: 3144badd178ff3a9
  - path: internal/plan/plan.go
    lines: "106"
    hash: bcf1553bc5b2d841
    anchor: 4b39a4ca931fe3c4
  - path: internal/plan/plan.go
    lines: 236-277
    hash: bcf1553bc5b2d841
    anchor: 04e30c14acca56b5
  - path: internal/plan/plan.go
    lines: 85-110
    hash: bcf1553bc5b2d841
    anchor: 9dde552f3645e9d0
  - path: internal/plan/plan.go
    lines: 110-116
    hash: bcf1553bc5b2d841
    anchor: 784ed7c88869d15e
  - path: internal/plan/plan.go
    lines: 131-142
    hash: bcf1553bc5b2d841
    anchor: 0ce72afa9213a26d
  - path: internal/plan/plan.go
    lines: 359-381
    hash: bcf1553bc5b2d841
    anchor: a80388023379564f
  - path: internal/plan/plan.go
    lines: 144-161
    hash: bcf1553bc5b2d841
    anchor: 55d9c4021ec4b157
  - path: internal/plan/plan.go
    lines: 150-153
    hash: bcf1553bc5b2d841
    anchor: 21e06fd93a0e9114
  - path: internal/plan/plan.go
    lines: 154-159
    hash: bcf1553bc5b2d841
    anchor: 135205a032ea0d3c
  - path: internal/plan/plan.go
    lines: 167-190
    hash: bcf1553bc5b2d841
    anchor: dd3005a4cda46f6a
  - path: internal/plan/plan.go
    lines: 383-404
    hash: bcf1553bc5b2d841
    anchor: 66541d36eae0abe8
  - path: internal/plan/plan_test.go
    lines: 290-293
    hash: fe246e8b8e58ba93
    anchor: 578c03f75d48eea1
  - path: internal/plan/plan_test.go
    lines: 187-207
    hash: fe246e8b8e58ba93
    anchor: 41d3dac07728669d
  - path: internal/plan/layout.go
    lines: 51-62
    hash: 877b410714d97757
    anchor: 1396c854752571ad
  - path: internal/plan/layout.go
    lines: 49-62
    hash: 877b410714d97757
    anchor: c76e2e2bc4d3f77a
  - path: internal/plan/layout.go
    lines: 344-348
    hash: 877b410714d97757
    anchor: 8a34ff051ca1eac1
related:
  - modules/knowledge
  - modules/engine
  - modules/project
basis: source
managed: true
origin:
  by: agent:antigravity
  commit: a1327381a236f31f66f20fd471d9723d9cede516
  at: "2026-12-02T02:42:49Z"
scope_state:
  files: 3
  hash: 8831ee118303ddb1
---

## Responsibility

`internal/plan` turns a file list into a knowledge plan: one module entry per
discovered module, plus `architecture`, `overview`, `testing` and one decision
entry per architecture decision record. The package comment states the plan is
deterministic and model-free, and that generation and agents work from it so
ids, size and coverage are predictable (`internal/plan/layout.go:1-6`).
`Build` is the only public entry point besides `DiscoverModules`
(`internal/plan/plan.go:79-165`). `Inputs.Existing` describes entries already
published, including the files each one cites
(`internal/plan/plan.go:43-57`).

## Module discovery

`DiscoverModules` walks the file list into a directory tree, keeping only
non-test code by extension (`internal/plan/layout.go:22-31`,
`internal/plan/layout.go:129-156`). Files whose first path segment is a
documentation, example, benchmark, script or asset directory are ignored
entirely, as are tests (`internal/plan/layout.go:49-64`,
`internal/plan/layout.go:135-143`). With no code files the result is nil.

The tree is split top-down. The target size is total code bytes divided by
`min(MaxModules, 15)` with a floor of 8 KB; the minimum size for a child to
count is an eighth of that, floored at 2 KB
(`internal/plan/layout.go:113-120`, `internal/plan/layout.go:163-165`). A
directory splits when it is larger than 2.5 targets and has at least two
substantial children; when it does not split but has exactly one large child
and little code of its own, the walk passes through it (a `src/` or `internal/`
wrapper) (`internal/plan/layout.go:167-195`). A split directory contributes a
*shallow* module for its own files when they reach the minimum size; otherwise
its files belong to no module
(`internal/plan/layout.go:176-190`).

Modules carry a scope: `"/dir/"` for a subtree, `"/dir/*"` for a shallow
module, and `"**"` or `"/*"` for the project root
(`internal/plan/layout.go:213-234`). The default cap is 30 modules; over the
cap the largest are kept and the list is then sorted by directory
(`internal/plan/layout.go:113-131`, `internal/plan/layout.go:196-202`).

Explicit `modules:` globs from the project configuration replace discovery:
every matching directory becomes a subtree module
(`internal/plan/layout.go:117-120`, `internal/plan/layout.go:236-258`).

## Ids and titles

Ids are derived from directory paths: the last segment, lengthened with more
segments until unique, with common wrapper segments (`src`, `internal`, `pkg`,
`lib`, `app`, `com`, `java`, ...) dropped for readability
(`internal/plan/layout.go:260-312`). When dropping wrappers would make two
directories share a suffix, the raw path disambiguates them — the test pins
`app/foo` and `lib/foo` to `modules/app-foo` and `modules/lib-foo`
(`internal/plan/layout.go:285-300`, `internal/plan/plan_test.go:209-223`). A
shallow module gets a `-core` suffix (`internal/plan/layout.go:296-299`). The
title is the directory path, or "project root", with "(top-level files)"
appended for shallow modules (`internal/plan/layout.go:313-322`).

Decision ids come from `decisionID` (`internal/plan/plan.go:192-219`): the
record's base name, disambiguated with the nearest parent directory (then
more of the path) when another record already took it, and finally a numeric
suffix, so two records with the same base name cannot share an id and
overwrite each other's entry. The task title is
"Decision record <base name>" (`internal/plan/plan.go:137-142`).

## Tasks

`Build` creates module tasks first (phase 1), then `architecture` (phase 2),
`overview` and `testing` (phase 3), then decisions (phase 4); the task list is
stable-sorted by phase (`internal/plan/plan.go:100-163`). Each task carries
its scope, a ranked read list and a brief; `Read` for a module is
`rankFiles(..., 12)`, which scores README and manifests high, then entry-like
file names and larger files, subtracting depth inside the module
(`internal/plan/plan.go:106`, `internal/plan/plan.go:236-277`).

Creation is suppressed when an entry with that id exists, or when an existing
module entry's scope already matches a probe path in the module directory
(`internal/plan/plan.go:85-110`). The architecture task lists all module ids in
`Uses` and instructs agents to build on them via `rwiki read <id>` instead of
re-reading the tree (`internal/plan/plan.go:110-116`). Decision tasks come from
`decisionRecords`, which recognises `adr/`, `adrs/`, `decisions/` directories
and `adr-`/`adr_` file prefixes, skips READMEs, indexes and templates, and
keeps at most the last 30 (`internal/plan/plan.go:131-142`,
`internal/plan/plan.go:359-381`).

Maintenance tasks are phase 0 and only produced for managed entries unless
`IncludeCurated` is set: `refresh` when cited sources changed, `extend` when
files were added to or removed from the entry's scope
(`internal/plan/plan.go:144-161`). A refresh brief tells the agent to take the
entry with `rwiki read <id> --editable` and the changes with `rwiki sources
<id> --diff`, correct only what is no longer true, update moved line ranges in
the body citations and resubmit the whole entry
(`internal/plan/plan.go:150-153`); an extend brief tells it to check what is
new or gone in scope and extend or trim the entry
(`internal/plan/plan.go:154-159`). An extend task also counts the files now in
scope and lists up to 12 of them that the entry does not cite as its `Read`
list, so the executor starts from the new files (`internal/plan/plan.go:167-190`).

## Coverage

`Coverage` counts non-test code files and how many are matched by the scope of
an *existing* module entry (`internal/plan/plan.go:383-404`). It is not
computed from discovered modules, so a fresh project reports 0% until the
module entries are published.

## Pitfalls and change checklist

- Coverage and "already covered" checks read existing entries, not the plan;
  testing `Build` with no `Existing` always shows zero coverage
  (`internal/plan/plan_test.go:290-293`).
- `MaxModules` raises the target size as well as capping the count, so
  changing it changes the module boundaries, not just the number of modules
  (pinned by
  `internal/plan/plan_test.go:187-207`).
- Wrapper-name dropping is a readability heuristic; a new wrapper name must be
  added to the map in `assignIDs` or ids will start with it.
- Decision ids depend on the set of records in the same plan: renaming or
  deleting another record can change this record's id, and changing an
  existing id breaks `existing`/refresh matching for that entry.
- Tests and non-code files are excluded from modules by design; the testing
  entry covers tests instead (`internal/plan/layout.go:51-62`).
- `IsTest` treats any path segment named `test`, `tests`, `spec`, `testdata`,
  `fixtures` or `e2e` as a test tree, which also excludes real packages with
  those names (`internal/plan/layout.go:49-62`).
- Explicit `modules:` globs are matched against directories, not files, and a
  trailing slash is trimmed before compiling
  (`internal/plan/layout.go:344-348`).
