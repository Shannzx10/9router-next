package dashboard

import (
	"bytes"
	json "encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func policyReq(t *testing.T, router http.Handler, method, path string, body any) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.MarshalWrite(&buf, body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	out := map[string]any{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestPoliciesEndpoints(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)
	if _, err := repo.RawDB().Exec(`CREATE TABLE IF NOT EXISTS usageHistory (
		id INTEGER PRIMARY KEY AUTOINCREMENT, timestamp TEXT NOT NULL, provider TEXT,
		model TEXT, connectionId TEXT, apiKey TEXT, clientKey TEXT, endpoint TEXT,
		promptTokens INTEGER DEFAULT 0, completionTokens INTEGER DEFAULT 0,
		cost REAL, status TEXT, tokens TEXT, meta TEXT)`); err != nil {
		t.Fatal(err)
	}

	// Templates are listed first, flagged.
	req := httptest.NewRequest(http.MethodGet, "/api/policies", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list policies = %d: %s", rec.Code, rec.Body.String())
	}
	var list []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list) < 3 || list[0]["isTemplate"] != true {
		t.Fatalf("templates not first: %+v", list)
	}

	// Create + full update.
	code, created := policyReq(t, router, http.MethodPost, "/api/policies", map[string]any{
		"name": "Resale", "rateLimitRpm": 30, "expiryDays": 7,
		"modelAccess": []string{"gpt-*", "!gpt-4o"},
	})
	if code != http.StatusOK && code != http.StatusCreated {
		t.Fatalf("create policy = %d %+v", code, created)
	}
	id, _ := created["id"].(string)
	if id == "" || created["isTemplate"] != false {
		t.Fatalf("created = %+v", created)
	}
	code, updated := policyReq(t, router, http.MethodPut, "/api/policies/"+id, map[string]any{
		"name": "Resale v2", "rateLimitRpm": 45, "expiryDays": 7, "modelAccess": []string{"gpt-*"},
	})
	if code != http.StatusOK || updated["rateLimitRpm"] != float64(45) {
		t.Fatalf("update = %d %+v", code, updated)
	}

	// Template edit/delete are 409; duplicate to customize.
	if code, _ := policyReq(t, router, http.MethodPut, "/api/policies/template-unlimited",
		map[string]any{"name": "Hacked"}); code != http.StatusConflict {
		t.Errorf("template edit = %d, want 409", code)
	}
	if code, body := policyReq(t, router, http.MethodDelete, "/api/policies/template-unlimited", nil); code != http.StatusConflict {
		t.Errorf("template delete = %d %+v, want 409", code, body)
	}
	code, dup := policyReq(t, router, http.MethodPost, "/api/policies/template-buyer-chat/duplicate", map[string]any{})
	if code != http.StatusOK && code != http.StatusCreated {
		t.Fatalf("duplicate = %d %+v", code, dup)
	}
	if dup["isTemplate"] != false || dup["limitMicros"] != float64(10_000_000) {
		t.Errorf("dup = %+v", dup)
	}

	// Key creation requires a known policyId.
	if code, _ := policyReq(t, router, http.MethodPost, "/api/keys", map[string]any{"name": "no policy"}); code != http.StatusBadRequest {
		t.Errorf("create key without policyId = %d, want 400", code)
	}
	if code, _ := policyReq(t, router, http.MethodPost, "/api/keys",
		map[string]any{"name": "ghost", "policyId": "nope"}); code != http.StatusBadRequest {
		t.Errorf("create key unknown policyId = %d, want 400", code)
	}
	// Legacy per-key fields are rejected, never silently dropped.
	if code, _ := policyReq(t, router, http.MethodPost, "/api/keys",
		map[string]any{"name": "legacy", "policyId": id, "tokenQuota": 5}); code != http.StatusBadRequest {
		t.Errorf("create key with tokenQuota = %d, want 400", code)
	}

	// expiryDays applies when no absolute expiresAt is given.
	before := time.Now().UTC()
	code, key := policyReq(t, router, http.MethodPost, "/api/keys", map[string]any{"name": "buyer", "policyId": id})
	if code != http.StatusOK && code != http.StatusCreated {
		t.Fatalf("create key = %d %+v", code, key)
	}
	if key["policyId"] != id || key["policyName"] != "Resale v2" {
		t.Errorf("key policy fields = %+v", key)
	}
	expires, err := time.Parse(time.RFC3339, key["expiresAt"].(string))
	if err != nil {
		t.Fatalf("expiresAt %v: %v", key["expiresAt"], err)
	}
	if d := expires.Sub(before); d < 6*24*time.Hour || d > 8*24*time.Hour {
		t.Errorf("expiryDays not applied: expires in %v", d)
	}
	keyID, _ := key["id"].(string)

	// Delete in use: 409 with keyCount.
	code, body := policyReq(t, router, http.MethodDelete, "/api/policies/"+id, nil)
	if code != http.StatusConflict || body["keyCount"] != float64(1) {
		t.Errorf("delete in use = %d %+v, want 409 keyCount 1", code, body)
	}

	// Rename via PUT /keys/{id}; legacy fields rejected there too.
	if code, _ := policyReq(t, router, http.MethodPut, "/api/keys/"+keyID,
		map[string]any{"name": "renamed"}); code != http.StatusOK {
		t.Errorf("rename = %d", code)
	}
	if code, _ := policyReq(t, router, http.MethodPut, "/api/keys/"+keyID,
		map[string]any{"rateLimitRpm": 1}); code != http.StatusBadRequest {
		t.Errorf("legacy field on update = %d, want 400", code)
	}

	// Reassign to Unlimited, then the policy deletes cleanly.
	code, reassigned := policyReq(t, router, http.MethodPut, "/api/keys/"+keyID+"/policy",
		map[string]any{"policyId": "template-unlimited"})
	if code != http.StatusOK || reassigned["policyName"] != "Unlimited" {
		t.Fatalf("reassign = %d %+v", code, reassigned)
	}
	if code, _ := policyReq(t, router, http.MethodPut, "/api/keys/"+keyID+"/policy",
		map[string]any{"policyId": "ghost"}); code != http.StatusBadRequest {
		t.Errorf("reassign unknown = %d, want 400", code)
	}
	if code, _ := policyReq(t, router, http.MethodDelete, "/api/policies/"+id, nil); code != http.StatusOK {
		t.Errorf("delete unused = %d", code)
	}

	// Key list carries policyId/policyName; budget endpoint still answers.
	req = httptest.NewRequest(http.MethodGet, "/api/keys", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var keys []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &keys); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, k := range keys {
		if k["id"] == keyID {
			found = true
			if k["policyId"] != "template-unlimited" || k["policyName"] != "Unlimited" || k["name"] != "renamed" {
				t.Errorf("listed key = %+v", k)
			}
		}
	}
	if !found {
		t.Error("created key missing from list")
	}
	if code, _ := policyReq(t, router, http.MethodGet, "/api/keys/"+keyID+"/budget", nil); code != http.StatusOK {
		t.Errorf("budget = %d, want 200", code)
	}
	if code, _ := policyReq(t, router, http.MethodPost, "/api/keys/"+keyID+"/reset-quota", nil); code != http.StatusOK {
		t.Errorf("reset-quota = %d, want 200", code)
	}
	// Model access write through a key is a 409 naming the policy.
	code, body = policyReq(t, router, http.MethodPut, "/api/keys/"+keyID+"/models",
		map[string]any{"models": []string{"gpt-4o"}})
	if code != http.StatusConflict || body["policyId"] != "template-unlimited" {
		t.Errorf("put models = %d %+v, want 409 with policyId", code, body)
	}
}

// doJSON issues one JSON request through the router.
func doJSON(t *testing.T, router http.Handler, method, path string, body io.Reader) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}
