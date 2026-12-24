package llm

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/edynasty/RepoWiki/internal/observe"
)

// ErrBudget reports that a run-wide budget would be exceeded. The request
// that would exceed it is not sent.
var ErrBudget = errors.New("model budget exhausted")

// Budget limits a whole run. Zero means unlimited.
type Budget struct {
	MaxRequests int `json:"maxRequests,omitempty" yaml:"max_requests,omitempty"`
	MaxTokens   int `json:"maxTokens,omitempty" yaml:"max_tokens,omitempty"`
	// RequireReportedUsage blocks subsequent admissions after any unknown HTTP
	// settlement, even when the reservation bounds the local charge. Used by
	// diagnostic experiments; normal generation may continue when bounded.
	RequireReportedUsage bool `json:"-" yaml:"-"`
}

// CacheTelemetry modes distinguish measured provider telemetry from absent data.
// Zero is never used to mean unknown.
const (
	CacheTelemetryMeasured   = "measured"
	CacheTelemetryPartial    = "partial"
	CacheTelemetryUnmeasured = "unmeasured"
)

// RequestScope identifies the task, session, worker, request, and prefix family
// for fine-grained token, cache, and event accounting.
type RequestScope struct {
	RunID              string
	TaskID             string
	SessionID          string
	WorkerID           string
	RequestID          string
	PrefixFamily       string
	Epoch              int
	AgentInvocation    bool
	ObservedModel      string
	NativeSessionID    string
	NativeUsageKnown   bool
	NativeUsagePartial bool
	dispatched         bool
	coldStart          bool
	overlapCold        bool
	firstForTask       bool
	firstAfterEpoch    bool
}

type scopeContextKey struct{}

// WithRequestScope attaches scope to ctx for request-level accounting and events.
func WithRequestScope(ctx context.Context, scope RequestScope) context.Context {
	return context.WithValue(ctx, scopeContextKey{}, scope)
}

// RequestScopeFrom extracts the active RequestScope from ctx (zero value if unset).
func RequestScopeFrom(ctx context.Context) RequestScope {
	if ctx == nil {
		return RequestScope{}
	}
	if s, ok := ctx.Value(scopeContextKey{}).(RequestScope); ok {
		return s
	}
	return RequestScope{}
}

type attemptSettledKey struct{}

// WithAttemptSettled installs an execution signal, independent of event delivery.
func WithAttemptSettled(ctx context.Context, signal func()) context.Context {
	return context.WithValue(ctx, attemptSettledKey{}, signal)
}

// SignalAttemptSettled releases prefix waiters on a real HTTP attempt or
// observed agent turn, independently of telemetry delivery.
func SignalAttemptSettled(ctx context.Context) {
	if signal, ok := ctx.Value(attemptSettledKey{}).(func()); ok {
		signal()
	}
}

// ScopeStats records aggregated usage and token-weighted cache metrics for one
// Task, Session, or Worker scope.
type ScopeStats struct {
	ID                      string   `json:"id"`
	Requests                int      `json:"requests"`
	HTTPAttempts            int      `json:"httpAttempts"`
	AgentInvocations        int      `json:"agentInvocations"`
	ObservedModelRequests   int      `json:"observedModelRequests,omitempty"`
	Failed                  int      `json:"failed,omitempty"`
	PromptTokens            int      `json:"promptTokens"`
	CachedTokens            int      `json:"cachedTokens,omitempty"`
	CacheReadTokens         int      `json:"cacheReadTokens,omitempty"`
	CacheWriteTokens        int      `json:"cacheWriteTokens,omitempty"`
	UncachedInputTokens     int      `json:"uncachedInputTokens,omitempty"`
	CompletionTokens        int      `json:"completionTokens"`
	ReasoningTokens         int      `json:"reasoningTokens,omitempty"`
	ToolCalls               int      `json:"toolCalls,omitempty"`
	Compactions             int      `json:"compactions,omitempty"`
	EpochResets             int      `json:"epochResets,omitempty"`
	CacheTelemetry          string   `json:"cacheTelemetry,omitempty"`
	CacheMeasuredRequests   int      `json:"cacheMeasuredRequests,omitempty"`
	CacheTelemetryCoverage  float64  `json:"cacheTelemetryCoverage,omitempty"`
	CacheInputTokenCoverage *float64 `json:"cacheInputTokenCoverage,omitempty"`
	OverallCacheHitRate     *float64 `json:"overallCacheHitRate,omitempty"`
	MeasuredCacheHitRate    *float64 `json:"measuredCacheHitRate,omitempty"`
	ColdCacheHitRate        *float64 `json:"coldCacheHitRate,omitempty"`
	HotCacheHitRate         *float64 `json:"hotCacheHitRate,omitempty"`

	completedReqs       int
	measuredPrompt      int
	reportedPrompt      int
	measuredCached      int
	coldPrompt          int
	coldCached          int
	hotPrompt           int
	hotCached           int
	hasMeasuredRequests bool
	incomplete          bool
}

