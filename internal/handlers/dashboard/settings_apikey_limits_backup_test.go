package dashboard

import (
	"bytes"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"testing"

	"9router/proxy/internal/auth"
)

// TestBackupPreservesApiKeyLimits proves a database backup carries every
// per-key governance column — the per-window rates and the two this change
// added — through export and import. A backup that dropped them would restore
// every key as unrestricted, silently opening the throttle the operator set.
func TestBackupPreservesApiKeyLimits(t *testing.T) {
	authTestEnv(t)
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()

	if err := repo.CreateApiKey("bk1", "sk-backup-abcdefghijklmnop", "backup key", "m"); err != nil {
		t.Fatalf("CreateApiKey: %v", err)
	}
	if err := repo.SetApiKeyRateLimit("bk1", 120, 250000, 8); err != nil {
		t.Fatalf("SetApiKeyRateLimit: %v", err)
	}
	if err := repo.SetApiKeyBudget("bk1", 9000000, 45000); err != nil {
		t.Fatalf("SetApiKeyBudget: %v", err)
	}

	router := setupTestRouter(repo)

	// Export.
	req := httptest.NewRequest(http.MethodGet, "/api/settings/database", nil)
	req.Header.Set(cliTokenHeader, auth.CLIToken())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("export failed: %d %s", rec.Code, rec.Body.String())
	}
	exported := rec.Body.Bytes()

	// Wipe the key, then restore the backup.
	if _, err := repo.RawDB().Exec(`DELETE FROM apiKeys`); err != nil {
		t.Fatalf("wipe failed: %v", err)
	}
	req = httptest.NewRequest(http.MethodPost, "/api/settings/database", bytes.NewReader(exported))
	req.Header.Set(cliTokenHeader, auth.CLIToken())
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("import failed: %d %s", rec.Code, rec.Body.String())
	}

	restored, err := repo.GetApiKeyByID("bk1")
	if err != nil || restored == nil {
		t.Fatalf("GetApiKeyByID: %v", err)
	}
	// The governance values live on the restored policy.
	pol, err := repo.GetPolicyForKeyID("bk1")
	if err != nil {
		t.Fatal(err)
	}
	if pol.RateLimitRPM != 120 || pol.RateLimitTPM != 250000 || pol.RateLimitConcurrency != 8 ||
		pol.TokenQuota != 9000000 || pol.QueueTimeoutMs != 45000 {
		t.Errorf("restored policy = %+v, want 120/250000/8/9000000/45000", pol)
	}
}

// TestBackupExportIncludesApiKeyLimitKeys guards the export shape directly: the
// columns must be present in each exported apiKeys row, not merely derivable.
func TestBackupExportIncludesApiKeyLimitKeys(t *testing.T) {
	authTestEnv(t)
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()

	if err := repo.CreateApiKey("bk2", "sk-export-abcdefghijklmnop", "export key", "m"); err != nil {
		t.Fatalf("CreateApiKey: %v", err)
	}
	if err := repo.SetApiKeyBudget("bk2", 777, 1234); err != nil {
		t.Fatalf("SetApiKeyBudget: %v", err)
	}

	router := setupTestRouter(repo)
	req := httptest.NewRequest(http.MethodGet, "/api/settings/database", nil)
	req.Header.Set(cliTokenHeader, auth.CLIToken())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("export failed: %d %s", rec.Code, rec.Body.String())
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal export: %v", err)
	}
	rows, _ := payload["apiKeys"].([]any)
	if len(rows) != 1 {
		t.Fatalf("exported %d api keys, want 1", len(rows))
	}
	row, _ := rows[0].(map[string]any)
	for _, key := range []string{"tokenQuota", "queueTimeoutMs", "rateLimitRPM", "rateLimitTPM", "rateLimitConcurrency", "policyId"} {
		if _, ok := row[key]; !ok {
			t.Errorf("exported api key is missing %q", key)
		}
	}
	if policies, _ := payload["policies"].([]any); len(policies) == 0 {
		t.Error("export carries no policies")
	}
}

