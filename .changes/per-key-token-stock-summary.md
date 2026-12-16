### Added

- **Token stock by model summary card for per-key providers.** Above the
  Connections card, Hoonify's page now totals the estimated
  Input/Output/Cache stock across each model's keys — one block per
  catalog model with remaining/total bars (same amber-under-20% /
  red-under-5% thresholds as the per-key bars), key count, and a muted
  empty state for models with no keys or no stock set. Keys without
  stock configured count toward the key count but not the sums, and a
  partially tracked model says so ("1 of 2 keys tracked") instead of
  reading as fully covered. Reuses the existing
  `GET /api/connections/token-stock?provider=` response and the model-tab
  grouping; no new backend. Aggregation is pure
  (`aggregateModelTokenStock`) and unit-tested; the per-key e2e now also
  asserts the card renders the totals and survives reload.

  Operator-requested, not upstream parity.
