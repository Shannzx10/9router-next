package chat

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"9router/proxy/internal/db"
)

// SearXNG is a webSearch seat, not a chat model: its `search` model belongs
// to /v1/search and the media web-search page, never to the /v1/models LLM
// listing. Classifying it as webSearch keeps the Models page and any OpenAI
// client's model list free of the search seat.
func TestHandleModelsExcludesSearxngWebSearchSeat(t *testing.T) {
	database, cleanup := setupChatTestDB(t)
	defer cleanup()
	h := NewChatHandler(db.NewRepo(database))
	ids := modelsIDs(t, h)
	for _, id := range ids {
		if id == "searxng/search" {
			t.Fatalf("/v1/models advertised SearXNG's webSearch seat: %v", ids)
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/v1/models?all=1", nil)
	w := httptest.NewRecorder()
	h.HandleModels(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("all mode status = %d: %s", w.Code, w.Body.String())
	}
	if containsID(modelsIDsQuery(t, h, "?all=1"), "searxng/search") {
		t.Error("?all=1 advertised searxng/search; webSearch seats are not LLM models")
	}
}
