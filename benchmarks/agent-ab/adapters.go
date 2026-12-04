package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type agentMode int

const (
	modeQuestion agentMode = iota // read-only / plan mode
	modeChange                    // workspace-write
)

func (m agentMode) String() string {
	if m == modeChange {
		return "change"
	}
	return "question"
}

func parseAgentMode(s string) (agentMode, error) {
	switch s {
	case "question":
		return modeQuestion, nil
	case "change":
		return modeChange, nil
	}
	return modeQuestion, fmt.Errorf("unknown mode %q", s)
}

// invocation is everything an adapter needs to build a command line.
type invocation struct {
	Binary          string
	Workspace       string
	Prompt          string
	LastMessagePath string
	Model           string
	Thinking        string
	Mode            agentMode
}

// agentOutput is the normalised result of one agent run. Every field is
// nullable on purpose: an unreported number stays nil, never zero.
type agentOutput struct {
	answer     string
	input      *int64
	output     *int64
	cached     *int64
	requests   *int64
	toolCalls  *int64
	filesRead  *[]string
	rwikiCalls *[]string
	skillReads *[]string
}

type fileCopy struct {
	Src  string
	Dst  string
	Mode os.FileMode
}

type authCommand struct {
	Label    string
	Argv     []string
	RealEnv  bool   // true: run with the user's real environment (export only)
	StdoutTo string // optional 0600 file path to capture stdout without logging secrets
}

type authPlan struct {
	Files    []fileCopy
	Commands []authCommand
	Notes    []string
	Err      error
}

// adapter turns a prompt into a headless command and parses its output.
type adapter interface {
	Name() string
	// Notes documents what was verified and what is UNVERIFIED.
	Notes() []string
	// Argv builds the command line. A binary that cannot function must
	// return an error rather than a guessed command.
	Argv(inv invocation) ([]string, error)
	// Parse extracts the answer and reported usage from stdout.
	Parse(stdout []byte) (agentOutput, error)
	// Auth copies the minimum credentials/config into the isolated run dir,
	// so an isolated HOME still authenticates but the run cannot write the
	// user's real configuration.
	Auth(realHome, runDir string) authPlan
	// EnvFor adds the agent-specific environment for the isolated run.
	EnvFor(p envPaths) map[string]string
}

func newAdapter(name string) (adapter, error) {
	switch name {
	case "omp":
		return ompAdapter{}, nil
	case "codex":
		return codexAdapter{}, nil
	case "claude":
		return stubAdapter{name: "claude", reason: "claude adapter is not implemented: `claude --output-format json` is not installed on this machine, so its JSON shape could not be verified offline. Add it in adapters.go once a machine with Claude Code is available."}, nil
	case "opencode":
		return stubAdapter{name: "opencode", reason: "opencode adapter is not implemented: `opencode run --help` documents only \"format: json (raw JSON events)\" without an event schema, so parsing it would be guessing. Add it in adapters.go once its JSON events are documented."}, nil
	}
	return nil, fmt.Errorf("unknown agent %q (known: omp, codex, claude, opencode)", name)
}

// stubAdapter is an explicit, failing placeholder -- never a silent fallback.
type stubAdapter struct {
	name   string
	reason string
}

func (s stubAdapter) Name() string { return s.name }
func (s stubAdapter) Notes() []string {
	return []string{"UNVERIFIED: " + s.reason}
}
func (s stubAdapter) Argv(inv invocation) ([]string, error) { return nil, fmt.Errorf("%s", s.reason) }
func (s stubAdapter) Parse([]byte) (agentOutput, error) {
	return agentOutput{}, fmt.Errorf("%s", s.reason)
}
func (s stubAdapter) Auth(realHome, runDir string) authPlan {
	return authPlan{Err: fmt.Errorf("%s", s.reason)}
}
func (s stubAdapter) EnvFor(p envPaths) map[string]string { return nil }

// ---- omp ----

type ompAdapter struct{}

func (ompAdapter) Name() string { return "omp" }

