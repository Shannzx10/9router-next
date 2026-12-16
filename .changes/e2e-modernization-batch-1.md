### Changed
- **e2e modernization, batch 1: two of the stale suites now pin their
  post-redesign contracts, and the harness stopped minting zombie gateways.**
  This is the first slice of the backlog the e2e `continue-on-error`
  comment in ci.yml documents ("until every page has its updated suite").
  - `cliToolsPi`: the tool cards are `<article>`s with a span-truncate name
    (not `[role="button"]` + heading), the snippet lives behind the renamed
    **"Manual setup"** tab in `cli-tools/CliToolConfigForm.svelte`, and key
    minting goes through the policy-era flow — `POST /api/keys` requires a
    `policyId`, exactly like the dashboard's own preselect-first-template
    path. 7 failing tests round-tripped to 7 passing.
  - `apiKeys`: the endpoint's key list is card-based at every width now; the
    per-card destructive kebab ("Actions for <name>") only renders inside the
    expanded panel, and role-name matching needs `exact: true` to keep the
    batch bar's "Pause" from also matching aria-label "Pause key".
    `openRowMenu`/`keyRow` (both row-table-era) left the harness for
    `openKeyMenu`/`keyCard`. The destructive-verb guards themselves — native
    confirm dialogs, the prompt naming the key, the masked-copy contract —
    survived the redesign and are pinned as before. 6 failing → 6 passing.
  - **Harness `stop()` now really stops the gateway.** SIGTERM alone leaves
    processes behind on this codebase: it is trapped for graceful shutdown
    and hangs on a live dashboard's SSE streams, so every stop mid-stream
    minted a zombie that squatted its port — and the next run on that port
    *booted against the zombie's stale database* (one squatter on 20411 held
    twenty foreign keys from earlier suites, which is why local runs told
    stories the code could not explain). `stop()` now gives SIGTERM a
    one-second grace and then SIGKILLs; the temp dir delete stays
    best-effort.
