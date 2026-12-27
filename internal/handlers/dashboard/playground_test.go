package dashboard

import (
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"9router/proxy/internal/handlers/chat"
)

func TestHandlePlaygroundChat_RejectsExpiredAPIKey(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	if err := repo.CreateApiKey("key-exp", "sk-exp-1", "expired-key", ""); err != nil {
		t.Fatalf("CreateApiKey: %v", err)
	}
	expiredAt := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
	if _, err := repo.RawDB().Exec("UPDATE apiKeys SET expiresAt = ? WHERE id = ?", expiredAt, "key-exp"); err != nil {
		t.Fatalf("set expiresAt: %v", err)
	}

	h := &DashboardHandler{Repo: repo, ChatH: &chat.ChatHandler{}}
	body := `{"model":"gpt-4o","messages":[{"role":"user","content":"hi"}],"keyId":"key-exp"}`
	req := httptest.NewRequest(http.MethodPost, "/api/playground/chat", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("reached ChatH and panicked instead of rejecting expired API key: %v", r)
			}
		}()
		h.HandlePlaygroundChat(rec, req)
	}()

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (body: %s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(strings.ToLower(rec.Body.String()), "expired") {
		t.Fatalf("body = %q, want mention of expired key", rec.Body.String())
	}
}

func TestHandlePlaygroundChat_NilRepoWithKeyIDReturns503(t *testing.T) {
	h := &DashboardHandler{Repo: nil, ChatH: &chat.ChatHandler{}}
	body := `{"model":"gpt-4o","messages":[{"role":"user","content":"hi"}],"keyId":"key-1"}`
	req := httptest.NewRequest(http.MethodPost, "/api/playground/chat", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("HandlePlaygroundChat panicked on nil Repo: %v", r)
			}
		}()
		h.HandlePlaygroundChat(rec, req)
	}()

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (body: %s)", rec.Code, rec.Body.String())
	}
}

// TestPlaygroundPayload_Allowlist: the wire body carries exactly the fields
// the caller set. An unset parameter must stay absent so the provider's own
// default applies (that is the point of a playground), and nothing outside the
// allowlist can be smuggled through.
func TestPlaygroundPayload_Allowlist(t *testing.T) {
	temp := any(0.5)
	maxTokens, topK, seed := 512, 20, 42
	stop := []string{"\n\n"}

	full := playgroundPayload(playgroundRequest{
		Model:            "subq/subq-savant-1.4",
		Messages:         []any{map[string]any{"role": "user", "content": "hi"}},
		Stream:           true,
		Temperature:      &temp,
		MaxTokens:        &maxTokens,
		TopP:             &temp,
		TopK:             &topK,
		PresencePenalty:  &temp,
		FrequencyPenalty: &temp,
		Stop:             stop,
		Seed:             &seed,
	})
	want := []string{
		"frequency_penalty", "max_tokens", "messages", "model", "presence_penalty",
		"seed", "stop", "stream", "temperature", "top_k", "top_p",
	}
	got := make([]string, 0, len(full))
	for k := range full {
		got = append(got, k)
	}
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("payload keys = %v, want %v", got, want)
	}

	minimal := playgroundPayload(playgroundRequest{Model: "m", Messages: []any{}})
	if len(minimal) != 3 {
		t.Errorf("minimal payload = %v, want only model, messages, stream", minimal)
	}
}
