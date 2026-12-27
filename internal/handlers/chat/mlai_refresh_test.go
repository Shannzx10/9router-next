package chat

import (
	"net/http"
	"testing"
)

func TestMlaiBillingLimitRenewsRunToken(t *testing.T) {
	const billingLimit = `{"error":{"message":"Your plan allowance for this run is used up. Upgrade or wait for the allowance to reset.","code":"billing_limit"}}`
	cases := []struct {
		name     string
		provider string
		status   int
		body     string
		want     bool
	}{
		{"mlai 402 billing_limit renews", "mlai", http.StatusPaymentRequired, billingLimit, true},
		{"mlai 402 top-level billing_limit renews", "mlai", http.StatusPaymentRequired, `{"code":"billing_limit","message":"used up"}`, true},
		{"mlai 402 exact message renews", "mlai", http.StatusPaymentRequired, `{"message":"Your plan allowance for this run is used up. Upgrade or wait for the allowance to reset."}`, true},
		{"mlai 402 other code does not renew", "mlai", http.StatusPaymentRequired, `{"error":{"message":"Payment method required","code":"card_required"}}`, false},
		{"other provider 402 billing_limit does not renew", "openai", http.StatusPaymentRequired, billingLimit, false},
		{"mlai 429 is not the exhaustion signal", "mlai", http.StatusTooManyRequests, billingLimit, false},
		{"mlai 401 still renews via credential rejection", "mlai", http.StatusUnauthorized, `{"error":"run_token_invalid"}`, true},
		{"mlai 409 run ended renews", "mlai", http.StatusConflict, `{"error":{"message":"This run has ended. Start a new task."}}`, true},
		{"mlai 409 other conflict does not renew", "mlai", http.StatusConflict, `{"error":{"message":"concurrent session"}}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ue := &upstreamError{StatusCode: tc.status, Body: []byte(tc.body)}
			if got := refreshableCredentialFailure(tc.provider, ue); got != tc.want {
				t.Errorf("refreshableCredentialFailure(%s, %d, %q) = %v, want %v",
					tc.provider, tc.status, tc.body, got, tc.want)
			}
		})
	}
}
