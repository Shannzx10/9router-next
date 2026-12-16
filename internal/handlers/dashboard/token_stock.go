package dashboard

import (
	"9router/proxy/internal/db"
	"9router/proxy/internal/handlerutil"
	"9router/proxy/internal/models"
	"9router/proxy/internal/providers"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Token stock: per-key providers (Hoonify) sell a fixed Input/Output/Cache
// allowance per key, but expose no balance API. The operator records the
// purchased stock on the connection; the gateway estimates what is left as
// stock minus the usage recorded since that moment. The baseline snapshot
// is what makes the estimate honest: usage from before the stock was set
// (or before an edit re-based it) is never subtracted.
//
// Stored shape, inside the connection data blob:
//
//	providerSpecificData.tokenStock = {
//	  "input": N, "output": N, "cache": N,
//	  "baselineAt": RFC3339,
//	  "baselineUsage": {"input": N, "output": N, "cache": N}
//	}
type tokenStock struct {
	Input         int64               `json:"input"`
	Output        int64               `json:"output"`
	Cache         int64               `json:"cache"`
	BaselineAt    string              `json:"baselineAt"`
	BaselineUsage db.TokenUsageTotals `json:"baselineUsage"`
}

func (s tokenStock) totals() db.TokenUsageTotals {
	return db.TokenUsageTotals{Input: s.Input, Output: s.Output, Cache: s.Cache}
}

// tokenStockView is the wire shape for one connection's stock: what was
// bought, when the baseline was taken, and the estimate derived from it.
type tokenStockView struct {
	Stock      db.TokenUsageTotals `json:"stock"`
	BaselineAt string              `json:"baselineAt"`
	Used       db.TokenUsageTotals `json:"used"`
	Remaining  db.TokenUsageTotals `json:"remaining"`
}

// computeRemaining derives used/remaining from a stock, the usage snapshot
// taken when it was set, and current lifetime usage. Both sides clamp at
// zero: usage can only grow, so a negative "used" means the ledger was
// pruned under the baseline, and remaining below zero is just exhausted.
func computeRemaining(stock, baseline, current db.TokenUsageTotals) (used, remaining db.TokenUsageTotals) {
	used = db.TokenUsageTotals{
		Input:  max(current.Input-baseline.Input, 0),
		Output: max(current.Output-baseline.Output, 0),
		Cache:  max(current.Cache-baseline.Cache, 0),
	}
	remaining = db.TokenUsageTotals{
		Input:  max(stock.Input-used.Input, 0),
		Output: max(stock.Output-used.Output, 0),
		Cache:  max(stock.Cache-used.Cache, 0),
	}
	return used, remaining
}

func tokenStockViewOf(stock tokenStock, current db.TokenUsageTotals) tokenStockView {
	used, remaining := computeRemaining(stock.totals(), stock.BaselineUsage, current)
	return tokenStockView{
		Stock:      stock.totals(),
		BaselineAt: stock.BaselineAt,
		Used:       used,
		Remaining:  remaining,
	}
}

// connectionDataFields splits a connection data blob into its top-level
// fields as raw JSON, so merging tokenStock in or out preserves every
// other field (apiKey, testStatus, providerSpecificData siblings) byte for
// byte instead of round-tripping numbers through float64.
func connectionDataFields(data string) (map[string]json.RawMessage, error) {
	fields := make(map[string]json.RawMessage)
	if strings.TrimSpace(data) == "" {
		return fields, nil
	}
	if err := json.Unmarshal([]byte(data), &fields); err != nil {
		return nil, fmt.Errorf("connection data is not a JSON object: %w", err)
	}
	return fields, nil
}

// providerSpecificFields returns the providerSpecificData object as raw
// fields, or an empty map when the connection carries none. A present but
// non-object value is corrupt data: refusing beats silently replacing
// whatever the operator had stored there.
func providerSpecificFields(fields map[string]json.RawMessage) (map[string]json.RawMessage, error) {
	raw, ok := fields["providerSpecificData"]
	if !ok || string(raw) == "null" {
		return make(map[string]json.RawMessage), nil
	}
	psd := make(map[string]json.RawMessage)
	if err := json.Unmarshal(raw, &psd); err != nil {
		return nil, fmt.Errorf("providerSpecificData is not a JSON object: %w", err)
	}
	return psd, nil
}

// readTokenStock extracts the stored stock from a connection, reporting
// false when none is set or the stored value no longer parses (a hand-edited
// blob must not fail the whole provider list).
func readTokenStock(conn *models.ProviderConnection) (tokenStock, bool) {
	fields, err := connectionDataFields(conn.Data)
	if err != nil {
		return tokenStock{}, false
	}
	psd, err := providerSpecificFields(fields)
	if err != nil {
		return tokenStock{}, false
	}
	raw, ok := psd["tokenStock"]
	if !ok {
		return tokenStock{}, false
	}
	var stock tokenStock
	if err := json.Unmarshal(raw, &stock); err != nil {
		return tokenStock{}, false
	}
	return stock, true
}

// writeTokenStock merges stock into the connection's data blob (nil removes
// it) and persists through UpdateConnectionData, the data-only update path:
// it leaves name/priority/isActive untouched by construction and re-seals
// credentials, where the full-row UpdateProviderConnection would write back
// the hydrated plaintext apiKey and revert a concurrent rename or toggle.
func (h *DashboardHandler) writeTokenStock(r *http.Request, conn *models.ProviderConnection, stock *tokenStock) error {
	fields, err := connectionDataFields(conn.Data)
	if err != nil {
		return err
	}
	psd, err := providerSpecificFields(fields)
	if err != nil {
		return err
	}
	if stock == nil {
		if _, ok := psd["tokenStock"]; !ok {
			return nil // nothing stored; DELETE stays idempotent
		}
		delete(psd, "tokenStock")
	} else {
		raw, err := json.Marshal(stock)
		if err != nil {
			return fmt.Errorf("marshal token stock: %w", err)
		}
		psd["tokenStock"] = raw
	}
	psdRaw, err := json.Marshal(psd)
	if err != nil {
		return fmt.Errorf("marshal providerSpecificData: %w", err)
	}
	fields["providerSpecificData"] = psdRaw
	data, err := json.Marshal(fields)
	if err != nil {
		return fmt.Errorf("marshal connection data: %w", err)
	}
	return h.Repo.UpdateConnectionData(r.Context(), conn.ID, string(data))
}

// loadConnectionForTokenStock resolves the {id} path param to a connection,
// writing the 400/404/500 itself. ok=false means the response is done.
func (h *DashboardHandler) loadConnectionForTokenStock(w http.ResponseWriter, r *http.Request) (*models.ProviderConnection, bool) {
	id := getURLParam(r, "id")
	if id == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing connection id")
		return nil, false
	}
	conn, err := h.Repo.GetProviderConnectionByID(id)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return nil, false
	}
	if conn == nil {
		handlerutil.WriteJSONError(w, http.StatusNotFound, "connection not found")
		return nil, false
	}
	return conn, true
}

