package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"9router/proxy/internal/db"
	"9router/proxy/internal/developer"
)

func seedDeveloperToken(t *testing.T, repo *db.Repo, scopes []string, expiresAt string) (id, secret string) {
	t.Helper()
	secret, hash, prefix, err := developer.GenerateToken()
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	id = "tok-" + prefix
	if err := repo.CreateDeveloperToken(context.Background(), db.DeveloperToken{
		ID: id, Name: "test", TokenHash: hash, TokenPrefix: prefix,
		Scopes: scopes, CreatedAt: time.Now().UTC().Format(time.RFC3339), ExpiresAt: expiresAt,
	}); err != nil {
		t.Fatalf("CreateDeveloperToken: %v", err)
	}
	return id, secret
}

func TestRequireDeveloperToken(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()
	repo := db.NewRepo(database)
	_, secret := seedDeveloperToken(t, repo, []string{developer.ScopeKeysRead}, "")
	expired := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
	_, expiredSecret := seedDeveloperToken(t, repo, []string{developer.ScopeKeysRead}, expired)

	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info := DeveloperTokenFromContext(r.Context())
		if info == nil || !info.HasScope(developer.ScopeKeysRead) || info.HasScope(developer.ScopeKeysWrite) {
			t.Errorf("unexpected context info: %#v", info)
		}
		w.WriteHeader(http.StatusOK)
	})
	gate := RequireDeveloperToken(repo)(ok)
	serve := func(token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/api/developer/v1/me", nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		gate.ServeHTTP(rec, req)
		return rec
	}
	if rec := serve(""); rec.Code != http.StatusUnauthorized {
		t.Errorf("missing token = %d, want 401", rec.Code)
	}
	if rec := serve("9rd_not-a-real-token"); rec.Code != http.StatusUnauthorized {
		t.Errorf("unknown token = %d, want 401", rec.Code)
	}
	if rec := serve("sk-some-api-key"); rec.Code != http.StatusUnauthorized {
		t.Errorf("client API key accepted as developer token: %d", rec.Code)
	}
	if rec := serve(expiredSecret); rec.Code != http.StatusUnauthorized {
		t.Errorf("expired token = %d, want 401", rec.Code)
	}
	if rec := serve(secret); rec.Code != http.StatusOK {
		t.Errorf("valid token = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	// X-API-Key header is accepted too.
	req := httptest.NewRequest(http.MethodGet, "/api/developer/v1/me", nil)
	req.Header.Set("X-API-Key", secret)
	rec := httptest.NewRecorder()
	gate.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("X-API-Key valid token = %d, want 200", rec.Code)
	}
}

func TestRequireDeveloperScope(t *testing.T) {
	info := &DeveloperTokenInfo{ID: "t1", Scopes: []string{developer.ScopeKeysRead}}
	req := httptest.NewRequest(http.MethodGet, "/api/developer/v1/keys", nil)
	req = req.WithContext(context.WithValue(req.Context(), developerTokenCtxKey{}, info))
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	allowed := RequireDeveloperScope(developer.ScopeKeysRead)(next)
	rec := httptest.NewRecorder()
	allowed.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("allowed scope = %d, want 200", rec.Code)
	}
	denied := RequireDeveloperScope(developer.ScopeKeysWrite)(next)
	rec = httptest.NewRecorder()
	denied.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("missing scope = %d, want 403", rec.Code)
	}
	// No context token at all (middleware misordered) fails closed.
	rec = httptest.NewRecorder()
	allowed.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/developer/v1/keys", nil))
	if rec.Code != http.StatusForbidden {
		t.Errorf("no context token = %d, want 403", rec.Code)
	}
}

func TestCallerIsDashboardPrivileged_DeveloperToken(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()
	repo := db.NewRepo(database)
	// requireLogin off would normally make every caller privileged; a developer
	// token must still be kept away from stored secrets.
	if err := repo.UpdateSettingsRaw(map[string]any{"requireLogin": false}); err != nil {
		t.Fatalf("disable login: %v", err)
	}
	info := &DeveloperTokenInfo{ID: "t1", Scopes: []string{developer.ScopeKeysRead}}
	req := httptest.NewRequest(http.MethodGet, "/api/developer/v1/keys", nil)
	req = req.WithContext(context.WithValue(req.Context(), developerTokenCtxKey{}, info))
	if CallerIsDashboardPrivileged(repo, req) {
		t.Fatal("developer token treated as dashboard-privileged")
	}
}
