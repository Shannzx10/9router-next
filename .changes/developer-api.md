### Developer API page with scoped management tokens

- Added a new **Developer API** dashboard page: create/list/revoke `9rd_…`
  management tokens with explicit scopes (`keys:read`, `keys:write`,
  `policies:read`, `policies:write`, `combos:read`, `combos:write`), copy the
  gateway base URL, read the endpoint reference (method/path/scope/summary with
  expandable, copyable cURL examples), and follow a quick-start snippet.
- Added the versioned Developer API surface `/api/developer/v1/*` (me, keys,
  policies, combos), authenticated by a scoped developer token instead of a
  dashboard cookie or an inference API key. Keys created through it default to
  `template-unlimited` when `policyId` is omitted; key listings stay masked and
  the plaintext `sk-…` secret is returned only once at creation/rotation.
- Developer tokens live in a new `developer_tokens` table on both SQLite and
  PostgreSQL (same schema-parity coverage). Authentication uses the SHA-256
  lookup hash, while the operator list carries the stored token so each row can
  be masked, revealed (auto-hides after 5s) and copied again like API keys on
  the Endpoint page; the creation dialog still surfaces the token immediately.
  Token management routes require a dashboard session/CLI token (an engine API
  key cannot mint, list or revoke developer tokens), and developer tokens never
  reveal stored secrets even on login-disabled installs.
- Covered by Go tests (`internal/developer`, repo, middleware, dashboard
  handlers, integration flow), web unit tests, and the live-browser e2e
  `web/e2e/developerApi.test.ts`; sidebar/palette nav and wiki API docs updated.