// TestBackupPreservesApiKeyPeriodBudget proves the F-2 budget columns survive a
// backup round-trip. Without them in the export/import column lists, a restore
// would bring every key back with its ceiling silently cleared — the same
// "disaster recovery opens the throttle" failure the rate-limit columns above
// were guarded against.
func TestBackupPreservesApiKeyPeriodBudget(t *testing.T) {
	authTestEnv(t)
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	if err := repo.CreateApiKey("bk3", "sk-budget-backup-abcdefgh", "budget backup key", "m"); err != nil {
		t.Fatalf("CreateApiKey: %v", err)
	}
	if err := repo.SetApiKeyPeriodBudget("bk3", 5_000_000, 1_000_000, "weekly", 75, true); err != nil {
		t.Fatalf("SetApiKeyPeriodBudget: %v", err)
	}
	router := setupTestRouter(repo)
	// Export.
	req := httptest.NewRequest(http.MethodGet, "/api/settings/database", nil)
	req.Header.Set(cliTokenHeader, auth.CLIToken())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("export failed: %d %s", rec.Code, rec.Body.String())
	}
	exported := rec.Body.Bytes()
	// The columns must be present in the payload, not merely derivable.
	var payload map[string]any
	if err := json.Unmarshal(exported, &payload); err != nil {
		t.Fatalf("unmarshal export: %v", err)
	}
	rows, _ := payload["apiKeys"].([]any)
	if len(rows) != 1 {
		t.Fatalf("exported %d api keys, want 1", len(rows))
	}
	row, _ := rows[0].(map[string]any)
	for _, key := range []string{"limitMicros", "limitTokens", "budgetPeriod", "alertPct", "hardCutoff"} {
		if _, ok := row[key]; !ok {
			t.Errorf("exported api key is missing %q", key)
		}
	}
	// Wipe, then restore.
	if _, err := repo.RawDB().Exec(`DELETE FROM apiKeys`); err != nil {
		t.Fatalf("wipe failed: %v", err)
	}
	req = httptest.NewRequest(http.MethodPost, "/api/settings/database", bytes.NewReader(exported))
	req.Header.Set(cliTokenHeader, auth.CLIToken())
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("import failed: %d %s", rec.Code, rec.Body.String())
	}
	restored, err := repo.GetApiKeyByID("bk3")
	if err != nil || restored == nil {
		t.Fatalf("GetApiKeyByID after restore: %v", err)
	}
	pol, err := repo.GetPolicyForKeyID("bk3")
	if err != nil {
		t.Fatal(err)
	}
	if pol.LimitMicros != 5_000_000 || pol.LimitTokens != 1_000_000 {
		t.Errorf("restored policy limits = %d/%d, want 5000000/1000000", pol.LimitMicros, pol.LimitTokens)
	}
	if pol.BudgetPeriod != "weekly" || pol.AlertPct != 75 || !pol.HardCutoff {
		t.Errorf("restored policy budget = %q/%d/%v, want weekly/75/true",
			pol.BudgetPeriod, pol.AlertPct, pol.HardCutoff)
	}
}

// TestOldBackupImportMaterializesPolicies: a pre-policy backup (no
// policies array, no policyId, limits in key columns + allowedModels)
// restores with a materialized policy per key, deduped, and templates
// re-seeded.
func TestOldBackupImportMaterializesPolicies(t *testing.T) {
	authTestEnv(t)
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	old := map[string]any{
		"apiKeys": []any{
			map[string]any{
				"id": "old1", "key": "sk-old1", "name": "Old One", "isActive": true,
				"createdAt": "2026-01-01T00:00:00Z", "rateLimitRPM": 30,
				"tokenQuota": 1000, "allowedModels": []any{"gpt-4o"},
			},
			map[string]any{
				"id": "old2", "key": "sk-old2", "name": "Old Two", "isActive": true,
				"createdAt": "2026-01-01T00:00:00Z", "rateLimitRPM": 30,
				"tokenQuota": 1000, "allowedModels": []any{"gpt-4o"},
			},
			map[string]any{
				"id": "old3", "key": "sk-old3", "name": "Old Zero", "isActive": true,
				"createdAt": "2026-01-01T00:00:00Z",
			},
		},
	}
	raw, _ := json.Marshal(old)
	req := httptest.NewRequest(http.MethodPost, "/api/settings/database", bytes.NewReader(raw))
	req.Header.Set(cliTokenHeader, auth.CLIToken())
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("old import = %d %s", rec.Code, rec.Body.String())
	}
	p1, err := repo.GetPolicyForKeyID("old1")
	if err != nil {
		t.Fatal(err)
	}
	if p1.RateLimitRPM != 30 || p1.TokenQuota != 1000 || len(p1.ModelAccess) != 1 || p1.ModelAccess[0] != "gpt-4o" {
		t.Errorf("materialized policy = %+v", p1)
	}
	p2, _ := repo.GetPolicyForKeyID("old2")
	if p2.ID != p1.ID {
		t.Errorf("identical old keys not deduped: %s vs %s", p1.ID, p2.ID)
	}
	p3, _ := repo.GetPolicyForKeyID("old3")
	if p3.ID != "template-unlimited" {
		t.Errorf("zero old key policy = %s, want template-unlimited", p3.ID)
	}
	if _, err := repo.GetPolicy("template-buyer-chat"); err != nil {
		t.Errorf("templates not re-seeded: %v", err)
	}
}
