package dashboard

import (
	"bytes"
	json "encoding/json/v2"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"9router/proxy/internal/db"
	"9router/proxy/internal/developer"
	"9router/proxy/internal/handlerutil"
	"9router/proxy/internal/middleware"
)

const (
	maxDeveloperTokenNameLen = 80
	maxDeveloperTokenScopes  = 16
)

type developerTokenView struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Prefix     string   `json:"prefix"`
	Scopes     []string `json:"scopes"`
	CreatedAt  string   `json:"createdAt"`
	LastUsedAt string   `json:"lastUsedAt,omitempty"`
	ExpiresAt  string   `json:"expiresAt,omitempty"`
	Token      string   `json:"token,omitempty"`
}

func developerTokenToView(t db.DeveloperToken, token string) developerTokenView {
	scopes := t.Scopes
	if scopes == nil {
		scopes = []string{}
	}
	return developerTokenView{
		ID:         t.ID,
		Name:       t.Name,
		Prefix:     t.TokenPrefix,
		Scopes:     scopes,
		CreatedAt:  t.CreatedAt,
		LastUsedAt: t.LastUsedAt,
		ExpiresAt:  t.ExpiresAt,
		Token:      token,
	}
}

// HandleListDeveloperScopes handles GET /api/developer/scopes: the canonical
// scope catalog the token form and the API reference render from.
func (h *DashboardHandler) HandleListDeveloperScopes(w http.ResponseWriter, r *http.Request) {
	handlerutil.WriteJSON(w, http.StatusOK, developer.Scopes())
}

// HandleListDeveloperTokens handles GET /api/developer/tokens. Like GET
// /api/keys, the operator gets the stored secret so the dashboard can mask,
// reveal and copy it; the route is operator-only (RequireOperatorAuth) so an
// engine API key never reaches this payload.
func (h *DashboardHandler) HandleListDeveloperTokens(w http.ResponseWriter, r *http.Request) {
	tokens, err := h.Repo.ListDeveloperTokens(r.Context())
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "failed to list developer tokens")
		return
	}
	out := make([]developerTokenView, 0, len(tokens))
	for _, t := range tokens {
		out = append(out, developerTokenToView(t, t.Token))
	}
	handlerutil.WriteJSON(w, http.StatusOK, out)
}

