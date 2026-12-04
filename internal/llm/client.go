// Package llm is RepoWiki's embedded model executor: a minimal client for
// OpenAI-compatible /chat/completions endpoints, a run-wide budget meter and a
// bounded read-only tool loop. It is used only when the user configured an
// endpoint and asked for generation; nothing else in RepoWiki calls a model.
package llm

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/edynasty/RepoWiki/internal/observe"
)

// Protocol names supported by the Direct API client. Protocols are decoupled
// from model vendors: any endpoint speaking either wire format works with any
// model name.
const (
	ProtocolOpenAIChat      = "openai-chat"
	ProtocolOpenAIResponses = "openai-responses"
)

// Message is one chat message in the OpenAI wire format.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	// ReasoningContent preserves provider reasoning output (for example
	// DeepSeek reasoning models) when assistant messages with tool calls must
	// echo reasoning_content back on subsequent turns.
	ReasoningContent string `json:"reasoning_content,omitempty"`
	// ToolCalls is set on assistant messages that call tools.
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	// ToolCallID is set on tool result messages.
	ToolCallID string `json:"tool_call_id,omitempty"`
	// toolVersion belongs to this specific complete tool result, not the wire.
	toolVersion string
	// toolState holds an opaque per-tool visibility token for this tool result
	// in the current context epoch (dropped automatically on epoch reset).
	toolState       string
	staticPrefix    bool // explicit immutable task prefix boundary
	projectContext  bool // explicit stable project context marker
	repairDirective bool // preserve the active user instruction across epoch resets
}

// StaticMessage marks a message as part of the immutable static task prefix
// preserved byte-identically across turns and context epoch resets.
func StaticMessage(role, content string) Message {
	return Message{Role: role, Content: content, staticPrefix: true}
}

// ProjectContextMessage marks the task-independent project context layer shared
// across tasks to maximize cross-task prompt cache reuse.
func ProjectContextMessage(content string) Message {
	return Message{Role: "user", Content: content, staticPrefix: true, projectContext: true}
}

// RepairMessage marks feedback that remains active until the next repair.
func RepairMessage(content string) Message {
	return Message{Role: "user", Content: content, repairDirective: true}
}

// MarshalJSON emits "content": null for an assistant message that only calls
// tools, as strict servers require, and the string otherwise.
func (m Message) MarshalJSON() ([]byte, error) {
	type wire struct {
		Role             string     `json:"role"`
		Content          *string    `json:"content"`
		ReasoningContent string     `json:"reasoning_content,omitempty"`
		ToolCalls        []ToolCall `json:"tool_calls,omitempty"`
		ToolCallID       string     `json:"tool_call_id,omitempty"`
	}
	w := wire{
		Role:             m.Role,
		ReasoningContent: m.ReasoningContent,
		ToolCalls:        m.ToolCalls,
		ToolCallID:       m.ToolCallID,
	}
	if !(m.Role == "assistant" && m.Content == "" && len(m.ToolCalls) > 0) {
		c := m.Content
		w.Content = &c
	}
	return json.Marshal(w)
}

// ToolCall is a function call requested by the model.
type ToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// ToolSpec declares a function tool.
type ToolSpec struct {
	Type     string `json:"type"`
	Function struct {
		Name        string          `json:"name"`
		Description string          `json:"description"`
		Parameters  json.RawMessage `json:"parameters"`
	} `json:"function"`
}

// Usage is token accounting reported by the server.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CachedTokens     int `json:"cached_tokens,omitempty"`
	CacheReadTokens  int `json:"cache_read_tokens,omitempty"`
	CacheWriteTokens int `json:"cache_write_tokens,omitempty"`
	CompletionTokens int `json:"completion_tokens"`
	ReasoningTokens  int `json:"reasoning_tokens,omitempty"`
	TotalTokens      int `json:"total_tokens"`
	// CacheMeasured requires a consistent reported cache read and input pair.
	CacheMeasured      bool `json:"cache_measured,omitempty"`
	CacheWriteReported bool `json:"cache_write_reported,omitempty"`
	// CacheAnomaly marks inconsistent provider cache counts (e.g. cached > prompt).
	CacheAnomaly bool `json:"cache_anomaly,omitempty"`
	// CacheFields records the wire evidence for an anomaly or tolerated zero alias.
	CacheFields []observe.CacheField `json:"cache_fields,omitempty"`
	// ColdStart / PrefixFamily optionally annotate cold/hot classification.
	ColdStart      bool   `json:"-"`
	PrefixFamily   string `json:"-"`
	inputReported  bool
	outputReported bool
	presence       usagePresence
}

type usagePresence uint8

const (
	usageUnspecified usagePresence = iota // in-process caller, not API wire data
	usageMissing
	usagePartial
	usageComplete
)

