### Usage dashboard redesign (Overview, Details, Cache, Compression)

- **One framed header per section.** Usage, Request details, Cache Analytics and
  Compression Analytics now share a single card: title, one-line description and
  the window selector on the right, with the section tabs on a divider row
  underneath. The old dropdown `SectionMenu` is replaced on this page by an
  inline tab strip (`role="tablist"`), so every section is one click away and the
  current one is always visible.
- **KPI tiles** use the shared `rounded-[10px]` panel with a `text-[10px]`
  uppercase label, a tinted icon chip, a `text-[22px]` value and a one-line hint,
  instead of the previous mixed-size cards.
- **Panels**: Provider topology, Recent requests, Combo flow, Usage trend,
  Breakdown, per-client-key usage, heatmap and node health all use the same
  header (icon chip + title + count + one action) and the same table rhythm
  (`text-[10px] uppercase tracking-wider` heads, `py-2.5` rows).
- **Provider topology**: node artwork now sits on a tinted tile with the icon
  inset on all sides (the sidebar treatment) instead of an edge-to-edge square;
  the router-core node gets an opaque surface so the connector line no longer
  shows through its label, and it is hidden behind the empty state when no
  provider has traffic.
- **Provider topology on touch**: the card owns its gestures now (`touch-none`),
  so a one-finger swipe pans the map instead of scrolling the dashboard, and two
  fingers pinch-zoom around their midpoint. The ring radius and node cards shrink
  under 520px so the whole map is in view on a phone before anything is dragged,
  with a small "Drag · pinch" hint on compact screens.
- **Request detail modal** moved onto the shared `lib/ui/Modal.svelte` shell with
  a footer Close button; long account/provider values truncate instead of
  stretching the table.
- **Cache and Compression** stat rows and hourly trend panels got the same tile
  and panel-heading treatment, with labels shortened so they never wrap at
  narrow widths.

Verified with `cd web && bun run build`, `bun test src scripts` (1135 pass),
`bun run ratchet:svelte` (0 errors) and `go test ./web/...`. Layout checked in a
live Chromium session against a gateway seeded with demo usage rows.
