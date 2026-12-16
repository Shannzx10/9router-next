package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"9router/proxy/internal/budget"
	"9router/proxy/internal/db"
	"9router/proxy/internal/models"
)

// stubBudget is a budget.Reader with a fixed reading.
type stubBudget struct {
	spend budget.Spend
	err   error
	calls int
}

func (s *stubBudget) SpendForKeySince(_ context.Context, _, _ string) (budget.Spend, error) {
	s.calls++
	return s.spend, s.err
}

// testPolicies is the policy registry budgetKey writes into; each limiter
// under test reads it through stubPolicies.
var testPolicies = map[string]db.Policy{}

// testPoliciesMu guards testPolicies: governed() runs on request goroutines —
// TestRequireRateLimitQueuesConcurrentRequests drives two at once — and
// stubPolicies serves reads from the limiter's own worker.
var testPoliciesMu sync.RWMutex

type stubPolicies struct{}

func (stubPolicies) GetPolicy(id string) (db.Policy, error) {
	testPoliciesMu.RLock()
	defer testPoliciesMu.RUnlock()
	p, ok := testPolicies[id]
	if !ok {
		return db.Policy{}, errors.New("policy not found")
	}
	return p, nil
}

// budgetKey builds a key governed by a policy carrying the budget.
func budgetKey(micros int64, tokens int64, period string, alertPct int, hardCutoff bool) *models.APIKey {
	testPoliciesMu.Lock()
	defer testPoliciesMu.Unlock()
	testPolicies["budget-policy"] = db.Policy{
		ID: "budget-policy", LimitMicros: micros, LimitTokens: tokens,
		BudgetPeriod: period, AlertPct: alertPct, HardCutoff: hardCutoff,
	}
	return &models.APIKey{ID: "budget", Key: "<redacted>", PolicyID: new("budget-policy")}
}

func budgetRequest(key *models.APIKey) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	return req.WithContext(withAPIKey(req, key))
}

// policyWithBudget registers a policy carrying only a budget.
func policyWithBudget(micros int64, period string) {
	testPoliciesMu.Lock()
	defer testPoliciesMu.Unlock()
	testPolicies["p1"] = db.Policy{
		ID: "p1", Name: "Budget policy", LimitMicros: micros,
		BudgetPeriod: period, HardCutoff: true,
	}
}

// TestBudgetRefusesExhaustedKey proves the per-period ceiling answers 402 once
// the measured spend reaches it, and that the response names the axis and the
// period reset so a client can back off for the right length of time.
func TestBudgetRefusesExhaustedKey(t *testing.T) {
	rl := NewRateLimiter(time.Minute)
	rl.SetPolicySource(stubPolicies{})
	rl.SetBudgetReader(&stubBudget{spend: budget.Spend{Micros: 2_000_000, Tokens: 10}})
	handler := RequireRateLimit(rl, nil, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	key := budgetKey(1_000_000, 0, budget.PeriodMonthly, 0, true)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, budgetRequest(key))
	if rec.Code != http.StatusPaymentRequired {
		t.Fatalf("status = %d, want 402", rec.Code)
	}
	if got := rec.Header().Get("X-Budget-Limit"); got != "1.00" {
		t.Errorf("X-Budget-Limit = %q, want 1.00", got)
	}
	if got := rec.Header().Get("X-Budget-Spent"); got != "2.00" {
		t.Errorf("X-Budget-Spent = %q, want 2.00", got)
	}
	// A monthly window has a reset, so Retry-After must name it.
	if rec.Header().Get("Retry-After") == "" {
		t.Error("Retry-After missing; a monthly budget resets")
	}
}

// TestBudgetTokenAxisRefusal proves the token ceiling refuses on its own axis
// when no cost ceiling is configured, with the token counts in the headers.
func TestBudgetTokenAxisRefusal(t *testing.T) {
	rl := NewRateLimiter(time.Minute)
	rl.SetPolicySource(stubPolicies{})
	rl.SetBudgetReader(&stubBudget{spend: budget.Spend{Micros: 0, Tokens: 5000}})
	handler := RequireRateLimit(rl, nil, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	key := budgetKey(0, 1000, budget.PeriodDaily, 0, true)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, budgetRequest(key))
	if rec.Code != http.StatusPaymentRequired {
		t.Fatalf("status = %d, want 402", rec.Code)
	}
	if got := rec.Header().Get("X-Budget-Limit"); got != "1000" {
		t.Errorf("X-Budget-Limit = %q, want 1000", got)
	}
	if got := rec.Header().Get("X-Budget-Spent"); got != "5000" {
		t.Errorf("X-Budget-Spent = %q, want 5000", got)
	}
}

