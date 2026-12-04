package observe

import "testing"

func TestPricingReplacementAndSurchargeByExactRoute(t *testing.T) {
	const model = "replacement-write-fixture"
	p := PriceEntry{Route: "fixture-A", Provider: "fixture", Currency: "USD", PriceSource: "fixture", EffectiveDate: "2026-12-02", UncachedInputPerM: 1, CachedInputPerM: .1, CacheWritePerM: 1.25, OutputPerM: 1}
	in := CostInput{Route: p.Route, Model: model, PromptTokens: 5000, CachedTokens: 2000, CacheWrite: 3000, CacheMeasured: true, CacheWriteReported: true, TokenMetering: "exact"}
	for _, tc := range []struct {
		mode  string
		total float64
	}{{WriteReplacement, .00395}, {WriteSurcharge, .00695}} {
		p.CacheWriteMode = tc.mode
		if got := EstimateCost(in, map[string]PriceEntry{model: p}); got.Basis != CostReference || got.TotalCost != tc.total {
			t.Errorf("%s: %+v; want %.5f", tc.mode, got, tc.total)
		}
	}
	for _, bad := range []CostInput{
		{Route: "fixture-B", Model: model, TokenMetering: "exact"},
		{Route: p.Route, Model: "alias/" + model, TokenMetering: "exact"},
		{Route: p.Route, Model: model, TokenMetering: "exact", CacheWrite: 3000},
		{Route: p.Route, Model: model, TokenMetering: "exact", CacheWriteReported: true, OutputTokens: 1, ReasoningTokens: 2},
	} {
		if got := EstimateCost(bad, map[string]PriceEntry{model: p}); got.Basis != CostUnmeasured {
			t.Errorf("priced invalid sample %+v: %+v", bad, got)
		}
	}
}
