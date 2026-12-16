package dashboard

import (
	"database/sql"
	json "encoding/json/v2"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"9router/proxy/internal/db"
)

// Backup policy rows travel in the /api/policies contract shape, so a
// backup is readable without knowing the table's snake_case columns.

// exportPolicyRow maps one raw policies row to the contract shape.
func exportPolicyRow(row map[string]any) map[string]any {
	out := map[string]any{
		"id":                   row["id"],
		"name":                 row["name"],
		"description":          row["description"],
		"isTemplate":           row["is_template"],
		"rateLimitRpm":         row["rate_limit_rpm"],
		"rateLimitRph":         row["rate_limit_rph"],
		"rateLimitRpd":         row["rate_limit_rpd"],
		"rateLimitTpm":         row["rate_limit_tpm"],
		"rateLimitConcurrency": row["rate_limit_concurrency"],
		"queueTimeoutMs":       row["queue_timeout_ms"],
		"tokenQuota":           row["token_quota"],
		"contextLimit":         row["context_limit"],
		"limitMicros":          row["limit_micros"],
		"limitTokens":          row["limit_tokens"],
		"budgetPeriod":         row["budget_period"],
		"alertPct":             row["alert_pct"],
		"hardCutoff":           row["hard_cutoff"],
		"expiryDays":           row["expiry_days"],
		"modelAccess":          stringList(parseJSONValue(row["model_access"], []any{})),
		"createdAt":            row["created_at"],
		"updatedAt":            row["updated_at"],
	}
	normalizeBool(out, "isTemplate")
	normalizeBool(out, "hardCutoff")
	if out["modelAccess"] == nil {
		out["modelAccess"] = []string{}
	}
	return out
}