func (s *ScopeStats) finalize() ScopeStats {
	out := *s
	out.MeasuredCacheHitRate = weightedRate(s.measuredCached, s.measuredPrompt, s.hasMeasuredRequests)
	if s.CacheMeasuredRequests == s.completedReqs && s.Failed == 0 && !s.incomplete {
		out.OverallCacheHitRate = out.MeasuredCacheHitRate
	}
	out.ColdCacheHitRate = weightedRate(s.coldCached, s.coldPrompt, s.coldPrompt > 0)
	out.HotCacheHitRate = weightedRate(s.hotCached, s.hotPrompt, s.hotPrompt > 0)
	out.CacheTelemetry = classifyCacheTelemetry(s.CacheMeasuredRequests, s.completedReqs)
	out.CacheInputTokenCoverage = weightedRate(s.measuredPrompt, s.reportedPrompt, true)
	if s.completedReqs > 0 {
		out.CacheTelemetryCoverage = round2(float64(s.CacheMeasuredRequests) * 100.0 / float64(s.completedReqs))
	}
	return out
}

// RequestRecord stores one sanitized request-level accounting record (bounded
// in memory per run).
type RequestRecord struct {
	RequestID            string   `json:"requestId,omitempty"`
	TaskID               string   `json:"taskId,omitempty"`
	SessionID            string   `json:"sessionId,omitempty"`
	WorkerID             string   `json:"workerId,omitempty"`
	PrefixFamily         string   `json:"prefixFamily,omitempty"`
	Epoch                int      `json:"epoch,omitempty"`
	ColdStart            bool     `json:"coldStart,omitempty"`
	OverlappingCold      bool     `json:"overlappingCold,omitempty"`
	FirstForTask         bool     `json:"firstForTask,omitempty"`
	FirstAfterEpoch      bool     `json:"firstAfterEpoch,omitempty"`
	AgentInvocation      bool     `json:"agentInvocation,omitempty"`
	ObservedModel        string   `json:"observedModel,omitempty"`
	NativeSessionID      string   `json:"nativeSessionId,omitempty"`
	NativeUsagePartial   bool     `json:"nativeUsagePartial,omitempty"`
	ReportedInputTokens  *int     `json:"reportedInputTokens,omitempty"`
	ReportedOutputTokens *int     `json:"reportedOutputTokens,omitempty"`
	CacheWriteReported   bool     `json:"cacheWriteReported,omitempty"`
	PromptTokens         int      `json:"promptTokens"`
	CachedTokens         int      `json:"cachedTokens,omitempty"`
	CacheWriteTokens     int      `json:"cacheWriteTokens,omitempty"`
	UncachedInputTokens  int      `json:"uncachedInputTokens,omitempty"`
	CompletionTokens     int      `json:"completionTokens"`
	ReasoningTokens      int      `json:"reasoningTokens,omitempty"`
	CacheMeasured        bool     `json:"cacheMeasured"`
	CacheHitRate         *float64 `json:"cacheHitRate,omitempty"`
	Failed               bool     `json:"failed,omitempty"`
	Estimated            bool     `json:"estimated,omitempty"`
}

// ScopeBreakdown holds request-, task-, session-, and worker-level snapshots.
type ScopeBreakdown struct {
	Tasks    []ScopeStats    `json:"tasks,omitempty"`
	Sessions []ScopeStats    `json:"sessions,omitempty"`
	Workers  []ScopeStats    `json:"workers,omitempty"`
	Requests []RequestRecord `json:"requests,omitempty"`
}

// Meter counts every HTTP attempt and its tokens against a budget. It is safe
// for concurrent use; one meter is shared by all tasks of a run.
type Meter struct {
	mu       sync.Mutex
	budget   Budget
	stats    Stats
	reserved int

	// CacheTTL optionally controls when an idle prefix family becomes cold
	// again for cold/hot classification (0 means warm for the whole run).
	cacheTTL time.Duration
	nowFn    func() time.Time

	completedReqs    int
	measuredPrompt   int
	reportedPrompt   int
	measuredCached   int
	hasMeasuredCache bool
	prefixLastSeen   map[string]time.Time
	inFlightByPrefix map[string]int
	dispatchedTasks  map[string]bool
	dispatchedEpochs map[struct {
		session string
		epoch   int
	}]bool
	taskScopes        map[string]*ScopeStats
	sessionScopes     map[string]*ScopeStats
	workerScopes      map[string]*ScopeStats
	requestRecords    []RequestRecord
	maxRequestRecords int
}

