package dashboard

import (
	"context"
	json "encoding/json/v2"
	"math"
	"net/http"
	"testing"
	"time"

	"9router/proxy/internal/db"
)

// The vendor's own worked example: input 10.030 (9.216 cached) + output 17
// meters as 2.298 token-equivalents. The ledger reports fresh input, cached
// input and output separately, so the weights apply once each.
func TestTokenEquivalents(t *testing.T) {
	got := TokenEquivalents(db.TokenUsageTotals{Input: 10_030 - 9_216, Cache: 9_216, Output: 17})
	if want := 2298.4; math.Abs(got-want) > 1e-6 {
		t.Errorf("TokenEquivalents = %v, want %v", got, want)
	}
	if got := TokenEquivalents(db.TokenUsageTotals{}); got != 0 {
		t.Errorf("TokenEquivalents(empty) = %v, want 0", got)
	}
}

func TestDailyQuotaWindowStart(t *testing.T) {
	// 07:00 WIB is 00:00 UTC: the window starts at midnight UTC, not local.
	now := time.Date(2026, 12, 19, 7, 30, 0, 0, time.FixedZone("WIB", 7*3600))
	got := dailyQuotaWindowStart(now)
	want := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("dailyQuotaWindowStart = %v, want %v", got, want)
	}
	// Late in the UTC day the boundary is the same day's midnight.
	late := time.Date(2026, 12, 19, 23, 59, 0, 0, time.UTC)
	if got := dailyQuotaWindowStart(late); !got.Equal(want) {
		t.Errorf("dailyQuotaWindowStart(late) = %v, want %v", got, want)
	}
}

type dailyQuotaResponse struct {
	Provider string `json:"provider"`
	Limit    int64  `json:"limit"`
	Rows     []struct {
		ID        string  `json:"id"`
		Used      float64 `json:"usedEquivalents"`
		Remaining float64 `json:"remainingEquivalents"`
		UsedPct   float64 `json:"usedPct"`
	} `json:"connections"`
}

func TestDailyQuotaHandler(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := db.EnsureCoreSchema(repo.RawDB()); err != nil {
		t.Fatalf("EnsureCoreSchema: %v", err)
	}
	router := setupTestRouter(repo)
	if err := repo.CreateProviderConnectionFull(context.Background(), "conn-iq", "inferway", "apikey", "Inferway Key", nil, `{"apiKey":"sk-inferway"}`); err != nil {
		t.Fatalf("create connection: %v", err)
	}

	frozen := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	origNow := nowUTC
	nowUTC = func() time.Time { return frozen }
	defer func() { nowUTC = origNow }()

	// Today's usage: 814 fresh input + 9.216 cached + 17 output = 2.298,4.
	if err := repo.InsertUsageHistory("inferway", "qwen/qwen4-35b-a3b-uncensored", "conn-iq", "key", "/v1/chat/completions",
		10_030, 17, 0, "success", 10_047, "{}", `{"cached_tokens":9216}`); err != nil {
		t.Fatalf("seed today's usage: %v", err)
	}
	// Yesterday's row must not count: the window starts at 00:00 UTC.
	if err := repo.InsertUsageHistory("inferway", "qwen/qwen4-35b-a3b-uncensored", "conn-iq", "key", "/v1/chat/completions",
		500_000, 500_000, 0, "success", 1_000_000, "{}", `{}`); err != nil {
		t.Fatalf("seed yesterday's usage: %v", err)
	}
	if _, err := repo.RawDB().Exec(
		`UPDATE usageHistory SET timestamp = ? WHERE promptTokens = 500000`,
		frozen.Add(-26*time.Hour).Format(time.RFC3339),
	); err != nil {
		t.Fatalf("age the old row: %v", err)
	}

	rec := tokenStockRequest(t, router, http.MethodGet, "/api/connections/daily-quota?provider=inferway", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body)
	}
	var resp dailyQuotaResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Provider != "inferway" || resp.Limit != 2_000_000 {
		t.Fatalf("provider/limit = %q/%d", resp.Provider, resp.Limit)
	}
	if len(resp.Rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(resp.Rows))
	}
	row := resp.Rows[0]
	if row.ID != "conn-iq" {
		t.Errorf("id = %q", row.ID)
	}
	if math.Abs(row.Used-2298.4) > 1e-6 {
		t.Errorf("used = %v, want 2298.4 (yesterday's row must be excluded)", row.Used)
	}
	if math.Abs(row.Remaining-(2_000_000-2298.4)) > 1e-6 {
		t.Errorf("remaining = %v", row.Remaining)
	}

	// A provider without a metered allowance is refused, not silently zeroed.
	rec = tokenStockRequest(t, router, http.MethodGet, "/api/connections/daily-quota?provider=hoonify", "")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("unmetered provider: status = %d, want 400", rec.Code)
	}
}
