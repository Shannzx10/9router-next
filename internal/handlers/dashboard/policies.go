package dashboard

import (
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"9router/proxy/internal/db"
	"9router/proxy/internal/handlerutil"
	"9router/proxy/internal/log"
)

// Policy CRUD — the dashboard surface for the policy entity. Every API key
// carries exactly one policy; this page is where the limits live now.
//
// Templates (Unlimited / Buyer Chat / Rate Limited, seeded at bootstrap)
// are assignable and duplicable but NOT editable or deletable: editing one
// would silently change the meaning of a name every operator recognizes,
// under every key already carrying it. PUT/DELETE on a template answer
// 409; duplicate it to customize.

const (
	maxPolicyNameLen        = 200
	maxPolicyDescriptionLen = 2000
)

// policyResponse is the fixed wire contract the frontend builds against.
type policyResponse struct {
	ID                   string   `json:"id"`
	Name                 string   `json:"name"`
	Description          string   `json:"description"`
	IsTemplate           bool     `json:"isTemplate"`
	KeyCount             int      `json:"keyCount"`
	RateLimitRPM         int      `json:"rateLimitRpm"`
	RateLimitRPH         int      `json:"rateLimitRph"`
	RateLimitRPD         int      `json:"rateLimitRpd"`
	RateLimitTPM         int      `json:"rateLimitTpm"`
	RateLimitConcurrency int      `json:"rateLimitConcurrency"`
	QueueTimeoutMs       int      `json:"queueTimeoutMs"`
	TokenQuota           int      `json:"tokenQuota"`
	ContextLimit         int      `json:"contextLimit"`
	LimitMicros          int64    `json:"limitMicros"`
	LimitTokens          int64    `json:"limitTokens"`
	BudgetPeriod         string   `json:"budgetPeriod"`
	AlertPct             int      `json:"alertPct"`
	HardCutoff           bool     `json:"hardCutoff"`
	ExpiryDays           int      `json:"expiryDays"`
	ModelAccess          []string `json:"modelAccess"`
	CreatedAt            string   `json:"createdAt"`
	UpdatedAt            string   `json:"updatedAt"`
}

// policyRequest is the write shape. PUT is a FULL update: an omitted field
// is its zero value, so the editor always sends the whole policy.
type policyRequest struct {
	Name                 string   `json:"name"`
	Description          string   `json:"description"`
	RateLimitRPM         int      `json:"rateLimitRpm"`
	RateLimitRPH         int      `json:"rateLimitRph"`
	RateLimitRPD         int      `json:"rateLimitRpd"`
	RateLimitTPM         int      `json:"rateLimitTpm"`
	RateLimitConcurrency int      `json:"rateLimitConcurrency"`
	QueueTimeoutMs       int      `json:"queueTimeoutMs"`
	TokenQuota           int      `json:"tokenQuota"`
	ContextLimit         int      `json:"contextLimit"`
	LimitMicros          int64    `json:"limitMicros"`
	LimitTokens          int64    `json:"limitTokens"`
	BudgetPeriod         string   `json:"budgetPeriod"`
	AlertPct             int      `json:"alertPct"`
	HardCutoff           bool     `json:"hardCutoff"`
	ExpiryDays           int      `json:"expiryDays"`
	ModelAccess          []string `json:"modelAccess"`
}