type wireTokenDetails struct {
	CachedTokens             *int `json:"cached_tokens"`
	CacheWriteTokens         *int `json:"cache_write_tokens"`
	CacheCreationInputTokens *int `json:"cache_creation_input_tokens"`
}

type wireOutputDetails struct {
	ReasoningTokens *int `json:"reasoning_tokens"`
}

type wireUsageExtras struct {
	PromptDetails            *wireTokenDetails
	OutputDetails            *wireOutputDetails
	PromptCacheHitTokens     *int // DeepSeek native cache hit field
	PromptCacheMissTokens    *int // DeepSeek native cache miss field
	CachedTokens             *int // top-level gateway alias
	CacheReadInputTokens     *int // Anthropic/OpenAI-compatible gateway field
	CacheCreationInputTokens *int // Anthropic/OpenAI-compatible gateway field
	Responses                bool // Responses uses input_tokens_details, not prompt_tokens_details
}

func apiUsage(input, output, total *int, details *wireTokenDetails) Usage {
	return apiUsageWithExtras(input, output, total, wireUsageExtras{PromptDetails: details})
}

func apiUsageWithExtras(input, output, total *int, ex wireUsageExtras) Usage {
	u := Usage{presence: usageMissing}
	if input != nil || output != nil || total != nil ||
		ex.PromptDetails != nil || ex.OutputDetails != nil ||
		ex.PromptCacheHitTokens != nil || ex.PromptCacheMissTokens != nil ||
		ex.CachedTokens != nil || ex.CacheReadInputTokens != nil || ex.CacheCreationInputTokens != nil {
		u.presence = usagePartial
	}
	u.inputReported = input != nil && *input >= 0
	if u.inputReported {
		u.PromptTokens = *input
	}
	u.outputReported = output != nil && *output >= 0
	if u.outputReported {
		u.CompletionTokens = *output
	}
	u.TotalTokens = addTokens(u.PromptTokens, u.CompletionTokens)
	if input != nil && output != nil && *input >= 0 && *output >= 0 && (total == nil || *total == u.TotalTokens) {
		u.presence = usageComplete
	}
	if total != nil {
		u.TotalTokens = max(u.TotalTokens, *total)
	}

	// Only Chat's corroborated gateway shape can establish a zero read alias
	// as a serializer default. Responses has no such wire contract.
	// Neither a positive alias nor a cache-write count can override native zero.
	var details wireTokenDetails
	if ex.PromptDetails != nil {
		details = *ex.PromptDetails
	}
	hit, miss := ex.PromptCacheHitTokens, ex.PromptCacheMissTokens
	readAliases := [...]cacheCount{{"cached_tokens", ex.CachedTokens}, {"cache_read_input_tokens", ex.CacheReadInputTokens}}
	detailsName := "prompt_tokens_details"
	if ex.Responses {
		detailsName = "input_tokens_details"
	}
	nativeReads := [...]cacheCount{{detailsName + ".cached_tokens", details.CachedTokens}, {"prompt_cache_hit_tokens", hit}}
	writes := [...]cacheCount{{detailsName + ".cache_write_tokens", details.CacheWriteTokens}, {detailsName + ".cache_creation_input_tokens", details.CacheCreationInputTokens}, {"cache_creation_input_tokens", ex.CacheCreationInputTokens}}
	fullPartition := !ex.Responses && u.presence == usageComplete && total != nil && *total >= 0 &&
		u.PromptTokens <= *total && u.CompletionTokens == *total-u.PromptTokens &&
		details.CachedTokens != nil && hit != nil && miss != nil && *hit > 0 &&
		*details.CachedTokens == *hit && *miss >= 0 && *miss <= u.PromptTokens && *hit == u.PromptTokens-*miss

	var read, write *int
	var badRead, badWrite, compatible bool
	for _, f := range nativeReads {
		mergeCacheCount(&read, f.value, &badRead)
	}
	for _, alias := range readAliases {
		if fullPartition && alias.value != nil && *alias.value == 0 {
			compatible = true
			continue
		}
		mergeCacheCount(&read, alias.value, &badRead)
	}
	for _, f := range writes {
		mergeCacheCount(&write, f.value, &badWrite)
	}
	if read != nil && u.inputReported && *read > u.PromptTokens {
		badRead = true
	}
	if miss != nil && (*miss < 0 || (u.inputReported && (*miss > u.PromptTokens || (read != nil && *read != u.PromptTokens-*miss)))) {
		badRead = true
	}
	if write != nil && u.inputReported && *write > u.PromptTokens {
		badWrite = true
	}
	u.CacheAnomaly = badRead || badWrite
	if read != nil && !badRead && u.inputReported {
		u.CachedTokens, u.CacheReadTokens, u.CacheMeasured = *read, *read, true
	}
	if write != nil && !badWrite {
		u.CacheWriteTokens, u.CacheWriteReported = *write, true
	}
	if badRead || compatible {
		u.recordCacheFields(nativeReads[:], false)
		u.recordCacheFields([]cacheCount{{"prompt_cache_miss_tokens", miss}}, false)
		u.recordCacheFields(readAliases[:], compatible && !badRead)
	}
	if badWrite {
		u.recordCacheFields(writes[:], false)
	}

	// Parse reasoning tokens when reported.
	if ex.OutputDetails != nil && ex.OutputDetails.ReasoningTokens != nil {
		if rsn := *ex.OutputDetails.ReasoningTokens; rsn >= 0 && u.outputReported && rsn <= u.CompletionTokens {
			u.ReasoningTokens = rsn
		} else {
			u.presence = usagePartial
		}
	}
	return u
}

