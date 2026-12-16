### Fixed

- **Playground "Models" KPI counts routable models, not the catalog.**
  The Chat Playground header read its total from the jailbreak model
  catalog (`ListModeCatalog`, the full static dump of every provider),
  so a gateway serving 4 Hoonify models displayed 1980. It now counts
  what its own model picker offers — connected providers, opted-in
  no-auth providers, and combos — via the shared `countPickerModels`
  helper over the same picker inputs, so the number matches
  `/v1/models` publication. The jailbreak catalog endpoint itself is
  unchanged: bulk-arm binding deliberately lists the full catalog so
  presets can be bound before a provider is connected, and the
  Jailbreak page carries no model-total KPI.

  Operator-requested, not upstream parity.
