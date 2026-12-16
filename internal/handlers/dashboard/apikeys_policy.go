package dashboard

import (
	json "encoding/json/v2"
	"io"
	"net/http"
	"strings"

	"9router/proxy/internal/handlerutil"
	"9router/proxy/internal/keikey"
)

// maxAPIKeyNameLen bounds the operator-facing key name. The name is echoed
// in every /api/keys response and rendered in the dashboard list, so a
// pasted megabyte would ride along on each call.
const maxAPIKeyNameLen = 200

// HandleUpdateApiKey handles PUT /api/keys/{id}: a partial update of the
// fields that still belong to the key itself — name (rename), expiresAt,
// metadata (resale bookkeeping, no enforcement), and policyId (reassign).
// Every governance field moved to the policy; sending one here is a 400
// (see rejectLegacyKeyPolicyFields), never a silent no-op.
func (h *DashboardHandler) HandleUpdateApiKey(w http.ResponseWriter, r *http.Request) {
	id := getURLParam(r, "id")
	if id == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing apiKey id")
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "failed to read body")
		return
	}
	defer r.Body.Close()
	if !rejectLegacyKeyPolicyFields(w, body) {
		return
	}

	var req struct {
		Name      *string `json:"name"`
		ExpiresAt *string `json:"expiresAt"`
		Metadata  *string `json:"metadata"`
		PolicyID  *string `json:"policyId"`
	}
	if len(body) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
	}

	existing, err := h.Repo.GetApiKeyByID(id)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if existing == nil {
		handlerutil.WriteJSONError(w, http.StatusNotFound, "api key not found")
		return
	}

	// Validate everything before the first write.
	name := ""
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
		if len(name) > maxAPIKeyNameLen {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, "name is too long")
			return
		}
	}
	expiresAt := ""
	if req.ExpiresAt != nil {
		expiresAt = strings.TrimSpace(*req.ExpiresAt)
		if err := validateAPIKeyExpiry(expiresAt); err != nil {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	meta := ""
	if req.Metadata != nil {
		meta = strings.TrimSpace(*req.Metadata)
		if err := validateAPIKeyMetadata(meta); err != nil {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	policyID := ""
	if req.PolicyID != nil {
		policyID = strings.TrimSpace(*req.PolicyID)
		if policyID == "" {
			handlerutil.WriteJSONError(w, http.StatusBadRequest,
				"policyId cannot be empty: every key carries exactly one policy")
			return
		}
		if _, err := h.Repo.GetPolicy(policyID); err != nil {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, "unknown policyId: "+policyID)
			return
		}
	}

	if req.Name != nil {
		if err := h.Repo.SetApiKeyName(id, name); err != nil {
			handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if req.ExpiresAt != nil {
		if err := h.Repo.SetApiKeyExpiry(id, expiresAt); err != nil {
			handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if req.Metadata != nil {
		if err := h.Repo.SetApiKeyMetadata(id, meta); err != nil {
			handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if req.PolicyID != nil {
		if err := h.Repo.SetApiKeyPolicy(id, policyID); err != nil {
			handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	// The auth cache holds the verified key row; a reassignment or expiry
	// change must not wait out its TTL.
	keikey.DefaultAuthCache().InvalidateByID(id)

	pol, _ := h.Repo.GetPolicyForKeyID(id)
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"status":     "ok",
		"id":         id,
		"policyId":   pol.ID,
		"policyName": pol.Name,
	})
}

// HandleSetApiKeyPolicy handles PUT /api/keys/{id}/policy {policyId}:
// reassign the key's one policy. The policy must exist.
func (h *DashboardHandler) HandleSetApiKeyPolicy(w http.ResponseWriter, r *http.Request) {
	id := getURLParam(r, "id")
	if id == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing apiKey id")
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "failed to read body")
		return
	}
	defer r.Body.Close()
	var req struct {
		PolicyID string `json:"policyId"`
	}
	if len(body) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
	}
	req.PolicyID = strings.TrimSpace(req.PolicyID)
	if req.PolicyID == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "policyId is required")
		return
	}
	existing, err := h.Repo.GetApiKeyByID(id)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if existing == nil {
		handlerutil.WriteJSONError(w, http.StatusNotFound, "api key not found")
		return
	}
	pol, err := h.Repo.GetPolicy(req.PolicyID)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "unknown policyId: "+req.PolicyID)
		return
	}
	if err := h.Repo.SetApiKeyPolicy(id, pol.ID); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	keikey.DefaultAuthCache().InvalidateByID(id)
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"status":     "ok",
		"id":         id,
		"policyId":   pol.ID,
		"policyName": pol.Name,
	})
}

// mergeLimit resolves an optional field against the stored value. Kept for
// the provider-node limits editor, which shares the merge rule.
func mergeLimit(patch, existing *int) (int, error) {
	if patch == nil {
		if existing == nil {
			return 0, nil
		}
		return *existing, nil
	}
	if *patch < 0 {
		return 0, errNegativeLimit
	}
	return *patch, nil
}

var errNegativeLimit = errNegative("must be zero (unlimited) or a positive count")

type errNegative string

func (e errNegative) Error() string { return string(e) }
