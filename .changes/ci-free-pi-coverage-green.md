### Fixed

- **CI is green again on the web, race, and coverage jobs.** Three
  non-deterministic tests and one Go toolchain interaction were behind the red
  runs, not a regression in the gateway.
- **The console-log contrast test no longer looks for a light theme.** The
  theme system now ships four dark-only families (Material You, classic,
  night-owl, sakura), so the old `surface-2 (light)` lookup threw before any
  assertion ran. The test resolves `--app-surface-2`/`--app-bg` per family and
  checks the rendered `dark:` tone against every family's panel. This replaces
  the removed light-panel contract on purpose: there is no light appearance to
  measure any more, and checking only the default family would let a lighter
  family ship an unreadable row.
- **The free-pi header test no longer dials the real `/client-version`.** It
  asserted the compiled version while the forward path refreshed the live
  snapshot, so it passed only until upstream published again — 0.6.29 in CI,
  0.6.30 locally. A package `TestMain` now pins the endpoint for every executor
  test, and this case adds its own stub; the suite is offline by construction.
- **The doctor port test no longer depends on a daemon running on the host.**
  `checkPort` reads the process-wide pid claim, so a developer running the
  gateway routed the "foreign listener" case through the "wedged, ours" branch.
  The test stubs the claim to zero; the wedged branch already has its own
  stubbed cases.
- **Coverage runs with `-pgo=off`.** With `cmd/9router-go/default.pgo` present,
  `go test -cover ./...` hits golang/go#80891: the linker reports a
  `fingerprint mismatch` between a coverage-instrumented package and its PGO
  build. PGO only affects optimisation, so disabling it for the coverage run
  removes the failure without changing what is measured.
- **The Pages build no longer fails when `main` moves during it.** Regenerating
  `wiki/team.md` and committing it back is bookkeeping after the deploy; a plain
  `git push` from a snapshot checkout was rejected as non-fast-forward whenever
  another commit landed first, turning a successful build red. It now rebases
  onto the new tip and retries up to three times.

### Changed

- **The dashboard E2E suite runs beside the Go tests instead of after them.**
  It boots the gateway and Chromium once per file (60 files, 157 tests), so the
  tail was longer than every other CI job; `test` was paying for the Go suite
  and the E2E suite in series. E2E is now its own two-shard matrix job with
  cached Chromium and Bun downloads, and `go test` no longer writes verbose
  per-test output for the whole suite.
- **Container images publish to GHCR instead of Docker Hub.** The release job
  logged in to Docker Hub with two repository secrets that do not exist here,
  and the image name belonged to the upstream maintainer's namespace. It now
  pushes `ghcr.io/shannzx10/9router-next` with the workflow's `GITHUB_TOKEN`;
  `deploy/docker-compose.yml` and the Telegram helper follow. GHCR creates the
  package private on first publish — flip it to public in the package settings
  so anonymous `docker pull` works.
