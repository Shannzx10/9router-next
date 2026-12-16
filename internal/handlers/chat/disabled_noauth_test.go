package chat

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"9router/proxy/internal/db"
)

// enableNoAuthProviders seeds the operator opt-in list. No-auth providers
// are off by default, so a test that wants one published/routed must say so.
func enableNoAuthProviders(t *testing.T, database *sql.DB, ids ...string) {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"enabledNoAuthProviders": ids})
	if err != nil {
		t.Fatalf("marshal settings: %v", err)
	}
	if _, err := database.Exec(
		`INSERT INTO settings (id, data) VALUES (1, ?) ON CONFLICT(id) DO UPDATE SET data = excluded.data`,
		string(raw)); err != nil {
		t.Fatalf("seed enabledNoAuthProviders: %v", err)
	}
}

// TestHandleModels_NoAuthOffByDefault pins the operator decision: with no
// opt-in, no no-auth catalog reaches /v1/models in any mode.
func TestHandleModels_NoAuthOffByDefault(t *testing.T) {
	database, cleanup := setupChatTestDB(t)
	defer cleanup()
	h := NewChatHandler(db.NewRepo(database))
	for _, query := range []string{"", "?connected=1", "?all=1"} {
		ids := fetchModels(t, h, query).idSet()
		for _, prefix := range []string{"oc/", "opencode/", "devin-cli/", "dv/", "gweb/", "gemini-web/"} {
			if hasPrefixID(ids, prefix) {
				t.Errorf("query %q published %s models with no opt-in", query, prefix)
			}
		}
	}
}

// TestHandleModels_NoAuthOptInPublishes: enabling opencode publishes exactly
// that provider; devin stays off.
func TestHandleModels_NoAuthOptInPublishes(t *testing.T) {
	database, cleanup := setupChatTestDB(t)
	defer cleanup()
	enableNoAuthProviders(t, database, "opencode")
	h := NewChatHandler(db.NewRepo(database))
	for _, query := range []string{"", "?connected=1", "?all=1"} {
		ids := fetchModels(t, h, query).idSet()
		if !hasPrefixID(ids, "oc/") {
			t.Errorf("query %q did not publish enabled opencode models", query)
		}
		if hasPrefixID(ids, "devin-cli/") || hasPrefixID(ids, "gweb/") {
			t.Errorf("query %q published a no-auth provider that was not enabled", query)
		}
	}
}

// TestRoutingRefusesDisabledNoAuth: direct routing to an off provider is
// refused before any upstream call; enabling it lifts the refusal (the
// request then fails later for unrelated reasons, or succeeds against a
// fake — either way not with the disabled error).
func TestRoutingRefusesDisabledNoAuth(t *testing.T) {
	database, cleanup := setupChatTestDB(t)
	defer cleanup()
	h := NewChatHandler(db.NewRepo(database))
	rec := httptest.NewRecorder()
	err := h.handleAccountFallback(context.Background(), rec, "opencode", "jev-1.13-free", "",
		[]byte(`{"model":"oc/jev-1.13-free","messages":[{"role":"user","content":"hi"}]}`),
		false, false, "/v1/chat/completions")
	if err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("routing to off opencode: err = %v, want disabled refusal", err)
	}
	// Alias spelling refuses too.
	err = h.tryForwardWithConnection(forwardRequestParams{
		Ctx: context.Background(), W: httptest.NewRecorder(), Provider: "oc",
		Model: "jev-1.13-free", Body: []byte(`{}`), Endpoint: "/v1/chat/completions",
	})
	if err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("routing via oc alias: err = %v, want disabled refusal", err)
	}
}
