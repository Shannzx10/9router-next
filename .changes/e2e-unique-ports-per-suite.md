### Fixed
- **e2e gate: every test file now owns its port, enforced by a meta-test.**
  `bun test` runs test files concurrently and each `web/e2e/*.test.ts` boots
  a real gateway on a fixed `PORT`, so two files sharing a number race for
  the bind and the loser's whole file fails with beforeAll mass errors that
  read like browser flake. Nine such collisions shipped (20451-20503 ranges,
  some ports carried by three files at once), which is why a local
  full-suite run reported ~75 instant failures while lucky CI timing hid the
  class entirely — the e2e jobs also run `continue-on-error` pending suite
  modernization, so the drift never surfaced as a red job.
  - Renumbered the twelve-second-copy `PORT` constants onto the free
    21001-21012 range (one file per port; the alphabetical first file of
    each duplicate pair keeps its original value).
  - Added `web/e2e/portUniqueness.test.ts`: scans the suite's
    `const PORT`/`const UPSTREAM_PORT` declarations and fails
    deterministically the moment any port is claimed twice — upstream fakes
    bind TCP too, so they share the namespace. The meta-test immediately
    caught one pair (`20452`) the manual sweep had truncated, which is
    exactly the failure mode it exists to end.
  - Verified parallel boots: three ex-colliding files
    (`gatewayRestartCard`, `tokenSaverSafeCleanup`, `tokenSaverWiring`)
    now bind, boot and run side by side. The one remaining failure among
    them (`token saver wiring toggles`) reproduces solo and is a pre-existing
    stale expectation for the redesigned token-saver view — the class the
    `continue-on-error` comment in ci.yml documents — not a port artifact.
