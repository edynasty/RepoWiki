package observe

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// Output modes for live generation/update monitoring.
const (
	OutputAuto  = "auto"
	OutputPlain = "plain"
	OutputJSON  = "json"
	OutputJSONL = "jsonl"
)

// ValidOutputMode reports whether mode is a supported --output value.
func ValidOutputMode(mode string) bool {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", OutputAuto, OutputPlain, OutputJSON, OutputJSONL:
		return true
	default:
		return false
	}
}

// IsTTY reports whether w is backed by an interactive terminal character device
// and ANSI styling is permitted (respecting NO_COLOR, TERM=dumb, and CI).
func IsTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	if (info.Mode() & os.ModeCharDevice) == 0 {
		return false
	}
	if os.Getenv("NO_COLOR") != "" || strings.EqualFold(os.Getenv("TERM"), "dumb") || os.Getenv("CI") != "" {
		return false
	}
	return true
}

// MonitorOptions configures a lightweight live terminal monitor.
type MonitorOptions struct {
	Mode            string // auto, plain, json, jsonl
	Writer          io.Writer
	ForceTTY        bool // for deterministic tests
	RefreshInterval time.Duration
	MaxConcurrency  int
	Budget          BudgetSnapshot
	Cost            func() CostSummary // reads the executor ledger, not an independent price estimate
}

type workerView struct {
	ID     string
	TaskID string
	Status string
}

// Monitor consumes runtime Events and renders progress in the requested mode:
//   - auto (TTY): in-place ANSI dashboard refreshed at a bounded rate
//   - plain (or auto on non-TTY/pipe/CI): deterministic line-by-line output with zero ANSI
//   - jsonl: one JSON event per line in real time with zero ANSI
//   - json: silent during run so final JSON output stays unpolluted
type Monitor struct {
	mu           sync.Mutex
	opts         MonitorOptions
	useTTY       bool
	started      time.Time
	runID        string
	operation    string
	executor     string
	reqModel     string
	obsModel     string
	effort       string
	planned      int
	done         int
	published    int
	unchanged    int
	failed       int
	rejected     int
	skipped      int
	maxWorkers   int
	workers      map[string]*workerView
	requests     int
	agentInvokes int
	innerTurns   int
	hasInner     bool
	toolCalls    int
	compactions  int
	epochResets  int

	inputTokens         int
	cachedTokens        int
	uncachedTokens      int
	cacheWriteTokens    int
	outputTokens        int
	reasoningTokens     int
	measuredInputTokens int
	measuredCacheTokens int
	cacheMeasured       bool
	tokenMetering       string
	budget              BudgetSnapshot

	lastRender                        time.Time
	lastLines                         int
	closed                            bool
	err                               error
	failedRequests, failedInvocations int
	live                              map[string]Event
	missing                           bool
	encoder                           *json.Encoder
}

// NewMonitor creates a Monitor for the given options.
func NewMonitor(opts MonitorOptions) *Monitor {
	mode := strings.ToLower(strings.TrimSpace(opts.Mode))
	if mode == "" {
		mode = OutputAuto
	}
	opts.Mode = mode
	if opts.RefreshInterval <= 0 {
		opts.RefreshInterval = 150 * time.Millisecond
	}
	useTTY := false
	if mode == OutputAuto && (opts.ForceTTY || IsTTY(opts.Writer)) {
		useTTY = true
	}
	m := &Monitor{
		opts:       opts,
		useTTY:     useTTY,
		started:    time.Now(),
		maxWorkers: opts.MaxConcurrency,
		workers:    map[string]*workerView{},
		budget:     opts.Budget,
	}
	if mode == OutputJSONL {
		m.encoder = json.NewEncoder(opts.Writer)
	}
	return m
}

// Handle implements Sink.
func (m *Monitor) Handle(ev Event) {
	if m == nil || m.opts.Writer == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || m.err != nil {
		return
	}
	if pending := m.applyEvent(ev); pending != nil {
		m.err = pending
	}
}

