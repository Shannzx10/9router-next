package dashboard

import (
	"9router/proxy/internal/db"
	"bytes"
	"context"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type tokenStockResponse struct {
	Provider string `json:"provider"`
	Stocks   map[string]struct {
		Stock      db.TokenUsageTotals `json:"stock"`
		BaselineAt string              `json:"baselineAt"`
		Used       db.TokenUsageTotals `json:"used"`
		Remaining  db.TokenUsageTotals `json:"remaining"`
	} `json:"stocks"`
}

func tokenStockRequest(t *testing.T, router http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != "" {
		reader = bytes.NewReader([]byte(body))
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func getTokenStock(t *testing.T, router http.Handler, provider string) tokenStockResponse {
	t.Helper()
	rec := tokenStockRequest(t, router, http.MethodGet, "/api/connections/token-stock?provider="+provider, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET token-stock expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp tokenStockResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal token-stock response: %v (%s)", err, rec.Body.String())
	}
	return resp
}

func seedUsage(t *testing.T, repo *db.Repo, connID string, prompt, completion int, tokens string) {
	t.Helper()
	if err := repo.InsertUsageHistory("hoonify", "glm", connID, "key", "/v1/chat/completions",
		prompt, completion, 0, "success", prompt+completion, "{}", tokens); err != nil {
		t.Fatalf("seed usage for %s: %v", connID, err)
	}
}

func TestTokenStockLifecycle(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := db.EnsureCoreSchema(repo.RawDB()); err != nil {
		t.Fatalf("EnsureCoreSchema: %v", err)
	}
	router := setupTestRouter(repo)

	priority := 3
	data := `{"apiKey":"sk-hoonify-secret","testStatus":"active","providerSpecificData":{"assignedModel":"glm-5.3"}}`
	if err := repo.CreateProviderConnectionFull(context.Background(), "conn-stock", "hoonify", "apikey", "GLM Key", &priority, data); err != nil {
		t.Fatalf("create connection: %v", err)
	}
	// A sibling without stock must be omitted from the provider list.
	if err := repo.CreateProviderConnectionFull(context.Background(), "conn-plain", "hoonify", "apikey", "Qwen Key", nil, `{"apiKey":"sk-other"}`); err != nil {
		t.Fatalf("create sibling connection: %v", err)
	}

	// Usage recorded BEFORE the stock is set must never be subtracted.
	seedUsage(t, repo, "conn-stock", 5000, 500, `{"cached_tokens":4000}`)

	rec := tokenStockRequest(t, router, http.MethodPut, "/api/connections/conn-stock/token-stock",
		`{"input":2000000,"output":1000000,"cache":15000000}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT token-stock expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	resp := getTokenStock(t, router, "hoonify")
	if resp.Provider != "hoonify" {
		t.Errorf("provider = %q, want hoonify", resp.Provider)
	}
	if _, ok := resp.Stocks["conn-plain"]; ok {
		t.Errorf("connection without stock must be omitted, got %v", resp.Stocks)
	}
	entry, ok := resp.Stocks["conn-stock"]
	if !ok {
		t.Fatalf("conn-stock missing from stocks: %v", resp.Stocks)
	}
	if entry.Used != (db.TokenUsageTotals{}) {
		t.Errorf("used before any post-baseline usage = %+v, want zero (pre-baseline usage leaked in)", entry.Used)
	}
	if entry.Remaining != entry.Stock {
		t.Errorf("remaining = %+v, want full stock %+v", entry.Remaining, entry.Stock)
	}
	if _, err := time.Parse(time.RFC3339, entry.BaselineAt); err != nil {
		t.Errorf("baselineAt %q is not RFC3339: %v", entry.BaselineAt, err)
	}

	// Post-baseline usage: prompt 1000 with 800 cached splits into
	// input 200 / cache 800, output 50.
	seedUsage(t, repo, "conn-stock", 1000, 50, `{"cached_tokens":800}`)
	entry = getTokenStock(t, router, "hoonify").Stocks["conn-stock"]
	if want := (db.TokenUsageTotals{Input: 200, Output: 50, Cache: 800}); entry.Used != want {
		t.Errorf("used = %+v, want %+v", entry.Used, want)
	}
	if want := (db.TokenUsageTotals{Input: 1999800, Output: 999950, Cache: 14999200}); entry.Remaining != want {
		t.Errorf("remaining = %+v, want %+v", entry.Remaining, want)
	}

	// The merge preserved everything else in the blob, and name/priority.
	conn, err := repo.GetProviderConnectionByID("conn-stock")
	if err != nil || conn == nil {
		t.Fatalf("reload connection: conn=%v err=%v", conn, err)
	}
	if conn.Name == nil || *conn.Name != "GLM Key" || conn.Priority == nil || *conn.Priority != 3 || conn.IsActive != 1 {
		t.Errorf("name/priority/isActive changed: name=%v priority=%v isActive=%d", conn.Name, conn.Priority, conn.IsActive)
	}
	var blob map[string]any
	if err := json.Unmarshal([]byte(conn.Data), &blob); err != nil {
		t.Fatalf("unmarshal stored data: %v", err)
	}
	if blob["apiKey"] != "sk-hoonify-secret" || blob["testStatus"] != "active" {
		t.Errorf("stored data lost fields: %v", blob)
	}
	psd, _ := blob["providerSpecificData"].(map[string]any)
	if psd["assignedModel"] != "glm-5.3" {
		t.Errorf("providerSpecificData sibling lost: %v", psd)
	}
	stored, _ := psd["tokenStock"].(map[string]any)
	baseline, _ := stored["baselineUsage"].(map[string]any)
	if baseline["input"] != float64(1000) || baseline["output"] != float64(500) || baseline["cache"] != float64(4000) {
		t.Errorf("baselineUsage = %v, want input 1000 output 500 cache 4000", baseline)
	}

	// Editing the stock re-bases: usage so far stops counting.
	rec = tokenStockRequest(t, router, http.MethodPut, "/api/connections/conn-stock/token-stock",
		`{"input":100,"output":0,"cache":0}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT edit expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	entry = getTokenStock(t, router, "hoonify").Stocks["conn-stock"]
	if entry.Used != (db.TokenUsageTotals{}) || entry.Remaining.Input != 100 {
		t.Errorf("after edit used=%+v remaining=%+v, want used zero and remaining.input 100", entry.Used, entry.Remaining)
	}

	// Overspending clamps remaining at zero, never negative.
	seedUsage(t, repo, "conn-stock", 250, 0, `{}`)
	entry = getTokenStock(t, router, "hoonify").Stocks["conn-stock"]
	if entry.Remaining.Input != 0 || entry.Used.Input != 250 {
		t.Errorf("overspend: used=%+v remaining=%+v, want used.input 250 remaining.input 0", entry.Used, entry.Remaining)
	}

	// DELETE clears the stock and preserves the rest; a second DELETE is a
	// no-op success.
	for i := 0; i < 2; i++ {
		rec = tokenStockRequest(t, router, http.MethodDelete, "/api/connections/conn-stock/token-stock", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("DELETE #%d expected 200, got %d: %s", i+1, rec.Code, rec.Body.String())
		}
	}
	if resp := getTokenStock(t, router, "hoonify"); len(resp.Stocks) != 0 {
		t.Errorf("stocks after DELETE = %v, want empty", resp.Stocks)
	}
	conn, _ = repo.GetProviderConnectionByID("conn-stock")
	blob = nil
	if err := json.Unmarshal([]byte(conn.Data), &blob); err != nil {
		t.Fatalf("unmarshal data after DELETE: %v", err)
	}
	if blob["apiKey"] != "sk-hoonify-secret" {
		t.Errorf("apiKey lost after DELETE: %v", blob)
	}
	psd, _ = blob["providerSpecificData"].(map[string]any)
	if _, ok := psd["tokenStock"]; ok {
		t.Errorf("tokenStock still stored after DELETE: %v", psd)
	}
	if psd["assignedModel"] != "glm-5.3" {
		t.Errorf("assignedModel lost after DELETE: %v", psd)
	}
}

func TestTokenStockValidation(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := db.EnsureCoreSchema(repo.RawDB()); err != nil {
		t.Fatalf("EnsureCoreSchema: %v", err)
	}
	router := setupTestRouter(repo)
	if err := repo.CreateProviderConnection(context.Background(), "conn-1", "hoonify", "apikey", "Key", "sk-x"); err != nil {
		t.Fatalf("create connection: %v", err)
	}

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		want   int
	}{
		{"all zero stock", http.MethodPut, "/api/connections/conn-1/token-stock", `{"input":0,"output":0,"cache":0}`, http.StatusBadRequest},
		{"empty body object", http.MethodPut, "/api/connections/conn-1/token-stock", `{}`, http.StatusBadRequest},
		{"negative input", http.MethodPut, "/api/connections/conn-1/token-stock", `{"input":-1}`, http.StatusBadRequest},
		{"negative cache", http.MethodPut, "/api/connections/conn-1/token-stock", `{"input":10,"cache":-5}`, http.StatusBadRequest},
		{"fractional tokens", http.MethodPut, "/api/connections/conn-1/token-stock", `{"input":1.5}`, http.StatusBadRequest},
		{"not json", http.MethodPut, "/api/connections/conn-1/token-stock", `nope`, http.StatusBadRequest},
		{"put unknown connection", http.MethodPut, "/api/connections/nope/token-stock", `{"input":10}`, http.StatusNotFound},
		{"delete unknown connection", http.MethodDelete, "/api/connections/nope/token-stock", "", http.StatusNotFound},
		{"get missing provider", http.MethodGet, "/api/connections/token-stock", "", http.StatusBadRequest},
		{"get blank provider", http.MethodGet, "/api/connections/token-stock?provider=%20", "", http.StatusBadRequest},
		{"get unknown provider is empty list", http.MethodGet, "/api/connections/token-stock?provider=nope", "", http.StatusOK},
		{"single field stock", http.MethodPut, "/api/connections/conn-1/token-stock", `{"cache":100}`, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := tokenStockRequest(t, router, tt.method, tt.path, tt.body)
			if rec.Code != tt.want {
				t.Errorf("%s %s = %d, want %d: %s", tt.method, tt.path, rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}

func TestComputeRemaining(t *testing.T) {
	tests := []struct {
		name          string
		stock         db.TokenUsageTotals
		baseline      db.TokenUsageTotals
		current       db.TokenUsageTotals
		wantUsed      db.TokenUsageTotals
		wantRemaining db.TokenUsageTotals
	}{
		{
			name:          "no usage since baseline",
			stock:         db.TokenUsageTotals{Input: 100, Output: 50, Cache: 1000},
			baseline:      db.TokenUsageTotals{Input: 900, Output: 400, Cache: 3000},
			current:       db.TokenUsageTotals{Input: 900, Output: 400, Cache: 3000},
			wantUsed:      db.TokenUsageTotals{},
			wantRemaining: db.TokenUsageTotals{Input: 100, Output: 50, Cache: 1000},
		},
		{
			name:          "partial draw-down per field",
			stock:         db.TokenUsageTotals{Input: 100, Output: 50, Cache: 1000},
			baseline:      db.TokenUsageTotals{Input: 900, Output: 400, Cache: 3000},
			current:       db.TokenUsageTotals{Input: 940, Output: 450, Cache: 3800},
			wantUsed:      db.TokenUsageTotals{Input: 40, Output: 50, Cache: 800},
			wantRemaining: db.TokenUsageTotals{Input: 60, Output: 0, Cache: 200},
		},
		{
			name:          "overspend clamps remaining at zero",
			stock:         db.TokenUsageTotals{Input: 10},
			current:       db.TokenUsageTotals{Input: 25},
			wantUsed:      db.TokenUsageTotals{Input: 25},
			wantRemaining: db.TokenUsageTotals{},
		},
		{
			name:          "pruned ledger below baseline clamps used at zero",
			stock:         db.TokenUsageTotals{Input: 10, Cache: 10},
			baseline:      db.TokenUsageTotals{Input: 100, Cache: 100},
			current:       db.TokenUsageTotals{Input: 30, Cache: 100},
			wantUsed:      db.TokenUsageTotals{},
			wantRemaining: db.TokenUsageTotals{Input: 10, Cache: 10},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			used, remaining := computeRemaining(tt.stock, tt.baseline, tt.current)
			if used != tt.wantUsed {
				t.Errorf("used = %+v, want %+v", used, tt.wantUsed)
			}
			if remaining != tt.wantRemaining {
				t.Errorf("remaining = %+v, want %+v", remaining, tt.wantRemaining)
			}
		})
	}
}

// The static GET segment must reach the token-stock handler through the real
// route table, not be read as a connection id.
func TestTokenStockRouteNotShadowed(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := db.EnsureCoreSchema(repo.RawDB()); err != nil {
		t.Fatalf("EnsureCoreSchema: %v", err)
	}
	router := setupTestRouter(repo)

	rec := tokenStockRequest(t, router, http.MethodGet, "/api/connections/token-stock?provider=hoonify", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/connections/token-stock = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"stocks"`) {
		t.Errorf("response is not the token-stock shape: %s", rec.Body.String())
	}
}

// TestCreateConnectionWithTokenStock pins the add-key modal path: a stock
// recorded at creation persists with a server-stamped baseline (zero usage,
// now), whatever baseline the client claimed; a malformed stock is refused.
func TestCreateConnectionWithTokenStock(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := db.EnsureCoreSchema(repo.RawDB()); err != nil {
		t.Fatalf("EnsureCoreSchema: %v", err)
	}
	router := setupTestRouter(repo)

	body := `{"provider":"hoonify","authType":"apikey","name":"GLM-5.3","apiKey":"sk-test","providerSpecificData":{"enabledModels":["zai-org/GLM-5.3"],"tokenStock":{"input":2000000,"output":1000000,"cache":15000000,"baselineAt":"2000-01-01T00:00:00Z","baselineUsage":{"input":999,"output":999,"cache":999}}}}`
	rec := tokenStockRequest(t, router, http.MethodPost, "/api/connections", body)
	if rec.Code != http.StatusOK && rec.Code != http.StatusCreated {
		t.Fatalf("create with tokenStock expected 200/201, got %d: %s", rec.Code, rec.Body.String())
	}

	resp := getTokenStock(t, router, "hoonify")
	if len(resp.Stocks) != 1 {
		t.Fatalf("expected one stocked connection, got %d", len(resp.Stocks))
	}
	for _, view := range resp.Stocks {
		if view.Stock.Input != 2_000_000 || view.Stock.Output != 1_000_000 || view.Stock.Cache != 15_000_000 {
			t.Fatalf("stock amounts wrong: %+v", view.Stock)
		}
		if view.Used.Input != 0 || view.Remaining.Cache != 15_000_000 {
			t.Fatalf("baseline must be re-stamped to zero usage: used=%+v remaining=%+v", view.Used, view.Remaining)
		}
		if strings.HasPrefix(view.BaselineAt, "2000-") {
			t.Fatalf("baselineAt must be re-stamped, got %s", view.BaselineAt)
		}
	}

	bad := `{"provider":"hoonify","authType":"apikey","name":"Bad","apiKey":"sk-bad","providerSpecificData":{"tokenStock":{"input":-1,"output":0,"cache":0}}}`
	rec = tokenStockRequest(t, router, http.MethodPost, "/api/connections", bad)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("malformed tokenStock expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
}
