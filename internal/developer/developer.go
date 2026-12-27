// Package developer holds the credential format and scope catalog for the
// dashboard's Developer API.
//
// A developer token is a management credential separate from an inference API
// key: it authenticates calls that create API keys, policies and combos from
// another project, and carries explicit scopes so an integration only holds the
// permissions it needs. A client API key must never be usable as one of these.
package developer

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

const (
	// TokenPrefix identifies a developer token at a glance and lets the auth
	// layer skip an impossible lookup. The rest of the secret is 256 bits.
	TokenPrefix = "9rd_"
	// prefixDisplayLen is how many leading characters the list shows.
	prefixDisplayLen = 12
)

// Scope describes one permission a developer token may hold.
type Scope struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

const (
	ScopeKeysRead      = "keys:read"
	ScopeKeysWrite     = "keys:write"
	ScopePoliciesRead  = "policies:read"
	ScopePoliciesWrite = "policies:write"
	ScopeCombosRead    = "combos:read"
	ScopeCombosWrite   = "combos:write"
)

// scopeCatalog is the canonical set and its display order. The API documents
// and the dashboard form both read it from here.
var scopeCatalog = []Scope{
	{ScopeKeysRead, "Read API keys", "List API keys and inspect their policy, status, expiry and usage metadata."},
	{ScopeKeysWrite, "Manage API keys", "Create, update, rotate, toggle and delete client API keys, and change their policy or model access."},
	{ScopePoliciesRead, "Read policies", "List policies and inspect their limits, budgets and model access rules."},
	{ScopePoliciesWrite, "Manage policies", "Create, update, duplicate and delete key policies."},
	{ScopeCombosRead, "Read combos", "List model combos and their routing strategies."},
	{ScopeCombosWrite, "Manage combos", "Create, update and delete model combos."},
}

// Scopes returns a copy of the canonical scope catalog.
func Scopes() []Scope {
	out := make([]Scope, len(scopeCatalog))
	copy(out, scopeCatalog)
	return out
}

// ValidScope reports whether id is a known developer scope.
func ValidScope(id string) bool {
	for _, s := range scopeCatalog {
		if s.ID == id {
			return true
		}
	}
	return false
}

// NormalizeScopes trims, validates and dedupes a requested scope list, returning
// the scopes in canonical catalog order. At least one scope is required: a
// token with no permissions could never do anything and is almost certainly a
// form mistake.
func NormalizeScopes(in []string) ([]string, error) {
	seen := make(map[string]bool, len(in))
	for _, raw := range in {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		if !ValidScope(s) {
			return nil, fmt.Errorf("unknown scope %q", s)
		}
		seen[s] = true
	}
	if len(seen) == 0 {
		return nil, fmt.Errorf("at least one scope is required")
	}
	out := make([]string, 0, len(seen))
	for _, def := range scopeCatalog {
		if seen[def.ID] {
			out = append(out, def.ID)
		}
	}
	return out, nil
}

// GenerateToken mints a new developer token. It returns the plaintext secret
// (shown to the operator once), the SHA-256 lookup hash stored in the database,
// and the short prefix stored for display in the token list.
func GenerateToken() (secret, hash, prefix string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", "", fmt.Errorf("developer: generate token: %w", err)
	}
	secret = TokenPrefix + base64.RawURLEncoding.EncodeToString(buf)
	return secret, HashToken(secret), displayPrefix(secret), nil
}

// HashToken returns the hex SHA-256 of a developer token. Random 256-bit
// secrets need only a fast one-way lookup hash — there is no low-entropy
// password to slow down.
func HashToken(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func displayPrefix(secret string) string {
	if len(secret) > prefixDisplayLen {
		return secret[:prefixDisplayLen]
	}
	return secret
}

// IsExpired reports whether an RFC3339 expiry has passed. An empty expiry never
// expires; a malformed value fails closed.
func IsExpired(expiresAt string, now time.Time) bool {
	expiresAt = strings.TrimSpace(expiresAt)
	if expiresAt == "" {
		return false
	}
	t, err := time.Parse(time.RFC3339, expiresAt)
	if err != nil {
		return true
	}
	return !now.Before(t)
}
