package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"9router/proxy/internal/mlai"
	"9router/proxy/internal/models"
	"9router/proxy/internal/providers"
)

func TestRefreshMlaiMintsNewRunToken(t *testing.T) {
	ResetRefreshCache()
	ResetRefreshSlots()
	expires := time.Now().Add(12 * time.Hour).UnixMilli()
	var gotAuth string
	var calls atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		gotAuth = r.Header.Get("Authorization")
		if r.Header.Get("X-MLAI-Protocol") != mlai.Protocol {
			t.Errorf("missing X-MLAI-Protocol header: %v", r.Header)
		}
		_, _ = w.Write([]byte(`{"token":"mlrun_new","runId":"run-2","expires":` + itoa(expires) + `}`))
	}))
	defer ts.Close()
	origBase := mlaiBaseURL
	mlaiBaseURL = ts.URL
	t.Cleanup(func() { mlaiBaseURL = origBase })

	res, err := refreshMlAI(context.Background(), &Params{
		Provider:     "mlai",
		RefreshToken: "mlaid_device",
		Client:       ts.Client(),
	})
	if err != nil {
		t.Fatalf("refreshMlAI: %v", err)
	}
	if gotAuth != "Bearer mlaid_device" {
		t.Errorf("Authorization = %q, want device token", gotAuth)
	}
	if res.AccessToken != "mlrun_new" || res.APIKey != "mlrun_new" {
		t.Errorf("AccessToken/APIKey = %q/%q, want mlrun_new", res.AccessToken, res.APIKey)
	}
	if res.RefreshToken != "mlaid_device" {
		t.Errorf("RefreshToken = %q, want device token preserved", res.RefreshToken)
	}
	if res.ExpiresIn < int((11 * time.Hour).Seconds()) {
		t.Errorf("ExpiresIn = %d, want ~12h", res.ExpiresIn)
	}
	if calls.Load() != 1 {
		t.Errorf("calls = %d, want 1", calls.Load())
	}
	if Get("mlai") == nil {
		t.Error("mlai refresher is not registered")
	}
}

func TestRefreshMlaiDeadDeviceTokenIsOAuthRefreshError(t *testing.T) {
	ResetRefreshCache()
	ResetRefreshSlots()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
	}))
	defer ts.Close()
	origBase := mlaiBaseURL
	mlaiBaseURL = ts.URL
	t.Cleanup(func() { mlaiBaseURL = origBase })

	_, err := refreshMlAI(context.Background(), &Params{
		Provider:     "mlai",
		RefreshToken: "mlaid_revoked",
		Client:       ts.Client(),
	})
	if err == nil {
		t.Fatal("expected error for dead device token")
	}
	var refreshErr *providers.OAuthRefreshError
	if !errors.As(err, &refreshErr) {
		t.Fatalf("err = %v, want wrapped OAuthRefreshError", err)
	}
	if refreshErr.Status != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", refreshErr.Status)
	}
	if !providers.IsRefreshGrantDead(err) {
		t.Error("IsRefreshGrantDead = false, want true so the connection parks for re-login")
	}
}

func TestMlaiBackgroundRefreshUsesNinetyMinuteLead(t *testing.T) {
	now := time.Now()
	mk := func(expiresIn time.Duration) *models.ProviderConnection {
		raw, _ := json.Marshal(map[string]any{
			"accessToken":  "mlrun_old",
			"refreshToken": "mlaid_device",
			"expiresAt":    now.Add(expiresIn).UTC().Format(time.RFC3339),
		})
		return &models.ProviderConnection{ID: "mlai-1", Provider: "mlai", AuthType: "oauth", Data: string(raw)}
	}
	if got := SelectConnectionsNeedingRefresh([]*models.ProviderConnection{mk(80 * time.Minute)}, now); len(got) == 0 {
		t.Fatal("mlai connection with 80 minutes remaining is not selected; want 90-minute lead")
	}
	if got := SelectConnectionsNeedingRefresh([]*models.ProviderConnection{mk(100 * time.Minute)}, now); len(got) != 0 {
		t.Errorf("mlai connection with 100 minutes remaining selected %d, want none", len(got))
	}
}

func TestRefreshMlaiRejectsMissingToken(t *testing.T) {
	if _, err := refreshMlAI(context.Background(), &Params{Provider: "mlai"}); err == nil || !strings.Contains(err.Error(), "device token") {
		t.Errorf("err = %v, want missing device token", err)
	}
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
