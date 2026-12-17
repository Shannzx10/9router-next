### Changed
- **e2e: port-squatter guard, six colliding ports renumbered, and load-race
  fixes.** A full parallel run (71 files) exposed several timing assumptions
  that solo runs never do:
  - **Leftover gateways squatting a port.** The web-search combo suite failed
    intermittently with `UNIQUE constraint failed: combos.name` on a supposedly
    fresh database. Root cause: orphan gateways from crashed runs kept their
    ports, so a new suite's binary could not bind while the browser talked to
    the orphan and its stale data. The harness now refuses to boot when
    something already answers on the port (`assertPortFree`), and six port
    pairs that silently collided across files were renumbered (21014–21019).
    `portUniqueness.test.ts` now also scans inline `startDashboard(N)` literals,
    which is how one of the collisions had stayed invisible.
  - The token-saver switch suites read `aria-checked` right after the click
    and right after a reload; the switch follows the saved value, so both
    reads raced a settings write / initial fetch. They now poll through one
    shared `waitAttribute` helper in `e2e/harness.ts` (bun:test has no
    `expect.poll`).
  - `personaKeyScope` counted the key `<option>` the instant the `<select>`
    appeared; the options land with the keys fetch, so it now waits for the
    option itself.
  - `modelImportNameConflict` registered its `waitForResponse` AFTER the Add
    click, so a fast save could answer before the waiter existed and the test
    then waited forever for an event that had already fired; the waiter is
    registered first now (`Promise.all`).
  - `perKeyTokenStock` and `modelImportNameConflict` carry explicit timeouts
    instead of relying on bun's 5 s default / tight 30 s waits, which expired
    under full-suite load while each test passes solo in ~1.5 s.
