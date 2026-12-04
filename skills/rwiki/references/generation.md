# Building the first knowledge base

Only do this when the user asks for it. It reads much of the repository and
costs model time.

## Option A: you write the entries (uses your session, no extra setup)

1. `rwiki init` (once; creates `.rwiki/`).
2. `rwiki plan --json` lists the entries to write, each with an id, kind,
   title hint, scope, the files worth reading first and a brief. Follow the
   order it reports (do not reorder): phase 0 refresh/extend first, then
   modules, then architecture, then overview and testing, then decision
   records. Architecture and overview build on the module entries in their
   `uses` list, so writing them first would duplicate and contradict the
   modules.
3. For each task:
   - read the listed files (and whatever else you need) with your own tools;
   - write the entry per `entry-format.md` with line-range citations for
     every non-obvious claim;
   - `rwiki submit <file> --by agent:<your-name>`; fix and resubmit if it
     is rejected.
4. `rwiki verify` at the end, then tell the user what was created.

Work in batches if the plan is long, and tell the user how far you got;
`rwiki plan` always shows what is still missing.

## Option B: RepoWiki drives it

`rwiki generate` runs the same plan with a configured executor profile (and
accepts `--model <id>` and `--reasoning-effort <level>` overrides where the
executor supports them):

- `--executor <profile>` selects any named profile under `executors:` in the
  user configuration (`rwiki config show` lists them);
- `--executor codex` uses your `executors.codex` profile if configured, or
  RepoWiki's recommended low-cost default (`gpt-6-luna`, `reasoning_effort:
  medium`) when unconfigured;
- `--executor agent:codex`, `agent:claude`, `agent:opencode`, `agent:omp`,
  `agent:agy` or `agent:cursor` runs that agent CLI headless, read-only,
  reusing the user's existing CLI authentication and native CLI defaults;
- `--executor model` (legacy shorthand) calls the Direct API endpoint configured
  under `model:` or via `RWIKI_LLM_*`.

All modes accept `--max-requests` and `--max-tokens` budgets and resume an
interrupted run. For external Agent CLIs, token usage is reported post-hoc
(`observed`) or `unmeasured` — never strictly enforced mid-task; use
`--max-requests` or `--max-tasks` to cap invocations. Never start a generation
that spends the user's model quota without the user's request.

## Quality bar

- Cover what a new engineer needs first: purpose, layout, how to build and
  test, the main flows, the boundaries that must not be crossed.
- Prefer fewer, accurate entries over many shallow ones.
- Never copy large code blocks; cite them.
- Mark uncertainty in the text and use `basis: inferred` when evidence is thin.
