package chat

import (
	"context"
	"fmt"

	"9router/proxy/internal/providers"
)

// disabledNoAuthProviders is the set of no-auth registry providers that are
// OFF: every disableable noAuth provider the operator has not explicitly
// enabled via settings.enabledNoAuthProviders. No-auth providers are off by
// default (operator decision) — they own no connection row, so without an
// opt-in they would publish their catalog in /v1/models and route forever,
// dead models included. While off, a provider's catalog stays out of
// /v1/models and routing refuses it.
func (h *ChatHandler) disabledNoAuthProviders(ctx context.Context) map[string]bool {
	enabled := map[string]bool{}
	if settings := h.settingsForRequest(ctx); settings != nil {
		for _, id := range settings.EnabledNoAuthProviders {
			canon := providers.ResolveAlias(id)
			if canon == "" {
				canon = id
			}
			enabled[canon] = true
		}
	}
	out := map[string]bool{}
	for _, id := range providers.DisableableNoAuthProviderIDs() {
		if !enabled[id] {
			out[id] = true
		}
	}
	return out
}

// isDisabledNoAuthProvider reports whether provider (alias or canonical) is
// a no-auth provider that is currently off.
func isDisabledNoAuthProvider(disabled map[string]bool, provider string) bool {
	if len(disabled) == 0 || provider == "" {
		return false
	}
	if disabled[provider] {
		return true
	}
	canon := providers.ResolveAlias(provider)
	return canon != "" && disabled[canon]
}

// errDisabledNoAuthProvider is the routing refusal for a switched-off
// noAuth provider. It is a plain error, so a combo containing the provider
// fails over to its next member instead of serving from it.
func errDisabledNoAuthProvider(provider string) error {
	return fmt.Errorf("provider %s is disabled (no-auth providers are off unless enabled in the dashboard)", provider)
}
