### Fixed

- **Add-key modal model dropdown for per-key providers no longer snaps
  back.** The modal's open-reset `$effect` called `resetForm()`, which
  reads the very state it seeds (`selectedModelId`, `formName`,
  `catalogItem`, the `default*` props) — so those reads became effect
  dependencies and picking a model in the Hoonify dropdown re-ran the
  reset, restoring the tab-default model (and clearing the form). The
  dropdown rendered fine and the native picker opened, but no selection
  ever stuck. The reset now runs inside `untrack()`, so the effect
  depends only on `isOpen` and fires once per open. Same latent bug
  would have reset the form on name edits and catalog load.

  Operator-reported, not upstream parity.
