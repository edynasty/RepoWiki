package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/edynasty/RepoWiki/internal/observe"
)

// DeliveryStatus describes the explicit lifecycle stage of a tool output.
// Only DeliveryConfirmed guarantees that the model actually received the tool
// result in an accepted request/response round-trip.
type DeliveryStatus string

const (
	DeliveryGenerated  DeliveryStatus = "generated"
	DeliveryAdmitted   DeliveryStatus = "admitted"
	DeliveryPrepared   DeliveryStatus = "prepared"
	DeliveryDispatched DeliveryStatus = "dispatched"
	DeliveryConfirmed  DeliveryStatus = "confirmed"
	DeliveryUncertain  DeliveryStatus = "uncertain"
)

// ToolDelivery carries per-call identity, visibility state, final post-clip
// content, context epoch, and delivery confirmation status for one tool call.
type ToolDelivery struct {
	CallID    string
	ToolName  string
	Args      json.RawMessage
	State     string
	Delivered string
	Truncated bool
	Epoch     int
	Status    DeliveryStatus
}

// Tool is a function the model may call.
type Tool struct {
	Name        string
	Description string
	// Parameters is a JSON Schema object.
	Parameters string
	Run        func(ctx context.Context, args json.RawMessage) (string, error)
	// Versioned is an alternative to Run for a read whose returned version
	// identifies its content. previous is non-empty only when a complete
	// result of the same call is visible. Returning that version means the
	// result is a reminder; the reminder itself never becomes evidence.
	Versioned func(ctx context.Context, args json.RawMessage, previous string) (content, version string, err error)
	// ContextAware, if set, runs the tool with opaque state tokens from all
	// prior calls to this tool still visible in the current context epoch.
	// It supersedes Versioned/Run when invoked through Client.Run and returns
	// the tool output plus an opaque state token describing what this output
	// makes visible in context (empty for reminders or errors).
	ContextAware func(ctx context.Context, args json.RawMessage, visible []string) (content, state string, err error)
	// StateFromDelivered, if set, recomputes the opaque visibility state token
	// from the final wire-delivered tool output after byte-cap or context-fit
	// clipping so clipped tails are never treated as visible.
	StateFromDelivered func(args json.RawMessage, delivered string, truncated bool) string
	// RecomputeState, if set, supersedes StateFromDelivered and receives the
	// full per-call ToolDelivery (including CallID and prior State).
	RecomputeState func(d ToolDelivery) string
	// OnDelivered, if set, is called after the next model request containing
	// the final post-clip tool output is confirmed (DeliveryConfirmed).
	OnDelivered func(args json.RawMessage, delivered string, truncated bool)
	// OnDelivery, if set, supersedes OnDelivered and receives the full per-call
	// ToolDelivery with CallID, Epoch, and explicit DeliveryStatus.
	OnDelivery func(d ToolDelivery)
}

type deliveryTrackingKey struct{}
type toolCallIDKey struct{}

// WithDeliveryTracking marks ctx as managed by Client.Run, which invokes
// Tool.OnDelivery/OnDelivered only when the next model request confirms receipt.
func WithDeliveryTracking(ctx context.Context) context.Context {
	return context.WithValue(ctx, deliveryTrackingKey{}, true)
}

// HasDeliveryTracking reports whether Client.Run manages delivery confirmation
// for tool calls executed under ctx.
func HasDeliveryTracking(ctx context.Context) bool {
	v, _ := ctx.Value(deliveryTrackingKey{}).(bool)
	return v
}

// WithToolCallID binds the tool call's unique ID to ctx so tools can bind
// source versions strictly per call rather than per path.
func WithToolCallID(ctx context.Context, callID string) context.Context {
	return context.WithValue(ctx, toolCallIDKey{}, callID)
}

// ToolCallIDFrom returns the tool call ID bound to ctx, or "".
func ToolCallIDFrom(ctx context.Context) string {
	v, _ := ctx.Value(toolCallIDKey{}).(string)
	return v
}

func (t Tool) spec() ToolSpec {
	var s ToolSpec
	s.Type = "function"
	s.Function.Name = t.Name
	s.Function.Description = t.Description
	s.Function.Parameters = canonicalJSON(json.RawMessage(t.Parameters))
	return s
}

