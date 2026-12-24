---
schema: 1
id: cli-interface/dispatch-flags-and-help
kind: interface
title: Dispatcher, Flags, Exit Codes, and Help
summary: Documents the internal/cli dispatcher (`Main`), global flag handling and post-command `--json` extraction, the order-independent `flags` parser and `outputMode` recovery, `selectOutput` framing conflict rules, `outputWriter` short-write capture, `report` exit-code mapping with `observe.SanitizeEvent` redaction, and `cmdHelp` topic dispatch across all 29 registered commands. Read this before modifying CLI routing, adding flags or commands, changing error/output framing, or scripting `rwiki`.
tags:
  - cli
  - dispatch
  - flags
  - exit-codes
  - json
  - jsonl
  - output
  - help
  - redaction
scope:
  - /internal/cli/
sources:
  - path: internal/cli/cli.go
    lines: 25-47
    hash: 6c514156b8b0affe
    anchor: 5865146a60524b2c
  - path: internal/cli/cli.go
    lines: 94-143
    hash: 6c514156b8b0affe
    anchor: dbff716f2f30d4d7
  - path: internal/cli/cli.go
    lines: 145-160
    hash: 6c514156b8b0affe
    anchor: 4097cd42337d8e39
  - path: internal/cli/cli.go
    lines: 59-91
    hash: 6c514156b8b0affe
    anchor: 7ebe40a639d20f04
  - path: internal/cli/cli.go
    lines: 431-484
    hash: 6c514156b8b0affe
    anchor: b4fffeabb1935867
  - path: internal/cli/cli.go
    lines: 307-351
    hash: 6c514156b8b0affe
    anchor: fb10931214743ec3
  - path: internal/cli/cli.go
    lines: 353-427
    hash: 6c514156b8b0affe
    anchor: 815934de9cf2ef3f
  - path: internal/cli/commands_core.go
    lines: 368-434
    hash: ab433d1fc8edbf8b
    anchor: 876a366b5b5d9825
  - path: internal/cli/commands_core.go
    lines: 17-54
    hash: ab433d1fc8edbf8b
    anchor: e7f24220e832e2d4
  - path: internal/cli/commands_core.go
    lines: 190-238
    hash: ab433d1fc8edbf8b
    anchor: c7135cc4f232e675
  - path: internal/cli/commands_core.go
    lines: 240-313
    hash: ab433d1fc8edbf8b
    anchor: 71373d8f1ce64399
  - path: internal/cli/commands_core.go
    lines: 492-500
    hash: ab433d1fc8edbf8b
    anchor: ba095af7be3204bd
  - path: internal/cli/cli.go
    lines: 269-305
    hash: 6c514156b8b0affe
    anchor: a34f9ff2ab6a8110
  - path: internal/cli/cli.go
    lines: 229-267
    hash: 6c514156b8b0affe
    anchor: 873a3cceed8a8c4d
  - path: internal/cli/cli.go
    lines: 162-227
    hash: 6c514156b8b0affe
    anchor: b21ee659a98e7b79
  - path: internal/cli/commands_core.go
    lines: 458-490
    hash: ab433d1fc8edbf8b
    anchor: 48531d0731a58a57
  - path: internal/cli/help.go
    lines: 117-143
    hash: b6750f68d3ca8c30
    anchor: 18f10292191d0102
  - path: internal/cli/help.go
    lines: 11-18
    hash: b6750f68d3ca8c30
    anchor: de3c9278c3256733
  - path: internal/cli/cli.go
    lines: 486-513
    hash: 6c514156b8b0affe
    anchor: fb1a3c4950a0c1a6
  - path: internal/cli/help.go
    lines: 20-66
    hash: b6750f68d3ca8c30
    anchor: 0cb5034414766cbc
  - path: internal/cli/help.go
    lines: 67-115
    hash: b6750f68d3ca8c30
    anchor: 066c2cce10771172
