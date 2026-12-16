### Removed
- **Legacy parity tooling and dead files left over from the pre-rename tree.**
  Every candidate was verified unused before removal: a repo-wide reference
  sweep (CI workflows, Makefile targets, Go sources and tests, install and
  release scripts, web build inputs) found zero references to any of them.
  - `scripts/compare-logic.sh` — a manual Go-vs-Next.js logic diff that
    hardcoded the previous author's macOS checkout paths
    (`/Users/luqmannul.hakim/...`), so it could not run anywhere else.
  - `scripts/deepseek-web-live.sh` — an orphaned manual live-test helper;
    it is not what `make test-live` runs (that target runs the Go
    `Live|MuseSpark` tests).
  - `.smoke/` — a single `fake_autoclaw.py` manual smoke stub, referenced
    by nothing; the autoclaw provider is covered by the integration suite's
    in-Go fakes.
  - `benchmark/run_comparison.sh`, `run_benchmark.sh`, `run_perf_test.py`,
    `live_provider_smoke.py` and `RESULTS.md` — the "Go vs legacy Next.js"
    parity-era benchmark surface, which required a sibling checkout of the
    legacy app to run. The self-contained native benchmark (`make bench-go`,
    `benchmark/runner.go` + `mock_upstream.go`) is kept. The `bench` target
    that invoked the removed comparison script is gone from the Makefile
    and `.PHONY`.
  - `internal/translator/direct_routes_discovery.md` and
    `internal/headroom/headroom_discovery.md` — the previous author's
    Vietnamese "Discovery Gate" planning notes, checked into the Go source
    tree and referencing his `D:\Code` checkout. No Go code or test cites
    either file; both remain recoverable from git history.
  - `.rtk/` — a repo-local `rtk` CLI filters.toml containing only the
    commented template; the `RTK` Makefile variable is the token-saver
    toggle and is unrelated.
- **`docs/specs/client-adapter-miniplan.md` and
  `tray-companion-architecture.md` were deliberately kept** after the
  initial sweep: 7 Go comments cite them as design anchors (tray 5x,
  clientconfig 2x), so they stay. The other 25 `docs/specs/` citations in
  the tree point at specs that never existed in this repository.

### Changed
- **`make build` compiles one binary, not two.** The build target used to
  compile `./cmd/9router-next/` a second time into a `opencode-go` binary
  (the pre-rename executable name) on every build. The rename fragment
  declares the rename complete and the release workflow ships only
  `9router-next` assets, so the duplicate compile doubled build time for
  no consumer. The 5-line `binaryName()` fallback in `cmd/9router-next`
  stays, so an operator who renames a copy still gets matching help text.
