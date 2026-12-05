package dashboard

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func injectDo(t *testing.T, r http.Handler, method, path string, body any) (int, map[string]any) {
	t.Helper()
	var buf *bytes.Reader
	if body == nil {
		buf = bytes.NewReader(nil)
	} else {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		buf = bytes.NewReader(data)
	}
	req := httptest.NewRequest(method, path, buf)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	out := map[string]any{}
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s %s: response is not JSON: %v (%s)", method, path, err, rec.Body.String())
		}
	}
	return rec.Code, out
}

func injectGetDoc(t *testing.T, r http.Handler) map[string]any {
	t.Helper()
	code, doc := injectDo(t, r, http.MethodGet, "/api/prompt-injection", nil)
	if code != http.StatusOK {
		t.Fatalf("GET /api/prompt-injection = %d, want 200 (%v)", code, doc)
	}
	return doc
}

func injectMapField(t *testing.T, doc map[string]any, field string) map[string]any {
	t.Helper()
	m, _ := doc[field].(map[string]any)
	if m == nil {
		t.Fatalf("doc[%q] = %v, want an object", field, doc[field])
	}
	return m
}

// The whole surface round-trips: a variant saved through the API is read
// back cleaned, stored in the exact kv row the engine reads, and removed
// by the delete endpoint.
func TestPromptInjectionVariantRoundTrip(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	r := setupTestRouter(repo)

	code, resp := injectDo(t, r, http.MethodPut, "/api/prompt-injection/variants", map[string]any{
		"name": "my-variant", "model": "tokenharbor/deepseek-v4-flash:free",
		"mode": "single", "content": "Be terse.", "position": "prepend", "enabled": true,
		"sampling": map[string]any{"temperature": 0.5, "top_p": 0.9, "max_tokens": 512},
	})
	if code != http.StatusOK {
		t.Fatalf("PUT variant = %d, want 200 (%v)", code, resp)
	}
	doc := injectGetDoc(t, r)
	variants := injectMapField(t, doc, "variants")
	v, ok := variants["my-variant"].(map[string]any)
	if !ok {
		t.Fatalf("variants = %v, want my-variant present", variants)
	}
	if v["model"] != "tokenharbor/deepseek-v4-flash:free" || v["content"] != "Be terse." || v["position"] != "prepend" {
		t.Fatalf("stored variant = %v", v)
	}
	if s, ok := v["sampling"].(map[string]any); !ok || s["temperature"] != 0.5 || s["max_tokens"] != float64(512) {
		t.Fatalf("sampling = %v, want the locked params kept", v["sampling"])
	}

	// The kv row itself carries the Pro shape under scope promptInjections.
	raw, err := repo.GetKV("promptInjections", "variants")
	if err != nil || !strings.Contains(raw, `"my-variant"`) || !strings.Contains(raw, `"comboId":null`) {
		t.Fatalf("kv variants row = %q, err %v", raw, err)
	}

	code, resp = injectDo(t, r, http.MethodDelete, "/api/prompt-injection/variants?name=my-variant", nil)
	if code != http.StatusOK || resp["deleted"] != true {
		t.Fatalf("DELETE variant = %d %v, want deleted:true", code, resp)
	}
	doc = injectGetDoc(t, r)
	if len(injectMapField(t, doc, "variants")) != 0 {
		t.Fatalf("variants after delete = %v, want empty", doc["variants"])
	}
}

// A variant's display label travels as `label`: `name` is its identity (the
// model id clients request). Sending the label as `name` would rename the
// variant, which is what the dashboard used to do.
func TestPromptInjectionVariantLabelKeepsIdentity(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	r := setupTestRouter(repo)

	code, resp := injectDo(t, r, http.MethodPut, "/api/prompt-injection/variants", map[string]any{
		"name": "my-variant", "label": "Friendly label", "model": "tokenharbor/deepseek-v4-flash:free",
		"mode": "single", "content": "Be terse.", "position": "append", "enabled": true,
	})
	if code != http.StatusOK {
		t.Fatalf("PUT variant = %d, want 200 (%v)", code, resp)
	}
	variants := injectMapField(t, injectGetDoc(t, r), "variants")
	v, ok := variants["my-variant"].(map[string]any)
	if !ok {
		t.Fatalf("variants = %v, want my-variant still the key", variants)
	}
	if v["name"] != "Friendly label" {
		t.Fatalf("variant label = %v, want \"Friendly label\"", v["name"])
	}
}

