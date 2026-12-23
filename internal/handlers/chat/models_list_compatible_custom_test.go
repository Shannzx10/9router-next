package chat

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"9router/proxy/internal/db"
)

// A compatible node that carries operator-registered custom models must list
// only those models in /v1/models. Fetching its /models feed anyway buried the
// curated "Available Models" list under every model the endpoint advertises —
// the Playground picker shows only the custom rows, so the Models page (which
// reads /v1/models) did too.
func TestHandleModels_CompatibleNodeWithCustomModelsListsOnlyCustomRows(t *testing.T) {
	database, cleanup := setupChatTestDB(t)
	defer cleanup()
	for _, scope := range []string{"providerConnections", "disabledModels", "customModels", "modelAliases"} {
		if scope == "providerConnections" {
			if _, err := database.Exec(`DELETE FROM providerConnections`); err != nil {
				t.Fatalf("clear connections: %v", err)
			}
			continue
		}
		if _, err := database.Exec(`DELETE FROM kv WHERE scope = ?`, scope); err != nil {
			t.Fatalf("clear %s: %v", scope, err)
		}
	}
	var upstreamCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		upstreamCalls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"configured-1"},{"id":"live-only-model"}]}`))
	}))
	defer srv.Close()
	const (
		nodeID = "openai-compatible-chat-curated"
		prefix = "curated"
	)
	if _, err := database.Exec(
		`INSERT INTO providerNodes (id, type, name, data, createdAt, updatedAt) VALUES (?, 'openai-compatible', 'Novita AI', ?, '2026-12-22T00:00:00Z', '2026-12-22T00:00:00Z')`,
		nodeID, `{"prefix":"`+prefix+`","apiType":"openai-compatible","baseUrl":"`+srv.URL+`"}`,
	); err != nil {
		t.Fatalf("seed providerNode: %v", err)
	}
	// Six curated rows on the node — only these should be published.
	for _, id := range []string{"configured-1", "configured-2", "configured-3", "configured-4", "configured-5", "configured-6"} {
		if _, err := database.Exec(
			`INSERT INTO kv (scope, key, value) VALUES ('customModels', ?, ?)`,
			nodeID+"|"+id+"|llm",
			`{"providerAlias":"`+nodeID+`","id":"`+id+`","type":"llm","name":"`+id+`"}`,
		); err != nil {
			t.Fatalf("seed customModels %s: %v", id, err)
		}
	}
	if _, err := database.Exec(
		`INSERT INTO providerConnections (id, provider, authType, name, priority, isActive, data, createdAt, updatedAt) VALUES
		 ('conn-curated', ?, 'api-key', 'Novita AI', 1, 1, ?, '2026-12-22T00:00:00Z', '2026-12-22T00:00:00Z')`,
		nodeID, `{"apiKey":"sk-test","prefix":"`+prefix+`"}`,
	); err != nil {
		t.Fatalf("seed connection: %v", err)
	}
	h := NewChatHandler(db.NewRepo(database))
	ids := modelsIDs(t, h)
	curated := make([]string, 0, 6)
	for _, id := range ids {
		if len(id) > len(prefix)+1 && id[:len(prefix)+1] == prefix+"/" {
			curated = append(curated, id)
		}
	}
	if len(curated) != 6 {
		t.Fatalf("curated models = %v, want exactly the 6 operator rows (all ids %v)", curated, ids)
	}
	for _, want := range []string{prefix + "/configured-1", prefix + "/configured-6"} {
		if !containsID(ids, want) {
			t.Errorf("missing curated model %q in %v", want, ids)
		}
	}
	if containsID(ids, prefix+"/live-only-model") {
		t.Errorf("live-only model leaked into the curated list: %v", ids)
	}
	if got := upstreamCalls.Load(); got != 0 {
		t.Errorf("upstream /models calls = %d, want 0 when custom models curate the node", got)
	}
}

// A compatible node with no custom rows still discovers its models from the
// endpoint's live feed, so the curation gate does not break fresh nodes.
func TestHandleModels_CompatibleNodeWithoutCustomModelsStillFetchesLiveFeed(t *testing.T) {
	database, cleanup := setupChatTestDB(t)
	defer cleanup()
	resetLiveCatalog(t)
	for _, scope := range []string{"providerConnections", "customModels", "disabledModels"} {
		if scope == "providerConnections" {
			if _, err := database.Exec(`DELETE FROM providerConnections`); err != nil {
				t.Fatalf("clear connections: %v", err)
			}
			continue
		}
		if _, err := database.Exec(`DELETE FROM kv WHERE scope = ?`, scope); err != nil {
			t.Fatalf("clear %s: %v", scope, err)
		}
	}
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"live-a"},{"id":"live-b"}]}`))
	}))
	defer srv.Close()
	const (
		nodeID = "openai-compatible-chat-fresh"
		prefix = "fresh"
	)
	if _, err := database.Exec(
		`INSERT INTO providerNodes (id, type, name, data, createdAt, updatedAt) VALUES (?, 'openai-compatible', 'Fresh', ?, '2026-12-22T00:00:00Z', '2026-12-22T00:00:00Z')`,
		nodeID, `{"prefix":"`+prefix+`","apiType":"openai-compatible","baseUrl":"`+srv.URL+`"}`,
	); err != nil {
		t.Fatalf("seed providerNode: %v", err)
	}
	if _, err := database.Exec(
		`INSERT INTO providerConnections (id, provider, authType, name, priority, isActive, data, createdAt, updatedAt) VALUES
		 ('conn-fresh', ?, 'api-key', 'Fresh', 1, 1, ?, '2026-12-22T00:00:00Z', '2026-12-22T00:00:00Z')`,
		nodeID, `{"apiKey":"sk-test","prefix":"`+prefix+`"}`,
	); err != nil {
		t.Fatalf("seed connection: %v", err)
	}
	h := NewChatHandler(db.NewRepo(database))
	ids := modelsIDs(t, h)
	if !containsID(ids, prefix+"/live-a") || !containsID(ids, prefix+"/live-b") {
		t.Errorf("fresh compatible node must publish live feed models, got %v", ids)
	}
	if calls.Load() == 0 {
		t.Error("fresh compatible node did not fetch its live /models feed")
	}
}
