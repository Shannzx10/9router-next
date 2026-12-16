### Changed

- **API keys are governed by policies, not per-key limits or Plans.** Every
  key is minted under exactly one policy (`policyId` is required at creation)
  and carries no limits of its own. The new **Policies** page
  (`/dashboard/policies`, beside Endpoint & Key in the sidebar; the old
  `/dashboard/plans` path lands there too) lists the seeded templates and the
  operator's own policies as cards with their active limits, assigned-key
  count, and Edit / Duplicate / Delete actions. Templates are read-only —
  duplicate one to customize it — and deleting a policy still assigned to
  keys is refused with the count named. The policy form covers rate limits,
  period budgets (USD and tokens, alert %, hard cutoff), lifetime token
  quota, context limit, model access patterns (`!` denies), and key expiry
  in days, with K/M/B token scales.
- **Create API Key is name + policy + optional expiry.** The buyer presets,
  the Plan selector, and the whole per-key policy field set are gone from the
  dialog; the chosen policy's limits are summarized under the picker, and
  the first template is preselected so the common path stays two fields.
- **Editing a key is reassigning its policy.** The key list names each key's
  policy as a chip, the expanded detail reads the limits off the policy
  itself, and the old per-key policy editor (and its reset-quota action) is
  removed. Playground's key scope, the Persona per-key bindings, and Usage
  per API key now name the key's policy too.
- The Plans page, buyer-key presets, and the `/api/plans` client surface are
  deleted. Provider subscription "plan" badges (Codex/Antigravity tiers),
  the Codex plan-order setting, jailbreak/prompt presets, and nav/usage
  layout presets are unrelated features and are unchanged.

  Operator-requested, not upstream parity.
