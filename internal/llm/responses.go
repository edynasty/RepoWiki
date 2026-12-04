package llm

import (
	"encoding/json"
	"strings"
)

// responsesBody builds a stateless OpenAI Responses API (/responses) request
// from the shared conversation transcript and tool definitions.
func (c *Client) responsesBody(req Request) ([]byte, error) {
	var instructions []string
	input := make([]any, 0, len(req.Messages))
	for _, m := range req.Messages {
		switch m.Role {
		case "system":
			if strings.TrimSpace(m.Content) != "" {
				instructions = append(instructions, m.Content)
			}
		case "user":
			input = append(input, map[string]any{
				"type":    "message",
				"role":    "user",
				"content": m.Content,
			})
		case "assistant":
			if m.Content != "" {
				input = append(input, map[string]any{
					"type":    "message",
					"role":    "assistant",
					"content": m.Content,
				})
			}
			for _, tc := range m.ToolCalls {
				input = append(input, map[string]any{
					"type":      "function_call",
					"call_id":   tc.ID,
					"name":      tc.Function.Name,
					"arguments": tc.Function.Arguments,
				})
			}
		case "tool":
			input = append(input, map[string]any{
				"type":    "function_call_output",
				"call_id": m.ToolCallID,
				"output":  m.Content,
			})
		}
	}

	payload := map[string]any{
		"model":  c.cfg.Model,
		"input":  input,
		"stream": false,
	}
	if len(instructions) > 0 {
		payload["instructions"] = strings.Join(instructions, "\n\n")
	}
	if len(req.Tools) > 0 {
		tools := make([]map[string]any, 0, len(req.Tools))
		for _, t := range req.Tools {
			tools = append(tools, map[string]any{
				"type":        "function",
				"name":        t.Function.Name,
				"description": t.Function.Description,
				"parameters":  t.Function.Parameters,
			})
		}
		payload["tools"] = tools
		choice := req.ToolChoice
		if choice == "" {
			choice = "auto"
		}
		payload["tool_choice"] = choice
	}
	if n := req.MaxTokens; n > 0 {
		payload["max_output_tokens"] = n
	} else if c.cfg.MaxOutputTokens > 0 {
		payload["max_output_tokens"] = c.cfg.MaxOutputTokens
	}
	if t := req.Temperature; t != nil {
		payload["temperature"] = *t
	} else if c.cfg.Temperature != nil {
		payload["temperature"] = *c.cfg.Temperature
	}
	if c.cfg.ReasoningEffort != "" {
		payload["reasoning"] = map[string]string{"effort": c.cfg.ReasoningEffort}
	}
	c.applyCacheParams(payload, req)
	return json.Marshal(payload)
}

func parseResponsesPayload(data []byte) (*Response, error) {
	var wire struct {
		Model             string `json:"model"`
		Status            string `json:"status"`
		IncompleteDetails *struct {
			Reason string `json:"reason"`
		} `json:"incomplete_details"`
		Output []struct {
			Type      string `json:"type"`
			ID        string `json:"id"`
			CallID    string `json:"call_id"`
			Name      string `json:"name"`
			Arguments string `json:"arguments"`
			Role      string `json:"role"`
			Content   []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
		OutputText string `json:"output_text"`
		Usage      struct {
			InputTokens              *int               `json:"input_tokens"`
			OutputTokens             *int               `json:"output_tokens"`
			TotalTokens              *int               `json:"total_tokens"`
			InputTokensDetails       *wireTokenDetails  `json:"input_tokens_details"`
			OutputTokensDetails      *wireOutputDetails `json:"output_tokens_details"`
			PromptCacheHitTokens     *int               `json:"prompt_cache_hit_tokens"`
			PromptCacheMissTokens    *int               `json:"prompt_cache_miss_tokens"`
			CachedTokens             *int               `json:"cached_tokens"`
			CacheReadInputTokens     *int               `json:"cache_read_input_tokens"`
			CacheCreationInputTokens *int               `json:"cache_creation_input_tokens"`
		} `json:"usage"`
		Error json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return nil, &ProtocolError{Code: "malformed_json"}
	}
	if len(wire.Error) != 0 && string(wire.Error) != "null" || wire.Status == "failed" {
		return nil, &ProtocolError{Code: "provider_error"}
	}

	msg := Message{Role: "assistant"}
	var textParts []string
	hasReasoning := false
	for _, item := range wire.Output {
		switch item.Type {
		case "reasoning":
			hasReasoning = true
		case "message":
			for _, c := range item.Content {
				if (c.Type == "output_text" || c.Type == "text") && c.Text != "" {
					textParts = append(textParts, c.Text)
				}
			}
		case "function_call":
			var tc ToolCall
			tc.ID = item.CallID
			tc.Type = "function"
			tc.Function.Name = item.Name
			tc.Function.Arguments = item.Arguments
			msg.ToolCalls = append(msg.ToolCalls, tc)
		}
	}
	if !validToolCallIDs(msg.ToolCalls) {
		return nil, &ProtocolError{Code: "invalid_tool_call_id"}
	}
	if len(textParts) > 0 {
		msg.Content = strings.Join(textParts, "\n")
	} else if len(msg.ToolCalls) == 0 && wire.OutputText != "" {
		msg.Content = wire.OutputText
	}
	if len(wire.Output) == 0 && msg.Content == "" {
		return nil, &ProtocolError{Code: "missing_output"}
	}

	finish := "stop"
	if wire.Status == "incomplete" && wire.IncompleteDetails != nil && wire.IncompleteDetails.Reason == "max_output_tokens" {
		finish = "length"
	} else if len(msg.ToolCalls) > 0 {
		finish = "tool_calls"
	}

	usage := apiUsageWithExtras(wire.Usage.InputTokens, wire.Usage.OutputTokens, wire.Usage.TotalTokens, wireUsageExtras{
		PromptDetails:            wire.Usage.InputTokensDetails,
		OutputDetails:            wire.Usage.OutputTokensDetails,
		PromptCacheHitTokens:     wire.Usage.PromptCacheHitTokens,
		PromptCacheMissTokens:    wire.Usage.PromptCacheMissTokens,
		CachedTokens:             wire.Usage.CachedTokens,
		CacheReadInputTokens:     wire.Usage.CacheReadInputTokens,
		CacheCreationInputTokens: wire.Usage.CacheCreationInputTokens,
		Responses:                true,
	})
	return &Response{Message: msg, FinishReason: finish, Usage: usage, Model: strings.TrimSpace(wire.Model), nativeReasoning: hasReasoning}, nil
}
