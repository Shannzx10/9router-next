package dashboard

import (
	"bytes"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"testing"

	"9router/proxy/internal/db"
)

// TestUpdateApiKeyBudgetRoundTrip proves policy governance fields are
// reflected in the key list, and a rename leaves them alone.
func TestUpdateApiKeyBudgetRoundTrip(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := repo.UpdateSettingsRaw(map[string]any{"requireLogin": false}); err != nil {
		t.Fatalf("disable requireLogin: %v", err)
	}
	router := setupTestRouter(repo)

	id, _ := createTestKey(t, router, "Budget Key")

	// The limits live on a policy assigned to the key.
	pol, err := repo.CreatePolicy(db.Policy{
		Name: "budgeted", RateLimitRPM: 60, RateLimitTPM: 10000,
		RateLimitConcurrency: 4, TokenQuota: 500000, QueueTimeoutMs: 15000,
	})
	if err != nil {
		t.Fatal(err)
	}
	seed, _ := json.Marshal(map[string]any{"policyId": pol.ID})
	req := httptest.NewRequest(http.MethodPut, "/api/keys/"+id+"/policy", bytes.NewReader(seed))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("assign expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	row := listKeys(t, router)
	if got := intFromJSON(row["tokenQuota"]); got != 500000 {
		t.Errorf("listed tokenQuota = %d, want 500000", got)
	}
	if got := intFromJSON(row["queueTimeoutMs"]); got != 15000 {
		t.Errorf("listed queueTimeoutMs = %d, want 15000", got)
	}

	// A partial update that only renames must not wipe the budget columns or
	// the rate limits: every policy field is optional by design.
	rename, _ := json.Marshal(map[string]any{"name": "Renamed Key"})
	req = httptest.NewRequest(http.MethodPut, "/api/keys/"+id, bytes.NewReader(rename))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("rename expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	row = listKeys(t, router)
	if got := intFromJSON(row["tokenQuota"]); got != 500000 {
		t.Errorf("tokenQuota after rename = %d, want 500000 (must be preserved)", got)
	}
	if got := intFromJSON(row["queueTimeoutMs"]); got != 15000 {
		t.Errorf("queueTimeoutMs after rename = %d, want 15000 (must be preserved)", got)
	}
	if got := intFromJSON(row["rateLimitRpm"]); got != 60 {
		t.Errorf("rateLimitRpm after rename = %d, want 60 (must be preserved)", got)
	}
	if got := intFromJSON(row["rateLimitConcurrency"]); got != 4 {
		t.Errorf("rateLimitConcurrency after rename = %d, want 4 (must be preserved)", got)
	}
}

// TestUpdateApiKeyRejectsNegativeBudget proves legacy per-key governance
// fields are refused on key update — they belong to the policy now.
func TestUpdateApiKeyRejectsNegativeBudget(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := repo.UpdateSettingsRaw(map[string]any{"requireLogin": false}); err != nil {
		t.Fatalf("disable requireLogin: %v", err)
	}
	router := setupTestRouter(repo)

	id, _ := createTestKey(t, router, "Negative Key")

	for _, body := range []map[string]any{
		{"tokenQuota": -1},
		{"queueTimeoutMs": -5},
	} {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPut, "/api/keys/"+id, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("body %v: status = %d, want 400", body, rec.Code)
		}
	}
}

// intFromJSON reads a JSON number as an int, treating absent/null as 0.
func intFromJSON(v any) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	}
	return 0
}
