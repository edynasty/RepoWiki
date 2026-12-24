package generate

import (
	"bytes"
	"encoding/json"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/observe"
)

// agentParseResult holds structured output extracted from an external agent
// CLI's stdout stream (such as `codex exec --json` or `omp -p --mode json`).
// Any field the CLI does not emit stays zero/empty — never guessed or faked.
type agentParseResult struct {
	Text                  string
	Usage                 llm.Usage
	ObservedModelRequests int
	ObservedToolCalls     int
	ObservedModel         string
	SessionID             string
	Parsed                bool
	UsageKnown            bool
	UsagePartial          bool
	StreamError           string
	ResultError           string
}

// agentStreamCallbacks receives real-time parsed events while an external agent
// CLI runs, without waiting for the subprocess to exit.
type agentStreamCallbacks struct {
	OnEvent func(ev observe.Event)
}

// parseAgentOutput extracts assistant text and post-hoc token usage.
func parseAgentOutput(format string, stdout []byte) (text string, usage llm.Usage, parsed bool) {
	r := parseAgentOutputDetail(format, stdout)
	return r.Text, r.Usage, r.Parsed
}

// parseAgentOutputDetail extracts assistant text, post-hoc token usage,
// observed inner model turns, observed tool calls, and observed model identity
// (when emitted by the CLI).
func parseAgentOutputDetail(format string, stdout []byte) agentParseResult {
	p := newAgentStreamParser(format, llm.RequestScope{}, agentStreamCallbacks{})
	p.FeedReader(bytes.NewReader(stdout))
	return p.Result()
}

// agentStreamParser incrementally parses codex-json, omp-json, and agy-json JSONL streams,
// carefully distinguishing per-turn delta usage from cumulative snapshots so
// tokens are never double-counted.
type agentStreamParser struct {
	format string
	scope  llm.RequestScope
	cb     agentStreamCallbacks

	res           agentParseResult
	answer        strings.Builder
	lastText      string
	agyStepIdx    int
	agyStepActive bool
	agyStepBuf    strings.Builder
	agyPrior      *agyConversation
	agyInitID     string
	agyCompleted  bool
	line          []byte
	readBytes     int
	skipLine      bool
	streamError   string
	turnSeq       int
	activeTurns   map[string]string

	seen          map[string]struct{}
	activeSession string
	sessions      map[string]nativeUsage
	usageKnown    bool
	usagePartial  bool
	mixedModels   bool
}

type nativeUsage struct {
	usage          llm.Usage
	known, partial bool
}

func newAgentStreamParser(format string, scope llm.RequestScope, cb agentStreamCallbacks) *agentStreamParser {
	return &agentStreamParser{
		format: format,
		scope:  scope,
		cb:     cb,
	}
}

const maxAgentStream = 4 * maxAgentOutput

// FeedReader is used by offline callers; os/exec owns the real output pump.
func (p *agentStreamParser) FeedReader(r io.Reader) {
	if _, err := io.Copy(p, r); err != nil {
		p.streamProblem("agent_stream_read")
	}
	p.finishStream()
}

func (p *agentStreamParser) Write(data []byte) (int, error) {
	n := len(data)
	keep := min(n, maxAgentStream-p.readBytes)
	p.readBytes += keep
	data = data[:keep]
	for len(data) != 0 {
		i := bytes.IndexByte(data, '\n')
		if i == -1 {
			i = len(data)
		}
		if !p.skipLine {
			if len(p.line)+i > maxAgentOutput {
				p.streamProblem("agent_line_limit")
				p.line, p.skipLine = nil, true
			} else if len(p.line) == 0 && i < len(data) {
				p.FeedLine(data[:i])
			} else {
				p.line = append(p.line, data[:i]...)
				if i < len(data) {
					p.FeedLine(p.line)
					p.line = p.line[:0]
				}
			}
		}
		if i == len(data) {
			break
		}
		p.skipLine = false
		data = data[i+1:]
	}
	if keep < n {
		p.streamProblem("agent_stream_limit")
		p.line = nil
	}
	return n, nil // drain beyond limits without retaining it
}