// TokenMetering modes describe how token counts were obtained and whether
// MaxTokens was strictly enforced before sending requests.
const (
	// MeteringExact: usable API responses reported complete token counts.
	MeteringExact = "exact"
	// MeteringEstimated: totals include conservative settlement, not confirmed billing.
	MeteringEstimated = "estimated"
	// MeteringObserved: an external agent CLI emitted usage after task
	// execution (post-hoc accounting). MaxTokens is checked between tasks, not
	// strictly enforced mid-task inside the external process.
	MeteringObserved = "observed"
	// MeteringUnmeasured: an external agent CLI reported no token usage at all.
	// Token counts are unavailable and MaxTokens cannot be enforced.
	MeteringUnmeasured = "unmeasured"
)

// Stats is the accounting of a run.
type Stats struct {
	// Requests counts HTTP attempts or external agent invocations actually
	// sent, retries included.
	Requests            int `json:"requests"`
	HTTPAttempts        int `json:"httpAttempts"`
	AgentInvocations    int `json:"agentInvocations"`
	ColdDispatches      int `json:"coldDispatches,omitempty"`
	OverlappingCold     int `json:"overlappingColdDispatches,omitempty"`
	FirstTaskDispatches int `json:"firstTaskDispatches,omitempty"`
	// Failed counts attempts that returned no usable response.
	Failed              int `json:"failed"`
	PromptTokens        int `json:"promptTokens"`
	CachedTokens        int `json:"cachedTokens,omitempty"`
	CacheReadTokens     int `json:"cacheReadTokens,omitempty"`
	CacheWriteTokens    int `json:"cacheWriteTokens,omitempty"`
	UncachedInputTokens int `json:"uncachedInputTokens,omitempty"`
	CompletionTokens    int `json:"completionTokens"`
	ReasoningTokens     int `json:"reasoningTokens,omitempty"`
	// Estimated marks totals that include conservative settlement.
	Estimated            bool `json:"estimated,omitempty"`
	UsageMissing         int  `json:"usageMissing,omitempty"`         // successful API responses with no token counts
	UsagePartial         int  `json:"usagePartial,omitempty"`         // successful API responses with incomplete or inconsistent counts
	UsageUnknownFailures int  `json:"usageUnknownFailures,omitempty"` // attempts with uncertain billing
	BudgetUncertain      bool `json:"budgetUncertain,omitempty"`      // settlement exceeded or could not bound the reservation
	// Observed is true when token usage was reported post-hoc by an external
	// CLI after task execution rather than pre-reserved per API request.
	Observed bool `json:"observed,omitempty"`
	// Unmetered is true when some requests reported no token usage at all
	// (external agents); token totals then cover only the other requests.
	Unmetered bool `json:"unmetered,omitempty"`
	// TokenMetering summarises how token usage was measured: exact, estimated,
	// observed, or unmeasured.
	TokenMetering string `json:"tokenMetering,omitempty"`
	// TokenBudgetEnforced reports local pre-admission and settlement under the
	// configured cap, not a guarantee of provider billing. It is false when
	// settlement is uncertain beyond the reserved bound, or for external CLIs.
	TokenBudgetEnforced bool `json:"tokenBudgetEnforced"`
	// ObservedModelRequests counts inner model turns reported in an external
	// agent CLI's structured JSONL stream (distinct from Requests, which counts
	// external CLI subprocess invocations). Omitted when unavailable.
	ObservedModelRequests int `json:"observedModelRequests,omitempty"`
	ToolCalls             int `json:"toolCalls"`

	// Cache observability metrics. Rates are strictly token-weighted and nil
	// when unmeasured (never 0 to mean unknown).
	CacheTelemetry          string   `json:"cacheTelemetry,omitempty"` // measured, partial, unmeasured
	CacheMeasuredRequests   int      `json:"cacheMeasuredRequests,omitempty"`
	CacheTelemetryCoverage  float64  `json:"cacheTelemetryCoverage,omitempty"`
	CacheInputTokenCoverage *float64 `json:"cacheInputTokenCoverage,omitempty"`
	OverallCacheHitRate     *float64 `json:"overallCacheHitRate,omitempty"`
	MeasuredCacheHitRate    *float64 `json:"measuredCacheHitRate,omitempty"`
	ColdCacheHitRate        *float64 `json:"coldCacheHitRate,omitempty"`
	HotCacheHitRate         *float64 `json:"hotCacheHitRate,omitempty"`
	ColdPromptTokens        int      `json:"coldPromptTokens,omitempty"`
	ColdCachedTokens        int      `json:"coldCachedTokens,omitempty"`
	HotPromptTokens         int      `json:"hotPromptTokens,omitempty"`
	HotCachedTokens         int      `json:"hotCachedTokens,omitempty"`
	CacheAnomalies          int      `json:"cacheAnomalies,omitempty"`
	Compactions             int      `json:"compactions,omitempty"`
	EpochResets             int      `json:"epochResets,omitempty"`
}

