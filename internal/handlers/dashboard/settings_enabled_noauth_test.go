package dashboard

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// No-auth providers are off by default; the opt-in list is the only switch,
// so the write path must store canonical ids and reject anything that is
// not a disableable no-auth provider.

func TestValidateEnabledNoAuthProvidersNormalizes(t *testing.T) {
	updates := map[string]any{
		"enabledNoAuthProviders": []any{"oc", "devin-cli", "opencode"},
	}
	if err := validateEnabledNoAuthProviders(updates); err != nil {
		t.Fatalf("validate: %v", err)
	}
	got, ok := updates["enabledNoAuthProviders"].([]string)
	if !ok {
		t.Fatalf("enabledNoAuthProviders = %T, want []string", updates["enabledNoAuthProviders"])
	}
	want := []string{"devin-cli", "opencode"}
	if len(got) != len(want) {
		t.Fatalf("ids = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ids = %v, want %v", got, want)
		}
	}
}

func TestValidateEnabledNoAuthProvidersRejectsUnknown(t *testing.T) {
	for _, bad := range []any{"deepseek", "bogus", 42} {
		updates := map[string]any{"enabledNoAuthProviders": []any{bad}}
		if err := validateEnabledNoAuthProviders(updates); err == nil {
			t.Errorf("validate(%v) = nil, want error", bad)
		}
	}
	updates := map[string]any{"enabledNoAuthProviders": "opencode"}
	if err := validateEnabledNoAuthProviders(updates); err == nil {
		t.Error("non-array accepted, want error")
	}
}

func TestSettingsEndpointPersistsEnabledNoAuthProviders(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	req := httptest.NewRequest(http.MethodPut, "/api/settings",
		strings.NewReader(`{"enabledNoAuthProviders":["oc"]}`))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"enabledNoAuthProviders":["opencode"]`) {
		t.Errorf("GET did not echo canonical opt-in: %s", rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPut, "/api/settings",
		strings.NewReader(`{"enabledNoAuthProviders":["deepseek"]}`))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("PUT unknown id status = %d, want 400 body=%s", rec.Code, rec.Body.String())
	}
}