func (p *agentStreamParser) finishStream() {
	if len(p.line) > 0 && !p.skipLine {
		p.FeedLine(p.line)
	}
	p.line = nil
}

func (p *agentStreamParser) streamProblem(code string) {
	if p.streamError != "" {
		return
	}
	p.streamError = code
	p.emit(observe.Event{Type: "agent.output.incomplete", Status: "incomplete", ErrorCode: code})
}

func (p *agentStreamParser) turn(kind string) {
	id := p.activeTurns[p.activeSession]
	if id == "" || kind == observe.EventAgentTurnStarted {
		p.turnSeq++
		id = p.scope.RequestID + "-turn-" + strconv.Itoa(p.turnSeq)
	}
	if kind == observe.EventAgentTurnStarted {
		if p.activeTurns == nil {
			p.activeTurns = make(map[string]string)
		}
		p.activeTurns[p.activeSession] = id
	} else {
		delete(p.activeTurns, p.activeSession)
	}
	p.emit(observe.Event{Type: kind, TurnID: id, Status: strings.TrimPrefix(kind, "agent.turn.")})
}

// FeedLine parses one JSONL line and optionally emits real-time observe.Events.
func (p *agentStreamParser) FeedLine(raw []byte) {
	line := bytes.TrimSpace(raw)
	if len(line) == 0 {
		return
	}
	if len(line) > maxAgentOutput {
		p.streamProblem("agent_line_limit")
		return
	}
	switch p.format {
	case "codex-json":
		p.feedCodexLine(line)
	case "omp-json":
		p.feedOMPLine(line)
	case "agy-json":
		p.feedAGYLine(line)
	}
}

// Result finalizes text and reconciled usage (avoiding double-counting when a
// stream emits both per-turn deltas and a final cumulative snapshot).
func (p *agentStreamParser) Result() agentParseResult {
	out := p.res
	out.StreamError = p.streamError
	switch p.format {
	case "codex-json":
		out.Text = strings.TrimSpace(p.answer.String())
	case "omp-json", "agy-json":
		out.Text = strings.TrimSpace(p.lastText)
	}
	out.Usage = p.res.Usage
	out.UsageKnown, out.UsagePartial = p.usageKnown, p.usagePartial || p.streamError != ""
	if p.mixedModels {
		out.ObservedModel = ""
	}
	for _, s := range p.sessions {
		out.UsagePartial = out.UsagePartial || s.partial
		if !s.known {
			continue
		}
		u := &out.Usage
		u.CacheMeasured = (!out.UsageKnown || u.CacheMeasured) && s.usage.CacheMeasured
		u.CacheWriteReported = (!out.UsageKnown || u.CacheWriteReported) && s.usage.CacheWriteReported
		out.UsageKnown = true
		u.PromptTokens += s.usage.PromptTokens
		u.CachedTokens += s.usage.CachedTokens
		u.CacheReadTokens = u.CachedTokens
		u.CacheWriteTokens += s.usage.CacheWriteTokens
		u.CompletionTokens += s.usage.CompletionTokens
		u.ReasoningTokens += s.usage.ReasoningTokens
		u.TotalTokens = u.PromptTokens + u.CompletionTokens
	}
	return out
}

func (p *agentStreamParser) setSession(id string) {
	if id == "" || id == p.activeSession {
		return
	}
	if p.sessions == nil {
		p.sessions = make(map[string]nativeUsage)
	}
	if p.activeSession != "" || p.usageKnown || p.usagePartial {
		p.sessions[p.activeSession] = nativeUsage{p.res.Usage, p.usageKnown, p.usagePartial}
	}
	next := p.sessions[id]
	delete(p.sessions, id)
	p.res.Usage, p.usageKnown, p.usagePartial = next.usage, next.known, next.partial
	p.activeSession, p.res.SessionID = id, id
}

func (p *agentStreamParser) setObservedModel(model string) {
	model = strings.TrimSpace(model)
	if model == "" {
		return
	}
	p.mixedModels = p.mixedModels || p.res.ObservedModel != "" && p.res.ObservedModel != model
	p.res.ObservedModel = model
}

