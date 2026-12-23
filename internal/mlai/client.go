// Package mlai speaks ML AI Code's (code.ml.ai) device-login and run-token
// minting protocol.
//
// ML AI has two distinct credentials (see the operator's installation guide):
//
//   - a device token (mlaid_…) that lasts about a year and is only good for
//     minting run tokens, and
//   - a run token (mlrun_…) that is the actual model API bearer, lives exactly
//     12 hours, and carries a 40M-token budget per run.
//
// This package owns both HTTP calls so the dashboard login handler and the
// background/chat token refresher share one implementation of the headers,
// UUID project field, and expiry parsing.
package mlai

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the ML AI Code site that serves both the login exchange
	// and the laptop run-token mint endpoints.
	DefaultBaseURL = "https://code.ml.ai"

	// ClientName, ClientVersion and Protocol are the X-MLAI-* identity headers
	// the mint endpoints require; without them the server refuses the call.
	ClientName    = "laptop"
	ClientVersion = "0.3.48"
	Protocol      = "1"

	// DefaultCallbackPort is the loopback port put in the authorization URL.
	// The dashboard does not listen on it: the browser's redirect to loopback
	// fails to load, and the operator pastes that URL back into the modal, the
	// same manual relay the installation guide documents for a headless host.
	DefaultCallbackPort = 38441

	// RunTokenLifetime is the fixed lifetime of a run token when the server
	// response omits the expires field.
	RunTokenLifetime = 12 * time.Hour

	// RunTokenBudget is the token allowance each run token carries (40M per
	// run, per the ML AI installation guide).
	RunTokenBudget int64 = 40_000_000

	// DefaultRunTitle labels the run created for a gateway connection.
	DefaultRunTitle = "9router-next"

	defaultTimeout  = 15 * time.Second
	maxResponseBody = 1 << 20
)

// APIError is a non-2xx answer from a code.ml.ai endpoint. Status is kept so
// callers can tell a dead device token (401) from a transient upstream error.
type APIError struct {
	Status int
	Body   string
}

func (e *APIError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("mlai: upstream returned HTTP %d", e.Status)
	}
	return fmt.Sprintf("mlai: upstream returned HTTP %d: %s", e.Status, e.Body)
}

// DeviceAuth is the device credential returned by the exchange action.
type DeviceAuth struct {
	Token    string
	DeviceID string
	Expires  time.Time
}

// RunToken is the short-lived model credential returned by the laptop start
// action.
type RunToken struct {
	Token   string
	RunID   string
	Expires time.Time
}

// Client calls one ML AI Code base URL. BaseURL and HTTPClient are exported so
// tests (and, if ever needed, a self-hosted deployment) can point it elsewhere.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewClient builds a client bound to baseURL. An empty baseURL selects
// DefaultBaseURL; a nil httpClient gets the package's pooled timeout client.
func NewClient(baseURL string, httpClient *http.Client) *Client {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = DefaultBaseURL
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultTimeout}
	}
	return &Client{BaseURL: strings.TrimRight(baseURL, "/"), HTTPClient: httpClient}
}

var defaultHTTPClient = &http.Client{Timeout: defaultTimeout}

func (c *Client) base() string {
	if c != nil && c.BaseURL != "" {
		return strings.TrimRight(c.BaseURL, "/")
	}
	return DefaultBaseURL
}

func (c *Client) http() *http.Client {
	if c != nil && c.HTTPClient != nil {
		return c.HTTPClient
	}
	return defaultHTTPClient
}