func policyToResponse(p db.Policy) policyResponse {
	access := p.ModelAccess
	if access == nil {
		access = []string{}
	}
	return policyResponse{
		ID: p.ID, Name: p.Name, Description: p.Description,
		IsTemplate: p.IsTemplate, KeyCount: p.KeyCount,
		RateLimitRPM: p.RateLimitRPM, RateLimitRPH: p.RateLimitRPH,
		RateLimitRPD: p.RateLimitRPD, RateLimitTPM: p.RateLimitTPM,
		RateLimitConcurrency: p.RateLimitConcurrency,
		QueueTimeoutMs:       p.QueueTimeoutMs,
		TokenQuota:           p.TokenQuota,
		ContextLimit:         p.ContextLimit,
		LimitMicros:          p.LimitMicros,
		LimitTokens:          p.LimitTokens,
		BudgetPeriod:         p.BudgetPeriod,
		AlertPct:             p.AlertPct,
		HardCutoff:           p.HardCutoff,
		ExpiryDays:           p.ExpiryDays,
		ModelAccess:          access,
		CreatedAt:            p.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:            p.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func (req policyRequest) toPolicy() (db.Policy, error) {
	p := db.Policy{
		Name:                 strings.TrimSpace(req.Name),
		Description:          strings.TrimSpace(req.Description),
		RateLimitRPM:         req.RateLimitRPM,
		RateLimitRPH:         req.RateLimitRPH,
		RateLimitRPD:         req.RateLimitRPD,
		RateLimitTPM:         req.RateLimitTPM,
		RateLimitConcurrency: req.RateLimitConcurrency,
		QueueTimeoutMs:       req.QueueTimeoutMs,
		TokenQuota:           req.TokenQuota,
		ContextLimit:         req.ContextLimit,
		LimitMicros:          req.LimitMicros,
		LimitTokens:          req.LimitTokens,
		BudgetPeriod:         strings.TrimSpace(req.BudgetPeriod),
		AlertPct:             req.AlertPct,
		HardCutoff:           req.HardCutoff,
		ExpiryDays:           req.ExpiryDays,
		ModelAccess:          cleanModelPatterns(req.ModelAccess),
	}
	if p.Name == "" {
		return db.Policy{}, fmt.Errorf("name is required")
	}
	if len(p.Name) > maxPolicyNameLen {
		return db.Policy{}, fmt.Errorf("name is too long")
	}
	if len(p.Description) > maxPolicyDescriptionLen {
		return db.Policy{}, fmt.Errorf("description is too long")
	}
	for _, v := range []int{p.RateLimitRPM, p.RateLimitRPH, p.RateLimitRPD, p.RateLimitTPM,
		p.RateLimitConcurrency, p.QueueTimeoutMs, p.TokenQuota, p.ContextLimit, p.ExpiryDays} {
		if v < 0 {
			return db.Policy{}, fmt.Errorf("limits must be zero (unlimited) or positive")
		}
	}
	if p.LimitMicros < 0 || p.LimitTokens < 0 {
		return db.Policy{}, fmt.Errorf("budget limits must be zero (unlimited) or positive")
	}
	if p.BudgetPeriod != "" && !db.IsValidPlanPeriod(p.BudgetPeriod) {
		return db.Policy{}, fmt.Errorf("budgetPeriod must be one of daily, weekly, monthly, total")
	}
	if p.AlertPct < 0 || p.AlertPct > 100 {
		return db.Policy{}, fmt.Errorf("alertPct must be between 0 and 100")
	}
	access, err := validateModelAllowlist(p.ModelAccess)
	if err != nil {
		return db.Policy{}, err
	}
	p.ModelAccess = access
	return p, nil
}

// HandleListPolicies handles GET /api/policies -> Policy[] (templates first).
func (h *DashboardHandler) HandleListPolicies(w http.ResponseWriter, r *http.Request) {
	policies, err := h.Repo.ListPolicies()
	if err != nil {
		log.Error("policies", "list failed", "error", err)
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "failed to list policies")
		return
	}
	out := make([]policyResponse, 0, len(policies))
	for _, p := range policies {
		out = append(out, policyToResponse(p))
	}
	handlerutil.WriteJSON(w, http.StatusOK, out)
}

// HandleGetPolicy handles GET /api/policies/{id}.
func (h *DashboardHandler) HandleGetPolicy(w http.ResponseWriter, r *http.Request) {
	p, err := h.Repo.GetPolicy(getURLParam(r, "id"))
	if errors.Is(err, db.ErrPolicyNotFound) {
		handlerutil.WriteJSONError(w, http.StatusNotFound, "policy not found")
		return
	}
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "failed to read policy")
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, policyToResponse(p))
}

