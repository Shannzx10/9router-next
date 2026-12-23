### Stabilized combo member attempt cap e2e

- `web/e2e/comboMemberAttemptCap.test.ts` now waits for the settings view to
  finish loading (seeded non-default value) before typing, and asserts the
  reloaded `GET /api/settings` payload before reading the field. Filling while
  the initial GET was still in flight let the response overwrite the typed
  value back to `0`, which made the CI Dashboard E2E shard flaky.