func (ompAdapter) Notes() []string {
	return []string{
		"omp: headless is `-p` with `--mode json` (verified in `omp --help`); the JSON event stream (message_end/agent_end lines, usage {input,output,cacheRead,cacheWrite}) was verified by reading the installed package source (pi-coding-agent/src/modes/print-mode.ts, pi-catalog/src/types.ts).",
		"omp: credentials are exported/imported with `omp auth export|import`, documented in `omp auth --help`; whether `omp auth import` under an isolated HOME writes only inside that HOME is UNVERIFIED offline.",
		"omp: user config `~/.omp/agent/config.yml` and `models.yml` are copied read-only into the isolated HOME so configured providers resolve; UNVERIFIED for future config layouts.",
		"omp: question mode restricts builtin tools to --no-tools --tools=read,glob,grep,bash (bash is needed so condition B can invoke rwiki via the installed Skill; find is omitted because it requires a judge model) and verifies the git work tree remains clean afterwards; omp has no OS sandbox, so this is a tool restriction + post-run check, not a kernel sandbox.",
	}
}

func (ompAdapter) Argv(inv invocation) ([]string, error) {
	// --no-tools restricts OMP strictly to the explicit --tools list (no MCP,
	// LSP, extensions, or memory) while keeping Skills discovery enabled so
	// Condition B can discover the installed rwiki skill naturally. Both A and
	// B receive bash so B can invoke the rwiki CLI; question runs verify the
	// git work tree remains clean afterwards.
	argv := []string{
		inv.Binary, "-p", "--mode", "json", "--no-session",
		"--no-tools", "--no-rules", "--no-judge", "--no-spotlight", "--no-pty",
		"--cwd", inv.Workspace,
	}
	if inv.Mode == modeQuestion {
		argv = append(argv, "--tools=read,glob,grep,bash")
	} else {
		argv = append(argv, "--tools=read,edit,write,glob,grep,bash", "--auto-approve")
	}
	if inv.Model != "" {
		argv = append(argv, "--model", inv.Model)
	}
	if inv.Thinking != "" {
		argv = append(argv, "--thinking", inv.Thinking)
	}
	argv = append(argv, inv.Prompt)
	return argv, nil
}

func (ompAdapter) EnvFor(p envPaths) map[string]string { return nil }

func (ompAdapter) Auth(realHome, runDir string) authPlan {
	plan := authPlan{}
	add := func(src, dst string, mode os.FileMode) {
		if _, err := os.Stat(src); err == nil {
			plan.Files = append(plan.Files, fileCopy{Src: src, Dst: dst, Mode: mode})
		}
	}
	agentDir := filepath.Join(realHome, ".omp", "agent")
	dstDir := filepath.Join(runDir, "home", ".omp", "agent")
	add(filepath.Join(agentDir, "config.yml"), filepath.Join(dstDir, "config.yml"), 0o600)
	add(filepath.Join(agentDir, "models.yml"), filepath.Join(dstDir, "models.yml"), 0o600)
	exportPath := filepath.Join(runDir, "omp-auth.json")
	plan.Commands = []authCommand{
		{Label: "export omp credentials from the real HOME", Argv: []string{"omp", "auth", "export"}, RealEnv: true, StdoutTo: exportPath},
		{Label: "import omp credentials into the isolated HOME", Argv: []string{"omp", "auth", "import", exportPath}},
	}
	plan.Notes = []string{"omp auth export reads the user's encrypted credential store; the temporary export file is deleted with the run directory."}
	return plan
}

