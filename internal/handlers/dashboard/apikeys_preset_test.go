package dashboard

import (
	"bytes"
	json "encoding/json/v2"
	"net/http"
	"testing"
)

// TestIssueBuyerKeyPresetInOneRequest is the resale path: duplicate the
// Buyer Chat template (or create the policy), mint the key under it — the
// $10 monthly hard cap, 60 rpm and 30-day expiry ride the policy — then
// stamp the resale metadata on the key itself. Metadata is bookkeeping
// only; nothing enforces from it.
func TestIssueBuyerKeyPresetInOneRequest(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := repo.UpdateSettingsRaw(map[string]any{"requireLogin": false}); err != nil {
		t.Fatalf("disable requireLogin: %v", err)
	}
	router := setupTestRouter(repo)

	// Policy first: a buyer policy with the allowlist patterns.
	polBody, _ := json.Marshal(map[string]any{
		"name": "Buyer acme", "rateLimitRpm": 60, "limitMicros": 10_000_000,
		"budgetPeriod": "monthly", "hardCutoff": true, "expiryDays": 30,
		"modelAccess": []string{"*/deepseek-chat", "*/claude-sonnet*"},
	})
	rec := doJSON(t, router, http.MethodPost, "/api/policies", bytes.NewReader(polBody))
	if rec.Code != http.StatusOK && rec.Code != http.StatusCreated {
		t.Fatalf("POST policy = %d: %s", rec.Code, rec.Body.String())
	}
	var pol struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &pol); err != nil || pol.ID == "" {
		t.Fatalf("policy response %s err %v", rec.Body.String(), err)
	}

	keyBody, _ := json.Marshal(map[string]any{
		"name": "buyer-acme", "policyId": pol.ID,
		"metadata": `{"customerId":"buyer-acme","notes":"chat-only, $10/month","priceCents":1000,"billingCycle":"monthly"}`,
	})
	rec = doJSON(t, router, http.MethodPost, "/api/keys", bytes.NewReader(keyBody))
	if rec.Code != http.StatusOK && rec.Code != http.StatusCreated {
		t.Fatalf("POST key = %d: %s", rec.Code, rec.Body.String())
	}
	var created struct {
		ID        string `json:"id"`
		Key       string `json:"key"`
		ExpiresAt string `json:"expiresAt"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ExpiresAt == "" {
		t.Error("expiresAt empty, want the 30-day stamp from policy expiryDays")
	}

	key, err := repo.GetApiKeyByKey(created.Key)
	if err != nil || key == nil {
		t.Fatalf("GetApiKeyByKey: %v", err)
	}
	got, err := repo.GetPolicyForKeyID(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.LimitMicros != 10_000_000 || got.BudgetPeriod != "monthly" || !got.HardCutoff || got.RateLimitRPM != 60 {
		t.Errorf("policy = %+v, want $10 monthly hard cap at 60rpm", got)
	}
	allowed, err := repo.GetAllowedModels(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(allowed) != 2 {
		t.Errorf("allowlist = %v, want the policy patterns", allowed)
	}
	rec = doJSON(t, router, http.MethodGet, "/api/keys/"+created.ID+"/models", nil)
	var listed struct {
		Models []string `json:"models"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if !sameSet(listed.Models, allowed) {
		t.Errorf("route reports %v, store holds %v", listed.Models, allowed)
	}
}
