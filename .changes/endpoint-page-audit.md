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
