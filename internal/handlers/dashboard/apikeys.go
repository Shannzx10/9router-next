package dashboard

import (
	json "encoding/json/v2"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"9router/proxy/internal/db"
	"9router/proxy/internal/handlerutil"
	"9router/proxy/internal/keikey"
	"9router/proxy/internal/log"
	"9router/proxy/internal/middleware"
	"9router/proxy/internal/models"
)

// HandleGetApiKeys handles GET /api/keys.
//
// Issue #199 makes the secret readable again so the dashboard can reveal and
// copy it, which reverses the F-6 contract. That reversal is scoped to
// dashboard credentials: a caller holding only an engine client key — the
// credential handed to Cursor or Claude Code — still gets the masked value, so
// one leaked key cannot dump the whole key set.
func (h *DashboardHandler) HandleGetApiKeys(w http.ResponseWriter, r *http.Request) {
	keys, err := h.Repo.GetApiKeys()
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	privileged := middleware.CallerIsDashboardPrivileged(h.Repo, r)
	// The policy of every key on the page is one joined query (§4.A). A
	// read failure must NOT read as "no restriction": the gate fails closed
	// on exactly that error, so every key is reported
	// restricted-with-nothing-allowed instead of advertising an open key
	// the request path is in fact denying.
	policies, polErr := h.Repo.GetPoliciesForKeys(apiKeyIDs(keys))
	accessReadFailed := polErr != nil
	if accessReadFailed {
		log.Error("apikeys", "read policies for the key list failed; reporting every key as restricted", "error", polErr)
		policies = map[string]db.Policy{}
	}

	// The spend a tokenQuota is measured against is one statement for the
	// whole page: the ledger scan the sum runs over is the listing's heaviest
	// read, and paying it once per row was the N+1 that dominated the request
	// on a ledger past a hundred thousand rows.
	usage, usageErr := h.Repo.GetApiKeyTokenUsageForKeys(r.Context(), keys)
	if usageErr != nil {
		log.Warn("apikeys", "usage read for the key list failed; reporting zero spend", "error", usageErr)
		usage = map[string]int{}
	}

	sanitized := make([]map[string]any, 0, len(keys))
	for _, k := range keys {
		if k == nil {
			continue
		}
		pol := policies[k.ID]
		var access keyAccess
		if accessReadFailed {
			access = keyAccess{Restricted: true, Allow: []string{}}
		} else {
			access = accessFromPatterns(pol.ModelAccess)
		}
		sanitized = append(sanitized, map[string]any{
			// `access` is the policy's model access in the Node shape —
			// what the gate enforces.
			"access": access,
			"id":     k.ID, "key": apiKeySecretFor(k, privileged), "keyDisplay": apiKeyDisplay(k), "name": k.Name,
			"machineId": k.MachineID, "isActive": k.IsActive, "createdAt": k.CreatedAt,
			// The one policy governing this key.
			"policyId":   pol.ID,
			"policyName": pol.Name,
			// Effective limit fields, read from the policy (never the key's
			// legacy columns) so a constrained key is distinguishable at a
			// glance and older clients keep reading truthful values.
			"rateLimitRpm":         pol.RateLimitRPM,
			"rateLimitTpm":         pol.RateLimitTPM,
			"rateLimitConcurrency": pol.RateLimitConcurrency,
			"rateLimitRph":         pol.RateLimitRPH,
			"rateLimitRpd":         pol.RateLimitRPD,
			"tokenQuota":           pol.TokenQuota,
			"queueTimeoutMs":       pol.QueueTimeoutMs,
			"limitMicros":          pol.LimitMicros,
			"limitTokens":          pol.LimitTokens,
			"budgetPeriod":         pol.BudgetPeriod,
			"alertPct":             pol.AlertPct,
			"hardCutoff":           pol.HardCutoff,
			"contextLimit":         pol.ContextLimit,
			"expiresAt":            stringOrEmpty(k.ExpiresAt),
			"lastUsedAt":           stringOrEmpty(k.LastUsedAt),
			"usedCount":            intOrZero(k.UsedCount),
			"metadata":             stringOrEmpty(k.Metadata),
			"usedTokens":           usage[k.ID],
		})
	}
	handlerutil.WriteJSON(w, http.StatusOK, sanitized)
}

// apiKeySecretFor returns the stored secret to a dashboard credential and the
// masked value to everyone else. Rows written before issue #199 hold only an
// argon2id verifier, so their plaintext is unrecoverable and the caller gets an
// empty string; the row falls back to its masked display in the UI.
func apiKeySecretFor(k *models.APIKey, privileged bool) string {
	if !privileged || db.IsHashedKeyRow(k) {
		return ""
	}
	return k.Key
}

// apiKeyDisplay returns the masked value for a key, falling back to masking
// the plaintext on the fly for a row that never recorded one.
func apiKeyDisplay(k *models.APIKey) string {
	if k.KeyDisplay != nil && *k.KeyDisplay != "" {
		return *k.KeyDisplay
	}
	return maskClientKey(k.Key)
}

