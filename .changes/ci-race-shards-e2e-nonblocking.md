### Changed

- **The race detector runs as two round-robin package shards.** It was the
  longest CI job (17.1 minutes on the last run), and `internal/handlers/chat`
  plus `internal/handlers/dashboard` sit next to each other in `go list` order;
  a contiguous split would put both slow packages on one runner. Alternating
  packages separates them, and the job now reports `Race detector (1/2)` and
  `(2/2)`.
- **Dashboard E2E is non-blocking while the redesign is in progress.** The
  suite still asserts the pre-redesign selectors (`Available Models`, the
  removed light/dark menu, `ADVANCED FEATURES`, …), so it reports selector drift
  rather than a regression. The job still runs and publishes the failures, but
  `continue-on-error` keeps the run green until every page has its updated
  suite; remove it when the redesign is complete (AGENTS §6.H).