// Total returns prompt plus completion tokens.
func (s Stats) Total() int { return addTokens(s.PromptTokens, s.CompletionTokens) }

func addTokens(a, b int) int {
	if b > math.MaxInt-a {
		return math.MaxInt
	}
	return a + b
}

// NewMeter returns a meter enforcing b.
func NewMeter(b Budget) *Meter {
	return &Meter{
		budget:           b,
		nowFn:            time.Now,
		prefixLastSeen:   map[string]time.Time{},
		inFlightByPrefix: map[string]int{},
		dispatchedTasks:  map[string]bool{},
		dispatchedEpochs: make(map[struct {
			session string
			epoch   int
		}]bool),
		taskScopes:        map[string]*ScopeStats{},
		sessionScopes:     map[string]*ScopeStats{},
		workerScopes:      map[string]*ScopeStats{},
		maxRequestRecords: 2048,
	}
}

// SetCacheTTL configures the cold/hot cache window for prefix families.
func (m *Meter) SetCacheTTL(ttl time.Duration) {
	m.mu.Lock()
	m.cacheTTL = ttl
	m.mu.Unlock()
}

// SetClock overrides the clock used for TTL-based cold/hot classification (tests).
func (m *Meter) SetClock(fn func() time.Time) {
	if fn == nil {
		return
	}
	m.mu.Lock()
	m.nowFn = fn
	m.mu.Unlock()
}

// Budget returns the configured run budget.
func (m *Meter) Budget() Budget {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.budget
}

// BudgetSnapshot returns a sanitized runtime budget snapshot for events/UI.
func (m *Meter) BudgetSnapshot() observe.BudgetSnapshot {
	st := m.Stats()
	b := m.Budget()
	snap := observe.BudgetSnapshot{
		MaxRequests:     b.MaxRequests,
		UsedRequests:    st.Requests,
		MaxTokens:       b.MaxTokens,
		UsedTokens:      st.Total(),
		BudgetUncertain: st.BudgetUncertain,
		Enforced:        st.TokenBudgetEnforced,
	}
	if b.MaxRequests > 0 {
		rem := max(b.MaxRequests-st.Requests, 0)
		snap.RemainingRequests = &rem
	}
	if b.MaxTokens > 0 {
		rem := max(b.MaxTokens-st.Total(), 0)
		snap.RemainingTokens = &rem
	}
	return snap
}

// Begin reserves an attempt: the request's estimated prompt plus the largest
// completion it is allowed to produce (its max_tokens). Both are reserved, not
// just the prompt, because a completion is charged to the budget too; reserving
// only the prompt would let one request, or several concurrent ones, cross the
// limit. ErrBudget means nothing was reserved and the request must not be sent.
func (m *Meter) Begin(prompt, output int) error {
	return m.beginScoped(nil, prompt, output)
}

// Dispatch accounts for one admitted HTTP attempt or Agent launch. The returned
// scope freezes its classification before concurrent responses can settle.
func (m *Meter) Dispatch(scope *RequestScope, prompt, output int) error {
	return m.beginScoped(scope, prompt, output)
}

func (m *Meter) beginScoped(scope *RequestScope, prompt, output int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.budget.MaxRequests > 0 && m.stats.Requests >= m.budget.MaxRequests {
		return ErrBudget
	}
	if m.stats.BudgetUncertain {
		return fmt.Errorf("%w: prior usage is uncertain", ErrBudget)
	}
	if m.budget.MaxTokens > 0 {
		room := m.budget.MaxTokens - m.stats.Total()
		if room < m.reserved {
			return ErrBudget
		}
		room -= m.reserved
		if prompt > room || output > room-prompt || (room == 0 && prompt == 0 && output == 0) {
			return ErrBudget
		}
	}
	m.stats.Requests++
	m.reserved += prompt + output
	if scope != nil && scope.AgentInvocation {
		m.stats.AgentInvocations++
	} else {
		m.stats.HTTPAttempts++
	}
	if scope != nil && !scope.AgentInvocation {
		scope.dispatched = true
		if scope.PrefixFamily == "" {
			scope.PrefixFamily = "default"
		}
		family := scope.PrefixFamily
		scope.coldStart = m.prefixColdLocked(family, m.nowFn())
		scope.overlapCold = scope.coldStart && m.inFlightByPrefix[family] > 0
		scope.firstForTask = scope.TaskID != "" && !m.dispatchedTasks[scope.TaskID]
		if scope.firstForTask {
			m.dispatchedTasks[scope.TaskID] = true
			m.stats.FirstTaskDispatches++
		}
		if scope.Epoch > 0 && scope.SessionID != "" {
			key := struct {
				session string
				epoch   int
			}{scope.SessionID, scope.Epoch}
			scope.firstAfterEpoch = !m.dispatchedEpochs[key]
			m.dispatchedEpochs[key] = true
		}
		if scope.coldStart {
			m.stats.ColdDispatches++
		}
		if scope.overlapCold {
			m.stats.OverlappingCold++
		}
		m.inFlightByPrefix[family]++
	}
	return nil
}