// HandleCreateDeveloperToken handles POST /api/developer/tokens.
func (h *DashboardHandler) HandleCreateDeveloperToken(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "failed to read body")
		return
	}
	defer func() { _ = r.Body.Close() }()
	var req struct {
		Name      string   `json:"name"`
		Scopes    []string `json:"scopes"`
		ExpiresAt string   `json:"expiresAt"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "name is required")
		return
	}
	if len(name) > maxDeveloperTokenNameLen {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "name is too long")
		return
	}
	if len(req.Scopes) > maxDeveloperTokenScopes {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "too many scopes")
		return
	}
	scopes, err := developer.NormalizeScopes(req.Scopes)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	expiresAt := strings.TrimSpace(req.ExpiresAt)
	if expiresAt != "" {
		parsed, parseErr := time.Parse(time.RFC3339, expiresAt)
		if parseErr != nil {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, "expiresAt must be an RFC3339 timestamp")
			return
		}
		if !parsed.After(time.Now().UTC()) {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, "expiresAt must be in the future")
			return
		}
		expiresAt = parsed.UTC().Format(time.RFC3339)
	}
	secret, hash, prefix, err := developer.GenerateToken()
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "failed to generate developer token")
		return
	}
	rec := db.DeveloperToken{
		ID:          uuid.New().String(),
		Name:        name,
		TokenHash:   hash,
		TokenPrefix: prefix,
		Token:       secret,
		Scopes:      scopes,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
		ExpiresAt:   expiresAt,
	}
	if err := h.Repo.CreateDeveloperToken(r.Context(), rec); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "failed to save developer token")
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, developerTokenToView(rec, secret))
}

// HandleDeleteDeveloperToken handles DELETE /api/developer/tokens/{id}. The row
// is removed; every request using the token is refused immediately after.
func (h *DashboardHandler) HandleDeleteDeveloperToken(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(getURLParam(r, "id"))
	if id == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing developer token id")
		return
	}
	deleted, err := h.Repo.DeleteDeveloperToken(r.Context(), id)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "failed to delete developer token")
		return
	}
	if !deleted {
		handlerutil.WriteJSONError(w, http.StatusNotFound, "developer token not found")
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok", "id": id})
}

// HandleDeveloperMe handles GET /api/developer/v1/me: the authenticated token's
// own metadata and scopes, the cheapest way for an integration to verify a
// credential before using it.
func (h *DashboardHandler) HandleDeveloperMe(w http.ResponseWriter, r *http.Request) {
	info := middleware.DeveloperTokenFromContext(r.Context())
	if info == nil {
		handlerutil.WriteJSONError(w, http.StatusUnauthorized, "developer token required")
		return
	}
	scopes := info.Scopes
	if scopes == nil {
		scopes = []string{}
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":         info.ID,
		"name":       info.Name,
		"scopes":     scopes,
		"createdAt":  info.CreatedAt,
		"lastUsedAt": info.LastUsedAt,
		"expiresAt":  info.ExpiresAt,
	})
}

// HandleDeveloperCreateApiKey wraps HandleCreateApiKey for the Developer API:
// policyId defaults to the unlimited template when the caller omits it, so the
// common "mint a key for another project" call needs only a name.
func (h *DashboardHandler) HandleDeveloperCreateApiKey(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "failed to read body")
		return
	}
	_ = r.Body.Close()
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if payload == nil {
		payload = map[string]any{}
	}
	if policyID, _ := payload["policyId"].(string); strings.TrimSpace(policyID) == "" {
		payload["policyId"] = db.PolicyTemplateUnlimited
	}
	rebuilt, err := json.Marshal(payload)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	r2 := r.Clone(r.Context())
	r2.Body = io.NopCloser(bytes.NewReader(rebuilt))
	h.HandleCreateApiKey(w, r2)
}

// MountDeveloperAPI registers the versioned Developer API surface under base
// (e.g. "/api/developer/v1"). Every route authenticates a developer token and
// enforces its own scope; the underlying handlers are the dashboard's own so
// validation and effects stay identical to the UI's.
func (h *DashboardHandler) MountDeveloperAPI(r chi.Router, base string) {
	read := func(scope string) []func(http.Handler) http.Handler {
		return []func(http.Handler) http.Handler{
			middleware.RequireDeveloperToken(h.Repo),
			middleware.RequireDeveloperScope(scope),
		}
	}
	r.With(middleware.RequireDeveloperToken(h.Repo)).Get(base+"/me", h.HandleDeveloperMe)
	// keys
	r.With(read(developer.ScopeKeysRead)...).Get(base+"/keys", h.HandleGetApiKeys)
	r.With(read(developer.ScopeKeysWrite)...).Post(base+"/keys", h.HandleDeveloperCreateApiKey)
	r.With(read(developer.ScopeKeysWrite)...).Put(base+"/keys/{id}", h.HandleUpdateApiKey)
	r.With(read(developer.ScopeKeysWrite)...).Delete(base+"/keys/{id}", h.HandleDeleteApiKey)
	r.With(read(developer.ScopeKeysWrite)...).Put(base+"/keys/{id}/toggle", h.HandleToggleApiKey)
	r.With(read(developer.ScopeKeysWrite)...).Post(base+"/keys/{id}/rotate", h.HandleRotateApiKey)
	r.With(read(developer.ScopeKeysWrite)...).Put(base+"/keys/{id}/policy", h.HandleSetApiKeyPolicy)
	r.With(read(developer.ScopeKeysRead)...).Get(base+"/keys/{id}/models", h.HandleGetApiKeyModels)
	r.With(read(developer.ScopeKeysWrite)...).Put(base+"/keys/{id}/models", h.HandleSetApiKeyModels)
	r.With(read(developer.ScopeKeysRead)...).Get(base+"/keys/{id}/budget", h.HandleGetApiKeyBudget)
	// policies
	r.With(read(developer.ScopePoliciesRead)...).Get(base+"/policies", h.HandleListPolicies)
	r.With(read(developer.ScopePoliciesWrite)...).Post(base+"/policies", h.HandleCreatePolicy)
	r.With(read(developer.ScopePoliciesRead)...).Get(base+"/policies/{id}", h.HandleGetPolicy)
	r.With(read(developer.ScopePoliciesWrite)...).Put(base+"/policies/{id}", h.HandleUpdatePolicy)
	r.With(read(developer.ScopePoliciesWrite)...).Delete(base+"/policies/{id}", h.HandleDeletePolicy)
	r.With(read(developer.ScopePoliciesWrite)...).Post(base+"/policies/{id}/duplicate", h.HandleDuplicatePolicy)
	// combos
	r.With(read(developer.ScopeCombosRead)...).Get(base+"/combos", h.HandleGetCombos)
	r.With(read(developer.ScopeCombosWrite)...).Post(base+"/combos", h.HandleCreateCombo)
	r.With(read(developer.ScopeCombosWrite)...).Put(base+"/combos/{id}", h.HandleUpdateCombo)
	r.With(read(developer.ScopeCombosWrite)...).Delete(base+"/combos/{id}", h.HandleDeleteCombo)
}
