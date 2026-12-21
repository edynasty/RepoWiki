// Package cli implements the rwiki command line (RepoWiki): argument parsing,
// human and JSON renderings of engine results, and the exit-code contract.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/edynasty/RepoWiki/internal/engine"
	"github.com/edynasty/RepoWiki/internal/observe"
)

// Version is set at build time (-ldflags "-X .../cli.Version=v0.1.0").
var Version = "dev"

// Exit codes. They are part of the CLI contract (docs/CLI.md).
const (
	ExitOK             = 0
	ExitFailure        = 1 // operation failed, validation failed, verify found errors
	ExitUsage          = 2 // bad arguments
	ExitNotInitialized = 3
	ExitNotFound       = 4
	ExitStale          = 5 // verify --strict found stale knowledge
	ExitBusy           = 6
	ExitExecutor       = 7 // model/agent executor failed or budget exhausted
)

// Env is the process environment a command runs in.
type Env struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
	// Dir is the working directory (-C overrides it).
	Dir string
	// JSON selects machine-readable output.
	JSON  bool
	JSONL bool
}

type command struct {
	name    string
	args    string
	summary string
	run     func(ctx context.Context, env *Env, args []string) error
	hidden  bool
}

var commands []command

func init() {
	commands = []command{
		{name: "init", args: "[--language TAG] [--private]", summary: "set up RepoWiki in this project", run: cmdInit},
		{name: "status", args: "", summary: "knowledge health: freshness, problems, what needs work", run: cmdStatus},
		{name: "overview", args: "[--budget N]", summary: "L1: project summary and knowledge catalog", run: cmdOverview},
		{name: "search", args: "<query> [--kind K] [--path P] [--limit N] [--budget N]", summary: "L2: find knowledge for a task, a topic or a path", run: cmdSearch},
		{name: "read", args: "<id>[#section] [--toc] [--budget N] [--editable]", summary: "L3: read an entry or one section", run: cmdRead},
		{name: "sources", args: "<id> [--show] [--diff] [--budget N]", summary: "L4: evidence behind an entry and whether it changed", run: cmdSources},
		{name: "plan", args: "[--all]", summary: "knowledge work to do: missing, stale and drifted entries", run: cmdPlan},
		{name: "submit", args: "<file|->... [--by WHO] [--curated] [--force] [--confirmed] [--dry-run]", summary: "validate, stamp and publish entries written by an agent or a person", run: cmdSubmit},
		{name: "delete", args: "<id>... [--force]", summary: "remove entries", run: cmdDelete},
		{name: "verify", args: "[<id>...] [--strict]", summary: "check entries, citations and evidence (CI friendly)", run: cmdVerify},
		{name: "generate", args: "[--executor E] [--model M] [--reasoning-effort L] [--max-requests N] [--max-tokens N] [--only IDS] [--max-tasks N] [--concurrency N] [--output auto|plain|json|jsonl] [--dry-run]", summary: "write the planned knowledge with a model or a coding agent", run: cmdGenerate},
		{name: "update", args: "[--create] [--executor E] [--model M] [--reasoning-effort L] [--max-requests N] [--max-tokens N] [--only IDS] [--concurrency N] [--output auto|plain|json|jsonl] [--dry-run]", summary: "refresh stale and drifted entries (and missing ones with --create)", run: cmdUpdate},
		{name: "runs", args: "list|show|watch [latest|RUN_ID]", summary: "inspect or watch recorded generate/update runs (read-only)", run: cmdRuns},
		{name: "progress", args: "", summary: "live progressive catalog and generation progress snapshot (read-only)", run: cmdProgress},
		{name: "logs", args: "[--run ID] [--task ID] [--worker W] [--type PREFIX] [--follow]", summary: "view redacted runtime event logs for a run (read-only)", run: cmdLogs},
		{name: "hooks", args: "install|uninstall|status|trigger [--mode lazy|auto] [--branches B]", summary: "git hooks that record changes and run branch-scoped updates", run: cmdHooks},
		{name: "sync", args: "[status|pull|push|test|config|migrate-check|history|preview] [--dry-run]", summary: "synchronize Wiki across Git branches or external repos and preview branch diffs", run: cmdSync},
		{name: "git", args: "setup-merge|status [--uninstall]", summary: "configure the RepoWiki Git merge driver and inspect Wiki Git status", run: cmdGit},
		{name: "merge-resolve", args: "[--apply-path P --file F]", summary: "resolve AI-managed Wiki merge conflicts and inspect human-authored conflicts", run: cmdMergeResolve},
		{name: "merge-driver", args: "<base> <ours> <theirs> <path>", summary: "run by git for merge=rwiki", run: cmdMergeDriver, hidden: true},
		{name: "skills", args: "install|uninstall|status [--agent A] [--project]", summary: "install the RepoWiki skill for coding agents", run: cmdSkills},
		{name: "workspace", args: "init|add|remove|status|search ...", summary: "multi-repository workspaces", run: cmdWorkspace},
		{name: "export", args: "--to DIR [--format markdown|json]", summary: "export knowledge for publishing or other tools", run: cmdExport},
		{name: "config", args: "[show|path|init]", summary: "user configuration: executor profiles, budgets, agent CLIs", run: cmdConfig},
		{name: "explain-path", args: "<path>...", summary: "diagnose whether a path is allowed or excluded and which ignore rule matched", run: cmdExplainPath},
		{name: "doctor", args: "", summary: "diagnose the installation and this project", run: cmdDoctor},
		{name: "version", args: "", summary: "print the version", run: cmdVersion},
		{name: "help", args: "[command|topic]", summary: "show help", run: cmdHelp},
		{name: "hook", args: "<event> [args]", summary: "run by git hooks", run: cmdHookEvent, hidden: true},
	}
}