func (m *Monitor) applyEvent(ev Event) error {
	if m.opts.Mode != OutputJSONL {
		m.applyLocked(ev)
	}
	switch m.opts.Mode {
	case OutputJSON:
		return nil
	case OutputJSONL:
		return m.encoder.Encode(ev)
	}
	if m.useTTY {
		now := time.Now()
		important := ev.Type == EventRunStarted || ev.Type == EventRunCompleted || ev.Type == EventRunFailed || ev.Type == EventRunInterrupted || ev.Type == EventTaskCompleted || ev.Type == EventTaskFailed || ev.Type == EventTaskRejected
		if important || now.Sub(m.lastRender) >= m.opts.RefreshInterval {
			m.renderTTYLocked()
			m.lastRender = now
		}
		return m.err
	}
	m.renderPlainLocked(ev)
	return m.err
}

// Close finalizes the TTY frame (if active) so the shell cursor sits cleanly
// below the dashboard.
func (m *Monitor) Close() error {
	if m == nil || m.opts.Writer == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return m.err
	}
	m.closed = true
	return m.err
}

func (m *Monitor) Err() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.err
}

func (m *Monitor) applyLocked(ev Event) {
	if b := ev.Budget; b != nil && b.UsedRequests >= m.budget.UsedRequests && b.UsedTokens >= m.budget.UsedTokens {
		m.budget = *b
	}
	if ev.RunID != "" {
		m.runID = ev.RunID
	}
	if ev.Executor != "" {
		m.executor = ev.Executor
	}
	if ev.RequestedModel != "" {
		m.reqModel = ev.RequestedModel
	}
	if ev.ObservedModel != "" {
		m.obsModel = ev.ObservedModel
	}
	if ev.ReasoningEffort != "" {
		m.effort = ev.ReasoningEffort
	}
	switch ev.Type {
	case EventRunStarted:
		if !ev.Timestamp.IsZero() {
			m.started = ev.Timestamp
		}
		if v, ok := ev.Meta["operation"].(string); ok {
			m.operation = v
		}
		if v, ok := intFromAny(ev.Meta["planned"]); ok {
			m.planned = v
		}
		if v, ok := intFromAny(ev.Meta["concurrency"]); ok && v > 0 {
			m.maxWorkers = v
		}
	case EventWorkerStarted:
		if ev.WorkerID != "" {
			m.workers[ev.WorkerID] = &workerView{ID: ev.WorkerID, Status: "idle"}
		}
	case EventWorkerIdle:
		if w := m.workers[ev.WorkerID]; w != nil {
			w.TaskID = ""
			w.Status = "idle"
		}
	case EventWorkerStopped:
		if w := m.workers[ev.WorkerID]; w != nil {
			w.TaskID = ""
			w.Status = "stopped"
		}
	case EventTaskStarted:
		if ev.WorkerID != "" {
			w := m.workers[ev.WorkerID]
			if w == nil {
				w = &workerView{ID: ev.WorkerID}
				m.workers[ev.WorkerID] = w
			}
			w.TaskID = ev.TaskID
			w.Status = "running"
		}
	case EventValidationStarted:
		if w := m.workers[ev.WorkerID]; w != nil {
			w.TaskID = ev.TaskID
			w.Status = "validating"
		}
	case EventTaskCompleted:
		m.done++
		switch ev.Status {
		case "unchanged":
			m.unchanged++
		default:
			m.published++
		}
		if w := m.workers[ev.WorkerID]; w != nil && w.TaskID == ev.TaskID {
			w.Status = "idle"
			w.TaskID = ""
		}
	case EventTaskFailed:
		m.done++
		m.failed++
		if w := m.workers[ev.WorkerID]; w != nil && w.TaskID == ev.TaskID {
			w.Status = "idle"
			w.TaskID = ""
		}
	case EventTaskRejected:
		m.done++
		m.rejected++
		if w := m.workers[ev.WorkerID]; w != nil && w.TaskID == ev.TaskID {
			w.Status = "idle"
			w.TaskID = ""
		}
	case EventTaskSkipped:
		m.done++
		m.skipped++
	case EventRequestStarted:
		m.requests++
	case EventRequestCompleted, EventRequestFailed:
		if inner, _ := ev.Meta["agent_stream_turn"].(bool); inner {
			break
		}
		if agent, _ := ev.Meta["agent_invocation"].(bool); agent {
			m.agentInvokes++
			if ev.Type == EventRequestFailed {
				m.failedInvocations++
			}
			m.addAgent(ev, 1)
		} else {
			// RequestStarted owns the attempt count; a completion only settles it.
			if ev.Type == EventRequestFailed {
				m.failedRequests++
			}
			m.addUsage(ev, 1)
		}
	case EventAgentStarted:
		m.agentInvokes++
	case EventAgentUsage, EventAgentCompleted, EventAgentFailed:
		if old, ok := m.live[ev.InvocationID]; ok {
			m.addAgent(old, -1)
		}
		m.addAgent(ev, 1)
		if ev.Type == EventAgentUsage {
			if m.live == nil {
				m.live = make(map[string]Event)
			}
			m.live[ev.InvocationID] = ev
		} else {
			delete(m.live, ev.InvocationID)
			if ev.Type == EventAgentFailed {
				m.failedInvocations++
			}
		}
	case EventLogGap, EventLogTruncated:
		m.missing = true
	case EventToolCompleted, EventToolFailed:
		if n, ok := intFromAny(ev.Meta["count"]); ok && n > 0 {
			m.toolCalls += n
		} else {
			m.toolCalls++
		}
	case EventContextCompacted:
		m.compactions++
	case EventContextEpochReset:
		m.epochResets++
		m.compactions++
	}
}

