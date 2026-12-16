package chat

import (
	"testing"

	"9router/proxy/internal/db"
	"9router/proxy/internal/models"
)

// Model access is the key's policy modelAccess, and this surface fails
// CLOSED: a policy that cannot be read — storage failure or a policyId
// that no longer resolves — is ErrPolicyUnavailable (503), never an empty
// allowlist reading as "no restriction". (policy.Resolve for the limiter
// fails open; the contracts deliberately differ.)

func seedPolicyKey(t *testing.T, repo *db.Repo, keyID string, access []string) string {
	t.Helper()
	pol, err := repo.CreatePolicy(db.Policy{Name: "restrictive-" + keyID, ModelAccess: access})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.RawDB().Exec(
		`INSERT INTO apiKeys (id, key, name, isActive, createdAt, policyId) VALUES (?, ?, ?, 1, ?, ?)`,
		keyID, "sk-"+keyID, keyID, "2026-01-01T00:00:00Z", pol.ID); err != nil {
		t.Fatal(err)
	}
	return pol.ID
}

func TestModelAccess_PolicyReadFailureFailsClosed(t *testing.T) {
	_, repo, c := setupFailClosedTestDB(t)
	defer c()
	h := NewChatHandler(repo)
	policyID := seedPolicyKey(t, repo, "k-pol", []string{"gpt-4o"})
	key := &models.APIKey{ID: "k-pol", PolicyID: &policyID}
	if err := h.checkModelAccess(key, "gpt-4o"); err != nil {
		t.Fatalf("policy model must be allowed: %v", err)
	}
	if err := h.checkModelAccess(key, "claude-opus-4"); err == nil || !IsModelNotAllowed(err) {
		t.Fatalf("model outside policy must be denied, got %v", err)
	}
	if _, err := repo.RawDB().Exec(`ALTER TABLE policies DROP COLUMN model_access`); err != nil {
		t.Fatal(err)
	}
	if err := h.checkModelAccess(key, "gpt-4o"); err == nil || !IsPolicyUnavailable(err) {
		t.Fatalf("want ErrPolicyUnavailable on failed policy read, got %v", err)
	}
	// The by-id loader (capacity adapter) fails closed the same way.
	if patterns := h.allowedModelPatterns("k-pol"); len(patterns) != 1 || patterns[0] != SentinelDenyAll {
		t.Fatalf("want [%s] on failed policy read, got %v", SentinelDenyAll, patterns)
	}
}

func TestModelAccess_DanglingPolicyFailsClosed(t *testing.T) {
	_, repo, c := setupFailClosedTestDB(t)
	defer c()
	h := NewChatHandler(repo)
	policyID := seedPolicyKey(t, repo, "k-gone", []string{"gpt-4o"})
	if _, err := repo.RawDB().Exec(`DELETE FROM policies WHERE id = ?`, policyID); err != nil {
		t.Fatal(err)
	}
	key := &models.APIKey{ID: "k-gone", PolicyID: &policyID}
	if err := h.checkModelAccess(key, "gpt-4o"); err == nil || !IsPolicyUnavailable(err) {
		t.Fatalf("dangling policyId must fail closed, got %v", err)
	}
}

func TestModelAccess_NoPolicyIsUnrestricted(t *testing.T) {
	_, repo, c := setupFailClosedTestDB(t)
	defer c()
	h := NewChatHandler(repo)
	// No policyId and no stored row: no restriction (no-auth contexts).
	if err := h.checkModelAccess(&models.APIKey{ID: "k-none"}, "gpt-4o"); err != nil {
		t.Fatalf("key without policy must be unrestricted: %v", err)
	}
	// Stored row resolves through policyId even when the in-memory key
	// lacks it.
	seedPolicyKey(t, repo, "k-stored", []string{"gpt-4o"})
	if err := h.checkModelAccess(&models.APIKey{ID: "k-stored"}, "claude-opus-4"); err == nil || !IsModelNotAllowed(err) {
		t.Fatalf("stored policy must restrict, got %v", err)
	}
}

func TestModelAccess_ClosedDatabaseFailsClosed(t *testing.T) {
	_, repo, c := setupFailClosedTestDB(t)
	defer c()
	h := NewChatHandler(repo)
	policyID := seedPolicyKey(t, repo, "k-closed", []string{"gpt-4o"})
	repo.RawDB().Close()
	key := &models.APIKey{ID: "k-closed", PolicyID: &policyID}
	if err := h.checkModelAccess(key, "gpt-4o"); err == nil || !IsPolicyUnavailable(err) {
		t.Fatalf("want ErrPolicyUnavailable on closed database, got %v", err)
	}
}
