package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// MigratePolicies brings a pre-policy database to the policy entity:
//
//  1. the three templates are seeded (fixed ids, insert-or-ignore);
//  2. every existing plan becomes a non-template policy named after the
//     plan, id "plan-<planId>" so a re-run finds it instead of duplicating;
//  3. every key without a resolvable policyId gets one materialized from
//     its EFFECTIVE legacy settings — plan base overlaid with the key's own
//     columns (>0 wins, the old Resolve precedence), model access the union
//     of the key's rows and its plan's patterns (the old gate semantics).
//     A key on a plan with no overrides and no own allowlist simply takes
//     the converted plan policy, shared with its plan siblings. Identical
//     effective policies dedupe to one row; an all-zero effective policy
//     is the Unlimited template. Materialized names are
//     "Migrated — <key name>", suffixed " (2)", " (3)" on collision.
//     The key's absolute expiresAt stays on the key; the materialized
//     policy's expiryDays is 0, because the old model had no relative
//     expiry to preserve.
//  4. an index on apiKeys(policyId) backs the key-count join.
//
// Idempotent: a second run seeds nothing, converts nothing (deterministic
// ids) and finds every key already carrying a policy. The legacy columns,
// plans and api_key_model_access are left untouched for rollback; no
// enforcement path reads them after this runs.
//
// It runs inside schema bootstrap on both engines, after the additive
// columns land. A database missing the policies or apiKeys table (a
// partial test fixture) is a no-op, not a boot failure.
func MigratePolicies(db *sql.DB) error {
	if db == nil {
		return nil
	}
	for _, table := range []string{policyTable, "apiKeys"} {
		exists, err := tableExistsAny(db, table)
		if err != nil {
			return fmt.Errorf("policies migrate: inspect %s: %w", table, err)
		}
		if !exists {
			return nil
		}
	}
	hasPolicyID, err := columnExistsAny(db, "apiKeys", "policyId")
	if err != nil {
		return fmt.Errorf("policies migrate: inspect apiKeys.policyId: %w", err)
	}
	if !hasPolicyID {
		return nil
	}
	if err := EnsurePolicyTemplates(db); err != nil {
		return err
	}
	if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_ak_policy ON apiKeys(policyId)`); err != nil { //nolint:noctx
		return fmt.Errorf("policies migrate: index apiKeys.policyId: %w", err)
	}

	m := &policyMigration{db: db, byFingerprint: map[string]string{}, names: map[string]bool{}}
	if err := m.loadExistingPolicies(); err != nil {
		return err
	}
	if err := m.loadPlans(); err != nil {
		return err
	}
	if err := m.loadKeyAccess(); err != nil {
		return err
	}
	keys, err := m.loadKeys()
	if err != nil {
		return err
	}
	if err := m.convertPlans(keys); err != nil {
		return err
	}
	for _, k := range keys {
		if err := m.assignKey(k); err != nil {
			return err
		}
	}
	return nil
}

type policyMigration struct {
	db            *sql.DB
	existing      map[string]Policy // policy id -> row
	byFingerprint map[string]string // fingerprint -> policy id (non-template)
	names         map[string]bool
	plans         map[string]Plan
	keyAccess     map[string][]string
}

type legacyKey struct {
	id, name, policyID, planID string
	rpm, tpm, rph, rpd, conc   int
	queueMs, tokenQuota        int
	contextLimit               int
	limitMicros, limitTokens   int64
	budgetPeriod               string
	alertPct                   int
	hardCutoff                 bool
}

func (m *policyMigration) loadExistingPolicies() error {
	m.existing = map[string]Policy{}
	rows, err := m.db.Query(`SELECT ` + policySelectCols + ` FROM ` + policyTable) //nolint:noctx
	if err != nil {
		return fmt.Errorf("policies migrate: list policies: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		p, err := scanPolicyRow(rows)
		if err != nil {
			return fmt.Errorf("policies migrate: scan policy: %w", err)
		}
		m.existing[p.ID] = p
		m.names[p.Name] = true
		if !p.IsTemplate {
			if _, ok := m.byFingerprint[policyFingerprint(p)]; !ok {
				m.byFingerprint[policyFingerprint(p)] = p.ID
			}
		}
	}
	return rows.Err()
}

func (m *policyMigration) loadPlans() error {
	m.plans = map[string]Plan{}
	exists, err := tableExistsAny(m.db, planTable)
	if err != nil || !exists {
		return err
	}
	rows, err := m.db.Query(`SELECT ` + planSelectCols + ` FROM ` + planTable) //nolint:noctx
	if err != nil {
		return fmt.Errorf("policies migrate: list plans: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		p, err := scanPlanRow(rows)
		if err != nil {
			return fmt.Errorf("policies migrate: scan plan: %w", err)
		}
		m.plans[p.ID] = p
	}
	return rows.Err()
}

func (m *policyMigration) loadKeyAccess() error {
	m.keyAccess = map[string][]string{}
	exists, err := tableExistsAny(m.db, modelAccessTable)
	if err != nil || !exists {
		return err
	}
	rows, err := m.db.Query( //nolint:noctx
		`SELECT api_key_id, model FROM ` + modelAccessTable + ` ORDER BY api_key_id, model`)
	if err != nil {
		return fmt.Errorf("policies migrate: list model access: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var keyID, model string
		if err := rows.Scan(&keyID, &model); err != nil {
			return fmt.Errorf("policies migrate: scan model access: %w", err)
		}
		if model = strings.TrimSpace(model); model != "" {
			m.keyAccess[keyID] = append(m.keyAccess[keyID], model)
		}
	}
	return rows.Err()
}

// loadKeys reads the legacy columns that exist; a column the table does
// not carry reads as its zero value, which is what the old Resolve saw.
func (m *policyMigration) loadKeys() ([]legacyKey, error) {
	cols := []struct {
		name string
		expr string
	}{
		{"id", "id"}, {"name", "COALESCE(name, '')"}, {"policyId", "COALESCE(policyId, '')"},
	}
	optional := []struct{ name, expr string }{
		{"planId", "COALESCE(planId, '')"},
		{"rateLimitRPM", "COALESCE(rateLimitRPM, 0)"},
		{"rateLimitTPM", "COALESCE(rateLimitTPM, 0)"},
		{"rateLimitRPH", "COALESCE(rateLimitRPH, 0)"},
		{"rateLimitRPD", "COALESCE(rateLimitRPD, 0)"},
		{"rateLimitConcurrency", "COALESCE(rateLimitConcurrency, 0)"},
		{"queueTimeoutMs", "COALESCE(queueTimeoutMs, 0)"},
		{"tokenQuota", "COALESCE(tokenQuota, 0)"},
		{"contextLimit", "COALESCE(contextLimit, 0)"},
		{"limitMicros", "COALESCE(limitMicros, 0)"},
		{"limitTokens", "COALESCE(limitTokens, 0)"},
		{"budgetPeriod", "COALESCE(budgetPeriod, '')"},
		{"alertPct", "COALESCE(alertPct, 0)"},
		{"hardCutoff", "COALESCE(hardCutoff, 0)"},
	}
	exprs := []string{"id", "COALESCE(name, '')", "COALESCE(policyId, '')"}
	present := map[string]bool{}
	for _, c := range optional {
		ok, err := columnExistsAny(m.db, "apiKeys", c.name)
		if err != nil {
			return nil, fmt.Errorf("policies migrate: inspect apiKeys.%s: %w", c.name, err)
		}
		present[c.name] = ok
		if ok {
			exprs = append(exprs, c.expr)
		} else if c.name == "planId" || c.name == "budgetPeriod" {
			exprs = append(exprs, "''")
		} else {
			exprs = append(exprs, "0")
		}
	}
	_ = cols
	_ = present
	rows, err := m.db.Query(`SELECT ` + strings.Join(exprs, ", ") + ` FROM apiKeys ORDER BY createdAt, id`) //nolint:noctx
	if err != nil {
		return nil, fmt.Errorf("policies migrate: list keys: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []legacyKey
	for rows.Next() {
		var k legacyKey
		var hardCutoff any
		if err := rows.Scan(&k.id, &k.name, &k.policyID, &k.planID,
			&k.rpm, &k.tpm, &k.rph, &k.rpd, &k.conc, &k.queueMs, &k.tokenQuota,
			&k.contextLimit, &k.limitMicros, &k.limitTokens, &k.budgetPeriod,
			&k.alertPct, &hardCutoff); err != nil {
			return nil, fmt.Errorf("policies migrate: scan key: %w", err)
		}
		k.hardCutoff = scanBool(hardCutoff)
		out = append(out, k)
	}
	return out, rows.Err()
}

// planPolicyID is the deterministic id a converted plan policy carries.
func planPolicyID(planID string) string { return "plan-" + planID }

func policyFromPlan(plan Plan) Policy {
	return Policy{
		ID: planPolicyID(plan.ID), TenantID: plan.TenantID,
		Name: plan.Name, Description: plan.Description, IsTemplate: false,
		RateLimitRPM: plan.RPMLimit, RateLimitRPH: plan.RPHLimit,
		RateLimitRPD: plan.RPDLimit, RateLimitTPM: plan.TPMLimit,
		RateLimitConcurrency: plan.ConcurrencyLimit,
		LimitMicros:          plan.LimitMicros, LimitTokens: plan.LimitTokens,
		BudgetPeriod: plan.Period, AlertPct: plan.AlertPct,
		HardCutoff:  plan.HardCutoff,
		ModelAccess: normalizePatterns(plan.AllowedModels),
	}
}

// convertPlans materializes every plan as a policy. The seeded all-zero
// "default" plan is skipped when no key references it: it was bootstrap
// scaffolding, not an operator's plan, and converting it would put a
// meaningless "Default" policy on every fresh install.
func (m *policyMigration) convertPlans(keys []legacyKey) error {
	referenced := map[string]bool{}
	for _, k := range keys {
		if k.planID != "" {
			referenced[k.planID] = true
		}
	}
	for _, plan := range m.plans {
		p := policyFromPlan(plan)
		if _, ok := m.existing[p.ID]; ok {
			continue
		}
		if plan.ID == "default" && !referenced[plan.ID] && isZeroPolicy(p) {
			continue
		}
		if err := m.insert(p); err != nil {
			return err
		}
	}
	return nil
}

func (m *policyMigration) insert(p Policy) error {
	access, _ := json.Marshal(normalizePatterns(p.ModelAccess))
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := m.db.Exec( //nolint:noctx
		`INSERT INTO `+policyTable+` (`+policyInsertCols+`)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		policyInsertArgs(p, string(access), now)...); err != nil {
		return fmt.Errorf("policies migrate: insert %s: %w", p.ID, err)
	}
	m.existing[p.ID] = p
	m.names[p.Name] = true
	if !p.IsTemplate {
		if _, ok := m.byFingerprint[policyFingerprint(p)]; !ok {
			m.byFingerprint[policyFingerprint(p)] = p.ID
		}
	}
	return nil
}

