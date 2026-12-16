package db

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
)

// Model access control. The patterns live on the key's policy
// (policies.model_access, a JSON array); api_key_model_access is the legacy
// per-key table kept as migration source and for rollback. It is pure
// policy: it never influences which provider serves a model (AGENTS.md §3).
//
// An empty pattern list means "no restriction configured" and therefore
// allows everything.

const modelAccessTable = "api_key_model_access"

// SentinelDenyAll is the explicit deny-all pattern used to mark restricted-empty
// keys (keys that have model access restriction enabled but allow no models).
const SentinelDenyAll = "!*"

// GetAllowedModels returns the model-access patterns of the key's policy.
// The returned slice is empty (never nil) when the key has no policy or its
// policy carries no restriction, which callers read as "allow all". A
// storage failure is an error, never an empty list: the gate fails closed
// on it.
func (r *Repo) GetAllowedModels(apiKeyID string) ([]string, error) {
	if r == nil || r.db == nil || apiKeyID == "" {
		return []string{}, nil
	}
	pol, err := r.GetPolicyForKeyID(apiKeyID)
	if err != nil {
		if errors.Is(err, ErrPolicyNotFound) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("get allowed models %s: %w", apiKeyID, err)
	}
	out := append([]string(nil), pol.ModelAccess...)
	sort.Strings(out)
	if out == nil {
		out = []string{}
	}
	return out, nil
}

// GetAllowedModelsForKeys returns the policy model access of every id in
// one joined query (§4.A). Keys without a resolvable policy are present
// with an empty slice.
func (r *Repo) GetAllowedModelsForKeys(ids []string) (map[string][]string, error) {
	out := make(map[string][]string, len(ids))
	for _, id := range ids {
		if id != "" {
			out[id] = []string{}
		}
	}
	policies, err := r.GetPoliciesForKeys(ids)
	if err != nil {
		return nil, fmt.Errorf("get allowed models for keys: %w", err)
	}
	for id, pol := range policies {
		if pol.ModelAccess != nil {
			models := append([]string(nil), pol.ModelAccess...)
			sort.Strings(models)
			out[id] = models
		}
	}
	return out, nil
}

// SetAllowedModels is the pre-policy per-key allowlist setter, kept for
// internal callers: it writes the key's policy model access copy-on-write
// (see mutateKeyPolicy), so a shared/template policy is never edited under
// other keys. The HTTP API manages model access on the policy itself.
func (r *Repo) SetAllowedModels(apiKeyID string, models []string) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("set allowed models %s: nil repo", apiKeyID)
	}
	if apiKeyID == "" {
		return fmt.Errorf("set allowed models: empty apiKey id")
	}
	patterns := normalizePatterns(models)
	return r.mutateKeyPolicy(apiKeyID, func(p *Policy) {
		p.ModelAccess = patterns
	})
}

// HasAllowedModelsTable reports whether the per-key access table exists. A
// database created before F-7 answers false, which keeps a missing table a
// "no allowlist" case instead of a startup failure.
func (r *Repo) HasAllowedModelsTable() bool {
	if r == nil || r.db == nil {
		return false
	}
	var name string
	err := r.db.QueryRow(
		`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ? LIMIT 1`,
		modelAccessTable,
	).Scan(&name)
	if err == sql.ErrNoRows {
		return false
	}
	return err == nil && name == modelAccessTable
}
