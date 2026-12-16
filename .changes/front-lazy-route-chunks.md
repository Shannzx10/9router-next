### Changed
- **The four heaviest views now ship as lazily-imported route chunks
  instead of riding the initial bundle (§6.F/§6.G).** The SPA had zero
  route-level code splitting — every view imported statically by
  `App.svelte`/`ConnectionsView.svelte`, so first paint carried code an
  operator may never open: the 5,923-LoC `ProviderDetailView` (mounted only
  after a provider is selected), the 2,416-LoC `JailbreakView` (hidden from
  the nav by default), the 2,263-LoC `ProfileSettingsView` and the
  1,511-LoC `ProxyPoolsView` — 4,177 LoC in total.
  Each static import became Svelte 5's native async-component form —
  `{#await import('...') then mod}<mod.default /></...>` — no legacy
  `svelte:component`, no new dependency; Vite emits one chunk per view and
  the existing precompress step already serves their `.br`/`.gz` siblings
  through `go:embed all:dist`.
  - **Measured wire impact (main JS): 1,848,845 → 1,342,232 raw,
    350,505 → 260,902 brotli — first-paint JS down 89,603 B (−26%).**
    The deferred chunks brotli-measure 62,850 (ProviderDetailView),
    23,853 (Jailbreak), 15,500 (ProfileSettings) and 10,478 (ProxyPools).
    The honest trade-off: a session that visits *all four* views pays
    ≈23 KB br more than the monolith did (per-chunk compression +
    wrappers) — first paint wins that back 4× over for the default-entry
    operator who never opens them.
  - **Gated per §6.H with the live suite**: the five e2e files covering
    these surfaces (personaTester, sidebarVisibility, gatewayRestartCard,
    proxyPoolsRelayMenuSurface, providerCopyModelPrefix) stayed 11/11 —
    each view demonstrably mounts through its lazy chunk in the real
    browser. `make vet-svelte` stays at 0 errors and `bun test src scripts`
    at 1235 pass.