func (m *Meter) prefixColdLocked(family string, now time.Time) bool {
	last, seen := m.prefixLastSeen[family]
	return !seen || (m.cacheTTL > 0 && now.Sub(last) >= m.cacheTTL)
}

func (m *Meter) endDispatchLocked(scope RequestScope, usable bool) {
	if !scope.dispatched {
		return
	}
	m.inFlightByPrefix[scope.PrefixFamily]--
	if usable {
		m.prefixLastSeen[scope.PrefixFamily] = m.nowFn()
	}
}

// End settles a successful attempt without explicit scope metadata.
func (m *Meter) End(u Usage, prompt, output int) {
	m.EndWithScope(RequestScope{}, u, prompt, output)
}

// EndWithScope settles a successful attempt and records scoped (Request, Task,
// Session, Worker, Run) token and cold/hot cache accounting while preserving
// all Contract D budget settlement invariants. Returns whether this request was
// classified as cold start for its prefix family.
func (m *Meter) EndWithScope(scope RequestScope, u Usage, prompt, output int) (coldStart bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reserved -= prompt + output
	m.completedReqs++

	// Only embedded attempts have a known dispatch cohort. Non-dispatch meter
	// callers (e.g. synthetic samples) fall back to their settlement timestamp.
	family := scope.PrefixFamily
	if !scope.AgentInvocation {
		if family == "" {
			family = u.PrefixFamily
		}
		if family == "" {
			family = "default"
		}
		if scope.dispatched {
			coldStart = scope.coldStart
			m.endDispatchLocked(scope, true)
		} else {
			now := m.nowFn()
			coldStart = u.ColdStart || m.prefixColdLocked(family, now)
			m.prefixLastSeen[family] = now
		}
	}

	if scope.AgentInvocation || (prompt == 0 && output == 0 && u.presence == usageUnspecified) {
		if scope.NativeUsagePartial {
			m.stats.UsagePartial++
		}
		if !scope.NativeUsageKnown && u.PromptTokens == 0 && u.CompletionTokens == 0 {
			m.stats.Unmetered = true
		} else {
			m.stats.Observed = true
		}
		m.recordScopedLocked(scope, family, u, u, coldStart, false, false)
		return coldStart
	}
	switch u.presence {
	case usageMissing:
		m.stats.UsageMissing++
	case usagePartial:
		m.stats.UsagePartial++
	}
	if u.presence == usageMissing || u.presence == usagePartial {
		charge := m.settleUnknownLocked(u, prompt, output)
		m.recordScopedLocked(scope, family, u, charge, coldStart, false, true)
		return coldStart
	}
	m.recordScopedLocked(scope, family, u, u, coldStart, false, false)
	if m.budget.RequireReportedUsage && (output <= 0 || u.CompletionTokens > output || !u.CacheMeasured || u.CacheAnomaly) {
		m.blockBudget()
	}
	if m.budget.MaxTokens > 0 && m.stats.Total() > m.budget.MaxTokens-m.reserved {
		m.blockBudget()
	}
	return coldStart
}