// maskClientKey shows the first/last few chars of a client key (dashboard
// display only).
//
// The mask keeps the key's exact length. Collapsing the middle to a single
// ellipsis told the reader two things it had no business knowing: that the key
// was longer than twelve characters, and roughly how much longer. A mask whose
// length tracks the thing it hides is not a mask — it is a length oracle.
//
// Keeping the count also means a revealed key and its mask occupy the same
// width, so the row does not reflow when the operator presses reveal and the
// buttons beside the value stay where they were.
func maskClientKey(key string) string {
	n := handlerutil.RuneCount(key)
	if n <= 12 {
		return "***"
	}
	const prefix = 6
	const suffix = 4
	return handlerutil.RunePrefix(key, prefix) +
		strings.Repeat("•", n-prefix-suffix) +
		handlerutil.RuneSuffix(key, suffix)
}

// apiKeyIDs collects the non-empty ids of a key listing, for the single
// batched allowlist read behind the list's `access` field.
func apiKeyIDs(keys []*models.APIKey) []string {
	ids := make([]string, 0, len(keys))
	for _, k := range keys {
		if k != nil && k.ID != "" {
			ids = append(ids, k.ID)
		}
	}
	return ids
}

// intOrZero unwraps an optional int column, treating NULL and 0 alike: both
// mean "no limit configured".
func intOrZero(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

// stringOrEmpty unwraps an optional text column, normalizing NULL to "".
func stringOrEmpty(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// apiKeyQuotaResetAt was the reset stamp reader. The mark is a usageHistory row
// id now (#365), and the list does not carry it: the dashboard's progress bar
// needs the spend, and the reset action reads the mark from its own response.

// legacyKeyPolicyFields are the pre-policy per-key governance fields. They
// are REJECTED (400), never ignored: silently dropping a quota an operator
// believed they set is the exact bug the policy entity exists to kill.
// Limits live on the policy now; assign or edit one instead.
var legacyKeyPolicyFields = []string{
	"rateLimitRpm", "rateLimitTpm", "rateLimitRph", "rateLimitRpd",
	"rateLimitConcurrency", "tokenQuota", "queueTimeoutMs", "contextLimit",
	"limitMicros", "limitTokens", "budgetPeriod", "alertPct", "hardCutoff",
	"planId", "access", "allowedModels", "modelAccess",
}

// rejectLegacyKeyPolicyFields answers 400 when a key write body carries a
// pre-policy governance field. It reports whether the request may proceed.
func rejectLegacyKeyPolicyFields(w http.ResponseWriter, body []byte) bool {
	if len(body) == 0 {
		return true
	}
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return true // the typed decode below reports invalid JSON
	}
	for _, field := range legacyKeyPolicyFields {
		if _, ok := raw[field]; ok {
			handlerutil.WriteJSONError(w, http.StatusBadRequest,
				field+" is a policy field now; set it on the key's policy (PUT /api/policies/{id}) instead")
			return false
		}
	}
	return true
}

// HandleCreateApiKey handles POST /api/keys {name, policyId, expiresAt?}.
// policyId is REQUIRED and must resolve: every key carries exactly one
// policy. When expiresAt is absent and the policy's expiryDays > 0, the
// key expires that many days after creation.
func (h *DashboardHandler) HandleCreateApiKey(w http.ResponseWriter, r *http.Request) {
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
		ID        string `json:"id"`
		Key       string `json:"key"`
		Name      string `json:"name"`
		MachineID string `json:"machineId"`
		PolicyID  string `json:"policyId"`
		ExpiresAt string `json:"expiresAt"`
		Metadata  string `json:"metadata"`
	}
	if len(body) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
	}
	req.Name = strings.TrimSpace(req.Name)
	if len(req.Name) > maxAPIKeyNameLen {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "name is too long")
		return
	}
	req.PolicyID = strings.TrimSpace(req.PolicyID)
	if req.PolicyID == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "policyId is required")
		return
	}
	// Templates are seeded at bootstrap; ensure again so a fixture database
	// that never bootstrapped still resolves the preselected template.
	if err := db.EnsurePolicyTemplates(h.Repo.RawDB()); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	pol, err := h.Repo.GetPolicy(req.PolicyID)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "unknown policyId: "+req.PolicyID)
		return
	}
	expiresAt := strings.TrimSpace(req.ExpiresAt)
	if expiresAt != "" {
		if err := validateAPIKeyExpiry(expiresAt); err != nil {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
	} else if pol.ExpiryDays > 0 {
		expiresAt = time.Now().UTC().AddDate(0, 0, pol.ExpiryDays).Format(time.RFC3339)
	}
	if req.Metadata != "" {
		if err := validateAPIKeyMetadata(strings.TrimSpace(req.Metadata)); err != nil {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	if req.ID == "" {
		req.ID = uuid.New().String()
	}
	if req.Key == "" {
		req.Key = "sk-" + strings.ReplaceAll(uuid.New().String(), "-", "")
	}

	params := db.CreateApiKeyParams{
		ID:         req.ID,
		Key:        req.Key,
		Name:       req.Name,
		MachineID:  req.MachineID,
		KeyDisplay: keikey.Mask(req.Key),
		PolicyID:   pol.ID,
		ExpiresAt:  expiresAt,
	}
	if err := h.Repo.CreateApiKeyWithLimits(r.Context(), params); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if req.Metadata != "" {
		if err := h.Repo.SetApiKeyMetadata(req.ID, strings.TrimSpace(req.Metadata)); err != nil {
			handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"status":     "ok",
		"id":         req.ID,
		"key":        req.Key,
		"policyId":   pol.ID,
		"policyName": pol.Name,
		"expiresAt":  expiresAt,
	})
}

// HandleRotateApiKey handles POST /api/keys/{id}/rotate.
//
// Rotation mints a replacement secret in place: the row keeps its id, policy,
// usage history and allowlist, so a leaked key can be replaced without
// deleting the record.
func (h *DashboardHandler) HandleRotateApiKey(w http.ResponseWriter, r *http.Request) {
	id := getURLParam(r, "id")
	if id == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing apiKey id")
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

	plaintext := "sk-" + strings.ReplaceAll(uuid.New().String(), "-", "")
	if err := h.Repo.RotateApiKeySecret(id, plaintext, keikey.Mask(plaintext)); err != nil {
		log.Error("apikeys", "rotate: store secret failed", "error", err)
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// The old key is live in the auth cache for its TTL; without this the
	// leaked secret keeps working after the operator rotated it away.
	keikey.DefaultAuthCache().InvalidateByID(id)

	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"id":     id,
		"key":    plaintext,
	})
}

// HandleResetApiKeyQuota handles POST /api/keys/{id}/reset-quota (#365).
//
// It gives an exhausted key a fresh token budget without deleting the usage
// history behind it: the spend a quota is measured against is summed from the
// reset stamp forward, so analytics keep every row while the limiter starts the
// key at zero on its next request. The response carries the spend the key now
// has, which is what the dashboard renders as an empty progress bar.
func (h *DashboardHandler) HandleResetApiKeyQuota(w http.ResponseWriter, r *http.Request) {
	id := getURLParam(r, "id")
	if id == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing apiKey id")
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

	mark, err := h.Repo.ResetApiKeyQuota(r.Context(), id)
	if err != nil {
		log.Error("apikeys", "quota reset failed", "error", err, "apiKeyId", id)
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	used, err := h.Repo.GetApiKeyTokenUsageByID(r.Context(), id)
	if err != nil {
		// The reset itself succeeded; a failed read-back is reported as 0
		// rather than turned into a failed reset the operator would retry.
		log.Warn("apikeys", "quota reset: usage read failed", "error", err, "apiKeyId", id)
		used = 0
	}

	pol, _ := h.Repo.GetPolicyForKeyID(id)
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"status":       "ok",
		"id":           id,
		"usedTokens":   used,
		"tokenQuota":   pol.TokenQuota,
		"contextLimit": pol.ContextLimit,
		"policyId":     pol.ID,
		"policyName":   pol.Name,
		// The mark is a usageHistory row id, so it is reported as one: a
		// timestamp here would invite callers to compare it with the
		// second-precision stamp in the history and get the boundary wrong.
		"quotaResetId": mark,
	})
}