func (m *Monitor) addAgent(ev Event, sign int) {
	if n, ok := intFromAny(ev.Meta["observed_inner_turns"]); ok {
		m.innerTurns += sign * n
	}
	m.hasInner = m.innerTurns > 0
	m.addUsage(ev, sign)
}

func (m *Monitor) addUsage(ev Event, sign int) {
	u := ev.Usage
	if u == nil {
		return
	}
	m.inputTokens += sign * u.InputTokens
	m.cachedTokens += sign * u.CachedInputTokens
	m.uncachedTokens += sign * u.UncachedInputTokens
	m.cacheWriteTokens += sign * u.CacheWriteTokens
	m.outputTokens += sign * u.OutputTokens
	m.reasoningTokens += sign * u.ReasoningTokens
	if u.TokenMetering != "" {
		m.tokenMetering = u.TokenMetering
	}
	if ev.Cache != nil && ev.Cache.Telemetry == "measured" {
		m.measuredInputTokens += sign * u.InputTokens
		m.measuredCacheTokens += sign * u.CachedInputTokens
		m.cacheMeasured = m.measuredInputTokens > 0
	}
}

func (m *Monitor) write(s string) {
	if m.err == nil {
		n, err := io.WriteString(m.opts.Writer, s)
		if err == nil && n != len(s) {
			err = io.ErrShortWrite
		}
		m.err = err
	}
}

func (m *Monitor) renderPlainLocked(ev Event) {
	switch ev.Type {
	case EventRunStarted:
		m.write(fmt.Sprintf("run %s: %d tasks with %s (concurrency=%d)\n", m.runID, m.planned, m.executor, max(m.maxWorkers, 1)))
	case EventTaskCompleted:
		m.write(fmt.Sprintf("%-9s %s (%d/%d, cache=%s)\n", firstNonEmpty(ev.Status, "published"), ev.TaskID, m.done, m.planned, m.cacheHitTextLocked()))
	case EventTaskFailed, EventTaskRejected, EventTaskSkipped:
		line := fmt.Sprintf("%-9s %s", strings.TrimPrefix(ev.Type, "task."), ev.TaskID)
		if ev.Message != "" {
			line += ": " + ev.Message
		}
		m.write(line + "\n")
	case EventContextEpochReset:
		m.write(fmt.Sprintf("epoch     %s reset to epoch %d (%s)\n", ev.TaskID, ev.Epoch, ev.Message))
	case EventBudgetExhausted:
		m.write(fmt.Sprintf("budget    exhausted (%s)\n", ev.Message))
	case EventLogGap, EventLogTruncated:
		m.write("warning: runtime observation is incomplete\n")
	}
}