// Main runs the CLI and returns the exit code.
func Main(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stderr, "rwiki:", err)
		return ExitFailure
	}
	env := &Env{Stdin: stdin, Stdout: stdout, Stderr: stderr, Dir: wd}
	// Global flags before the command.
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		switch a := args[0]; {
		case a == "--json":
			env.JSON = true
			args = args[1:]
		case a == "-C" && len(args) > 1:
			env.Dir = args[1]
			args = args[2:]
		case a == "-C", a == "-C=":
			return report(env, usagef("-C needs a directory"))
		case strings.HasPrefix(a, "-C="), strings.HasPrefix(a, "--dir="):
			env.Dir = a[strings.Index(a, "=")+1:]
			args = args[1:]
		case a == "-h" || a == "--help":
			args = []string{"help"}
		case a == "--version":
			args = []string{"version"}
		default:
			// Dispatch failures go through the same formatter as commands, so
			// --json keeps a machine-readable error on stdout.
			return report(env, usagef("unknown global flag %s", a))
		}
	}
	if len(args) == 0 {
		printUsage(stdout)
		return ExitOK
	}
	name, rest := args[0], args[1:]
	for _, c := range commands {
		if c.name == name {
			// --json is accepted after the command too.
			rest = extractBool(rest, "--json", &env.JSON)
			if err := c.run(ctx, env, rest); err != nil {
				return report(env, err)
			}
			return ExitOK
		}
	}
	return report(env, usagef("unknown command %q (see: rwiki help)", name))
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "RepoWiki - repository knowledge for coding agents")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage: rwiki [--json] [-C DIR] <command> [arguments]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Commands:")
	for _, c := range commands {
		if !c.hidden {
			fmt.Fprintf(w, "  %-10s %s\n", c.name, c.summary)
		}
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Progressive loading: overview -> search -> read -> sources; source files stay the final authority.")
	fmt.Fprintln(w, "Run 'rwiki help <command>' for details, 'rwiki help entry' for the entry format.")
}

// usageError is a bad-arguments error.
type usageError struct{ msg string }

func (u usageError) Error() string { return u.msg }

func usagef(format string, a ...any) error { return usageError{fmt.Sprintf(format, a...)} }

// exitError carries a specific exit code without an error message (the
// command already printed its result).
type exitError struct{ code int }

func (e exitError) Error() string { return "exit " + strconv.Itoa(e.code) }