func (m *Meter) recordScopedLocked(scope RequestScope, family string, raw, u Usage, coldStart, failed, estimated bool) {
	cached := max(raw.CachedTokens, raw.CacheReadTokens)
	badCache := cached < 0 || cached > raw.PromptTokens
	if badCache {
		raw.CacheAnomaly = true
		cached = 0
	}
	measured := !badCache && (!failed || scope.AgentInvocation) && (raw.CacheMeasured || (!scope.AgentInvocation && raw.presence == usageUnspecified && cached > 0))
	if !measured {
		cached = 0
	}
	u.CachedTokens, u.CacheReadTokens = cached, cached
	uncached := max(u.PromptTokens-cached, 0)
	var reportedInput, reportedOutput *int
	reported := 0
	inProcess := !scope.AgentInvocation && !failed && raw.presence == usageUnspecified
	completeNative := scope.NativeUsageKnown && !scope.NativeUsagePartial
	if raw.inputReported || inProcess || completeNative || measured {
		reported = raw.PromptTokens
		reportedInput = &reported
	}
	if raw.outputReported || inProcess || completeNative {
		output := raw.CompletionTokens
		reportedOutput = &output
	}
	m.reportedPrompt = addTokens(m.reportedPrompt, reported)

	m.stats.PromptTokens = addTokens(m.stats.PromptTokens, u.PromptTokens)
	m.stats.CachedTokens = addTokens(m.stats.CachedTokens, u.CachedTokens)
	m.stats.CacheReadTokens = addTokens(m.stats.CacheReadTokens, u.CacheReadTokens)
	m.stats.CacheWriteTokens = addTokens(m.stats.CacheWriteTokens, u.CacheWriteTokens)
	m.stats.UncachedInputTokens = addTokens(m.stats.UncachedInputTokens, uncached)
	m.stats.CompletionTokens = addTokens(m.stats.CompletionTokens, u.CompletionTokens)
	m.stats.ReasoningTokens = addTokens(m.stats.ReasoningTokens, u.ReasoningTokens)
	if raw.CacheAnomaly {
		m.stats.CacheAnomalies++
	}
	if measured {
		m.stats.CacheMeasuredRequests++
		m.hasMeasuredCache = true
		m.measuredPrompt = addTokens(m.measuredPrompt, raw.PromptTokens)
		m.measuredCached = addTokens(m.measuredCached, u.CachedTokens)
		if coldStart {
			m.stats.ColdPromptTokens = addTokens(m.stats.ColdPromptTokens, raw.PromptTokens)
			m.stats.ColdCachedTokens = addTokens(m.stats.ColdCachedTokens, u.CachedTokens)
		} else if !scope.AgentInvocation {
			m.stats.HotPromptTokens = addTokens(m.stats.HotPromptTokens, raw.PromptTokens)
			m.stats.HotCachedTokens = addTokens(m.stats.HotCachedTokens, u.CachedTokens)
		}
	}

	applyScope := func(tbl map[string]*ScopeStats, id string) {
		if id == "" {
			return
		}
		sc := tbl[id]
		if sc == nil {
			sc = &ScopeStats{ID: id}
			tbl[id] = sc
		}
		sc.Requests++
		if scope.AgentInvocation {
			sc.AgentInvocations++
		} else {
			sc.HTTPAttempts++
		}
		if failed {
			sc.Failed++
		}
		if !failed || scope.AgentInvocation && scope.NativeUsageKnown {
			sc.completedReqs++
		}
		sc.incomplete = sc.incomplete || estimated || scope.NativeUsagePartial
		sc.reportedPrompt = addTokens(sc.reportedPrompt, reported)
		sc.PromptTokens = addTokens(sc.PromptTokens, u.PromptTokens)
		sc.CachedTokens = addTokens(sc.CachedTokens, u.CachedTokens)
		sc.CacheReadTokens = addTokens(sc.CacheReadTokens, u.CacheReadTokens)
		sc.CacheWriteTokens = addTokens(sc.CacheWriteTokens, u.CacheWriteTokens)
		sc.UncachedInputTokens = addTokens(sc.UncachedInputTokens, uncached)
		sc.CompletionTokens = addTokens(sc.CompletionTokens, u.CompletionTokens)
		sc.ReasoningTokens = addTokens(sc.ReasoningTokens, u.ReasoningTokens)
		if measured {
			sc.CacheMeasuredRequests++
			sc.hasMeasuredRequests = true
			sc.measuredPrompt = addTokens(sc.measuredPrompt, raw.PromptTokens)
			sc.measuredCached = addTokens(sc.measuredCached, u.CachedTokens)
			if coldStart {
				sc.coldPrompt = addTokens(sc.coldPrompt, raw.PromptTokens)
				sc.coldCached = addTokens(sc.coldCached, u.CachedTokens)
			} else if !scope.AgentInvocation {
				sc.hotPrompt = addTokens(sc.hotPrompt, raw.PromptTokens)
				sc.hotCached = addTokens(sc.hotCached, u.CachedTokens)
			}
		}
	}
	applyScope(m.taskScopes, scope.TaskID)
	applyScope(m.sessionScopes, scope.SessionID)
	applyScope(m.workerScopes, scope.WorkerID)

	if len(m.requestRecords) < m.maxRequestRecords {
		m.requestRecords = append(m.requestRecords, RequestRecord{
			RequestID:            scope.RequestID,
			TaskID:               scope.TaskID,
			SessionID:            scope.SessionID,
			WorkerID:             scope.WorkerID,
			PrefixFamily:         family,
			Epoch:                scope.Epoch,
			ColdStart:            coldStart,
			OverlappingCold:      scope.overlapCold,
			FirstForTask:         scope.firstForTask,
			AgentInvocation:      scope.AgentInvocation,
			ObservedModel:        scope.ObservedModel,
			NativeSessionID:      scope.NativeSessionID,
			NativeUsagePartial:   scope.NativeUsagePartial,
			ReportedInputTokens:  reportedInput,
			ReportedOutputTokens: reportedOutput,
			FirstAfterEpoch:      scope.firstAfterEpoch,
			CacheWriteReported:   raw.CacheWriteReported,
			PromptTokens:         u.PromptTokens,
			CachedTokens:         u.CachedTokens,
			CacheWriteTokens:     u.CacheWriteTokens,
			UncachedInputTokens:  uncached,
			CompletionTokens:     u.CompletionTokens,
			ReasoningTokens:      u.ReasoningTokens,
			CacheMeasured:        measured,
			CacheHitRate:         weightedRate(cached, raw.PromptTokens, measured),
			Failed:               failed,
			Estimated:            estimated,
		})
	}
}

