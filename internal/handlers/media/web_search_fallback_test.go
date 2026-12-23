package media

import "testing"

// TestFallbackWebSearchModel: with no webSearch combo configured, the search
// lane must still find the keyless default provider instead of a model that
// does not exist (the old "gpt-4o" fallback answered 400 "could not resolve
// model: gpt-4o" and read like a bug in the request).
func TestFallbackWebSearchModel(t *testing.T) {
	if got := fallbackWebSearchModel(); got != "searxng/search" {
		t.Errorf("fallbackWebSearchModel() = %q, want \"searxng/search\"", got)
	}
}
