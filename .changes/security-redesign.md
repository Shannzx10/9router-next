### Security page redesign

- **One framed header** with the shield icon chip, the live policy count, an
  `Enforcing` / `Paused` pill and a one-line context, matching the Usage,
  Providers, Quota and CLI tools pages. The verbs (`Refresh`, `New policy`) sit
  on the right; the scope filter moved into a divider row as counted tabs
  (`All scopes`, `Global`, `Provider`, `Model`, `Chain`, `API key`), so an
  operator sees which scopes actually hold a rule before switching to them.
- **The four summary cards are the compact tile register** used by Token saver
  and Usage: uppercase label, inset icon chip, value and a one-line caption
  (vault cipher, sealed slots, rows awaiting sealing, policies enforcing). They
  read from the same API response as before — no new endpoint.
- **Credential vault and Guardrails became framed sections** with an inset icon,
  title, subtitle and their action (status pill / enforcement toggle) on the
  header row, and a recessed `bg-surface-2/30` body, replacing the old `Card`
  components.
- **Policies and audit log are framed table panels**: `text-[10px] uppercase
  tracking-wider` heads, `py-2.5` rows, rounded 10px in-cell pills for scope /
  detector / action, edit and delete as compact icon buttons. The audit log
  hides Direction below `sm` and Severity below `md`, and both tables scroll
  horizontally instead of overflowing on a phone.
- **Both empty states are the dashed panel** with an icon and a line explaining
  the consequence ("traffic at this scope passes through unscanned", "a match
  writes a row here once policies are enforcing") instead of a bare sentence.
- **The policy editor was rebuilt on the same register**: uppercase field
  labels on compact inputs and selects, detector chips, a framed custom-pattern
  list, and the shared `Modal` footer with an icon. The global error / notice
  banners are compact inline rows, the vault panel shows the ribbon while its
  status is read instead of claiming "unavailable", and the refresh button uses
  the ribbon loader.

Verified with `cd web && bun run build` (1950 KB → 368 KB brotli),
`bun run ratchet:svelte` (0 unresolved identifiers, 0 errors),
`bun test src scripts` (1135 pass) and `go test ./web/...`. Live Chromium
session at 1440 and 390 against a gateway seeded with four scoped policies:
tabs and counts correct, scope filter switches the table to one row and then to
the dashed empty state, edit + rename + delete round-trips, creating a policy
surfaces the 409 scope conflict in the new banner, no horizontal overflow and
no console errors. With every `/api/guardrails/**` call delayed 3 s the page
shows the ribbon (refresh + policies) and zero circular spinners.
