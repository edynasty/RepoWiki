package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCacheAccountingWeightedColdHotAndMissingVsZero(t *testing.T) {
	t.Run("missing cache field stays unmeasured while explicit zero is 0 percent", func(t *testing.T) {
		mMissing := NewMeter(Budget{})
		uMissing := parseChatTestUsage(t, `{"prompt_tokens":1000,"completion_tokens":50,"total_tokens":1050}`)
		if uMissing.CacheMeasured {
			t.Fatalf("missing cache fields wrongly marked CacheMeasured=true: %+v", uMissing)
		}
		mMissing.EndWithScope(RequestScope{TaskID: "t1", PrefixFamily: "p1"}, uMissing, 1000, 100)
		stMissing := mMissing.Stats()
		if stMissing.CacheTelemetry != CacheTelemetryUnmeasured || stMissing.OverallCacheHitRate != nil {
			t.Fatalf("missing telemetry = %+v, want unmeasured and nil hit rate", stMissing)
		}

		mZero := NewMeter(Budget{})
		uZero := parseChatTestUsage(t, `{"prompt_tokens":1000,"completion_tokens":50,"total_tokens":1050,"prompt_tokens_details":{"cached_tokens":0}}`)
		if !uZero.CacheMeasured || uZero.CachedTokens != 0 {
			t.Fatalf("explicit zero cache wrongly parsed: %+v", uZero)
		}
		mZero.EndWithScope(RequestScope{TaskID: "t1", PrefixFamily: "p1"}, uZero, 1000, 100)
		stZero := mZero.Stats()
		if stZero.CacheTelemetry != CacheTelemetryMeasured || stZero.OverallCacheHitRate == nil || *stZero.OverallCacheHitRate != 0 {
			t.Fatalf("explicit zero telemetry = %+v, want measured and 0.0%% hit rate", stZero)
		}
	})

	t.Run("DeepSeek native hit/miss and Anthropic cache_creation_input_tokens", func(t *testing.T) {
		uDS := parseChatTestUsage(t, `{"prompt_tokens":10000,"completion_tokens":200,"total_tokens":10200,"prompt_cache_hit_tokens":9900,"prompt_cache_miss_tokens":100}`)
		if !uDS.CacheMeasured || uDS.CachedTokens != 9900 || uDS.CacheReadTokens != 9900 {
			t.Fatalf("DeepSeek usage = %+v", uDS)
		}

		uGW := parseChatTestUsage(t, `{"prompt_tokens":5000,"completion_tokens":100,"total_tokens":5100,"cache_read_input_tokens":4000,"cache_creation_input_tokens":800,"completion_tokens_details":{"reasoning_tokens":40}}`)
		if !uGW.CacheMeasured || uGW.CachedTokens != 4000 || uGW.CacheWriteTokens != 800 || uGW.ReasoningTokens != 40 {
			t.Fatalf("Gateway usage = %+v", uGW)
		}
	})

	t.Run("token-weighted run rate vs naive arithmetic mean and cold/hot TTL split", func(t *testing.T) {
		now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
		m := NewMeter(Budget{})
		m.SetCacheTTL(5 * time.Minute)
		m.SetClock(func() time.Time { return now })

		// Cold request 1: 1,000 prompt, 0 cached (0%).
		m.EndWithScope(RequestScope{TaskID: "t1", SessionID: "s1", WorkerID: "W1", RequestID: "r1", PrefixFamily: "famA"},
			Usage{PromptTokens: 1000, CachedTokens: 0, CompletionTokens: 100, CacheMeasured: true, presence: usageComplete}, 1000, 100)

		// Hot request 2 (within TTL): 19,000 prompt, 18,810 cached (99.0%).
		now = now.Add(10 * time.Second)
		m.EndWithScope(RequestScope{TaskID: "t1", SessionID: "s1", WorkerID: "W1", RequestID: "r2", PrefixFamily: "famA"},
			Usage{PromptTokens: 19000, CachedTokens: 18810, CacheWriteTokens: 190, CompletionTokens: 150, CacheMeasured: true, presence: usageComplete}, 19000, 150)

		// Naive average of (0% + 99%) / 2 = 49.5%. Token-weighted = 18810 / 20000 = 94.05%!
		st := m.Stats()
		if st.OverallCacheHitRate == nil || *st.OverallCacheHitRate != 94.05 {
			t.Fatalf("OverallCacheHitRate = %v, want 94.05 (token-weighted, NOT naive mean 49.5)", st.OverallCacheHitRate)
		}
		if st.ColdCacheHitRate == nil || *st.ColdCacheHitRate != 0 {
			t.Fatalf("ColdCacheHitRate = %v, want 0", st.ColdCacheHitRate)
		}
		if st.HotCacheHitRate == nil || *st.HotCacheHitRate != 99.0 {
			t.Fatalf("HotCacheHitRate = %v, want 99.0", st.HotCacheHitRate)
		}
		if st.CacheWriteTokens != 190 || st.UncachedInputTokens != 1190 {
			t.Fatalf("CacheWrite=%d Uncached=%d, want 190 / 1190", st.CacheWriteTokens, st.UncachedInputTokens)
		}
		bd := m.Breakdown()
		if len(bd.Tasks) != 1 || len(bd.Sessions) != 1 || len(bd.Workers) != 1 || len(bd.Requests) != 2 {
			t.Fatalf("unexpected breakdown counts: %+v", bd)
		}

		// After TTL expires, next request in famA is classified as cold again.
		now = now.Add(10 * time.Minute)
		cold := m.EndWithScope(RequestScope{TaskID: "t2", SessionID: "s2", WorkerID: "W1", RequestID: "r3", PrefixFamily: "famA"},
			Usage{PromptTokens: 2000, CachedTokens: 0, CompletionTokens: 50, CacheMeasured: true, presence: usageComplete}, 2000, 50)
		if !cold {
			t.Fatal("expected request after TTL expiry to be classified as cold")
		}
	})
}

