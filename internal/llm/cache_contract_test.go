package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRepairDirectiveSurvivesEpoch(t *testing.T) {
	for _, proto := range []string{ProtocolOpenAIChat, ProtocolOpenAIResponses} {
		t.Run(proto, func(t *testing.T) {
			const directive = "CORRECT_FIXTURE_HEADER_BEFORE_PUBLISHING"
			var requests [][]byte
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				requests = append(requests, body)
				if len(requests) == 1 {
					io.WriteString(w, responseJSON(proto, "", [][3]string{{"one", "read", `{}`}}))
				} else {
					io.WriteString(w, responseJSON(proto, "done", nil))
				}
			}))
			defer srv.Close()
			c := NewClient(Config{BaseURL: srv.URL, Protocol: proto, Model: "fixture"}, NewMeter(Budget{}))
			msgs := []Message{{Role: "system", Content: "fixed rules"}, {Role: "user", Content: "document the fixture"}, {Role: "assistant", Content: strings.Repeat("old draft ", 240)}, RepairMessage(directive)}
			tool := Tool{Name: "read", Parameters: `{"type":"object"}`, Run: func(context.Context, json.RawMessage) (string, error) { return "fresh fixture evidence", nil }}
			res, err := c.Run(context.Background(), msgs, []Tool{tool}, LoopOptions{ContextTokens: 1250, EpochTriggerTokens: 430})
			if err != nil || len(requests) != 2 || res.EpochResets != 1 {
				t.Fatalf("fixture did not cross one epoch: calls=%d err=%v result=%+v", len(requests), err, res)
			}
			if !bytes.Contains(requests[0], []byte(directive)) || !bytes.Contains(requests[1], []byte("fresh fixture evidence")) || !bytes.Contains(requests[1], []byte(directive)) || bytes.Contains(requests[1], []byte("old draft")) {
				t.Fatal("reset must keep active feedback and fresh evidence, not retain the old draft")
			}
		})
	}
}

func TestBatchesFitActualWireBudgetWithCacheKey(t *testing.T) {
	for _, proto := range []string{ProtocolOpenAIChat, ProtocolOpenAIResponses} {
		for _, key := range []string{"", "rwiki-0123456789abcdef01234567"} {
			t.Run(fmt.Sprintf("%s/key-length-%d", proto, len(key)), func(t *testing.T) {
				var requests [][]byte
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					body, _ := io.ReadAll(r.Body)
					requests = append(requests, body)
					if len(requests) == 1 {
						io.WriteString(w, responseJSON(proto, "", [][3]string{{"one", "read", `{}`}}))
					} else {
						io.WriteString(w, responseJSON(proto, "done", nil))
					}
				}))
				defer srv.Close()
				c := NewClient(Config{BaseURL: srv.URL, Protocol: proto, Model: "fixture", MaxOutputTokens: 64, Cache: CacheConfig{Enabled: CacheModeOn}}, NewMeter(Budget{}))
				tool := Tool{Name: "read", Parameters: `{"type":"object"}`, Run: func(context.Context, json.RawMessage) (string, error) { return strings.Repeat("x", 4000), nil }}
				res, err := c.Run(context.Background(), []Message{{Role: "system", Content: "fixed rules"}, {Role: "user", Content: "document the fixture"}}, []Tool{tool}, LoopOptions{ContextTokens: 300, EpochTriggerTokens: 300, PromptCacheKey: key, MaxSteps: 2})
				if err != nil || len(requests) != 2 || res.Final != "done" {
					t.Fatalf("shrinkable batch should finish: calls=%d err=%v", len(requests), err)
				}
				for _, raw := range requests {
					if EstimateRequestTokens(raw) > 300 || bytes.Contains(raw, []byte(`"prompt_cache_key"`)) != (key != "") {
						t.Fatalf("wire budget or key mismatch (%d tokens)", EstimateRequestTokens(raw))
					}
				}
				if !bytes.Contains(requests[1], []byte("output truncated")) {
					t.Fatal("expected truncation of unsent tool output")
				}
			})
		}
	}
}

func TestCacheKeySeparatesRoutingNamespaces(t *testing.T) {
	prefix := strings.Repeat("s", 90)
	base := Config{BaseURL: "https://gateway.example/v1", Model: "m", Protocol: ProtocolOpenAIChat, CacheIdentity: "account-a", Cache: CacheConfig{Enabled: "on", Key: prefix + "a"}}
	key := func(cfg Config, project string) string {
		t.Helper()
		body, err := NewClient(cfg, NewMeter(Budget{})).body(Request{PromptCacheKey: project})
		if err != nil {
			t.Fatal(err)
		}
		var payload struct {
			Key string `json:"prompt_cache_key"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}
		if len(payload.Key) > 64 || !strings.HasPrefix(payload.Key, "rwiki-") {
			t.Fatalf("invalid key: %q", payload.Key)
		}
		return payload.Key
	}
	original := key(base, "project-a")
	if key(base, "project-b") == original {
		t.Fatal("projects share a routing hint")
	}
	for _, alter := range []func(*Config){
		func(c *Config) { c.Cache.Key = prefix + "b" },
		func(c *Config) { c.Protocol = ProtocolOpenAIResponses },
		func(c *Config) { c.Model = "other" },
		func(c *Config) { c.BaseURL = "https://gateway.example/tenant-b/v1" },
		func(c *Config) { c.CacheIdentity = "account-b" },
	} {
		c := base
		alter(&c)
		if key(c, "project-a") == original {
			t.Fatalf("routing namespace reused after config change: %+v", c)
		}
	}
}

func TestCacheSchemaPreservesLargeNumbersOnBothWires(t *testing.T) {
	for _, proto := range []string{ProtocolOpenAIChat, ProtocolOpenAIResponses} {
		c := NewClient(Config{Protocol: proto}, NewMeter(Budget{}))
		tool := Tool{Name: "lookup", Parameters: `{"enum":[9007199254740993,1.234567890123456789e-21,0]}`}
		body, err := c.body(Request{Tools: CanonicalToolSpecs([]ToolSpec{tool.spec()})})
		if err != nil || !bytes.Contains(body, []byte(`"enum":[9007199254740993,1.234567890123456789e-21,0]`)) {
			t.Fatalf("%s changed numeric precision or order: %v / %s", proto, err, body)
		}
	}
}

func TestResponsesRejectsNativeReasoningContinuationWithoutRetry(t *testing.T) {
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		io.WriteString(w, `{"status":"completed","output":[{"type":"reasoning","id":"opaque"},{"type":"function_call","call_id":"a","name":"read","arguments":"{}"}],"usage":{"input_tokens":100,"output_tokens":20}}`)
	}))
	defer s.Close()
	m := NewMeter(Budget{})
	c := NewClient(Config{BaseURL: s.URL, Protocol: ProtocolOpenAIResponses}, m)
	tools := []Tool{{Name: "read", Run: func(context.Context, json.RawMessage) (string, error) {
		t.Fatal("unsupported continuation executed a tool")
		return "", nil
	}}}
	_, err := c.Run(context.Background(), []Message{{Role: "user", Content: "test"}}, tools, LoopOptions{})
	if pe, ok := err.(*ProtocolError); !ok || pe.Code != "unsupported_responses_reasoning" || calls != 1 || m.Stats().Total() != 120 {
		t.Fatalf("unsupported continuation: err=%v calls=%d usage=%+v", err, calls, m.Stats())
	}
}