// effectivePolicy resolves a legacy key exactly as the old policy.Resolve
// plus the model-access union did.
func (m *policyMigration) effectivePolicy(k legacyKey) (Policy, bool) {
	var p Policy
	plan, hasPlan := m.plans[k.planID]
	if k.planID != "" && hasPlan {
		p = policyFromPlan(plan)
		p.ID = ""
	}
	overrides := false
	apply := func(dst *int, v int) {
		if v > 0 {
			if *dst != v {
				overrides = true
			}
			*dst = v
		}
	}
	apply(&p.RateLimitRPM, k.rpm)
	apply(&p.RateLimitTPM, k.tpm)
	apply(&p.RateLimitRPH, k.rph)
	apply(&p.RateLimitRPD, k.rpd)
	apply(&p.RateLimitConcurrency, k.conc)
	apply(&p.QueueTimeoutMs, k.queueMs)
	apply(&p.TokenQuota, k.tokenQuota)
	apply(&p.ContextLimit, k.contextLimit)
	if k.limitMicros > 0 {
		if p.LimitMicros != k.limitMicros {
			overrides = true
		}
		p.LimitMicros = k.limitMicros
	}
	if k.limitTokens > 0 {
		if p.LimitTokens != k.limitTokens {
			overrides = true
		}
		p.LimitTokens = k.limitTokens
	}
	if k.budgetPeriod != "" {
		if p.BudgetPeriod != k.budgetPeriod {
			overrides = true
		}
		p.BudgetPeriod = k.budgetPeriod
	}
	if k.alertPct > 0 {
		if p.AlertPct != k.alertPct {
			overrides = true
		}
		p.AlertPct = k.alertPct
	}
	if k.hardCutoff && !p.HardCutoff {
		overrides = true
		p.HardCutoff = true
	}
	own := m.keyAccess[k.id]
	if len(own) > 0 {
		merged := normalizePatterns(append(append([]string(nil), own...), p.ModelAccess...))
		if policyFingerprint(Policy{ModelAccess: merged}) != policyFingerprint(Policy{ModelAccess: p.ModelAccess}) {
			overrides = true
		}
		p.ModelAccess = merged
	}
	if p.ModelAccess == nil {
		p.ModelAccess = []string{}
	}
	return p, hasPlan && !overrides
}

