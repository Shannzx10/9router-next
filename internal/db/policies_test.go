package db

import (
	"errors"
	"testing"
)

// seedLegacyKey inserts a pre-policy key row directly, the shape an
// existing install carries into the migration.
func seedLegacyKey(t *testing.T, repo *Repo, id, name, planID string, rpm, quota int) {
	t.Helper()
	if _, err := repo.db.Exec(
		`INSERT INTO apiKeys(id, key, name, machineId, isActive, createdAt, planId, rateLimitRPM, tokenQuota, policyId)
		 VALUES(?, ?, ?, '', 1, '2026-01-01T00:00:00Z', ?, ?, ?, '')`,
		id, "sk-"+id, name, planID, rpm, quota); err != nil {
		t.Fatalf("seed key %s: %v", id, err)
	}
}

func TestPolicyTemplatesSeeded(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	policies, err := repo.ListPolicies()
	if err != nil {
		t.Fatalf("ListPolicies: %v", err)
	}
	if len(policies) < 3 {
		t.Fatalf("policies = %d, want at least the 3 templates", len(policies))
	}
	// Templates first.
	for i, id := range []string{PolicyTemplateUnlimited, PolicyTemplateBuyerChat, PolicyTemplateRateLimited} {
		found := false
		for _, p := range policies[:3] {
			if p.ID == id {
				found = true
				if !p.IsTemplate {
					t.Errorf("%s not flagged template", id)
				}
			}
		}
		if !found {
			t.Errorf("template %s not in first 3 (index %d): %+v", id, i, policies[:3])
		}
	}
	buyer, err := repo.GetPolicy(PolicyTemplateBuyerChat)
	if err != nil {
		t.Fatal(err)
	}
	if buyer.LimitMicros != 10_000_000 || buyer.BudgetPeriod != "monthly" || !buyer.HardCutoff ||
		buyer.ExpiryDays != 30 || buyer.RateLimitRPM != 60 || len(buyer.ModelAccess) != 0 {
		t.Errorf("buyer template = %+v", buyer)
	}
	rl, err := repo.GetPolicy(PolicyTemplateRateLimited)
	if err != nil {
		t.Fatal(err)
	}
	if rl.RateLimitRPM != 60 || rl.RateLimitConcurrency != 5 || rl.QueueTimeoutMs != 60000 {
		t.Errorf("rate limited template = %+v", rl)
	}
}

func TestPolicyCRUDAndTemplateProtection(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	created, err := repo.CreatePolicy(Policy{Name: "Custom", RateLimitRPM: 10, ModelAccess: []string{"gpt-*", "!gpt-4o"}})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == "" || created.IsTemplate {
		t.Fatalf("created = %+v", created)
	}
	created.RateLimitRPM = 20
	updated, err := repo.UpdatePolicy(created)
	if err != nil {
		t.Fatal(err)
	}
	if updated.RateLimitRPM != 20 || len(updated.ModelAccess) != 2 {
		t.Errorf("updated = %+v", updated)
	}
	// Templates refuse edit and delete at the repo layer too.
	tpl, _ := repo.GetPolicy(PolicyTemplateUnlimited)
	tpl.RateLimitRPM = 1
	if _, err := repo.UpdatePolicy(tpl); !errors.Is(err, ErrPolicyTemplate) {
		t.Errorf("template update err = %v, want ErrPolicyTemplate", err)
	}
	if err := repo.DeletePolicy(PolicyTemplateUnlimited); !errors.Is(err, ErrPolicyTemplate) {
		t.Errorf("template delete err = %v, want ErrPolicyTemplate", err)
	}
	// Duplicate a template to customize it.
	dup, err := repo.DuplicatePolicy(PolicyTemplateBuyerChat, "")
	if err != nil {
		t.Fatal(err)
	}
	if dup.IsTemplate || dup.LimitMicros != 10_000_000 || dup.Name != "Buyer Chat copy" {
		t.Errorf("dup = %+v", dup)
	}
	if err := repo.DeletePolicy(dup.ID); err != nil {
		t.Errorf("delete unused dup: %v", err)
	}
	if _, err := repo.GetPolicy("nope"); !errors.Is(err, ErrPolicyNotFound) {
		t.Errorf("missing policy err = %v", err)
	}
}

