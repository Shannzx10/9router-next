### Fixed

- **Per-key model tabs are exactly the catalog models — no "Other" tab —
  and renaming a key can no longer orphan it.** Keys added before the
  Hoonify model tabs existed carry no `enabledModels` pin, so their tab
  assignment came from the display name alone: renaming the GLM key to
  "HG 1" dropped it out of the GLM tab. Grouping now returns exactly one
  tab per catalog model; a connection whose model is still unresolved is
  shown in the first tab (visible, never hidden) while assignment heals
  it. Healing is server-side: `POST /api/connections/model-assignment`
  proves each unpinned key's model from its own live `/models` answer
  (legacy name match as fallback when discovery cannot answer) and
  persists the `enabledModels` pin — the same pin routing filters on —
  preserving name, token stock and every other stored field. The
  provider page calls it whenever a key lacks a pin. The Edit
  Connection dialog also gains the add modal's model dropdown for
  per-key providers, seeded from the current assignment; every save
  writes the pin, so a rename through the dialog persists the
  assignment in the same payload, and a key discovery cannot place can
  be reassigned explicitly. Unresolved keys are reported, never guessed.

  Operator-reported, not upstream parity.