// TestBudgetSoftCeilingAlertsButServes proves a key over its ceiling with
// hardCutoff off is served with a warning header rather than refused: the
// operator asked to be told, not to be cut off.
func TestBudgetSoftCeilingAlertsButServes(t *testing.T) {
	rl := NewRateLimiter(time.Minute)
	rl.SetPolicySource(stubPolicies{})
	reader := &stubBudget{spend: budget.Spend{Micros: 1_500_000, Tokens: 10}}
	rl.SetBudgetReader(reader)
	handler := RequireRateLimit(rl, nil, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	key := budgetKey(1_000_000, 0, budget.PeriodMonthly, 0, false)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, budgetRequest(key))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (soft ceiling alerts, it does not refuse)", rec.Code)
	}
	if got := rec.Header().Get("X-Budget-Status"); got != "approaching" {
		t.Errorf("X-Budget-Status = %q, want approaching", got)
	}
	if reader.calls != 1 {
		t.Errorf("reader called %d times, want 1", reader.calls)
	}
}

// TestBudgetAlertThresholdHeader proves the alert percentage raises the same
// warning header below the ceiling, which is the whole point of the threshold.
func TestBudgetAlertThresholdHeader(t *testing.T) {
	rl := NewRateLimiter(time.Minute)
	rl.SetPolicySource(stubPolicies{})
	rl.SetBudgetReader(&stubBudget{spend: budget.Spend{Micros: 850_000, Tokens: 0}})
	handler := RequireRateLimit(rl, nil, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	// 85% of a $1 ceiling, alerting at 80%.
	key := budgetKey(1_000_000, 0, budget.PeriodMonthly, 80, true)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, budgetRequest(key))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (under the ceiling)", rec.Code)
	}
	if got := rec.Header().Get("X-Budget-Status"); got != "approaching" {
		t.Errorf("X-Budget-Status = %q, want approaching", got)
	}
}

// TestBudgetUnarmedKeyCostsNoRead proves an install that has configured no
// budget pays nothing per request: the reader is never called, so the ledger
// is not touched on the hot path for the overwhelmingly common case.
func TestBudgetUnarmedKeyCostsNoRead(t *testing.T) {
	rl := NewRateLimiter(time.Minute)
	rl.SetPolicySource(stubPolicies{})
	reader := &stubBudget{spend: budget.Spend{Micros: 9_999_999}}
	rl.SetBudgetReader(reader)
	handler := RequireRateLimit(rl, nil, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	// No budget columns set at all.
	key := &models.APIKey{ID: "plain", Key: "sk-plain-abcdefghijklmnop"}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, budgetRequest(key))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if reader.calls != 0 {
		t.Errorf("reader called %d times, want 0 for an unarmed key", reader.calls)
	}
	if rec.Header().Get("X-Budget-Status") != "" {
		t.Error("X-Budget-Status set for a key with no budget")
	}
}

// TestBudgetReadFailureFailsOpen proves a storage blip does not lock a key out
// of a service it has always been able to call. The ceiling is a spend cap,
// not an access grant.
func TestBudgetReadFailureFailsOpen(t *testing.T) {
	rl := NewRateLimiter(time.Minute)
	rl.SetPolicySource(stubPolicies{})
	rl.SetBudgetReader(&stubBudget{err: errors.New("db down")})
	handler := RequireRateLimit(rl, nil, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	key := budgetKey(1_000_000, 0, budget.PeriodMonthly, 0, true)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, budgetRequest(key))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (fail open)", rec.Code)
	}
}

// TestBudgetNoReaderWiredFailsOpen proves a limiter with no budget reader
// wired — every setup that never called SetBudgetReader — serves traffic
// normally rather than dereferencing nil.
func TestBudgetNoReaderWiredFailsOpen(t *testing.T) {
	rl := NewRateLimiter(time.Minute)
	rl.SetPolicySource(stubPolicies{})
	handler := RequireRateLimit(rl, nil, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	key := budgetKey(1_000_000, 0, budget.PeriodMonthly, 0, true)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, budgetRequest(key))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (no reader wired)", rec.Code)
	}
}

// TestBudgetTotalPeriodHasNoRetryAfter proves a "total" budget refuses without
// a Retry-After: waiting never helps a lifetime-style ceiling, and promising
// otherwise sends the client into a retry loop that can only fail.
func TestBudgetTotalPeriodHasNoRetryAfter(t *testing.T) {
	rl := NewRateLimiter(time.Minute)
	rl.SetPolicySource(stubPolicies{})
	rl.SetBudgetReader(&stubBudget{spend: budget.Spend{Micros: 5_000_000, Tokens: 0}})
	handler := RequireRateLimit(rl, nil, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	key := budgetKey(1_000_000, 0, budget.PeriodTotal, 0, true)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, budgetRequest(key))
	if rec.Code != http.StatusPaymentRequired {
		t.Fatalf("status = %d, want 402", rec.Code)
	}
	if got := rec.Header().Get("Retry-After"); got != "" {
		t.Errorf("Retry-After = %q, want empty for a total budget", got)
	}
}