related:
  - cli-interface
  - knowledge-engine/engine-and-retrieval
  - generation-and-runtime/observability-and-run-logs
  - skills-workspace-export/rwiki-skill-and-install
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T055322Z-7d8408
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:06:03Z"
scope_state:
  files: 17
  hash: 22284fcaaacc744a
---

## Dispatch Pipeline and Registered Commands

This entry details the dispatch, parsing, framing, error-reporting, and help internals beneath `cli-interface`. `Main(args, stdin, stdout, stderr)` binds an interrupt-canceling context with `signal.NotifyContext(context.Background(), os.Interrupt)`, resolves `os.Getwd()`, populates `Env` (`Stdin`, `Stdout`, `Stderr`, `Dir`, `JSON`, `JSONL`), consumes global flags, looks up the command in `commands`, extracts trailing `--json`, executes `c.run`, and sends errors through `report` (`internal/cli/cli.go:25-47`, `internal/cli/cli.go:94-143`).

```mermaid
flowchart LR
  Args["argv + stdio"] --> Main["Main (global flags)"]
  Main --> Reg["commands[] (29 entries)"]
  Reg --> Ext["extractBool --json"]
  Ext --> Run["c.run(ctx, env, rest)"]
  Run --> Parse["flags.Parse / outputMode"]
  Parse --> Frame["selectOutput"]
  Run --> Help["cmdHelp -> helpTopics / --help"]
  Run --> Out["output / writeOutput (outputWriter)"]
  Run --> Rep["report (Exit* + SanitizeEvent)"]
```

With no command remaining, `Main` writes the non-hidden command table via `printUsage` and returns `ExitOK`; unknown global flags and unknown command names become `usageError` values routed through `report` so an already-parsed `--json` still produces a structured error on stdout (`internal/cli/cli.go:94-143`, `internal/cli/cli.go:145-160`).

`init()` registers 29 commands in `commands` (27 visible, 2 hidden) (`internal/cli/cli.go:59-91`):

| Group | Registered names (`hidden: true` marked) |
|---|---|
| Core knowledge & lifecycle | `init`, `status`, `overview`, `search`, `read`, `sources`, `plan`, `submit`, `delete`, `verify` |
| Generation & observability | `generate`, `update`, `runs`, `progress`, `logs` |
| Git hooks, sync & merge | `hooks`, `sync`, `git`, `merge-resolve`, `merge-driver` (hidden) |
| Ecosystem, diagnostics & meta | `skills`, `workspace`, `export`, `config`, `explain-path`, `doctor`, `version`, `help`, `hook` (hidden) |

Both `merge-driver` (`<base> <ours> <theirs> <path>`) and `hook` (`<event> [args]`) set `hidden: true`, so `printUsage` omits them while `Main` still dispatches them (`internal/cli/cli.go:59-91`, `internal/cli/cli.go:145-160`).

## Global Flags and `extractBool`

Before the first non-`-` argument, `Main` handles these global flags (`internal/cli/cli.go:94-143`):

- `--json`: sets `env.JSON = true`.
- `-C DIR`: sets `env.Dir = args[1]`; bare `-C` or `-C=` returns `usagef("-C needs a directory")`.
- `-C=DIR`, `--dir=DIR`: sets `env.Dir` to the substring after `=`; unlike `-C=`, an empty `--dir=` value is accepted without a usage error.
- `-h`, `--help`: replaces `args` with `[]string{"help"}`, ending the global-flag loop and discarding any subsequent tokens.
- `--version`: replaces `args` with `[]string{"version"}`, ending the global-flag loop and discarding any subsequent tokens.

After matching a command name, `Main` calls `extractBool(rest, "--json", &env.JSON)` so `--json` works after the command as well (`internal/cli/cli.go:94-143`, `internal/cli/cli.go:431-484`). `extractBool` copies arguments into a new slice, stops at `--` (preserving `--` and everything after it), and drops exact `"--json"` matches while setting `*dst = true`. It does not match `--json=true` or `--json=false`, and it does not track value-taking flags—so a bare `--json` passed as the value of a string flag is stripped before `flags.Parse` runs.

