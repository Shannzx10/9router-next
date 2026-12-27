package oauth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"9router/proxy/internal/db"
)

func TestHandleMlaiAuthorize(t *testing.T) {
	handler := NewOAuthHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/api/oauth/mlai/authorize?port=41234", nil)
	rec := httptest.NewRecorder()
	handler.HandleMlaiAuthorize(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var body struct {
		URL           string `json:"url"`
		AuthURL       string `json:"authUrl"`
		State         string `json:"state"`
		CodeVerifier  string `json:"codeVerifier"`
		CodeChallenge string `json:"codeChallenge"`
		RedirectURI   string `json:"redirectUri"`
		Provider      string `json:"provider"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Provider != "mlai" || body.State == "" || body.CodeVerifier == "" {
		t.Errorf("unexpected authorize payload: %+v", body)
	}
	if body.RedirectURI != "http://127.0.0.1:41234/" {
		t.Errorf("redirectUri = %q, want loopback port 41234", body.RedirectURI)
	}
	if body.CodeChallenge != mlaiChallenge(body.CodeVerifier) {
		t.Errorf("challenge %q does not match verifier %q", body.CodeChallenge, body.CodeVerifier)
	}
	u, err := url.Parse(body.URL)
	if err != nil {
		t.Fatalf("parse auth url: %v", err)
	}
	if u.Scheme != "https" || u.Host != "code.ml.ai" || u.Path != "/clients/auth" {
		t.Errorf("auth url = %s, want code.ml.ai/clients/auth", body.URL)
	}
	q := u.Query()
	for k, want := range map[string]string{
		"port":      "41234",
		"state":     body.State,
		"challenge": body.CodeChallenge,
		"surface":   "laptop",
		"label":     "9router-next",
	} {
		if got := q.Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
}

func TestHandleMlaiExchange(t *testing.T) {
	expiresMs := time.Now().Add(12 * time.Hour).UnixMilli()
	var exchangeBody, mintBody map[string]any
	var mintAuth string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/clients":
			_ = json.NewDecoder(r.Body).Decode(&exchangeBody)
			_, _ = w.Write([]byte(`{"token":"mlaid_device","deviceId":"dev-42","expires":1893456000000}`))
		case "/api/laptop":
			mintAuth = r.Header.Get("Authorization")
			_ = json.NewDecoder(r.Body).Decode(&mintBody)
			_, _ = w.Write([]byte(`{"token":"mlrun_first","runId":"run-42","expires":` + jsonInt64(expiresMs) + `}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()
	origBase, origClient := mlaiLoginBaseURL, mlaiLoginHTTPClient
	mlaiLoginBaseURL = ts.URL
	mlaiLoginHTTPClient = ts.Client()
	t.Cleanup(func() {
		mlaiLoginBaseURL = origBase
		mlaiLoginHTTPClient = origClient
	})

	database, cleanup := setupTestDB(t)
	defer cleanup()
	handler := NewOAuthHandler(db.NewRepo(database))

	// Paste the full failed-loopback callback URL, as the guide instructs.
	callback := "http://127.0.0.1:38441/?code=auth-code-123&state=abc"
	payload, _ := json.Marshal(map[string]any{
		"code":         callback,
		"codeVerifier": "pkce-verifier-xyz",
		"name":         "My ML AI",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/oauth/mlai/exchange", strings.NewReader(string(payload)))
	rec := httptest.NewRecorder()
	handler.HandleMlaiExchange(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if exchangeBody["action"] != "exchange" || exchangeBody["code"] != "auth-code-123" || exchangeBody["verifier"] != "pkce-verifier-xyz" {
		t.Errorf("exchange body = %v", exchangeBody)
	}
	if mintAuth != "Bearer mlaid_device" {
		t.Errorf("mint Authorization = %q, want Bearer device token", mintAuth)
	}
	if mintBody["action"] != "start" || mintBody["project"] != mintBody["folderProject"] || mintBody["folderProject"] == "" {
		t.Errorf("mint body = %v", mintBody)
	}

	var resp struct {
		Status       string `json:"status"`
		ConnectionID string `json:"connectionId"`
		Provider     string `json:"provider"`
		Name         string `json:"name"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Status != "authorized" || resp.Provider != "mlai" || resp.Name != "My ML AI" || resp.ConnectionID == "" {
		t.Errorf("response = %+v", resp)
	}
	conn, err := handler.Repo.GetProviderConnectionByID(resp.ConnectionID)
	if err != nil || conn == nil {
		t.Fatalf("stored connection: conn=%v err=%v", conn, err)
	}
	if conn.Provider != "mlai" || conn.AuthType != "oauth" || conn.Name == nil || *conn.Name != "My ML AI" {
		name := "<nil>"
		if conn.Name != nil {
			name = *conn.Name
		}
		t.Errorf("connection = provider %q authType %q name %q", conn.Provider, conn.AuthType, name)
	}
	var data map[string]any
	if err := json.Unmarshal([]byte(conn.Data), &data); err != nil {
		t.Fatalf("decode connection data: %v", err)
	}
	if data["apiKey"] != "mlrun_first" || data["accessToken"] != "mlrun_first" {
		t.Errorf("stored tokens = apiKey %v accessToken %v, want run token", data["apiKey"], data["accessToken"])
	}
	if data["refreshToken"] != "mlaid_device" {
		t.Errorf("refreshToken = %v, want device token", data["refreshToken"])
	}
	wantExpires := time.UnixMilli(expiresMs).UTC().Format(time.RFC3339)
	if data["expiresAt"] != wantExpires {
		t.Errorf("expiresAt = %v, want %s", data["expiresAt"], wantExpires)
	}
	psd, _ := data["providerSpecificData"].(map[string]any)
	if psd["deviceId"] != "dev-42" || psd["runId"] != "run-42" {
		t.Errorf("providerSpecificData = %v", psd)
	}
}

func TestHandleMlaiExchangeValidation(t *testing.T) {
	handler := NewOAuthHandler(nil)
	for _, tc := range []struct {
		name string
		body string
	}{
		{"missing code", `{"codeVerifier":"v"}`},
		{"missing verifier", `{"code":"c"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/oauth/mlai/exchange", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			handler.HandleMlaiExchange(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", rec.Code)
			}
		})
	}
}

func TestExtractMlaiCode(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{"bare code", "abc123", "abc123"},
		{"full callback url", "http://127.0.0.1:38441/?code=abc%2B123&state=s", "abc+123"},
		{"query only", "?state=s&code=xyz", "xyz"},
		{"url encoded code", "abc%2D123", "abc-123"},
		{"empty", "   ", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractMlaiCode(tt.raw); got != tt.want {
				t.Errorf("extractMlaiCode(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func jsonInt64(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
