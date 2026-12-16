### Fixed

- **Prompt Injection variants stay visible in `/v1/models` for keys
  allowlisted to the backing provider.** Dispatch resolves a variant to
  its backing before matching the per-key allowlist, so a key restricted
  to e.g. `hoonify/*` could call `glm-5.3-uncensored` (backed by
  `hoonify/zai-org/GLM-5.3`) — but the listing filter matched the variant
  entry only by its own name (and a synthetic `variant/<name>`), so the
  variant was callable yet invisible, breaking the listing/dispatch
  agreement `access.go` exists to keep. Variant entries now carry their
  backing (never serialized) and the listing filter offers it as a match
  candidate, exactly as dispatch does. Variant entries also publish the
  backing's `context_length`, `max_completion_tokens` and
  `thinking_levels`, which they previously omitted.

  Operator-reported, not upstream parity (variants are the 9Router Pro
  port).
