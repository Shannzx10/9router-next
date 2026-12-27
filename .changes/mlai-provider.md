### ML AI provider with automatic run-token renewal

- Added the built-in **ML AI** (`mlai`) provider for `code.ml.ai`, grouped under
  the 9router-next Providers shelf: login runs
  the PKCE device-auth flow, exchanges the pasted loopback callback for a
  device token, and immediately mints the 12-hour `mlrun_` run token used as
  the connection credential. The model is `mlai/mlai-code` (1,048,576-token
  context, vision and reasoning).
- Run tokens renew automatically: the stored device token backs a per-provider
  refresher registered with the gateway's OAuth pipeline. Expiry is detected
  proactively (90-minute refresh lead) by the background refresh loop and
  connection probes, and reactively on upstream HTTP 402 `billing_limit`
  ("Your plan allowance for this run is used up…") as well as 401 refusals.
  Mirrored `apiKey`/`accessToken` stay in sync on every rotation.
- Added dashboard OAuth wiring (`/api/oauth/mlai/authorize`,
  `/api/oauth/mlai/exchange`), provider catalog entry/artwork, static model
  catalog row, live `/models` discovery URL, wiki note, and coverage in Go unit
  tests plus a Chromium e2e login test.
- Added an estimated ML AI run-token usage card above Connections and per-row
  bars (40,000,000-token budget per 12h run, measured from the gateway's own
  ledger since each run was minted). New endpoint:
  `GET /api/connections/mlai-usage?provider=mlai`.