type cacheCount struct {
	name  string
	value *int
}

func mergeCacheCount(dst **int, value *int, bad *bool) {
	if value == nil {
		return
	}
	if *value < 0 || (*dst != nil && **dst != *value) {
		*bad = true
		return
	}
	*dst = value
}

func (u *Usage) recordCacheFields(fields []cacheCount, compatibleZero bool) {
	for _, f := range fields {
		if f.value != nil {
			u.CacheFields = append(u.CacheFields, observe.CacheField{
				Name: f.name, Tokens: *f.value, CompatibilityZero: compatibleZero && *f.value == 0,
			})
		}
	}
}

// Request is a chat completion request.
type Request struct {
	Messages []Message  `json:"messages"`
	Tools    []ToolSpec `json:"tools,omitempty"`
	// ToolChoice optionally overrides the wire tool_choice ("auto" or "none").
	// Keeping Tools byte-identical with ToolChoice="none" on the final turn
	// preserves static prefix cache on OpenAI and DeepSeek endpoints.
	ToolChoice  string   `json:"-"`
	MaxTokens   int      `json:"-"`
	Temperature *float64 `json:"-"`
	// ContextTokens is an optional per-request client-estimated input context
	// budget. When both Config.ContextTokens and Request.ContextTokens are set,
	// the stricter (smaller) limit applies; a request never enlarges the
	// client's configured budget.
	ContextTokens int `json:"-"`
	// PromptCacheKey optionally routes requests with identical prefixes to the
	// same warm cache bucket on endpoints whose cache capability supports it.
	PromptCacheKey string `json:"-"`
	// Scope optionally annotates Request/Task/Session/Worker/PrefixFamily
	// accounting and runtime events (falls back to RequestScopeFrom(ctx)).
	Scope RequestScope `json:"-"`
	// Prefix optionally carries sanitized client-side prefix diagnostic hashes
	// for emitted runtime events (never sent over the wire).
	Prefix *observe.PrefixSnapshot `json:"-"`
}

// Response is the first choice of a completion.
type Response struct {
	Message      Message
	FinishReason string
	Usage        Usage
	// Model is the model identifier reported back by the endpoint, if any.
	Model           string
	nativeReasoning bool // Responses item that this stateless adapter cannot replay
}

// Config configures a Client.
type Config struct {
	// Protocol selects the wire format: ProtocolOpenAIChat (default) or
	// ProtocolOpenAIResponses.
	Protocol string
	BaseURL  string
	APIKey   string
	Model    string
	// Headers are sent with every request (for gateways that need them).
	Headers map[string]string
	// MaxOutputTokens per request (sent as max_tokens / max_output_tokens; 0 omits it).
	MaxOutputTokens int
	// ContextTokens is the client-estimated per-request input context budget
	// enforced before every HTTP dispatch (0 disables client-level context cap).
	ContextTokens int
	Temperature   *float64
	// ReasoningEffort is an optional reasoning effort level (for example
	// "low", "medium", "high") sent to models that support it.
	ReasoningEffort string
	// Timeout bounds one HTTP attempt (default 5 minutes).
	Timeout time.Duration
	// MaxAttempts bounds attempts per request for retryable failures
	// (default 4).
	MaxAttempts int
	// MaxBackoff caps the wait between attempts (default 60s).
	MaxBackoff time.Duration
	// Cache configures optional provider-aware prompt cache parameters.
	// Zero value defaults to automatic capability-gated behavior.
	Cache CacheConfig
	// CacheIdentity is the non-secret profile/account namespace.
	CacheIdentity string
	// FinalToolChoice selects "none" or "omit" for API gateways.
	FinalToolChoice string
	// Observer optionally receives structured runtime events.
	Observer *observe.Bus
}

// CacheConfig controls optional capability-gated provider cache parameters.
type CacheConfig struct {
	// Enabled is "auto" (default), "on", or "off".
	Enabled string
	// Key is a namespace salt, never the raw wire key.
	Key string
	// Retention optionally sets prompt_cache_retention (e.g. "in_memory", "24h")
	// when supported by the target endpoint.
	Retention string
}