func (m *policyMigration) assignKey(k legacyKey) error {
	if k.policyID != "" {
		if _, ok := m.existing[k.policyID]; ok {
			return nil // already migrated; idempotent
		}
		// Dangling policyId: fall through and materialize from legacy.
	}
	effective, purePlan := m.effectivePolicy(k)
	var policyID string
	switch {
	case purePlan:
		policyID = planPolicyID(k.planID)
		if _, ok := m.existing[policyID]; !ok {
			// convertPlans skipped only the unreferenced default plan;
			// a referenced plan is always converted. Defensive insert.
			if err := m.insert(policyFromPlan(m.plans[k.planID])); err != nil {
				return err
			}
		}
	case isZeroPolicy(effective):
		policyID = PolicyTemplateUnlimited
	default:
		if id, ok := m.byFingerprint[policyFingerprint(effective)]; ok {
			policyID = id
			break
		}
		effective.ID = uuid.NewString()
		effective.TenantID = "default"
		effective.Name = m.uniqueName("Migrated — " + keyDisplayName(k))
		effective.Description = "Materialized from the key's pre-policy settings during migration."
		if err := m.insert(effective); err != nil {
			return err
		}
		policyID = effective.ID
	}
	if _, err := m.db.Exec(`UPDATE apiKeys SET policyId = ? WHERE id = ?`, policyID, k.id); err != nil { //nolint:noctx
		return fmt.Errorf("policies migrate: assign key %s: %w", k.id, err)
	}
	return nil
}