// LoopOptions bounds a tool loop.
type LoopOptions struct {
	// MaxSteps bounds requests that may call tools (default 16). The last
	// request keeps tools with tool_choice="none" only on supported routes.
	MaxSteps int
	// ContextTokens is the model context size (default 64000).
	ContextTokens int
	// EpochTriggerTokens optionally overrides when an explicit Context Epoch
	// Reset fires (default 80% of ContextTokens, never exceeding ContextTokens).
	// Within an epoch, sent history is strictly append-only and never mutated.
	EpochTriggerTokens int
	// MaxToolOutput caps one tool result in bytes (default 24000).
	MaxToolOutput int
	// MaxTurnToolOutput optionally caps cumulative new tool-output bytes
	// appended in a single turn across parallel tool calls (0 = context
	// headroom only). Keeping per-turn new input bounded reduces cache_write
	// spikes and keeps prompt-cache hit rates high.
	MaxTurnToolOutput int
	// PromptCacheKey optionally routes requests with the same static prefix
	// family to the same warm cache bucket on capability-confirmed endpoints.
	PromptCacheKey string
	// InitialEpoch sets the starting context epoch number (for continuation /
	// repair runs sharing the same task session).
	InitialEpoch int
	// PrefixTracker optionally persists prefix-continuity state across
	// sequential Run calls in the same task session (for example Draft -> Repair).
	PrefixTracker *PrefixTracker
}

// LoopResult is the outcome of a tool loop.
type LoopResult struct {
	Final       string
	Steps       int
	Epoch       int
	EpochResets int
	Messages    []Message // continuation transcript, including the reply

	// Evidence comes from the successful final request only.
	finalRequest []Message
}

// VisibleToolStates returns intact result states visible to the model when
// it produced Final. An unsuccessful or incomplete answer grants nothing.
func (r *LoopResult) VisibleToolStates(tool string) []string {
	return visibleToolStates(r.finalRequest, tool)
}

// ErrNoAnswer reports a loop that ended without a final answer.
var ErrNoAnswer = errors.New("the model returned no answer")

// ErrContextBudget reports a request whose client-estimated serialized size
// exceeds the configured context budget before dispatch.
var ErrContextBudget = errors.New("request exceeds context budget")

const (
	epochNoticePrefix = "[context epoch "
	truncatedToolText = "\n[output truncated; narrow the request]"
	finalAnswerPrompt = "You have used all tool calls available for this task. Write the final answer now from what you have read."
)

// toolCallKey identifies an exact repeat without losing JSON argument detail.
type toolCallKey struct{ name, args string }

func toolCallSignature(tc ToolCall) toolCallKey {
	args := strings.TrimSpace(tc.Function.Arguments)
	if args == "" {
		args = "{}"
	}
	return toolCallKey{name: tc.Function.Name, args: args}
}

// visibleVersions indexes only complete results present in the current epoch's
// request. Evicted messages from earlier epochs are absent, so re-reading them
// always fetches fresh content.
func visibleVersions(msgs []Message, tools map[string]Tool) map[toolCallKey]string {
	var calls map[string]toolCallKey
	var versions map[toolCallKey]string
	for _, m := range msgs {
		switch m.Role {
		case "assistant":
			for _, tc := range m.ToolCalls {
				if tools[tc.Function.Name].Versioned == nil {
					continue
				}
				if calls == nil {
					calls = make(map[string]toolCallKey)
				}
				calls[tc.ID] = toolCallSignature(tc)
			}
		case "tool":
			if m.toolVersion == "" {
				continue
			}
			key, ok := calls[m.ToolCallID]
			if !ok {
				continue
			}
			if versions == nil {
				versions = make(map[toolCallKey]string)
			}
			versions[key] = m.toolVersion
		}
	}
	return versions
}

// visibleToolStates returns all non-empty opaque visibility state tokens for
// toolName currently present in the active epoch's messages.
func visibleToolStates(msgs []Message, toolName string) []string {
	var callTool map[string]string
	var states []string
	for _, m := range msgs {
		switch m.Role {
		case "assistant":
			for _, tc := range m.ToolCalls {
				if tc.Function.Name != toolName {
					delete(callTool, tc.ID)
					continue
				}
				if callTool == nil {
					callTool = make(map[string]string)
				}
				callTool[tc.ID] = tc.Function.Name
			}
		case "tool":
			if m.toolState == "" {
				continue
			}
			if _, ok := callTool[m.ToolCallID]; !ok {
				continue
			}
			states = append(states, m.toolState)
			delete(callTool, m.ToolCallID)
		}
	}
	return states
}

