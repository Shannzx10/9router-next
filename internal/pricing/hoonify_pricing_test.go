package pricing

import "testing"

// Hoonify (app.hoonify.ai) publishes per-1M-token input/output/cache-read
// rates for its four models; operator-verified 2026-12-15. The rates live in
// the provider-scoped table so the same model families on other providers
// keep their own pricing (AGENTS §3 provider isolation): commandcode's
// zai-org/GLM-5.3 cache rate is 0.26, Hoonify's is 0.18, and a provider with
// no row still resolves through the canonical/pattern tables exactly as
// before. Reasoning and cache-creation rates are unpublished by Hoonify, so
// they stay zero and CalculateCost falls back to output/input.
func TestGetPricingForModel_Hoonify(t *testing.T) {
	// 1M prompt tokens of which 200k are cache reads, plus 100k completion:
	// cost = 0.8*input + 0.2*cache + 0.1*output.
	tokens := TokenCounts{PromptTokens: 1_000_000, CachedTokens: 200_000, CompletionTokens: 100_000}

	tests := []struct {
		model    string
		want     ModelPricing
		wantCost float64
	}{
		{"zai-org/GLM-5.3", ModelPricing{InputPer1M: 1.40, OutputPer1M: 4.40, CachedPer1M: 0.18}, 1.596},
		{"Qwen/Qwen3.6-27B", ModelPricing{InputPer1M: 0.32, OutputPer1M: 3.20, CachedPer1M: 0.15}, 0.606},
		{"google/gemma-4-31B-it", ModelPricing{InputPer1M: 0.12, OutputPer1M: 0.38, CachedPer1M: 0.09}, 0.152},
		{"thinkingmachines/Inkling-Small", ModelPricing{InputPer1M: 0.50, OutputPer1M: 1.20, CachedPer1M: 0.10}, 0.54},
	}

	for _, tt := range tests {
		t.Run(tt.model, func(t *testing.T) {
			got, found := GetPricingForModel("hoonify", tt.model)
			if !found {
				t.Fatalf("GetPricingForModel(hoonify, %s) not found, want %+v", tt.model, tt.want)
			}
			if got != tt.want {
				t.Errorf("pricing = %+v, want %+v", got, tt.want)
			}
			if cost := EstimateCost("hoonify", tt.model, tokens); cost-tt.wantCost > 1e-9 || tt.wantCost-cost > 1e-9 {
				t.Errorf("EstimateCost = %v, want %v", cost, tt.wantCost)
			}
		})
	}
}

// The Hoonify rows must not leak into other providers serving the same model
// families: each keeps whatever it resolved to before the rows existed.
func TestGetPricingForModel_HoonifyIsolation(t *testing.T) {
	tests := []struct {
		provider string
		model    string
		want     ModelPricing
		found    bool
	}{
		// commandcode's own provider row for the same GLM id (cache 0.26).
		{"commandcode", "zai-org/GLM-5.3", ModelPricing{InputPer1M: 1.4, OutputPer1M: 4.4, CachedPer1M: 0.26}, true},
		// No provider row: the global glm-5* pattern, unchanged.
		{"zai", "zai-org/GLM-5.3", ModelPricing{InputPer1M: 1, OutputPer1M: 4, CachedPer1M: 0.5, ReasoningPer1M: 6, CacheCreationPer1M: 1}, true},
		// No provider row: the global qwen* pattern, unchanged.
		{"qwen", "Qwen/Qwen3.6-27B", ModelPricing{InputPer1M: 0.5, OutputPer1M: 2, CachedPer1M: 0.25, ReasoningPer1M: 3, CacheCreationPer1M: 0.5}, true},
		// Gemma/Inkling stay unpriced outside Hoonify rather than inheriting
		// Hoonify's rates.
		{"google", "google/gemma-4-31B-it", ModelPricing{}, false},
		{"thinkingmachines", "thinkingmachines/Inkling-Small", ModelPricing{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.provider+"/"+tt.model, func(t *testing.T) {
			got, found := GetPricingForModel(tt.provider, tt.model)
			if found != tt.found {
				t.Fatalf("found = %v, want %v (got %+v)", found, tt.found, got)
			}
			if tt.found && got != tt.want {
				t.Errorf("pricing = %+v, want %+v", got, tt.want)
			}
		})
	}
}
