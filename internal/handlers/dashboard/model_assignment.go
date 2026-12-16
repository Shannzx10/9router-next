package dashboard

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"9router/proxy/internal/handlerutil"
	"9router/proxy/internal/models"
	"9router/proxy/internal/providers"
)

// Model assignment for per-key providers (Hoonify): each key unlocks one
// catalog model, and the dashboard shows exactly one tab per catalog
// model — there is no "Other" tab for a key to fall into. That only works
// if every connection carries a durable assignment, so this endpoint
// heals the ones that do not: a legacy key grouped by its display name
// alone (or renamed past recognition, e.g. the GLM key renamed "HG 1")
// gets its model proven from the key's own /models answer and persisted
// as the enabledModels pin — the same pin routing filters on, so tab and
// router can never disagree. The legacy name match is the fallback when
// discovery cannot answer; a key neither path can place is reported
// unresolved rather than guessed, and the edit dialog's model dropdown
// is the operator's manual assignment path.

// connectionModelPin reads the durable assignment already stored on a
// connection: the enabledModels pin, then assignedModel. Either counts
// as assigned only when it names a catalog model. It returns the pin in
// catalog-canonical case plus whether the stored form already matched
// exactly: provider model ids can be case-sensitive upstream (Hoonify
// serves google/gemma-4-31B-it, the lowercase guess 404s), so a pin
// written before the catalog case was corrected must be rewritten, not
// merely recognised.
func connectionModelPin(conn *models.ProviderConnection, catalog map[string]string) (canonical []string, exact bool) {
	fields, err := connectionDataFields(conn.Data)
	if err != nil {
		return nil, false
	}
	psd, err := providerSpecificFields(fields)
	if err != nil {
		return nil, false
	}
	if raw, ok := psd["enabledModels"]; ok {
		var pinned []string
		if json.Unmarshal(raw, &pinned) == nil {
			exact = true
			for _, id := range pinned {
				trimmed := strings.TrimSpace(id)
				if canon, ok := catalog[strings.ToLower(trimmed)]; ok {
					canonical = append(canonical, canon)
					if trimmed != canon {
						exact = false
					}
				}
			}
			if len(canonical) > 0 {
				return canonical, exact
			}
		}
	}
	if raw, ok := psd["assignedModel"]; ok {
		var assigned string
		if json.Unmarshal(raw, &assigned) == nil {
			trimmed := strings.TrimSpace(assigned)
			if canon, ok := catalog[strings.ToLower(trimmed)]; ok {
				// assignedModel is not the pin routing filters on, so it
				// is never "exact": the caller materialises enabledModels.
				return []string{canon}, false
			}
		}
	}
	return nil, false
}

// discoveredCatalogModels intersects a connection's live /models answer
// with the provider catalog, in catalog order. A per-key subscription
// answers with its single model; pinning every catalog model it proves
// keeps routing honest if a key ever unlocks more than one.
func discoveredCatalogModels(live map[string]bool, provider string, catalog []string) []string {
	var out []string
	for _, id := range catalog {
		if live[providers.DeprecationKey(provider, id)] {
			out = append(out, id)
		}
	}
	return out
}

// nameCatalogModel is the legacy fallback: a key named after its model
// ("GLM-5.3", "Qwen3.6-27B key 2") matches the catalog id's last
// segment. Display names that differ from the id segment ("Gemma 4 31B"
// vs gemma-4-31B-it) are the frontend grouping's job; discovery is the
// primary path here and answers for those keys directly.
func nameCatalogModel(name string, catalog []string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" {
		return ""
	}
	for _, id := range catalog {
		segment := id
		if i := strings.LastIndex(id, "/"); i >= 0 {
			segment = id[i+1:]
		}
		segment = strings.ToLower(segment)
		if n == segment || n == strings.ToLower(id) || strings.HasPrefix(n, segment+" ") {
			return id
		}
	}
	return ""
}

// writeModelPin merges the enabledModels pin into the connection's data
// blob and persists through UpdateConnectionData, preserving every other
// field (apiKey, tokenStock, …) byte for byte — the same discipline as
// writeTokenStock.
func (h *DashboardHandler) writeModelPin(r *http.Request, conn *models.ProviderConnection, modelIDs []string) error {
	fields, err := connectionDataFields(conn.Data)
	if err != nil {
		return err
	}
	psd, err := providerSpecificFields(fields)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(modelIDs)
	if err != nil {
		return fmt.Errorf("marshal enabledModels: %w", err)
	}
	psd["enabledModels"] = raw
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

// HandleAssignPerKeyModels handles
// POST /api/connections/model-assignment?provider=<id>.
//
// For every connection of a per-key provider without a durable model
// assignment, prove the model from the key's live catalogue (falling
// back to the legacy name match) and persist the enabledModels pin.
// Idempotent: assigned connections are skipped, so the dashboard may
// call it whenever it groups a provider whose keys lack pins.
func (h *DashboardHandler) HandleAssignPerKeyModels(w http.ResponseWriter, r *http.Request) {
	provider := providers.ResolveAlias(strings.TrimSpace(r.URL.Query().Get("provider")))
	if provider == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing provider query parameter")
		return
	}
	if !providers.IsPerKeyModelsProvider(provider) {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "provider is not a per-key provider")
		return
	}
	catalog := providers.KnownCapabilityModels(provider)
	if len(catalog) == 0 {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "provider has no known catalog models")
		return
	}
	catalogByLower := make(map[string]string, len(catalog))
	for _, id := range catalog {
		catalogByLower[strings.ToLower(id)] = id
	}

	conns, err := h.Repo.GetProviderConnections(provider, false)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	assigned := make(map[string][]string)
	unresolved := []string{}
	for _, conn := range conns {
		if conn == nil {
			continue
		}
		if canonical, exact := connectionModelPin(conn, catalogByLower); len(canonical) > 0 {
			if exact {
				continue
			}
			// Case-only drift (or an assignedModel never materialised as
			// the routing pin): rewrite canonically, no probe needed —
			// the catalog already proves the intended model.
			if err := h.writeModelPin(r, conn, canonical); err != nil {
				handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
				return
			}
			assigned[conn.ID] = canonical
			continue
		}
		var modelIDs []string
		if live, ferr, listable := h.fetchLiveModelIDs(r, conn); ferr == nil && listable {
			modelIDs = discoveredCatalogModels(live, provider, catalog)
		}
		if len(modelIDs) == 0 && conn.Name != nil {
			if id := nameCatalogModel(*conn.Name, catalog); id != "" {
				modelIDs = []string{id}
			}
		}
		if len(modelIDs) == 0 {
			unresolved = append(unresolved, conn.ID)
			continue
		}
		if err := h.writeModelPin(r, conn, modelIDs); err != nil {
			handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		assigned[conn.ID] = modelIDs
	}

	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"provider":   provider,
		"assigned":   assigned,
		"unresolved": unresolved,
	})
}
