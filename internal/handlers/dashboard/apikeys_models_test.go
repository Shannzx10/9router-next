package dashboard

import (
	"bytes"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"testing"

	"9router/proxy/internal/db"
)

// TestApiKeyModelsRouteRoundTrip: model access lives on the policy. The
// key's models route reads it back, and a write through the key is refused
// with 409 naming the policy — editing a shared policy through one key
// would silently change every other key on it.
func TestApiKeyModelsRouteRoundTrip(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := repo.UpdateSettingsRaw(map[string]any{"requireLogin": false}); err != nil {
		t.Fatalf("disable requireLogin: %v", err)
	}
	router := setupTestRouter(repo)

	pol, err := repo.CreatePolicy(db.Policy{
		Name: "Buyer models", ModelAccess: []string{"deepseek/deepseek-chat", "ds/deepseek-v4-pro"},
	})
	if err != nil {
		t.Fatal(err)
	}
	id, _ := createTestKey(t, router, "Buyer A")
	if err := repo.SetApiKeyPolicy(id, pol.ID); err != nil {
		t.Fatal(err)
	}
	want := []string{"deepseek/deepseek-chat", "ds/deepseek-v4-pro"}
	if got := keyAllowlist(t, router, id); !equalStrings(got, want) {
		t.Errorf("allowlist = %v, want policy modelAccess %v", got, want)
	}
	if code := putKeyModels(t, router, id, map[string]any{"models": []string{"x/y"}}); code != http.StatusConflict {
		t.Fatalf("PUT models = %d, want 409 (edit the policy)", code)
	}
	// The refused write changed nothing.
	if got := keyAllowlist(t, router, id); !equalStrings(got, want) {
		t.Errorf("allowlist after refused PUT = %v, want %v", got, want)
	}
	// Narrowing happens on the policy and the key reads it back.
	pol.ModelAccess = []string{"deepseek/deepseek-chat"}
	if _, err := repo.UpdatePolicy(pol); err != nil {
		t.Fatal(err)
	}
	if got := keyAllowlist(t, router, id); !equalStrings(got, []string{"deepseek/deepseek-chat"}) {
		t.Errorf("after policy narrowing = %v", got)
	}
}

func TestApiKeyModelsRouteRejectsUnknownKey(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := repo.UpdateSettingsRaw(map[string]any{"requireLogin": false}); err != nil {
		t.Fatalf("disable requireLogin: %v", err)
	}
	router := setupTestRouter(repo)
	if code := putKeyModels(t, router, "does-not-exist", map[string]any{"models": []string{"a/b"}}); code != http.StatusNotFound {
		t.Errorf("PUT to an unknown key = %d, want 404", code)
	}
}

func keyAllowlist(t *testing.T, router http.Handler, id string) []string {
	t.Helper()
	return getKeyModels(t, router, id).Models
}

func putKeyModels(t *testing.T, router http.Handler, id string, body map[string]any) int {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	req := httptest.NewRequest(http.MethodPut, "/api/keys/"+id+"/models", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec.Code
}

func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
