package dashboard

import (
	json "encoding/json/v2"
	"math"
	"net/http"
	"strings"
	"time"

	"9router/proxy/internal/handlerutil"
	"9router/proxy/internal/mlai"
	"9router/proxy/internal/models"
	"9router/proxy/internal/providers"
)

// ML AI run-token usage: each login mints a run token that lives 12 hours and
// carries a 40M-token budget ("budget" inside the run token itself). The
// upstream has no balance API to read what is left, so the card's number is an
// estimate derived from the gateway's own usage ledger since the current run
// token was minted (expiresAt - 12h).
//
// "used" counts fresh input + output only. promptTokens in the ledger is
// cache-inclusive, and a long agentic conversation re-reads mostly cached
// context (89M of a 93M-prompt run was cache hits): counting the cached reads
// made a run that had spent ~4.5M fresh tokens read 92M/40M at 100%. Cached
// reads are reported separately in "cached". Usage of the same run outside
// this gateway is invisible, and the UI says so.
type mlaiUsageConnectionView struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	IsActive     bool    `json:"isActive"`
	Used         int64   `json:"used"`
	Cached       int64   `json:"cached"`
	Remaining    int64   `json:"remaining"`
	UsedPct      float64 `json:"usedPct"`
	RunStartedAt string  `json:"runStartedAt"`
	ExpiresAt    string  `json:"expiresAt,omitempty"`
}

func mlaiRunWindow(conn *models.ProviderConnection, now time.Time) (start time.Time, expiresAt string) {
	if conn != nil && strings.TrimSpace(conn.Data) != "" {
		var data struct {
			ExpiresAt string `json:"expiresAt"`
		}
		if err := json.Unmarshal([]byte(conn.Data), &data); err == nil {
			raw := strings.TrimSpace(data.ExpiresAt)
			if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
				return parsed.UTC().Add(-mlai.RunTokenLifetime), raw
			}
		}
	}
	// No mint time on the row (e.g. a manually imported key): fall back to a
	// rolling 12-hour window so the estimate still has a defined boundary.
	return now.UTC().Add(-mlai.RunTokenLifetime), ""
}

// HandleGetMlaiUsage handles GET /api/connections/mlai-usage?provider=mlai.
// Every connection's estimate is one batched CTE query over the ledger; the
// window start differs per connection because each run token was minted at a
// different moment.
func (h *DashboardHandler) HandleGetMlaiUsage(w http.ResponseWriter, r *http.Request) {
	provider := providers.ResolveAlias(strings.TrimSpace(r.URL.Query().Get("provider")))
	if provider == "" {
		provider = "mlai"
	}
	if provider != "mlai" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "no ML AI usage estimate for provider "+provider)
		return
	}
	conns, err := h.Repo.GetProviderConnections("mlai", false)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	now := nowUTC()
	sinceByID := make(map[string]string, len(conns))
	type window struct {
		start, expires string
	}
	windows := make(map[string]window, len(conns))
	for _, conn := range conns {
		if conn == nil {
			continue
		}
		start, expires := mlaiRunWindow(conn, now)
		windows[conn.ID] = window{start: start.UTC().Format(time.RFC3339), expires: expires}
		sinceByID[conn.ID] = windows[conn.ID].start
	}
	usage, err := h.Repo.ConnectionTokenUsageTotalsSince(r.Context(), sinceByID)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	limit := mlai.RunTokenBudget
	rows := make([]mlaiUsageConnectionView, 0, len(conns))
	for _, conn := range conns {
		if conn == nil {
			continue
		}
		name := ""
		if conn.Name != nil {
			name = *conn.Name
		}
		totals := usage[conn.ID]
		used := totals.Input + totals.Output
		remaining := max(limit-used, 0)
		pct := 0.0
		if limit > 0 {
			pct = math.Min(float64(used)/float64(limit)*100, 100)
		}
		win := windows[conn.ID]
		rows = append(rows, mlaiUsageConnectionView{
			ID:           conn.ID,
			Name:         name,
			IsActive:     conn.IsActive == 1,
			Used:         used,
			Cached:       totals.Cache,
			Remaining:    remaining,
			UsedPct:      pct,
			RunStartedAt: win.start,
			ExpiresAt:    win.expires,
		})
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"provider":    "mlai",
		"limit":       limit,
		"connections": rows,
	})
}
