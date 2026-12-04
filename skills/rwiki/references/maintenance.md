# Keeping knowledge current (restrained maintenance)

Knowledge goes stale when the code it cites changes. RepoWiki detects that
cheaply by content hashes on every query, with or without git hooks.

**Core principle — eager retrieval, restrained generation:** stale status is
a low-cost freshness signal so future readers know to check the cited code;
it is **not** a requirement to rewrite entries after every edit. Missing or
stale knowledge never blocks coding work.

## Decide whether maintenance is needed

| Situation | Default action |
|---|---|
| Small bug fix, narrow option/flag tweak, internal refactor, comment edit, formatting, or test-only change | **Skip KB maintenance.** Finish the code task; optionally mention stale entry IDs from `rwiki status` to the user. Never burn turns just to keep `rwiki verify --strict` at 100% fresh. |
| Substantive semantic change (new/removed module, breaking architecture/contract/invariant change, changed CLI/API contract, or core workflow change) whose entry is now actively misleading | Consider a **narrow, targeted update** of only the directly affected entry (typically 1–2 entries) if scope is small, or offer to update it when reporting completion. Do **not** sweep indirectly stale entries whose prose is still accurate. |
| User explicitly asks to refresh/update/sync knowledge, or a release/audit workflow requires 100% freshness | Update the requested stale entries cleanly using the procedure below. |
| Multi-entry refresh, full knowledge generation, or invoking `rwiki generate` / `rwiki update` | **Require explicit user authorization or a pre-configured budget.** Never start unprompted multi-entry maintenance or paid generation runs. |

## Targeted update procedure (when authorized or warranted)

1. `rwiki status` (or `rwiki plan` for task briefs). Entries made stale by
   uncommitted changes are named on its `work tree:` line. Compare each stale
   entry's changed sources with the files you actually changed; ignore entries
   made stale by unrelated work.
2. For each directly affected entry that actually needs an update:
   - `rwiki sources <id> --diff` to see what changed in its evidence (one
     diff per file, since the commit the entry was written at; add
     `--budget -1` when it reports diffs left out for the budget). Source
     states: `changed` and `missing` need checking against the diff; `moved`
     means the cited lines are unchanged at the range after `now at`, so only
     the citation's range changes; `ok` and `in_place` need nothing;
   - `rwiki read <id> --editable > /tmp/<id-with-dashes>.md` to get the
     entry file (header and body) to edit, outside the repository. It has a
     `sources:` block only for evidence the body does not cite; `schema` and
     `managed` are kept by RepoWiki whatever the file says;
   - rewrite only the parts that are no longer true, keep the id, kind and
     still-valid citations, update line ranges that moved. Citations in the
     body are the entry's evidence: change them there, and keep `sources:` in
     the header only for evidence the body does not cite;
   - `rwiki submit /tmp/<file>.md --by agent:example --dry-run` checks the
     entry without publishing; drop `--dry-run` to publish (replace `example`
     with your agent's name). Submitting records the current hashes of
     everything the entry cites; it reports `updated`.
3. Only create a new entry (`module`, `workflow`, `invariant`) when the user
   asks or when you introduced a major new subsystem that would otherwise be
   invisible in `rwiki overview` (see `entry-format.md`).

An entry with `managed: false` is curated by a person. Do not replace it
without the user's agreement (`--force`); suggest the change instead.

## Recording lessons (sparingly)

When the user asks — or when you verified a high-leverage, non-obvious
pitfall (a subtle ordering invariant, race condition, or environment quirk)
that would otherwise repeatedly mislead future sessions — record it:

```bash
rwiki submit - --by agent:example <<'EOF'
---
kind: lesson
title: Store publications must hold the txn lock while recovering
summary: Recover() and Publish() share the .txn lock; calling recover without it races with a concurrent publisher.
basis: source
---
Evidence: `internal/store/store.go:150-170` ...
EOF
```

Replace `agent:example` with your own agent name before running it; the
literal `agent:example` is safe to paste. The paths above (`internal/store/...`)
are examples from RepoWiki's own repository: cite the project you are in, at
line ranges that exist there.

Record facts you verified, with citations; never record guesses or routine
per-edit trivia.

## Automatic updates and git hooks

Git hooks default to **lazy mode** (`rwiki hooks install`, equivalent to
`--mode lazy`): they only journal changed paths locally with zero model
calls and zero spend, leaving freshness detection cheap and updates on
demand. Auto-updating from hooks (`rwiki hooks install --mode auto`) is
strictly opt-in.

Plain `rwiki update` refreshes and extends entries that already exist; it
does not create entries the plan reports as missing. For those, run
`rwiki update --create` or `rwiki generate` (or write them yourself from
`rwiki plan --json`). Both need a configured executor (a model endpoint or
a headless agent) only when they have work; with nothing to do, `update` exits
0. Never run `rwiki update` or `rwiki generate` without the user's explicit
request or a pre-configured budget/automation setting.

Check the plan first: `rwiki plan --json` lists what is missing (`create`)
and what is stale or drifted (`refresh`, `extend`). `plan --all` additionally
lists curated entries that need attention; those are never rewritten
automatically.
