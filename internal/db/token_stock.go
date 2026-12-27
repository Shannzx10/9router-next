package db

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/samber/lo"
)

// TokenUsageTotals is one connection's lifetime token consumption split the
// way per-key providers (Hoonify) sell it: fresh input, output, and cache
// reads are three separate stocks, so they are three separate counters.
type TokenUsageTotals struct {
	Input  int64 `json:"input"`
	Output int64 `json:"output"`
	Cache  int64 `json:"cache"`
}

// ConnectionTokenUsage sums lifetime token usage per connection in ONE
// batched statement over the whole id list (AGENTS.md §4.A: never a query
// per row). idx_uh_conn serves the IN list; the tokens JSON is read per
// matching row because the cached split lives only there.
//
// promptTokens is cache-INCLUSIVE (the OpenAI shape every executor
// normalizes to), so fresh input is prompt minus cached, clamped at zero
// per row for providers whose prompt count excludes cache reads — without
// the clamp one such row would subtract input the connection never spent.
// The clamp is a CASE, not MAX(a, b): SQLite's two-argument MAX is a scalar
// function PostgreSQL does not have (§4.H dual-engine).
//
// Only successful rows count. Both insert paths (chat, media) write status
// 'success'; 'ok' is the legacy/upstream spelling the rest of the ledger
// already treats as success (usage.go's error count, the COALESCE default).
// A failed request's row, if one ever lands with partial token counts, did
// not draw down a purchased stock the way a completed one did, and counting
// it would make the remaining-stock estimate drift below what the provider
// actually billed.
//
// Connections with no usage rows are absent from the result; callers read
// the zero TokenUsageTotals for them.
func (r *Repo) ConnectionTokenUsage(ctx context.Context, ids []string) (map[string]TokenUsageTotals, error) {
	out := make(map[string]TokenUsageTotals, len(ids))
	ids = lo.Uniq(lo.Compact(ids))
	if len(ids) == 0 {
		return out, nil
	}

	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	query := `
SELECT
	connectionId,
	COALESCE(SUM(CASE WHEN promptTokens > cachedTokens THEN promptTokens - cachedTokens ELSE 0 END), 0),
	COALESCE(SUM(completionTokens), 0),
	COALESCE(SUM(cachedTokens), 0)
FROM (
	SELECT
		connectionId,
		COALESCE(promptTokens, 0) AS promptTokens,
		COALESCE(completionTokens, 0) AS completionTokens,
		CASE WHEN (` + sqlCachedTokensExpr + `) > 0 THEN (` + sqlCachedTokensExpr + `) ELSE 0 END AS cachedTokens
	FROM usageHistory
	WHERE connectionId IN (` + placeholders + `)
		AND status IN ('success', 'ok')
)
GROUP BY connectionId`

	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("Repo.ConnectionTokenUsage: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id string
		var totals TokenUsageTotals
		if err := rows.Scan(&id, &totals.Input, &totals.Output, &totals.Cache); err != nil {
			return nil, fmt.Errorf("Repo.ConnectionTokenUsage scan: %w", err)
		}
		out[id] = totals
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Repo.ConnectionTokenUsage iterate: %w", err)
	}
	return out, nil
}

