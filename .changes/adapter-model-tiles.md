### Changed

- **Vision/Audio pool models use the Providers-detail model tiles.** Each model
  is a `rounded-lg border-border` tile with a `smart_toy` mark, a monospace id
  chip, capability icons, and the same mobile-visible/desktop-hover
  reorder/remove affordance as the provider model rows. The pool's **Add Model**
  action is the same dashed `border-primary/40` tile used on the provider detail
  page, sharing the two/three-column flex-wrap grid instead of a separate button.
  Verified in Kitesurf at 390px (full-width tile, Add Model tile, no horizontal
  scroll) and desktop widths.
