### Changed
- **e2e modernization, batch 3: the policy-era mint reaches every suite that
  seeds its own credential.** The census of stale suites found the
  `policyId is required` 400 in three more files, and the same policy-era
  drift behind a fourth's stalled waits:
  - `modelBreakerPanel` and `customModelExtraBody` mint their charge key
    through `page.request.post('/api/keys')` — both now resolve the first
    template policy (`GET /api/policies`, `isTemplate` preselected) exactly
    the way the dashboard's create dialog does, then mint governed.
  - `pi_models` mints twice through the page session; both mints take the
    same path. The test then needed three selector repairs against the
    redesigned CLI-tools surface: the local `card()` helper still addressed
    the pre-redesign heading markup (now `<article>` + span-name, the same
    shape cliToolsPi uses), the modal moved to `getByRole('dialog')`
    (`.fixed.inset-0` now matches two elements — the shell and its
    backdrop), the section label is the literal "Pi models" (the class CSS
    uppercases it on screen; the old test pinned "Pi Models" exact), and
    the per-model row container is `rounded-lg` in the current markup.
    2 failing tests → 2 passing.
