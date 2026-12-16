// Package policy resolves the effective policy for one API key: the single
// policy row the key's policyId points at. There is no overlay any more —
// plans and per-key limit columns are legacy migration source, and no
// enforcement surface reads them.
//
// It exists so there is exactly ONE answer to "what limits does this key
// have?". The rate limiter, the budget engine, the context ceiling and the
// model gate all read the same resolved value.
//
// Fail mode: Resolve fails OPEN. A missing policy or a failed read returns
// the zero policy (no limits), preserving the pre-policy behaviour of this
// layer: a broken policy read must not refuse traffic the key has always
// been allowed to send. The model-access gate is the deliberate exception —
// it reads the policy itself and fails CLOSED with 503, as it always has.
// Do not unify the two silently; they are different contracts.
package policy

import (
	"strings"

	"9router/proxy/internal/db"
	"9router/proxy/internal/models"
)

// Source loads one policy by id. *db.Repo satisfies it.
type Source interface {
	GetPolicy(id string) (db.Policy, error)
}

// PlanSource is the pre-policy name for Source, kept so wiring code that
// still says "plan" compiles while it is renamed. It resolves policies.
type PlanSource = Source

// EffectivePolicy is the resolved policy for one API key.
type EffectivePolicy struct {
	PolicyID   string
	PolicyName string
	// PlanID is the pre-policy field name, kept equal to PolicyID for
	// callers not yet renamed. New code reads PolicyID.
	PlanID         string
	RPM            int
	TPM            int
	RPH            int
	RPD            int
	Concurrency    int
	QueueTimeoutMs int
	// TokenQuota caps the key's cumulative prompt+completion tokens across
	// its lifetime, measured per key even when the policy is shared.
	TokenQuota int
	// ContextLimit caps the context window one request may use.
	ContextLimit int
	// LimitMicros / LimitTokens are the per-period budget ceilings.
	LimitMicros int64
	LimitTokens int64
	// Period is the budget window: daily | weekly | monthly | total.
	Period string
	// AlertPct is the spend percentage at which a warning is raised.
	AlertPct int
	// HardCutoff refuses the request once the period budget is exhausted.
	HardCutoff bool
	// ExpiryDays is the relative expiry applied at key creation; the key's
	// absolute expiresAt is what auth enforces.
	ExpiryDays int
	// ModelAccess is the policy's model pattern list (globs plus !deny).
	// Empty means no restriction.
	ModelAccess []string
	// AllowedModels mirrors ModelAccess under its pre-policy name.
	AllowedModels []string
}

// Resolve returns the effective policy for a key. A nil key, a key with no
// policyId, a nil Source, or a failed/missing policy read all resolve to
// the zero policy (fail-open, see package doc).
func Resolve(src Source, key *models.APIKey) EffectivePolicy {
	var out EffectivePolicy
	if key == nil || src == nil || key.PolicyID == nil {
		return out
	}
	id := strings.TrimSpace(*key.PolicyID)
	if id == "" {
		return out
	}
	p, err := src.GetPolicy(id)
	if err != nil {
		return out
	}
	return FromPolicy(p)
}

// FromPolicy projects a stored policy onto the effective shape.
func FromPolicy(p db.Policy) EffectivePolicy {
	access := p.ModelAccess
	if access == nil {
		access = []string{}
	}
	return EffectivePolicy{
		PolicyID:       p.ID,
		PolicyName:     p.Name,
		PlanID:         p.ID,
		RPM:            p.RateLimitRPM,
		TPM:            p.RateLimitTPM,
		RPH:            p.RateLimitRPH,
		RPD:            p.RateLimitRPD,
		Concurrency:    p.RateLimitConcurrency,
		QueueTimeoutMs: p.QueueTimeoutMs,
		TokenQuota:     p.TokenQuota,
		ContextLimit:   p.ContextLimit,
		LimitMicros:    p.LimitMicros,
		LimitTokens:    p.LimitTokens,
		Period:         p.BudgetPeriod,
		AlertPct:       p.AlertPct,
		HardCutoff:     p.HardCutoff,
		ExpiryDays:     p.ExpiryDays,
		ModelAccess:    access,
		AllowedModels:  access,
	}
}
