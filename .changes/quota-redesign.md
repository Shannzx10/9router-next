### Quota tracker redesign and compact hidden-quota rows

- **One framed header** with the title, live account count, refresh cadence and
  the provider/account/status filters on a divider row, matching the Usage and
  Combos pages instead of the previous loose toolbar.
- **Provider groups are framed collapsible panels** with a recessed
  `bg-surface-2/30` body grid, so two accounts sit side by side from `md` and
  stack one-per-row on a phone. Each account card names the account (the group
  already names the provider), shows the plan badge and keeps its actions on a
  single header row.
- **Quota rows are compact** (`text-[10px]` counts, `h-1` bar, `py-1.5` cells)
  and the hide (eye) action now sits on the name line at the top right of the
  row instead of trailing the row at the bottom on mobile. Rows use a two-column
  grid on small screens (name + action, then bar, counts and reset time spanning
  both columns) and collapse back to one flex row at `sm`.
- **Hidden quota rows are a single wrapping strip** inside the account card:
  an `HIDDEN · n` label followed by one restore chip per hidden row, plus
  `Show all` when more than one is hidden. The old horizontal scroller pushed a
  scrollbar over the last quota row and clipped names at the card edge; chips now
  wrap. `Show all` restores every hidden key for that account in a single
  settings write so the card does not flicker through intermediate states.
- **Demo quota data hook** (dashboard only): a connection whose `data` carries
  `mockQuotas` (optionally `mockPlan`) short-circuits `GET /api/usage/{id}` with
  that payload. Connections without the field are untouched, so the hook is
  inert on a real install.
- **Dialogs go through the shared `Modal`** so the reset-credit chooser and the
  GLM reset-card chooser match the rest of the dashboard (framed header, icon,
  scrollable body, footer actions) instead of carrying a hand-rolled overlay,
  and deleting an account now asks through `ConfirmModal` rather than the
  browser's native `confirm()`.

Verified with `cd web && bun run build`, `bun test src scripts` (1135 pass),
`bun run ratchet:svelte` (0 unresolved identifiers, 0 errors),
`go test ./internal/handlers/dashboard/...` and `go test ./internal/proxy/executor/`.
Desktop and Pixel-width layouts checked in a live Chromium session against a
gateway seeded with demo connections, including 1- and 2-hidden-row cards.
