package chat

import (
	"context"
	"testing"

	"9router/proxy/internal/db"
	"9router/proxy/internal/models"
)

// TestVariantBackedByPerKeyModelPublished: an enabled prompt-injection
// variant backed by a per-key provider model (hoonify) must appear in
// /v1/models alongside the backing model, carrying its capabilities, and
// must resolve for routing.
func TestVariantBackedByPerKeyModelPublished(t *testing.T) {
	h, database, _ := hoonifyTestHandler(t)
	repo := db.NewRepo(database)
	variants := `{"glm-5.3-uncensored":{"mode":"single","content":"be direct","turns":[],"position":"append","enabled":true,"updatedAt":"2026-12-15T10:26:00.000Z","templateName":null,"name":null,"model":"hoonify/zai-org/GLM-5.3","comboId":null}}`
	if err := repo.SetKV("promptInjections", "variants", variants); err != nil {
		t.Fatalf("seed variant: %v", err)
	}

	resp := fetchModels(t, h, "")
	ids := resp.idSet()
	if !ids["glm-5.3-uncensored"] {
		t.Errorf("variant not published in /v1/models; ids=%v", resp.ids())
	}
	if !ids["hoonify/zai-org/GLM-5.3"] {
		t.Errorf("backing model missing; ids=%v", resp.ids())
	}

	info, err := h.resolveModel(context.Background(), "glm-5.3-uncensored")
	if err != nil || info == nil {
		t.Fatalf("resolveModel(variant) = %v, %v", info, err)
	}
	if info.Provider != "hoonify" || info.Model != "zai-org/GLM-5.3" {
		t.Errorf("variant resolved to %s/%s, want hoonify/zai-org/GLM-5.3", info.Provider, info.Model)
	}
	if info.VariantName != "glm-5.3-uncensored" {
		t.Errorf("VariantName = %q", info.VariantName)
	}

	// A key allowlisted to the backing provider ("hoonify/*") may dispatch
	// the variant (dispatch resolves it to the backing before matching), so
	// listing must keep it too — callable-but-invisible is the bug.
	seedPolicyKey(t, repo, "key-hoonify-only", []string{"hoonify/*"})
	if false {
		t.Fatalf("seed allowlist: %v", err)
	}
	key := &models.APIKey{ID: "key-hoonify-only"}
	if err := h.checkModelAccess(key, "glm-5.3-uncensored"); err != nil {
		t.Errorf("dispatch access for variant under hoonify/* allowlist: %v", err)
	}
	visible, err := h.filterModelsByAccess(key, h.buildModelsListResult(context.Background(), modeListAll).Models)
	if err != nil {
		t.Fatalf("filterModelsByAccess: %v", err)
	}
	found := false
	for _, m := range visible {
		if m.ID == "glm-5.3-uncensored" {
			found = true
		}
	}
	if !found {
		t.Errorf("variant filtered out of /v1/models for hoonify/* key; visible=%v", visible)
	}
}
