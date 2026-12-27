package developer

import (
	"strings"
	"testing"
	"time"
)

func TestGenerateToken(t *testing.T) {
	secret, hash, prefix, err := GenerateToken()
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	if !strings.HasPrefix(secret, TokenPrefix) {
		t.Fatalf("secret %q missing prefix %q", secret, TokenPrefix)
	}
	if len(secret) < 40 {
		t.Fatalf("secret %q is too short", secret)
	}
	if hash != HashToken(secret) {
		t.Fatalf("hash does not match HashToken(secret)")
	}
	if len(hash) != 64 {
		t.Fatalf("hash length = %d, want 64", len(hash))
	}
	if !strings.HasPrefix(secret, prefix) || len(prefix) != prefixDisplayLen {
		t.Fatalf("prefix %q does not match secret %q", prefix, secret)
	}
	if strings.Contains(hash, secret) {
		t.Fatal("hash leaks the plaintext")
	}
	other, otherHash, _, err := GenerateToken()
	if err != nil {
		t.Fatalf("GenerateToken second: %v", err)
	}
	if other == secret || otherHash == hash {
		t.Fatal("two generated tokens are identical")
	}
}

func TestNormalizeScopes(t *testing.T) {
	tests := []struct {
		name    string
		in      []string
		want    []string
		wantErr bool
	}{
		{name: "canonical order and dedupe", in: []string{"policies:write", "keys:read", "keys:read"}, want: []string{ScopeKeysRead, ScopePoliciesWrite}},
		{name: "all scopes", in: []string{ScopeCombosWrite, ScopePoliciesRead, ScopeKeysWrite}, want: []string{ScopeKeysWrite, ScopePoliciesRead, ScopeCombosWrite}},
		{name: "empty refused", in: nil, wantErr: true},
		{name: "blank refused", in: []string{"", "  "}, wantErr: true},
		{name: "unknown refused", in: []string{"keys:admin"}, wantErr: true},
		{name: "injection refused", in: []string{"keys:read", "keys:*"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeScopes(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NormalizeScopes(%v) error = %v, wantErr %v", tt.in, err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if len(got) != len(tt.want) {
				t.Fatalf("NormalizeScopes = %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("NormalizeScopes = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestIsExpiredCases(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	if IsExpired("", now) {
		t.Error("empty expiry must never expire")
	}
	if IsExpired("2026-12-24T00:00:00Z", now) {
		t.Error("future expiry reported expired")
	}
	if !IsExpired("2026-12-22T00:00:00Z", now) {
		t.Error("past expiry not reported expired")
	}
	if !IsExpired("not-a-date", now) {
		t.Error("malformed expiry must fail closed")
	}
}