// Client calls one endpoint. Every HTTP attempt, including retries, is
// charged to the Meter before it is sent.
type Client struct {
	cfg           Config
	cacheCaps     CacheCapabilities
	configErr     error
	http          *http.Client
	meter         *Meter
	sleep         func(context.Context, time.Duration) error
	mu            sync.Mutex
	observedModel string
	reqSeq        atomic.Uint64
	observer      *observe.Bus
}

// NewClient returns a client charging meter (which may be shared).
func NewClient(cfg Config, meter *Meter) *Client {
	if cfg.Protocol == "" {
		cfg.Protocol = ProtocolOpenAIChat
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 5 * time.Minute
	}
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = 4
	}
	if cfg.MaxBackoff <= 0 {
		cfg.MaxBackoff = time.Minute
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	// Disable automatic Accept-Encoding: gzip injection so gateways that mishandle
	// compressed upstream responses default to identity; once() still transparently
	// decompresses Content-Encoding: gzip responses (with a size cap) if a server
	// sends gzip anyway or if the caller explicitly configures Accept-Encoding.
	var transport http.RoundTripper
	if dt, ok := http.DefaultTransport.(*http.Transport); ok {
		cl := dt.Clone()
		cl.DisableCompression = true
		transport = cl
	}
	// Never follow a redirect: the client sends the prompt and custom header
	// credentials (api-key, x-api-key) that Go does not strip when a redirect
	// changes host. Returning http.ErrUseLastResponse surfaces the 3xx as a
	// non-retryable StatusError instead.
	httpClient := &http.Client{
		Timeout:   cfg.Timeout,
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	caps := DetectCacheCapabilities(cfg)
	return &Client{cfg: cfg, cacheCaps: caps, configErr: validateCacheConfig(cfg, caps), http: httpClient, meter: meter, sleep: sleepCtx, observer: cfg.Observer}
}

// PriceRoute returns the resolved API base URL for local exact rate matching.
// It must not be emitted in run telemetry.
func (c *Client) PriceRoute() string { return c.cfg.BaseURL }

// SetObserver attaches or replaces the optional runtime event bus.
func (c *Client) SetObserver(bus *observe.Bus) {
	c.mu.Lock()
	c.observer = bus
	c.mu.Unlock()
}

func (c *Client) getObserver() *observe.Bus {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.observer
}

// Protocol returns the active protocol name.
func (c *Client) Protocol() string { return c.cfg.Protocol }

// outputTokens is the completion allowance the request carries: its own
// max_tokens when set, else the client default. It is what Meter reserves.
func (c *Client) outputTokens(req Request) int {
	if req.MaxTokens > 0 {
		return req.MaxTokens
	}
	return max(0, c.cfg.MaxOutputTokens)
}

// effectiveContextTokens returns the active client-estimated input context
// budget for req (0 means unbounded). A request may tighten the client's
// configured limit, never enlarge it.
func (c *Client) effectiveContextTokens(req Request) int {
	switch {
	case c.cfg.ContextTokens > 0 && req.ContextTokens > 0:
		return min(c.cfg.ContextTokens, req.ContextTokens)
	case req.ContextTokens > 0:
		return req.ContextTokens
	default:
		return c.cfg.ContextTokens
	}
}

// EstimateRequest serializes req in the client's active wire protocol and
// returns its client-estimated input token count.
func (c *Client) EstimateRequest(req Request) (int, error) {
	body, err := c.body(req)
	if err != nil {
		return 0, err
	}
	return EstimateRequestTokens(body), nil
}

// Model returns the configured (requested) model name.
func (c *Client) Model() string { return c.cfg.Model }

// ReasoningEffort returns the configured reasoning effort, if any.
func (c *Client) ReasoningEffort() string { return c.cfg.ReasoningEffort }

// ObservedModel returns the model identifier reported back by the endpoint,
// or empty when the server did not return a model field.
func (c *Client) ObservedModel() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.observedModel
}

func (c *Client) recordObservedModel(m string) {
	m = strings.TrimSpace(m)
	if m == "" {
		return
	}
	c.mu.Lock()
	c.observedModel = m
	c.mu.Unlock()
}

// StatusError is a non-2xx response.
type StatusError struct {
	Status     int
	RetryAfter time.Duration
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("model endpoint returned HTTP %d", e.Status)
}

func retryable(err error) bool {
	var se *StatusError
	if errors.As(err, &se) {
		return se.Status == 408 || se.Status == 409 || se.Status == 429 || se.Status >= 500
	}
	var pe *ProtocolError
	if errors.As(err, &pe) {
		return false
	}
	// Network errors and timeouts of one attempt.
	return !errors.Is(err, context.Canceled) && !errors.Is(err, ErrBudget) && !errors.Is(err, ErrContextBudget)
}

// ProtocolError is a response that does not follow the chat completions
// format. Retrying would not help.
type ProtocolError struct{ Code string }

