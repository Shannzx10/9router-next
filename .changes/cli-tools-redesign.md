### CLI & IDE tools redesign

- **One framed header** carries the terminal icon chip, the page title with a
  live tool count, a one-line subtitle and the scan / install-state actions,
  matching the Usage, Providers and Quota tracker pages. Category tabs
  (`all`, `cli`, `ide`, `gui`) and the search field moved into a divider row
  inside the same card, so narrowing the list no longer competes with the
  actions that act on it.
- **Each tool is a framed `rounded-[10px]` card**: an inset logo tile, a status
  pill (installed / available), the category label, a two-line description and
  a footer naming the config type (`env`, `file`, `guide`, `manual`) with the
  single `Configure` verb on the right. Grid is one column on a phone, two at
  `md` and three at `lg`, so 28 cards stay scannable at Pixel width.
- **The empty state is the shared dashed panel** with a clear-filter action
  instead of a bare line of text.
- **The configure dialog now uses the shared `Modal`** (framed header, icon,
  scrollable body, footer actions). The env / step guide inside it was
  rewritten as labelled blocks with a copy action per snippet, and the Hermes
  settings card, the pi model editor and the config form were restyled to the
  same tokens.
- Demo tool logos and the install scanner are unchanged; only presentation and
  the modal shell moved.

Verified with `cd web && bun run build` (1944 KB → 368 KB brotli),
`bun run ratchet:svelte` (0 unresolved identifiers, 0 errors) and
`bun test src scripts` (1135 pass, 0 fail). Desktop 1440 and Pixel 390 checked
in a live Chromium session: 28 cards render, category tabs and search filter,
the empty state appears on a no-match query, and both dialog tabs open with no
horizontal overflow or console errors.
