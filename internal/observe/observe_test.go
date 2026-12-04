package observe

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestBusConcurrentOrderingAndNonBlocking(t *testing.T) {
	bus := NewBus(BusDefaults{
		RunID:           "run-1",
		Executor:        "deepseek",
		RequestedModel:  "combo/deepseek-v4.1-flash",
		ReasoningEffort: "medium",
		Protocol:        "openai-chat",
	})
	var mu sync.Mutex
	var got []Event
	bus.Subscribe(SinkFunc(func(ev Event) {
		mu.Lock()
		got = append(got, ev)
		mu.Unlock()
	}))

	const workers = 8
	const perWorker = 40
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				bus.Emit(Event{
					Type:     EventToolCompleted,
					WorkerID: "W1",
					TaskID:   "modules/core",
				})
			}
		}(w)
	}
	wg.Wait()
	bus.Close()

	mu.Lock()
	defer mu.Unlock()
	want := workers * perWorker
	if len(got) != want {
		t.Fatalf("received %d events, want %d", len(got), want)
	}
	for i, ev := range got {
		if ev.SchemaVersion != SchemaVersion {
			t.Fatalf("event %d schema_version=%d, want %d", i, ev.SchemaVersion, SchemaVersion)
		}
		if ev.Sequence != uint64(i+1) {
			t.Fatalf("event %d sequence=%d, want %d (strict monotonic ordering violated)", i, ev.Sequence, i+1)
		}
		if ev.RunID != "run-1" || ev.RequestedModel != "combo/deepseek-v4.1-flash" {
			t.Fatalf("event %d defaults missing: %+v", i, ev)
		}
	}
}

func TestLogRedactionStripsSecretsAndSensitiveMeta(t *testing.T) {
	ev := SanitizeEvent(Event{
		Type:      EventRequestFailed,
		RunID:     "run-redact",
		ErrorCode: "http_401",
		Message:   "Authorization: Bearer sk-proj-1234567890abcdefghijklmnop failed with api_key=supersecret999 and ghp_1234567890abcdefghijklmno",
		Meta: map[string]any{
			"authorization":     "Bearer secret-header",
			"api_key":           "sk-live-abcdef1234567890123456",
			"prompt":            "TOP SECRET PROMPT CONTENT",
			"source_code":       "package secret",
			"tool_output":       "RAW FILE BYTES",
			"reasoning_content": "HIDDEN CHAIN OF THOUGHT",
			"planned":           42,
			"safe_note":         "token=eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U",
			"unknown":           []any{map[string]any{"message": "NESTED PRIVATE OUTPUT"}},
		},
	})
	raw, err := json.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, forbidden := range []string{
		"sk-proj-1234567890",
		"supersecret999",
		"ghp_1234567890",
		"secret-header",
		"sk-live-abcdef",
		"TOP SECRET PROMPT",
		"package secret",
		"RAW FILE BYTES",
		"HIDDEN CHAIN OF THOUGHT",
		"dozjgNryP4J3jVmNHl0w5N",
		"NESTED PRIVATE OUTPUT",
	} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("sanitized event leaked %q:\n%s", forbidden, text)
		}
	}
	if !strings.Contains(text, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] placeholder in %s", text)
	}
	if ev.Meta["planned"] != 42 {
		t.Fatalf("planned count dropped: %+v", ev.Meta)
	}
}