// HandleDeleteApiKey handles DELETE /api/keys/{id}.
// Deletes client apiKey by ID.
func (h *DashboardHandler) HandleDeleteApiKey(w http.ResponseWriter, r *http.Request) {
	id := getURLParam(r, "id")
	if id == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing apiKey id")
		return
	}

	if err := h.Repo.DeleteApiKey(id); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// The auth cache holds the verified row for its TTL, so without this a key
	// deleted here keeps authenticating until the entry expires.
	keikey.DefaultAuthCache().InvalidateByID(id)

	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok", "id": id})
}

// HandleToggleApiKey handles PUT /api/keys/{id}/toggle.
// Toggles isActive flag of client apiKey or sets it to specified boolean if provided.
func (h *DashboardHandler) HandleToggleApiKey(w http.ResponseWriter, r *http.Request) {
	id := getURLParam(r, "id")
	if id == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing apiKey id")
		return
	}

	var req struct {
		IsActive *bool `json:"isActive"`
	}
	if r.Body != nil {
		body, _ := io.ReadAll(r.Body)
		r.Body.Close()
		if len(body) > 0 {
			_ = json.Unmarshal(body, &req)
		}
	}

	var newStatus bool
	if req.IsActive != nil {
		newStatus = *req.IsActive
	} else {
		keys, err := h.Repo.GetApiKeys()
		if err != nil {
			handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		found := false
		for _, k := range keys {
			if k.ID == id {
				newStatus = !(k.IsActive == 1)
				found = true
				break
			}
		}
		if !found {
			handlerutil.WriteJSONError(w, http.StatusNotFound, "api key not found")
			return
		}
	}

	if err := h.Repo.SetApiKeyStatus(id, newStatus); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Same reason as the delete path: the cached row would otherwise keep the
	// key authenticating after it was deactivated, and deactivating is exactly
	// what an operator does when they believe a key has leaked.
	keikey.DefaultAuthCache().InvalidateByID(id)

	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"status":   "ok",
		"id":       id,
		"isActive": newStatus,
	})
}
