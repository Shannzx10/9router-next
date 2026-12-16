### Added

- **Add-key modal for per-key providers picks the model and records stock
  up front.** For Hoonify, the modal (single and bulk alike) now shows a
  model dropdown — preselected from the model tab it was opened from —
  plus Input/Output/Cache token-stock fields prefilled with the operator's
  $10 subscription formula per model (one 1M/1M/1M block, remainder spent
  all-in cache ≫ input ≫ output: GLM-5.3 2M/1M/15M, Qwen3.6-27B
  4M/2M/15M, Gemma 4 31B 15M/5M/70M, Inkling Small 7M/3M/29M). Switching
  model re-prefills the stock and the default name only while the operator
  has not typed their own; clearing all three stock fields skips tracking.
  The chosen model is written as the `enabledModels` pin (the modal now
  owns the pin — the provider page no longer overrides it with the active
  tab) and the stock as `providerSpecificData.tokenStock`. On create, the
  backend validates that block and re-stamps its baseline server-side
  (zero usage, now), refusing a malformed stock with 400. Other providers'
  add modal is unchanged.

  Operator-requested, not upstream parity.
