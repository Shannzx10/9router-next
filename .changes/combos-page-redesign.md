### Changed

- **Combos page follows the next dashboard surface language.** The strategy
  explanation moved into a 10px surface card with an inline definition list and
  the single Create Combo action; the search field and selection bar use
  `rounded-lg`/`rounded-[10px]` on `bg-bg`/`bg-surface` with `border-border`
  instead of the old black/white translucent light-theme classes. Empty states
  are centered with a 44px brand-tinted icon, a title, and one sentence — no
  second Create/Clear button, because the header action and the search field's
  own clear control already exist. Combo cards and capacity-adapter cards now
  use the 10px page radius, and the bulk-strategy failure reports through the
  app toast instead of `alert()`.