func (p *agentStreamParser) duplicate(kind, id string) bool {
	if id == "" {
		return false
	}
	key := p.activeSession + "\x00" + kind + "\x00" + id
	if _, ok := p.seen[key]; ok {
		return true
	}
	if p.seen == nil {
		p.seen = map[string]struct{}{}
	}
	p.seen[key] = struct{}{}
	return false
}

// The snapshot is a high-water mark on the same ledger as prior increments.
// A regression cannot move the base backwards and replay already counted usage.
func (p *agentStreamParser) snapshot(in, cached, write, out, rsn int, measured, writeReported bool) {
	u := p.res.Usage
	if in < u.PromptTokens || out < u.CompletionTokens {
		return
	}
	if cached > in || (measured && cached < u.CachedTokens) {
		p.usagePartial = true
		measured = false
	}
	if !measured {
		cached = u.CachedTokens
		measured = in == u.PromptTokens && u.CacheMeasured
	}
	p.res.Usage = llm.Usage{
		PromptTokens: in, CompletionTokens: out, TotalTokens: in + out,
		CachedTokens: max(u.CachedTokens, cached), CacheReadTokens: max(u.CacheReadTokens, cached),
		CacheWriteTokens: max(u.CacheWriteTokens, write), ReasoningTokens: max(u.ReasoningTokens, rsn),
		CacheMeasured: measured, CacheWriteReported: writeReported || in == u.PromptTokens && u.CacheWriteReported,
	}
	p.usageKnown = true
}

func (p *agentStreamParser) emit(ev observe.Event) {
	if p.cb.OnEvent == nil {
		return
	}
	ev.InvocationID = p.scope.RequestID
	if ev.TaskID == "" {
		ev.TaskID = p.scope.TaskID
	}
	if ev.WorkerID == "" {
		ev.WorkerID = p.scope.WorkerID
	}
	if ev.SessionID == "" {
		ev.SessionID = observe.SessionLabel(p.res.SessionID)
		if ev.SessionID == "" {
			ev.SessionID = p.scope.SessionID
		}
	}
	if ev.ObservedModel == "" {
		ev.ObservedModel = observe.SafeLabel(p.res.ObservedModel)
	}
	p.cb.OnEvent(ev)
}

func (p *agentStreamParser) emitUsage() {
	if p.cb.OnEvent != nil {
		p.emit(snapshotAgentEvent(p.Result(), observe.Event{Type: observe.EventAgentUsage, Status: "observed"}))
	}
}

func snapshotAgentEvent(r agentParseResult, ev observe.Event) observe.Event {
	ev.Meta = map[string]any{"observed_inner_turns": r.ObservedModelRequests, "usage_partial": r.UsagePartial}
	if !r.UsageKnown {
		return ev
	}
	u := r.Usage
	tel := llm.CacheTelemetryUnmeasured
	if u.CacheMeasured && !r.UsagePartial {
		tel = llm.CacheTelemetryMeasured
	}
	uncached := max(u.PromptTokens-u.CachedTokens, 0)
	ev.Usage = &observe.UsageSnapshot{InputTokens: u.PromptTokens, CachedInputTokens: u.CachedTokens, UncachedInputTokens: uncached, CacheReadTokens: u.CacheReadTokens, CacheWriteTokens: u.CacheWriteTokens, OutputTokens: u.CompletionTokens, ReasoningTokens: u.ReasoningTokens, TotalTokens: u.TotalTokens, TokenMetering: llm.MeteringObserved, Estimated: r.UsagePartial}
	ev.Cache = &observe.CacheSnapshot{Telemetry: tel, CacheRead: u.CacheReadTokens, CacheWrite: u.CacheWriteTokens, Uncached: uncached}
	if tel == llm.CacheTelemetryMeasured && u.PromptTokens > 0 {
		rate := float64(u.CachedTokens) * 100 / float64(u.PromptTokens)
		ev.Cache.HitRate = &rate
	}
	return ev
}

