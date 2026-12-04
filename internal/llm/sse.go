package llm

import (
	"bytes"
	"encoding/json"
	"mime"
	"strings"
)

const (
	maxSSELineBytes  = 4 << 20
	maxSSEEventBytes = 8 << 20
	maxSSEEvents     = 32768
	maxSSEChoices    = 128
	maxSSETools      = 128
)

func isSSEPayload(contentType string, data []byte) bool {
	media, _, _ := mime.ParseMediaType(contentType)
	if media == "text/event-stream" {
		return true
	}
	head := bytes.TrimLeft(bytes.TrimPrefix(data[:min(len(data), 4096)], []byte{0xef, 0xbb, 0xbf}), " \t\r\n")
	return bytes.HasPrefix(head, []byte("data:")) || bytes.HasPrefix(head, []byte("event:")) ||
		((bytes.HasPrefix(head, []byte("id:")) || bytes.HasPrefix(head, []byte(":"))) &&
			(bytes.Contains(head, []byte("\ndata:")) || bytes.Contains(head, []byte("\rdata:"))))
}

// walkSSE emits one event at a time. In addition to standard framing, a line
// containing a complete bare data object can precede another data line without
// a blank separator (legacy gateway framing). Named events are not split.
func walkSSE(data []byte, emit func(string, []byte) error) error {
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	var name string
	var event []byte
	var hasData bool
	var lines, events int
	flush := func() error {
		if hasData || name != "" {
			events++
			if events > maxSSEEvents {
				return &ProtocolError{Code: "response_too_large"}
			}
			if err := emit(name, event); err != nil {
				return err
			}
		}
		name, event, hasData, lines = "", nil, false, 0
		return nil
	}
	for len(data) > 0 {
		i := bytes.IndexAny(data, "\r\n")
		if i < 0 {
			if len(data) > maxSSELineBytes {
				return &ProtocolError{Code: "response_too_large"}
			}
			return &ProtocolError{Code: "truncated_sse"}
		}
		if i > maxSSELineBytes {
			return &ProtocolError{Code: "response_too_large"}
		}
		line := data[:i]
		if data[i] == '\r' && i+1 < len(data) && data[i+1] == '\n' {
			i++
		}
		data = data[i+1:]
		if len(line) == 0 {
			if err := flush(); err != nil {
				return err
			}
			continue
		}
		if line[0] == ':' {
			continue
		}
		field, value, _ := bytes.Cut(line, []byte(":"))
		value = bytes.TrimPrefix(value, []byte(" "))
		switch string(field) {
		case "event":
			if name != "" || hasData {
				return &ProtocolError{Code: "invalid_sse"}
			}
			name = string(value)
		case "data":
			if name == "" && lines == 1 {
				v := bytes.TrimSpace(event)
				if bytes.Equal(v, []byte("[DONE]")) || (len(v) > 0 && v[0] == '{' && json.Valid(v)) {
					if err := flush(); err != nil {
						return err
					}
				}
			}
			if len(event)+len(value)+1 > maxSSEEventBytes {
				return &ProtocolError{Code: "response_too_large"}
			}
			if hasData {
				event = append(event, '\n')
				event = append(event, value...)
			} else {
				// Keep the first line zero-copy without sharing spare capacity.
				event = value[:len(value):len(value)]
			}
			hasData = true
			lines++
		case "id", "retry":
			// Transport metadata; this client never reconnects to a stream.
		default:
			return &ProtocolError{Code: "invalid_sse"}
		}
	}
	return flush()
}

