package db

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

// TestFindApiKeyByProDigest pins the 9Router Pro compatibility path: a row
// whose `key` column holds Pro's "sha256:<prefix>:<last4>:<digest>" format
// is found by the SHA-256 digest of the presented plaintext, for both the
// standard shape (prefix present) and the legacy shape (empty prefix).
func TestFindApiKeyByProDigest(t *testing.T) {
	repo, cleanup := setupDashboardTestDB(t)
	defer cleanup()

	digestOf := func(plaintext string) string {
		sum := sha256.Sum256([]byte(plaintext))
		return hex.EncodeToString(sum[:])
	}

	standard := "sk-test-pro-key-1234567890wxyz"
	if err := repo.CreateApiKey("pro1", "sha256:sk:wxyz:"+digestOf(standard), "pro key", "m1"); err != nil {
		t.Fatalf("CreateApiKey standard: %v", err)
	}
	legacy := "legacy-hermes-key-abcdef588d"
	if err := repo.CreateApiKey("pro2", "sha256::588d:"+digestOf(legacy), "legacy pro key", "m1"); err != nil {
		t.Fatalf("CreateApiKey legacy: %v", err)
	}
	// A plaintext row must never match through the Pro path.
	if err := repo.CreateApiKey("plain1", "a-plaintext-key-value-0000", "plain key", "m1"); err != nil {
		t.Fatalf("CreateApiKey plain: %v", err)
	}

	tests := []struct {
		name    string
		digest  string
		wantID  string
		wantNil bool
	}{
		{name: "standard prefix shape", digest: digestOf(standard), wantID: "pro1"},
		{name: "legacy empty prefix shape", digest: digestOf(legacy), wantID: "pro2"},
		{name: "unknown digest", digest: digestOf("not-a-stored-key-1111"), wantNil: true},
		{name: "plaintext row is not a pro row", digest: digestOf("a-plaintext-key-value-0000"), wantNil: true},
		{name: "empty digest", digest: "", wantNil: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.FindApiKeyByProDigest(tt.digest)
			if err != nil {
				t.Fatalf("FindApiKeyByProDigest: %v", err)
			}
			if tt.wantNil {
				if got != nil {
					t.Fatalf("FindApiKeyByProDigest returned %+v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatalf("FindApiKeyByProDigest returned nil, want row %q", tt.wantID)
			}
			if got.ID != tt.wantID {
				t.Fatalf("FindApiKeyByProDigest returned row %q, want %q", got.ID, tt.wantID)
			}
		})
	}
}