func (p *agentStreamParser) feedCodexLine(line []byte) {
	type codexUsage struct {
		InputTokens              *int `json:"input_tokens"`
		CachedInputTokens        *int `json:"cached_input_tokens"`
		CacheReadInputTokens     *int `json:"cache_read_input_tokens"`
		CacheCreationInputTokens *int `json:"cache_creation_input_tokens"`
		CacheWriteInputTokens    *int `json:"cache_write_input_tokens"`
		OutputTokens             *int `json:"output_tokens"`
		ReasoningOutputTokens    *int `json:"reasoning_output_tokens"`
		ReasoningTokens          *int `json:"reasoning_tokens"`
		Cumulative               bool `json:"cumulative"`
	}
	var ev struct {
		Type     string `json:"type"`
		Model    string `json:"model"`
		ThreadID string `json:"thread_id"`
		TurnID   string `json:"turn_id"`
		Thread   *struct {
			ID    string `json:"id"`
			Model string `json:"model"`
		} `json:"thread"`
		Turn *struct {
			ID    string `json:"id"`
			Model string `json:"model"`
		} `json:"turn"`
		EventID string `json:"event_id"`
		Item    *struct {
			ID   string `json:"id"`
			Type string `json:"type"`
			Name string `json:"name"`
			Text string `json:"text"`
		} `json:"item"`
		Usage      *codexUsage `json:"usage"`
		TotalUsage *codexUsage `json:"total_usage"`
	}
	if err := json.Unmarshal(line, &ev); err != nil || ev.Type == "" {
		p.streamProblem("agent_invalid_jsonl")
		return
	}
	p.res.Parsed = true
	switch {
	case strings.TrimSpace(ev.Model) != "":
		p.setObservedModel(ev.Model)
	case ev.Turn != nil && strings.TrimSpace(ev.Turn.Model) != "":
		p.setObservedModel(ev.Turn.Model)
	case ev.Thread != nil:
		p.setObservedModel(ev.Thread.Model)
	}
	if sid := strings.TrimSpace(ev.ThreadID); sid != "" {
		p.setSession(sid)
	} else if ev.Thread != nil && strings.TrimSpace(ev.Thread.ID) != "" {
		p.setSession(strings.TrimSpace(ev.Thread.ID))
	}

	extractUsage := func(u *codexUsage) (in, cached, write, out, rsn int, cacheMeas, writeReported bool) {
		if u == nil {
			return
		}
		if u.InputTokens != nil && *u.InputTokens >= 0 {
			in = *u.InputTokens
		}
		read, readValid := nativeCount(u.CachedInputTokens, u.CacheReadInputTokens)
		created, writeValid := nativeCount(u.CacheWriteInputTokens, u.CacheCreationInputTokens)
		if (u.CachedInputTokens != nil || u.CacheReadInputTokens != nil) && (!readValid || read > in) ||
			(u.CacheWriteInputTokens != nil || u.CacheCreationInputTokens != nil) && (!writeValid || created > in) {
			p.usagePartial = true
		}
		cached, cacheMeas = read, readValid
		if writeValid && created <= in {
			write, writeReported = created, true
		}
		cacheMeas = cacheMeas && u.InputTokens != nil && *u.InputTokens >= 0 && cached <= in
		if u.InputTokens == nil || u.OutputTokens == nil || *u.InputTokens < 0 || *u.OutputTokens < 0 {
			p.usagePartial = true
		}
		if u.OutputTokens != nil && *u.OutputTokens >= 0 {
			out = *u.OutputTokens
		}
		if u.ReasoningOutputTokens != nil && *u.ReasoningOutputTokens >= 0 {
			rsn = *u.ReasoningOutputTokens
		} else if u.ReasoningTokens != nil && *u.ReasoningTokens >= 0 {
			rsn = *u.ReasoningTokens
		}
		return
	}

	switch ev.Type {
	case "thread.started":
		p.emit(observe.Event{Type: observe.EventSessionStarted, Status: "started"})
	case "turn.started":
		p.turn(observe.EventAgentTurnStarted)
	case "turn.completed":
		id := ev.TurnID
		if id == "" && ev.Turn != nil {
			id = ev.Turn.ID
		}
		if p.duplicate("turn", firstNonEmptyStr(id, ev.EventID)) {
			return
		}
		p.res.ObservedModelRequests++
		if ev.Usage != nil && !ev.Usage.Cumulative {
			p.addTurnUsage(extractUsage(ev.Usage))
		} else if u := ev.TotalUsage; u != nil {
			p.snapshot(extractUsage(u))
		} else if ev.Usage != nil {
			p.snapshot(extractUsage(ev.Usage))
		} else {
			p.usagePartial = true
		}
		p.turn(observe.EventAgentTurnCompleted)
		p.emitUsage()
	case "thread.completed", "session.completed":
		u := ev.TotalUsage
		if u == nil {
			u = ev.Usage
		}
		if u != nil {
			p.snapshot(extractUsage(u))
		}
		p.emitUsage()
		p.emit(observe.Event{Type: observe.EventSessionCompleted, Status: "completed"})
	case "turn.failed":
		p.turn(observe.EventAgentTurnFailed)
	case "item.completed":
		if ev.Item == nil || p.duplicate("item", firstNonEmptyStr(ev.Item.ID, ev.EventID)) {
			return
		}
		switch ev.Item.Type {
		case "agent_message":
			if strings.TrimSpace(ev.Item.Text) != "" {
				if len(ev.Item.Text)+p.answer.Len()+1 > maxAgentOutput {
					p.streamProblem("agent_answer_limit")
					return
				}
				if p.answer.Len() > 0 {
					p.answer.WriteString("\n")
				}
				p.answer.WriteString(ev.Item.Text)
			}
		case "reasoning":
			// Internal reasoning item, not a tool invocation; never logged.
		default:
			if ev.Item.Type != "" {
				p.res.ObservedToolCalls++
				p.emit(observe.Event{Type: observe.EventToolCompleted, ToolName: "agent_tool_call", Status: "completed"})
			}
		}
	}
}

