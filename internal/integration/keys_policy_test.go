//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
)

// policyRow is the governance slice of one GET /api/keys row.
type policyRow struct {
	ID            string `json:"id"`
	PolicyID      string `json:"policyId"`
	PolicyName    string `json:"policyName"`
	RateLimitRpm  int    `json:"rateLimitRpm"`
	RateLimitTpm  int    `json:"rateLimitTpm"`
	RateLimitConc int    `json:"rateLimitConcurrency"`
	ExpiresAt     string `json:"expiresAt"`
	Metadata      string `json:"metadata"`
}

type allowlist struct {
	ID     string   `json:"id"`
	Models []string `json:"models"`
}

func getAllowlist(t *testing.T, env *Env, id string) allowlist {
	t.Helper()
	res := env.Get(t, "/api/keys/"+id+"/models")
	if res.Status != http.StatusOK {
		t.Fatalf("GET allowlist = %d (body: %s)", res.Status, truncate(res.Body))
	}
	var out allowlist
	res.Decode(t, &out)
	return out
}

func policyOf(t *testing.T, env *Env, id string) policyRow {
	t.Helper()
	res := env.Get(t, "/api/keys")
	if res.Status != http.StatusOK {
		t.Fatalf("GET /api/keys = %d (body: %s)", res.Status, truncate(res.Body))
	}
	var rows []policyRow
	res.Decode(t, &rows)
	row, ok := lo.Find(rows, func(r policyRow) bool { return r.ID == id })
	if !ok {
		t.Fatalf("api key %s is not in the list %+v", id, rows)
	}
	return row
}

func createPolicy(t *testing.T, env *Env, body map[string]any) string {
	t.Helper()
	res := env.Post(t, "/api/policies", body)
	if res.Status != http.StatusOK && res.Status != http.StatusCreated {
		t.Fatalf("POST /api/policies = %d (body: %s)", res.Status, truncate(res.Body))
	}
	var pol struct {
		ID string `json:"id"`
	}
	res.Decode(t, &pol)
	if pol.ID == "" {
		t.Fatal("policy create returned no id")
	}
	return pol.ID
}

// TestKeyPolicyRoundTrip: governance lives on the policy, key fields
// (expiry, metadata) on the key; both read back through the list.
func TestKeyPolicyRoundTrip(t *testing.T) {
	env := newEnv(t)
	policyID := createPolicy(t, env, map[string]any{
		"name": "roundtrip", "rateLimitRpm": 30, "rateLimitTpm": 1500,
		"rateLimitConcurrency": 4,
	})
	create := env.Post(t, "/api/keys", map[string]any{
		"name": "policy-roundtrip", "key": "sk-policy-216", "policyId": policyID,
	})
	if create.Status != http.StatusOK {
		t.Fatalf("create key = %d (body: %s)", create.Status, truncate(create.Body))
	}
	var made struct {
		ID string `json:"id"`
	}
	create.Decode(t, &made)

	metadata := `{"customerId":"acme","priceCents":5000}`
	put := env.Put(t, "/api/keys/"+made.ID, map[string]any{
		"expiresAt": "2030-01-02T03:04:05Z",
		"metadata":  metadata,
	})
	if put.Status != http.StatusOK {
		t.Fatalf("PUT key = %d (body: %s)", put.Status, truncate(put.Body))
	}
	// Legacy governance fields on the key are refused, not dropped.
	if bad := env.Put(t, "/api/keys/"+made.ID, map[string]any{"rateLimitRpm": 99}); bad.Status != http.StatusBadRequest {
		t.Errorf("PUT legacy rateLimitRpm = %d, want 400", bad.Status)
	}

	got := policyOf(t, env, made.ID)
	switch {
	case got.PolicyID != policyID || got.PolicyName != "roundtrip":
		t.Errorf("policy = %s/%s", got.PolicyID, got.PolicyName)
	case got.RateLimitRpm != 30:
		t.Errorf("rateLimitRpm = %d, want 30", got.RateLimitRpm)
	case got.RateLimitTpm != 1500:
		t.Errorf("rateLimitTpm = %d, want 1500", got.RateLimitTpm)
	case got.RateLimitConc != 4:
		t.Errorf("rateLimitConcurrency = %d, want 4", got.RateLimitConc)
	case got.ExpiresAt != "2030-01-02T03:04:05Z":
		t.Errorf("expiresAt = %q", got.ExpiresAt)
	case got.Metadata != metadata:
		t.Errorf("metadata = %q, want %q", got.Metadata, metadata)
	}
}

func TestKeyModelAllowlistRoundTrip(t *testing.T) {
	env := newEnv(t)
	policyID := createPolicy(t, env, map[string]any{
		"name": "allowlist", "modelAccess": []string{"e2e/allowed-*", "gpt-4o"},
	})
	create := env.Post(t, "/api/keys", map[string]any{
		"name": "allowlist", "key": "<redacted>", "policyId": policyID,
	})
	var made struct {
		ID string `json:"id"`
	}
	create.Decode(t, &made)

	// Per-key model writes are refused with the policy named.
	if set := env.Put(t, "/api/keys/"+made.ID+"/models", map[string]any{
		"models": []string{"other"},
	}); set.Status != http.StatusConflict {
		t.Errorf("PUT models = %d, want 409", set.Status)
	}
	got := getAllowlist(t, env, made.ID)
	want := []string{"e2e/allowed-*", "gpt-4o"}
	if len(got.Models) != len(want) {
		t.Fatalf("allowlist = %v, want %v", got.Models, want)
	}
	for _, pattern := range want {
		if !lo.Contains(got.Models, pattern) {
			t.Errorf("allowlist %v is missing %q", got.Models, pattern)
		}
	}
}

// TestKeyPolicySavePreservesAllowlist: a metadata-only key write leaves
// the policy (and its allowlist) intact.
func TestKeyPolicySavePreservesAllowlist(t *testing.T) {
	env := newEnv(t)
	policyID := createPolicy(t, env, map[string]any{
		"name": "preserve", "rateLimitRpm": 60, "modelAccess": []string{"claude/*"},
	})
	create := env.Post(t, "/api/keys", map[string]any{
		"name": "preserve", "key": "sk-preserve-216", "policyId": policyID,
	})
	var made struct {
		ID string `json:"id"`
	}
	create.Decode(t, &made)

	if put := env.Put(t, "/api/keys/"+made.ID, map[string]any{
		"metadata": `{"customerId":"acme"}`,
	}); put.Status != http.StatusOK {
		t.Fatalf("PUT key = %d (body: %s)", put.Status, truncate(put.Body))
	}
	got := getAllowlist(t, env, made.ID)
	if !lo.Contains(got.Models, "claude/*") {
		t.Errorf("allowlist = %v, want claude/* preserved", got.Models)
	}
	if rpm := policyOf(t, env, made.ID).RateLimitRpm; rpm != 60 {
		t.Errorf("rateLimitRpm = %d, want 60", rpm)
	}
}

// assignPolicyWith creates a policy from fields and assigns it to the key,
// returning the policy id. It is how integration tests set governance now.
func assignPolicyWith(t *testing.T, env *Env, keyID string, fields map[string]any) string {
	t.Helper()
	if _, ok := fields["name"]; !ok {
		fields["name"] = "policy-" + keyID
	}
	policyID := createPolicy(t, env, fields)
	res := env.Put(t, "/api/keys/"+keyID+"/policy", map[string]any{"policyId": policyID})
	if res.Status != http.StatusOK {
		t.Fatalf("assign policy = %d (body: %s)", res.Status, truncate(res.Body))
	}
	return policyID
}