// ConnectionTokenUsageSince is ConnectionTokenUsage narrowed to usage
// recorded at or after `since` (RFC3339, the gateway's own clock). Daily
// allowances (Inferway's free quota) reset on a fixed boundary, so the
// estimate for the current window must never include yesterday's rows.
// ConnectionTokenUsageTotalsSince is ConnectionTokenUsage narrowed to a
// per-connection start timestamp. ML AI run tokens are each minted at a
// different moment, so one shared `since` would mis-count sibling runs. One
// VALUES CTE answers the whole provider page without a query per row
// (AGENTS.md §4.A), reusing the same fresh/cache split as ConnectionTokenUsage.
//
// The split is what makes ML AI's 40M-token per-run budget readable: the run
// token itself carries "budget": 40000000, and promptTokens in the ledger is
// cache-inclusive. A long conversation re-reads mostly cached context, so
// summing promptTokens+completionTokens showed 92M on a run that had spent
// only ~4.5M fresh tokens and was still serving. Callers count Input+Output
// against the budget and report Cache on the side.
func (r *Repo) ConnectionTokenUsageTotalsSince(ctx context.Context, sinceByConnection map[string]string) (map[string]TokenUsageTotals, error) {
	out := make(map[string]TokenUsageTotals, len(sinceByConnection))
	ids := make([]string, 0, len(sinceByConnection))
	for id, since := range sinceByConnection {
		if strings.TrimSpace(id) == "" || strings.TrimSpace(since) == "" {
			continue
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return out, nil
	}
	sort.Strings(ids)
	rows := make([]string, len(ids))
	args := make([]any, 0, len(ids)*2)
	for i, id := range ids {
		rows[i] = "(?, ?)"
		args = append(args, id, sinceByConnection[id])
		out[id] = TokenUsageTotals{}
	}
	query := `WITH w(connectionId, since) AS (VALUES ` + strings.Join(rows, ",") + `)
SELECT connectionId,
	COALESCE(SUM(CASE WHEN promptTokens > cachedTokens THEN promptTokens - cachedTokens ELSE 0 END), 0),
	COALESCE(SUM(completionTokens), 0),
	COALESCE(SUM(cachedTokens), 0)
FROM (
	SELECT w.connectionId AS connectionId,
		COALESCE(u.promptTokens, 0) AS promptTokens,
		COALESCE(u.completionTokens, 0) AS completionTokens,
		CASE WHEN (` + sqlCachedTokensExpr + `) > 0 THEN (` + sqlCachedTokensExpr + `) ELSE 0 END AS cachedTokens
	FROM w
	LEFT JOIN usageHistory u
		ON u.connectionId = w.connectionId
		AND u.timestamp >= w.since
		AND u.status IN ('success', 'ok')
)
GROUP BY connectionId`
	result, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("Repo.ConnectionTokenUsageTotalsSince: %w", err)
	}
	defer func() { _ = result.Close() }()
	for result.Next() {
		var id string
		var totals TokenUsageTotals
		if err := result.Scan(&id, &totals.Input, &totals.Output, &totals.Cache); err != nil {
			return nil, fmt.Errorf("Repo.ConnectionTokenUsageTotalsSince scan: %w", err)
		}
		out[id] = totals
	}
	if err := result.Err(); err != nil {
		return nil, fmt.Errorf("Repo.ConnectionTokenUsageTotalsSince iterate: %w", err)
	}
	return out, nil
}

func (r *Repo) ConnectionTokenUsageSince(ctx context.Context, ids []string, since string) (map[string]TokenUsageTotals, error) {
	out := make(map[string]TokenUsageTotals, len(ids))
	ids = lo.Uniq(lo.Compact(ids))
	if len(ids) == 0 {
		return out, nil
	}

	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	query := `
SELECT
	connectionId,
	COALESCE(SUM(CASE WHEN promptTokens > cachedTokens THEN promptTokens - cachedTokens ELSE 0 END), 0),
	COALESCE(SUM(completionTokens), 0),
	COALESCE(SUM(cachedTokens), 0)
FROM (
	SELECT
		connectionId,
		COALESCE(promptTokens, 0) AS promptTokens,
		COALESCE(completionTokens, 0) AS completionTokens,
		CASE WHEN (` + sqlCachedTokensExpr + `) > 0 THEN (` + sqlCachedTokensExpr + `) ELSE 0 END AS cachedTokens
	FROM usageHistory
	WHERE connectionId IN (` + placeholders + `)
		AND timestamp >= ?
		AND status IN ('success', 'ok')
)
GROUP BY connectionId`
	args := make([]any, 0, len(ids)+1)
	for _, id := range ids {
		args = append(args, id)
	}
	args = append(args, since)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("Repo.ConnectionTokenUsageSince: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id string
		var totals TokenUsageTotals
		if err := rows.Scan(&id, &totals.Input, &totals.Output, &totals.Cache); err != nil {
			return nil, fmt.Errorf("Repo.ConnectionTokenUsageSince scan: %w", err)
		}
		out[id] = totals
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Repo.ConnectionTokenUsageSince iterate: %w", err)
	}
	return out, nil
}
