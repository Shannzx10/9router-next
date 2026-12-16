package dashboard

import (
	"context"
	json "encoding/json/v2"
	"errors"
	"net/http"
	"strings"
	"testing"

	"9router/proxy/internal/db"
)

type modelAssignmentResponse struct {
	Provider   string              `json:"provider"`
	Assigned   map[string][]string `json:"assigned"`
	Unresolved []string            `json:"unresolved"`
}

func storedEnabledModels(t *testing.T, repo *db.Repo, connID string) []string {
	t.Helper()
	conn, err := repo.GetProviderConnectionByID(connID)
	if err != nil || conn == nil {
		t.Fatalf("reload %s: conn=%v err=%v", connID, conn, err)
	}
	var blob struct {
		ProviderSpecificData struct {
			EnabledModels []string       `json:"enabledModels"`
			TokenStock    map[string]any `json:"tokenStock"`
		} `json:"providerSpecificData"`
	}
	if err := json.Unmarshal([]byte(conn.Data), &blob); err != nil {
		t.Fatalf("unmarshal stored data for %s: %v", connID, err)
	}
	return blob.ProviderSpecificData.EnabledModels
}

func TestAssignPerKeyModels(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := db.EnsureCoreSchema(repo.RawDB()); err != nil {
		t.Fatalf("EnsureCoreSchema: %v", err)
	}
	router := setupTestRouter(repo)

	// The live regression: a legacy GLM key renamed "HG 1" — no pin, name
	// no longer matches, token stock recorded. Discovery must prove GLM
	// from the key's own /models answer and persist the pin.
	seed := func(id, name, data string) {
		t.Helper()
		if err := repo.CreateProviderConnectionFull(context.Background(), id, "hoonify", "apikey", name, nil, data); err != nil {
			t.Fatalf("create %s: %v", id, err)
		}
	}
	seed("conn-hg1", "HG 1", `{"apiKey":"sk-glm","providerSpecificData":{"tokenStock":{"input":2000000,"output":1000000,"cache":15000000,"baselineAt":"2026-12-15T08:22:00Z","baselineUsage":{"input":0,"output":0,"cache":0}}}}`)
	seed("conn-qwen", "Qwen3.6-27B", `{"apiKey":"sk-qwen"}`)
	seed("conn-pinned", "anything", `{"apiKey":"sk-pinned","providerSpecificData":{"enabledModels":["google/gemma-4-31b-it"]}}`)
	seed("conn-unknown", "mystery", `{"apiKey":"sk-unknown"}`)

	origProbe := validateProbeDo
	defer func() { validateProbeDo = origProbe }()
	probed := map[string]int{}
	validateProbeDo = func(ctx context.Context, method, rawURL string, headers map[string]string, body []byte) (int, []byte, error) {
		auth := headers["Authorization"]
		probed[auth]++
		switch auth {
		case "Bearer sk-glm":
			return http.StatusOK, []byte(`{"data":[{"id":"zai-org/GLM-5.3"}]}`), nil
		case "Bearer sk-unknown":
			return http.StatusOK, []byte(`{"data":[{"id":"some/other-model"}]}`), nil
		default:
			// Qwen discovery is down: the legacy name match must cover it.
			return 0, nil, errors.New("upstream unreachable")
		}
	}

	rec := tokenStockRequest(t, router, http.MethodPost, "/api/connections/model-assignment?provider=hoonify", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("POST model-assignment expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp modelAssignmentResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v (%s)", err, rec.Body.String())
	}
	if got := resp.Assigned["conn-hg1"]; len(got) != 1 || got[0] != "zai-org/GLM-5.3" {
		t.Errorf("HG 1 assigned = %v, want [zai-org/GLM-5.3]", got)
	}
	if got := resp.Assigned["conn-qwen"]; len(got) != 1 || got[0] != "Qwen/Qwen3.6-27B" {
		t.Errorf("Qwen assigned = %v, want [Qwen/Qwen3.6-27B] via name fallback", got)
	}
	// The pinned key carries the pre-correction lowercase id: Hoonify ids
	// are case-sensitive, so the pin is rewritten to catalog case
	// (google/gemma-4-31B-it) without probing upstream.
	if got := resp.Assigned["conn-pinned"]; len(got) != 1 || got[0] != "google/gemma-4-31B-it" {
		t.Errorf("case-drifted pin assigned = %v, want [google/gemma-4-31B-it]", got)
	}
	if got := storedEnabledModels(t, repo, "conn-pinned"); len(got) != 1 || got[0] != "google/gemma-4-31B-it" {
		t.Errorf("stored pin for conn-pinned = %v, want [google/gemma-4-31B-it]", got)
	}
	if probed["Bearer sk-pinned"] != 0 {
		t.Errorf("already-pinned connection must not be probed, probed %d times", probed["Bearer sk-pinned"])
	}
	if len(resp.Unresolved) != 1 || resp.Unresolved[0] != "conn-unknown" {
		t.Errorf("unresolved = %v, want [conn-unknown]", resp.Unresolved)
	}

	// Pins persisted; the rename and the token stock survive the write.
	if got := storedEnabledModels(t, repo, "conn-hg1"); len(got) != 1 || got[0] != "zai-org/GLM-5.3" {
		t.Errorf("stored pin for HG 1 = %v, want [zai-org/GLM-5.3]", got)
	}
	conn, err := repo.GetProviderConnectionByID("conn-hg1")
	if err != nil || conn == nil {
		t.Fatalf("reload HG 1: conn=%v err=%v", conn, err)
	}
	if conn.Name == nil || *conn.Name != "HG 1" {
		t.Errorf("name changed by assignment: %v", conn.Name)
	}
	if !strings.Contains(conn.Data, `"tokenStock"`) {
		t.Errorf("tokenStock lost in pin write: %s", conn.Data)
	}
	if got := storedEnabledModels(t, repo, "conn-qwen"); len(got) != 1 || got[0] != "Qwen/Qwen3.6-27B" {
		t.Errorf("stored pin for Qwen = %v, want [Qwen/Qwen3.6-27B]", got)
	}

	// Idempotent: a second call assigns nothing new.
	rec = tokenStockRequest(t, router, http.MethodPost, "/api/connections/model-assignment?provider=hoonify", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("second POST expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	resp = modelAssignmentResponse{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal second response: %v", err)
	}
	if len(resp.Assigned) != 0 {
		t.Errorf("second call assigned = %v, want none", resp.Assigned)
	}
}

func TestAssignPerKeyModelsRejectsNonPerKeyProvider(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if err := db.EnsureCoreSchema(repo.RawDB()); err != nil {
		t.Fatalf("EnsureCoreSchema: %v", err)
	}
	router := setupTestRouter(repo)
	rec := tokenStockRequest(t, router, http.MethodPost, "/api/connections/model-assignment?provider=openai", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("non-per-key provider expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
}
