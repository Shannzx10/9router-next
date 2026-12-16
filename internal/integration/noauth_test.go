//go:build integration

package integration

import (
	"testing"
)

// enableNoAuth opts the named no-auth providers in for this gateway. Since
// noauth-providers-off-by-default, a fresh deployment refuses to route them
// until the operator opts in — the enabledNoAuthProviders settings list —
// and a suite env is exactly such a fresh deployment. A test that exercises
// a no-auth provider's execution path does here what the operator does on
// the provider page.
func enableNoAuth(t *testing.T, env *Env, providers ...string) {
	t.Helper()
	if err := env.Repo.UpdateSettingsRaw(map[string]any{"enabledNoAuthProviders": providers}); err != nil {
		t.Fatalf("enable no-auth providers %v: %v", providers, err)
	}
}