func (e *ProtocolError) Error() string {
	switch e.Code {
	case "invalid_gzip":
		return "invalid model response: invalid gzip"
	case "malformed_json":
		return "invalid model response: malformed JSON"
	case "truncated_sse":
		return "invalid model response: truncated event stream"
	case "invalid_sse":
		return "invalid model response: invalid event stream"
	case "response_too_large":
		return "invalid model response: size limit exceeded"
	case "incomplete_response":
		return "invalid model response: response body did not finish"
	case "unsupported_response_stream":
		return "invalid model response: Responses protocol requires JSON"
	case "provider_error":
		return "invalid model response: provider reported an error"
	case "missing_output":
		return "invalid model response: missing assistant output"
	case "unsupported_tool_choice":
		return "model route does not support tool_choice none; omit tools on the final request"
	case "unsupported_responses_reasoning":
		return "Responses tool continuation with native reasoning items is not supported"
	default:
		return "invalid model request or response"
	}
}

// TransportError does not retain URLs, headers, or external error text.
type TransportError struct{}

func (*TransportError) Error() string { return "model endpoint transport failed" }

// Diagnostic identifies errors safe to publish without copying a cause's text.
func Diagnostic(err error) (code string, status int, message string) {
	var se *StatusError
	var pe *ProtocolError
	var te *TransportError
	switch {
	case errors.As(err, &se):
		return fmt.Sprintf("http_%d", se.Status), se.Status, se.Error()
	case errors.As(err, &pe):
		return "model_protocol_error", 0, pe.Error()
	case errors.As(err, &te):
		return "model_transport_error", 0, te.Error()
	case errors.Is(err, ErrContextBudget):
		return "context_budget", 0, ErrContextBudget.Error()
	case errors.Is(err, ErrBudget):
		return "budget_exhausted", 0, ErrBudget.Error()
	case errors.Is(err, ErrNoAnswer):
		return "no_model_answer", 0, ErrNoAnswer.Error()
	case errors.Is(err, context.Canceled):
		return "canceled", 0, "execution canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline_exceeded", 0, "execution deadline exceeded"
	default:
		return "execution_error", 0, "execution failed"
	}
}

