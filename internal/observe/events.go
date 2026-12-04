// Package observe implements RepoWiki's lightweight, stdlib-only runtime
// observability layer: structured events, concurrent-safe event bus, log
// redaction, reference pricing, persistent run storage, and live terminal
// rendering. It never starts a daemon, never writes raw prompts/source/secrets
// by default, and never blocks model execution.
package observe

import "time"

// SchemaVersion is the wire and on-disk schema version of Event records.
const SchemaVersion = 1

// Canonical runtime event types.
const (
	EventRunStarted         = "run.started"
	EventRunCompleted       = "run.completed"
	EventRunFailed          = "run.failed"
	EventRunInterrupted     = "run.interrupted"
	EventLogGap             = "log.gap"
	EventLogTruncated       = "log.truncated"
	EventRunEvidence        = "run.evidence"
	EventAgentStarted       = "agent.invocation.started"
	EventAgentCompleted     = "agent.invocation.completed"
	EventAgentFailed        = "agent.invocation.failed"
	EventAgentTurnStarted   = "agent.turn.started"
	EventAgentTurnCompleted = "agent.turn.completed"
	EventAgentTurnFailed    = "agent.turn.failed"
	EventAgentUsage         = "agent.usage.observed"

	EventWorkerStarted = "worker.started"
	EventWorkerIdle    = "worker.idle"
	EventWorkerStopped = "worker.stopped"

	EventTaskQueued    = "task.queued"
	EventTaskStarted   = "task.started"
	EventTaskCompleted = "task.completed"
	EventTaskFailed    = "task.failed"
	EventTaskRejected  = "task.rejected"
	EventTaskSkipped   = "task.skipped"

	EventSessionStarted   = "session.started"
	EventSessionReused    = "session.reused"
	EventSessionCompleted = "session.completed"

	EventRequestStarted   = "request.started"
	EventRequestCompleted = "request.completed"
	EventRequestFailed    = "request.failed"

	EventToolStarted   = "tool.started"
	EventToolCompleted = "tool.completed"
	EventToolFailed    = "tool.failed"

	EventCacheObserved     = "cache.observed"
	EventContextCompacted  = "context.compacted"
	EventContextEpochReset = "context.epoch_reset"

	EventValidationStarted   = "validation.started"
	EventValidationCompleted = "validation.completed"

	EventPublicationCompleted = "publication.completed"

	EventBudgetUpdated   = "budget.updated"
	EventBudgetExhausted = "budget.exhausted"
)

func IsRunTerminal(kind string) bool {
	return kind == EventRunCompleted || kind == EventRunFailed || kind == EventRunInterrupted
}

// UsageSnapshot captures sanitized token counts for one event.
type UsageSnapshot struct {
	InputTokens         int    `json:"input_tokens,omitempty"`
	CachedInputTokens   int    `json:"cached_input_tokens,omitempty"`
	UncachedInputTokens int    `json:"uncached_input_tokens,omitempty"`
	CacheReadTokens     int    `json:"cache_read_tokens,omitempty"`
	CacheWriteTokens    int    `json:"cache_write_tokens,omitempty"`
	OutputTokens        int    `json:"output_tokens,omitempty"`
	ReasoningTokens     int    `json:"reasoning_tokens,omitempty"`
	TotalTokens         int    `json:"total_tokens,omitempty"`
	TokenMetering       string `json:"token_metering,omitempty"`
	Estimated           bool   `json:"estimated,omitempty"`
}

// CacheSnapshot captures provider-reported cache telemetry for one event.
// HitRate is nil when cache telemetry is unmeasured (never 0 to mean unknown).
type CacheSnapshot struct {
	Telemetry    string       `json:"telemetry,omitempty"` // measured, partial, unmeasured
	ColdStart    bool         `json:"cold_start,omitempty"`
	PrefixFamily string       `json:"prefix_family,omitempty"`
	HitRate      *float64     `json:"hit_rate,omitempty"`
	CacheRead    int          `json:"cache_read,omitempty"`
	CacheWrite   int          `json:"cache_write,omitempty"`
	Uncached     int          `json:"uncached,omitempty"`
	Anomaly      bool         `json:"anomaly,omitempty"`
	Fields       []CacheField `json:"fields,omitempty"`
}