// Run drives the model through tool calls until it answers without calling a
// tool. Within each Context Epoch, already-sent messages are strictly
// append-only (never mutated in place) to preserve KV prefix cache. When the
// request approaches the context budget, an explicit Context Epoch Reset creates
// a clean new epoch preserving the immutable static prefix and the entire
// latest protected tool batch while evicting older turns.
func (c *Client) Run(ctx context.Context, msgs []Message, tools []Tool, o LoopOptions) (*LoopResult, error) {
	if o.MaxSteps <= 0 {
		o.MaxSteps = 16
	}
	if o.ContextTokens <= 0 {
		if c.cfg.ContextTokens > 0 {
			o.ContextTokens = c.cfg.ContextTokens
		} else {
			o.ContextTokens = 64000
		}
	} else if c.cfg.ContextTokens > 0 && o.ContextTokens > c.cfg.ContextTokens {
		o.ContextTokens = c.cfg.ContextTokens
	}
	if o.MaxToolOutput <= 0 {
		o.MaxToolOutput = 24000
	}
	epochTrigger := o.EpochTriggerTokens
	if epochTrigger <= 0 {
		epochTrigger = o.ContextTokens * 80 / 100
	}
	if epochTrigger > o.ContextTokens {
		epochTrigger = o.ContextTokens
	}
	if epochTrigger <= 0 {
		epochTrigger = o.ContextTokens
	}

	byName := make(map[string]Tool, len(tools))
	rawSpecs := make([]ToolSpec, 0, len(tools))
	for _, t := range tools {
		byName[t.Name] = t
		rawSpecs = append(rawSpecs, t.spec())
	}
	specs := CanonicalToolSpecs(rawSpecs)

	// Work on a copy of the caller's slice header so we never mutate caller backing arrays.
	msgs = append([]Message(nil), msgs...)

	epoch := o.InitialEpoch
	res := &LoopResult{Epoch: epoch}
	tracker := o.PrefixTracker
	if tracker == nil {
		tracker = NewPrefixTracker()
	}
	baseScope := RequestScopeFrom(ctx)
	bus := c.getObserver()
	if len(specs) > 0 {
		tracker.setTools(fingerprint(specs))
	}

	var pendingDeliveries []ToolDelivery

	for step := 0; ; step++ {
		final := step >= o.MaxSteps
		var syntheticFinalAdded bool
		if final {
			msgs = append(msgs, Message{Role: "user", Content: finalAnswerPrompt})
			syntheticFinalAdded = true
		}

		req := c.buildLoopRequest(msgs, specs, final, o.ContextTokens, o.PromptCacheKey, baseScope, epoch)

		changeReason := ""
		// Explicit Context Epoch Reset when nearing budget: never mutate already-sent
		// messages in place; instead advance to Epoch N+1 keeping static prefix +
		// evidence-grounded summary + entire latest protected tail intact.
		if nextMsgs, didReset, beforeTok, afterTok, evicted := c.maybeResetEpoch(req, epoch, epochTrigger, o.ContextTokens); didReset {
			epoch++
			res.Epoch = epoch
			res.EpochResets++
			msgs = nextMsgs
			changeReason = "context_epoch_reset"
			req = c.buildLoopRequest(msgs, specs, final, o.ContextTokens, o.PromptCacheKey, baseScope, epoch)
			scopeWithEpoch := baseScope
			scopeWithEpoch.Epoch = epoch
			c.meter.RecordEpochReset(scopeWithEpoch)
			if bus != nil {
				bus.Emit(observe.Event{
					Type:            observe.EventContextEpochReset,
					TaskID:          scopeWithEpoch.TaskID,
					WorkerID:        scopeWithEpoch.WorkerID,
					SessionID:       scopeWithEpoch.SessionID,
					Epoch:           epoch,
					RequestedModel:  c.cfg.Model,
					ReasoningEffort: c.cfg.ReasoningEffort,
					Protocol:        c.cfg.Protocol,
					Status:          "reset",
					Message:         fmt.Sprintf("evicted %d earlier messages (%d -> %d est tokens)", evicted, beforeTok, afterTok),
					Meta: map[string]any{
						"tokens_before":    beforeTok,
						"tokens_after":     afterTok,
						"evicted_messages": evicted,
					},
				})
			}
		}

		// Edge case: on the final turn, if keeping Tools with tool_choice="none"
		// exceeds ContextTokens solely because of tool schema bytes, fall back
		// to omitting Tools (still strictly admitted by Client.Complete).
		if final && len(req.Tools) > 0 && o.ContextTokens > 0 {
			if est, err := c.EstimateRequest(req); err == nil && est > o.ContextTokens {
				noToolsReq := req
				noToolsReq.Tools = nil
				noToolsReq.ToolChoice = ""
				if noToolsEst, err2 := c.EstimateRequest(noToolsReq); err2 == nil && noToolsEst <= o.ContextTokens {
					req = noToolsReq
					changeReason = "final_turn_tools_omitted_for_context_budget"
				}
			}
		}

		// Workpack D (A-01): Compare read-only before admission/dispatch; commit
		// PrefixTracker ONLY after Complete confirms the request succeeded.
		cand := tracker.compare(req, changeReason)
		if bus != nil {
			req.Prefix = cand.snap
		}
		resp, err := c.Complete(ctx, req)
		if err != nil {
			// Request was not confirmed: prepared tool outputs were NOT confirmed
			// as visible to the model, so never grant confirmed delivery evidence.
			if len(pendingDeliveries) > 0 {
				for _, d := range pendingDeliveries {
					tl, ok := byName[d.ToolName]
					if ok && tl.OnDelivery != nil {
						d.Status = DeliveryUncertain
						d.Epoch = epoch
						tl.OnDelivery(d)
					}
				}
				pendingDeliveries = nil
			}
			if syntheticFinalAdded && len(msgs) > 0 && msgs[len(msgs)-1].Content == finalAnswerPrompt {
				// Do not leave an unsent synthetic final-answer prompt in the transcript.
				msgs = msgs[:len(msgs)-1]
			}
			res.Messages = msgs
			return res, err
		}
		// Model request succeeded: commit prefix state once per confirmed turn
		// and promote pending tool outputs from the prior batch to DeliveryConfirmed.
		tracker.commit(cand)
		if len(pendingDeliveries) > 0 {
			for _, d := range pendingDeliveries {
				tl, ok := byName[d.ToolName]
				if !ok {
					continue
				}
				d.Status = DeliveryConfirmed
				d.Epoch = epoch
				if tl.OnDelivery != nil {
					tl.OnDelivery(d)
				} else if tl.OnDelivered != nil {
					tl.OnDelivered(d.Args, d.Delivered, d.Truncated)
				}
			}
			pendingDeliveries = nil
		}
		res.Steps++
		m := resp.Message
		m.Role = "assistant"
		if len(m.ToolCalls) > 0 {
			if final {
				res.Messages = msgs
				return res, fmt.Errorf("%w: model attempted tools on the final request", ErrNoAnswer)
			}
			if resp.nativeReasoning {
				res.Messages = msgs
				return res, &ProtocolError{Code: "unsupported_responses_reasoning"}
			}
		}
		if len(m.ToolCalls) == 0 {
			msgs = append(msgs, m)
			res.Messages = msgs
			// A reply cut off by the output limit is incomplete even when it
			// has text: accepting it would publish a truncated answer.
			if resp.FinishReason == "length" {
				return res, fmt.Errorf("%w: output limit reached (raise max_output_tokens)", ErrNoAnswer)
			}
			if strings.TrimSpace(m.Content) == "" {
				return res, ErrNoAnswer
			}
			res.Final = m.Content
			res.finalRequest = req.Messages
			return res, nil
		}
		// Freeze visibility of the current epoch before processing calls in this batch.
		versions := visibleVersions(msgs, byName)
		statesByTool := map[string][]string{}
		for name, tl := range byName {
			if tl.ContextAware != nil {
				if st := visibleToolStates(msgs, name); len(st) > 0 {
					statesByTool[name] = st
				}
			}
		}
		toolCtx := WithDeliveryTracking(ctx)
		nextIsFinal := step+1 >= o.MaxSteps
		nextReq := c.buildLoopRequest(nil, specs, nextIsFinal, o.ContextTokens, o.PromptCacheKey, baseScope, epoch)
		minNextTokens, err := c.minNextBatchTokens(nextReq, msgs, m, nextIsFinal)
		if err != nil {
			res.Messages = msgs
			return res, err
		}
		if nextIsFinal && len(nextReq.Tools) > 0 && minNextTokens > o.ContextTokens {
			withoutTools := nextReq
			withoutTools.Tools, withoutTools.ToolChoice = nil, ""
			if n, err := c.minNextBatchTokens(withoutTools, msgs, m, nextIsFinal); err == nil && n < minNextTokens {
				minNextTokens, nextReq = n, withoutTools
			}
		}
		if minNextTokens > o.ContextTokens {
			res.Messages = msgs
			return res, fmt.Errorf("%w: %d tool calls need at least %d tokens (%d-token context budget)", ErrContextBudget, len(m.ToolCalls), minNextTokens, o.ContextTokens)
		}

		// Size the batch budget against the current append-only headroom first so
		// normal turns stay append-only without triggering an unnecessary epoch reset;
		// fall back to full ContextTokens headroom when an epoch reset will free space.
		headroom := nextReq
		headroom.Messages = msgs
		curEst, _ := c.EstimateRequest(headroom)
		availTokens := epochTrigger - curEst - len(m.ToolCalls)*32
		if availTokens < 256 {
			availTokens = o.ContextTokens - minNextTokens
		}
		if availTokens < 0 {
			availTokens = 0
		}
		batchBytes := availTokens * 4
		if o.MaxTurnToolOutput > 0 && batchBytes > o.MaxTurnToolOutput {
			batchBytes = o.MaxTurnToolOutput
		}

		msgs = append(msgs, m)
		batchStart := len(msgs)
		for i, tc := range m.ToolCalls {
			var previous string
			if len(versions) != 0 && byName[tc.Function.Name].Versioned != nil {
				previous = versions[toolCallSignature(tc)]
			}
			limit := o.MaxToolOutput
			remCalls := len(m.ToolCalls) - i
			if share := batchBytes / remCalls; share < limit {
				limit = share
			}
			toolLabel := "unknown_tool"
			if _, ok := byName[tc.Function.Name]; ok {
				toolLabel = tc.Function.Name
			}
			tStart := time.Now()
			if bus != nil {
				bus.Emit(observe.Event{
					Type:      observe.EventToolStarted,
					TaskID:    baseScope.TaskID,
					WorkerID:  baseScope.WorkerID,
					SessionID: baseScope.SessionID,
					Epoch:     epoch,
					ToolName:  toolLabel,
					Status:    "running",
				})
			}
			callCtx := WithToolCallID(toolCtx, tc.ID)
			out, version, state, toolErr := runTool(callCtx, byName, tc, limit, previous, statesByTool[tc.Function.Name])
			if bus != nil {
				evType := observe.EventToolCompleted
				status := "completed"
				errCode := ""
				if toolErr != nil {
					evType = observe.EventToolFailed
					status = "failed"
					errCode = "tool_error"
				}
				bus.Emit(observe.Event{
					Type:       evType,
					TaskID:     baseScope.TaskID,
					WorkerID:   baseScope.WorkerID,
					SessionID:  baseScope.SessionID,
					Epoch:      epoch,
					ToolName:   toolLabel,
					Status:     status,
					ErrorCode:  errCode,
					DurationMs: time.Since(tStart).Milliseconds(),
					Meta:       map[string]any{"output_bytes": len(out), "truncated": strings.HasSuffix(out, truncatedToolText)},
				})
			}
			used := len(out)
			if strings.HasSuffix(out, truncatedToolText) {
				used -= len(truncatedToolText)
			}
			batchBytes = max(batchBytes-used, 0)
			msgs = append(msgs, Message{Role: "tool", ToolCallID: tc.ID, Content: out, toolVersion: version, toolState: state})
		}

		// Ensure the unsent current batch fits within ContextTokens (after an
		// epoch reset if historical turns exist), NEVER mutating already-sent
		// historical messages in place!
		c.fitUnsentBatchToContext(nextReq, msgs, batchStart, nextIsFinal)
		// Recompute post-clip visibility state and stage prepared deliveries.
		// Evidence is NOT marked DeliveryConfirmed until the next Complete()
		// call actually dispatches and receives a confirmed response.
		pendingDeliveries = pendingDeliveries[:0]
		for i, tc := range m.ToolCalls {
			tl, ok := byName[tc.Function.Name]
			if !ok {
				continue
			}
			msg := &msgs[batchStart+i]
			clipped := strings.HasSuffix(msg.Content, truncatedToolText)
			args := json.RawMessage(tc.Function.Arguments)
			if len(strings.TrimSpace(tc.Function.Arguments)) == 0 {
				args = json.RawMessage("{}")
			}
			d := ToolDelivery{
				CallID:    tc.ID,
				ToolName:  tc.Function.Name,
				Args:      args,
				State:     msg.toolState,
				Delivered: msg.Content,
				Truncated: clipped,
				Epoch:     epoch,
				Status:    DeliveryPrepared,
			}
			if clipped {
				if tl.RecomputeState != nil {
					msg.toolState = tl.RecomputeState(d)
					d.State = msg.toolState
				} else if tl.StateFromDelivered != nil {
					msg.toolState = tl.StateFromDelivered(args, msg.Content, true)
					d.State = msg.toolState
				}
			}
			if json.Valid(args) && (tl.OnDelivery != nil || tl.OnDelivered != nil) {
				pendingDeliveries = append(pendingDeliveries, d)
			}
		}
		scopeWithEpoch := baseScope
		scopeWithEpoch.Epoch = epoch
		c.meter.AddToolCallsWithScope(scopeWithEpoch, len(m.ToolCalls))
		if ctx.Err() != nil {
			res.Messages = msgs
			return res, ctx.Err()
		}
	}
}

