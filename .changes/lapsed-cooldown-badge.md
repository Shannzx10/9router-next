### Fixed

- **A lapsed model cooldown no longer badges forever.** A transient
  5-minute cooldown record was never removed once its window passed: the
  success path refuses to erase an *active* cooldown and a catalogue sync
  deliberately skips cooldowns, so the row outlived its window and the
  dashboard kept showing "Cooling down" — and counting the model in
  "N deprecated" — on a model that was serving fine. Reads now prune a
  cooldown whose `cooldownUntil` has passed (`GetModelDeprecation` /
  `ListModelDeprecations`, so `GET /api/models/deprecations` and the sync
  path agree), the dashboard cache applies the same rule client-side so a
  badge lapses on schedule without a refetch, and the provider page's
  deprecated count only counts permanent (`gone`/`retired`) records, not
  cooldowns. The deprecated / cooling-down badges are also text-only now —
  the exclamation icon made them oversized next to the model rows.
