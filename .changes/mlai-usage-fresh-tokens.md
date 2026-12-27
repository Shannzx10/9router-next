### ML AI run-token usage counts fresh tokens, not cached prompt reads

- The ML AI run-token budget card and per-connection bars now count fresh
  (uncached) input + output tokens against the 40,000,000-token per-run budget
  instead of summing cache-inclusive `promptTokens`. On a long agentic
  conversation most of the prompt is cache reads, so the old sum read
  `92M / 40M (100%)` with "0 tokens left" while the run still served fine.
- `GET /api/connections/mlai-usage` now returns fresh/total fields from the
  same per-connection window, plus a separate `cached` count; the dashboard
  shows cached prompt tokens reused from cache on the side and explicitly says
  they are excluded from the estimate.
- Added `Repo.ConnectionTokenUsageTotalsSince` (batched per-connection VALUES
  CTE, reusing the fresh/cache split and `sqlCachedTokensExpr`), replacing
  `ConnectionTokenTotalsSince`.
- Covered by updated Go handler test (cached 800 excluded from used),
  `mlaiUsage.test.ts` aggregate test, and the `mlaiLogin` e2e card assertions.
