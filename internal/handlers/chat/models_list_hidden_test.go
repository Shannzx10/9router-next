package chat

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"9router/proxy/internal/db"
)

// TestHandleModels_HiddenModels pins the visibility scope: a model hidden in
// the dashboard disappears from the /v1/models listing while its siblings
// stay. It is a separate scope from disabledModels on purpose (disabling also
// stops routing; hiding only withdraws the offer), so the test seeds only
// hiddenModels.
func TestHandleModels_HiddenModels(t *testing.T) {
	database, cleanup := setupChatTestDB(t)
	defer cleanup()
	if _, err := database.Exec(`DELETE FROM providerConnections`); err != nil {
		t.Fatalf("clear connections: %v", err)
	}
	for _, scope := range []string{"disabledModels", "hiddenModels"} {
		if _, err := database.Exec(`DELETE FROM kv WHERE scope = ?`, scope); err != nil {
			t.Fatalf("clear %s: %v", scope, err)
		}
	}
	if _, err := database.Exec(
		`INSERT INTO kv (scope, key, value) VALUES ('hiddenModels', ?, ?)`,
		"deepseek", `["deepseek-chat"]`,
	); err != nil {
		t.Fatalf("seed hiddenModels: %v", err)
	}

	handler := NewChatHandler(db.NewRepo(database))
	req := httptest.NewRequest("GET", "/v1/models", nil)
	w := httptest.NewRecorder()
	handler.HandleModels(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if strings.Contains(body, `"id":"deepseek/deepseek-chat"`) {
		t.Error("deepseek-chat must be hidden from the listing")
	}
	// The rest of the provider stays published: this is visibility, not a
	// provider-wide switch.
	if !strings.Contains(body, `"id":"deepseek/deepseek-reasoner"`) {
		t.Error("deepseek-reasoner must stay listed")
	}
}

// TestHandleModels_CuratedCatalog pins the curation rule for providers marked
// CuratedCatalog (SubQ, Inferway): the dashboard catalogue is what /v1/models
// offers. The provider's live feed is discovery-only, so a connection with no
// pinned enabledModels must not replace the static list with every live id.
func TestHandleModels_CuratedCatalog(t *testing.T) {
	database, cleanup := setupChatTestDB(t)
	defer cleanup()
	if _, err := database.Exec(`DELETE FROM providerConnections`); err != nil {
		t.Fatalf("clear connections: %v", err)
	}
	for _, scope := range []string{"disabledModels", "hiddenModels"} {
		if _, err := database.Exec(`DELETE FROM kv WHERE scope = ?`, scope); err != nil {
			t.Fatalf("clear %s: %v", scope, err)
		}
	}
	if _, err := database.Exec(
		`INSERT INTO providerConnections (id, provider, authType, name, priority, isActive, data, createdAt, updatedAt) VALUES
		 ('conn-subq', 'subq', 'apikey', 'SubQ', 1, 1, '{"apiKey":"sk-test"}', '2026-07-18T00:00:00Z', '2026-07-18T00:00:00Z')`,
	); err != nil {
		t.Fatalf("seed connection: %v", err)
	}

	handler := NewChatHandler(db.NewRepo(database))
	req := httptest.NewRequest("GET", "/v1/models", nil)
	w := httptest.NewRecorder()
	handler.HandleModels(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"id":"subq/subq-savant-1.4"`) {
		t.Error("the curated model must stay listed")
	}
	// Live-only ids (observed from api.subq.ai's real feed) must not appear.
	for _, liveID := range []string{"subq-snap-1.1", "subq-savant-latest", "subq-snap-preview"} {
		if strings.Contains(body, liveID) {
			t.Errorf("live id %s leaked into the curated listing: %s", liveID, body)
		}
	}
}

// TestHandleModels_HiddenComboAndVariant: the listing also carries combos and
// prompt-injection variants, so the same visibility scope must be able to
// hide them (the dashboard's Models page lists every /v1/models row).
func TestHandleModels_HiddenComboAndVariant(t *testing.T) {
	database, cleanup := setupChatTestDB(t)
	defer cleanup()
	for _, scope := range []string{"hiddenModels", "promptInjections"} {
		if _, err := database.Exec(`DELETE FROM kv WHERE scope = ?`, scope); err != nil {
			t.Fatalf("clear %s: %v", scope, err)
		}
	}
	repo := db.NewRepo(database)
	if err := repo.CreateCombo("combo-audit", "audit-combo", "", `[]`, "fallback", ""); err != nil {
		t.Fatalf("seed combo: %v", err)
	}
	if err := repo.SetKV("promptInjections", "variants",
		`{"audit-variant":{"mode":"single","content":"be direct","turns":[],"position":"append","enabled":true,"updatedAt":"2026-12-15T10:26:00.000Z","templateName":null,"name":null,"model":"deepseek/deepseek-chat","comboId":null}}`,
	); err != nil {
		t.Fatalf("seed variant: %v", err)
	}

	handler := NewChatHandler(repo)
	list := func() string {
		req := httptest.NewRequest("GET", "/v1/models", nil)
		w := httptest.NewRecorder()
		handler.HandleModels(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
		return w.Body.String()
	}

	before := list()
	if !strings.Contains(before, `"id":"audit-combo"`) || !strings.Contains(before, `"id":"audit-variant"`) {
		t.Fatalf("combo/variant must be listed before hiding: %s", before)
	}
	if err := repo.SetKV("hiddenModels", "combo", `["audit-combo"]`); err != nil {
		t.Fatalf("hide combo: %v", err)
	}
	if err := repo.SetKV("hiddenModels", "variant", `["audit-variant"]`); err != nil {
		t.Fatalf("hide variant: %v", err)
	}
	after := list()
	if strings.Contains(after, `"id":"audit-combo"`) {
		t.Error("hidden combo still listed")
	}
	if strings.Contains(after, `"id":"audit-variant"`) {
		t.Error("hidden variant still listed")
	}
}
