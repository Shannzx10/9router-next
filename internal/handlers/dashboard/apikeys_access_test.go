package dashboard

import (
	"bytes"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"testing"

	"9router/proxy/internal/db"
)

// Model access lives on the policy. These tests pin: a legacy per-key
// access write is refused (400) and changes nothing, a policy read failure
// never reports unrestricted, and both surfaces report the policy's access.

func TestKeyAccessWriteRefused(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := repo.UpdateSettingsRaw(map[string]any{"requireLogin": false}); err != nil {
		t.Fatal(err)
	}
	router := setupTestRouter(repo)
	pol, err := repo.CreatePolicy(db.Policy{Name: "seed", ModelAccess: []string{"gpt-4o"}})
	if err != nil {
		t.Fatal(err)
	}
	id, _ := createTestKey(t, router, "pattern-syntax")
	if err := repo.SetApiKeyPolicy(id, pol.ID); err != nil {
		t.Fatal(err)
	}
	for _, body := range []map[string]any{
		{"access": map[string]any{"restricted": true, "allow": []any{"*"}}},
		{"allowedModels": []string{"*"}},
		{"planId": "pro"},
	} {
		raw, _ := json.Marshal(body)
		rec := doJSON(t, router, http.MethodPut, "/api/keys/"+id, bytes.NewReader(raw))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("PUT %v = %d, want 400", body, rec.Code)
		}
	}
	if got := keyAccessOf(t, router, id); !got.Restricted || !sameSet(got.Allow, []string{"gpt-4o"}) {
		t.Errorf("access after refused writes = %+v, want restricted gpt-4o", got)
	}
}

func TestKeyAccessReadFailureIsNotUnrestricted(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := repo.UpdateSettingsRaw(map[string]any{"requireLogin": false}); err != nil {
		t.Fatal(err)
	}
	router := setupTestRouter(repo)
	createTestKey(t, router, "read-failure")
	if _, err := repo.RawDB().Exec(`DROP TABLE policies`); err != nil {
		t.Fatal(err)
	}
	row := listKeys(t, router)
	access, ok := row["access"].(map[string]any)
	if !ok {
		t.Fatalf("access missing: %v", row["access"])
	}
	if restricted, _ := access["restricted"].(bool); !restricted {
		t.Error("access.restricted = false after failed policy read")
	}
	if allow, _ := access["allow"].([]any); len(allow) != 0 {
		t.Errorf("access.allow = %v, want empty", allow)
	}
}

func TestKeyAccessReportsPolicy(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := repo.UpdateSettingsRaw(map[string]any{"requireLogin": false}); err != nil {
		t.Fatal(err)
	}
	router := setupTestRouter(repo)
	pol, err := repo.CreatePolicy(db.Policy{
		Name: "union", ModelAccess: []string{"gpt-4o", "cc/claude-opus-5"},
	})
	if err != nil {
		t.Fatal(err)
	}
	id, _ := createTestKey(t, router, "policy-access")
	if err := repo.SetApiKeyPolicy(id, pol.ID); err != nil {
		t.Fatal(err)
	}
	models := getKeyModels(t, router, id)
	if !models.Access.Restricted || !sameSet(models.Access.Allow, pol.ModelAccess) {
		t.Errorf("access = %+v, want policy patterns", models.Access)
	}
	if !sameSet(models.Models, pol.ModelAccess) {
		t.Errorf("models = %v, want policy patterns", models.Models)
	}
	row := listKeys(t, router)
	if row["policyId"] != pol.ID || row["policyName"] != "union" {
		t.Errorf("list policy fields = %v/%v", row["policyId"], row["policyName"])
	}
}

func TestKeyAccessGlobPolicyIsNotEmpty(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := repo.UpdateSettingsRaw(map[string]any{"requireLogin": false}); err != nil {
		t.Fatal(err)
	}
	router := setupTestRouter(repo)
	pol, err := repo.CreatePolicy(db.Policy{Name: "glob", ModelAccess: []string{"gpt-4o", "*"}})
	if err != nil {
		t.Fatal(err)
	}
	id, _ := createTestKey(t, router, "policy-glob")
	if err := repo.SetApiKeyPolicy(id, pol.ID); err != nil {
		t.Fatal(err)
	}
	got := keyAccessOf(t, router, id)
	if !got.Restricted || len(got.Allow) != 0 {
		t.Errorf("access = %+v, want restricted with empty allow (glob not expressible)", got)
	}
}

type keyAccessShape struct {
	Restricted bool     `json:"restricted"`
	Allow      []string `json:"allow"`
}

type keyModelsShape struct {
	Models []string
	Access keyAccessShape
}

func keyAccessOf(t *testing.T, router http.Handler, id string) keyAccessShape {
	t.Helper()
	return getKeyModels(t, router, id).Access
}

func getKeyModels(t *testing.T, router http.Handler, id string) keyModelsShape {
	t.Helper()
	rec := doJSON(t, router, http.MethodGet, "/api/keys/"+id+"/models", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET models = %d: %s", rec.Code, rec.Body.String())
	}
	var raw struct {
		Models []string       `json:"models"`
		Access keyAccessShape `json:"access"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	return keyModelsShape{Models: raw.Models, Access: raw.Access}
}

func sameSet(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	seen := make(map[string]bool, len(got))
	for _, v := range got {
		seen[v] = true
	}
	for _, w := range want {
		if !seen[w] {
			return false
		}
	}
	return true
}

var _ = httptest.NewRequest
