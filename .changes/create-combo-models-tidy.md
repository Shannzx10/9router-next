### Changed

- **The Models block in Create/Edit Combo is now a tidy panel.** A header with
  the model count, sort select, Add Models and Test Models controls sits above
  a `rounded-lg` framed pool. Each member is a provider-style tile: drag handle,
  index, status mark, monospace id chip, 12px capability glyphs with the provider
  tooltip, latency when alive, and mobile-visible/desktop-hover reorder/remove
  controls. The dead-model red border around the name is gone; the status icon
  carries that state. Verified in Kitesurf at 390px: two rows, no horizontal
  overflow, sort/Add Models/Test Models present.
