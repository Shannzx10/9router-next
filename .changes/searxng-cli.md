### Added
- **`9router-next searxng` (this fork only): a local SearXNG for the web-search
  lane.** Upstream leaves the search backend to the operator; here the binary
  can provision it: `searxng up` writes a minimal `settings.yml` (random secret,
  **JSON output enabled** — the image serves HTML only by default and the
  gateway asks for `format=json`) plus a `docker-compose.yml` into
  `<DATA_DIR>/searxng`, then starts the container on `127.0.0.1:4000` (loopback
  only). `searxng down` stops it, `searxng status` probes the port. Existing
  files are never overwritten, so operator edits survive. Without Docker the
  command says so in one sentence instead of failing obscurely.
- The search lane now resolves even with no webSearch combo configured: it
  falls back to the keyless default provider (`searxng/search`, pinned by
  `TestFallbackWebSearchModel`) instead of a model that does not exist, and
  answers a clear 400 when nothing is available at all.