// FormatDashboard renders the current live dashboard frame as plain multi-line
// text (no ANSI escape sequences inside the text itself).
func (m *Monitor) FormatDashboard() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.formatDashboardLocked()
}

func (m *Monitor) formatDashboardLocked() string {
	var b strings.Builder
	title := "RepoWiki — Knowledge Generation"
	if m.operation == "update" || m.operation == "auto-update" {
		title = "RepoWiki — Knowledge Update"
	}
	b.WriteString(title + "\n\n")
	fmt.Fprintf(&b, "Run:       %s\n", fallbackDash(m.runID))
	fmt.Fprintf(&b, "Executor:  %s\n", fallbackDash(m.executor))
	modelText := fallbackDash(m.reqModel)
	if m.obsModel != "" && m.obsModel != m.reqModel {
		modelText += " (observed: " + m.obsModel + ")"
	}
	fmt.Fprintf(&b, "Model:     %s\n", modelText)
	if m.effort != "" {
		fmt.Fprintf(&b, "Reasoning: %s\n", m.effort)
	}
	b.WriteByte('\n')

	active := 0
	for _, w := range m.workers {
		if w.Status == "running" || w.Status == "validating" {
			active++
		}
	}
	elapsed := time.Since(m.started).Round(time.Second)
	fmt.Fprintf(&b, "%-16s %d / %d (pub %d, unch %d, fail %d, rej %d)\n", "Progress", m.done, m.planned, m.published, m.unchanged, m.failed, m.rejected)
	fmt.Fprintf(&b, "%-16s %d / %d\n", "Workers", active, max(m.maxWorkers, 1))
	fmt.Fprintf(&b, "%-16s %s\n", "Elapsed", formatDuration(elapsed))
	fmt.Fprintf(&b, "%-16s %s\n", "Cache Hit", m.cacheHitTextLocked())

	if len(m.workers) > 0 {
		b.WriteString("\nWORKER  TASK                            STATUS\n")
		ids := make([]string, 0, len(m.workers))
		for id := range m.workers {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			w := m.workers[id]
			task := w.TaskID
			if task == "" {
				task = "-"
			}
			fmt.Fprintf(&b, "%-7s %-31s %s\n", w.ID, clipUTF8(task, 31), w.Status)
		}
	}

	b.WriteByte('\n')
	if m.tokenMetering == "unmeasured" {
		fmt.Fprintf(&b, "%-22s %s\n", "Input Tokens", "unmeasured")
		fmt.Fprintf(&b, "%-22s %s\n", "Cached Tokens", "unmeasured")
		fmt.Fprintf(&b, "%-22s %s\n", "Output Tokens", "unmeasured")
	} else {
		fmt.Fprintf(&b, "%-22s %s\n", "Input Tokens", formatInt(m.inputTokens))
		if m.cacheMeasured {
			fmt.Fprintf(&b, "%-22s %s\n", "Cached Tokens", formatInt(m.cachedTokens))
			fmt.Fprintf(&b, "%-22s %s\n", "Uncached Tokens", formatInt(m.uncachedTokens))
		} else {
			fmt.Fprintf(&b, "%-22s %s\n", "Cached Tokens", "unmeasured")
			fmt.Fprintf(&b, "%-22s %s\n", "Uncached Tokens", "unmeasured")
		}
		if m.cacheWriteTokens > 0 {
			fmt.Fprintf(&b, "%-22s %s\n", "Cache Write Tokens", formatInt(m.cacheWriteTokens))
		}
		fmt.Fprintf(&b, "%-22s %s\n", "Output Tokens", formatInt(m.outputTokens))
	}
	b.WriteByte('\n')
	if m.agentInvokes > 0 {
		fmt.Fprintf(&b, "%-22s %d (%d failed)\n", "Agent Invocations", m.agentInvokes, m.failedInvocations)
		if m.hasInner {
			fmt.Fprintf(&b, "%-22s %d\n", "Observed Inner Turns", m.innerTurns)
		} else {
			fmt.Fprintf(&b, "%-22s %s\n", "Observed Inner Turns", "unknown")
		}
	}
	if m.requests > 0 || m.agentInvokes == 0 {
		fmt.Fprintf(&b, "%-22s %d (%d failed)\n", "HTTP Attempts", m.requests, m.failedRequests)
	}
	fmt.Fprintf(&b, "%-22s %d\n", "Tool Calls", m.toolCalls)
	fmt.Fprintf(&b, "%-22s %d (epoch resets: %d)\n", "Compactions", m.compactions, m.epochResets)
	if m.missing {
		b.WriteString("Observation incomplete: event gap or size cap\n")
	}

	cost := CostSummary{Basis: CostUnmeasured}
	if m.opts.Cost != nil {
		cost = m.opts.Cost()
	}
	switch cost.Basis {
	case CostReference, CostConservativeEstimate:
		fmt.Fprintf(&b, "%-22s %.4f %s (%s)\n", "Reference Cost", cost.TotalCost, cost.Currency, cost.Basis)
	case CostSubscription:
		fmt.Fprintf(&b, "%-22s %s\n", "Cost", "subscription quota")
	default:
		fmt.Fprintf(&b, "%-22s %s\n", "Reference Cost", "unmeasured")
	}

	if m.budget.MaxRequests > 0 || m.budget.MaxTokens > 0 {
		var parts []string
		if m.budget.MaxRequests > 0 {
			rem := max(m.budget.MaxRequests-m.budget.UsedRequests, 0)
			if m.budget.RemainingRequests != nil {
				rem = *m.budget.RemainingRequests
			}
			parts = append(parts, fmt.Sprintf("%d/%d reqs left", rem, m.budget.MaxRequests))
		}
		if m.budget.MaxTokens > 0 {
			rem := max(m.budget.MaxTokens-m.budget.UsedTokens, 0)
			if m.budget.RemainingTokens != nil {
				rem = *m.budget.RemainingTokens
			}
			parts = append(parts, fmt.Sprintf("%s/%s tok left", formatInt(rem), formatInt(m.budget.MaxTokens)))
		}
		fmt.Fprintf(&b, "%-22s %s\n", "Budget Remaining", strings.Join(parts, ", "))
	}
	return b.String()
}

