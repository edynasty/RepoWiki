package generate

import (
	"github.com/edynasty/RepoWiki/internal/llm"
	"github.com/edynasty/RepoWiki/internal/observe"
)

// EstimateRunCost prices settled records without treating the last observed
// model as the model for every attempt. Missing rates make the total unknown.
func EstimateRunCost(stats llm.Stats, records []llm.RequestRecord, route string, subscription bool, rates map[string]observe.PriceEntry) observe.CostSummary {
	unknown := func(note string) observe.CostSummary {
		return observe.CostSummary{Basis: observe.CostUnmeasured, Note: note}
	}
	if subscription {
		return observe.EstimateCost(observe.CostInput{Subscription: true}, nil)
	}
	if len(records) != stats.Requests || stats.Unmetered || stats.BudgetUncertain {
		return unknown("request or token coverage is incomplete")
	}

	// Aggregate before pricing to avoid per-attempt rounding drift. Scalar
	// discounts are from measured partitions only; uncovered reads get no discount.
	inputs := make(map[string]observe.CostInput)
	for _, r := range records {
		if r.Failed && !r.Estimated && !r.AgentInvocation {
			continue // explicit API rejection, not an uncertain send
		}
		if r.ObservedModel == "" || r.AgentInvocation && (r.Failed || r.NativeUsagePartial) {
			return unknown("serving model or native usage unavailable for a settled attempt")
		}
		in, ok := inputs[r.ObservedModel]
		if !ok {
			in = observe.CostInput{Route: route, Model: r.ObservedModel, TokenMetering: stats.TokenMetering, CacheMeasured: true, CacheWriteReported: true}
		}
		price, known := observe.LookupPrice(route, r.ObservedModel, rates)
		if !known || r.CacheWriteTokens < 0 || r.ReasoningTokens < 0 || r.ReasoningTokens > r.CompletionTokens ||
			(price.CacheWriteMode == observe.WriteReplacement && r.CacheWriteTokens > r.PromptTokens-r.CachedTokens) {
			return unknown("missing route rate or inconsistent request partitions")
		}
		if r.Estimated || !r.CacheMeasured && r.PromptTokens > 0 {
			in.TokenMetering = llm.MeteringEstimated
		}
		in.PromptTokens += r.PromptTokens
		in.CachedTokens += r.CachedTokens
		in.CacheWrite += r.CacheWriteTokens
		in.OutputTokens += r.CompletionTokens
		in.ReasoningTokens += r.ReasoningTokens
		in.CacheWriteReported = in.CacheWriteReported && r.CacheWriteReported
		inputs[r.ObservedModel] = in
	}
	if len(inputs) == 0 {
		return unknown("no metered attempts")
	}
	if len(inputs) == 1 {
		for _, in := range inputs {
			return observe.EstimateCost(in, rates)
		}
	}
	total := observe.CostSummary{Basis: observe.CostReference, Note: "sum of route-bound per-model estimates, not confirmed billing"}
	for _, in := range inputs {
		c := observe.EstimateCost(in, rates)
		if c.Basis == observe.CostUnmeasured || (total.Currency != "" && total.Currency != c.Currency) {
			return unknown("missing route rate or inconsistent currencies")
		}
		if c.Basis == observe.CostConservativeEstimate {
			total.Basis = c.Basis
		}
		total.Currency = c.Currency
		total.UncachedInputCost += c.UncachedInputCost
		total.CachedInputCost += c.CachedInputCost
		total.CacheWriteCost += c.CacheWriteCost
		total.OutputCost += c.OutputCost
		total.ReasoningCost += c.ReasoningCost
		total.TotalCost += c.TotalCost
		total.BaselineNoCacheCost += c.BaselineNoCacheCost
		total.NetCacheSavings += c.NetCacheSavings
	}
	return total
}