func keyDisplayName(k legacyKey) string {
	if strings.TrimSpace(k.name) != "" {
		return strings.TrimSpace(k.name)
	}
	return k.id
}

func (m *policyMigration) uniqueName(base string) string {
	if !m.names[base] {
		return base
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s (%d)", base, i)
		if !m.names[candidate] {
			return candidate
		}
	}
}

// mutateKeyPolicy is the copy-on-write behind the legacy per-key setters
// (SetApiKeyRateWindows and friends, kept for internal callers and tests):
// the mutation lands on the key's policy, cloning first when the policy is
// a template or shared, so one key's edit can never change another key's
// limits. The HTTP API no longer exposes per-key policy fields at all.
func (r *Repo) mutateKeyPolicy(keyID string, mutate func(*Policy)) error {
	if r == nil || r.db == nil || keyID == "" {
		return fmt.Errorf("policies: mutate for key: nil repo or empty key id")
	}
	if err := EnsurePolicyTemplates(r.db); err != nil {
		return err
	}
	key, err := r.GetApiKeyByID(keyID)
	if err != nil {
		return err
	}
	if key == nil {
		return fmt.Errorf("policies: mutate for key %s: %w", keyID, sql.ErrNoRows)
	}
	var current Policy
	if key.PolicyID != nil && *key.PolicyID != "" {
		current, err = r.GetPolicy(*key.PolicyID)
		if err != nil {
			// Dangling: start from zero and materialize below.
			current = Policy{}
			err = nil
		}
	}
	dedicated := current.ID != "" && !current.IsTemplate && current.KeyCount <= 1
	if !dedicated {
		name := "Migrated — " + keyID
		if key.Name != nil && strings.TrimSpace(*key.Name) != "" {
			name = "Migrated — " + strings.TrimSpace(*key.Name)
		}
		clone := current
		clone.ID = uuid.NewString()
		clone.IsTemplate = false
		clone.KeyCount = 0
		clone.Name = r.uniquePolicyName(name)
		clone.Description = "Materialized from the key's pre-policy settings."
		mutate(&clone)
		created, err := r.CreatePolicy(clone)
		if err != nil {
			return err
		}
		return r.SetApiKeyPolicy(keyID, created.ID)
	}
	mutate(&current)
	_, err = r.UpdatePolicy(current)
	return err
}

func (r *Repo) uniquePolicyName(base string) string {
	policies, err := r.ListPolicies()
	if err != nil {
		return base
	}
	names := map[string]bool{}
	for _, p := range policies {
		names[p.Name] = true
	}
	if !names[base] {
		return base
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s (%d)", base, i)
		if !names[candidate] {
			return candidate
		}
	}
}