// Complete sends one request, retrying transient failures with exponential
// backoff that honours Retry-After. Every request passes unified context-budget
// admission and cumulative Meter reservation BEFORE any HTTP attempt is sent.
func (c *Client) Complete(ctx context.Context, req Request) (*Response, error) {
	if c.configErr != nil {
		return nil, c.configErr
	}
	body, err := c.body(req)
	if err != nil {
		var pe *ProtocolError
		if errors.As(err, &pe) {
			return nil, err
		}
		return nil, &ProtocolError{Code: "invalid_request"}
	}
	estimate := EstimateRequestTokens(body)
	if limit := c.effectiveContextTokens(req); limit > 0 && estimate > limit {
		return nil, fmt.Errorf("%w: estimated request size %d tokens exceeds configured context budget %d tokens", ErrContextBudget, estimate, limit)
	}
	// The budget reserves the prompt and the whole completion the request may
	// produce; the meter settles against reported usage or the reserved allowance.
	output := c.outputTokens(req)
	scope := req.Scope
	if ctxScope := RequestScopeFrom(ctx); scope.TaskID == "" && scope.SessionID == "" && scope.WorkerID == "" && scope.PrefixFamily == "" {
		scope = ctxScope
	} else {
		if scope.RunID == "" {
			scope.RunID = ctxScope.RunID
		}
		if scope.TaskID == "" {
			scope.TaskID = ctxScope.TaskID
		}
		if scope.SessionID == "" {
			scope.SessionID = ctxScope.SessionID
		}
		if scope.WorkerID == "" {
			scope.WorkerID = ctxScope.WorkerID
		}
		if scope.PrefixFamily == "" {
			scope.PrefixFamily = ctxScope.PrefixFamily
		}
		if scope.Epoch == 0 {
			scope.Epoch = ctxScope.Epoch
		}
	}
	bus := c.getObserver()
	var lastErr error
	for attempt := 1; attempt <= c.cfg.MaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		attemptScope := scope
		if attemptScope.RequestID == "" {
			attemptScope.RequestID = fmt.Sprintf("req-%d", c.reqSeq.Add(1))
		} else if attempt > 1 {
			attemptScope.RequestID = fmt.Sprintf("%s-a%d", attemptScope.RequestID, attempt)
		}
		if err := c.meter.Dispatch(&attemptScope, estimate, output); err != nil {
			if bus != nil && errors.Is(err, ErrBudget) {
				snap := c.meter.BudgetSnapshot()
				bus.Emit(observe.Event{
					Type:            observe.EventBudgetExhausted,
					TaskID:          scope.TaskID,
					WorkerID:        scope.WorkerID,
					SessionID:       scope.SessionID,
					Epoch:           scope.Epoch,
					RequestedModel:  c.cfg.Model,
					ReasoningEffort: c.cfg.ReasoningEffort,
					Protocol:        c.cfg.Protocol,
					Status:          "exhausted",
					ErrorCode:       "budget_exhausted",
					Message:         ErrBudget.Error(),
					Budget:          &snap,
				})
			}
			return nil, err
		}
		start := time.Now()
		if bus != nil {
			bud := c.meter.BudgetSnapshot()
			bus.Emit(observe.Event{
				Type:            observe.EventRequestStarted,
				TaskID:          attemptScope.TaskID,
				WorkerID:        attemptScope.WorkerID,
				SessionID:       attemptScope.SessionID,
				RequestID:       attemptScope.RequestID,
				Epoch:           attemptScope.Epoch,
				RequestedModel:  c.cfg.Model,
				ReasoningEffort: c.cfg.ReasoningEffort,
				Protocol:        c.cfg.Protocol,
				Status:          "running",
				Prefix:          req.Prefix,
				Budget:          &bud,
				Meta:            map[string]any{"attempt": attempt, "estimated_input_tokens": estimate},
			})
		}
		resp, err := c.once(ctx, body)
		durMs := time.Since(start).Milliseconds()
		if err == nil {
			resp.Model = observe.SafeLabel(resp.Model)
			c.recordObservedModel(resp.Model)
			attemptScope.ObservedModel = resp.Model
			coldStart := c.meter.EndWithScope(attemptScope, resp.Usage, estimate, output)
			signalAttemptSettled(ctx)
			if bus != nil {
				st := c.meter.Stats()
				bud := c.meter.BudgetSnapshot()
				uncached := max(resp.Usage.PromptTokens-resp.Usage.CachedTokens, 0)
				cacheTelemetry := CacheTelemetryUnmeasured
				if resp.Usage.CacheMeasured {
					cacheTelemetry = CacheTelemetryMeasured
				}
				var reqHitRate *float64
				if resp.Usage.CacheMeasured && resp.Usage.PromptTokens > 0 {
					r := round2(float64(resp.Usage.CachedTokens) * 100.0 / float64(resp.Usage.PromptTokens))
					reqHitRate = &r
				}
				uSnap := &observe.UsageSnapshot{
					InputTokens:         resp.Usage.PromptTokens,
					CachedInputTokens:   resp.Usage.CachedTokens,
					UncachedInputTokens: uncached,
					CacheReadTokens:     resp.Usage.CacheReadTokens,
					CacheWriteTokens:    resp.Usage.CacheWriteTokens,
					OutputTokens:        resp.Usage.CompletionTokens,
					ReasoningTokens:     resp.Usage.ReasoningTokens,
					TotalTokens:         resp.Usage.TotalTokens,
					TokenMetering:       st.TokenMetering,
					Estimated:           resp.Usage.presence == usageMissing || resp.Usage.presence == usagePartial,
				}
				cSnap := &observe.CacheSnapshot{
					Telemetry:    cacheTelemetry,
					ColdStart:    coldStart,
					PrefixFamily: attemptScope.PrefixFamily,
					HitRate:      reqHitRate,
					CacheRead:    resp.Usage.CacheReadTokens,
					CacheWrite:   resp.Usage.CacheWriteTokens,
					Uncached:     uncached,
					Anomaly:      resp.Usage.CacheAnomaly,
					Fields:       resp.Usage.CacheFields,
				}
				bus.Emit(observe.Event{
					Type:            observe.EventRequestCompleted,
					TaskID:          attemptScope.TaskID,
					WorkerID:        attemptScope.WorkerID,
					SessionID:       attemptScope.SessionID,
					RequestID:       attemptScope.RequestID,
					Epoch:           attemptScope.Epoch,
					RequestedModel:  c.cfg.Model,
					ObservedModel:   resp.Model,
					ReasoningEffort: c.cfg.ReasoningEffort,
					Protocol:        c.cfg.Protocol,
					Status:          "completed",
					DurationMs:      durMs,
					Usage:           uSnap,
					Cache:           cSnap,
					Prefix:          req.Prefix,
					Budget:          &bud,
				})
				bus.Emit(observe.Event{
					Type:            observe.EventCacheObserved,
					TaskID:          attemptScope.TaskID,
					WorkerID:        attemptScope.WorkerID,
					SessionID:       attemptScope.SessionID,
					RequestID:       attemptScope.RequestID,
					Epoch:           attemptScope.Epoch,
					RequestedModel:  c.cfg.Model,
					ObservedModel:   resp.Model,
					ReasoningEffort: c.cfg.ReasoningEffort,
					Protocol:        c.cfg.Protocol,
					Status:          cacheTelemetry,
					Cache:           cSnap,
					Prefix:          req.Prefix,
				})
				bus.Emit(observe.Event{
					Type:     observe.EventBudgetUpdated,
					TaskID:   attemptScope.TaskID,
					WorkerID: attemptScope.WorkerID,
					Budget:   &bud,
				})
			}
			return resp, nil
		}
		var status *StatusError
		if errors.As(err, &status) && status.Status < 500 && status.Status != http.StatusRequestTimeout {
			c.meter.FailWithScope(attemptScope, estimate, output) // explicit rejection (e.g. rate limit)
		} else {
			c.meter.failUnknownWithScope(attemptScope, estimate, output) // dispatch or billing outcome uncertain
		}
		signalAttemptSettled(ctx)
		if bus != nil {
			errCode, httpStatus, message := Diagnostic(err)
			bud := c.meter.BudgetSnapshot()
			bus.Emit(observe.Event{
				Type:            observe.EventRequestFailed,
				TaskID:          attemptScope.TaskID,
				WorkerID:        attemptScope.WorkerID,
				SessionID:       attemptScope.SessionID,
				RequestID:       attemptScope.RequestID,
				Epoch:           attemptScope.Epoch,
				RequestedModel:  c.cfg.Model,
				ReasoningEffort: c.cfg.ReasoningEffort,
				Protocol:        c.cfg.Protocol,
				Status:          "failed",
				DurationMs:      durMs,
				ErrorCode:       errCode,
				HTTPStatus:      httpStatus,
				Message:         message,
				Budget:          &bud,
			})
		}
		lastErr = err
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if !retryable(err) || attempt == c.cfg.MaxAttempts {
			break
		}
		wait := backoff(attempt, c.cfg.MaxBackoff)
		var se *StatusError
		if errors.As(err, &se) && se.RetryAfter > 0 {
			wait = min(se.RetryAfter, c.cfg.MaxBackoff)
		}
		if err := c.sleep(ctx, wait); err != nil {
			return nil, err
		}
	}
	return nil, lastErr
}