func (ompAdapter) Parse(stdout []byte) (agentOutput, error) {
	out := agentOutput{}
	var inSum, outSum, cacheSum int64
	var inputOK, outputOK, cacheOK bool
	var requests int64
	var tools int64
	files := map[string]bool{}
	var rwikiCalls []string
	skillReads := map[string]bool{}
	var lastText string
	sc := bufio.NewScanner(bytes.NewReader(stdout))
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var ev struct {
			Type    string          `json:"type"`
			Message json.RawMessage `json:"message"`
		}
		if err := json.Unmarshal(line, &ev); err != nil {
			// Not JSONL event stream? Ignore unstructured diagnostics.
			continue
		}
		if ev.Type != "message_end" && ev.Type != "agent_end" {
			continue
		}
		if ev.Message != nil {
			if m, ok := parseOmpMessage(ev.Message); ok {
				requests++
				mergeUsage(m, &inSum, &outSum, &cacheSum, &inputOK, &outputOK, &cacheOK)
				tools += int64(len(m.ToolCalls))
				for _, tc := range m.ToolCalls {
					switch lowName(tc.Name) {
					case "read":
						if p := stringArg(tc.Arguments, "path", "file_path", "filePath"); p != "" {
							files[p] = true
							if strings.HasPrefix(p, "skill://") || strings.Contains(p, "skills/rwiki") || strings.HasSuffix(p, "/SKILL.md") {
								skillReads[p] = true
							}
						}
					case "bash":
						if cmd := stringArg(tc.Arguments, "command", "cmd"); cmd != "" {
							if sub := extractRwikiCall(cmd); sub != "" {
								rwikiCalls = append(rwikiCalls, sub)
							}
						}
					}
				}
				if text := strings.TrimSpace(m.Text()); text != "" {
					lastText = text
				}
			}
		}
		if ev.Type == "agent_end" {
			// agent_end also carries the whole conversation; message_end was
			// counted already, so only use it as a text fallback.
			var ae struct {
				Messages []json.RawMessage `json:"messages"`
			}
			if err := json.Unmarshal(line, &ae); err == nil {
				for _, raw := range ae.Messages {
					if m, ok := parseOmpMessage(raw); ok {
						if text := strings.TrimSpace(m.Text()); text != "" {
							lastText = text
						}
					}
				}
			}
		}
	}
	if err := sc.Err(); err != nil {
		return out, err
	}
	out.answer = lastText
	if requests > 0 {
		req := requests
		out.requests = &req
	}
	if tools > 0 {
		tc := tools
		out.toolCalls = &tc
	}
	if inputOK {
		in := inSum
		out.input = &in
	}
	if outputOK {
		o := outSum
		out.output = &o
	}
	if cacheOK {
		c := cacheSum
		out.cached = &c
	}
	if len(files) > 0 {
		list := sortedKeys(files)
		out.filesRead = &list
	}
	if len(rwikiCalls) > 0 {
		list := append([]string(nil), rwikiCalls...)
		out.rwikiCalls = &list
	}
	if len(skillReads) > 0 {
		list := sortedKeys(skillReads)
		out.skillReads = &list
	}
	return out, nil
}

// extractRwikiCall detects an actual `rwiki` CLI invocation in command
// position inside a shell command string (e.g., `rwiki status`, `cd repo &&
// RWIKI_HOME=/tmp rwiki search foo`), ignoring occurrences inside arguments or
// strings of other commands (e.g., `grep rwiki ...`, `perl -pe 's/a/rwiki/'`,
// `go test ./cmd/rwiki`).
func extractRwikiCall(cmd string) string {
	tokens := splitShellTokens(cmd)
	atCmdPos := true
	skipNext := false
	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		if isShellSeparator(tok) {
			atCmdPos = true
			skipNext = false
			continue
		}
		if !atCmdPos {
			continue
		}
		if skipNext {
			skipNext = false
			continue
		}
		// Leading subshell/grouping prefix.
		tok = strings.TrimLeft(tok, "(")
		if tok == "" {
			continue
		}
		// Environment variable assignment (e.g. RWIKI_HOME=/tmp) stays in command position.
		if isEnvAssign(tok) {
			continue
		}
		// Common transparent wrappers keep the wrapped binary in command position.
		switch tok {
		case "env", "command", "exec", "time", "nohup":
			continue
		case "timeout":
			skipNext = true
			continue
		}
		// A quoted token is only treated as command position if it literally invokes rwiki.
		clean := unquoteShellToken(tok)
		if clean == "rwiki" || (strings.HasSuffix(clean, "/rwiki") && !strings.HasPrefix(clean, "-")) {
			var parts []string
			for j := i; j < len(tokens) && len(parts) < 3; j++ {
				if isShellSeparator(tokens[j]) {
					break
				}
				if j > i && (strings.HasPrefix(tokens[j], ">") || strings.HasPrefix(tokens[j], "<") || strings.HasPrefix(tokens[j], "2>")) {
					break
				}
				parts = append(parts, tokens[j])
			}
			return strings.Join(parts, " ")
		}
		atCmdPos = false
	}
	return ""
}