// Tool results are paired by ID within one assistant batch. Reject ambiguous
// IDs before executing any tool in that batch.
func validToolCallIDs(calls []ToolCall) bool {
	seen := make(map[string]bool, len(calls))
	for _, call := range calls {
		if strings.TrimSpace(call.ID) == "" || seen[call.ID] {
			return false
		}
		seen[call.ID] = true
	}
	return true
}

func (c *Client) buildLoopRequest(msgs []Message, specs []ToolSpec, final bool, contextTokens int, cacheKey string, baseScope RequestScope, epoch int) Request {
	scope := baseScope
	scope.Epoch = epoch
	req := Request{
		Messages:       msgs,
		ContextTokens:  contextTokens,
		PromptCacheKey: cacheKey,
		Scope:          scope,
	}
	if len(specs) > 0 && (!final || c.cacheCaps.SupportsToolChoiceNone) {
		req.Tools = specs
		if final {
			req.ToolChoice = "none"
		} else {
			req.ToolChoice = "auto"
		}
	}
	return req
}

// runTool returns a reusable version/state only for a complete, real tool result.
func runTool(ctx context.Context, tools map[string]Tool, tc ToolCall, limit int, previous string, visible []string) (string, string, string, error) {
	t, ok := tools[tc.Function.Name]
	if !ok {
		err := fmt.Errorf("unknown tool %q", tc.Function.Name)
		return "error: " + err.Error(), "", "", err
	}
	args := json.RawMessage(tc.Function.Arguments)
	if len(strings.TrimSpace(tc.Function.Arguments)) == 0 {
		args = json.RawMessage("{}")
	}
	if !json.Valid(args) {
		err := errors.New("arguments are not valid JSON")
		return "error: " + err.Error(), "", "", err
	}
	var out, version, state string
	var err error
	switch {
	case t.ContextAware != nil:
		out, state, err = t.ContextAware(ctx, args, visible)
	case t.Versioned != nil:
		out, version, err = t.Versioned(ctx, args, previous)
	default:
		out, err = t.Run(ctx, args)
	}
	if err != nil {
		return "error: " + err.Error(), "", "", err
	}
	if len(out) > limit {
		clipped := clipUTF8(out, limit) + truncatedToolText
		if t.RecomputeState != nil {
			state = t.RecomputeState(ToolDelivery{
				CallID:    tc.ID,
				ToolName:  tc.Function.Name,
				Args:      args,
				State:     state,
				Delivered: clipped,
				Truncated: true,
				Status:    DeliveryGenerated,
			})
		} else if t.StateFromDelivered != nil {
			state = t.StateFromDelivered(args, clipped, true)
		} else {
			state = ""
		}
		return clipped, "", state, nil
	}
	if version == previous {
		version = ""
	}
	return out, version, state, nil
}

