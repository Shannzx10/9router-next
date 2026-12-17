### Fixed
- **API key card: expanding it now loads its policy and budget (Svelte 5
  derived-signal race).** Found by the batch-6 e2e run, not by any static gate:
  the expanded detail stayed frozen on `Limits | Loading…` and issued no
  `/api/policies` or budget request at all, while `GET /api/keys/:id/budget`
  answered correctly (200, `armed: true`, right ceilings) when called by hand.
  Cause: the expander read `{@const expanded}` *after* calling
  `toggleExpanded()`. Svelte 5 compiles that const to a lazily-evaluated
  derived, so the read returned the post-toggle value, short-circuited the
  `if (!expanded)` guard, and `onExpand` never ran on expand (it ran on
  collapse instead). The handler now reads the set before mutating it
  (`const willExpand = !expandedIds.has(k.id)`). Pinned by
  `web/e2e/apiKeyBudgetRename.test.ts`, whose budget-card assertions time out
  on any binary built before the fix and pass after it.

### Changed
- **e2e modernization, batch 6: sixteen suites green again after the
  policy-era and picker redesigns.** Each suite was run solo, repaired against
  the live DOM, and re-run to a green cycle:
  - `apiKeyBudgetRename` (2) and `perKeyTokenStock` (2): key cards are
    `li` listitems; the kebab lives in the expanded panel (`openKeyMenu`); the
    bare `Add` trigger's accessible name carries the Material ligature
    (`/^add add$/i`); token-stock progressbars need `exact: true` because the
    summary card's bar name is a superset of the row bar's.
  - `modelImportNameConflict` (1) and `combo_expiry_first` (3): aligned with
    the per-row "Check Latest Models" flow and the combo-expiry card.
  - `webCookieProviderTile` (1): the tile prints `1 connected` in lower case
    beside its connection census; the counted-on-the-card contract (#352) is
    unchanged.
  - `requestDetailModal` (1): the Usage sections are `role="tab"` buttons.
  - `providerThinkingSelector` (2): the thinking `<select>` is a flex sibling
    of the "Models" header now, so it is addressed by its accessible name
    rather than the old heading-relative path.
  - `connectionIgnoreRateLimit` (2) and `freepiPollCadence` (1): same
    `add Add` ligature on the Add trigger.
  - `customModelEditDelete` (2): deletes confirm through the shared in-app
    `ConfirmModal` (click `Delete` in the dialog), not a native `confirm()`.
  - `playground` (1) and `playgroundMarkdown` (1): the model field is the
    shared `ModelPickerModal` trigger now; the test reads the picked pill's
    `value` attribute and asserts the wire model equals it, instead of
    hardcoding the provider alias prefix.
  - `picker_live_catalog` (2): combo creation is inline; `add Add Models`
    opens the picker.
  - `promptInjectionVariant` (3): the backing-model field is a picker trigger;
    the suite seeds one openai connection so the pill (`GPT-4o Mini` →
    `openai/gpt-4o-mini`) exists.
  - `headerMenuPanel` (3) and `commandPalette` (8): key rows are cards, and the
    sidebar pins became in-palette bookmarks (`9router-search-bookmarks`,
    star titles `Bookmark this page` / `Remove bookmark`), so the suite
    reopens the palette instead of reading a `PINNED` nav section.
  - Load-race hardening so the suite is reliable, not just green once:
    `tokenSaverWiring` and `tokenSaverDedup` poll a switch's `aria-checked`
    after the click and after a reload (the switch reflects the saved value,
    and both the PUT re-render and the initial fetch land asynchronously);
    `comboOrderStrategies` and `combo_expiry_first` got explicit timeouts
    instead of bun's 5 s default.
- **The Dashboard E2E job is blocking now.** `continue-on-error` is removed
  from `.github/workflows/ci.yml`: the full suite passed locally
  (179 tests across 70 files, 0 failures) after the batch-6 modernization.