func report(env *Env, err error) int {
	var he helpError
	if errors.As(err, &he) {
		if env.JSONL {
			return writeOutput(env, map[string]string{"type": "help", "text": he.text})
		}
		fmt.Fprint(env.Stdout, he.text)
		return ExitOK
	}
	var ee exitError
	if errors.As(err, &ee) {
		return ee.code
	}
	var ue usageError
	code, exit := "", ExitFailure
	hint := ""
	if errors.As(err, &ue) {
		code, exit = "usage", ExitUsage
	} else {
		code = engine.CodeOf(err)
		var e *engine.Error
		if errors.As(err, &e) {
			hint = e.Hint
		}
		switch code {
		case engine.CodeNotInitialized:
			exit = ExitNotInitialized
			if hint == "" {
				hint = "run: rwiki init"
			}
		case engine.CodeNotFound:
			exit = ExitNotFound
		case engine.CodeBusy:
			exit = ExitBusy
		case engine.CodeNoExecutor, engine.CodeExecutor, engine.CodeBudget:
			exit = ExitExecutor
		}
	}
	if env.JSONL {
		if writeOutput(env, observe.SanitizeEvent(observe.Event{SchemaVersion: observe.SchemaVersion, Sequence: 1, Timestamp: time.Now().UTC(), Type: observe.EventRunFailed, Status: "failed", ErrorCode: code, Message: err.Error()})) != ExitOK {
			return ExitFailure
		}
	} else if env.JSON {
		if writeOutput(env, map[string]any{"error": map[string]string{"code": code, "message": err.Error(), "hint": hint}}) != ExitOK {
			return ExitFailure
		}
	}
	message := observe.SanitizeEvent(observe.Event{Message: err.Error()}).Message
	fmt.Fprintf(env.Stderr, "rwiki: %s\n", message)
	if hint != "" {
		fmt.Fprintf(env.Stderr, "hint: %s\n", hint)
	}
	return exit
}

func writeOutput(env *Env, v any) int {
	enc := json.NewEncoder(&outputWriter{Writer: env.Stdout})
	if !env.JSONL {
		enc.SetEscapeHTML(false)
	}
	if !env.JSONL {
		enc.SetIndent("", "  ")
	}
	if err := enc.Encode(v); err != nil {
		fmt.Fprintln(env.Stderr, "rwiki: cannot write structured output:", err)
		return ExitFailure
	}
	return ExitOK
}

func outputResult(env *Env, v any) error {
	if code := writeOutput(env, v); code != ExitOK {
		return exitError{code}
	}
	return nil
}

// Capture the first write failure from renderers that use fmt.* directly.
type outputWriter struct {
	io.Writer
	err error
}

func (w *outputWriter) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	n, err := w.Writer.Write(p)
	if err == nil && n != len(p) {
		err = io.ErrShortWrite
	}
	w.err = err
	return n, err
}

// Select framing before project discovery, config or executor resolution. An
// explicit mode and global --json must agree; conflict errors use JSONL when
// requested, so stdout never mixes document and stream formats.
func selectOutput(env *Env, mode string) (string, error) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if !observe.ValidOutputMode(mode) {
		return "", usagef("--output wants auto, plain, json, or jsonl")
	}
	env.JSONL = mode == observe.OutputJSONL
	if env.JSON && (env.JSONL || mode == observe.OutputPlain) {
		return "", usagef("--json conflicts with --output %s", mode)
	}
	if env.JSON || mode == observe.OutputJSON {
		env.JSON = true
		mode = observe.OutputJSON
	}
	if mode == "" {
		mode = observe.OutputAuto
	}
	return mode, nil
}

