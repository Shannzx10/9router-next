### Fixed

- **Hoonify models now price at Hoonify's published rates.** The pricing
  tables had no Hoonify rows: Gemma 4 31B (`google/gemma-4-31B-it`) and
  Inkling Small (`thinkingmachines/Inkling-Small`) matched no canonical or
  pattern row and recorded $0 cost, while GLM-5.3 and Qwen3.6-27B fell
  through to the global `glm-5*` / `qwen*` pattern rates instead of
  Hoonify's. A provider-scoped `hoonify` block in `providerPricing` now
  carries the operator-verified per-1M input/output/cache-read rates
  (GLM-5.3 1.40/4.40/0.18, Qwen3.6-27B 0.32/3.20/0.15, Gemma 4 31B
  0.12/0.38/0.09, Inkling Small 0.50/1.20/0.10). Provider-scoping keeps
  other providers' pricing for the same families untouched (e.g.
  commandcode's GLM-5.3 cache read stays 0.26); reasoning and
  cache-creation rates are unpublished by Hoonify, so they stay zero and
  fall back to output/input as upstream does.

  Operator-reported rates, verified against Hoonify; not upstream parity
  (Hoonify is an operator-requested provider).