func TestProviderCacheCapabilitiesGating(t *testing.T) {
	// Generic OpenAI-compatible gateway (e.g. DeepSeek/local proxy) in auto mode:
	// MUST NOT send OpenAI-only prompt_cache_key or prompt_cache_retention!
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		io.WriteString(w, completion("ok", "", ""))
	}))
	defer srv.Close()

	cGeneric := NewClient(Config{
		Protocol: ProtocolOpenAIChat,
		BaseURL:  srv.URL,
		Model:    "combo/deepseek-v4.1-flash",
		Cache:    CacheConfig{Enabled: CacheModeAuto},
	}, NewMeter(Budget{}))
	if _, err := cGeneric.Complete(context.Background(), Request{
		Messages:       []Message{{Role: "user", Content: "hi"}},
		PromptCacheKey: "rwiki-proj-abc",
	}); err != nil {
		t.Fatal(err)
	}
	if _, has := gotBody["prompt_cache_key"]; has {
		t.Fatalf("generic chat endpoint unexpectedly received prompt_cache_key: %v", gotBody)
	}

	// Generic Responses gateway also defaults to no extension fields.
	gotBody = nil
	srvResp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		io.WriteString(w, `{"status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"ok"}]}],"usage":{"input_tokens":10,"output_tokens":5,"total_tokens":15,"input_tokens_details":{"cached_tokens":8}}}`)
	}))
	defer srvResp.Close()

	cResp := NewClient(Config{
		Protocol: ProtocolOpenAIResponses,
		BaseURL:  srvResp.URL,
		Model:    "gpt-6-luna",
		Cache:    CacheConfig{Enabled: CacheModeAuto},
	}, NewMeter(Budget{}))
	if _, err := cResp.Complete(context.Background(), Request{
		Messages:       []Message{{Role: "user", Content: "hi"}},
		PromptCacheKey: "rwiki-proj-abc",
	}); err != nil {
		t.Fatal(err)
	}
	if _, ok := gotBody["prompt_cache_key"]; ok {
		t.Fatalf("generic Responses unexpectedly received prompt_cache_key: %v", gotBody)
	}
	optedIn := NewClient(Config{Protocol: ProtocolOpenAIResponses, BaseURL: srvResp.URL, Model: "gpt-6-luna", Cache: CacheConfig{Enabled: CacheModeOn, Key: "local-salt", Retention: "in_memory"}}, NewMeter(Budget{}))
	if _, err := optedIn.Complete(context.Background(), Request{Messages: []Message{{Role: "user", Content: "hi"}}, PromptCacheKey: "rwiki-proj-abc"}); err != nil {
		t.Fatal(err)
	}
	key, _ := gotBody["prompt_cache_key"].(string)
	if !strings.HasPrefix(key, "rwiki-") || len(key) > 64 || strings.Contains(key, "local-salt") || gotBody["prompt_cache_retention"] != "in_memory" {
		t.Fatalf("explicit gateway opt-in: %v", gotBody)
	}

	// CacheModeOff disables prompt_cache_key even on Responses API.
	gotBody = nil
	cOff := NewClient(Config{
		Protocol: ProtocolOpenAIResponses,
		BaseURL:  srvResp.URL,
		Model:    "gpt-6-luna",
		Cache:    CacheConfig{Enabled: CacheModeOff},
	}, NewMeter(Budget{}))
	if _, err := cOff.Complete(context.Background(), Request{
		Messages:       []Message{{Role: "user", Content: "hi"}},
		PromptCacheKey: "rwiki-proj-abc",
	}); err != nil {
		t.Fatal(err)
	}
	if _, has := gotBody["prompt_cache_key"]; has {
		t.Fatalf("cache off still sent prompt_cache_key: %v", gotBody)
	}
}

func parseChatTestUsage(t *testing.T, usageJSON string) Usage {
	t.Helper()
	payload := `{"choices":[{"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":` + usageJSON + `}`
	resp, err := parseChatPayload([]byte(payload))
	if err != nil {
		t.Fatal(err)
	}
	return resp.Usage
}