## Order-Independent `flags` Parser

Commands construct a `flags` instance with `newFlags(name, posMin, posMax)` (`posMax = -1` means unlimited) and register typed options via `Bool`, `String`, `Int`, and `List` (`internal/cli/cli.go:307-351`). `Parse` scans arguments in any order relative to positionals (`internal/cli/cli.go:353-427`):

- `--` ends flag parsing and appends all remaining arguments verbatim to `pos`.
- `-h` or `--help` stops parsing immediately and returns `f.helpErr()`.
- Standalone `-` and tokens without a leading `-` are kept as positional arguments (used by `cmdSubmit` to read stdin capped at 4 MiB via `io.LimitReader`, `internal/cli/commands_core.go:368-434`).
- Flag names are extracted with `strings.Cut(strings.TrimLeft(a, "-"), "=")`, so single- and multi-dash prefixes normalize identically and `--flag value` matches `--flag=value`.
- `Bool` defaults to `true`, or parses `=VAL` with `strconv.ParseBool`; `String` stores the value; `Int` parses via `strconv.Atoi`; `List` splits on `,`, trims whitespace, skips empty segments, and appends across repeated occurrences.
- Unknown flags, missing values, invalid booleans/integers, or positional counts outside `[posMin, posMax]` return `usageError`.

When `Parse` returns an error before reaching `--output`, `flags.outputMode(args, mode, parseErr)` re-scans `args` up to `--`, advancing past values of registered `strs`, `ints`, and `lists` flags so a malformed earlier flag does not mask a later `--output` value (ignoring empty values, then lowercasing and trimming) (`internal/cli/cli.go:431-484`).

Core handlers combine these primitives directly: `cmdInit` uses `project.Discover` rather than `openEngine` (`internal/cli/commands_core.go:17-54`), `cmdSearch` accepts repeatable `--kind` via `List` and requires a query or `--path` (`internal/cli/commands_core.go:190-238`), `cmdRead` rejects `--editable` combined with a section anchor, `--toc`, or `--budget` (`internal/cli/commands_core.go:240-313`), and `cmdVersion` calls `newFlags("version", 0, 0)` so `--help` works and stray arguments return `ExitUsage` (`internal/cli/commands_core.go:492-500`).

## Output Framing and Write Capture

`selectOutput(env, mode)` normalizes framing before project discovery, config loading, or executor resolution (`internal/cli/cli.go:269-305`):

1. Trims and lowercases `mode`; rejects unknown values via `observe.ValidOutputMode(mode)` with `usagef("--output wants auto, plain, json, or jsonl")`.
2. Sets `env.JSONL = mode == observe.OutputJSONL` **before** checking conflicts, so conflict errors emit JSONL instead of mixing document and stream formats on stdout.
3. Rejects global `--json` combined with `--output jsonl` or `--output plain` with `usagef("--json conflicts with --output %s", mode)`.
4. Sets `env.JSON = true` and `mode = observe.OutputJSON` when either `env.JSON` or `mode == observe.OutputJSON`; defaults empty `mode` to `observe.OutputAuto`.

`writeOutput` and `outputResult` encode to `env.Stdout` through `outputWriter`, which caches the first write error and converts short writes (`err == nil && n != len(p)`) into `io.ErrShortWrite`, printing `rwiki: cannot write structured output: <err>` to `env.Stderr` and returning `ExitFailure` (`internal/cli/cli.go:229-267`). JSON mode disables HTML escaping and indents with two spaces; JSONL mode omits both settings, emitting compact single-line records. By contrast, `writeJSON` (called by `output` when `env.JSON` is set) encodes directly to `env.Stdout` and discards the encoder error (`internal/cli/cli.go:269-305`).

## Exit Codes and Error Reporting

