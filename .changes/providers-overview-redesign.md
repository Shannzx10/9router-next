# Redesign the Providers overview (/providers)

The overview grid gets the 9router-next page treatment the Endpoint and
Playground pages already use; provider detail pages (/providers/*) are
untouched.

- A page head card (10px radius, Endpoint register) with the page title, a
  one-line description, and totals counted over everything: providers
  shown on this page, stored connections, and connections in an error
  state.
- Search and the status filter move into one toolbar card; the filter
  select becomes status chips (All / Connected / Error / Disabled / Not
  Connected).
- Each category (Custom, OAuth, Free Tier, API Key) is now a card with an
  icon chip header, a count pill, and a one-line description; the card
  grids go three-across instead of four so the richer cards fit.
- ProviderCard is rebuilt: provider artwork at lg size, one status line
  (dot + sentence) instead of the badge cluster, and a footer with the
  connection count, API-type pill, and an Open affordance. The
  enable/disable toggle and its persistence behaviour are unchanged.
  Error state is only counted on the card ("6 errors · 41 connected") —
  the raw error text is never quoted there; it stays on the detail page.

Each section card can be minimized and expanded (chevron in its header);
all sections start expanded. A minimized card shows only its icon, title,
count, and description — the section actions (Test All, Add Custom
Provider, Import) and the provider list hide until it is expanded again.

Root-cause fix (same day): the card's error state first rendered with a
white frame and no status dot. The theme never defined a `--color-error`
token (only `--color-danger`), so every `bg-error` / `text-error` /
`border-error` utility in the app generated nothing — the dot was
transparent and the border fell back to currentColor. index.css now
defines `--color-error` with the danger red, which also repairs the same
classes on every other surface that uses them (Playground error banner
included).

Bug fix (same day): on a fresh landing on /providers, the OAuth, Free
Tier, and API Key sections never appeared until a detail page was opened
and closed. PROVIDER_CATALOG is a plain array filled in place after the
grid first renders, so the catalog deriveds evaluated once against the
empty array, tracked no reactive dependency (their filter callbacks never
ran), and froze empty. The grid now gates those deriveds on a reactive
catalog-ready flag, flipped when the inflight-shared
loadProviderCatalog() settles — the same workaround App.svelte already
documents for its own catalog lookups.