func (c *Client) body(req Request) ([]byte, error) {
	if c.configErr != nil {
		return nil, c.configErr
	}
	if len(req.Tools) > 0 && req.ToolChoice == "none" && !c.cacheCaps.SupportsToolChoiceNone {
		return nil, &ProtocolError{Code: "unsupported_tool_choice"}
	}
	switch c.cfg.Protocol {
	case "", ProtocolOpenAIChat:
		return c.chatBody(req)
	case ProtocolOpenAIResponses:
		return c.responsesBody(req)
	default:
		return nil, &ProtocolError{Code: "unsupported_protocol"}
	}
}

func (c *Client) chatBody(req Request) ([]byte, error) {
	payload := map[string]any{
		"model":    c.cfg.Model,
		"messages": req.Messages,
		"stream":   false,
	}
	if len(req.Tools) > 0 {
		payload["tools"] = req.Tools
		choice := req.ToolChoice
		if choice == "" {
			choice = "auto"
		}
		payload["tool_choice"] = choice
	}
	if n := req.MaxTokens; n > 0 {
		payload["max_tokens"] = n
	} else if c.cfg.MaxOutputTokens > 0 {
		payload["max_tokens"] = c.cfg.MaxOutputTokens
	}
	if t := req.Temperature; t != nil {
		payload["temperature"] = *t
	} else if c.cfg.Temperature != nil {
		payload["temperature"] = *c.cfg.Temperature
	}
	if c.cfg.ReasoningEffort != "" {
		payload["reasoning_effort"] = c.cfg.ReasoningEffort
	}
	c.applyCacheParams(payload, req)
	return json.Marshal(payload)
}

func (c *Client) endpointURL() string {
	if c.cfg.Protocol == ProtocolOpenAIResponses {
		return c.cfg.BaseURL + "/responses"
	}
	return c.cfg.BaseURL + "/chat/completions"
}

func (c *Client) once(ctx context.Context, body []byte) (*Response, error) {
	hreq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpointURL(), bytes.NewReader(body))
	if err != nil {
		return nil, &ProtocolError{Code: "invalid_request"}
	}
	hreq.Header.Set("Content-Type", "application/json")
	hreq.Header.Set("Accept", "application/json")
	if c.cfg.APIKey != "" {
		hreq.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	}
	for k, v := range c.cfg.Headers {
		hreq.Header.Set(k, v)
	}
	if hreq.Header.Get("Accept-Encoding") == "" {
		hreq.Header.Set("Accept-Encoding", "identity")
	}
	hresp, err := c.http.Do(hreq)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, &TransportError{}
	}
	defer hresp.Body.Close()
	if hresp.StatusCode < 200 || hresp.StatusCode > 299 {
		return nil, &StatusError{Status: hresp.StatusCode, RetryAfter: parseRetryAfter(hresp.Header.Get("Retry-After"))}
	}
	data, err := readResponseBody(hresp)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}
	ct := hresp.Header.Get("Content-Type")
	if c.cfg.Protocol == ProtocolOpenAIResponses {
		if isSSEPayload(ct, data) {
			return nil, &ProtocolError{Code: "unsupported_response_stream"}
		}
		return parseResponsesPayload(data)
	}
	if isSSEPayload(ct, data) {
		return parseChatSSEPayload(data)
	}
	return parseChatPayload(data)
}