func (m *Monitor) renderTTYLocked() {
	frame := m.formatDashboardLocked()
	var out strings.Builder
	if m.lastLines > 0 {
		// Move cursor up to redraw the previous frame cleanly.
		fmt.Fprintf(&out, "\x1b[%dA\r\x1b[J", m.lastLines)
	}
	out.WriteString(frame)
	m.write(out.String())
	m.lastLines = strings.Count(frame, "\n")
}

func (m *Monitor) cacheHitTextLocked() string {
	if !m.cacheMeasured || m.measuredInputTokens <= 0 {
		return "unmeasured"
	}
	rate := float64(m.measuredCacheTokens) * 100.0 / float64(m.measuredInputTokens)
	if m.measuredInputTokens < m.inputTokens || m.failedRequests > 0 || m.failedInvocations > 0 || m.missing {
		return fmt.Sprintf("%.1f%% (measured subset)", rate)
	}
	return fmt.Sprintf("%.1f%%", rate)
}

func fallbackDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func formatDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	mins := int(d / time.Minute)
	secs := int((d % time.Minute) / time.Second)
	return fmt.Sprintf("%02dm %02ds", mins, secs)
}

func formatInt(n int) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	neg := false
	if s[0] == '-' {
		neg = true
		s = s[1:]
	}
	var parts []string
	for len(s) > 3 {
		parts = append(parts, s[len(s)-3:])
		s = s[:len(s)-3]
	}
	parts = append(parts, s)
	for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
		parts[i], parts[j] = parts[j], parts[i]
	}
	if neg {
		return "-" + strings.Join(parts, ",")
	}
	return strings.Join(parts, ",")
}

func intFromAny(v any) (int, bool) {
	switch x := v.(type) {
	case int:
		return x, true
	case int64:
		return int(x), true
	case float64:
		return int(x), true
	default:
		return 0, false
	}
}
