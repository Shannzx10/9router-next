### Changed
- **Endpoint page: one stacked column at every width.** The `/dashboard/endpoint`
  composition was a two-column grid on `xl` (connections in a fixed 370px rail,
  API keys beside it), which left a tall empty area under the shorter column on
  desktop while tablet and mobile filled their space. Connections now sit on
  top, API keys below, both full width at every breakpoint; with the rail gone
  the Local/Tunnel/Tailscale cards keep their three-across row on `lg` instead
  of collapsing to one narrow column at `xl`. The endpoint URL also renders in
  full (`…/v1`) at desktop now that its card is no longer 370px wide.
  Pinned by `web/e2e/endpointLayout.test.ts` (geometric assertion at 1440px:
  the API Keys heading shares the API Endpoint heading's x and starts below it).
