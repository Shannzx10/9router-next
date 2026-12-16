### Changed
- **e2e modernization, batch 2: the key-list suites follow the redesign, and
  the bulk-create suite retires with the feature it guarded.**
  - `mobileApiKeys`: the endpoint's key list is cards at every width — the
    old dual-render model (table above `md`, `ul.md:hidden` below) no longer
    exists, so the layout probe reads the one list that ships
    (`ul.grid`). "The cards list replaces the table below md" is now "the
    key list is cards at every width" (0 tables), the 1440px group pins the
    card list at desktop width instead of "the table is restored", and the
    pause assertion waits on the card's own status label rather than body
    text (the filter bar says "Paused" from first paint, so the old
    body-scope wait returned before the pause landed). 5 failing → 7
    passing.
  - `bulkKeys`: deleted with the bulk-create dialog it guarded. The
    redesigned create flow is single-key-plus-policy, batch *actions* on
    existing keys live in the selection batch bar (pinned by apiKeys'
    "pauses every selected key at once"), and no `Bulk` tab or
    `#bulk-keys-input` exists anywhere in the SPA. When a bulk-create
    surface returns, its suite returns with it.
  - Verified: the four files in this slice (plus the port meta-test) run
    21/21 green against the real gateway in Chromium.
