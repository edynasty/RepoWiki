package observe

import "math"

// CostBasis identifies how a cost number was derived. Reference prices are
// never presented as confirmed provider billing.
const (
	CostConfirmedBilling     = "confirmed_billing"
	CostReference            = "reference"
	CostConservativeEstimate = "conservative_estimate"
	CostSubscription         = "subscription"
	CostUnmeasured           = "unmeasured"
)

const (
	WriteReplacement = "replacement"
	WriteSurcharge   = "surcharge"
)

// PriceEntry describes a reference rate for an exact route and observed model.
type PriceEntry struct {
	UncachedInputPerM float64 `yaml:"uncached_input_per_m" json:"uncached_input_per_m"`
	CachedInputPerM   float64 `yaml:"cached_input_per_m" json:"cached_input_per_m"`
	CacheWritePerM    float64 `yaml:"cache_write_per_m,omitempty" json:"cache_write_per_m,omitempty"`
	OutputPerM        float64 `yaml:"output_per_m" json:"output_per_m"`
	ReasoningPerM     float64 `yaml:"reasoning_per_m,omitempty" json:"reasoning_per_m,omitempty"`
	Currency          string  `yaml:"currency,omitempty" json:"currency,omitempty"`
	PriceSource       string  `yaml:"price_source,omitempty" json:"price_source,omitempty"`
	EffectiveDate     string  `yaml:"effective_date,omitempty" json:"effective_date,omitempty"`
	Route             string  `yaml:"route,omitempty" json:"-"`
	Provider          string  `yaml:"provider,omitempty" json:"provider,omitempty"`
	CacheWriteMode    string  `yaml:"cache_write_mode,omitempty" json:"cache_write_mode,omitempty"`
}

// CostSummary breaks down cost cleanly by component, keeping Cache Write
// separate and explicitly labelling whether the total is a reference price,
// conservative estimate, subscription quota, or unmeasured.
type CostSummary struct {
	Basis               string  `json:"basis"`
	Currency            string  `json:"currency,omitempty"`
	UncachedInputCost   float64 `json:"uncached_input_cost,omitempty"`
	CachedInputCost     float64 `json:"cached_input_cost,omitempty"`
	CacheWriteCost      float64 `json:"cache_write_cost,omitempty"`
	OutputCost          float64 `json:"output_cost,omitempty"`
	ReasoningCost       float64 `json:"reasoning_cost,omitempty"`
	TotalCost           float64 `json:"total_cost,omitempty"`
	BaselineNoCacheCost float64 `json:"baseline_no_cache_cost,omitempty"`
	NetCacheSavings     float64 `json:"net_cache_savings,omitempty"`
	PriceSource         string  `json:"price_source,omitempty"`
	EffectiveDate       string  `json:"effective_date,omitempty"`
	Note                string  `json:"note,omitempty"`
}

// CostInput carries token quantities and metering context for cost estimation.
type CostInput struct {
	Executor           string
	Model              string
	PromptTokens       int
	CachedTokens       int
	CacheWrite         int
	OutputTokens       int
	ReasoningTokens    int
	TokenMetering      string // exact, estimated, observed, unmeasured
	CacheMeasured      bool
	Route              string
	CacheWriteReported bool
	Subscription       bool // true for subscription-backed CLIs such as Codex CLI
}

// LookupPrice never infers a route or serving model from a requested alias.
func LookupPrice(route, model string, overrides map[string]PriceEntry) (PriceEntry, bool) {
	p, ok := overrides[model]
	return p, ok && route != "" && model != "" && p.Route == route && p.Provider != "" && p.Currency != "" && p.PriceSource != "" && p.EffectiveDate != ""
}