// clipUTF8 trims s to at most maxBytes without splitting a multi-byte UTF-8 rune.
func clipUTF8(s string, maxBytes int) string {
	if maxBytes <= 0 {
		return ""
	}
	if len(s) <= maxBytes {
		return s
	}
	cut := maxBytes
	for cut > 0 && (s[cut]&0xC0) == 0x80 {
		cut--
	}
	return s[:cut]
}

// staticPrefixEnd returns the exclusive index of the immutable task prefix:
// leading messages explicitly marked via StaticMessage/ProjectContextMessage,
// or (for legacy callers) all leading system messages plus the initial user
// TaskPrompt (and optional Project Context user message).
func staticPrefixEnd(msgs []Message) int {
	explicit := 0
	for explicit < len(msgs) && msgs[explicit].staticPrefix {
		explicit++
	}
	if explicit > 0 {
		return explicit
	}
	i := 0
	for i < len(msgs) && msgs[i].Role == "system" {
		i++
	}
	if i < len(msgs) && msgs[i].Role == "user" {
		hasProj := msgs[i].projectContext || strings.HasPrefix(msgs[i].Content, "Project Context\n")
		i++
		if hasProj && i < len(msgs) && msgs[i].Role == "user" {
			i++
		}
	}
	return i
}

// buildEpochMessages constructs the clean transcript for Context Epoch nextEpoch:
//   - Immutable static prefix msgs[0:baseEnd] (exact byte match -> cache hit!)
//   - Deterministic, evidence-grounded epoch summary as a legal user notice
//     (never fabricating synthetic assistant messages or mutating existing user messages)
//   - Active repairDirective (if evicted before tailStart), unmodified
//   - Protected tail msgs[tailStart:] unmodified (preserving the entire latest
//     assistant+tool batch and/or trailing user turn).
//
// Evicted messages msgs[baseEnd:tailStart] are completely dropped (never mutated
// in place), clearing their toolVersion and toolState entries so visibility never
// leaks across epochs.
func buildEpochMessages(msgs []Message, nextEpoch int, compact bool) ([]Message, int, bool) {
	baseEnd := staticPrefixEnd(msgs)
	tailStart := protectedTailStart(msgs)
	if tailStart <= baseEnd {
		return nil, 0, false
	}
	evicted := msgs[baseEnd:tailStart]
	summary := formatEpochSummary(nextEpoch, evicted, compact)
	// Copy only the most recent explicitly marked repair into the reset
	// transcript if the protected tail does not already contain it.
	repair := -1
	for i := len(msgs) - 1; i >= baseEnd; i-- {
		if msgs[i].repairDirective {
			repair = i
			break
		}
	}

	tail := msgs[tailStart:]
	next := make([]Message, 0, baseEnd+2+len(tail))
	next = append(next, msgs[:baseEnd]...)
	next = append(next, Message{Role: "user", Content: summary})
	dropped := len(evicted)
	if repair >= 0 && repair < tailStart {
		next = append(next, msgs[repair])
		dropped--
	}
	next = append(next, tail...)
	return next, dropped, true
}