const maxResponseBytes = 32 << 20

func readResponseBody(hresp *http.Response) ([]byte, error) {
	// Read one byte beyond each limit: a valid prefix is not a complete body.
	raw := &io.LimitedReader{R: hresp.Body, N: maxResponseBytes + 1}
	var body io.Reader = raw
	compressed := strings.EqualFold(strings.TrimSpace(hresp.Header.Get("Content-Encoding")), "gzip")
	if compressed {
		gz, err := gzip.NewReader(raw)
		if raw.N == 0 {
			return nil, &ProtocolError{Code: "response_too_large"}
		}
		if err != nil {
			return nil, &ProtocolError{Code: "invalid_gzip"}
		}
		defer gz.Close()
		body = io.LimitReader(gz, maxResponseBytes+1)
	}
	data, err := io.ReadAll(body)
	if len(data) > maxResponseBytes || raw.N == 0 {
		return nil, &ProtocolError{Code: "response_too_large"}
	}
	if err != nil {
		if compressed {
			return nil, &ProtocolError{Code: "invalid_gzip"}
		}
		// A successful HTTP status was received. Do not resend an attempt
		// whose provider-side usage is already possible.
		return nil, &ProtocolError{Code: "incomplete_response"}
	}
	return data, nil
}

type chatWireUsage struct {
	PromptTokens             *int               `json:"prompt_tokens"`
	CompletionTokens         *int               `json:"completion_tokens"`
	TotalTokens              *int               `json:"total_tokens"`
	PromptTokensDetails      *wireTokenDetails  `json:"prompt_tokens_details"`
	CompletionTokensDetails  *wireOutputDetails `json:"completion_tokens_details"`
	PromptCacheHitTokens     *int               `json:"prompt_cache_hit_tokens"`
	PromptCacheMissTokens    *int               `json:"prompt_cache_miss_tokens"`
	CachedTokens             *int               `json:"cached_tokens"`
	CacheReadInputTokens     *int               `json:"cache_read_input_tokens"`
	CacheCreationInputTokens *int               `json:"cache_creation_input_tokens"`
}

func (w *chatWireUsage) toUsage() Usage {
	return apiUsageWithExtras(w.PromptTokens, w.CompletionTokens, w.TotalTokens, wireUsageExtras{
		PromptDetails:            w.PromptTokensDetails,
		OutputDetails:            w.CompletionTokensDetails,
		PromptCacheHitTokens:     w.PromptCacheHitTokens,
		PromptCacheMissTokens:    w.PromptCacheMissTokens,
		CachedTokens:             w.CachedTokens,
		CacheReadInputTokens:     w.CacheReadInputTokens,
		CacheCreationInputTokens: w.CacheCreationInputTokens,
	})
}

func parseChatPayload(data []byte) (*Response, error) {
	var wire struct {
		Model   string `json:"model"`
		Choices []struct {
			Message      Message `json:"message"`
			FinishReason string  `json:"finish_reason"`
		} `json:"choices"`
		Usage chatWireUsage   `json:"usage"`
		Error json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return nil, &ProtocolError{Code: "malformed_json"}
	}
	if len(wire.Error) != 0 && string(wire.Error) != "null" {
		return nil, &ProtocolError{Code: "provider_error"}
	}
	if len(wire.Choices) == 0 {
		return nil, &ProtocolError{Code: "missing_output"}
	}
	ch := wire.Choices[0]
	for i, tc := range ch.Message.ToolCalls {
		if tc.Type == "" {
			ch.Message.ToolCalls[i].Type = "function"
		}
	}
	if !validToolCallIDs(ch.Message.ToolCalls) {
		return nil, &ProtocolError{Code: "invalid_tool_call_id"}
	}
	usage := wire.Usage.toUsage()
	return &Response{Message: ch.Message, FinishReason: ch.FinishReason, Usage: usage, Model: strings.TrimSpace(wire.Model)}, nil
}

func parseRetryAfter(v string) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if n, err := strconv.Atoi(v); err == nil && n >= 0 {
		return time.Duration(n) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

func backoff(attempt int, maxWait time.Duration) time.Duration {
	base := time.Second << (attempt - 1)
	jitter := time.Duration(rand.Int64N(int64(base/2) + 1))
	return min(base+jitter, maxWait)
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// EstimateRequestTokens approximates the prompt size of a serialized request
// (about four bytes per token for JSON-wrapped text).
func EstimateRequestTokens(body []byte) int { return len(body)/4 + 1 }
