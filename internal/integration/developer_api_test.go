//go:build integration

package integration

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"9router/proxy/internal/auth"
	"9router/proxy/internal/db"
	"9router/proxy/internal/developer"
)

// TestDeveloperAPISessionAndTokenFlow pins the production wiring: the token
// manager is reachable with a dashboard session, the versioned API is reachable
// with the scoped 9rd_ token alone (mounted outside RequireDashboardAuth), and
// scope enforcement plus revocation behave at the real router.
func TestDeveloperAPISessionAndTokenFlow(t *testing.T) {
	env := newEnv(t)
	session, err := auth.Sign(auth.Secret(), time.Now())
	if err != nil {
		t.Fatalf("sign session: %v", err)
	}
	cookie := WithHeader("Cookie", auth.CookieName+"="+session)

	// Session creates a developer token with keys:read only.
	res := env.Do(t, http.MethodPost, "/api/developer/tokens",
		map[string]any{"name": "integration", "scopes": []string{developer.ScopeKeysRead}},
		WithAPIKey(""), cookie)
	if res.Status != http.StatusOK {
		t.Fatalf("POST /api/developer/tokens = %d: %s", res.Status, truncate(res.Body))
	}
	var created struct {
		ID    string `json:"id"`
		Token string `json:"token"`
	}
	res.Decode(t, &created)
	if !strings.HasPrefix(created.Token, developer.TokenPrefix) {
		t.Fatalf("token = %q, want 9rd_ prefix", created.Token)
	}

	// The token works on /api/developer/v1 without a cookie or client key.
	me := env.Do(t, http.MethodGet, "/api/developer/v1/me", nil, WithAPIKey(created.Token))
	if me.Status != http.StatusOK {
		t.Fatalf("GET /api/developer/v1/me = %d: %s", me.Status, truncate(me.Body))
	}
	keys := env.Do(t, http.MethodGet, "/api/developer/v1/keys", nil, WithAPIKey(created.Token))
	if keys.Status != http.StatusOK {
		t.Fatalf("GET /api/developer/v1/keys = %d: %s", keys.Status, truncate(keys.Body))
	}
	denied := env.Do(t, http.MethodPost, "/api/developer/v1/keys",
		map[string]any{"name": "denied"}, WithAPIKey(created.Token))
	if denied.Status != http.StatusForbidden {
		t.Fatalf("read-only POST key = %d, want 403: %s", denied.Status, truncate(denied.Body))
	}

	// Revoked token is refused on the very next call.
	del := env.Do(t, http.MethodDelete, "/api/developer/tokens/"+created.ID, nil, WithAPIKey(""), cookie)
	if del.Status != http.StatusOK {
		t.Fatalf("DELETE developer token = %d: %s", del.Status, truncate(del.Body))
	}
	after := env.Do(t, http.MethodGet, "/api/developer/v1/me", nil, WithAPIKey(created.Token))
	if after.Status != http.StatusUnauthorized {
		t.Fatalf("revoked token /me = %d, want 401: %s", after.Status, truncate(after.Body))
	}

	// An engine API key must never authenticate the developer surface.
	secret, hash, prefix, err := developer.GenerateToken()
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	if err := env.Repo.CreateDeveloperToken(context.Background(), db.DeveloperToken{
		ID: "dev-write", Name: "writer", TokenHash: hash, TokenPrefix: prefix,
		Scopes: []string{developer.ScopeKeysWrite}, CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		t.Fatalf("seed developer token: %v", err)
	}
	createdKey := env.Do(t, http.MethodPost, "/api/developer/v1/keys",
		map[string]any{"name": "from developer api"}, WithAPIKey(secret))
	if createdKey.Status != http.StatusOK {
		t.Fatalf("writer POST /keys = %d: %s", createdKey.Status, truncate(createdKey.Body))
	}
	var keyBody struct {
		Key string `json:"key"`
	}
	createdKey.Decode(t, &keyBody)
	if !strings.HasPrefix(keyBody.Key, "sk-") {
		t.Fatalf("created key = %q, want sk- prefix", keyBody.Key)
	}
	asDeveloper := env.Do(t, http.MethodGet, "/api/developer/v1/me", nil, WithAPIKey(keyBody.Key))
	if asDeveloper.Status != http.StatusUnauthorized {
		t.Fatalf("API key on developer API = %d, want 401", asDeveloper.Status)
	}
	// Nor may an engine API key mint a developer token through the management
	// route: credential minting requires a dashboard session or the CLI token.
	escalate := env.Do(t, http.MethodPost, "/api/developer/tokens",
		map[string]any{"name": "escalated", "scopes": []string{developer.ScopeKeysWrite}},
		WithAPIKey(keyBody.Key))
	if escalate.Status != http.StatusUnauthorized {
		t.Fatalf("API key minting developer token = %d, want 401: %s", escalate.Status, truncate(escalate.Body))
	}
}