// normalizeCreatedTokenStock validates a tokenStock block arriving inside
// providerSpecificData on connection creation (the add-key modal records
// the purchased stock with the key) and re-stamps its baseline: a brand
// new connection has no usage, so baselineUsage is zero and baselineAt is
// now, whatever the client claimed. Returns false when the block is
// malformed — refusing beats storing a stock the estimate cannot read.
// A missing block is fine (stock tracking is optional).
func normalizeCreatedTokenStock(psd map[string]any) bool {
	raw, ok := psd["tokenStock"]
	if !ok || raw == nil {
		return true
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return false
	}
	var stock tokenStock
	if err := json.Unmarshal(encoded, &stock); err != nil {
		return false
	}
	if stock.Input < 0 || stock.Output < 0 || stock.Cache < 0 {
		return false
	}
	if stock.Input == 0 && stock.Output == 0 && stock.Cache == 0 {
		return false
	}
	stock.BaselineAt = time.Now().UTC().Format(time.RFC3339)
	stock.BaselineUsage = db.TokenUsageTotals{}
	psd["tokenStock"] = stock
	return true
}

// HandleSetConnectionTokenStock handles PUT /api/connections/{id}/token-stock.
// Body: {"input": N, "output": N, "cache": N} — the purchased stock. Setting
// (or editing) re-bases: current lifetime usage becomes the baseline, so
// only usage from this moment on draws the stock down.
func (h *DashboardHandler) HandleSetConnectionTokenStock(w http.ResponseWriter, r *http.Request) {
	conn, ok := h.loadConnectionForTokenStock(w, r)
	if !ok {
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "failed to read body")
		return
	}
	defer r.Body.Close()

	var req db.TokenUsageTotals
	if err := json.Unmarshal(body, &req); err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON: input, output and cache must be integers")
		return
	}
	if req.Input < 0 || req.Output < 0 || req.Cache < 0 {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "input, output and cache must be >= 0")
		return
	}
	if req.Input == 0 && req.Output == 0 && req.Cache == 0 {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "at least one of input, output, cache must be > 0")
		return
	}

	usage, err := h.Repo.ConnectionTokenUsage(r.Context(), []string{conn.ID})
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	baseline := usage[conn.ID] // zero when the connection has no usage yet

	stock := tokenStock{
		Input:         req.Input,
		Output:        req.Output,
		Cache:         req.Cache,
		BaselineAt:    time.Now().UTC().Format(time.RFC3339),
		BaselineUsage: baseline,
	}
	if err := h.writeTokenStock(r, conn, &stock); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	view := tokenStockViewOf(stock, baseline)
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":         conn.ID,
		"stock":      view.Stock,
		"baselineAt": view.BaselineAt,
		"used":       view.Used,
		"remaining":  view.Remaining,
	})
}

// HandleDeleteConnectionTokenStock handles DELETE /api/connections/{id}/token-stock.
// Removing a stock that was never set is a no-op success.
func (h *DashboardHandler) HandleDeleteConnectionTokenStock(w http.ResponseWriter, r *http.Request) {
	conn, ok := h.loadConnectionForTokenStock(w, r)
	if !ok {
		return
	}
	if err := h.writeTokenStock(r, conn, nil); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok", "id": conn.ID})
}

// HandleGetProviderTokenStock handles GET /api/connections/token-stock?provider=<id>.
// Returns the stock estimate for every connection of the provider that has
// one set; connections without a stock are omitted. One batched usage query
// covers the whole provider (§4.A).
func (h *DashboardHandler) HandleGetProviderTokenStock(w http.ResponseWriter, r *http.Request) {
	provider := providers.ResolveAlias(strings.TrimSpace(r.URL.Query().Get("provider")))
	if provider == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing provider query parameter")
		return
	}

	conns, err := h.Repo.GetProviderConnections(provider, false)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	stocks := make(map[string]tokenStock)
	ids := make([]string, 0, len(conns))
	for _, conn := range conns {
		if conn == nil {
			continue
		}
		if stock, ok := readTokenStock(conn); ok {
			stocks[conn.ID] = stock
			ids = append(ids, conn.ID)
		}
	}

	usage, err := h.Repo.ConnectionTokenUsage(r.Context(), ids)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	views := make(map[string]tokenStockView, len(stocks))
	for id, stock := range stocks {
		views[id] = tokenStockViewOf(stock, usage[id])
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"provider": provider,
		"stocks":   views,
	})
}
