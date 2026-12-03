# Changelog

All notable changes to **9router-next** are documented here. Work merged since
the latest release lives in [`.changes/`](.changes/) and is folded into this
file at each release.

## [v1.0.0] - 2026-12-03

The first release under the **9router-next** name — the gateway continues from
the 9router-go codebase (see Credits in [`README.md`](README.md)), with the
dashboard rebuilt into its own design.

### Added

- **Theme families.** The dashboard appearance is chosen in
  **Settings → Display**: Material You (default), Classic, Night Owl, or
  Sakura. Each family is a complete dark appearance.
- **Header notifications.** A bell in the top bar collects actionable warnings
  (starting with the Endpoint security notices) with badge counts and
  per-warning actions.
- **Search bookmarks & recents.** Starring a page in the search palette
  bookmarks it; the palette's empty state lists the last 5 visited pages and
  up to 5 bookmarks.
- **Ribbon loader.** A new animated loading ribbon replaces the old
  connecting screen and the changelog spinner.
- **Playground starter prompts.** Four one-tap starters (explain, code,
  translate, summarize) that fill the composer without sending.

### Changed

- **Endpoint page redesigned.** Connection cards for Local / Tunnel /
  Tailscale, API Keys and API Endpoint as cards with a 10px radius, four
  separate stat boxes (Active / Requests / Paused / Unused) that filter and
  sort the key list, and a full key detail panel (limits, budget, model
  access, activity) on expand.
- **Create / Edit API Key are one full-policy form.** Presets, rate limits,
  budgets, access & expiry in a single modal; bulk key generation was removed.
- **Playground redesigned as a chat workspace.** Session setup rail +
  conversation stage, and model selection through the same picker modal the
  Combos page uses.
- **Providers overview redesigned.** Totals header (Providers / Connections /
  Errors), status filter chips, collapsible section cards, and provider cards
  whose status is a dot + count line (errors / connected) — raw error text
  lives on the detail page only.
- **Header slimmed down.** The page icon, title and description left the top
  bar; search is a round icon button; Donate, Changelog and the logout notice
  share the house modal style.

### Removed

- **Light/dark mode.** Every theme family is a single dark appearance, so the
  mode toggle and all light surfaces were removed.
- **Sidebar pinning.** Pins were replaced by search bookmarks (existing pins
  migrate automatically).
- **Bulk API key generation** from the create-key flow.

### Fixed

- **Error styling token.** `--color-error` was missing from the design
  tokens, so every `bg-error` / `text-error` / `border-error` utility
  generated nothing; error dots and borders now render.
- **Providers overview catalog freeze.** The OAuth / Free Tier / API Key
  sections could render empty on first landing because the provider catalog
  loads asynchronously into a non-reactive array; the sections now react when
  the catalog arrives.
- **Notifications store reactivity.** The notification bell could stay empty
  while warnings existed; the store now uses reactive Map/Set collections.
