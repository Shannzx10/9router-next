### One loading language: the ribbon replaces circular spinners

The boot overlay and the changelog dialog already said "loading" with the
twisted ribbon, while content sections said it with a circular spinner — the
dashboard spoke two visual languages for the same state. Every content-area
placeholder now uses the same ribbon.

- **New shared `LoadingBlock`** (`web/src/lib/ui/LoadingBlock.svelte`) wraps the
  existing `RibbonLoader` with an optional caption and a size/class pass-through,
  so a card body, a table body and a modal section share one loader.
- **Converted surfaces**: Usage dashboard (overview, chart, per-key table,
  request details), Cache Analytics, Plans, Quota tracker (card body, reset
  credits, reset cards), Prompt Injection, Model Breakers, Security guardrail
  policies, Skills, the Changelog and Update modals, every connection modal
  (model caps, header overrides, key export, Free-Pi sign-in), the API-key
  policy modal and the TTS example card.
- **The shared `Button` loading state is the ribbon too**, so a confirm dialog, a
  save action or a scan button waits in the same language as the page. The
  genuinely circular CSS borders on the login submit buttons, the Free-Pi
  "waiting for authorisation" line and the tunnel/tailscale status strip were
  replaced as well.
- **What stays an icon is a glyph that rotates next to its own label** — a
  refresh/save/test icon on a single control, not a surface waiting for data.

Verified with `cd web && bun run build`, `bun run ratchet:svelte` (0 errors) and
`bun test src scripts` (1135 pass, 0 fail). Live Chromium session with every
`/api/**` call delayed 3 s confirms `canvas` in the DOM and no `.animate-spin`
placeholder on the Usage, Quota, Cache, CLI, Plans and Security routes, and in
the CLI configure and changelog dialogs, at 1440 and 390 widths.
