package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Policy is the single governance entity for API keys (operator decision,
// 2026-12-16): every key carries exactly one policyId, and every enforcement
// surface — rate limits, queue, lifetime quota, period budget, context
// ceiling, model access — reads the policy, never the key's legacy columns
// and never a plan. The legacy per-key columns and the plans /
// api_key_model_access tables are kept for rollback safety and as the
// migration source; nothing on the request path reads them.
//
// ModelAccess is stored as a JSON array in one TEXT column on both engines.
// The plans table comma-joined its allowlist; JSON is used here because a
// pattern may itself contain a comma, and because the wire shape is already
// a JSON array. Patterns keep the existing language: globs plus !deny /
// -deny entries (see internal/handlers/chat/access.go).
type Policy struct {
	ID                   string
	TenantID             string
	Name                 string
	Description          string
	IsTemplate           bool
	KeyCount             int
	RateLimitRPM         int
	RateLimitRPH         int
	RateLimitRPD         int
	RateLimitTPM         int
	RateLimitConcurrency int
	QueueTimeoutMs       int
	TokenQuota           int
	ContextLimit         int
	LimitMicros          int64
	LimitTokens          int64
	BudgetPeriod         string
	AlertPct             int
	HardCutoff           bool
	ExpiryDays           int
	ModelAccess          []string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// Template policy ids are fixed so seeding is idempotent on every boot and
// a key created against a template keeps pointing at it across restores.
const (
	PolicyTemplateUnlimited   = "template-unlimited"
	PolicyTemplateBuyerChat   = "template-buyer-chat"
	PolicyTemplateRateLimited = "template-rate-limited"
)

// ErrPolicyNotFound reports a policy id that does not resolve.
var ErrPolicyNotFound = errors.New("policy not found")

// ErrPolicyTemplate reports an attempt to edit or delete a seeded template.
// Templates are duplicable, not editable: duplicate to customize.
var ErrPolicyTemplate = errors.New("policy is a template; duplicate it to customize")

const policyTable = "policies"
const policySelectCols = `id, tenant_id, name, description, is_template,
	rate_limit_rpm, rate_limit_rph, rate_limit_rpd, rate_limit_tpm,
	rate_limit_concurrency, queue_timeout_ms, token_quota, context_limit,
	limit_micros, limit_tokens, budget_period, alert_pct, hard_cutoff,
	expiry_days, model_access, created_at, updated_at`

func policyTemplates() []Policy {
	return []Policy{
		{
			ID: PolicyTemplateUnlimited, TenantID: "default", Name: "Unlimited",
			Description: "No rate limits, quota, budget, context ceiling or model restriction.",
			IsTemplate:  true, ModelAccess: []string{},
		},
		{
			ID: PolicyTemplateBuyerChat, TenantID: "default", Name: "Buyer Chat",
			Description:  "Resale chat key: $10/month hard cap, 60 rpm, expires 30 days after issue.",
			IsTemplate:   true,
			RateLimitRPM: 60,
			LimitMicros:  10_000_000, BudgetPeriod: PlanPeriodMonthly,
			AlertPct: 80, HardCutoff: true, ExpiryDays: 30,
			ModelAccess: []string{},
		},
		{
			ID: PolicyTemplateRateLimited, TenantID: "default", Name: "Rate Limited",
			Description:          "60 requests/minute, 5 concurrent, queue up to 60s for a slot.",
			IsTemplate:           true,
			RateLimitRPM:         60,
			RateLimitConcurrency: 5,
			QueueTimeoutMs:       60000,
			ModelAccess:          []string{},
		},
	}
}

// EnsurePolicyTemplates seeds the three templates if the policies table
// exists. Safe on every boot; existing rows (including operator-renamed
// templates, should that ever be allowed) are left alone.
func EnsurePolicyTemplates(db *sql.DB) error {
	if db == nil {
		return nil
	}
	exists, err := tableExistsAny(db, policyTable)
	if err != nil || !exists {
		return err
	}
	for _, p := range policyTemplates() {
		if err := insertPolicyIgnore(db, p); err != nil {
			return err
		}
	}
	return nil
}

func insertPolicyIgnore(db *sql.DB, p Policy) error {
	now := time.Now().UTC().Format(time.RFC3339)
	access, _ := json.Marshal(normalizePatterns(p.ModelAccess))
	_, err := db.Exec(`INSERT INTO `+policyTable+` (`+policyInsertCols+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO NOTHING`,
		policyInsertArgs(p, string(access), now)...) //nolint:noctx
	if err != nil {
		return fmt.Errorf("policies: seed %s: %w", p.ID, err)
	}
	return nil
}

const policyInsertCols = `id, tenant_id, name, description, is_template,
	rate_limit_rpm, rate_limit_rph, rate_limit_rpd, rate_limit_tpm,
	rate_limit_concurrency, queue_timeout_ms, token_quota, context_limit,
	limit_micros, limit_tokens, budget_period, alert_pct, hard_cutoff,
	expiry_days, model_access, created_at, updated_at`

func policyInsertArgs(p Policy, accessJSON, now string) []any {
	tenant := p.TenantID
	if tenant == "" {
		tenant = "default"
	}
	return []any{
		p.ID, tenant, p.Name, p.Description, p.IsTemplate,
		p.RateLimitRPM, p.RateLimitRPH, p.RateLimitRPD, p.RateLimitTPM,
		p.RateLimitConcurrency, p.QueueTimeoutMs, p.TokenQuota, p.ContextLimit,
		p.LimitMicros, p.LimitTokens, p.BudgetPeriod, p.AlertPct, p.HardCutoff,
		p.ExpiryDays, accessJSON, now, now,
	}
}

// normalizePatterns trims, drops blanks and dedupes preserving order.
func normalizePatterns(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, m := range in {
		m = strings.TrimSpace(m)
		if m == "" || seen[m] {
			continue
		}
		seen[m] = true
		out = append(out, m)
	}
	return out
}

// scanPolicyRow scans one row in policySelectCols order. is_template and
// hard_cutoff are INTEGER on SQLite and BOOLEAN on PostgreSQL, so they are
// scanned through any and coerced.
func scanPolicyRow(row rowScanner) (Policy, error) {
	var p Policy
	var isTemplate, hardCutoff any
	var accessJSON, created, updated string
	err := row.Scan(
		&p.ID, &p.TenantID, &p.Name, &p.Description, &isTemplate,
		&p.RateLimitRPM, &p.RateLimitRPH, &p.RateLimitRPD, &p.RateLimitTPM,
		&p.RateLimitConcurrency, &p.QueueTimeoutMs, &p.TokenQuota, &p.ContextLimit,
		&p.LimitMicros, &p.LimitTokens, &p.BudgetPeriod, &p.AlertPct, &hardCutoff,
		&p.ExpiryDays, &accessJSON, &created, &updated,
	)
	if err != nil {
		return Policy{}, err
	}
	p.IsTemplate = scanBool(isTemplate)
	p.HardCutoff = scanBool(hardCutoff)
	p.ModelAccess = parseModelAccess(accessJSON)
	p.CreatedAt = parsePlanTime(created)
	p.UpdatedAt = parsePlanTime(updated)
	return p, nil
}

func scanBool(v any) bool {
	switch b := v.(type) {
	case bool:
		return b
	case int64:
		return b != 0
	case int:
		return b != 0
	case []byte:
		return string(b) == "1" || string(b) == "true" || string(b) == "t"
	case string:
		return b == "1" || b == "true" || b == "t"
	}
	return false
}

// parseModelAccess reads the stored JSON array. A legacy comma-joined value
// (should one ever be written by hand) is split the way plans stored it, so
// a hand-edited row degrades to patterns rather than to no restriction.
func parseModelAccess(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(s), &out); err == nil {
		return normalizePatterns(out)
	}
	return normalizePatterns(strings.Split(s, ","))
}

// GetPolicy returns one policy by id, with its live key count.
func (r *Repo) GetPolicy(id string) (Policy, error) {
	if r == nil || r.db == nil || strings.TrimSpace(id) == "" {
		return Policy{}, ErrPolicyNotFound
	}
	p, err := scanPolicyRow(r.db.QueryRow( //nolint:noctx
		`SELECT `+policySelectCols+` FROM `+policyTable+` WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Policy{}, ErrPolicyNotFound
	}
	if err != nil {
		return Policy{}, fmt.Errorf("policies: get %s: %w", id, err)
	}
	if n, err := r.CountPolicyKeys(id); err == nil {
		p.KeyCount = n
	}
	return p, nil
}

// ListPolicies returns every policy, templates first, each with its key
// count from one grouped join — never a count query per row (§4.A).
func (r *Repo) ListPolicies() ([]Policy, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("policies: list: nil repo")
	}
	if err := EnsurePolicyTemplates(r.db); err != nil {
		return nil, err
	}
	rows, err := r.db.Query( //nolint:noctx
		`SELECT ` + policySelectColsPrefixed() + `, COUNT(k.id)
		   FROM ` + policyTable + ` p LEFT JOIN apiKeys k ON k.policyId = p.id
		  GROUP BY ` + policySelectColsPrefixed() + `
		  ORDER BY p.is_template DESC, p.name ASC, p.id ASC`)
	if err != nil {
		// A fixture database without apiKeys.policyId yet still lists
		// policies; counts read as zero rather than failing the page.
		rows, err = r.db.Query( //nolint:noctx
			`SELECT ` + policySelectCols + `, 0 FROM ` + policyTable + `
			  ORDER BY is_template DESC, name ASC, id ASC`)
		if err != nil {
			return nil, fmt.Errorf("policies: list: %w", err)
		}
	}
	defer func() { _ = rows.Close() }()
	out := []Policy{}
	for rows.Next() {
		var p Policy
		var isTemplate, hardCutoff any
		var accessJSON, created, updated string
		if err := rows.Scan(
			&p.ID, &p.TenantID, &p.Name, &p.Description, &isTemplate,
			&p.RateLimitRPM, &p.RateLimitRPH, &p.RateLimitRPD, &p.RateLimitTPM,
			&p.RateLimitConcurrency, &p.QueueTimeoutMs, &p.TokenQuota, &p.ContextLimit,
			&p.LimitMicros, &p.LimitTokens, &p.BudgetPeriod, &p.AlertPct, &hardCutoff,
			&p.ExpiryDays, &accessJSON, &created, &updated, &p.KeyCount,
		); err != nil {
			return nil, fmt.Errorf("policies: list scan: %w", err)
		}
		p.IsTemplate = scanBool(isTemplate)
		p.HardCutoff = scanBool(hardCutoff)
		p.ModelAccess = parseModelAccess(accessJSON)
		p.CreatedAt = parsePlanTime(created)
		p.UpdatedAt = parsePlanTime(updated)
		out = append(out, p)
	}
	return out, rows.Err()
}

func policySelectColsPrefixed() string {
	parts := strings.Split(policySelectCols, ",")
	for i, c := range parts {
		parts[i] = "p." + strings.TrimSpace(c)
	}
	return strings.Join(parts, ", ")
}

// CreatePolicy inserts a non-template policy, minting an id when empty.
func (r *Repo) CreatePolicy(p Policy) (Policy, error) {
	if r == nil || r.db == nil {
		return Policy{}, fmt.Errorf("policies: create: nil repo")
	}
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	p.IsTemplate = false
	p.ModelAccess = normalizePatterns(p.ModelAccess)
	access, _ := json.Marshal(p.ModelAccess)
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := r.db.Exec( //nolint:noctx
		`INSERT INTO `+policyTable+` (`+policyInsertCols+`)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		policyInsertArgs(p, string(access), now)...); err != nil {
		return Policy{}, fmt.Errorf("policies: create: %w", err)
	}
	return r.GetPolicy(p.ID)
}

// UpdatePolicy rewrites a policy's mutable fields. Templates are refused
// with ErrPolicyTemplate: duplicate to customize, so a template every
// operator recognizes can never silently change meaning under its keys.
func (r *Repo) UpdatePolicy(p Policy) (Policy, error) {
	existing, err := r.GetPolicy(p.ID)
	if err != nil {
		return Policy{}, err
	}
	if existing.IsTemplate {
		return Policy{}, ErrPolicyTemplate
	}
	p.IsTemplate = false
	p.ModelAccess = normalizePatterns(p.ModelAccess)
	access, _ := json.Marshal(p.ModelAccess)
	if _, err := r.db.Exec( //nolint:noctx
		`UPDATE `+policyTable+` SET name = ?, description = ?,
		 rate_limit_rpm = ?, rate_limit_rph = ?, rate_limit_rpd = ?, rate_limit_tpm = ?,
		 rate_limit_concurrency = ?, queue_timeout_ms = ?, token_quota = ?, context_limit = ?,
		 limit_micros = ?, limit_tokens = ?, budget_period = ?, alert_pct = ?, hard_cutoff = ?,
		 expiry_days = ?, model_access = ?, updated_at = ? WHERE id = ?`,
		p.Name, p.Description,
		p.RateLimitRPM, p.RateLimitRPH, p.RateLimitRPD, p.RateLimitTPM,
		p.RateLimitConcurrency, p.QueueTimeoutMs, p.TokenQuota, p.ContextLimit,
		p.LimitMicros, p.LimitTokens, p.BudgetPeriod, p.AlertPct, p.HardCutoff,
		p.ExpiryDays, string(access), time.Now().UTC().Format(time.RFC3339), p.ID,
	); err != nil {
		return Policy{}, fmt.Errorf("policies: update %s: %w", p.ID, err)
	}
	return r.GetPolicy(p.ID)
}

// DeletePolicy removes a policy. The caller checks template/in-use first;
// this refuses templates itself so no path can delete one.
func (r *Repo) DeletePolicy(id string) error {
	existing, err := r.GetPolicy(id)
	if err != nil {
		return err
	}
	if existing.IsTemplate {
		return ErrPolicyTemplate
	}
	if _, err := r.db.Exec(`DELETE FROM `+policyTable+` WHERE id = ?`, id); err != nil { //nolint:noctx
		return fmt.Errorf("policies: delete %s: %w", id, err)
	}
	return nil
}

// DuplicatePolicy copies a policy (template or not) into a new
// non-template policy. An empty name becomes "<name> copy".
func (r *Repo) DuplicatePolicy(id, name string) (Policy, error) {
	src, err := r.GetPolicy(id)
	if err != nil {
		return Policy{}, err
	}
	src.ID = uuid.NewString()
	src.IsTemplate = false
	src.KeyCount = 0
	if strings.TrimSpace(name) != "" {
		src.Name = strings.TrimSpace(name)
	} else {
		src.Name = src.Name + " copy"
	}
	return r.CreatePolicy(src)
}

// CountPolicyKeys returns how many keys carry a policy.
func (r *Repo) CountPolicyKeys(policyID string) (int, error) {
	if r == nil || r.db == nil || policyID == "" {
		return 0, fmt.Errorf("policies: count keys: nil repo or empty id")
	}
	var n int
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM apiKeys WHERE policyId = ?`, policyID).Scan(&n); err != nil { //nolint:noctx
		return 0, fmt.Errorf("policies: count keys: %w", err)
	}
	return n, nil
}

// SetApiKeyPolicy assigns a policy to one key. The policy must exist: a
// dangling id would resolve to no limits at all, which is exactly the
// silent-widening this entity exists to prevent.
func (r *Repo) SetApiKeyPolicy(keyID, policyID string) error {
	if r == nil || r.db == nil || keyID == "" {
		return fmt.Errorf("policies: set for key: nil repo or empty key id")
	}
	if _, err := r.GetPolicy(policyID); err != nil {
		return err
	}
	res, err := r.db.Exec(`UPDATE apiKeys SET policyId = ? WHERE id = ?`, policyID, keyID) //nolint:noctx
	if err != nil {
		return fmt.Errorf("policies: set for key %s: %w", keyID, err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return fmt.Errorf("policies: set for key %s: %w", keyID, sql.ErrNoRows)
	}
	return nil
}

// GetPoliciesForKeys returns the policy of every key id in one joined
// query (§4.A). Keys without a resolvable policy are absent from the map.
func (r *Repo) GetPoliciesForKeys(ids []string) (map[string]Policy, error) {
	out := make(map[string]Policy, len(ids))
	if r == nil || r.db == nil || len(ids) == 0 {
		return out, nil
	}
	placeholders, args := inPlaceholders(ids)
	if len(placeholders) == 0 {
		return out, nil
	}
	rows, err := r.db.Query( //nolint:noctx
		`SELECT k.id, `+policySelectColsPrefixed()+`
		   FROM apiKeys k JOIN `+policyTable+` p ON k.policyId = p.id
		  WHERE k.id IN (`+strings.Join(placeholders, ",")+`)`, args...)
	if err != nil {
		return nil, fmt.Errorf("policies: get for keys: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var keyID string
		var p Policy
		var isTemplate, hardCutoff any
		var accessJSON, created, updated string
		if err := rows.Scan(&keyID,
			&p.ID, &p.TenantID, &p.Name, &p.Description, &isTemplate,
			&p.RateLimitRPM, &p.RateLimitRPH, &p.RateLimitRPD, &p.RateLimitTPM,
			&p.RateLimitConcurrency, &p.QueueTimeoutMs, &p.TokenQuota, &p.ContextLimit,
			&p.LimitMicros, &p.LimitTokens, &p.BudgetPeriod, &p.AlertPct, &hardCutoff,
			&p.ExpiryDays, &accessJSON, &created, &updated,
		); err != nil {
			return nil, fmt.Errorf("policies: get for keys scan: %w", err)
		}
		p.IsTemplate = scanBool(isTemplate)
		p.HardCutoff = scanBool(hardCutoff)
		p.ModelAccess = parseModelAccess(accessJSON)
		p.CreatedAt = parsePlanTime(created)
		p.UpdatedAt = parsePlanTime(updated)
		out[keyID] = p
	}
	return out, rows.Err()
}

// GetPolicyForKeyID resolves the policy of a key the caller knows only by
// id (capacity adapter, self-service). ErrPolicyNotFound means the key has
// no policy or does not exist.
func (r *Repo) GetPolicyForKeyID(keyID string) (Policy, error) {
	if r == nil || r.db == nil || keyID == "" {
		return Policy{}, ErrPolicyNotFound
	}
	policies, err := r.GetPoliciesForKeys([]string{keyID})
	if err != nil {
		return Policy{}, err
	}
	p, ok := policies[keyID]
	if !ok {
		return Policy{}, ErrPolicyNotFound
	}
	return p, nil
}

func inPlaceholders(ids []string) ([]string, []any) {
	placeholders := make([]string, 0, len(ids))
	args := make([]any, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		placeholders = append(placeholders, "?")
		args = append(args, id)
	}
	return placeholders, args
}

// policyFingerprint identifies an effective policy for migration dedupe:
// every enforcement field plus the sorted model access. Name, description
// and template flag are identity, not enforcement, so they are excluded.
func policyFingerprint(p Policy) string {
	access := normalizePatterns(p.ModelAccess)
	sorted := append([]string(nil), access...)
	sort.Strings(sorted)
	b, _ := json.Marshal(struct {
		Policy
		SortedAccess []string
	}{
		Policy: Policy{
			RateLimitRPM: p.RateLimitRPM, RateLimitRPH: p.RateLimitRPH,
			RateLimitRPD: p.RateLimitRPD, RateLimitTPM: p.RateLimitTPM,
			RateLimitConcurrency: p.RateLimitConcurrency, QueueTimeoutMs: p.QueueTimeoutMs,
			TokenQuota: p.TokenQuota, ContextLimit: p.ContextLimit,
			LimitMicros: p.LimitMicros, LimitTokens: p.LimitTokens,
			BudgetPeriod: p.BudgetPeriod, AlertPct: p.AlertPct,
			HardCutoff: p.HardCutoff, ExpiryDays: p.ExpiryDays,
		},
		SortedAccess: sorted,
	})
	return string(b)
}

// isZeroPolicy reports whether a policy enforces nothing.
func isZeroPolicy(p Policy) bool {
	return policyFingerprint(p) == policyFingerprint(Policy{})
}

// tableExistsAny / columnExistsAny probe either engine without depending
// on driver error strings.
func tableExistsAny(db *sql.DB, table string) (bool, error) {
	if engineOfHandle(db) == EnginePostgres {
		return pgTableExists(context.Background(), db, table)
	}
	return tableExistsOnDB(db, table)
}

func columnExistsAny(db *sql.DB, table, column string) (bool, error) {
	if engineOfHandle(db) == EnginePostgres {
		return pgColumnExists(context.Background(), db, table, column)
	}
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table)) //nolint:noctx
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var cid, notNull, pk int
		var name, colType string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			return false, err
		}
		if strings.EqualFold(name, column) {
			return true, nil
		}
	}
	return false, rows.Err()
}
