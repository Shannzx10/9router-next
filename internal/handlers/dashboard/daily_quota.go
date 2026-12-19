package dashboard

import (
	"math"
	"net/http"
	"strings"
	"time"

	"9router/proxy/internal/db"
	"9router/proxy/internal/handlerutil"
	"9router/proxy/internal/providers"
)

// Daily free quota: some providers (Inferway) give a free daily allowance per
// account per model and expose NO API to read what is left (/key, /usage,
// /balance, /quota all answer 404). The only honest source is the gateway's
// own usage ledger: token-equivalents spent since the window reset, weighted
// the way the vendor meters them (input 1x, cached input 0.15x, output 6x).
//
// The figure is an ESTIMATE: usage of the same key outside the gateway is
// invisible here, so the card that renders it must say so.

// dailyQuotaLimit is the free allowance in token-equivalents per account per
// day, for the providers that meter one.
var dailyQuotaLimit = map[string]int64{
	"inferway": 2_000_000,
}

// nowUTC is a variable so tests can freeze the clock.
var nowUTC = time.Now

// TokenEquivalents weights recorded usage the way the allowance is metered:
// fresh input 1x, cached input 0.15x, output 6x. db.TokenUsageTotals reports
// input WITHOUT the cached part, so the three fields are disjoint and each is
// weighted exactly once.
func TokenEquivalents(t db.TokenUsageTotals) float64 {
	return float64(t.Input) + 0.15*float64(t.Cache) + 6*float64(t.Output)
}

// dailyQuotaWindowStart is the most recent reset boundary (00:00 UTC).
func dailyQuotaWindowStart(now time.Time) time.Time {
	now = now.UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

// dailyQuotaConnectionView is one account's row in the quota card.
type dailyQuotaConnectionView struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	IsActive  bool    `json:"isActive"`
	Used      float64 `json:"usedEquivalents"`
	Remaining float64 `json:"remainingEquivalents"`
	UsedPct   float64 `json:"usedPct"`
}

// HandleGetProviderDailyQuota handles GET /api/connections/daily-quota?provider=<id>.
// One batched usage query covers every connection of the provider (§4.A);
// connections with no usage are still listed, at zero.
func (h *DashboardHandler) HandleGetProviderDailyQuota(w http.ResponseWriter, r *http.Request) {
	provider := providers.ResolveAlias(strings.TrimSpace(r.URL.Query().Get("provider")))
	if provider == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing provider query parameter")
		return
	}
	limit, ok := dailyQuotaLimit[provider]
	if !ok {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "no daily quota is metered for provider "+provider)
		return
	}

	conns, err := h.Repo.GetProviderConnections(provider, false)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	ids := make([]string, 0, len(conns))
	for _, conn := range conns {
		if conn != nil {
			ids = append(ids, conn.ID)
		}
	}

	windowStart := dailyQuotaWindowStart(nowUTC())
	usage, err := h.Repo.ConnectionTokenUsageSince(r.Context(), ids, windowStart.Format(time.RFC3339))
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	rows := make([]dailyQuotaConnectionView, 0, len(conns))
	for _, conn := range conns {
		if conn == nil {
			continue
		}
		name := ""
		if conn.Name != nil {
			name = *conn.Name
		}
		used := TokenEquivalents(usage[conn.ID])
		remaining := math.Max(float64(limit)-used, 0)
		pct := 0.0
		if limit > 0 {
			pct = math.Min(used/float64(limit)*100, 100)
		}
		rows = append(rows, dailyQuotaConnectionView{
			ID:        conn.ID,
			Name:      name,
			IsActive:  conn.IsActive == 1,
			Used:      used,
			Remaining: remaining,
			UsedPct:   pct,
		})
	}

	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"provider":    provider,
		"limit":       limit,
		"windowStart": windowStart.Format(time.RFC3339),
		"resetsAt":    windowStart.Add(24 * time.Hour).Format(time.RFC3339),
		"connections": rows,
	})
}
