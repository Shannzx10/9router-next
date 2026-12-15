package chat

import (
	"context"
	"database/sql"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"9router/proxy/internal/db"
	"9router/proxy/internal/models"
)

// Hoonify is a per-key provider: one connection per subscription key, each
// key serving exactly one model. These tests stand up a fake Hoonify whose
// /v1/models answer depends on the bearer key, exactly like the real one,
// and pin the three behaviours the feature exists for: routing only ever
// picks the key that serves the model, /v1/models publishes the union across
// keys, and a model no key serves is refused before any upstream call.

const (
	hoonifyGLMModel  = "zai-org/GLM-5.3"
	hoonifyQwenModel = "Qwen/Qwen3.6-27B"
)

// hoonifyFakeUpstream answers GET /v1/models per bearer key: key-glm serves
// only the GLM model, key-qwen only the Qwen model, anything else 401s.
func hoonifyFakeUpstream(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		var model string
		switch r.Header.Get("Authorization") {
		case "Bearer key-glm":
			model = hoonifyGLMModel
		case "Bearer key-qwen":
			model = hoonifyQwenModel
		default:
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"` + model + `","context_length":1000000}]}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// seedHoonifyConn inserts one hoonify connection whose key is apiKey, aimed
// at the fake upstream so live discovery reads that key's catalogue.
func seedHoonifyConn(t *testing.T, database *sql.DB, srv *httptest.Server, id, apiKey string, priority int) {
	t.Helper()
	blob, _ := json.Marshal(map[string]any{
		"apiKey":  apiKey,
		"baseUrl": srv.URL + "/v1/chat/completions",
	})
	if _, err := database.Exec(`INSERT INTO providerConnections
		(id, provider, authType, name, priority, isActive, data, createdAt, updatedAt)
		VALUES (?, 'hoonify', 'apikey', ?, ?, 1, ?, '2026-12-15T00:00:00Z', '2026-12-15T00:00:00Z')`,
		id, id, priority, string(blob)); err != nil {
		t.Fatalf("seed hoonify connection %s: %v", id, err)
	}
}

func hoonifyTestHandler(t *testing.T) (*ChatHandler, *sql.DB, *httptest.Server) {
	t.Helper()
	resetLiveCatalog(t)
	srv := hoonifyFakeUpstream(t)
	database, cleanup := setupChatTestDB(t)
	t.Cleanup(cleanup)
	clearSeededConns(t, database)
	// The GLM key is listed first, so it is the row an unfiltered picker
	// would hand a Qwen request to.
	seedHoonifyConn(t, database, srv, "conn-hoonify-glm", "key-glm", 1)
	seedHoonifyConn(t, database, srv, "conn-hoonify-qwen", "key-qwen", 2)
	h := NewChatHandler(db.NewRepo(database))
	h.Client = srv.Client()
	return h, database, srv
}

// TestGetBestConnection_PerKeyModelsPicksServingKey: with two keys serving
// disjoint single-model sets, each model routes only to its own key.
func TestGetBestConnection_PerKeyModelsPicksServingKey(t *testing.T) {
	tests := []struct {
		model string
		want  string
	}{
		{hoonifyGLMModel, "conn-hoonify-glm"},
		{hoonifyQwenModel, "conn-hoonify-qwen"},
	}
	for _, tt := range tests {
		t.Run(tt.model, func(t *testing.T) {
			h, _, _ := hoonifyTestHandler(t)
			conn, _, err := h.getBestConnection("hoonify", "", nil, tt.model)
			if err != nil {
				t.Fatalf("getBestConnection(%s): %v", tt.model, err)
			}
			if conn.ID != tt.want {
				t.Errorf("picked %s for %s; only %s serves it", conn.ID, tt.model, tt.want)
			}
			// Excluding the serving key must not fall back to the other key:
			// it cannot serve the model, so the pick has to fail instead.
			if _, _, err := h.getBestConnection("hoonify", "", []string{tt.want}, tt.model); err == nil {
				t.Errorf("with %s excluded the picker still answered for %s; the other key does not serve it", tt.want, tt.model)
			}
		})
	}
}

// TestGetBestConnection_PerKeyModelsUnknownModelRefused: a model neither key
// serves is refused at selection time, not sent upstream to fail.
func TestGetBestConnection_PerKeyModelsUnknownModelRefused(t *testing.T) {
	h, _, _ := hoonifyTestHandler(t)
	_, _, err := h.getBestConnection("hoonify", "", nil, "google/gemma-4-31B-it")
	if err == nil {
		t.Fatal("picker answered for a model no Hoonify key serves")
	}
	if !strings.Contains(err.Error(), "serves model") {
		t.Errorf("error = %v, want it to name the per-key refusal", err)
	}
}

