package chat

import (
	"context"
	"strings"

	json "encoding/json/v2"

	"9router/proxy/internal/handlers/shared"
	"9router/proxy/internal/models"
	"9router/proxy/internal/providers"
)

// Per-key catalogue providers (ProviderMeta.PerKeyModels, e.g. Hoonify) scope
// their catalogue to the API key: each connection is a subscription to a
// different model, and the key's own /models answer is the only truth about
// what it serves. Ordinary providers treat every connection as interchangeable
// for every model, which here would hand a Qwen request to the GLM key and
// draw an upstream refusal — so candidate selection filters by each key's
// discovered model set, the same way codex accounts are filtered by their
// enabledModels pin (filterConnectionsByEnabledModels).
//
// The set comes from the machinery that already exists: an operator pin
// (enabledModels) when one is set, otherwise the per-connection live catalog
// (resolveLiveCatalog, cached per credential). No new discovery path is
// introduced, and a key bought for a model the registry has never heard of
// routes correctly the moment its /models answer is fetched.

// connectionServedModels returns the model ids one connection's key serves.
// known is false when the set could not be determined (live discovery failed
// or has not run): the caller must not read that as "serves nothing", because
// a catalogue outage would then take the whole provider down with it.
func (h *ChatHandler) connectionServedModels(ctx context.Context, conn *models.ProviderConnection, provider string) (map[string]bool, bool) {
	if conn == nil {
		return nil, false
	}
	if pinned := parseConnectionModelData(conn).EnabledModels(); len(pinned) > 0 {
		served := make(map[string]bool, len(pinned))
		for _, id := range pinned {
			// A pin may carry the provider qualifier (hoonify/zai-org/GLM-5.3);
			// the routed model id never does, so index both spellings.
			served[id] = true
			served[stripModelPrefix(id, provider, providers.GetProviderAlias(provider))] = true
		}
		return served, true
	}
	var connData shared.ConnectionData
	if conn.Data != "" {
		_ = json.Unmarshal([]byte(conn.Data), &connData)
	}
	live := h.resolveLiveCatalog(ctx, conn, &connData, provider)
	if len(live) == 0 {
		return nil, false
	}
	served := make(map[string]bool, len(live))
	for _, m := range live {
		served[m.ID] = true
	}
	return served, true
}

// servedModelMatch reports whether a discovered set contains the routed
// model. Exact first; the case-insensitive fallback covers an operator pin
// typed in a different case than the upstream id (zai-org/glm-5.3), which
// must not strand the only key that serves the model.
func servedModelMatch(served map[string]bool, model string) bool {
	if served[model] {
		return true
	}
	for id := range served {
		if strings.EqualFold(id, model) {
			return true
		}
	}
	return false
}

// filterConnectionsByPerKeyCatalog drops the connections of a per-key
// provider whose key does not serve the requested model.
//
// A connection whose set is known and lacks the model is always dropped —
// that is the guarantee the feature exists for. A connection whose set is
// unknown (discovery failed) is dropped only when another connection is
// proven to serve the model; when nothing is proven, the unknowns stay as
// candidates so a catalogue outage degrades to the old try-and-fall-back
// behaviour instead of refusing every request. When every set is known and
// none serves the model the result is empty and the caller reports that no
// key serves it, rather than spending a request on a certain refusal.
func (h *ChatHandler) filterConnectionsByPerKeyCatalog(ctx context.Context, provider string, conns []*models.ProviderConnection, model string) []*models.ProviderConnection {
	if model == "" || !providers.IsPerKeyModelsProvider(provider) {
		return conns
	}
	var proven, unknown []*models.ProviderConnection
	for _, c := range conns {
		if c == nil {
			continue
		}
		served, known := h.connectionServedModels(ctx, c, provider)
		switch {
		case known && servedModelMatch(served, model):
			proven = append(proven, c)
		case !known:
			unknown = append(unknown, c)
		}
	}
	if len(proven) > 0 {
		return proven
	}
	return unknown
}

// perKeyConnectionServesModel is the single-connection form used for a
// client-pinned connection: false only when the key's set is known and the
// model is not in it. An unknown set keeps the pin eligible, mirroring the
// unknown handling in filterConnectionsByPerKeyCatalog.
func (h *ChatHandler) perKeyConnectionServesModel(ctx context.Context, conn *models.ProviderConnection, model string) bool {
	if conn == nil || model == "" || !providers.IsPerKeyModelsProvider(conn.Provider) {
		return true
	}
	served, known := h.connectionServedModels(ctx, conn, conn.Provider)
	return !known || servedModelMatch(served, model)
}
