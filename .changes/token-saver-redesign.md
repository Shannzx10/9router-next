### Token saver page redesign

- **One framed header** with the title, a live "n of 12 layers on" count, and
  the recommended-preset action, replacing the previous loose `Card` heading.
- **Four summary tiles** (input, output, cache, hooks) count the switches that
  are actually on, so the page answers "what is running" without scrolling.
- **The single long card is split into four labelled groups** — input
  compression, output shaping, request hooks and caching — each module in its
  own framed panel with an inset icon tile, a status chip, a compact expand
  chevron and the toggle on the header row.
- **Module bodies are recessed panels** (`bg-surface-2/30`) with labelled
  controls: intensity pills, sliders, filter groups, prompt previews and the
  live test benches now sit in framed sub-panels instead of border-separated
  blocks.
- **Cache tuning is its own panel** shown when either cache is on, instead of
  being nested under the semantic-cache card.
- **The recommended-stack guide** is a collapsible panel that opens directly
  under the header it is toggled from, with three stage cards and the
  cache-friendly tip, rather than the old gradient banner.
- **Extras confirmation now uses the shared `ConfirmModal`**, matching the rest
  of the dashboard instead of a hand-rolled overlay. The Headroom setup dialog
  keeps the shared `Modal` shell but gains sectioned body boxes, labelled
  URL/timeout fields and a footer action bar.
- **Feedback lives next to the action**: copy buttons and Save prompt confirm in
  place, and both test benches surface a failed request inline instead of
  logging it to the console only.
- Verified with `bun run build`, `bun test src scripts` (1135 pass),
  `bun run ratchet:svelte` (0 errors), and a Chromium pass at 1440 px and
  390 px with no horizontal overflow, duplicate ids or console errors.
