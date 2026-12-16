package policy

import (
	"errors"
	"testing"

	"9router/proxy/internal/db"
	"9router/proxy/internal/models"
)

// stubPolicies is a Source that answers from a map, or fails on demand.
type stubPolicies struct {
	policies map[string]db.Policy
	err      error
}

func (s stubPolicies) GetPolicy(id string) (db.Policy, error) {
	if s.err != nil {
		return db.Policy{}, s.err
	}
	p, ok := s.policies[id]
	if !ok {
		return db.Policy{}, errors.New("policy not found")
	}
	return p, nil
}

func TestResolve(t *testing.T) {
	pro := db.Policy{
		ID: "pro", Name: "Pro",
		RateLimitRPM: 120, RateLimitTPM: 90000, RateLimitConcurrency: 4,
		QueueTimeoutMs: 5000, TokenQuota: 42, ContextLimit: 128000,
		LimitMicros: 5_000_000, LimitTokens: 1_000_000,
		BudgetPeriod: "monthly", AlertPct: 80, HardCutoff: true, ExpiryDays: 30,
		ModelAccess: []string{"gpt-4o", "claude-*"},
	}
	src := stubPolicies{policies: map[string]db.Policy{"pro": pro}}

	want := EffectivePolicy{
		PolicyID: "pro", PolicyName: "Pro", PlanID: "pro",
		RPM: 120, TPM: 90000, Concurrency: 4, QueueTimeoutMs: 5000,
		TokenQuota: 42, ContextLimit: 128000,
		LimitMicros: 5_000_000, LimitTokens: 1_000_000,
		Period: "monthly", AlertPct: 80, HardCutoff: true, ExpiryDays: 30,
		ModelAccess:   []string{"gpt-4o", "claude-*"},
		AllowedModels: []string{"gpt-4o", "claude-*"},
	}

	tests := []struct {
		name string
		src  Source
		key  *models.APIKey
		want EffectivePolicy
	}{
		{"nil key resolves to the zero policy", src, nil, EffectivePolicy{}},
		{
			// Legacy key columns are never an enforcement source again.
			"key columns without a policy resolve to zero",
			src,
			&models.APIKey{RateLimitRPM: new(30), TokenQuota: new(99), ContextLimit: new(1000)},
			EffectivePolicy{},
		},
		{"empty policy id resolves to zero", src, &models.APIKey{PolicyID: new("")}, EffectivePolicy{}},
		{"assigned policy governs every axis", src, &models.APIKey{PolicyID: new("pro")}, want},
		{
			"key columns do not override the policy",
			src,
			&models.APIKey{PolicyID: new("pro"), RateLimitRPM: new(600), TokenQuota: new(1)},
			want,
		},
		// Fail-open is this surface's documented mode (model access is the
		// fail-closed one): a failed read degrades to no limits rather
		// than refusing every request on a storage blip.
		{"failed policy read degrades to zero", stubPolicies{err: errors.New("db down")},
			&models.APIKey{PolicyID: new("pro")}, EffectivePolicy{}},
		{"missing policy row degrades to zero", src,
			&models.APIKey{PolicyID: new("ghost")}, EffectivePolicy{}},
		{"nil source degrades to zero", nil,
			&models.APIKey{PolicyID: new("pro")}, EffectivePolicy{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Resolve(tt.src, tt.key)
			if got.PolicyID != tt.want.PolicyID || got.RPM != tt.want.RPM || got.TPM != tt.want.TPM ||
				got.Concurrency != tt.want.Concurrency || got.QueueTimeoutMs != tt.want.QueueTimeoutMs ||
				got.TokenQuota != tt.want.TokenQuota || got.ContextLimit != tt.want.ContextLimit ||
				got.LimitMicros != tt.want.LimitMicros || got.LimitTokens != tt.want.LimitTokens ||
				got.Period != tt.want.Period || got.AlertPct != tt.want.AlertPct ||
				got.HardCutoff != tt.want.HardCutoff || got.ExpiryDays != tt.want.ExpiryDays ||
				len(got.ModelAccess) != len(tt.want.ModelAccess) {
				t.Fatalf("Resolve() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// TestResolvePolicyIDWhitespaceIsTrimmed guards the lookup key.
func TestResolvePolicyIDWhitespaceIsTrimmed(t *testing.T) {
	src := stubPolicies{policies: map[string]db.Policy{"pro": {ID: "pro", RateLimitRPM: 10}}}
	got := Resolve(src, &models.APIKey{PolicyID: new("  pro  ")})
	if got.RPM != 10 || got.PolicyID != "pro" {
		t.Errorf("Resolve() = %+v, want the pro policy (RPM 10)", got)
	}
}