func formatEpochSummary(epoch int, evicted []Message, compact bool) string {
	header := fmt.Sprintf("%s%d: earlier tool history compacted; prior raw tool outputs are no longer visible in context — re-read any file before citing it]", epochNoticePrefix, epoch)
	if compact {
		return header
	}
	seen := map[string]bool{}
	var inspected []string
	toolCount := 0
	for _, m := range evicted {
		if m.Role == "assistant" {
			for _, tc := range m.ToolCalls {
				toolCount++
				label := summarizeToolCall(tc)
				if label != "" && !seen[label] && len(inspected) < 16 {
					seen[label] = true
					inspected = append(inspected, label)
				}
			}
		}
	}
	if len(inspected) == 0 {
		return header
	}
	return fmt.Sprintf("%s\nPrior epoch explored (%d tool calls): %s", header, toolCount, strings.Join(inspected, ", "))
}

func summarizeToolCall(tc ToolCall) string {
	var args map[string]any
	if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
		return tc.Function.Name
	}
	for _, key := range []string{"path", "glob", "pattern", "id"} {
		if v, ok := args[key].(string); ok && strings.TrimSpace(v) != "" {
			return tc.Function.Name + "(" + clipUTF8(strings.TrimSpace(v), 64) + ")"
		}
	}
	return tc.Function.Name
}

