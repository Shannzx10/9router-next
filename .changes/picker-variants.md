### Fixed

- **Enabled prompt-injection variants appear in the shared model
  picker.** A variant such as `glm-5.3-uncensored` was published in
  `/v1/models` (5 models) but absent from `ModelPickerModal`, so the
  Playground picker and its Models KPI showed 4. `loadPickerExtras`
  now also fetches `GET /api/prompt-injection`, and
  `resolveModelPickerGroups` offers enabled variants in a Variants
  group with capability icons from the backing model, mirroring
  `appendVariants`: offered even when the backing provider is
  unconnected, skipped when a combo owns the name. Disabled variants
  are not offered. The prompt-injection editor (`target="injection"`)
  excludes variants so one cannot back another. Combo member, key
  policy, judge, router, and Playground pickers all gain variants;
  `countPickerModels` includes them, so the Playground KPI matches
  `/v1/models`.

  Operator-requested, not upstream parity.
