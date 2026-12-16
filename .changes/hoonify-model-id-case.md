### Fixed

- **Hoonify Gemma/Inkling model ids corrected to upstream case.**
  Hoonify ids are case-sensitive: the real ids are
  `google/gemma-4-31B-it` and `thinkingmachines/Inkling-Small`, while
  the catalog carried lowercase guesses (`gemma-4-31b-it`,
  `inkling-small`) that 404 upstream, leaving those models unpublished
  with deprecated badges. The per-key catalog, capability pins, and
  token-stock defaults now use the operator-verified ids (GLM
  `zai-org/GLM-5.3` and Qwen `Qwen/Qwen3.6-27B` were already correct).
  The model-assignment endpoint also heals existing pins: a pin that
  matches a catalog model only case-insensitively is rewritten to
  catalog case without probing upstream, so keys added under the old
  ids recover on the next dashboard grouping.

  Operator-reported and verified live against Hoonify, not upstream
  parity (Hoonify is an operator-requested provider).
