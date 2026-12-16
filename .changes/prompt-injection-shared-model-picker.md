### Fixed

- **Prompt Injection model choices use the shared Playground/Combos
  picker, so Hoonify models appear.** The variant editor (and the
  per-model / per-key+model editors) built its combobox options from
  `doc.models`, the backend static catalog (`ListModeCatalog`). Per-key
  providers such as Hoonify have no backend static catalog — each key
  discovers its one model live — so none of its four models were ever
  offered, even with 28 active connections. The editors now open the
  same `ModelPickerModal` as the Playground (new `injection` target,
  single-select; combos offered only for a variant backing, never for a
  per-model coordinate), fed by the same
  connections/combos/providerNodes props, so groups, search and counts
  match everywhere. Stored values are unchanged
  (`hoonify/zai-org/GLM-5.3`, combo names), so existing variants route
  as before. The stack preview keeps its combobox (variant names are
  legitimate requested models there) but unions the shared picker's
  model values into its options for the same reason.

  Operator-requested, not upstream parity.
