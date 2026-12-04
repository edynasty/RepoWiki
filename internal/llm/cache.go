package llm

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"sync"

	"github.com/edynasty/RepoWiki/internal/observe"
)

// Cache enablement modes.
const (
	CacheModeAuto = "auto"
	CacheModeOn   = "on"
	CacheModeOff  = "off"
)

// Prompt and tool schema version constants for prefix diagnostics.
const (
	PromptContractVersion = "v3"
	ToolSchemaVersion     = "v2"
)

// CacheCapabilities describes which optional wire-level cache hints are safe to
// send to the configured endpoint without risking 400 Unknown Parameter errors.
type CacheCapabilities struct {
	SupportsPromptCacheKey       bool
	SupportsPromptCacheRetention bool
	SupportsToolChoiceNone       bool
}

// DetectCacheCapabilities uses a specific native route or the operator's
// explicit opt-in. The protocol name alone does not establish extensions.
func DetectCacheCapabilities(cfg Config) CacheCapabilities {
	u, err := url.Parse(cfg.BaseURL)
	native := err == nil && u.Scheme == "https" && strings.EqualFold(u.Host, "api.openai.com") &&
		u.User == nil && u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && strings.TrimRight(u.EscapedPath(), "/") == "/v1" &&
		(cfg.Protocol == "" || cfg.Protocol == ProtocolOpenAIChat || cfg.Protocol == ProtocolOpenAIResponses)
	mode := strings.ToLower(strings.TrimSpace(cfg.Cache.Enabled))
	return CacheCapabilities{
		SupportsPromptCacheKey:       mode == CacheModeOn || mode != CacheModeOff && native,
		SupportsPromptCacheRetention: mode == CacheModeOn || mode != CacheModeOff && native,
		SupportsToolChoiceNone:       cfg.FinalToolChoice == "none" || cfg.FinalToolChoice == "" && native,
	}
}

// ValidateCacheConfig reports ineffective explicit wire settings before use.
func ValidateCacheConfig(cfg Config) error {
	return validateCacheConfig(cfg, DetectCacheCapabilities(cfg))
}

func validateCacheConfig(cfg Config, caps CacheCapabilities) error {
	if cfg.Cache.Key != "" && !caps.SupportsPromptCacheKey || cfg.Cache.Retention != "" && !caps.SupportsPromptCacheRetention {
		return fmt.Errorf("cache.key and cache.retention require a supported route or explicit cache.enabled: on")
	}
	if r := cfg.Cache.Retention; r != "" && r != "in_memory" && r != "24h" {
		return fmt.Errorf("cache.retention must be in_memory or 24h")
	}
	if v := cfg.FinalToolChoice; v != "" && v != "none" && v != "omit" {
		return fmt.Errorf("final_tool_choice must be none or omit")
	}
	return nil
}

func (c *Client) applyCacheParams(payload map[string]any, req Request) {
	caps := c.cacheCaps
	if caps.SupportsPromptCacheKey && req.PromptCacheKey != "" {
		identity, _ := json.Marshal([]string{PromptContractVersion, ToolSchemaVersion, c.cfg.BaseURL,
			c.cfg.Protocol, c.cfg.Model, c.cfg.CacheIdentity, req.PromptCacheKey, c.cfg.Cache.Key})
		sum := sha256.Sum256(identity)
		payload["prompt_cache_key"] = "rwiki-" + hex.EncodeToString(sum[:24])
	}
	if caps.SupportsPromptCacheRetention && c.cfg.Cache.Retention != "" {
		payload["prompt_cache_retention"] = c.cfg.Cache.Retention
	}
}

// CanonicalToolSpecs returns a deterministic, sorted copy of specs with
// compacted canonical JSON parameters so identical tool sets always serialize
// to identical bytes.
func CanonicalToolSpecs(specs []ToolSpec) []ToolSpec {
	if len(specs) == 0 {
		return nil
	}
	out := make([]ToolSpec, len(specs))
	for i, s := range specs {
		cp := s
		cp.Function.Parameters = canonicalJSON(s.Function.Parameters)
		out[i] = cp
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Function.Name != out[j].Function.Name {
			return out[i].Function.Name < out[j].Function.Name
		}
		return out[i].Type < out[j].Type
	})
	return out
}

func canonicalJSON(raw json.RawMessage) json.RawMessage {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return json.RawMessage("{}")
	}
	var v any
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	if dec.Decode(&v) != nil || len(bytes.TrimSpace(trimmed[dec.InputOffset():])) != 0 {
		return append(json.RawMessage(nil), trimmed...)
	}
	b, err := json.Marshal(v)
	if err != nil {
		return append(json.RawMessage(nil), trimmed...)
	}
	return json.RawMessage(b)
}

