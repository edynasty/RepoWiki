package observe

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

const (
	redactedPlaceholder = "[REDACTED]"
	maxMessageBytes     = 512
)

var secretPatterns = []*regexp.Regexp{
	// Authorization / Bearer headers.
	regexp.MustCompile(`(?i)\b(authorization\s*[:=]\s*)(bearer\s+)?[A-Za-z0-9._~+/=-]{8,}`),
	regexp.MustCompile(`(?i)\b(bearer\s+)[A-Za-z0-9._~+/=-]{12,}`),
	// Header-style API keys.
	regexp.MustCompile(`(?i)\b((?:x-api-key|api[-_]?key|access[-_]?token|refresh[-_]?token|session[-_]?token|secret[-_]?key|client[-_]?secret|password|passwd|auth[-_]?token)\s*[:=]\s*)["']?[^\s"',;]{6,}["']?`),
	// Common vendor token prefixes (OpenAI, Anthropic, GitHub, Slack, Google, AWS).
	regexp.MustCompile(`\bsk-(?:proj-|ant-|live-|test-)?[A-Za-z0-9_-]{16,}\b`),
	regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b`),
	regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}\b`),
	regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}\b`),
	regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{20,}\b`),
	regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`),
	// JWT tokens (three base64url segments).
	regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b`),
	// PEM private key blocks.
	regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`),
}

// RedactText removes credentials, auth headers, and secret tokens from s.
func RedactText(s string) string {
	if s == "" {
		return ""
	}
	out := s
	for i, re := range secretPatterns {
		switch i {
		case 0:
			out = re.ReplaceAllString(out, "${1}${2}"+redactedPlaceholder)
		case 1, 2:
			out = re.ReplaceAllString(out, "${1}"+redactedPlaceholder)
		default:
			out = re.ReplaceAllString(out, redactedPlaceholder)
		}
	}
	return out
}

// SafeLabel limits identifiers to short printable labels. Invalid or
// credential-shaped values are omitted rather than echoed.
func SafeLabel(s string) string {
	if len(s) > 128 || RedactText(s) != s || strings.Contains(s, "://") {
		return ""
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("-_.:/[]", r) {
			return ""
		}
	}
	return s
}

// SafeExecutorLabel validates executor display labels such as
// "deepseek (openai-chat:combo/deepseek-v4.1-flash)" without relaxing SafeLabel
// for strict identifiers (run IDs, event types, task IDs, model labels).
// It rejects empty/trimmed-unequal values, lengths over 128 bytes, URL schemes
// or userinfo, control/format characters, and credential-shaped values.
func SafeExecutorLabel(s string) string {
	if s == "" || len(s) > 128 || strings.TrimSpace(s) != s || RedactText(s) != s || strings.Contains(s, "://") {
		return ""
	}
	for _, r := range s {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ""
		}
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("-_.:/[]() ", r) {
			return ""
		}
	}
	return s
}

// SessionLabel makes a native session ID correlatable without exposing it.
func SessionLabel(s string) string {
	if s == "" || len(s) > 512 {
		return ""
	}
	h := sha256.Sum256([]byte(s))
	return fmt.Sprintf("agent-session-%x", h[:12])
}

// SanitizeEvent bounds labels and permits only runtime metadata. Producers
// must supply program-authored messages, never diagnostics from external code.
func SanitizeEvent(ev Event) Event {
	ev.Message = clipUTF8(RedactText(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, ev.Message)), maxMessageBytes)
	for _, label := range []*string{&ev.Type, &ev.RunID, &ev.TaskID, &ev.WorkerID, &ev.SessionID, &ev.RequestID, &ev.RequestedModel, &ev.ObservedModel, &ev.ReasoningEffort, &ev.Protocol, &ev.Status, &ev.ErrorCode, &ev.ToolName} {
		*label = SafeLabel(*label)
	}
	ev.Executor = SafeExecutorLabel(ev.Executor)
	ev.InvocationID, ev.TurnID = SafeLabel(ev.InvocationID), SafeLabel(ev.TurnID)
	if ev.Cache != nil && len(ev.Cache.Fields) != 0 {
		cache := *ev.Cache
		cache.Fields = nil
		for _, field := range ev.Cache.Fields {
			if len(cache.Fields) == 8 {
				break
			}
			switch field.Name {
			case "cached_tokens", "cache_read_input_tokens", "prompt_cache_hit_tokens", "prompt_cache_miss_tokens",
				"prompt_tokens_details.cached_tokens", "input_tokens_details.cached_tokens",
				"cache_creation_input_tokens", "prompt_tokens_details.cache_creation_input_tokens", "input_tokens_details.cache_creation_input_tokens",
				"prompt_tokens_details.cache_write_tokens", "input_tokens_details.cache_write_tokens":
				cache.Fields = append(cache.Fields, field)
			}
		}
		ev.Cache = &cache
	}
	if len(ev.Meta) > 0 {
		clean := make(map[string]any)
		for k, v := range ev.Meta {
			switch k {
			case "planned", "published", "unchanged", "rejected", "failed", "skipped", "concurrency", "phase", "attempt", "estimated_input_tokens", "tokens_before", "tokens_after", "evicted_messages", "output_bytes", "observed_inner_turns", "count", "dropped_events", "issue_count":
				switch v.(type) {
				case int, float64:
					clean[k] = v
				}
			case "agent_invocation", "agent_stream_turn", "truncated", "usage_partial":
				if b, ok := v.(bool); ok {
					clean[k] = b
				}
			case "operation", "action", "strategy", "affinity_group", "output_format", "observed_model_requests":
				if s, ok := v.(string); ok && SafeLabel(s) != "" {
					clean[k] = s
				}
			case "repair_mode":
				if s, ok := v.(string); ok && (s == "targeted_section" || s == "full_entry") {
					clean[k] = s
				}
			case "issue_codes":
				if list, ok := v.([]string); ok && len(list) > 0 {
					var safe []string
					for _, item := range list {
						if len(safe) >= 16 {
							break
						}
						if s := SafeLabel(item); s != "" {
							safe = append(safe, s)
						}
					}
					if len(safe) > 0 {
						clean[k] = safe
					}
				}
			case "native_session_id":
				if s, ok := v.(string); ok && strings.HasPrefix(s, "agent-session-") && len(s) == len("agent-session-")+24 && SafeLabel(s) != "" {
					clean[k] = s
				}
			case "stopped":
				if s, ok := v.(string); ok && (s == "budget exhausted" || s == "interrupted") {
					clean[k] = s
				}
			}
		}
		ev.Meta = clean
	}
	return ev
}

func clipUTF8(s string, maxBytes int) string {
	if maxBytes <= 0 || len(s) <= maxBytes {
		return s
	}
	cut := maxBytes
	for cut > 0 && (s[cut]&0xC0) == 0x80 {
		cut--
	}
	return s[:cut] + "…"
}