// Exchange swaps a login authorization code and its PKCE verifier for a device
// token: POST /api/clients {"action":"exchange", ...}.
func (c *Client) Exchange(ctx context.Context, code, verifier string) (*DeviceAuth, error) {
	code = strings.TrimSpace(code)
	verifier = strings.TrimSpace(verifier)
	if code == "" {
		return nil, fmt.Errorf("mlai: login code is required")
	}
	if verifier == "" {
		return nil, fmt.Errorf("mlai: PKCE verifier is required")
	}
	payload := map[string]any{
		"action":   "exchange",
		"code":     code,
		"verifier": verifier,
	}
	body, err := c.post(ctx, "/api/clients", "", payload)
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Token    string          `json:"token"`
		DeviceID string          `json:"deviceId"`
		Expires  json.RawMessage `json:"expires"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("mlai: decode exchange response: %w", err)
	}
	if strings.TrimSpace(parsed.Token) == "" {
		return nil, fmt.Errorf("mlai: exchange response carried no device token")
	}
	expires, _ := parseExpiry(parsed.Expires)
	return &DeviceAuth{
		Token:    strings.TrimSpace(parsed.Token),
		DeviceID: strings.TrimSpace(parsed.DeviceID),
		Expires:  expires,
	}, nil
}

// MintRun creates a fresh 12-hour run token from a device token:
// POST /api/laptop {"action":"start", ...}.
func (c *Client) MintRun(ctx context.Context, deviceToken string) (*RunToken, error) {
	deviceToken = strings.TrimSpace(deviceToken)
	if deviceToken == "" {
		return nil, fmt.Errorf("mlai: device token is required")
	}
	project := newUUID()
	payload := map[string]any{
		"action":        "start",
		"names":         2,
		"project":       project,
		"folder":        homeFolder(),
		"folderProject": project,
		"title":         DefaultRunTitle,
	}
	body, err := c.post(ctx, "/api/laptop", deviceToken, payload)
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Token   string          `json:"token"`
		RunID   string          `json:"runId"`
		Expires json.RawMessage `json:"expires"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("mlai: decode mint response: %w", err)
	}
	if strings.TrimSpace(parsed.Token) == "" {
		return nil, fmt.Errorf("mlai: mint response carried no run token")
	}
	expires, ok := parseExpiry(parsed.Expires)
	if !ok || expires.IsZero() {
		expires = time.Now().UTC().Add(RunTokenLifetime)
	}
	return &RunToken{
		Token:   strings.TrimSpace(parsed.Token),
		RunID:   strings.TrimSpace(parsed.RunID),
		Expires: expires.UTC(),
	}, nil
}

func (c *Client) post(ctx context.Context, path, bearer string, payload any) ([]byte, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("mlai: encode request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base()+path, bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("mlai: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-MLAI-Client", ClientName)
	req.Header.Set("X-MLAI-Version", ClientVersion)
	req.Header.Set("X-MLAI-Protocol", Protocol)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, fmt.Errorf("mlai: request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody))
	if err != nil {
		return nil, fmt.Errorf("mlai: read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{Status: resp.StatusCode, Body: upstreamMessage(body)}
	}
	return body, nil
}

// upstreamMessage extracts the human message from a JSON error body and falls
// back to a capped raw snippet. Raw bodies are never returned whole because a
// token endpoint can echo request material back.
func upstreamMessage(body []byte) string {
	var parsed struct {
		Error   any    `json:"error"`
		Message string `json:"message"`
		Code    string `json:"code"`
	}
	if json.Unmarshal(body, &parsed) == nil {
		msg := strings.TrimSpace(parsed.Message)
		if msg == "" {
			if e, ok := parsed.Error.(string); ok {
				msg = strings.TrimSpace(e)
			}
		}
		if msg == "" {
			msg = strings.TrimSpace(parsed.Code)
		}
		if msg != "" {
			return truncate(msg, 200)
		}
	}
	return truncate(strings.TrimSpace(string(body)), 200)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

func homeFolder() string {
	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" {
		return home
	}
	return "~"
}

// parseExpiry accepts the shapes ML AI has used for expires: epoch
// milliseconds (the run-token contract), epoch seconds, or an RFC3339 string.
func parseExpiry(raw json.RawMessage) (time.Time, bool) {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return time.Time{}, false
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		var str string
		if err := json.Unmarshal(raw, &str); err == nil {
			s = strings.TrimSpace(str)
		}
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return epochTime(n), true
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return epochTime(int64(f)), true
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

func epochTime(n int64) time.Time {
	// Epoch milliseconds are the documented shape (> 1e12 for dates after
	// 2001); epoch seconds (~1e9) are accepted for forward compatibility.
	if n > 1_000_000_000_000 {
		return time.UnixMilli(n).UTC()
	}
	if n > 1_000_000_000 {
		return time.Unix(n, 0).UTC()
	}
	return time.UnixMilli(n).UTC()
}

// newUUID returns a random RFC 4122 version 4 UUID for the required project
// field. The server accepts any random UUID; folderProject must repeat it.
func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// Extremely unlikely; fall back to a time-derived value rather than
		// panicking on the login path.
		now := time.Now().UnixNano()
		for i := range b {
			b[i] = byte(now >> (i % 8 * 8))
		}
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	var buf [36]byte
	hex.Encode(buf[0:8], b[0:4])
	buf[8] = '-'
	hex.Encode(buf[9:13], b[4:6])
	buf[13] = '-'
	hex.Encode(buf[14:18], b[6:8])
	buf[18] = '-'
	hex.Encode(buf[19:23], b[8:10])
	buf[23] = '-'
	hex.Encode(buf[24:36], b[10:16])
	return string(buf[:])
}