// TestHandleModels_PerKeyModelsUnion: /v1/models publishes both keys' models
// under the hoonify/ prefix, even though only the first connection would
// seed an ordinary provider's listing.
func TestHandleModels_PerKeyModelsUnion(t *testing.T) {
	h, _, _ := hoonifyTestHandler(t)
	req := httptest.NewRequest("GET", "/v1/models", nil)
	w := httptest.NewRecorder()
	h.HandleModels(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Data []struct {
			ID            string `json:"id"`
			OwnedBy       string `json:"owned_by"`
			ContextLength int    `json:"context_length"`
			Capabilities  *struct {
				Vision bool `json:"vision"`
			} `json:"capabilities"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	got := map[string]bool{}
	for _, m := range resp.Data {
		if !strings.HasPrefix(m.ID, "hoonify/") {
			continue
		}
		got[m.ID] = true
		if m.OwnedBy != "hoonify" {
			t.Errorf("%s owned_by = %q, want hoonify", m.ID, m.OwnedBy)
		}
		if m.ContextLength != 1000000 {
			t.Errorf("%s context_length = %d, want 1000000", m.ID, m.ContextLength)
		}
	}
	for _, want := range []string{"hoonify/" + hoonifyGLMModel, "hoonify/" + hoonifyQwenModel} {
		if !got[want] {
			t.Errorf("%s missing from /v1/models; the union across keys must publish it (got %v)", want, got)
		}
	}
	if len(got) != 2 {
		t.Errorf("published %v, want exactly the two key-scoped models", got)
	}
	// Vision follows the model, not the provider: GLM has none, Qwen does.
	for _, m := range resp.Data {
		switch m.ID {
		case "hoonify/" + hoonifyGLMModel:
			if m.Capabilities == nil || m.Capabilities.Vision {
				t.Errorf("GLM capabilities.vision = %+v, want false", m.Capabilities)
			}
		case "hoonify/" + hoonifyQwenModel:
			if m.Capabilities == nil || !m.Capabilities.Vision {
				t.Errorf("Qwen capabilities.vision = %+v, want true", m.Capabilities)
			}
		}
	}
}

// TestPinnedConnectionIneligible_PerKeyModels: a client pin to the GLM key
// must not serve a Qwen request; the pin is ignored and selection falls
// through to the key that serves the model.
func TestPinnedConnectionIneligible_PerKeyModels(t *testing.T) {
	h, _, srv := hoonifyTestHandler(t)
	blob, _ := json.Marshal(map[string]any{
		"apiKey":  "key-glm",
		"baseUrl": srv.URL + "/v1/chat/completions",
	})
	conn := &models.ProviderConnection{ID: "conn-hoonify-glm", Provider: "hoonify", IsActive: 1, Data: string(blob)}
	if ineligible, _ := h.pinnedConnectionIneligible(context.Background(), conn, nil, hoonifyQwenModel); !ineligible {
		t.Error("GLM key pinned for a Qwen model stayed eligible")
	}
	if ineligible, reason := h.pinnedConnectionIneligible(context.Background(), conn, nil, hoonifyGLMModel); ineligible {
		t.Errorf("GLM key pinned for its own model ruled ineligible: %s", reason)
	}
}

// TestFilterConnectionsByPerKeyCatalog_UnknownSetDegrades: when discovery
// fails for every key (catalogue outage), candidates stay eligible rather
// than the provider refusing everything; a proven server still wins alone.
func TestFilterConnectionsByPerKeyCatalog_UnknownSetDegrades(t *testing.T) {
	h, database, srv := hoonifyTestHandler(t)
	// A third key the fake upstream refuses: its set is unknown.
	seedHoonifyConn(t, database, srv, "conn-hoonify-dead", "key-dead", 3)
	conns, err := h.Repo.GetProviderConnections("hoonify", true)
	if err != nil {
		t.Fatalf("list connections: %v", err)
	}
	kept := h.filterConnectionsByPerKeyCatalog(context.Background(), "hoonify", conns, hoonifyQwenModel)
	if len(kept) != 1 || kept[0].ID != "conn-hoonify-qwen" {
		t.Errorf("kept %v, want only the proven Qwen key (unknown sets drop when a server is proven)", connIDs(kept))
	}
	// A model nobody is proven to serve keeps only the unknown candidate.
	kept = h.filterConnectionsByPerKeyCatalog(context.Background(), "hoonify", conns, "google/gemma-4-31B-it")
	if len(kept) != 1 || kept[0].ID != "conn-hoonify-dead" {
		t.Errorf("kept %v, want only the unknown-set key as best-effort candidate", connIDs(kept))
	}
}

func connIDs(conns []*models.ProviderConnection) []string {
	ids := make([]string, 0, len(conns))
	for _, c := range conns {
		ids = append(ids, c.ID)
	}
	return ids
}
