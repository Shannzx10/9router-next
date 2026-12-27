### Provider catalog refresh, ML AI thinking levels, and transient cooldown

- **sensenova-intl**: refreshed the published roster to `sensenova-6.9-flash`
  (1,048,576 context), `sensenova-6.8-flash` / `sensenova-6.8-flash-lite`
  (262,144), and the `sensenova-u1.6-lite` image model, with matching catalog
  entries in the dashboard.
- **Inferway / Abliteration**: added verified capability flags — Inferway
  `qwen/qwen4-35b-a3b-uncensored` gains vision, reasoning, tools and the
  `qwen` thinking format; the two `abliteration` large-flash models are declared
  with text+image input, 1,048,576 context and 262,144 max output.
- **ML AI**: declared `reasoning_effort` levels `none|low|medium|high` for
  `mlai-code` (with `ThinkingEffortSupported`), and clamped `max`/`ultra`
  requests onto the model's declared ceiling instead of sending an `xhigh` it
  rejects; transient ML AI 5xx responses park the single run-scoped connection
  for 15 seconds without writing the 5-minute model cooldown badge.
- Tests updated in `internal/providers`, `internal/thinking`, and
  `internal/handlers/chat`.
