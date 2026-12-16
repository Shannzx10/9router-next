### Added

- **Per-key connections can track an estimated token stock.** Hoonify (the
  per-key provider) exposes no usage/subscription endpoint — its docs list
  none and `/v1/usage`-style probes all 404 — so the gateway now estimates
  locally: the operator enters the Input/Output/Cache stock bought for a
  key, and the model tab shows remaining bars (amber under 20%, red under
  5%) computed from usage this gateway recorded since the stock was set.
  Setting or editing stock snapshots the connection's current usage counters
  as the baseline, so earlier traffic is never double-subtracted. Cache
  spend comes from the recorded `cached_tokens` (prompt tokens are
  cache-inclusive, so input spend is prompt minus cached). Labelled an
  estimate in the UI: usage outside this gateway is not counted. New
  dashboard endpoints `GET /api/connections/token-stock?provider=`,
  `PUT|DELETE /api/connections/{id}/token-stock`; stock lives in
  `providerSpecificData.tokenStock`, no schema change.

  Operator-requested, not upstream parity.
