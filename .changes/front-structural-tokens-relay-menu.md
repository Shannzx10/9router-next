### Changed
- **Three stray structural surfaces now render on the design tokens (§6.C),
  pinned by a live-browser gate.** A repository-wide sweep found the
  structural violations — 566 palette usages are deliberate status colors
  (red 275 / amber 205 / green 68 / yellow 18), but three spots styled UI
  chrome with raw Tailwind defaults:
  - the Proxy Pools "Deploy Relay" dropdown (`ProxyPoolsView.svelte`)
    hand-rolled `border-black/10 bg-white dark:border-white/10
    dark:bg-zinc-900` — the dashboard pins `.dark` unconditionally
    (`lib/theme.ts`: every theme family is a dark appearance), so the menu
    always rendered on cold zinc-900 instead of the active family's
    surface, visibly off-family on Material You and worse on Sakura and
    Night Owl. It now uses `border-border bg-surface`, matching the
    established menu surface in `TopBar`.
  - the two bulk-select checkboxes in `ProviderDetailView.svelte`
    (`Select All` + per-row) carried `border-gray-300` and now carry
    `border-border`, like their sibling classes (`text-primary
    focus:ring-primary`) already did.
  Deliberately left alone: `QuotaTable.svelte`'s gray swatches (a data-viz
  color for the "no reading" quota state, documented in the component) and
  the seven hand-rolled `bg-gray-900 text-white` tooltips (one consistent
  pattern; folding them into a `lib/ui` Tooltip is its own PR).
- **The change is gated per §6.H.2 with the fail-on-base proof on record:**
  `web/e2e/proxyPoolsRelayMenuSurface.test.ts` opens the real menu in
  Chromium and asserts its computed background equals a live `bg-surface`
  probe element. Against the pre-fix binary it fails — the menu reads
  `oklch(0.21 0.006 285.885)` (Tailwind v4 zinc) while the probe reads
  `rgb(36, 30, 26)` (the family surface), and the oklch/rgb serialization
  difference means a raw palette value can never false-pass. After the
  swap it passes. Wire impact none: main JS brotli 350,505 bytes (§6.F).