// CacheField is numeric wire evidence for a rejected count or a corroborated
// zero alias. Name is a fixed protocol field label, not provider-supplied text.
type CacheField struct {
	Name              string `json:"name"`
	Tokens            int    `json:"tokens"`
	CompatibilityZero bool   `json:"compatibility_zero,omitempty"`
}

// PrefixSnapshot carries client-side prefix diagnostic hashes and lengths only.
// Raw prompt contents and source code are never stored here.
type PrefixSnapshot struct {
	PromptVersion          string `json:"prompt_version,omitempty"`
	ToolSchemaVersion      string `json:"tool_schema_version,omitempty"`
	SystemPromptHash       string `json:"system_prompt_hash,omitempty"`
	ToolSchemaHash         string `json:"tool_schema_hash,omitempty"`
	ProjectContextHash     string `json:"project_context_hash,omitempty"`
	TaskPromptHash         string `json:"task_prompt_hash,omitempty"`
	ConversationPrefixHash string `json:"conversation_prefix_hash,omitempty"`
	// Byte/4 estimates over complete logical segments, not provider tokens.
	PrefixTokenEstimate int    `json:"prefix_token_estimate,omitempty"`
	LongestCommonPrefix int    `json:"longest_common_prefix,omitempty"`
	PrefixChangedAt     string `json:"prefix_changed_at,omitempty"`
	PrefixChangeReason  string `json:"prefix_change_reason,omitempty"`
}

// BudgetSnapshot records current budget usage and remaining allowance.
type BudgetSnapshot struct {
	MaxRequests       int  `json:"max_requests,omitempty"`
	UsedRequests      int  `json:"used_requests,omitempty"`
	RemainingRequests *int `json:"remaining_requests,omitempty"`
	MaxTokens         int  `json:"max_tokens,omitempty"`
	UsedTokens        int  `json:"used_tokens,omitempty"`
	RemainingTokens   *int `json:"remaining_tokens,omitempty"`
	BudgetUncertain   bool `json:"budget_uncertain,omitempty"`
	Enforced          bool `json:"enforced,omitempty"`
}

// Event is one immutable, schema-versioned runtime observability record.
type Event struct {
	SchemaVersion   int              `json:"schema_version"`
	Sequence        uint64           `json:"sequence"`
	Timestamp       time.Time        `json:"timestamp"`
	Type            string           `json:"type"`
	RunID           string           `json:"run_id"`
	TaskID          string           `json:"task_id,omitempty"`
	WorkerID        string           `json:"worker_id,omitempty"`
	SessionID       string           `json:"session_id,omitempty"`
	RequestID       string           `json:"request_id,omitempty"`
	InvocationID    string           `json:"invocation_id,omitempty"`
	TurnID          string           `json:"turn_id,omitempty"`
	Epoch           int              `json:"epoch,omitempty"`
	Executor        string           `json:"executor,omitempty"`
	RequestedModel  string           `json:"requested_model,omitempty"`
	ObservedModel   string           `json:"observed_model,omitempty"`
	ReasoningEffort string           `json:"reasoning_effort,omitempty"`
	Protocol        string           `json:"protocol,omitempty"`
	Status          string           `json:"status,omitempty"`
	DurationMs      int64            `json:"duration_ms,omitempty"`
	ErrorCode       string           `json:"error_code,omitempty"`
	HTTPStatus      int              `json:"http_status,omitempty"`
	Message         string           `json:"message,omitempty"`
	ToolName        string           `json:"tool_name,omitempty"`
	Usage           *UsageSnapshot   `json:"usage,omitempty"`
	Cache           *CacheSnapshot   `json:"cache,omitempty"`
	Prefix          *PrefixSnapshot  `json:"prefix,omitempty"`
	Budget          *BudgetSnapshot  `json:"budget,omitempty"`
	Meta            map[string]any   `json:"meta,omitempty"`
	Evidence        *EvidenceReceipt `json:"evidence,omitempty"`
	Plan            []PlannedTask    `json:"plan,omitempty"`
}

type PlannedTask struct {
	ID     string `json:"id"`
	Action string `json:"action"`
}
