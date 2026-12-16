package db

import (
	"context"
	"testing"
)

func TestConnectionTokenUsage(t *testing.T) {
	repo, cleanup := setupAnalyticsTestDB(t)
	defer cleanup()

	seed := func(connID string, prompt, completion int, status, tokens string) {
		t.Helper()
		if err := repo.InsertUsageHistory("hoonify", "glm", connID, "key", "/v1/chat/completions",
			prompt, completion, 0, status, prompt+completion, "{}", tokens); err != nil {
			t.Fatalf("seed usage for %s: %v", connID, err)
		}
	}

	// conn-a: prompt is cache-inclusive, so input = 1000-800, cache = 800.
	seed("conn-a", 1000, 50, "success", `{"prompt_tokens":1000,"completion_tokens":50,"cached_tokens":800}`)
	// Legacy 'ok' rows count as success.
	seed("conn-a", 100, 10, "ok", `{}`)
	// A failed row must not draw down the stock.
	seed("conn-a", 9999, 9999, "error", `{"cached_tokens":9999}`)
	// conn-b: cached exceeds prompt (provider reporting prompt cache-exclusive);
	// input clamps at zero instead of going negative.
	seed("conn-b", 200, 5, "success", `{"cached_tokens":800}`)
	// conn-c has no rows at all and must be absent, not zero-filled by SQL.

	got, err := repo.ConnectionTokenUsage(context.Background(), []string{"conn-a", "conn-b", "conn-c", "conn-a", ""})
	if err != nil {
		t.Fatalf("ConnectionTokenUsage error = %v, want nil", err)
	}
	want := map[string]TokenUsageTotals{
		"conn-a": {Input: 300, Output: 60, Cache: 800},
		"conn-b": {Input: 0, Output: 5, Cache: 800},
	}
	if len(got) != len(want) {
		t.Fatalf("ConnectionTokenUsage = %v, want %v", got, want)
	}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("ConnectionTokenUsage[%q] = %+v, want %+v", id, got[id], w)
		}
	}
}

func TestConnectionTokenUsageEmptyIDs(t *testing.T) {
	repo, cleanup := setupAnalyticsTestDB(t)
	defer cleanup()

	for _, ids := range [][]string{nil, {}, {""}} {
		got, err := repo.ConnectionTokenUsage(context.Background(), ids)
		if err != nil {
			t.Fatalf("ConnectionTokenUsage(%v) error = %v, want nil", ids, err)
		}
		if len(got) != 0 {
			t.Errorf("ConnectionTokenUsage(%v) = %v, want empty map", ids, got)
		}
	}
}
