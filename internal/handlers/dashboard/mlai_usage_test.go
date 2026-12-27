package dashboard

import (
	"context"
	json "encoding/json/v2"
	"net/http"
	"testing"
	"time"

	"9router/proxy/internal/db"
)

type mlaiUsageResponse struct {
	Provider string `json:"provider"`
	Limit    int64  `json:"limit"`
	Rows     []struct {
		ID           string  `json:"id"`
		Name         string  `json:"name"`
		Used         int64   `json:"used"`
		Cached       int64   `json:"cached"`
		Remaining    int64   `json:"remaining"`
		UsedPct      float64 `json:"usedPct"`
		RunStartedAt string  `json:"runStartedAt"`
		ExpiresAt    string  `json:"expiresAt"`
	} `json:"connections"`
}

func TestMlaiUsageHandler(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := db.EnsureCoreSchema(repo.RawDB()); err != nil {
		t.Fatalf("EnsureCoreSchema: %v", err)
	}
	router := setupTestRouter(repo)
	// Run token minted at 00:00 UTC, expires 12:00 UTC. The window therefore
	// starts at 00:00; yesterday's usage must be excluded.
	payload := `{"apiKey":"mlrun_test","expiresAt":"2026-12-19T12:00:00Z"}`
	if err := repo.CreateProviderConnectionFull(context.Background(), "conn-mlai", "mlai", "oauth", "ML AI", nil, payload); err != nil {
		t.Fatalf("create connection: %v", err)
	}
	frozen := time.Date(2026, 12, 19, 6, 0, 0, 0, time.UTC)
	origNow := nowUTC
	nowUTC = func() time.Time { return frozen }
	defer func() { nowUTC = origNow }()
	// Inside the current run: 1000 prompt (800 of it cache reads) + 500
	// completion. The budget counts fresh input + output only (200 + 500 =
	// 700); the 800 cached prompt tokens are reported separately, because
	// counting cache reads made a long run read 92M/40M at 100% while it was
	// still serving.
	if err := repo.InsertUsageHistory("mlai", "mlai-code", "conn-mlai", "key", "/v1/chat/completions",
		1_000, 500, 0, "success", 1_500, "{}", `{"prompt_tokens":1000,"completion_tokens":500,"cached_tokens":800}`); err != nil {
		t.Fatalf("seed current usage: %v", err)
	}
	if _, err := repo.RawDB().Exec(
		`UPDATE usageHistory SET timestamp = ? WHERE connectionId = ?`,
		frozen.Format(time.RFC3339), "conn-mlai",
	); err != nil {
		t.Fatalf("set current timestamp: %v", err)
	}
	// Before this run token was minted: must not count.
	if err := repo.InsertUsageHistory("mlai", "mlai-code", "conn-mlai", "key", "/v1/chat/completions",
		9_000_000, 1_000_000, 0, "success", 10_000_000, "{}", `{}`); err != nil {
		t.Fatalf("seed old usage: %v", err)
	}
	if _, err := repo.RawDB().Exec(
		`UPDATE usageHistory SET timestamp = ? WHERE promptTokens = 9000000`,
		frozen.Add(-24*time.Hour).Format(time.RFC3339),
	); err != nil {
		t.Fatalf("age old row: %v", err)
	}
	rec := tokenStockRequest(t, router, http.MethodGet, "/api/connections/mlai-usage?provider=mlai", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body)
	}
	var resp mlaiUsageResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Provider != "mlai" || resp.Limit != 40_000_000 {
		t.Fatalf("provider/limit = %q/%d, want mlai/40000000", resp.Provider, resp.Limit)
	}
	if len(resp.Rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(resp.Rows))
	}
	row := resp.Rows[0]
	if row.ID != "conn-mlai" || row.Name != "ML AI" {
		t.Errorf("row id/name = %q/%q", row.ID, row.Name)
	}
	if row.Used != 700 {
		t.Errorf("used = %d, want 700 (fresh input 200 + completion 500; cached 800 excluded; old row excluded)", row.Used)
	}
	if row.Cached != 800 {
		t.Errorf("cached = %d, want 800", row.Cached)
	}
	if row.Remaining != 40_000_000-700 {
		t.Errorf("remaining = %d, want %d", row.Remaining, 40_000_000-700)
	}
	if row.RunStartedAt != "2026-12-19T00:00:00Z" || row.ExpiresAt != "2026-12-19T12:00:00Z" {
		t.Errorf("window = %s -> %s", row.RunStartedAt, row.ExpiresAt)
	}
	rec = tokenStockRequest(t, router, http.MethodGet, "/api/connections/mlai-usage?provider=openai", "")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("wrong provider: status = %d, want 400", rec.Code)
	}
}