func splitShellTokens(cmd string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	inSingle, inDouble := false, false
	for i := 0; i < len(cmd); i++ {
		ch := cmd[i]
		if inSingle {
			cur.WriteByte(ch)
			if ch == '\'' {
				inSingle = false
			}
			continue
		}
		if inDouble {
			cur.WriteByte(ch)
			if ch == '\\' && i+1 < len(cmd) {
				i++
				cur.WriteByte(cmd[i])
				continue
			}
			if ch == '"' {
				inDouble = false
			}
			continue
		}
		switch ch {
		case '\'':
			inSingle = true
			cur.WriteByte(ch)
		case '"':
			inDouble = true
			cur.WriteByte(ch)
		case ' ', '\t', '\r':
			flush()
		case '\n', ';':
			flush()
			out = append(out, ";")
		case '&', '|':
			flush()
			if i+1 < len(cmd) && cmd[i+1] == ch {
				out = append(out, cmd[i:i+2])
				i++
			} else {
				out = append(out, string(ch))
			}
		default:
			cur.WriteByte(ch)
		}
	}
	flush()
	return out
}

func isShellSeparator(tok string) bool {
	return tok == ";" || tok == "&&" || tok == "||" || tok == "|" || tok == "&"
}

func isEnvAssign(tok string) bool {
	eq := strings.IndexByte(tok, '=')
	if eq <= 0 {
		return false
	}
	for i := 0; i < eq; i++ {
		c := tok[i]
		if !(c == '_' || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (i > 0 && c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

func unquoteShellToken(tok string) string {
	if len(tok) >= 2 && ((tok[0] == '"' && tok[len(tok)-1] == '"') || (tok[0] == '\'' && tok[len(tok)-1] == '\'')) {
		return tok[1 : len(tok)-1]
	}
	return tok
}

type ompMessage struct {
	Role    string `json:"role"`
	Content []struct {
		Type      string          `json:"type"`
		Text      string          `json:"text"`
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	} `json:"content"`
	Usage struct {
		Input      *float64 `json:"input"`
		Output     *float64 `json:"output"`
		CacheRead  *float64 `json:"cacheRead"`
		CacheWrite *float64 `json:"cacheWrite"`
	} `json:"usage"`
	ToolCalls []ompToolCall `json:"toolCalls"`
}

type ompToolCall struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

func parseOmpMessage(raw json.RawMessage) (ompMessage, bool) {
	var m ompMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return m, false
	}
	if m.Role != "assistant" {
		return m, false
	}
	// Some session formats carry tool calls in content blocks instead of a
	// separate field; normalise both.
	for _, c := range m.Content {
		if c.Type == "toolCall" || c.Type == "tool_call" {
			m.ToolCalls = append(m.ToolCalls, ompToolCall{Name: c.Name, Arguments: c.Arguments})
		}
	}
	return m, true
}

func (m ompMessage) Text() string {
	var b strings.Builder
	for _, c := range m.Content {
		if c.Type == "text" {
			if b.Len() > 0 {
				b.WriteString("\n")
			}
			b.WriteString(c.Text)
		}
	}
	return b.String()
}

func mergeUsage(m ompMessage, in, out, cache *int64, inOK, outOK, cacheOK *bool) {
	add := func(v *float64, dst *int64, ok *bool) {
		if v == nil {
			return
		}
		*dst += int64(*v)
		*ok = true
	}
	add(m.Usage.Input, in, inOK)
	add(m.Usage.Output, out, outOK)
	add(m.Usage.CacheRead, cache, cacheOK)
}

// ---- codex ----

type codexAdapter struct{}

func (codexAdapter) Name() string { return "codex" }

func (codexAdapter) Notes() []string {
	return []string{
		"codex: `codex exec --help` verifies `--json` (JSONL events), `--output-last-message`, `-C/--cd`, `-s/--sandbox read-only|workspace-write`, `--ephemeral`; the concrete event names (item.completed with item.type agent_message, turn.completed.usage.input_tokens/cached_input_tokens/output_tokens) are NOT documented in --help: UNVERIFIED until the first authorized real run.",
		"codex: CODEX_HOME supplies both auth and config; `--ignore-user-config` help states auth still uses CODEX_HOME, so auth.json and config.toml are copied into an isolated CODEX_HOME. This copy is documented but the exact set of files a future codex needs is UNVERIFIED.",
		"codex: files read are only reported when an event exposes a path; shell command text is not guessed into paths, so files_read may be null.",
	}
}

func (codexAdapter) Argv(inv invocation) ([]string, error) {
	sandbox := "read-only"
	if inv.Mode == modeChange {
		sandbox = "workspace-write"
	}
	argv := []string{
		inv.Binary, "exec", "--json", "--ephemeral", "--skip-git-repo-check",
		"-C", inv.Workspace, "-s", sandbox,
		"-c", `approval_policy="never"`,
		"--output-last-message", inv.LastMessagePath,
	}
	if inv.Model != "" {
		argv = append(argv, "-m", inv.Model)
	}
	if inv.Thinking != "" {
		argv = append(argv, "-c", fmt.Sprintf(`model_reasoning_effort=%q`, inv.Thinking))
	}
	argv = append(argv, "--", inv.Prompt)
	return argv, nil
}

func (codexAdapter) EnvFor(p envPaths) map[string]string {
	return map[string]string{"CODEX_HOME": p.CodexHome}
}

func (codexAdapter) Auth(realHome, runDir string) authPlan {
	plan := authPlan{}
	codexHome := filepath.Join(realHome, ".codex")
	dst := filepath.Join(runDir, "codex-home")
	for _, name := range []string{"auth.json", "config.toml"} {
		src := filepath.Join(codexHome, name)
		if _, err := os.Stat(src); err == nil {
			plan.Files = append(plan.Files, fileCopy{Src: src, Dst: filepath.Join(dst, name), Mode: 0o600})
		}
	}
	plan.Notes = []string{"codex auth.json and config.toml are copied into the isolated CODEX_HOME; the user's real ~/.codex is never writable by the agent."}
	return plan
}

func (codexAdapter) Parse(stdout []byte) (agentOutput, error) {
	out := agentOutput{}
	var inSum, outSum, cacheSum int64
	var inputOK, outputOK, cacheOK bool
	var turns int64
	var tools int64
	files := map[string]bool{}
	var answer strings.Builder
	sc := bufio.NewScanner(bytes.NewReader(stdout))
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var ev codexEvent
		if err := json.Unmarshal(line, &ev); err != nil {
			continue
		}
		switch ev.Type {
		case "turn.completed":
			turns++
			addFloat(ev.Usage.InputTokens, &inSum, &inputOK)
			addFloat(ev.Usage.OutputTokens, &outSum, &outputOK)
			addFloat(ev.Usage.CachedInputTokens, &cacheSum, &cacheOK)
		case "item.completed", "item.started":
			if ev.Item == nil {
				continue
			}
			switch ev.Item.Type {
			case "agent_message":
				if strings.TrimSpace(ev.Item.Text) != "" {
					if answer.Len() > 0 {
						answer.WriteString("\n")
					}
					answer.WriteString(ev.Item.Text)
				}
			case "reasoning":
				continue
			default:
				tools++
				if p := stringArg(ev.Item.Arguments, "path", "file_path", "filePath"); p != "" {
					files[p] = true
				}
				if ev.Item.Type == "file_read" || ev.Item.Type == "read_file" {
					if ev.Item.Path != "" {
						files[ev.Item.Path] = true
					}
				}
			}
		}
	}
	if err := sc.Err(); err != nil {
		return out, err
	}
	out.answer = strings.TrimSpace(answer.String())
	if turns > 0 {
		t := turns
		out.requests = &t
	}
	if tools > 0 {
		t := tools
		out.toolCalls = &t
	}
	if inputOK {
		v := inSum
		out.input = &v
	}
	if outputOK {
		v := outSum
		out.output = &v
	}
	if cacheOK {
		v := cacheSum
		out.cached = &v
	}
	if len(files) > 0 {
		list := sortedKeys(files)
		out.filesRead = &list
	}
	return out, nil
}

type codexEvent struct {
	Type string `json:"type"`
	Item *struct {
		Type      string          `json:"type"`
		Text      string          `json:"text"`
		Path      string          `json:"path"`
		Arguments json.RawMessage `json:"arguments"`
	} `json:"item"`
	Usage struct {
		InputTokens       *float64 `json:"input_tokens"`
		CachedInputTokens *float64 `json:"cached_input_tokens"`
		OutputTokens      *float64 `json:"output_tokens"`
	} `json:"usage"`
}

func addFloat(v *float64, dst *int64, ok *bool) {
	if v == nil {
		return
	}
	*dst += int64(*v)
	*ok = true
}

// stringArg reads the first present string field from a JSON argument object.
func stringArg(raw json.RawMessage, names ...string) string {
	if len(raw) == 0 {
		return ""
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return ""
	}
	for _, n := range names {
		if v, ok := m[n].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

func lowName(s string) string { return strings.ToLower(s) }

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