// PrefixTracker compares complete canonical prompt segments across turns
// (including Draft -> Repair continuations within the same task session), not
// JSON request envelopes. Only digests and lengths survive to the next turn.
//
// State advances ONLY via commit after a request is confirmed; compare is
// strictly read-only so pre-dispatch cancellations, context/budget rejections,
// serialization errors, and failed retry attempts never pollute prefix history.
type PrefixTracker struct {
	mu      sync.Mutex
	tools   prefixSegment
	static  [4]prefixSegment
	history []prefixSegment
	seen    bool
}

// NewPrefixTracker allocates a fresh session-scoped PrefixTracker.
func NewPrefixTracker() *PrefixTracker {
	return &PrefixTracker{}
}

// prefixTracker preserves the internal name used by existing tests.
type prefixTracker = PrefixTracker

type prefixSegment struct {
	digest [sha256.Size]byte
	size   int
}

type prefixCandidate struct {
	snap    *observe.PrefixSnapshot
	static  [4]prefixSegment
	history []prefixSegment
}

func fingerprint(v any) prefixSegment {
	b, err := json.Marshal(v)
	if err != nil {
		return prefixSegment{}
	}
	return prefixSegment{sha256.Sum256(b), len(b)}
}

func (s prefixSegment) label() string {
	if s.size == 0 {
		return ""
	}
	return hex.EncodeToString(s.digest[:8])
}

func (p *PrefixTracker) setTools(seg prefixSegment) {
	p.mu.Lock()
	p.tools = seg
	p.mu.Unlock()
}

// compare computes the PrefixSnapshot for req against the last committed turn
// without mutating PrefixTracker state.
func (p *PrefixTracker) compare(req Request, reason string) prefixCandidate {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.compareLocked(req, reason)
}

// commit advances PrefixTracker to a previously compared candidate after the
// corresponding model request has been confirmed.
func (p *PrefixTracker) commit(c prefixCandidate) {
	p.mu.Lock()
	p.commitLocked(c)
	p.mu.Unlock()
}

func (p *PrefixTracker) observe(req Request, reason string) *observe.PrefixSnapshot {
	p.mu.Lock()
	defer p.mu.Unlock()
	cand := p.compareLocked(req, reason)
	p.commitLocked(cand)
	return cand.snap
}

func (p *PrefixTracker) compareLocked(req Request, reason string) prefixCandidate {
	static := [4]prefixSegment{}
	if len(req.Tools) > 0 {
		if p.tools.size > 0 {
			static[0] = p.tools
		} else {
			static[0] = fingerprint(req.Tools)
		}
	}
	base := staticPrefixEnd(req.Messages)
	system := 0
	for system < base && req.Messages[system].Role == "system" {
		system++
	}
	if system > 0 {
		static[1] = fingerprint(req.Messages[:system])
	}
	if system < base {
		if req.Messages[system].projectContext || strings.HasPrefix(req.Messages[system].Content, "Project Context\n") {
			static[2] = fingerprint(req.Messages[system])
			system++
		}
		if system < base {
			static[3] = fingerprint(req.Messages[system])
		}
	}
	snap := &observe.PrefixSnapshot{
		PromptVersion: PromptContractVersion, ToolSchemaVersion: ToolSchemaVersion,
		ToolSchemaHash: static[0].label(), SystemPromptHash: static[1].label(),
		ProjectContextHash: static[2].label(), TaskPromptHash: static[3].label(),
	}
	var prefixBytes, commonBytes int
	for i, name := range [...]string{"tool_schema", "system_prompt", "project_context", "task_prompt"} {
		seg := static[i]
		prefixBytes += seg.size
		if !p.seen || snap.PrefixChangedAt != "" {
			continue
		}
		if seg != p.static[i] {
			snap.PrefixChangedAt = name
		} else {
			commonBytes += seg.size
		}
	}
	oldLen := len(p.history)
	history := req.Messages[base:]
	var histSegs []prefixSegment
	if len(history) > 0 {
		histSegs = make([]prefixSegment, len(history))
		h := sha256.New()
		for i, msg := range history {
			seg := fingerprint(msg)
			if p.seen && i < oldLen && snap.PrefixChangedAt == "" {
				if seg != p.history[i] {
					snap.PrefixChangedAt = "conversation"
				} else {
					commonBytes += seg.size
				}
			}
			histSegs[i] = seg
			_, _ = h.Write(seg.digest[:])
		}
		var digest [sha256.Size]byte
		snap.ConversationPrefixHash = hex.EncodeToString(h.Sum(digest[:0])[:8])
	}
	if p.seen && len(history) < oldLen && snap.PrefixChangedAt == "" {
		snap.PrefixChangedAt = "conversation"
	}
	if snap.PrefixChangedAt != "" {
		if reason == "" {
			reason = "prefix_diverged"
		}
		snap.PrefixChangeReason = reason
	}
	snap.PrefixTokenEstimate = prefixBytes / 4
	snap.LongestCommonPrefix = commonBytes / 4
	return prefixCandidate{snap: snap, static: static, history: histSegs}
}

func (p *PrefixTracker) commitLocked(c prefixCandidate) {
	p.static = c.static
	p.history = c.history
	p.seen = true
}