Constants in `internal/cli/cli.go:25-47` define the exit contract: `ExitOK` (`0`), `ExitFailure` (`1`), `ExitUsage` (`2`), `ExitNotInitialized` (`3`), `ExitNotFound` (`4`), `ExitStale` (`5`), `ExitBusy` (`6`), and `ExitExecutor` (`7`).

`report(env, err)` converts errors into stdout framing, stderr diagnostics, and exit codes (`internal/cli/cli.go:162-227`):

- `helpError`: writes `{"type": "help", "text": he.text}` via `writeOutput` when `env.JSONL` is true; otherwise prints `he.text` to `env.Stdout` (including under `env.JSON`) and returns `ExitOK`.
- `exitError`: returns `ee.code` with no extra output when a command already printed its result—used by `cmdSubmit` for rejected entries under `--json` (`ExitFailure`, `internal/cli/commands_core.go:368-434`) and by `cmdVerify` for `res.Errors > 0` (`ExitFailure`) or `--strict` with stale entries (`ExitStale`, `internal/cli/commands_core.go:458-490`).
- `usageError`: maps to code `"usage"` and `ExitUsage`.
- Other errors: inspect `engine.CodeOf(err)` and `*engine.Error.Hint`, mapping `engine.CodeNotInitialized` to `ExitNotInitialized` (default hint `"run: rwiki init"`), `engine.CodeNotFound` to `ExitNotFound`, `engine.CodeBusy` to `ExitBusy`, and `engine.CodeNoExecutor`, `engine.CodeExecutor`, and `engine.CodeBudget` to `ExitExecutor`; all other codes default to `ExitFailure`. `ExitStale` is never mapped by `report`.

Before returning the exit code, `report` emits `rwiki: <message>` (plus optional `hint: <hint>`) to `env.Stderr`, using `observe.SanitizeEvent(observe.Event{Message: err.Error()}).Message`. In `env.JSONL`, stdout receives a redacted `observe.EventRunFailed` event (`SchemaVersion: observe.SchemaVersion`, `Sequence: 1`, UTC `Timestamp`, `Status: "failed"`, `ErrorCode`, `Message`) passed through `observe.SanitizeEvent`. In `env.JSON`, stdout receives `{"error": {"code": code, "message": err.Error(), "hint": hint}}`—note that unlike the JSONL and stderr error-message paths, the `env.JSON` payload and stderr `hint` are not passed through `observe.SanitizeEvent` (`internal/cli/cli.go:162-227`). A `writeOutput` failure during error emission immediately returns `ExitFailure`.

## Help Dispatch and Embedded Skill Topics

`cmdHelp` handles three forms (`internal/cli/help.go:117-143`):

1. No arguments, `-h`, or `--help`: prints `printUsage(env.Stdout)` followed by `Topics: entry, retrieval, evidence, maintenance, generation` (`topicNames`).
2. Topic lookup in `helpTopics` (`internal/cli/help.go:11-18`): writes `skills.Reference(ref)` directly to `env.Stdout` (ignoring the second return value) for `entry` → `entry-format`, `retrieval` → `retrieval`, `evidence` → `evidence`, `maintenance` → `maintenance`, and `generation` → `generation`.
3. Command lookup across `commands` (including hidden `merge-driver` and `hook`): invokes `c.run(ctx, env, []string{"--help"})`, where `flags.helpErr` formats `Usage: rwiki <name> <args>`, the command summary, optional extended prose from `commandDetails`, alphabetically sorted flags (`--name`, `--name VALUE` for strings/lists, `--name N` for ints), and a trailing `--json` line (`internal/cli/cli.go:431-484`, `internal/cli/cli.go:486-513`).

Thirteen commands define extended prose in `commandDetails`: `search`, `read`, `sources`, `submit`, `verify`, `plan`, and `hooks` (`internal/cli/help.go:20-66`), plus `workspace`, `skills`, `explain-path`, `config`, `runs`, and `logs` (`internal/cli/help.go:67-115`). Any unrecognized argument returns `usagef("help: unknown command or topic %q ...")`.