// maybeResetEpoch evaluates whether req exceeds trigger and, if evictable
// history exists before protectedTailStart, builds a clean new Context Epoch
// that strictly reduces serialized size.
func (c *Client) maybeResetEpoch(req Request, curEpoch, trigger, contextTokens int) ([]Message, bool, int, int, int) {
	if trigger <= 0 && contextTokens <= 0 {
		return nil, false, 0, 0, 0
	}
	limit := trigger
	if limit <= 0 || (contextTokens > 0 && limit > contextTokens) {
		limit = contextTokens
	}
	est, err := c.EstimateRequest(req)
	if err != nil || est <= limit {
		return nil, false, est, est, 0
	}
	// Try detailed summary first; fall back to compact header if detailed does
	// not fit or does not strictly shrink the request.
	for _, compact := range []bool{false, true} {
		cand, evicted, ok := buildEpochMessages(req.Messages, curEpoch+1, compact)
		if !ok {
			return nil, false, est, est, 0
		}
		probe := req
		probe.Messages = cand
		candEst, err := c.EstimateRequest(probe)
		if err != nil {
			continue
		}
		if candEst < est && (contextTokens <= 0 || candEst <= contextTokens || compact) {
			return cand, true, est, candEst, evicted
		}
	}
	return nil, false, est, est, 0
}

