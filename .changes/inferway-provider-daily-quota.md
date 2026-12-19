### Added
- **Inferway: built-in provider, model metadata, and a free daily-quota card.**
  - Registry entry `inferway` on the fork's own shelf (`nextOnly`), OpenAI
    compatible with a live catalogue at `/v1/models`, one connection per
    account (`PerKeyModels`, like Hoonify, because the free quota is per
    account per model).
  - `qwen/qwen4-35b-a3b-uncensored` pinned at a 1,048,576 context window and
    262,144 max output (vendor numbers; vision/tools not claimed before a live
    test). Pricing rows for post-quota usage ($0.048 input / $0.288 output /
    $0.0024 cache read per 1M).
  - **Free daily quota card** on the provider page (the Hoonify token-stock
    pattern): per account, equivalents used today, remaining of 2,000,000, a
    percent bar that turns amber under 20% remaining and red under 5%, and a
    reset clock (00:00 UTC / 07:00 WIB). It is explicitly labelled an
    estimate from gateway usage: the provider has no balance API
    (`/key`, `/usage`, `/balance`, `/quota` all 404), so key usage outside the
    gateway cannot be counted.
  - Token-equivalents weighting, confirmed from the vendor's own metering:
    fresh input 1x, cached input 0.15x, output 6x
    (`GET /api/connections/daily-quota?provider=inferway`, one batched usage
    query; `TestTokenEquivalents` pins the vendor's worked example:
    10,030 input with 9,216 cached + 17 output = 2,298.4 equivalents).

### Fixed
- The daily-quota read was registered only in the dashboard's tests-only route
  table, so the real server answered `405` and the card stayed on "Loading the
  quota estimate…" forever. The route is now mirrored in
  `internal/handlers/router.go` (where the token-stock mirror already warns
  about exactly this trap).
- Token stock is a Hoonify product only: a declarative `tokenStock` registry
  capability now gates the stock card, the row bars, and the Add/Edit key
  fields, so no other per-key provider (Inferway) renders Input/Output/Cache.

### Changed
- The quota display is restructured the way the Hoonify stock display is: the
  per-key numbers (used today, remaining of 2,000,000, small percent bar) sit
  on each connection row, and the card above is a TOTAL box over all keys
  (summed equivalents used, summed remaining, total percent bar, active-key
  count, next reset labelled 00:00 UTC / 07:00 WIB, amber under 20% remaining
  and red under 5%). The formula and the outside-the-gateway estimate label
  are unchanged.