func (m *Meter) blockBudget() {
	// Sticky: already-admitted concurrent requests may still complete.
	m.stats.BudgetUncertain = true
}

func (m *Meter) settleUnknownLocked(u Usage, prompt, output int) Usage {
	m.stats.Estimated = true
	if m.budget.RequireReportedUsage || m.budget.MaxTokens > 0 && (output <= 0 || u.TotalTokens > addTokens(prompt, output) || u.PromptTokens > prompt || u.CompletionTokens > output) {
		m.blockBudget()
	}
	u.PromptTokens = max(u.PromptTokens, prompt)
	u.CompletionTokens = max(u.CompletionTokens, output, u.TotalTokens-u.PromptTokens)
	return u
}

func (m *Meter) failUnknown(prompt, output int) {
	m.failUnknownWithScope(RequestScope{}, prompt, output)
}

func (m *Meter) failUnknownWithScope(scope RequestScope, prompt, output int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reserved -= prompt + output
	m.endDispatchLocked(scope, false)
	m.stats.Failed++
	m.stats.UsageUnknownFailures++
	m.recordScopedLocked(scope, scope.PrefixFamily, Usage{}, m.settleUnknownLocked(Usage{}, prompt, output), scope.coldStart, true, true)
}

// Fail records an explicitly rejected attempt and releases its reservation.
func (m *Meter) Fail(prompt, output int) {
	m.FailWithScope(RequestScope{}, prompt, output)
}

// FailWithScope records an explicitly rejected attempt under scope.
func (m *Meter) FailWithScope(scope RequestScope, prompt, output int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reserved -= prompt + output
	m.endDispatchLocked(scope, false)
	m.stats.Failed++
	m.recordScopedLocked(scope, scope.PrefixFamily, Usage{}, Usage{}, scope.coldStart, true, false)
}

// FailAgentWithUsage retains native observations from a launched, failed CLI.
// These partial observations do not imply a complete bill or a successful task.
func (m *Meter) FailAgentWithUsage(scope RequestScope, u Usage) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stats.Failed++
	m.stats.UsagePartial++
	scope.NativeUsagePartial = true
	if scope.NativeUsageKnown {
		m.completedReqs++
		m.stats.Observed = true
	} else {
		m.stats.Unmetered = true
	}
	m.recordScopedLocked(scope, "", u, u, false, true, false)
}

// AddToolCalls counts executed tool calls.
func (m *Meter) AddToolCalls(n int) {
	m.AddToolCallsWithScope(RequestScope{}, n)
}

// AddToolCallsWithScope counts executed tool calls under scope.
func (m *Meter) AddToolCallsWithScope(scope RequestScope, n int) {
	if n <= 0 {
		return
	}
	m.mu.Lock()
	m.stats.ToolCalls += n
	add := func(tbl map[string]*ScopeStats, id string) {
		if id == "" {
			return
		}
		sc := tbl[id]
		if sc == nil {
			sc = &ScopeStats{ID: id}
			tbl[id] = sc
		}
		sc.ToolCalls += n
	}
	add(m.taskScopes, scope.TaskID)
	add(m.sessionScopes, scope.SessionID)
	add(m.workerScopes, scope.WorkerID)
	m.mu.Unlock()
}

// RecordEpochReset increments compaction and epoch-reset counters.
func (m *Meter) RecordEpochReset(scope RequestScope) {
	m.mu.Lock()
	m.stats.Compactions++
	m.stats.EpochResets++
	add := func(tbl map[string]*ScopeStats, id string) {
		if id == "" {
			return
		}
		sc := tbl[id]
		if sc == nil {
			sc = &ScopeStats{ID: id}
			tbl[id] = sc
		}
		sc.Compactions++
		sc.EpochResets++
	}
	add(m.taskScopes, scope.TaskID)
	add(m.sessionScopes, scope.SessionID)
	add(m.workerScopes, scope.WorkerID)
	m.mu.Unlock()
}

