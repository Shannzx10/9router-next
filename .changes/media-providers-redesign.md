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
- **Verified**: `bun run build` 2000 KB → 375 KB brotli / 504 KB gzip;
  `bun run ratchet:svelte` 0 errors; `bun test src scripts` 1186 pass;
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
- **Second pass — the surfaces the first pass skipped.**
  - The `/media-providers/web` page gets the same search box and status pills
    as the per-kind pages, one bar above both sections with visible/total count
    chips and a `Clear filters` empty state. Its provider cards get the
    enable/disable switch too, so a provider no longer has to be opened to be
    turned off.
  - The card switch is now **per service**, matching the detail panel: it
    writes `providerSpecificData.disabledKinds` for the page's kind and leaves
    `isActive` alone. The old provider-wide toggle silenced chat for the same
    account from a Text-to-Image page, and the card's badge, dimming and status
    filter now read the same per-kind state (`isConnectionKindEnabled`),
    including the legacy top-level `disabledKinds` and the whole-media flag.
  - `NoAuthProxyCard` goes through `api.getProxyPools`/`api.getSettings`/
    `api.updateSettings` instead of raw `fetch` calls, and a failed load or save
    raises a notification instead of a `console.error` the operator never sees.
  - Old `/media-providers/combo/:id` bookmarks redirect to the web page with a
    toast naming where combos live, instead of landing there silently while the
    address bar kept a URL for a page that never existed.
  - A media deep link naming a provider the catalog does not know (typo, or a
    removed provider) rewrites the URL to the kind index instead of rendering
    the index under a detail URL.
  - New live tests: `mediaPerKindToggle` (the switch sends `disabledKinds:
    ['image']`, never `isActive`, and survives a reload), `mediaWebView`
    (search narrows/restores both sections, six status pills, combo deep-link
    redirect + toast) and `mediaTtsExample` (the language picker is a named
    dialog Escape closes). All five tests across the three files fail on the
    base commit for markup reasons (no search box, no dialog role, no
    redirect); they pass on this branch, together with the rest of the media,
    modal and prompt-injection suites (31 tests / 12 files).

