package providers

import "testing"

// TestHoonifyProvider pins the built-in Hoonify entry: an API-key provider
// whose catalogue is scoped to the key (PerKeyModels), so it carries no
// static model list — what it serves is discovered per connection from
// https://api.hoonify.ai/v1/models. Every table a plain OpenAI-compatible
// aggregator needs must carry it, or the provider renders in the dashboard
// but never routes.
func TestHoonifyProvider(t *testing.T) {
	meta, ok := GetProviderMeta("hoonify")
	if !ok {
		t.Fatal("hoonify missing from the provider registry")
	}
	// The fork's own shelf: Hoonify ships in 9router-next, not upstream.
	if meta.Category != CategoryNextOnly {
		t.Errorf("category = %q, want %q (9router-next Providers)", meta.Category, CategoryNextOnly)
	}
	if meta.AuthType != "apikey" {
		t.Errorf("authType = %q, want apikey", meta.AuthType)
	}
	if !meta.PerKeyModels {
		t.Error("PerKeyModels = false; each Hoonify key unlocks a different model, so publication and routing must be per key")
	}
	if !IsPerKeyModelsProvider("hoonify") {
		t.Error("IsPerKeyModelsProvider(hoonify) = false")
	}
	if IsPerKeyModelsProvider("tokenharbor") {
		t.Error("IsPerKeyModelsProvider(tokenharbor) = true; an ordinary aggregator's keys are interchangeable")
	}
	if meta.ModelsFetcher == nil || meta.ModelsFetcher.URL != "https://api.hoonify.ai/v1/models" {
		t.Errorf("modelsFetcher = %+v, want the Hoonify /v1/models feed", meta.ModelsFetcher)
	}

	cfg, ok := KnownProviders["hoonify"]
	if !ok {
		t.Fatal("hoonify missing from KnownProviders transport table")
	}
	if cfg.BaseURL != "https://api.hoonify.ai/v1/chat/completions" {
		t.Errorf("BaseURL = %q, want https://api.hoonify.ai/v1/chat/completions", cfg.BaseURL)
	}
	if cfg.AuthHeader != "Authorization" || cfg.AuthScheme != "bearer" {
		t.Errorf("auth = %q/%q, want Authorization/bearer", cfg.AuthHeader, cfg.AuthScheme)
	}
	if got := ModelsListURL("hoonify"); got != "https://api.hoonify.ai/v1/models" {
		t.Errorf("ModelsListURL(hoonify) = %q, want the per-key catalogue feed", got)
	}
	// The published prefix is the id itself: hoonify/<model> must round-trip.
	if got := GetProviderAlias("hoonify"); got != "hoonify" {
		t.Errorf("GetProviderAlias(hoonify) = %q, want hoonify", got)
	}
	if got := ResolveAlias("hoonify"); got != "hoonify" {
		t.Errorf("ResolveAlias(hoonify) = %q, want hoonify", got)
	}
	// No static catalogue: a baked-in list would publish models the
	// operator holds no key for. Discovery is the catalogue (bai precedent).
	if models := GetProviderModels("hoonify"); len(models) != 0 {
		t.Errorf("static catalog = %v, want none (per-key discovery only)", models)
	}
}

// TestHoonifyCapabilities pins the resolved capabilities of the two known
// per-key models (AGENTS.md §3.E: verify the effective value, not the table
// row). Operator-verified live 2026-12-15: GLM-5.3 reasoning + tools, no
// vision; Qwen3.6-27B vision + tools + reasoning; vendor context 1M for both.
func TestHoonifyCapabilities(t *testing.T) {
	tests := []struct {
		model       string
		wantVision  bool
		wantContext int
		wantOutput  int
	}{
		{"zai-org/GLM-5.3", false, 1000000, 128000},
		{"Qwen/Qwen3.6-27B", true, 1000000, 65536},
	}
	for _, tt := range tests {
		t.Run(tt.model, func(t *testing.T) {
			caps := GetCapabilitiesForModel("hoonify", tt.model)
			if caps.Vision != tt.wantVision {
				t.Errorf("Vision = %v, want %v", caps.Vision, tt.wantVision)
			}
			if !caps.Reasoning || !caps.Tools {
				t.Errorf("Reasoning/Tools = %v/%v, want both true", caps.Reasoning, caps.Tools)
			}
			if caps.ThinkingFormat != "openai" {
				t.Errorf("ThinkingFormat = %q, want openai (plain OpenAI-compatible lane)", caps.ThinkingFormat)
			}
			detail := GetCapabilitiesDetailForModel("hoonify", tt.model)
			if detail.ContextWindow != tt.wantContext {
				t.Errorf("ContextWindow = %d, want %d (not the 128k floor)", detail.ContextWindow, tt.wantContext)
			}
			if detail.MaxOutput != tt.wantOutput {
				t.Errorf("MaxOutput = %d, want %d", detail.MaxOutput, tt.wantOutput)
			}
			if detail.Vision != tt.wantVision {
				t.Errorf("detail Vision = %v, want %v", detail.Vision, tt.wantVision)
			}
		})
	}
}