func writeJSON(w io.Writer, v any) {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

// output renders v as JSON or with the human renderer.
func output(env *Env, v any, human func(w io.Writer)) {
	if env.JSON {
		writeJSON(env.Stdout, v)
		return
	}
	human(env.Stdout)
}

// flags is a tiny parser that accepts flags anywhere among positionals.
type flags struct {
	name   string
	bools  map[string]*bool
	strs   map[string]*string
	ints   map[string]*int
	lists  map[string]*[]string
	help   map[string]string
	order  []string
	posMin int
	posMax int // -1 = unlimited
}

func newFlags(name string, posMin, posMax int) *flags {
	return &flags{name: name, bools: map[string]*bool{}, strs: map[string]*string{}, ints: map[string]*int{},
		lists: map[string]*[]string{}, help: map[string]string{}, posMin: posMin, posMax: posMax}
}

func (f *flags) Bool(name, help string) *bool {
	v := new(bool)
	f.bools[name], f.help[name] = v, help
	f.order = append(f.order, name)
	return v
}

func (f *flags) String(name, def, help string) *string {
	v := &def
	f.strs[name], f.help[name] = v, help
	f.order = append(f.order, name)
	return v
}

func (f *flags) Int(name string, def int, help string) *int {
	v := &def
	f.ints[name], f.help[name] = v, help
	f.order = append(f.order, name)
	return v
}

func (f *flags) List(name, help string) *[]string {
	v := new([]string)
	f.lists[name], f.help[name] = v, help
	f.order = append(f.order, name)
	return v
}

func (f *flags) Parse(args []string) ([]string, error) {
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if a == "-h" || a == "--help" {
			return nil, f.helpErr()
		}
		if a == "-" || !strings.HasPrefix(a, "-") {
			pos = append(pos, a)
			continue
		}
		name, val, hasVal := strings.Cut(strings.TrimLeft(a, "-"), "=")
		next := func() (string, error) {
			if hasVal {
				return val, nil
			}
			if i+1 >= len(args) {
				return "", usagef("%s: flag --%s needs a value", f.name, name)
			}
			i++
			return args[i], nil
		}
		switch {
		case f.bools[name] != nil:
			if hasVal {
				b, err := strconv.ParseBool(val)
				if err != nil {
					return nil, usagef("%s: --%s: %v", f.name, name, err)
				}
				*f.bools[name] = b
			} else {
				*f.bools[name] = true
			}
		case f.strs[name] != nil:
			v, err := next()
			if err != nil {
				return nil, err
			}
			*f.strs[name] = v
		case f.ints[name] != nil:
			v, err := next()
			if err != nil {
				return nil, err
			}
			n, err := strconv.Atoi(v)
			if err != nil {
				return nil, usagef("%s: --%s wants a number, got %q", f.name, name, v)
			}
			*f.ints[name] = n
		case f.lists[name] != nil:
			v, err := next()
			if err != nil {
				return nil, err
			}
			for _, p := range strings.Split(v, ",") {
				if p = strings.TrimSpace(p); p != "" {
					*f.lists[name] = append(*f.lists[name], p)
				}
			}
		default:
			return nil, usagef("%s: unknown flag %s (see: rwiki help %s)", f.name, a, f.name)
		}
	}
	if len(pos) < f.posMin {
		return nil, usagef("%s: missing argument (see: rwiki help %s)", f.name, f.name)
	}
	if f.posMax >= 0 && len(pos) > f.posMax {
		return nil, usagef("%s: too many arguments: %s", f.name, strings.Join(pos[f.posMax:], " "))
	}
	return pos, nil
}

// On a usage error, still honor the requested framing even if Parse stopped
// before the mode option. Skip known option values as the main parser does.
func (f *flags) outputMode(args []string, mode string, parseErr error) string {
	if parseErr == nil {
		return strings.ToLower(strings.TrimSpace(mode))
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			break
		}
		if !strings.HasPrefix(a, "-") {
			continue
		}
		name, val, inline := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if !inline && (f.strs[name] != nil || f.ints[name] != nil || f.lists[name] != nil) && i+1 < len(args) {
			i++
			val = args[i]
		}
		if name == "output" && val != "" {
			mode = val
		}
	}
	return strings.ToLower(strings.TrimSpace(mode))
}

func (f *flags) usage(w io.Writer) {
	names := append([]string(nil), f.order...)
	sort.Strings(names)
	for _, n := range names {
		arg := ""
		switch {
		case f.strs[n] != nil, f.lists[n] != nil:
			arg = " VALUE"
		case f.ints[n] != nil:
			arg = " N"
		}
		fmt.Fprintf(w, "  --%-22s %s\n", n+arg, f.help[n])
	}
}

func extractBool(args []string, flag string, dst *bool) []string {
	out := args[:0:0]
	for i, a := range args {
		if a == "--" {
			out = append(out, args[i:]...)
			break
		}
		if a == flag {
			*dst = true
			continue
		}
		out = append(out, a)
	}
	return out
}

func openEngine(ctx context.Context, env *Env) (*engine.Engine, error) {
	return engine.Open(ctx, env.Dir)
}

// helpError carries a command's help text; Main prints it and exits 0.
type helpError struct{ text string }

func (h helpError) Error() string { return "help requested" }

func (f *flags) helpErr() error {
	var b strings.Builder
	for _, c := range commands {
		if c.name == f.name {
			fmt.Fprintf(&b, "Usage: rwiki %s %s\n\n%s\n", c.name, c.args, c.summary)
			if d := commandDetails[c.name]; d != "" {
				fmt.Fprintf(&b, "\n%s\n", strings.TrimSpace(d))
			}
		}
	}
	if len(f.order) > 0 {
		b.WriteString("\nFlags:\n")
		var fb strings.Builder
		f.usage(&fb)
		b.WriteString(fb.String())
	}
	b.WriteString("  --json                   machine-readable output\n")
	return helpError{b.String()}
}