func TestStorePersistenceRotationSizeCapAndCorruptJSONL(t *testing.T) {
	dir := t.TempDir()
	st := NewStore(dir)
	st.MaxRuns = 3
	st.MaxEventsBytes = 512

	// Create a legacy runs/<id>.json file to prove backward compatibility.
	if err := os.MkdirAll(st.RunsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	legacyJSON := `{"run":"20260101T000000Z-aaa001","operation":"generate","executor":"deepseek","planned":1,"published":1}`
	if err := os.WriteFile(filepath.Join(st.RunsDir, "20260101T000000Z-aaa001.json"), []byte(legacyJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	// Create 3 new directory-based runs -> total 4, rotation should prune oldest (the legacy one).
	for _, id := range []string{"20260102T000000Z-bbb001", "20260103T000000Z-ccc001", "20260104T000000Z-ddd001"} {
		ew, err := st.InitRun(RunMeta{
			RunID:     id,
			Operation: "generate",
			Executor:  "deepseek",
			Started:   time.Now().UTC(),
		})
		if err != nil {
			t.Fatal(err)
		}
		// Emit enough events to trigger the 512-byte size cap.
		for i := 1; i <= 15; i++ {
			ew.Handle(Event{
				SchemaVersion: SchemaVersion,
				Sequence:      uint64(i),
				Timestamp:     time.Now().UTC(),
				Type:          EventRequestCompleted,
				RunID:         id,
				TaskID:        "modules/core",
				Message:       strings.Repeat("a", 60),
			})
		}
		receipt := ew.finish(0)
		if receipt.Events != "incomplete" || !receipt.Truncated {
			t.Fatalf("expected size-cap receipt for %s: %+v", id, receipt)
		}
		finished := time.Now().UTC()
		if err := st.WriteSummary(id, map[string]any{"run": id, "published": 1}, &RunMeta{
			RunID:     id,
			Operation: "generate",
			Executor:  "deepseek",
			Status:    "completed",
			Started:   finished,
			Finished:  &finished,
			Evidence:  &receipt,
			Published: 1,
		}); err != nil {
			t.Fatal(err)
		}
	}

	list, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 {
		t.Fatalf("after rotation len(list)=%d, want 3", len(list))
	}
	if list[0].ID != "20260104T000000Z-ddd001" {
		t.Fatalf("newest run = %s, want 20260104T000000Z-ddd001", list[0].ID)
	}

	// Append a corrupt line to events.jsonl and verify diagnostics.
	ep := list[0].EventsPath
	f, err := os.OpenFile(ep, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("{corrupt truncated json\n")
	_ = f.Close()

	log, err := st.OpenEvents(list[0])
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	diag, err := log.Read(true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diag.ValidLines == 0 || diag.CorruptLines != 1 || !diag.Truncated {
		t.Fatalf("unexpected diagnostics: %+v", diag)
	}
}

func TestPricingDistinguishesReferenceCacheWriteAndSubscription(t *testing.T) {
	// Custom price with non-zero CacheWritePerM to verify Cache Write cost is explicit.
	overrides := map[string]PriceEntry{
		"custom-model": {
			UncachedInputPerM: 1.00,
			CachedInputPerM:   0.10,
			CacheWritePerM:    1.25,
			OutputPerM:        4.00,
			Currency:          "USD",
			PriceSource:       "reference:test-table",
			EffectiveDate:     "2026-12-02",
			Route:             "fixture",
			Provider:          "fixture",
			CacheWriteMode:    WriteSurcharge,
		},
	}
	cost := EstimateCost(CostInput{
		Model:         "custom-model",
		PromptTokens:  1_000_000,
		CachedTokens:  800_000,
		CacheWrite:    200_000,
		OutputTokens:  100_000,
		TokenMetering: "exact",
		CacheMeasured: true,
		Route:         "fixture", CacheWriteReported: true,
	}, overrides)
	if cost.Basis != CostReference {
		t.Fatalf("basis=%q, want reference", cost.Basis)
	}
	if cost.CacheWriteCost <= 0 {
		t.Fatalf("expected explicit positive CacheWriteCost, got %+v", cost)
	}
	// Baseline = 1.00 + 0.40 = 1.40; Actual = 0.20 + 0.08 + 0.25 + 0.40 = 0.93; NetSavings = 0.47 (includes write cost!).
	if cost.TotalCost != 0.93 || cost.NetCacheSavings != 0.47 {
		t.Fatalf("cost mismatch: %+v (want total=0.93 net_savings=0.47)", cost)
	}

	sub := EstimateCost(CostInput{
		Model:        "gpt-6-luna",
		PromptTokens: 500_000,
		Subscription: true,
	}, nil)
	if sub.Basis != CostSubscription || sub.TotalCost != 0 {
		t.Fatalf("subscription cost = %+v, want subscription basis", sub)
	}

	unm := EstimateCost(CostInput{
		Model:         "unknown-model",
		PromptTokens:  500_000,
		TokenMetering: "exact",
	}, nil)
	if unm.Basis != CostUnmeasured {
		t.Fatalf("unknown model cost = %+v, want unmeasured", unm)
	}
}

func TestMonitorOutputModesZeroANSIInPlainAndJSONL(t *testing.T) {
	for _, mode := range []string{OutputPlain, OutputJSONL, OutputJSON} {
		var buf bytes.Buffer
		mon := NewMonitor(MonitorOptions{
			Mode:           mode,
			Writer:         &buf,
			MaxConcurrency: 2,
		})
		mon.Handle(Event{
			SchemaVersion: SchemaVersion,
			Sequence:      1,
			Timestamp:     time.Now().UTC(),
			Type:          EventRunStarted,
			RunID:         "run-m",
			Executor:      "deepseek",
			Meta:          map[string]any{"planned": 2, "concurrency": 2},
		})
		mon.Handle(Event{
			SchemaVersion: SchemaVersion,
			Sequence:      2,
			Timestamp:     time.Now().UTC(),
			Type:          EventTaskCompleted,
			RunID:         "run-m",
			TaskID:        "modules/a",
			Status:        "published",
		})
		mon.Close()
		out := buf.String()
		if strings.Contains(out, "\x1b[") {
			t.Fatalf("mode %s leaked ANSI escape sequences: %q", mode, out)
		}
		if mode == OutputJSON && out != "" {
			t.Fatalf("mode json emitted output during run: %q", out)
		}
		if mode == OutputJSONL {
			lines := strings.Split(strings.TrimSpace(out), "\n")
			if len(lines) != 2 {
				t.Fatalf("jsonl lines=%d, want 2: %q", len(lines), out)
			}
			var ev Event
			if err := json.Unmarshal([]byte(lines[0]), &ev); err != nil || ev.Type != EventRunStarted {
				t.Fatalf("invalid jsonl line 0: %v (%s)", err, lines[0])
			}
		}
	}
}