// HandleCreatePolicy handles POST /api/policies. The new policy is never a
// template, whatever the body claims.
func (h *DashboardHandler) HandleCreatePolicy(w http.ResponseWriter, r *http.Request) {
	req, ok := decodePolicyRequest(w, r)
	if !ok {
		return
	}
	p, err := req.toPolicy()
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	created, err := h.Repo.CreatePolicy(p)
	if err != nil {
		log.Error("policies", "create failed", "error", err)
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "failed to create policy")
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, policyToResponse(created))
}

// HandleUpdatePolicy handles PUT /api/policies/{id} as a full update.
// Templates answer 409: duplicate to customize.
func (h *DashboardHandler) HandleUpdatePolicy(w http.ResponseWriter, r *http.Request) {
	id := getURLParam(r, "id")
	req, ok := decodePolicyRequest(w, r)
	if !ok {
		return
	}
	p, err := req.toPolicy()
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	p.ID = id
	updated, err := h.Repo.UpdatePolicy(p)
	switch {
	case errors.Is(err, db.ErrPolicyNotFound):
		handlerutil.WriteJSONError(w, http.StatusNotFound, "policy not found")
	case errors.Is(err, db.ErrPolicyTemplate):
		handlerutil.WriteJSON(w, http.StatusConflict, map[string]any{
			"error": "template policies cannot be edited; duplicate it to customize",
		})
	case err != nil:
		log.Error("policies", "update failed", "error", err, "id", id)
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "failed to update policy")
	default:
		// No auth-cache invalidation needed: the cached key row carries
		// only the policyId, and the policy row is read fresh per request.
		handlerutil.WriteJSON(w, http.StatusOK, policyToResponse(updated))
	}
}

// HandleDeletePolicy handles DELETE /api/policies/{id}. A template or a
// policy keys still carry answers 409 with the key count: deleting either
// would leave keys pointing at nothing, which resolves to no limits.
func (h *DashboardHandler) HandleDeletePolicy(w http.ResponseWriter, r *http.Request) {
	id := getURLParam(r, "id")
	p, err := h.Repo.GetPolicy(id)
	if errors.Is(err, db.ErrPolicyNotFound) {
		handlerutil.WriteJSONError(w, http.StatusNotFound, "policy not found")
		return
	}
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "failed to read policy")
		return
	}
	if p.IsTemplate {
		handlerutil.WriteJSON(w, http.StatusConflict, map[string]any{
			"error":    "template policies cannot be deleted",
			"keyCount": p.KeyCount,
		})
		return
	}
	if p.KeyCount > 0 {
		handlerutil.WriteJSON(w, http.StatusConflict, map[string]any{
			"error":    fmt.Sprintf("%d api key(s) still use this policy", p.KeyCount),
			"keyCount": p.KeyCount,
		})
		return
	}
	if err := h.Repo.DeletePolicy(id); err != nil {
		log.Error("policies", "delete failed", "error", err, "id", id)
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "failed to delete policy")
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok", "success": true, "id": id})
}

// HandleDuplicatePolicy handles POST /api/policies/{id}/duplicate {name?}.
func (h *DashboardHandler) HandleDuplicatePolicy(w http.ResponseWriter, r *http.Request) {
	id := getURLParam(r, "id")
	var req struct {
		Name string `json:"name"`
	}
	if body, err := io.ReadAll(r.Body); err == nil && len(body) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
	}
	defer func() { _ = r.Body.Close() }()
	if len(strings.TrimSpace(req.Name)) > maxPolicyNameLen {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "name is too long")
		return
	}
	created, err := h.Repo.DuplicatePolicy(id, req.Name)
	if errors.Is(err, db.ErrPolicyNotFound) {
		handlerutil.WriteJSONError(w, http.StatusNotFound, "policy not found")
		return
	}
	if err != nil {
		log.Error("policies", "duplicate failed", "error", err, "id", id)
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "failed to duplicate policy")
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, policyToResponse(created))
}

func decodePolicyRequest(w http.ResponseWriter, r *http.Request) (policyRequest, bool) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "failed to read request body")
		return policyRequest{}, false
	}
	defer func() { _ = r.Body.Close() }()
	var req policyRequest
	if len(body) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON")
			return policyRequest{}, false
		}
	}
	return req, true
}
