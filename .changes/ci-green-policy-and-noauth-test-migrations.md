### Changed
- **Policy-era contracts now have policy-era tests.** The policy-entity
  change (`apiKeys.policyId`, governance on the policy) and
  noauth-providers-off-by-default shipped with their enforcement layers
  updated but not their tests, and CI has been red on `main` since v1.0.0's
  follow-up commits for it. Gates fixed, each staying byte-identical to the
  contract it pins:
  - `bun test src scripts` died at module load with
    `ReferenceError: $state is not defined` (four suites through
    `api/endpoints/nodes.ts`, which feeds the custom-node icon registry), so
    the "Test web" CI job could not run a single test.
    `web/bunfig.toml` now preloads `scripts/test-rune-shim.ts`, one inert
    identity for `$state`: Svelte 5 runes modules load as plain TS under
    raw `bun test`, and the suites assert those modules' functions and
    sources, never reactivity. Production is untouched — Vite owns the real
    transform.
  - `TestFullStack{QuotaRefusesRealBearerKey,RPMLimitEnforced}` minted legacy
    per-key limit columns the resolver no longer reads (200 instead of
    429). The fixtures now create a policy (`TokenQuota` / `RateLimitRPM`)
    and bind the key to it, and `newFullStackRouter` wires
    `rl.SetPolicySource(repo)` + `rl.SetBudgetReader(repo)` the way the
    production router does.
  - `TestMediaInputCap_AccessIsCheckedBeforeTheCap` seeded the pre-policy
    `api_key_model_access` table; it now seeds a policy with
    `ModelAccess` and binds the key, via `db.EnsureKeiRouterTables` on the
    minimal media fixture.
  - Wiki drift ratchet: Hoonify entered the registry in the custom-icons
    work without a `wiki/providers.md` mention (142 unmentioned vs baseline
    141). The wiki now documents the per-model subscription providers.
- **Integration suite migrated to the same contracts** (17 gate failures on
  `make test-integration`):
  - The harness seeds its client key with a bound policy, the shape the
    dashboard mints and the one every policy-reading surface resolves; a
    policyless policy-era key answers `policy_unavailable` on
    `/v1/models` and the inference lanes.
  - `keikey.ResetAuthCacheForTesting` empties the process-wide API-key
    cache. The cache is keyed by the key's lookup hash and every env reuses
    one plaintext, so a cached row from one gateway leaked into the next —
  with a policyId its sibling databases cannot resolve. Latent since the
  cache was introduced; symptomatic the moment the key carried a policy.
  - No-auth providers are off by default, and a suite env is a fresh
    deployment: tests exercising gemini-web / opencode / mimo-free now opt
    in via `enabledNoAuthProviders`, exactly what the operator does;
  legacy `PUT /api/keys/{id}` rate-limit bodies now assign a policy
    through `assignPolicyWith` (the endpoint rejects legacy governance
    fields with 400 by design).
- **Vulnerabilities fixed** (govulncheck job): `golang.org/x/net` v0.62.0 →
  v0.64.0 (GO-2026-7051) and `github.com/beevik/etree` v1.7.0 → v1.7.1
  (GO-2026-6817, reached by the SAML SSO flow). govulncheck exits clean;
  both ports of the portability gate (all five `CROSS_TARGETS` with
  CGO_ENABLED=0) still build.
- **The race detector's own finding fixed**: `TestRequireRateLimitQueuesConcurrentRequests`
  drove two request goroutines through `governed()`, which writes the
  package-level `testPolicies` registry without a lock. `testPoliciesMu`
  (RWMutex) now guards every access — writes in `governed`/`budgetKey`/
  `policyWithBudget`, the read-modify-write in the budget-before-TPM case,
  and `stubPolicies` reads from the limiter's worker.