// TestBudgetRunsBeforeTPM proves the ordering: a key that is both over budget
// and over its TPM bucket is answered with the budget's 402, not the token
// bucket's 429. A client reading 429 would go looking at the wrong limit.
func TestBudgetRunsBeforeTPM(t *testing.T) {
	rl := NewRateLimiter(time.Minute)
	rl.SetPolicySource(stubPolicies{})
	rl.SetBudgetReader(&stubBudget{spend: budget.Spend{Micros: 2_000_000, Tokens: 0}})
	handler := RequireRateLimit(rl, nil, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	key := budgetKey(1_000_000, 0, budget.PeriodMonthly, 0, true)
	// A TPM limit of 1 token against a body that estimates higher, so the TPM
	// path would refuse with 429 if it ran first.
	testPoliciesMu.Lock()
	pol := testPolicies["budget-policy"]
	pol.RateLimitTPM = 1
	testPolicies["budget-policy"] = pol
	testPoliciesMu.Unlock()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, budgetRequest(key))
	if rec.Code != http.StatusPaymentRequired {
		t.Fatalf("status = %d, want 402 (budget is checked before TPM)", rec.Code)
	}
}

// TestBudgetKeyPolicyGoverns proves the key's assigned policy is the only
// budget source: another policy existing in the registry does not leak in.
func TestBudgetKeyPolicyGoverns(t *testing.T) {
	rl := NewRateLimiter(time.Minute)
	rl.SetPolicySource(stubPolicies{})
	reader := &stubBudget{spend: budget.Spend{Micros: 1_500_000, Tokens: 0}}
	rl.SetBudgetReader(reader)
	policyWithBudget(10_000_000, budget.PeriodTotal)
	handler := RequireRateLimit(rl, nil, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	// The key's $1 monthly policy ceiling refuses; the $10 policy it is not
	// assigned to is irrelevant.
	key := budgetKey(1_000_000, 0, budget.PeriodMonthly, 0, true)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, budgetRequest(key))
	if rec.Code != http.StatusPaymentRequired {
		t.Fatalf("status = %d, want 402 (the assigned policy ceiling governs)", rec.Code)
	}
}

// TestBudgetPolicyApplies proves the assigned policy's budget governs.
func TestBudgetPolicyApplies(t *testing.T) {
	rl := NewRateLimiter(time.Minute)
	rl.SetPolicySource(stubPolicies{})
	rl.SetBudgetReader(&stubBudget{spend: budget.Spend{Micros: 2_000_000, Tokens: 0}})
	policyWithBudget(1_000_000, budget.PeriodMonthly)
	handler := RequireRateLimit(rl, nil, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	key := &models.APIKey{ID: "policyonly", Key: "sk-policy-only", PolicyID: new("p1")}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, budgetRequest(key))
	if rec.Code != http.StatusPaymentRequired {
		t.Fatalf("status = %d, want 402 (the policy ceiling governs)", rec.Code)
	}
}

// governed converts a test key carrying legacy limit fields into a key
// governed by a registered policy with the same values, so limiter tests
// exercise the policy path. Keys already carrying a PolicyID pass through.
func governed(k *models.APIKey) *models.APIKey {
	if k == nil || (k.PolicyID != nil && *k.PolicyID != "") {
		return k
	}
	deref := func(v *int) int {
		if v == nil {
			return 0
		}
		return *v
	}
	pol := db.Policy{
		RateLimitRPM: deref(k.RateLimitRPM), RateLimitTPM: deref(k.RateLimitTPM),
		RateLimitRPH: deref(k.RateLimitRPH), RateLimitRPD: deref(k.RateLimitRPD),
		RateLimitConcurrency: deref(k.RateLimitConcurrency),
		QueueTimeoutMs:       deref(k.QueueTimeoutMs),
		TokenQuota:           deref(k.TokenQuota), ContextLimit: deref(k.ContextLimit),
		LimitMicros: k.LimitMicros, LimitTokens: k.LimitTokens,
		BudgetPeriod: k.BudgetPeriod, AlertPct: k.AlertPct, HardCutoff: k.HardCutoff,
	}
	if pol.RateLimitRPM == 0 && pol.RateLimitTPM == 0 && pol.RateLimitRPH == 0 &&
		pol.RateLimitRPD == 0 && pol.RateLimitConcurrency == 0 && pol.QueueTimeoutMs == 0 &&
		pol.TokenQuota == 0 && pol.ContextLimit == 0 && pol.LimitMicros == 0 &&
		pol.LimitTokens == 0 && pol.AlertPct == 0 && !pol.HardCutoff {
		return k
	}
	id := "test-policy-" + k.ID
	pol.ID = id
	testPoliciesMu.Lock()
	testPolicies[id] = pol
	testPoliciesMu.Unlock()
	k.PolicyID = &id
	return k
}
