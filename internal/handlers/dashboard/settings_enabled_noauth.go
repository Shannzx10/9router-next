package dashboard

import (
	"fmt"
	"slices"
	"strings"

	"9router/proxy/internal/providers"
)

// validateEnabledNoAuthProviders checks the enabledNoAuthProviders setting
// before the write: every entry must name a disableable no-auth chat
// provider (alias or canonical). An unknown id is refused outright rather
// than stored — a typo'd entry would otherwise sit in settings forever
// enabling nothing while the operator believes the provider is on. Valid
// entries are normalized to canonical ids, deduplicated and sorted, so the
// stored list is the exact set the router reads.
func validateEnabledNoAuthProviders(updates map[string]any) error {
	raw, ok := updates["enabledNoAuthProviders"]
	if !ok || raw == nil {
		return nil
	}
	items, ok := raw.([]any)
	if !ok {
		return fmt.Errorf("enabledNoAuthProviders must be an array of provider ids")
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		id, ok := item.(string)
		if !ok {
			return fmt.Errorf("enabledNoAuthProviders must be an array of provider ids")
		}
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if !providers.IsDisableableNoAuthProvider(id) {
			return fmt.Errorf("enabledNoAuthProviders: %q is not a no-auth provider", id)
		}
		canon := providers.ResolveAlias(id)
		if canon == "" {
			canon = id
		}
		if !slices.Contains(out, canon) {
			out = append(out, canon)
		}
	}
	slices.Sort(out)
	updates["enabledNoAuthProviders"] = out
	return nil
}
