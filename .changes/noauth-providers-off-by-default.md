### Changed

- **No-auth providers are off by default.** The built-in no-auth chat
  providers (OpenCode, Devin CLI, Gemini Web, MiMo Free) previously
  published their catalog in `/v1/models` with zero connections and
  accepted routing with no operator action, so dead models polluted the
  model list with no way to turn them off. They now publish nothing and
  routing refuses them unless the operator opts one in: the provider
  detail page shows a Disabled badge and an On/Off toggle, persisted as
  the `enabledNoAuthProviders` settings list (empty/absent = all off;
  `PUT /api/settings {"enabledNoAuthProviders":["opencode"]}` enables
  one, validated against the known no-auth ids, aliases canonicalized).
  This deliberately diverges from upstream, where these providers are
  always on. The providers list and the combo model picker read the
  same opt-in: a disabled provider shows "Disabled — off by default"
  (not Ready) in the list, counts under the Disabled filter, and
  contributes no picker group, so dashboard totals match `/v1/models`.

  Operator-requested, not upstream parity.
