# Changelog

All notable changes to **9router-next** are documented here. Work merged since
the latest release lives in [`.changes/`](.changes/) and is folded into this
file at each release.

## [Unreleased]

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
- **Provider detail pages rebuilt.** The header carries the provider toggle
  beside the title with Connections / Errors / Models as their own stat row;
  the registry notice box holds the provider's one action button (Get API
  Key / Sign up), and the Connections card groups its accounts under Active /
  Error / Banned tabs with compact rows — status and cooldown as matching
  dot badges, priority beside the name, and enable/disable plus proxy
  assignment inside the row's single menu. Selection and the
  test-one-by-one sweep act per tab, the card's actions live in one header
  menu, and the empty state is plain text: every action appears exactly
  once, in the bottom action row.
- **One Models card for every provider.** Custom compatible nodes use the
  registered providers' card — uniform tiles, one Filters panel with the
  capability filters folded into the sort dropdown, per-model probes in the
  shared test state — with the node's own workings (custom rows of every
  kind, aliases) handled underneath. On a node the tile × disables into the
  Disabled models pills instead of deleting; permanent removal is the batch
  bar's Delete selected. Duplicated actions were removed wherever the
  standard card already had one (Import from /models, Test all, Remove all,
  Check All Models, Disable dead models, the FREE badge, the overview's
  stub Test All buttons).
- **Model capabilities are Auto or Manual.** Edit Model and the capability
  editor share one pin store: Auto follows detection, On/Off pins a value
  (Vision, Reasoning, Jailbreak, and the editor's other fields) and
  overrides it — a manual Off now truly disables a detected capability.
  Saved custom-model flags publish into detection immediately, so filters,
  icons and editors agree without a reload.
- **Every provider dialog speaks one language.** All modals on the provider
  pages (add/edit connection, add/edit model, capability editor, export,
  share, custom headers, OAuth connect, risk notice, Apply Proxy, Free Pi)
  sit on the shared Modal shell with sectioned boxes and footer action bars,
  and every native browser confirm/alert is replaced by the shared confirm
  dialog and toasts. The Import from /models staging panel keeps its wide
  layout but shares the same header and dismiss mechanics.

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
- **Provider pages on direct load.** Opening or refreshing a provider URL
  directly could freeze the overview on an empty catalog, lose the
  capability map and icons, miss connection quotas, and report a saved
  Vision flag as "Auto: off" until an unrelated page warmed the data; all
  of these first-load races are fixed.
- **Quota-exhausted connections file under Error.** Their badge and tab now
  agree (short rate-limit locks stay in Active), and the shared
  "no browser found" sign-in error no longer sends DeepSeek Web users to
  gemini.google.com.
- **Changelog fallback points home.** When no local changelog ships with
  the binary, the dashboard now fetches the 9router-next changelog instead
  of the upstream projects'.
