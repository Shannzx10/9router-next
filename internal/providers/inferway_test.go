package providers

import "testing"

// Inferway is this fork's own provider (nextOnly). Context and output come
// from the vendor's published numbers; a future table edit that loses them
// would silently drop the model to the substring floor, so they are pinned
// through the same resolver the data plane uses (§3.E).
func TestInferwayModelLimits(t *testing.T) {
	const model = "qwen/qwen4-35b-a3b-uncensored"
	caps := GetCapabilitiesForModel("inferway", model)
	if caps.ContextWindow != 1_048_576 {
		t.Errorf("ContextWindow = %d, want 1048576", caps.ContextWindow)
	}
	if caps.MaxOutput != 262_144 {
		t.Errorf("MaxOutput = %d, want 262144", caps.MaxOutput)
	}
	// Vision, tools and reasoning verified live 2026-12-27.
	if !caps.Vision || !caps.Tools || !caps.Reasoning {
		t.Errorf("Vision/Tools/Reasoning = %v/%v/%v, want all true: %+v", caps.Vision, caps.Tools, caps.Reasoning, caps)
	}
	if caps.ThinkingFormat != "qwen" {
		t.Errorf("ThinkingFormat = %q, want qwen", caps.ThinkingFormat)
	}

	meta, ok := GetProviderMeta("inferway")
	if !ok {
		t.Fatal("inferway missing from the provider registry")
	}
	if meta.Category != CategoryNextOnly {
		t.Errorf("category = %q, want %q (9router-next Providers)", meta.Category, CategoryNextOnly)
	}
	if !meta.PerKeyModels {
		t.Error("PerKeyModels = false, want true (quota is per account)")
	}
	models := GetProviderModels("inferway")
	if len(models) != 1 || models[0] != model {
		t.Errorf("GetProviderModels(inferway) = %v, want [%s]", models, model)
	}
}