// EstimateCost computes a structured CostSummary. It strictly separates
// confirmed billing, reference pricing, conservative estimates, subscription
// quotas, and unmeasured runs, and keeps Cache Write costs explicit.
func EstimateCost(in CostInput, overrides map[string]PriceEntry) CostSummary {
	if in.Subscription {
		return CostSummary{
			Basis: CostSubscription,
			Note:  "covered by external agent CLI subscription quota (not API billing)",
		}
	}
	if in.TokenMetering == "unmeasured" || in.TokenMetering == "" {
		return CostSummary{
			Basis: CostUnmeasured,
			Note:  "token usage is unmeasured; cost cannot be estimated",
		}
	}
	price, ok := LookupPrice(in.Route, in.Model, overrides)
	if !ok {
		return CostSummary{
			Basis: CostUnmeasured,
			Note:  "no reference rate for the configured route and observed model",
		}
	}
	cur := price.Currency
	if in.PromptTokens < 0 || in.OutputTokens < 0 || in.CachedTokens < 0 || in.CachedTokens > in.PromptTokens || in.CacheWrite < 0 || in.ReasoningTokens < 0 || in.ReasoningTokens > in.OutputTokens {
		return CostSummary{Basis: CostUnmeasured, Note: "inconsistent token partitions"}
	}
	cached := in.CachedTokens
	if !in.CacheMeasured {
		cached = 0
	}
	uncached := in.PromptTokens - cached
	cacheWrite := in.CacheWrite
	if !in.CacheWriteReported && (price.CacheWriteMode != "" || cacheWrite > 0) || cacheWrite > 0 && price.CacheWriteMode == "" {
		return CostSummary{Basis: CostUnmeasured, Note: "cache write usage or pricing rule unavailable"}
	}
	switch price.CacheWriteMode {
	case WriteReplacement:
		if cacheWrite > uncached {
			return CostSummary{Basis: CostUnmeasured, Note: "cache writes exceed eligible input"}
		}
		uncached -= cacheWrite
	case WriteSurcharge, "":
	default:
		return CostSummary{Basis: CostUnmeasured, Note: "unknown cache write pricing rule"}
	}
	outNonReasoning := in.OutputTokens
	reasoning := in.ReasoningTokens
	reasoningRate := price.ReasoningPerM
	if reasoningRate == 0 {
		reasoning = 0
	} else {
		outNonReasoning -= reasoning
	}

	const perM = 1_000_000.0
	uncachedCost := float64(uncached) * price.UncachedInputPerM / perM
	cachedCost := float64(cached) * price.CachedInputPerM / perM
	writeCost := float64(cacheWrite) * price.CacheWritePerM / perM
	outCost := float64(outNonReasoning) * price.OutputPerM / perM
	rsnCost := float64(reasoning) * reasoningRate / perM
	total := uncachedCost + cachedCost + writeCost + outCost + rsnCost

	baseline := float64(in.PromptTokens)*price.UncachedInputPerM/perM + outCost + rsnCost
	netSavings := baseline - total

	basis := CostReference
	note := "reference price estimate, not confirmed provider billing"
	if in.TokenMetering == "estimated" {
		basis = CostConservativeEstimate
		note = "local reservation-based estimate at reference rates, not confirmed billing"
	} else if !in.CacheMeasured && in.PromptTokens > 0 {
		note = "reference estimate assuming uncached input where cache reads were not reported"
	}

	return CostSummary{
		Basis:               basis,
		Currency:            cur,
		UncachedInputCost:   round6(uncachedCost),
		CachedInputCost:     round6(cachedCost),
		CacheWriteCost:      round6(writeCost),
		OutputCost:          round6(outCost),
		ReasoningCost:       round6(rsnCost),
		TotalCost:           round6(total),
		BaselineNoCacheCost: round6(baseline),
		NetCacheSavings:     round6(netSavings),
		PriceSource:         price.PriceSource,
		EffectiveDate:       price.EffectiveDate,
		Note:                note,
	}
}

func round6(v float64) float64 {
	return math.Round(v*1_000_000) / 1_000_000
}
