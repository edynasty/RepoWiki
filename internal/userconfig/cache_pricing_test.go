package userconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCacheAndPricingConfigValidation(t *testing.T) {
	t.Run("valid auto cache and custom reference pricing", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "config.yaml")
		raw := `version: 1
default_executor: deepseek
pricing:
  deepseek-v4.1-flash:
    uncached_input_per_m: 0.27
    cached_input_per_m: 0.027
    cache_write_per_m: 0.0
    output_per_m: 1.10
    currency: USD
    price_source: reference:test
    effective_date: "2026-12-02"
executors:
  deepseek:
    type: api
    protocol: openai-chat
    base_url: https://api.example.com/v1
    model: combo/deepseek-v4.1-flash
    cache:
      enabled: auto
  codex:
    type: agent
    preset: codex
    model: gpt-6-luna
    reasoning_effort: medium
    cache:
      enabled: auto
`
		if err := os.WriteFile(cfgPath, []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv(EnvConfig, cfgPath)
		t.Setenv(EnvBaseURL, "")
		t.Setenv(EnvModel, "")
		t.Setenv(EnvProtocol, "")
		t.Setenv(EnvReasoningEffort, "")
		t.Setenv(EnvExecutor, "")
		cfg, _, err := Load()
		if err != nil {
			t.Fatalf("Load valid config failed: %v", err)
		}
		if cfg.Executors["deepseek"].Cache.Enabled != "auto" || cfg.Pricing["deepseek-v4.1-flash"].CachedInputPerM != 0.027 {
			t.Fatalf("parsed config mismatch: %+v", cfg)
		}
	})

	t.Run("invalid cache enabled fails loudly", func(t *testing.T) {
		c := &Config{
			Version: 1,
			Executors: map[string]ExecutorProfile{
				"ds": {Type: ExecutorAPI, BaseURL: "https://api.example.com/v1", Model: "m", Cache: CacheConfig{Enabled: "always"}},
			},
		}
		if err := c.Validate("config.yaml"); err == nil || !strings.Contains(err.Error(), "cache.enabled") {
			t.Fatalf("expected cache.enabled validation error, got %v", err)
		}
	})

	t.Run("agent profile rejects API-only cache key and retention", func(t *testing.T) {
		c := &Config{
			Version: 1,
			Executors: map[string]ExecutorProfile{
				"codex": {Type: ExecutorAgent, Preset: "codex", Cache: CacheConfig{Enabled: "auto", Retention: "24h"}},
			},
		}
		if err := c.Validate("config.yaml"); err == nil || !strings.Contains(err.Error(), "only valid for Direct API") {
			t.Fatalf("expected API-only cache field error, got %v", err)
		}
	})

	t.Run("gateway flags must not be silently ignored", func(t *testing.T) {
		for _, cache := range []CacheConfig{{Key: "configured"}, {Enabled: "off", Retention: "24h"}, {Enabled: "on", Retention: "unrecognized"}} {
			c := &Config{Version: 1, Executors: map[string]ExecutorProfile{"fixture": {Type: ExecutorAPI, Protocol: ProtocolOpenAIResponses, BaseURL: "https://gateway.example/v1", Model: "fixture", Cache: cache}}}
			if err := c.Validate("config.yaml"); err == nil {
				t.Fatalf("ineffective cache config accepted: %+v", cache)
			}
		}
	})

	t.Run("negative pricing fails loudly", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "bad.yaml")
		if err := os.WriteFile(cfgPath, []byte("version: 1\npricing:\n  m:\n    uncached_input_per_m: -1\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv(EnvConfig, cfgPath)
		if _, _, err := Load(); err == nil || !strings.Contains(err.Error(), "negative price") {
			t.Fatalf("expected negative price error, got %v", err)
		}
	})
}