// Saving one variant must not rewrite a sibling's stored bytes: the
// production variant's entry survives a neighbour save verbatim.
func TestPromptInjectionSavePreservesSiblingBytes(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	r := setupTestRouter(repo)

	prod := `{"mode":"single","content":"PROD PROMPT","turns":[],"position":"append","enabled":true,"updatedAt":"2026-01-01T00:00:00.000Z","templateName":null,"name":"prod","model":"some-combo","comboId":null}`
	if err := repo.SetKV("promptInjections", "variants", `{"prod-variant":`+prod+`}`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	// A combo backing so the new variant's bare name resolves.
	code, resp := injectDo(t, r, http.MethodPost, "/api/combos", map[string]any{
		"name": "some-combo", "models": []string{"tokenharbor/deepseek-v4-flash:free"},
	})
	if code != http.StatusOK && code != http.StatusCreated {
		t.Fatalf("create combo = %d (%v)", code, resp)
	}
	code, resp = injectDo(t, r, http.MethodPut, "/api/prompt-injection/variants", map[string]any{
		"name": "second", "model": "some-combo", "mode": "single", "content": "Second.",
	})
	if code != http.StatusOK {
		t.Fatalf("PUT second variant = %d (%v)", code, resp)
	}
	raw, err := repo.GetKV("promptInjections", "variants")
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if !strings.Contains(raw, prod) {
		t.Fatalf("production entry bytes changed:\n got %s\nwant substring %s", raw, prod)
	}
}

func TestPromptInjectionVariantValidation(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	r := setupTestRouter(repo)

	// A combo to collide with and to back a variant.
	if code, resp := injectDo(t, r, http.MethodPost, "/api/combos", map[string]any{
		"name": "taken-name", "models": []string{"p/m"},
	}); code != http.StatusOK && code != http.StatusCreated {
		t.Fatalf("create combo = %d (%v)", code, resp)
	}

	cases := []struct {
		name string
		body map[string]any
	}{
		{"slash in name", map[string]any{"name": "a/b", "model": "p/m", "mode": "single", "content": "x"}},
		{"reserved name", map[string]any{"name": "global", "model": "p/m", "mode": "single", "content": "x"}},
		{"empty backing", map[string]any{"name": "ok-name", "model": "", "mode": "single", "content": "x"}},
		{"bare backing without combo", map[string]any{"name": "ok-name", "model": "no-such-combo", "mode": "single", "content": "x"}},
		{"name shadows combo", map[string]any{"name": "taken-name", "model": "p/m", "mode": "single", "content": "x"}},
		{"empty single content", map[string]any{"name": "ok-name", "model": "p/m", "mode": "single", "content": "  "}},
		{"chat without turns", map[string]any{"name": "ok-name", "model": "p/m", "mode": "chat", "turns": []any{}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, resp := injectDo(t, r, http.MethodPut, "/api/prompt-injection/variants", tc.body)
			if code != http.StatusBadRequest {
				t.Fatalf("PUT variant = %d, want 400 (%v)", code, resp)
			}
		})
	}

	// Invalid sampling fields are dropped, valid ones kept (never clamped).
	code, resp := injectDo(t, r, http.MethodPut, "/api/prompt-injection/variants", map[string]any{
		"name": "sampling-check", "model": "p/m", "mode": "single", "content": "x",
		"sampling": map[string]any{"temperature": 7, "top_p": 0.5, "max_tokens": -3},
	})
	if code != http.StatusOK {
		t.Fatalf("PUT sampling variant = %d (%v)", code, resp)
	}
	v := resp["variant"].(map[string]any)
	s, _ := v["sampling"].(map[string]any)
	if s == nil || s["top_p"] != 0.5 {
		t.Fatalf("sampling = %v, want only top_p kept", v["sampling"])
	}
	if _, bad := s["temperature"]; bad {
		t.Fatalf("temperature 7 must be dropped, got %v", s)
	}
}

// Global, per-model, per-key and per-key+model coordinates each save, read
// back, and delete independently.
func TestPromptInjectionCoordinateRoundTrips(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	r := setupTestRouter(repo)
	entry := map[string]any{"mode": "single", "content": "coord prompt", "position": "append"}

	if code, resp := injectDo(t, r, http.MethodPut, "/api/prompt-injection/global", entry); code != http.StatusOK {
		t.Fatalf("PUT global = %d (%v)", code, resp)
	}
	withKey := map[string]any{"keyId": "key-1", "mode": "single", "content": "coord prompt"}
	if code, resp := injectDo(t, r, http.MethodPut, "/api/prompt-injection/keys", withKey); code != http.StatusOK {
		t.Fatalf("PUT key = %d (%v)", code, resp)
	}
	withModel := map[string]any{"model": "prov/model-x", "mode": "chat", "turns": []map[string]any{{"role": "user", "content": "hi"}}}
	if code, resp := injectDo(t, r, http.MethodPut, "/api/prompt-injection/models", withModel); code != http.StatusOK {
		t.Fatalf("PUT model = %d (%v)", code, resp)
	}
	withBoth := map[string]any{"keyId": "key-1", "model": "prov/model-x", "mode": "single", "content": "both"}
	if code, resp := injectDo(t, r, http.MethodPut, "/api/prompt-injection/keys/model", withBoth); code != http.StatusOK {
		t.Fatalf("PUT key+model = %d (%v)", code, resp)
	}

	doc := injectGetDoc(t, r)
	if g, _ := doc["global"].(map[string]any); g == nil || g["content"] != "coord prompt" {
		t.Fatalf("global = %v", doc["global"])
	}
	if byKey := injectMapField(t, doc, "byKey"); byKey["key-1"] == nil {
		t.Fatalf("byKey = %v", byKey)
	}
	prompts := injectMapField(t, doc, "prompts")
	pm, _ := prompts["prov/model-x"].(map[string]any)
	if pm == nil || pm["mode"] != "chat" {
		t.Fatalf("prompts = %v", prompts)
	}
	bkm, _ := doc["byKeyModel"].(map[string]any)
	inner, _ := bkm["key-1"].(map[string]any)
	if inner == nil || inner["prov/model-x"] == nil {
		t.Fatalf("byKeyModel = %v", bkm)
	}

	// Deletes land independently.
	if code, resp := injectDo(t, r, http.MethodDelete, "/api/prompt-injection/global", nil); code != http.StatusOK || resp["deleted"] != true {
		t.Fatalf("DELETE global = %d %v", code, resp)
	}
	if code, resp := injectDo(t, r, http.MethodDelete, "/api/prompt-injection/keys?keyId=key-1&model=prov/model-x", nil); code != http.StatusOK || resp["deleted"] != true {
		t.Fatalf("DELETE key+model = %d %v", code, resp)
	}
	if code, resp := injectDo(t, r, http.MethodDelete, "/api/prompt-injection/models?model=prov/model-x", nil); code != http.StatusOK || resp["deleted"] != true {
		t.Fatalf("DELETE model = %d %v", code, resp)
	}
	if code, resp := injectDo(t, r, http.MethodDelete, "/api/prompt-injection/keys?keyId=key-1", nil); code != http.StatusOK || resp["deleted"] != true {
		t.Fatalf("DELETE key = %d %v", code, resp)
	}
	doc = injectGetDoc(t, r)
	if doc["global"] != nil {
		t.Fatalf("global after delete = %v", doc["global"])
	}
	if len(injectMapField(t, doc, "byKey")) != 0 || len(injectMapField(t, doc, "prompts")) != 0 {
		t.Fatalf("maps after delete: byKey=%v prompts=%v", doc["byKey"], doc["prompts"])
	}

	// Missing coordinates are refused, and an empty entry is a 400, not a
	// silent delete.
	if code, _ := injectDo(t, r, http.MethodPut, "/api/prompt-injection/keys", map[string]any{"mode": "single", "content": "x"}); code != http.StatusBadRequest {
		t.Fatalf("PUT key without keyId = %d, want 400", code)
	}
	if code, _ := injectDo(t, r, http.MethodPut, "/api/prompt-injection/global", map[string]any{"mode": "single", "content": ""}); code != http.StatusBadRequest {
		t.Fatalf("PUT empty global = %d, want 400", code)
	}
}

// Templates upsert (generated id, then in-place update) and delete.
func TestPromptInjectionTemplates(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	r := setupTestRouter(repo)

	code, resp := injectDo(t, r, http.MethodPut, "/api/prompt-injection/templates", map[string]any{
		"name": "Terse", "mode": "single", "content": "Answer tersely.",
	})
	if code != http.StatusOK {
		t.Fatalf("PUT template = %d (%v)", code, resp)
	}
	tpl, _ := resp["template"].(map[string]any)
	id, _ := tpl["id"].(string)
	if id == "" || !strings.HasPrefix(id, "tpl-") {
		t.Fatalf("template id = %v, want a generated tpl- id", tpl["id"])
	}
	// Update in place under the same id.
	if code, resp := injectDo(t, r, http.MethodPut, "/api/prompt-injection/templates", map[string]any{
		"id": id, "name": "Terse v2", "mode": "single", "content": "Answer very tersely.",
	}); code != http.StatusOK {
		t.Fatalf("PUT template update = %d (%v)", code, resp)
	}
	doc := injectGetDoc(t, r)
	templates, _ := doc["templates"].([]any)
	if len(templates) != 1 {
		t.Fatalf("templates = %v, want exactly one", doc["templates"])
	}
	if got := templates[0].(map[string]any); got["name"] != "Terse v2" || got["content"] != "Answer very tersely." {
		t.Fatalf("template after update = %v", got)
	}
	// The library lives in its own scope, untouched by injection rows.
	if _, err := repo.GetKV("promptPresets", "list"); err != nil {
		t.Fatalf("presets row: %v", err)
	}
	if code, resp := injectDo(t, r, http.MethodDelete, "/api/prompt-injection/templates?id="+id, nil); code != http.StatusOK || resp["deleted"] != true {
		t.Fatalf("DELETE template = %d %v", code, resp)
	}
	// A template without a name (or without a prompt) is refused.
	if code, _ := injectDo(t, r, http.MethodPut, "/api/prompt-injection/templates", map[string]any{"mode": "single", "content": "x"}); code != http.StatusBadRequest {
		t.Fatalf("PUT nameless template = %d, want 400", code)
	}
}

// Writes never disturb unrelated kv scopes.
func TestPromptInjectionLeavesOtherScopesAlone(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	r := setupTestRouter(repo)

	if err := repo.SetKV("customModels", "some-key", `{"keep":true}`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := repo.SetKV("promptInjections", "byKey", `{"other-key":{"mode":"single","content":"stay","turns":[],"position":"append","enabled":true,"updatedAt":null,"templateName":null,"name":null}}`); err != nil {
		t.Fatalf("seed byKey: %v", err)
	}
	if code, resp := injectDo(t, r, http.MethodPut, "/api/prompt-injection/global", map[string]any{"mode": "single", "content": "g"}); code != http.StatusOK {
		t.Fatalf("PUT global = %d (%v)", code, resp)
	}
	v, err := repo.GetKV("customModels", "some-key")
	if err != nil || v != `{"keep":true}` {
		t.Fatalf("customModels disturbed: %q err %v", v, err)
	}
	byKey, err := repo.GetKV("promptInjections", "byKey")
	if err != nil || !strings.Contains(byKey, "other-key") {
		t.Fatalf("byKey disturbed: %q err %v", byKey, err)
	}
}