type sseToolDelta struct {
	Index    *int   `json:"index"`
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type sseChoiceDelta struct {
	Role      string         `json:"role"`
	Content   string         `json:"content"`
	Reasoning string         `json:"reasoning_content"`
	Tools     []sseToolDelta `json:"tool_calls"`
}

type sseChatChunk struct {
	Model   string `json:"model"`
	Choices []struct {
		Index  *int            `json:"index"`
		Finish string          `json:"finish_reason"`
		Delta  *sseChoiceDelta `json:"delta"`
	} `json:"choices"`
	Usage *chatWireUsage  `json:"usage"`
	Error json.RawMessage `json:"error"`
}

type sseTool struct {
	id         string
	name, args strings.Builder
}

type chatSSE struct {
	model              string
	content, reasoning strings.Builder
	tools              map[int]*sseTool
	ids                map[string]int
	usage              chatWireUsage
	finish             string
	finished           [maxSSEChoices]bool
	done, sawChoice    bool
}

func (s *chatSSE) acceptEvent(name string, payload []byte) error {
	if name == "error" {
		return &ProtocolError{Code: "provider_error"}
	}
	payload = bytes.TrimSpace(payload)
	if len(payload) == 0 && name == "" && !s.done {
		return nil
	}
	if s.done {
		return &ProtocolError{Code: "invalid_sse"}
	}
	if bytes.Equal(payload, []byte("[DONE]")) {
		s.done = true
		return nil
	}
	var chunk sseChatChunk
	if len(payload) == 0 || payload[0] != '{' || json.Unmarshal(payload, &chunk) != nil {
		return &ProtocolError{Code: "malformed_json"}
	}
	if len(chunk.Error) != 0 && !bytes.Equal(chunk.Error, []byte("null")) {
		return &ProtocolError{Code: "provider_error"}
	}
	if s.finish != "" && (len(chunk.Choices) != 0 || chunk.Usage == nil) {
		return &ProtocolError{Code: "invalid_sse"}
	}
	if model := strings.TrimSpace(chunk.Model); model != "" {
		if s.model != "" && s.model != model {
			return &ProtocolError{Code: "invalid_sse"}
		}
		s.model = model
	}
	var seen [maxSSEChoices]bool
	for _, choice := range chunk.Choices {
		if choice.Index == nil || *choice.Index < 0 || *choice.Index >= len(seen) || seen[*choice.Index] || s.finished[*choice.Index] {
			return &ProtocolError{Code: "invalid_sse"}
		}
		i := *choice.Index
		seen[i] = true
		s.finished[i] = choice.Finish != ""
		if i != 0 {
			continue
		}
		s.sawChoice = true
		if d := choice.Delta; d != nil {
			if d.Role != "" && d.Role != "assistant" {
				return &ProtocolError{Code: "invalid_sse"}
			}
			s.content.WriteString(d.Content)
			s.reasoning.WriteString(d.Reasoning)
			var seenTools [maxSSETools]bool
			for _, call := range d.Tools {
				if call.Index == nil || *call.Index < 0 || *call.Index >= len(seenTools) || seenTools[*call.Index] {
					return &ProtocolError{Code: "invalid_sse"}
				}
				seenTools[*call.Index] = true
				if err := s.appendTool(*call.Index, call); err != nil {
					return err
				}
			}
		}
		s.finish = choice.Finish
	}
	if chunk.Usage != nil && s.finish == "" {
		return &ProtocolError{Code: "invalid_sse"}
	}
	if chunk.Usage != nil && !mergeChatUsage(&s.usage, chunk.Usage) {
		return &ProtocolError{Code: "invalid_sse"}
	}
	return nil
}

func (s *chatSSE) appendTool(i int, d sseToolDelta) error {
	if d.Type != "" && d.Type != "function" {
		return &ProtocolError{Code: "invalid_sse"}
	}
	if s.tools == nil {
		s.tools, s.ids = make(map[int]*sseTool), make(map[string]int)
	}
	a := s.tools[i]
	if a == nil {
		a = &sseTool{}
		s.tools[i] = a
	}
	if d.ID != "" {
		old, exists := s.ids[d.ID]
		if (exists && old != i) || (a.id != "" && a.id != d.ID) {
			return &ProtocolError{Code: "invalid_tool_call_id"}
		}
		a.id, s.ids[d.ID] = d.ID, i
	}
	a.name.WriteString(d.Function.Name)
	a.args.WriteString(d.Function.Arguments)
	return nil
}

func parseChatSSEPayload(data []byte) (*Response, error) {
	var stream chatSSE
	if err := walkSSE(data, stream.acceptEvent); err != nil {
		return nil, err
	}
	if !stream.done || (stream.sawChoice && stream.finish == "") {
		return nil, &ProtocolError{Code: "truncated_sse"}
	}
	if !stream.sawChoice {
		return nil, &ProtocolError{Code: "missing_output"}
	}
	if stream.finish != "stop" && stream.finish != "tool_calls" {
		return nil, &ProtocolError{Code: "invalid_sse"}
	}
	if (stream.finish == "tool_calls") != (len(stream.tools) > 0) {
		return nil, &ProtocolError{Code: "invalid_sse"}
	}
	msg := Message{Role: "assistant", Content: stream.content.String(), ReasoningContent: stream.reasoning.String()}
	if len(stream.tools) != 0 {
		msg.ToolCalls = make([]ToolCall, 0, len(stream.tools))
		for i := 0; i < len(stream.tools); i++ {
			a := stream.tools[i]
			if a == nil {
				return nil, &ProtocolError{Code: "invalid_sse"}
			}
			if strings.TrimSpace(a.id) == "" {
				return nil, &ProtocolError{Code: "invalid_tool_call_id"}
			}
			args := strings.TrimSpace(a.args.String())
			if strings.TrimSpace(a.name.String()) == "" || len(args) == 0 || args[0] != '{' || !json.Valid([]byte(args)) {
				return nil, &ProtocolError{Code: "invalid_sse"}
			}
			tc := ToolCall{ID: a.id, Type: "function"}
			tc.Function.Name, tc.Function.Arguments = a.name.String(), a.args.String()
			msg.ToolCalls = append(msg.ToolCalls, tc)
		}
	}
	if len(msg.ToolCalls) == 0 && strings.TrimSpace(msg.Content) == "" {
		return nil, &ProtocolError{Code: "missing_output"}
	}
	return &Response{Message: msg, FinishReason: stream.finish, Usage: stream.usage.toUsage(), Model: stream.model}, nil
}

// A usage-only frame may repeat a reported field or add a missing field; it
// cannot revise previously reported counts, including zero-valued aliases.
func mergeChatUsage(dst, src *chatWireUsage) bool {
	merge := func(d **int, s *int) bool {
		if s == nil {
			return true
		}
		if *d == nil {
			*d = s
		}
		return **d == *s
	}
	if !merge(&dst.PromptTokens, src.PromptTokens) || !merge(&dst.CompletionTokens, src.CompletionTokens) || !merge(&dst.TotalTokens, src.TotalTokens) ||
		!merge(&dst.PromptCacheHitTokens, src.PromptCacheHitTokens) || !merge(&dst.PromptCacheMissTokens, src.PromptCacheMissTokens) ||
		!merge(&dst.CachedTokens, src.CachedTokens) || !merge(&dst.CacheReadInputTokens, src.CacheReadInputTokens) ||
		!merge(&dst.CacheCreationInputTokens, src.CacheCreationInputTokens) {
		return false
	}
	if x := src.PromptTokensDetails; x != nil {
		if dst.PromptTokensDetails == nil {
			dst.PromptTokensDetails = &wireTokenDetails{}
		}
		d := dst.PromptTokensDetails
		if !merge(&d.CachedTokens, x.CachedTokens) || !merge(&d.CacheWriteTokens, x.CacheWriteTokens) || !merge(&d.CacheCreationInputTokens, x.CacheCreationInputTokens) {
			return false
		}
	}
	if x := src.CompletionTokensDetails; x != nil {
		if dst.CompletionTokensDetails == nil {
			dst.CompletionTokensDetails = &wireOutputDetails{}
		}
		return merge(&dst.CompletionTokensDetails.ReasoningTokens, x.ReasoningTokens)
	}
	return true
}