// minNextBatchTokens computes the exact client-estimated wire size of the
// smallest legal next request after appending next and paired tool responses:
// historical turns before next are assumed reset to a compact Context Epoch,
// and every new tool output carries only truncatedToolText.
func (c *Client) minNextBatchTokens(req Request, msgs []Message, next Message, nextIsFinal bool) (int, error) {
	extra := 1 + len(next.ToolCalls)
	if nextIsFinal {
		extra++
	}
	probe := make([]Message, 0, len(msgs)+extra)
	probe = append(probe, msgs...)
	probe = append(probe, next)
	for _, tc := range next.ToolCalls {
		probe = append(probe, Message{Role: "tool", ToolCallID: tc.ID, Content: truncatedToolText})
	}
	return c.nextBatchTokens(req, probe, nextIsFinal)
}

// nextBatchTokens estimates the same request shape as Complete, including the
// final prompt, tool policy, output settings and capability-gated wire hints.
func (c *Client) nextBatchTokens(req Request, msgs []Message, final bool) (int, error) {
	if final {
		msgs = append(append([]Message(nil), msgs...), Message{Role: "user", Content: finalAnswerPrompt})
	}
	req.Messages = msgs
	est, err := c.EstimateRequest(req)
	if err != nil || est <= req.ContextTokens {
		return est, err
	}
	if candidate, _, ok := buildEpochMessages(msgs, req.Scope.Epoch+1, true); ok {
		req.Messages = candidate
		if n, err := c.EstimateRequest(req); err == nil && n < est {
			return n, nil
		}
	}
	return est, nil
}

// fitUnsentBatchToContext ensures the serialized wire size of the unsent latest
// tool batch (msgs[batchStart:]) can fit within contextTokens (accounting for
// an explicit Context Epoch Reset if historical turns exist before the batch).
// Already-sent historical messages (indices < batchStart) are NEVER mutated.
func (c *Client) fitUnsentBatchToContext(req Request, msgs []Message, batchStart int, nextIsFinal bool) {
	contextTokens := req.ContextTokens
	est, _ := c.nextBatchTokens(req, msgs, nextIsFinal)
	for est > contextTokens {
		bestIdx := -1
		bestPayloadLen := 0
		for i := batchStart; i < len(msgs); i++ {
			if msgs[i].Role != "tool" {
				continue
			}
			payload := strings.TrimSuffix(msgs[i].Content, truncatedToolText)
			if len(payload) > bestPayloadLen {
				bestPayloadLen = len(payload)
				bestIdx = i
			}
		}
		if bestIdx < 0 || bestPayloadLen == 0 {
			return
		}
		payload := strings.TrimSuffix(msgs[bestIdx].Content, truncatedToolText)
		excessBytes := (est - contextTokens) * 4
		if excessBytes < 1 {
			excessBytes = 1
		}
		targetLen := bestPayloadLen - excessBytes
		if targetLen < 0 {
			targetLen = 0
		}
		if targetLen >= bestPayloadLen {
			targetLen = bestPayloadLen / 2
		}
		clipped := clipUTF8(payload, targetLen)
		if len(clipped) == bestPayloadLen {
			clipped = clipUTF8(payload, max(bestPayloadLen-4, 0))
		}
		msgs[bestIdx].Content = clipped + truncatedToolText
		msgs[bestIdx].toolVersion = ""
		msgs[bestIdx].toolState = ""
		est, _ = c.nextBatchTokens(req, msgs, nextIsFinal)
	}
}

// protectedTailStart returns the first index in msgs that an Epoch Reset must
// preserve unmodified. When the transcript ends with a tool batch (or a
// trailing user turn immediately following one, such as the final-answer prompt
// after MaxSteps), the entire latest assistant+tool batch is protected so no
// fresh tool output is dropped before the model sees it.
func protectedTailStart(msgs []Message) int {
	if len(msgs) <= 2 {
		return 0
	}
	end := len(msgs) - 1
	if msgs[end].Role == "user" && end > 0 && msgs[end-1].Role == "tool" {
		end--
	}
	if msgs[end].Role == "tool" {
		i := end
		for i > 0 && msgs[i-1].Role == "tool" {
			i--
		}
		if i > 0 && msgs[i-1].Role == "assistant" {
			return i - 1
		}
		return i
	}
	return len(msgs) - 2
}
