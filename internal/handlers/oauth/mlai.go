package oauth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	json "encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"9router/proxy/internal/handlerutil"
	"9router/proxy/internal/log"
	"9router/proxy/internal/mlai"
)

// mlaiLoginBaseURL and mlaiLoginHTTPClient are variables so unit tests can
// point the login flow at an httptest server without touching code.ml.ai.
var (
	mlaiLoginBaseURL    = mlai.DefaultBaseURL
	mlaiLoginHTTPClient = deviceClient
)

// HandleMlaiAuthorize starts the ML AI Code browser login flow.
// GET /api/oauth/mlai/authorize
//
// The backend only mints the PKCE verifier/challenge and authorization URL;
// the browser redirect lands on loopback (where nothing listens, by design),
// so the operator pastes that failed URL back into the dashboard and the
// exchange endpoint extracts the code from it.
func (h *OAuthHandler) HandleMlaiAuthorize(w http.ResponseWriter, r *http.Request) {
	port := mlai.DefaultCallbackPort
	if raw := strings.TrimSpace(r.URL.Query().Get("port")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 65535 {
			port = n
		}
	}
	state := mlaiRandom(24)
	verifier := mlaiRandom(32)
	challenge := mlaiChallenge(verifier)
	params := url.Values{
		"port":      {strconv.Itoa(port)},
		"state":     {state},
		"challenge": {challenge},
		"surface":   {"laptop"},
		"label":     {"9router-next"},
	}
	authURL := strings.TrimRight(mlaiLoginBaseURL, "/") + "/clients/auth?" + params.Encode()
	redirectURI := fmt.Sprintf("http://127.0.0.1:%d/", port)

	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"url":           authURL,
		"authUrl":       authURL,
		"state":         state,
		"codeVerifier":  verifier,
		"codeChallenge": challenge,
		"redirectUri":   redirectURI,
		"flowType":      "mlai_device_auth",
		"provider":      "mlai",
	})
}

// HandleMlaiExchange completes the ML AI login: it exchanges the pasted
// authorization code + PKCE verifier for a device token, mints the first
// 12-hour run token, and stores the connection with the run token as apiKey /
// accessToken and the device token as refreshToken for automatic renewal.
// POST /api/oauth/mlai/exchange
func (h *OAuthHandler) HandleMlaiExchange(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code         string `json:"code"`
		CodeVerifier string `json:"codeVerifier"`
		Verifier     string `json:"verifier"`
		Name         string `json:"name"`
	}
	if raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20)); err == nil && len(raw) > 0 {
		_ = json.Unmarshal(raw, &body)
	}
	code := extractMlaiCode(body.Code)
	verifier := strings.TrimSpace(body.CodeVerifier)
	if verifier == "" {
		verifier = strings.TrimSpace(body.Verifier)
	}
	if code == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing code parameter")
		return
	}
	if verifier == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing codeVerifier parameter")
		return
	}

	client := mlai.NewClient(mlaiLoginBaseURL, mlaiLoginHTTPClient)
	device, err := client.Exchange(r.Context(), code, verifier)
	if err != nil {
		log.Warn("oauth", "mlai code exchange failed", "error", err)
		handlerutil.WriteJSONError(w, http.StatusBadGateway, fmt.Sprintf("ML AI login failed: %v", err))
		return
	}
	run, err := client.MintRun(r.Context(), device.Token)
	if err != nil {
		log.Warn("oauth", "mlai run token mint failed", "error", err)
		handlerutil.WriteJSONError(w, http.StatusBadGateway, fmt.Sprintf("ML AI run-token mint failed: %v", err))
		return
	}

	connName := connectionDisplayName("mlai", body.Name, "", "ML AI")
	identity := device.DeviceID
	if identity == "" {
		identity = device.Token
	}
	connID := "mlai-" + shortHash(identity)
	expiresAt := run.Expires.UTC().Format(time.RFC3339)
	psd := map[string]any{
		"authMethod": "mlai_login",
		"runId":      run.RunID,
		"runExpires": expiresAt,
	}
	if device.DeviceID != "" {
		psd["deviceId"] = device.DeviceID
	}
	if !device.Expires.IsZero() {
		psd["deviceTokenExpiresAt"] = device.Expires.UTC().Format(time.RFC3339)
	}
	dataMap := map[string]any{
		"apiKey":               run.Token,
		"accessToken":          run.Token,
		"refreshToken":         device.Token,
		"expiresAt":            expiresAt,
		"providerSpecificData": psd,
	}
	dataBytes, err := json.Marshal(dataMap)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "failed to marshal connection data")
		return
	}
	if err := h.upsertSealedConnection(r.Context(), connID, "mlai", "oauth", connName, dataBytes); err != nil {
		log.Error("oauth", "save mlai connection failed", "conn", connID, "error", err)
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, fmt.Sprintf("failed to save connection: %v", err))
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"success":      true,
		"status":       "authorized",
		"id":           connID,
		"connectionId": connID,
		"provider":     "mlai",
		"name":         connName,
		"expiresAt":    expiresAt,
	})
}

// extractMlaiCode accepts either the bare authorization code or the full
// loopback callback URL the browser failed to load.
func extractMlaiCode(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.Contains(raw, "code=") {
		if u, err := url.Parse(raw); err == nil {
			if code := strings.TrimSpace(u.Query().Get("code")); code != "" {
				return code
			}
		}
		idx := strings.Index(raw, "code=")
		sub := raw[idx+len("code="):]
		if end := strings.IndexAny(sub, "&# \t\r\n"); end >= 0 {
			sub = sub[:end]
		}
		if dec, err := url.QueryUnescape(sub); err == nil {
			return strings.TrimSpace(dec)
		}
		return strings.TrimSpace(sub)
	}
	// A pasted value may itself be URL-encoded; decode at most a few layers.
	for i := 0; i < 3 && strings.Contains(raw, "%"); i++ {
		dec, err := url.QueryUnescape(raw)
		if err != nil || dec == raw {
			break
		}
		raw = dec
	}
	return strings.TrimSpace(raw)
}

func mlaiRandom(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return randomString(n * 2)[:n]
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func mlaiChallenge(verifier string) string {
	h := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(h[:])
}