// importPolicies restores the payload's policies (when present) and
// guarantees the templates exist, returning the set of resolvable policy
// ids. It runs inside the import transaction after the wipe.
func importPolicies(tx *sql.Tx, payload map[string]any) (map[string]bool, error) {
	ids := map[string]bool{}
	policies, _ := payload["policies"].([]any)
	for _, item := range policies {
		p, ok := item.(map[string]any)
		if !ok {
			continue
		}
		id, _ := p["id"].(string)
		if id == "" {
			continue
		}
		access, _ := json.Marshal(stringList(p["modelAccess"]))
		if _, err := tx.Exec(
			`INSERT INTO policies(id, tenant_id, name, description, is_template,
			        rate_limit_rpm, rate_limit_rph, rate_limit_rpd, rate_limit_tpm,
			        rate_limit_concurrency, queue_timeout_ms, token_quota, context_limit,
			        limit_micros, limit_tokens, budget_period, alert_pct, hard_cutoff,
			        expiry_days, model_access, created_at, updated_at)
			 VALUES(?, 'default', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			 ON CONFLICT(id) DO UPDATE SET
			 name=excluded.name, description=excluded.description, is_template=excluded.is_template,
			 rate_limit_rpm=excluded.rate_limit_rpm, rate_limit_rph=excluded.rate_limit_rph,
			 rate_limit_rpd=excluded.rate_limit_rpd, rate_limit_tpm=excluded.rate_limit_tpm,
			 rate_limit_concurrency=excluded.rate_limit_concurrency,
			 queue_timeout_ms=excluded.queue_timeout_ms, token_quota=excluded.token_quota,
			 context_limit=excluded.context_limit, limit_micros=excluded.limit_micros,
			 limit_tokens=excluded.limit_tokens, budget_period=excluded.budget_period,
			 alert_pct=excluded.alert_pct, hard_cutoff=excluded.hard_cutoff,
			 expiry_days=excluded.expiry_days, model_access=excluded.model_access,
			 updated_at=excluded.updated_at`,
			id, stringDefault(p["name"], "Policy"), stringDefault(p["description"], ""),
			boolVal(p["isTemplate"]),
			intDefault(p["rateLimitRpm"], 0), intDefault(p["rateLimitRph"], 0),
			intDefault(p["rateLimitRpd"], 0), intDefault(p["rateLimitTpm"], 0),
			intDefault(p["rateLimitConcurrency"], 0), intDefault(p["queueTimeoutMs"], 0),
			intDefault(p["tokenQuota"], 0), intDefault(p["contextLimit"], 0),
			intDefault(p["limitMicros"], 0), intDefault(p["limitTokens"], 0),
			stringDefault(p["budgetPeriod"], ""), intDefault(p["alertPct"], 0),
			boolVal(p["hardCutoff"]), intDefault(p["expiryDays"], 0),
			string(access), stringDefault(p["createdAt"], nowISO()),
			stringDefault(p["updatedAt"], nowISO()),
		); err != nil {
			return nil, fmt.Errorf("import policy %s: %w", id, err)
		}
		ids[id] = true
	}
	// Templates must exist after every import — the key-creation UI
	// preselects one, and an old backup carries none.
	for _, tpl := range []struct{ id, name, desc string }{
		{db.PolicyTemplateUnlimited, "Unlimited", "No rate limits, quota, budget, context ceiling or model restriction."},
		{db.PolicyTemplateBuyerChat, "Buyer Chat", "Resale chat key: $10/month hard cap, 60 rpm, expires 30 days after issue."},
		{db.PolicyTemplateRateLimited, "Rate Limited", "60 requests/minute, 5 concurrent, queue up to 60s for a slot."},
	} {
		if ids[tpl.id] {
			continue
		}
		var count int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM policies WHERE id = ?`, tpl.id).Scan(&count); err != nil {
			return nil, err
		}
		if count > 0 {
			ids[tpl.id] = true
			continue
		}
		// Seed through the repository's template definitions by inserting
		// the same values EnsurePolicyTemplates would.
		if err := insertTemplateTx(tx, tpl.id); err != nil {
			return nil, err
		}
		ids[tpl.id] = true
	}
	return ids, nil
}

// insertTemplateTx writes one seeded template inside the import tx. The
// values mirror db.policyTemplates; keep the two in step.
func insertTemplateTx(tx *sql.Tx, id string) error {
	now := nowISO()
	var name, desc string
	var rpm, conc, queue, alert, expiry int
	var micros int64
	var period string
	var hard bool
	switch id {
	case db.PolicyTemplateBuyerChat:
		name, desc = "Buyer Chat", "Resale chat key: $10/month hard cap, 60 rpm, expires 30 days after issue."
		rpm, micros, period, alert, hard, expiry = 60, 10_000_000, "monthly", 80, true, 30
	case db.PolicyTemplateRateLimited:
		name, desc = "Rate Limited", "60 requests/minute, 5 concurrent, queue up to 60s for a slot."
		rpm, conc, queue = 60, 5, 60000
	default:
		name, desc = "Unlimited", "No rate limits, quota, budget, context ceiling or model restriction."
	}
	_, err := tx.Exec(
		`INSERT INTO policies(id, tenant_id, name, description, is_template,
		        rate_limit_rpm, rate_limit_rph, rate_limit_rpd, rate_limit_tpm,
		        rate_limit_concurrency, queue_timeout_ms, token_quota, context_limit,
		        limit_micros, limit_tokens, budget_period, alert_pct, hard_cutoff,
		        expiry_days, model_access, created_at, updated_at)
		 VALUES(?, 'default', ?, ?, ?, ?, 0, 0, 0, ?, ?, 0, 0, ?, 0, ?, ?, ?, ?, '[]', ?, ?)`,
		id, name, desc, true, rpm, conc, queue, micros, period, alert, hard, expiry, now, now)
	if err != nil {
		return fmt.Errorf("seed template %s: %w", id, err)
	}
	return nil
}

// importKeyPolicyID resolves the policy an imported key carries: its
// backed-up policyId when that policy was restored, otherwise a policy
// materialized from the key's legacy limit columns and allowlist (the
// old-backup path), deduped by effective fingerprint within the import.
// An all-zero key takes the Unlimited template.
func importKeyPolicyID(tx *sql.Tx, k map[string]any, policyIDs map[string]bool, materialized map[string]string) (string, error) {
	if pid, _ := k["policyId"].(string); pid != "" && policyIDs[pid] {
		return pid, nil
	}
	access := importAllowlist(k)
	pol := db.Policy{
		RateLimitRPM:         intDefault(k["rateLimitRPM"], 0),
		RateLimitTPM:         intDefault(k["rateLimitTPM"], 0),
		RateLimitRPH:         intDefault(k["rateLimitRPH"], 0),
		RateLimitRPD:         intDefault(k["rateLimitRPD"], 0),
		RateLimitConcurrency: intDefault(k["rateLimitConcurrency"], 0),
		QueueTimeoutMs:       intDefault(k["queueTimeoutMs"], 0),
		TokenQuota:           intDefault(k["tokenQuota"], 0),
		ContextLimit:         intDefault(k["contextLimit"], 0),
		LimitMicros:          int64(intDefault(k["limitMicros"], 0)),
		LimitTokens:          int64(intDefault(k["limitTokens"], 0)),
		BudgetPeriod:         strings.TrimSpace(fmt.Sprint(stringDefault(k["budgetPeriod"], ""))),
		AlertPct:             intDefault(k["alertPct"], 0),
		HardCutoff:           boolVal(k["hardCutoff"]),
		ModelAccess:          access,
	}
	if pol.BudgetPeriod == "<nil>" {
		pol.BudgetPeriod = ""
	}
	fingerprint := fmt.Sprintf("%+v|%q", pol, access)
	if id, ok := materialized[fingerprint]; ok {
		return id, nil
	}
	if pol.RateLimitRPM == 0 && pol.RateLimitTPM == 0 && pol.RateLimitRPH == 0 &&
		pol.RateLimitRPD == 0 && pol.RateLimitConcurrency == 0 && pol.QueueTimeoutMs == 0 &&
		pol.TokenQuota == 0 && pol.ContextLimit == 0 && pol.LimitMicros == 0 &&
		pol.LimitTokens == 0 && pol.AlertPct == 0 && !pol.HardCutoff && len(access) == 0 {
		materialized[fingerprint] = db.PolicyTemplateUnlimited
		return db.PolicyTemplateUnlimited, nil
	}
	name, _ := k["name"].(string)
	if strings.TrimSpace(name) == "" {
		name, _ = k["id"].(string)
	}
	pol.ID = uuid.NewString()
	pol.Name = "Migrated — " + strings.TrimSpace(name)
	pol.Description = "Materialized from an imported key's pre-policy settings."
	accessJSON, _ := json.Marshal(access)
	now := nowISO()
	if _, err := tx.Exec(
		`INSERT INTO policies(id, tenant_id, name, description, is_template,
		        rate_limit_rpm, rate_limit_rph, rate_limit_rpd, rate_limit_tpm,
		        rate_limit_concurrency, queue_timeout_ms, token_quota, context_limit,
		        limit_micros, limit_tokens, budget_period, alert_pct, hard_cutoff,
		        expiry_days, model_access, created_at, updated_at)
		 VALUES(?, 'default', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?)`,
		pol.ID, pol.Name, pol.Description, false,
		pol.RateLimitRPM, pol.RateLimitRPH, pol.RateLimitRPD, pol.RateLimitTPM,
		pol.RateLimitConcurrency, pol.QueueTimeoutMs, pol.TokenQuota, pol.ContextLimit,
		pol.LimitMicros, pol.LimitTokens, pol.BudgetPeriod, pol.AlertPct, pol.HardCutoff,
		string(accessJSON), now, now,
	); err != nil {
		return "", fmt.Errorf("materialize policy for imported key: %w", err)
	}
	materialized[fingerprint] = pol.ID
	policyIDs[pol.ID] = true
	return pol.ID, nil
}

// boolVal reads a backup boolean strictly: only true / 1 count. The shared
// boolToInt treats absence as 1 (its isActive contract), which would turn
// a missing hardCutoff into a hard cutoff.
func boolVal(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case float64:
		return t == 1
	case int64:
		return t == 1
	case int:
		return t == 1
	}
	return false
}