func nativeCount(a, b *int) (int, bool) {
	if a == nil {
		a, b = b, nil
	}
	if a == nil || *a < 0 || b != nil && *a != *b {
		return 0, false
	}
	return *a, true
}

func (p *agentStreamParser) feedOMPLine(line []byte) {
	var ev struct {
		Type      string            `json:"type"`
		SessionID string            `json:"sessionId"`
		MessageID string            `json:"messageId"`
		Messages  []json.RawMessage `json:"messages"`
		Message   *struct {
			ID      string `json:"id"`
			Role    string `json:"role"`
			Model   string `json:"model"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
			ToolCalls []json.RawMessage `json:"toolCalls"`
			Usage     *struct {
				Input      *int `json:"input"`
				Output     *int `json:"output"`
				CacheRead  *int `json:"cacheRead"`
				CacheWrite *int `json:"cacheWrite"`
				Reasoning  *int `json:"reasoning"`
				Cumulative bool `json:"cumulative"`
			} `json:"usage"`
		} `json:"message"`
	}
	if err := json.Unmarshal(line, &ev); err != nil || ev.Type == "" {
		p.streamProblem("agent_invalid_jsonl")
		return
	}
	if ev.SessionID != "" {
		p.setSession(ev.SessionID)
	}
	switch ev.Type {
	case "agent_start", "session_start":
		p.res.Parsed = true
		p.emit(observe.Event{Type: observe.EventSessionStarted, Status: "started"})
		return
	case "message_start":
		if ev.Message != nil && ev.Message.Role == "assistant" {
			p.turn(observe.EventAgentTurnStarted)
		}
		return
	case "message_end", "agent_end":
	default:
		return
	}
	p.res.Parsed = true
	if ev.Type == "agent_end" && len(ev.Messages) > 0 {
		// Native OMP reports the run's messages again at the end. Do not
		// charge them twice or guess how many deltas went missing.
		if p.res.ObservedModelRequests == 0 {
			for _, message := range ev.Messages {
				line := append([]byte(`{"type":"message_end","message":`), message...)
				p.feedOMPLine(append(line, '}'))
			}
		}
		p.emit(observe.Event{Type: observe.EventSessionCompleted, Status: "completed"})
		return
	}
	if ev.Message != nil && ev.Message.Role == "assistant" {
		if ev.Type == "message_end" && p.duplicate("message", firstNonEmptyStr(ev.Message.ID, ev.MessageID)) {
			return
		}
		p.setObservedModel(ev.Message.Model)
		var parts []string
		var contentTools int
		textBytes := 0
		for _, c := range ev.Message.Content {
			switch c.Type {
			case "text":
				if strings.TrimSpace(c.Text) != "" {
					parts = append(parts, c.Text)
					textBytes += len(c.Text) + 1
				}
			case "toolCall", "tool_call":
				contentTools++
				if ev.Type == "message_end" {
					p.emit(observe.Event{Type: observe.EventToolCompleted, ToolName: "agent_tool_call", Status: "completed"})
				}
			}
		}
		if len(parts) > 0 {
			if textBytes > maxAgentOutput {
				p.streamProblem("agent_answer_limit")
			} else {
				p.lastText = strings.Join(parts, "\n")
			}
		}
		u := ev.Message.Usage
		if ev.Type == "message_end" {
			p.res.ObservedModelRequests++
			p.res.ObservedToolCalls += max(len(ev.Message.ToolCalls), contentTools)
		}
		if u != nil {
			count := func(n *int) int {
				if n == nil || *n < 0 {
					return 0
				}
				return *n
			}
			in, cached, write, out, rsn := count(u.Input), count(u.CacheRead), count(u.CacheWrite), count(u.Output), count(u.Reasoning)
			in += cached + write // OMP's normalized input excludes the read and write partitions.
			read := u.Input != nil && *u.Input >= 0 && u.CacheRead != nil && *u.CacheRead >= 0
			writeReported := u.CacheWrite != nil && *u.CacheWrite >= 0
			if u.Input == nil || u.Output == nil || *u.Input < 0 || *u.Output < 0 {
				p.usagePartial = true
			}
			if ev.Type == "message_end" && !u.Cumulative {
				p.addTurnUsage(in, cached, write, out, rsn, read, writeReported)
			} else if u.Cumulative || !p.usageKnown {
				// agent_end.message can repeat the last message, not the session total.
				p.snapshot(in, cached, write, out, rsn, read, writeReported)
			}
		} else if ev.Type == "message_end" {
			p.usagePartial = true
		}
		if ev.Type == "message_end" {
			p.turn(observe.EventAgentTurnCompleted)
		}
		p.emitUsage()
	}
	if ev.Type == "agent_end" {
		p.emit(observe.Event{Type: observe.EventSessionCompleted, Status: "completed"})
	}
}

// A native conversation is private to one agentSession. Only the opaque label
// produced by observe.SessionLabel goes into events and reports.
type agyConversation struct {
	id                                string
	prompt, cached, output, reasoning int
}

var agyConversationID = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func (p *agentStreamParser) saveAGYConversation(r agentParseResult) {
	c := p.agyPrior
	// A fresh full-prompt repair is safer than resuming an ambiguous session
	// or subtracting a partial baseline from the next cumulative result.
	if !p.agyCompleted || len(p.sessions) != 0 || !agyConversationID.MatchString(r.SessionID) ||
		!r.UsageKnown || r.UsagePartial || !r.Usage.CacheMeasured {
		*c = agyConversation{}
		return
	}
	c.id = r.SessionID
	c.prompt += r.Usage.PromptTokens
	c.cached += r.Usage.CachedTokens
	c.output += r.Usage.CompletionTokens
	c.reasoning += r.Usage.ReasoningTokens
}

// Step updates are deltas. A multi-turn result can include earlier processes'
// usage, already settled by the meter. Reconcile it before emitting live usage.
func (p *agentStreamParser) agySnapshot(turns, in, cached, out, reasoning int, measured bool) {
	if c := p.agyPrior; c != nil && c.id != "" && turns > 1 {
		u := p.res.Usage
		if p.usageKnown && in == u.PromptTokens && cached == u.CachedTokens && out == u.CompletionTokens && reasoning == u.ReasoningTokens {
			// A process-local result already accounted for by its steps.
			return
		}
		in, cached, out, reasoning = in-c.prompt, cached-c.cached, out-c.output, reasoning-c.reasoning
		if !measured || cached < u.CachedTokens || in-cached < u.PromptTokens-u.CachedTokens ||
			out < u.CompletionTokens || reasoning < u.ReasoningTokens || reasoning > out {
			p.usagePartial = true
			return
		}
	}
	p.snapshot(in, cached, 0, out, reasoning, measured, false)
}

func (p *agentStreamParser) feedAGYLine(line []byte) {
	type agyUsage struct {
		InputTokens     *int `json:"input_tokens"`
		OutputTokens    *int `json:"output_tokens"`
		ThinkingTokens  *int `json:"thinking_tokens"`
		CacheReadTokens *int `json:"cache_read_tokens"`
		TotalTokens     *int `json:"total_tokens"`
	}
	var ev struct {
		Event          string `json:"event"`
		ConversationID string `json:"conversation_id"`
		Init           *struct {
			Model string `json:"model"`
		} `json:"init"`
		StepUpdate *struct {
			ConversationID string    `json:"conversation_id"`
			StepIndex      int       `json:"step_index"`
			State          string    `json:"state"`
			StepType       string    `json:"step_type"`
			ToolName       string    `json:"tool_name"`
			TextDelta      string    `json:"text_delta"`
			Usage          *agyUsage `json:"usage"`
		} `json:"step_update"`
		Result *struct {
			ConversationID string    `json:"conversation_id"`
			Status         string    `json:"status"`
			Response       string    `json:"response"`
			Error          string    `json:"error"`
			NumTurns       int       `json:"num_turns"`
			Usage          *agyUsage `json:"usage"`
		} `json:"result"`
	}
	if err := json.Unmarshal(line, &ev); err != nil || ev.Event == "" {
		p.streamProblem("agent_invalid_jsonl")
		return
	}
	p.res.Parsed = true
	sid := strings.TrimSpace(ev.ConversationID)
	if sid == "" && ev.StepUpdate != nil {
		sid = strings.TrimSpace(ev.StepUpdate.ConversationID)
	}
	if sid == "" && ev.Result != nil {
		sid = strings.TrimSpace(ev.Result.ConversationID)
	}
	if c := p.agyPrior; c != nil && c.id != "" {
		mismatch := func(id string) bool { return id != "" && id != c.id }
		if mismatch(sid) || ev.Result != nil && mismatch(ev.Result.ConversationID) ||
			ev.StepUpdate != nil && mismatch(ev.StepUpdate.ConversationID) {
			p.streamProblem("agent_conversation_mismatch")
			return
		}
	}
	if sid != "" {
		p.setSession(sid)
	}

	extractUsage := func(u *agyUsage) (in, cached, write, out, rsn int, cacheMeas, writeReported bool) {
		if u == nil {
			return
		}
		count := func(n *int) int {
			if n == nil || *n < 0 {
				return 0
			}
			return *n
		}
		uncached := count(u.InputTokens)
		cached = count(u.CacheReadTokens)
		in = uncached + cached // agy's input_tokens excludes cache_read_tokens.
		out = count(u.OutputTokens)
		rsn = count(u.ThinkingTokens)
		cacheMeas = u.InputTokens != nil && *u.InputTokens >= 0 && u.CacheReadTokens != nil && *u.CacheReadTokens >= 0
		if u.InputTokens == nil || u.OutputTokens == nil || *u.InputTokens < 0 || *u.OutputTokens < 0 {
			p.usagePartial = true
		}
		return
	}

	switch ev.Event {
	case "init":
		p.agyInitID = sid
		if ev.Init != nil {
			p.setObservedModel(ev.Init.Model)
		}
		p.emit(observe.Event{Type: observe.EventSessionStarted, Status: "started"})
	case "step_update":
		su := ev.StepUpdate
		if su == nil {
			return
		}
		stepKey := strconv.Itoa(su.StepIndex)
		switch su.StepType {
		case "tool":
			if strings.EqualFold(su.State, "DONE") {
				if p.duplicate("agy_tool", stepKey) {
					return
				}
				p.res.ObservedToolCalls++
				toolName := firstNonEmptyStr(observe.SafeLabel(su.ToolName), "agent_tool_call")
				p.emit(observe.Event{Type: observe.EventToolCompleted, ToolName: toolName, Status: "completed"})
			}
		case "agent_response":
			isDone := strings.EqualFold(su.State, "DONE")
			isFailed := strings.EqualFold(su.State, "ERROR") || strings.EqualFold(su.State, "FAILED")
			if isDone && p.duplicate("agy_turn", stepKey) {
				return
			}
			if !p.agyStepActive || p.agyStepIdx != su.StepIndex {
				p.agyStepBuf.Reset()
				p.agyStepIdx = su.StepIndex
				p.agyStepActive = true
				p.turn(observe.EventAgentTurnStarted)
			}
			if su.TextDelta != "" {
				if p.agyStepBuf.Len()+len(su.TextDelta) > maxAgentOutput {
					p.streamProblem("agent_answer_limit")
				} else {
					p.agyStepBuf.WriteString(su.TextDelta)
				}
			}
			if isDone {
				if strings.TrimSpace(p.agyStepBuf.String()) != "" {
					p.lastText = p.agyStepBuf.String()
				}
				p.agyStepBuf.Reset()
				p.agyStepActive = false
				p.res.ObservedModelRequests++
				if su.Usage != nil {
					p.addTurnUsage(extractUsage(su.Usage))
				} else {
					p.usagePartial = true
				}
				p.turn(observe.EventAgentTurnCompleted)
				p.emitUsage()
			} else if isFailed {
				p.agyStepBuf.Reset()
				p.agyStepActive = false
				p.usagePartial = true
				p.turn(observe.EventAgentTurnFailed)
			}
		}
	case "result":
		res := ev.Result
		if res == nil {
			return
		}
		if strings.TrimSpace(res.Response) != "" {
			if len(res.Response) > maxAgentOutput {
				p.streamProblem("agent_answer_limit")
			} else {
				p.lastText = res.Response
			}
		}
		status := "completed"
		failed := res.Status != "" && !strings.EqualFold(res.Status, "SUCCESS")
		if errMsg := strings.TrimSpace(res.Error); errMsg != "" {
			failed = true
			p.res.ResultError = errMsg
		} else if failed && p.res.ResultError == "" {
			p.res.ResultError = "agent session ended with status " + strings.TrimSpace(res.Status)
		}
		if failed {
			status = "failed"
			p.usagePartial = true
		}
		p.agyCompleted = !failed && strings.EqualFold(res.Status, "SUCCESS") && sid != "" && sid == p.agyInitID &&
			(res.ConversationID == "" || res.ConversationID == sid)
		if res.Usage != nil {
			in, cached, _, out, rsn, cacheMeas, _ := extractUsage(res.Usage)
			if !failed || in > 0 || out > 0 {
				p.agySnapshot(res.NumTurns, in, cached, out, rsn, cacheMeas)
			}
		}
		p.emitUsage()
		p.emit(observe.Event{Type: observe.EventSessionCompleted, Status: status})
	}
}

func (p *agentStreamParser) addTurnUsage(in, cached, write, out, rsn int, cacheMeas, writeReported bool) {
	if !cacheMeas || cached > in {
		cached = 0
		cacheMeas = false
	}
	p.res.Usage.CacheMeasured = cacheMeas && (!p.usageKnown || p.res.Usage.CacheMeasured)
	p.res.Usage.CacheWriteReported = writeReported && (!p.usageKnown || p.res.Usage.CacheWriteReported)
	p.usageKnown = true
	p.res.Usage.PromptTokens += in
	p.res.Usage.CachedTokens += cached
	p.res.Usage.CacheReadTokens += cached
	p.res.Usage.CacheWriteTokens += write
	p.res.Usage.CompletionTokens += out
	p.res.Usage.ReasoningTokens += rsn
	p.res.Usage.TotalTokens += in + out
	if rsn > out {
		p.usagePartial = true
	}
}
