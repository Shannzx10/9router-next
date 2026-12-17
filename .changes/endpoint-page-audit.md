### Changed
- **Endpoint page audit: every control verified live, no dead ends.**
  Walked each interactive surface of `/dashboard/endpoint` in a real browser:
  - **Local row**: Show/Hide URL toggles the address, Copy URL puts the full
    `…/v1` endpoint on the clipboard, Settings opens the tunnel settings modal
    whose Global/Cloudflare/Tailscale tabs each render distinct content; the
    hide-unused switch round-trips `PUT /api/settings` (200) and back.
  - **Tunnel row**: Enable issues `POST /api/tunnel/enable`; on a fresh gateway
    the backend refuses with `security required: enable "Require API key"`
    and that sentence is rendered on the card — the control answers instead
    of dead-clicking.
  - **Tailscale row**: Enable hits the dashboard-password guard and shows its
    own sentence; `GET /api/tunnel/tailscale-check` answers 200 with platform
    facts. Both Enable rows are now pinned in `web/e2e/endpointLayout.test.ts`
    (the card must show the gateway's answer).
  - **API keys**: search filters the list, the card expands with the policy's
    limit rows, and the kebab lists Edit / Regenerate / Pause / Delete.
  - Code pass: every function in `EndpointView.svelte` has a call site (no dead
    handlers), and `maskUrl`'s unused argument was dropped.
- **The "Require API key" switch the tunnel guard points to now exists in the
  UI.** Enabling Tunnel/Tailscale refused with `security required: enable
  "Require API key"`, but no screen rendered that switch: the only control that
  could flip it was a notice shown *after* a tunnel was already on — a deadlock.
  It now sits in the tunnel settings modal → Global tab → Dashboard access,
  beside "Allow dashboard access via tunnel", and round-trips through
  `PUT /api/settings` (pinned by the same e2e suite).
- **Tunnel/Tailscale error lines wrap instead of truncating.** The card's
  status row clipped the gateway's sentences behind an ellipsis in the narrow
  connection columns; they now break across lines so the operator reads the
  whole answer. The e2e guard test asserts the line is not horizontally
  clipped (`scrollWidth <= clientWidth`).
