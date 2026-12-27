package dashboard

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func devRequest(t *testing.T, router http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

type devTokenCreateResp struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Prefix string   `json:"prefix"`
	Scopes []string `json:"scopes"`
	Token  string   `json:"token"`
}

func createDevTokenViaAPI(t *testing.T, router http.Handler, name string, scopes []string) devTokenCreateResp {
	t.Helper()
	body := `{"name":"` + name + `","scopes":["` + strings.Join(scopes, `","`) + `"]}`
	rec := devRequest(t, router, http.MethodPost, "/api/developer/tokens", "", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("create developer token = %d: %s", rec.Code, rec.Body.String())
	}
	var out devTokenCreateResp
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	return out
}

func TestDeveloperTokenManagementAndScopedAPI(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	// Scope catalog is served to the token form and docs page.
	rec := devRequest(t, router, http.MethodGet, "/api/developer/scopes", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET scopes = %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"keys:write"`) {
		t.Fatalf("scope catalog missing keys:write: %s", rec.Body.String())
	}

	created := createDevTokenViaAPI(t, router, "CI integration",
		[]string{"keys:read", "keys:write", "policies:read", "policies:write", "combos:read"})
	if !strings.HasPrefix(created.Token, "9rd_") || len(created.Token) < 40 {
		t.Fatalf("created token = %q, want 9rd_ secret", created.Token)
	}
	if !strings.HasPrefix(created.Token, created.Prefix) || len(created.Prefix) != 12 {
		t.Fatalf("prefix %q does not match token", created.Prefix)
	}
	if len(created.Scopes) != 5 {
		t.Fatalf("scopes = %v, want 5", created.Scopes)
	}

	// The operator list carries the stored token so the dashboard can mask,
	// reveal and copy it like API keys; the hash is never serialized.
	rec = devRequest(t, router, http.MethodGet, "/api/developer/tokens", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET tokens = %d: %s", rec.Code, rec.Body.String())
	}
	var listed []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &listed); err != nil {
		t.Fatalf("decode token list: %v", err)
	}
	if len(listed) != 1 || listed[0]["name"] != "CI integration" || listed[0]["prefix"] != created.Prefix {
		t.Fatalf("token list = %v", listed)
	}
	if tok, _ := listed[0]["token"].(string); tok != created.Token {
		t.Fatalf("token list token = %q, want created secret", tok)
	}
	if _, hasHash := listed[0]["tokenHash"]; hasHash {
		t.Fatalf("token list leaked hash field: %v", listed[0])
	}

	// /me works with only the developer token (no dashboard cookie/key).
	rec = devRequest(t, router, http.MethodGet, "/api/developer/v1/me", created.Token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /me = %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"CI integration"`) {
		t.Fatalf("me response = %s", rec.Body.String())
	}

	// Create a policy, then a key attached to it (and a second with the default).
	rec = devRequest(t, router, http.MethodPost, "/api/developer/v1/policies", created.Token,
		`{"name":"SDK Policy","description":"from integration","rateLimitRpm":30}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST policy = %d: %s", rec.Code, rec.Body.String())
	}
	var policy struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &policy); err != nil {
		t.Fatalf("decode policy: %v", err)
	}
	if policy.ID == "" || policy.Name != "SDK Policy" {
		t.Fatalf("created policy = %+v", policy)
	}

	rec = devRequest(t, router, http.MethodPost, "/api/developer/v1/keys", created.Token,
		`{"name":"sdk-key","policyId":"`+policy.ID+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST key = %d: %s", rec.Code, rec.Body.String())
	}
	var keyResp struct {
		ID       string `json:"id"`
		Key      string `json:"key"`
		PolicyID string `json:"policyId"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &keyResp); err != nil {
		t.Fatalf("decode key: %v", err)
	}
	if !strings.HasPrefix(keyResp.Key, "sk-") || keyResp.PolicyID != policy.ID {
		t.Fatalf("created key = %+v", keyResp)
	}
	keyID := keyResp.ID

	// Omitting policyId defaults to the unlimited template.
	rec = devRequest(t, router, http.MethodPost, "/api/developer/v1/keys", created.Token, `{"name":"sdk-default"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST default key = %d: %s", rec.Code, rec.Body.String())
	}
	var defaultKey struct {
		PolicyID string `json:"policyId"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &defaultKey); err != nil {
		t.Fatalf("decode default key: %v", err)
	}
	if defaultKey.PolicyID != "template-unlimited" {
		t.Fatalf("default key policyId = %q, want template-unlimited", defaultKey.PolicyID)
	}

	// Key listing through the Developer API masks the stored secret.
	rec = devRequest(t, router, http.MethodGet, "/api/developer/v1/keys", created.Token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET keys = %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), keyResp.Key) {
		t.Fatalf("developer key list leaked plaintext API key: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), keyID) {
		t.Fatalf("developer key list missing created key %q: %s", keyID, rec.Body.String())
	}

	// Combos read scope works.
	if rec := devRequest(t, router, http.MethodGet, "/api/developer/v1/combos", created.Token, ""); rec.Code != http.StatusOK {
		t.Fatalf("GET combos = %d: %s", rec.Code, rec.Body.String())
	}

	// A read-only token can list keys but cannot create them.
	readonly := createDevTokenViaAPI(t, router, "read only", []string{"keys:read"})
	if rec := devRequest(t, router, http.MethodGet, "/api/developer/v1/keys", readonly.Token, ""); rec.Code != http.StatusOK {
		t.Fatalf("read-only GET keys = %d: %s", rec.Code, rec.Body.String())
	}
	rec = devRequest(t, router, http.MethodPost, "/api/developer/v1/keys", readonly.Token, `{"name":"nope"}`)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "insufficient_scope") {
		t.Fatalf("read-only POST keys = %d: %s, want 403 insufficient_scope", rec.Code, rec.Body.String())
	}

	// A client API key is not a developer token.
	rec = devRequest(t, router, http.MethodGet, "/api/developer/v1/me", keyResp.Key, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("client API key on developer API = %d, want 401", rec.Code)
	}
	// No token at all is 401.
	if rec := devRequest(t, router, http.MethodGet, "/api/developer/v1/me", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous developer API = %d, want 401", rec.Code)
	}

	// Revoking the token invalidates it immediately.
	rec = devRequest(t, router, http.MethodDelete, "/api/developer/tokens/"+created.ID, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE token = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := devRequest(t, router, http.MethodGet, "/api/developer/v1/me", created.Token, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked token GET /me = %d, want 401", rec.Code)
	}
	// Deleting again is 404.
	if rec := devRequest(t, router, http.MethodDelete, "/api/developer/tokens/"+created.ID, "", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("second DELETE token = %d, want 404", rec.Code)
	}
}

func TestDeveloperTokenCreateValidation(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)
	tests := []struct {
		name string
		body string
	}{
		{name: "missing name", body: `{"scopes":["keys:read"]}`},
		{name: "no scopes", body: `{"name":"x"}`},
		{name: "unknown scope", body: `{"name":"x","scopes":["keys:admin"]}`},
		{name: "past expiry", body: `{"name":"x","scopes":["keys:read"],"expiresAt":"2020-01-01T00:00:00Z"}`},
		{name: "malformed expiry", body: `{"name":"x","scopes":["keys:read"],"expiresAt":"tomorrow"}`},
		{name: "invalid json", body: `{`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := devRequest(t, router, http.MethodPost, "/api/developer/tokens", "", tt.body)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("POST tokens = %d, want 400: %s", rec.Code, rec.Body.String())
			}
		})
	}
}