// TestMigratePolicies covers the whole conversion: plan + key overrides
// materialize, plain keys dedupe, all-zero keys take Unlimited, a second
// run changes nothing.
func TestMigratePolicies(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	// A legacy plan with an allowlist.
	if err := repo.CreatePlan(Plan{
		ID: "pro", Name: "Pro", RPMLimit: 120, LimitMicros: 5_000_000,
		Period: "monthly", HardCutoff: true, AllowedModels: []string{"claude-*"},
	}); err != nil {
		t.Fatal(err)
	}
	// Key on the plan with an RPM override and its own allowlist row.
	seedLegacyKey(t, repo, "k-plan", "Plan Key", "pro", 600, 0)
	if _, err := repo.db.Exec(
		`INSERT INTO api_key_model_access(api_key_id, model, created_at) VALUES('k-plan', 'gpt-4o', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	// Key on the plan with no overrides: shares the converted plan policy.
	seedLegacyKey(t, repo, "k-plan-plain", "Plan Plain", "pro", 0, 0)
	// Two identical plain keys: dedupe to one materialized policy.
	seedLegacyKey(t, repo, "k-a", "Alpha", "", 30, 1000)
	seedLegacyKey(t, repo, "k-b", "Beta", "", 30, 1000)
	// All-zero key: Unlimited template.
	seedLegacyKey(t, repo, "k-zero", "Zero", "", 0, 0)

	if err := MigratePolicies(repo.db); err != nil {
		t.Fatalf("MigratePolicies: %v", err)
	}

	polOf := func(keyID string) Policy {
		t.Helper()
		p, err := repo.GetPolicyForKeyID(keyID)
		if err != nil {
			t.Fatalf("policy for %s: %v", keyID, err)
		}
		if p.ID == "" {
			t.Fatalf("key %s has no policy after migration", keyID)
		}
		return p
	}

	planKey := polOf("k-plan")
	if planKey.RateLimitRPM != 600 {
		t.Errorf("plan+override rpm = %d, want key override 600", planKey.RateLimitRPM)
	}
	if planKey.LimitMicros != 5_000_000 || !planKey.HardCutoff {
		t.Errorf("plan budget lost: %+v", planKey)
	}
	access := map[string]bool{}
	for _, m := range planKey.ModelAccess {
		access[m] = true
	}
	if !access["gpt-4o"] || !access["claude-*"] {
		t.Errorf("model access = %v, want union of key rows and plan patterns", planKey.ModelAccess)
	}
	if planKey.Name != "Migrated — Plan Key" {
		t.Errorf("materialized name = %q", planKey.Name)
	}

	plain := polOf("k-plan-plain")
	if plain.ID != "plan-pro" || plain.RateLimitRPM != 120 {
		t.Errorf("plain plan key policy = %+v, want shared plan-pro", plain)
	}

	a, b := polOf("k-a"), polOf("k-b")
	if a.ID != b.ID {
		t.Errorf("identical keys did not dedupe: %s vs %s", a.ID, b.ID)
	}
	if a.RateLimitRPM != 30 || a.TokenQuota != 1000 {
		t.Errorf("plain key policy = %+v", a)
	}
	if z := polOf("k-zero"); z.ID != PolicyTemplateUnlimited {
		t.Errorf("all-zero key policy = %s, want Unlimited template", z.ID)
	}

	before, err := repo.ListPolicies()
	if err != nil {
		t.Fatal(err)
	}
	if err := MigratePolicies(repo.db); err != nil {
		t.Fatalf("second MigratePolicies: %v", err)
	}
	after, err := repo.ListPolicies()
	if err != nil {
		t.Fatal(err)
	}
	if len(before) != len(after) {
		t.Errorf("migration not idempotent: %d policies then %d", len(before), len(after))
	}
	for _, k := range []string{"k-plan", "k-plan-plain", "k-a", "k-b", "k-zero"} {
		polOf(k)
	}
	// Key counts ride the list.
	for _, p := range after {
		if p.ID == a.ID && p.KeyCount != 2 {
			t.Errorf("deduped policy keyCount = %d, want 2", p.KeyCount)
		}
	}
}