// AddObservedModelRequests counts inner model turns reported post-hoc by a
// structured external agent CLI (such as codex-json or omp-json).
func (m *Meter) AddObservedModelRequests(n int) {
	m.AddObservedTurnsWithScope(RequestScope{}, n)
}

// AddObservedTurnsWithScope records visible native turns, not HTTP attempts.
func (m *Meter) AddObservedTurnsWithScope(scope RequestScope, n int) {
	if n <= 0 {
		return
	}
	m.mu.Lock()
	m.stats.ObservedModelRequests += n
	for i, id := range [...]string{scope.TaskID, scope.SessionID, scope.WorkerID} {
		if id == "" {
			continue
		}
		tbl := [...]map[string]*ScopeStats{m.taskScopes, m.sessionScopes, m.workerScopes}[i]
		sc := tbl[id]
		if sc == nil {
			sc = &ScopeStats{ID: id}
			tbl[id] = sc
		}
		sc.ObservedModelRequests += n
	}
	m.mu.Unlock()
}

// Stats returns a snapshot with TokenMetering, TokenBudgetEnforced, and
// token-weighted Cache Hit Rates filled.
func (m *Meter) Stats() Stats {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.stats
	switch {
	case s.Unmetered:
		s.TokenMetering = MeteringUnmeasured
	case s.Observed:
		s.TokenMetering = MeteringObserved
	case s.Estimated:
		s.TokenMetering = MeteringEstimated
	default:
		s.TokenMetering = MeteringExact
	}
	s.TokenBudgetEnforced = m.budget.MaxTokens > 0 && !s.Unmetered && !s.Observed && !s.BudgetUncertain
	s.CacheTelemetry = classifyCacheTelemetry(s.CacheMeasuredRequests, m.completedReqs)
	s.CacheInputTokenCoverage = weightedRate(m.measuredPrompt, m.reportedPrompt, true)
	if m.completedReqs > 0 {
		s.CacheTelemetryCoverage = round2(float64(s.CacheMeasuredRequests) * 100.0 / float64(m.completedReqs))
	}
	s.MeasuredCacheHitRate = weightedRate(m.measuredCached, m.measuredPrompt, m.hasMeasuredCache)
	if s.CacheTelemetry == CacheTelemetryMeasured && m.stats.Failed == 0 && !m.stats.Estimated && !m.stats.Unmetered && m.stats.UsagePartial == 0 {
		s.OverallCacheHitRate = s.MeasuredCacheHitRate
	}
	s.ColdCacheHitRate = weightedRate(s.ColdCachedTokens, s.ColdPromptTokens, s.ColdPromptTokens > 0)
	s.HotCacheHitRate = weightedRate(s.HotCachedTokens, s.HotPromptTokens, s.HotPromptTokens > 0)
	return s
}

// Breakdown returns sorted snapshots of task, session, worker, and request
// accounting collected by this Meter.
func (m *Meter) Breakdown() ScopeBreakdown {
	m.mu.Lock()
	defer m.mu.Unlock()
	collect := func(tbl map[string]*ScopeStats) []ScopeStats {
		if len(tbl) == 0 {
			return nil
		}
		keys := make([]string, 0, len(tbl))
		for k := range tbl {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := make([]ScopeStats, 0, len(keys))
		for _, k := range keys {
			out = append(out, tbl[k].finalize())
		}
		return out
	}
	var reqs []RequestRecord
	if len(m.requestRecords) > 0 {
		reqs = append([]RequestRecord(nil), m.requestRecords...)
	}
	return ScopeBreakdown{
		Tasks:    collect(m.taskScopes),
		Sessions: collect(m.sessionScopes),
		Workers:  collect(m.workerScopes),
		Requests: reqs,
	}
}

// Exhausted reports whether the request or token budget has no room left for
// another request at all. It is the scheduler's check: a task dispatched after
// this point would fail with ErrBudget without doing any work.
func (m *Meter) Exhausted() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.budget.MaxRequests > 0 && m.stats.Requests >= m.budget.MaxRequests {
		return true
	}
	return m.stats.BudgetUncertain || m.budget.MaxTokens > 0 && m.stats.Total() >= m.budget.MaxTokens-m.reserved
}

func classifyCacheTelemetry(measured, completed int) string {
	if measured <= 0 {
		return CacheTelemetryUnmeasured
	}
	if completed > 0 && measured < completed {
		return CacheTelemetryPartial
	}
	return CacheTelemetryMeasured
}

func weightedRate(cached, prompt int, measured bool) *float64 {
	if !measured || prompt <= 0 {
		return nil
	}
	v := round2(float64(cached) * 100.0 / float64(prompt))
	return &v
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
