### Media Providers — dashboard redesign and catalog mount fix

- **Redesigned the media provider surfaces** to the approved page register: a
  page-head card with the kind icon, title, count and connection/active/model
  totals; a search box and status pills above the grid; framed panels with
  `text-[10px] uppercase tracking-wider` labels, inset icon tiles and dashed
  empty states. Applies to the six index pages (`embedding`, `image`, `tts`,
  `stt`, `video`, `systemone`), the combined `/media-providers/web` page, every
  provider detail page, and the no-auth proxy card.
- **Fixed the index grid rendering empty on a fresh load.** The provider
  catalog is a plain array fetched after the view mounts; a `$derived` read of it
  cached the empty list for the life of the view, so media pages shipped
  "No providers found" on a cold load (the media e2e suite was red on base for
  exactly this: 0 cards, no Stability AI link). `catalogLoaded` is now passed
  from `App` into `MediaKindView`/`MediaWebView` and is a dependency of the
  derived provider list, so the grid fills when the catalog lands.
- **Split `MediaProviderDetail` (1310 → ~330 lines)** into
  `MediaConnectionsPanel` (round-robin strategy, priority reorder, per-kind
  enable, add/edit/delete), `MediaModelsPanel` (test/copy per model) and
  `MediaExampleCard` (endpoint, connection picker, run + cURL/response). The
  two old row components the detail inlined (`MediaConnectionCard`,
  `MediaModelCard`) are removed rather than left unreferenced. The
  TTS/STT example cards keep their own provider-specific controls and now use
  the same framed shell.
- **Replaced hand-rolled dialogs with the shared `Modal`/`ConfirmModal`.** Add
  Connection, Edit Connection, the TTS language picker, combo create/manage and
  combo delete all go through the shared components, so Escape closes only the
  topmost dialog and a destructive action asks for confirmation with context
  instead of `window.confirm`. `Modal` now exposes `role="dialog"` +
  `aria-modal` + `aria-label`, which the previous markup lacked.
- **Web Search/Fetch combos are manageable from the page**: create a combo,
  add/remove provider models, rename, and delete with confirmation. The active
  default badge still follows the `search-combo`/`fetch-combo` naming convention
  used by the request resolver.
- **Provider cards no longer nest a switch inside a link.** The card is an
  overlay anchor with the enable/disable `Toggle` above it in its own stacking
  context, so the switch is keyboard-operable and Enter on it does not navigate.
- **The Example runner and its cURL snippet share one body builder**
  (`mediaExample.ts`). They were two copies of the same per-kind payload, so the
  snippet the operator copied could disagree with what the Run button sent; the
  new unit test pins the body, endpoint and model qualification for every kind.
- **Verified**: `bun run build` 1996 KB → 375 KB brotli / 503 KB gzip;
  `bun run ratchet:svelte` 0 errors; `bun test src scripts` 1156 pass;
  `bunx oxlint --deny-warnings` clean; `go test ./web/...` ok.
  New `web/e2e/mediaProvidersFilter.test.ts` (4 tests) drives the real gateway:
  search narrows and restores the grid, the Connected filter shows the empty
  state and Clear filters restores it, the detail page keeps Connections/Models/
  Example and a named round-robin switch, and deleting a combo opens a
  confirmation dialog whose Cancel keeps the combo. On the base commit the same
  page reports 0 search boxes, 0 status pills and no exact `Models` heading, so
  the new tests fail there. Existing `mediaAddConnection`, `mediaProviderDeeplink`,
  `modalEscapeStack`, `promptInjectionWorkflow` and `promptInjectionVariant`
  e2e suites pass, and `mediaProvidersFilter`'s four tests fail on the base
  commit as described above.
- **Sanity-checked live**: all six kind indexes render their provider cards
  (25 image, 20 embedding, 17 TTS, 8 STT, 5 video, 6 System One), the combined
  web page renders 24 search plus 7 fetch providers, and every detail page
  exposes Connections/Models/Example, with no horizontal overflow at 390 px.
