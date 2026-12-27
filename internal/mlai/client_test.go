package mlai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClientExchange(t *testing.T) {
	expiresMs := time.Now().Add(365 * 24 * time.Hour).UnixMilli()
	var gotPath, gotMethod string
	var gotHeaders http.Header
	var gotBody map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		gotHeaders = r.Header.Clone()
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token":"mlaid_test","deviceId":"dev-1","expires":` + jsonInt(expiresMs) + `}`))
	}))
	defer ts.Close()

	client := NewClient(ts.URL, ts.Client())
	auth, err := client.Exchange(context.Background(), "auth-code", "pkce-verifier")
	if err != nil {
		t.Fatalf("Exchange: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/clients" {
		t.Errorf("request = %s %s, want POST /api/clients", gotMethod, gotPath)
	}
	for k, want := range map[string]string{
		"Content-Type":    "application/json",
		"X-MLAI-Client":   ClientName,
		"X-MLAI-Version":  ClientVersion,
		"X-MLAI-Protocol": Protocol,
	} {
		if got := gotHeaders.Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if gotHeaders.Get("Authorization") != "" {
		t.Errorf("exchange must not send Authorization, got %q", gotHeaders.Get("Authorization"))
	}
	if gotBody["action"] != "exchange" || gotBody["code"] != "auth-code" || gotBody["verifier"] != "pkce-verifier" {
		t.Errorf("body = %v, want exchange/code/verifier", gotBody)
	}
	if auth.Token != "mlaid_test" || auth.DeviceID != "dev-1" {
		t.Errorf("auth = %+v", auth)
	}
	if auth.Expires.UnixMilli() != expiresMs {
		t.Errorf("Expires = %v, want epoch ms %d", auth.Expires, expiresMs)
	}
}

func TestClientMintRun(t *testing.T) {
	expiresMs := time.Now().Add(12 * time.Hour).UnixMilli()
	var gotAuth, gotClient, gotVersion, gotProtocol string
	var gotBody map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/laptop" {
			t.Errorf("path = %q, want /api/laptop", r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		gotClient = r.Header.Get("X-MLAI-Client")
		gotVersion = r.Header.Get("X-MLAI-Version")
		gotProtocol = r.Header.Get("X-MLAI-Protocol")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token":"mlrun_test","runId":"run-1","expires":` + jsonInt(expiresMs) + `}`))
	}))
	defer ts.Close()

	client := NewClient(ts.URL, ts.Client())
	run, err := client.MintRun(context.Background(), "mlaid_device")
	if err != nil {
		t.Fatalf("MintRun: %v", err)
	}
	if gotAuth != "Bearer mlaid_device" {
		t.Errorf("Authorization = %q, want Bearer device token", gotAuth)
	}
	if gotClient != ClientName || gotVersion != ClientVersion || gotProtocol != Protocol {
		t.Errorf("X-MLAI headers = %q/%q/%q", gotClient, gotVersion, gotProtocol)
	}
	if gotBody["action"] != "start" || gotBody["title"] != DefaultRunTitle {
		t.Errorf("body action/title = %v/%v", gotBody["action"], gotBody["title"])
	}
	if gotBody["names"] != float64(2) {
		t.Errorf("names = %v, want 2", gotBody["names"])
	}
	project, _ := gotBody["project"].(string)
	if len(project) != 36 || strings.Count(project, "-") != 4 {
		t.Errorf("project = %q, want UUID", project)
	}
	if gotBody["folderProject"] != project {
		t.Errorf("folderProject = %v, want same UUID as project %q", gotBody["folderProject"], project)
	}
	if gotBody["folder"] == "" {
		t.Errorf("folder is empty")
	}
	if run.Token != "mlrun_test" || run.RunID != "run-1" {
		t.Errorf("run = %+v", run)
	}
	if run.Expires.UnixMilli() != expiresMs {
		t.Errorf("Expires = %v, want epoch ms %d", run.Expires, expiresMs)
	}
}

func TestClientMintRunDefaultsExpiryWhenMissing(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"token":"mlrun_no_expiry","runId":"r"}`))
	}))
	defer ts.Close()

	before := time.Now().Add(RunTokenLifetime - time.Minute)
	run, err := NewClient(ts.URL, ts.Client()).MintRun(context.Background(), "mlaid")
	if err != nil {
		t.Fatalf("MintRun: %v", err)
	}
	if run.Expires.Before(before) {
		t.Errorf("fallback expiry %v is earlier than %v", run.Expires, before)
	}
}

func TestClientAPIError(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		body       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "nested error message",
			status:     http.StatusUnauthorized,
			body:       `{"error":{"message":"Invalid laptop project"}}`,
			wantStatus: http.StatusUnauthorized,
			wantBody:   `{"error":{"message":"Invalid laptop project"}}`,
		},
		{
			name:       "string error",
			status:     http.StatusUnauthorized,
			body:       `{"error":"bad code"}`,
			wantStatus: http.StatusUnauthorized,
			wantBody:   "bad code",
		},
		{
			name:       "plain body is capped",
			status:     http.StatusBadGateway,
			body:       strings.Repeat("x", 500),
			wantStatus: http.StatusBadGateway,
			wantBody:   strings.Repeat("x", 200),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer ts.Close()
			_, err := NewClient(ts.URL, ts.Client()).Exchange(context.Background(), "c", "v")
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("err = %v, want *APIError", err)
			}
			if apiErr.Status != tt.wantStatus {
				t.Errorf("Status = %d, want %d", apiErr.Status, tt.wantStatus)
			}
			if apiErr.Body != tt.wantBody {
				t.Errorf("Body = %q, want %q", apiErr.Body, tt.wantBody)
			}
		})
	}
}

func TestClientRequiredInputs(t *testing.T) {
	c := NewClient("", nil)
	if _, err := c.Exchange(context.Background(), "", "v"); err == nil {
		t.Error("Exchange accepted empty code")
	}
	if _, err := c.Exchange(context.Background(), "c", ""); err == nil {
		t.Error("Exchange accepted empty verifier")
	}
	if _, err := c.MintRun(context.Background(), "  "); err == nil {
		t.Error("MintRun accepted empty device token")
	}
}

func TestParseExpiry(t *testing.T) {
	tsMs := int64(1_797_915_926_354)
	tsSec := int64(1_797_915_926)
	tests := []struct {
		name string
		raw  string
		want time.Time
		ok   bool
	}{
		{"epoch millis", jsonInt(tsMs), time.UnixMilli(tsMs).UTC(), true},
		{"epoch seconds", jsonInt(tsSec), time.Unix(tsSec, 0).UTC(), true},
		{"rfc3339", `"2026-12-22T05:00:00Z"`, time.Date(2026, 12, 22, 5, 0, 0, 0, time.UTC), true},
		{"missing", `null`, time.Time{}, false},
		{"garbage", `"soon"`, time.Time{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseExpiry(json.RawMessage(tt.raw))
			if ok != tt.ok {
				t.Fatalf("ok = %v, want %v", ok, tt.ok)
			}
			if ok && !got.Equal(tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func jsonInt(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
