package providers

import (
	"testing"
	"time"
)

// TestMlaiProvider pins the built-in ML AI Code entry: an OAuth-family
// provider whose login mints a 12-hour run token against
// https://code.ml.ai/api/model/v1, serving the single documented model
// mlai-code with a 1,048,576-token context.
func TestMlaiProvider(t *testing.T) {
	meta, ok := GetProviderMeta("mlai")
	if !ok {
		t.Fatal("mlai missing from the provider registry")
	}
	if meta.Category != CategoryNextOnly {
		t.Errorf("category = %q, want %q (9router-next Providers)", meta.Category, CategoryNextOnly)
	}
	if len(meta.AuthModes) != 1 || meta.AuthModes[0] != "oauth" {
		t.Errorf("authModes = %v, want [oauth] so the nextOnly card counts OAuth connections", meta.AuthModes)
	}
	if meta.Name != "ML AI" || meta.Alias != "mlai" {
		t.Errorf("name/alias = %q/%q, want ML AI/mlai", meta.Name, meta.Alias)
	}
	if got := GetProviderAlias("mlai"); got != "mlai" {
		t.Errorf("GetProviderAlias(mlai) = %q, want mlai", got)
	}
	if got := ResolveAlias("mlai"); got != "mlai" {
		t.Errorf("ResolveAlias(mlai) = %q, want mlai", got)
	}
	models := GetProviderModels("mlai")
	if len(models) != 1 || models[0] != "mlai-code" {
		t.Errorf("GetProviderModels(mlai) = %v, want [mlai-code]", models)
	}

	cfg, ok := KnownProviders["mlai"]
	if !ok {
		t.Fatal("mlai missing from KnownProviders transport table")
	}
	if cfg.BaseURL != "https://code.ml.ai/api/model/v1/chat/completions" {
		t.Errorf("BaseURL = %q, want https://code.ml.ai/api/model/v1/chat/completions", cfg.BaseURL)
	}
	if cfg.AuthHeader != "Authorization" || cfg.AuthScheme != "bearer" {
		t.Errorf("auth = %q/%q, want Authorization/bearer", cfg.AuthHeader, cfg.AuthScheme)
	}
	if got := ModelsListURL("mlai"); got != "https://code.ml.ai/api/model/v1/models" {
		t.Errorf("ModelsListURL(mlai) = %q", got)
	}
	if got := RefreshLead("mlai"); got != 90*time.Minute {
		t.Errorf("RefreshLead(mlai) = %v, want 90m", got)
	}
}

func TestMlaiCapabilities(t *testing.T) {
	InvalidateCapabilitiesCache()
	caps := GetCapabilitiesForModel("mlai", "mlai-code")
	if !caps.Vision {
		t.Error("Vision = false, want true (vendor-verified vision)")
	}
	if !caps.Reasoning {
		t.Error("Reasoning = false, want true (vendor-verified thinking/reasoning)")
	}
	if caps.ThinkingFormat != "openai" {
		t.Errorf("ThinkingFormat = %q, want openai", caps.ThinkingFormat)
	}
	if !caps.ThinkingEffortSupported {
		t.Error("ThinkingEffortSupported = false, want true (reasoning_effort probed live)")
	}
	levels := GetThinkingLevels("mlai", "mlai-code")
	want := []string{"none", "low", "medium", "high"}
	if len(levels) != len(want) {
		t.Fatalf("GetThinkingLevels = %v, want %v", levels, want)
	}
	for i := range want {
		if levels[i] != want[i] {
			t.Fatalf("GetThinkingLevels = %v, want %v", levels, want)
		}
	}
	detail := GetCapabilitiesDetailForModel("mlai", "mlai-code")
	if detail.ContextWindow != 1_048_576 {
		t.Errorf("ContextWindow = %d, want 1048576 (the vendor's 1,048,576 context)", detail.ContextWindow)
	}
	if !detail.Vision || !detail.Reasoning {
		t.Errorf("detail Vision/Reasoning = %v/%v, want both true", detail.Vision, detail.Reasoning)
	}
}
