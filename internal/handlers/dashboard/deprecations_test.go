package dashboard

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"9router/proxy/internal/providers"
)

// The deprecations endpoint is what the dashboard badges from, so a cooldown
// whose window has lapsed must not come back from it: left in the response
// it rendered a permanent "Cooling down" badge (and inflated the
// "N deprecated" count) on a model that was serving fine. An active
// cooldown and a permanent record still come back.
func TestHandleGetModelDeprecationsOmitsLapsedCooldown(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	h := NewDashboardHandler(repo)

	seed := []providers.ModelDeprecation{
		{
			Provider: "hoonify", Model: "zai-org/GLM-5.3",
			Status:        providers.DeprecationCooldown,
			CooldownUntil: time.Now().UTC().Add(-time.Hour).Format(time.RFC3339),
		},
		{
			Provider: "hoonify", Model: "cooling-model",
			Status:        providers.DeprecationCooldown,
			CooldownUntil: time.Now().UTC().Add(time.Hour).Format(time.RFC3339),
		},
		{
			Provider: "hoonify", Model: "gone-model",
			Status: providers.DeprecationGone,
		},
	}
	for _, dep := range seed {
		if err := repo.RecordModelDeprecation(dep); err != nil {
			t.Fatalf("seed %s: %v", dep.Model, err)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/api/models/deprecations?provider=hoonify", nil)
	rec := httptest.NewRecorder()
	h.HandleGetModelDeprecations(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Deprecations map[string]providers.ModelDeprecation `json:"deprecations"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if _, ok := body.Deprecations["hoonify/zai-org/glm-5.3"]; ok {
		t.Error("lapsed cooldown must not be returned by the deprecations endpoint")
	}
	if got := body.Deprecations["hoonify/cooling-model"]; got.Status != providers.DeprecationCooldown {
		t.Errorf("active cooldown = %+v, want it still returned", got)
	}
	if got := body.Deprecations["hoonify/gone-model"]; got.Status != providers.DeprecationGone {
		t.Errorf("gone record = %+v, want it still returned", got)
	}
	if len(body.Deprecations) != 2 {
		t.Errorf("returned %d records, want 2 (active cooldown + gone)", len(body.Deprecations))
	}
}
