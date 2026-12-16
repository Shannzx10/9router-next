### Fixed
- **CI Lint job green requires the go1.27.5 stdlib.** The job died in
  govulncheck (exit 1) on three *called* standard-library vulnerabilities
  compiled against go1.27.4 — which is what the workflow pins installed
  (`GOTOOLCHAIN=local` in setup-go, so the `toolchain go1.27.4` floor in
  go.mod never lifted the build): GO-2026-7052 (excessive CPU in
  ReverseProxy trailer forwarding, net/http/internal/http2), GO-2026-7051
  (excessive CPU in IDNA processing, net/http) and GO-2026-7049 (HTTPS
  proxy HTTP/2 connection pooled under target authority, net/http). All
  three are fixed in go1.27.5.
  - Bumped every pin in one sweep: go.mod `toolchain go1.27.4` →
    `go1.27.5` (the floor, so every auto/local build below 1.27.5 is
    refused by go itself), the eight `go-version:` pins in
    `.github/workflows/ci.yml`, and the pins in `release.yml` (release
    binaries must carry the fixes) and `pages.yml`, plus the
    `golang:1.27.4-alpine` builder image in `Dockerfile`.
  - Verified the way the gate runs it: `govulncheck ./...` exits 0 — the
    two remaining findings (mime/multipart, encoding/json/v2) are
    informational only, code never calls them; and the §4.F portability
    loop still builds all six `CROSS_TARGETS` with CGO_ENABLED=0.
  - A note on process: the earlier "govulncheck exits clean" check on
    this box was read through a `| tail` pipe, masking the real exit
    code — local 1.27.5 hid what pinned-1.27.4 CI saw. Exit codes are
    now captured without a pipe.
