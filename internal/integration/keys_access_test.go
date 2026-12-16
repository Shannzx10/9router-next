//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
)

// accessObject is the `access` field the Node dashboard reads and writes.
type accessObject struct {
	Restricted bool     `json:"restricted"`
	Allow      []string `json:"allow"`
}

type allowlistWithAccess struct {
	ID     string       `json:"id"`
	Models []string     `json:"models"`
	Access accessObject `json:"access"`
}

type keyRowWithAccess struct {
	ID     string       `json:"id"`
	Access accessObject `json:"access"`
}

// newKeyForAccess mints a key and returns its id, reusing the harness helper
// that already knows the POST /api/keys contract.
func newKeyForAccess(t *testing.T, env *Env, name string) string {
	t.Helper()
	id, _ := createKey(t, env, name)
	return id
}

func accessOfKey(t *testing.T, env *Env, id string) accessObject {
	t.Helper()
	res := env.Get(t, "/api/keys")
	if res.Status != http.StatusOK {
		t.Fatalf("GET /api/keys = %d, want 200 (body: %s)", res.Status, truncate(res.Body))
	}
	var rows []keyRowWithAccess
	res.Decode(t, &rows)
	row, ok := lo.Find(rows, func(r keyRowWithAccess) bool { return r.ID == id })
	if !ok {
		t.Fatalf("api key %s is not in GET /api/keys", id)
	}
	return row.Access
}

func modelsOfKey(t *testing.T, env *Env, id string) allowlistWithAccess {
	t.Helper()
	res := env.Get(t, "/api/keys/"+id+"/models")
	if res.Status != http.StatusOK {
		t.Fatalf("GET /api/keys/%s/models = %d, want 200 (body: %s)", id, res.Status, truncate(res.Body))
	}
	var out allowlistWithAccess
	res.Decode(t, &out)
	return out
}

// putAccess seeds the restriction the policy way: create a policy carrying
// the patterns and assign it. restricted+empty is the deny-all sentinel;
// unrestricted is an empty modelAccess.
func putAccess(t *testing.T, env *Env, id string, access map[string]any) {
	t.Helper()
	restricted, _ := access["restricted"].(bool)
	var allow []string
	switch v := access["allow"].(type) {
	case []string:
		allow = v
	case []any:
		for _, item := range v {
			if str, ok := item.(string); ok {
				allow = append(allow, str)
			}
		}
	}
	if restricted && len(allow) == 0 {
		allow = []string{"!*"}
	}
	if !restricted {
		allow = []string{}
	}
	res := env.Post(t, "/api/policies", map[string]any{
		"name": "access-" + id, "modelAccess": allow,
	})
	if res.Status != http.StatusOK && res.Status != http.StatusCreated {
		t.Fatalf("POST policy = %d (body: %s)", res.Status, truncate(res.Body))
	}
	var pol struct {
		ID string `json:"id"`
	}
	res.Decode(t, &pol)
	res = env.Put(t, "/api/keys/"+id+"/policy", map[string]any{"policyId": pol.ID})
	if res.Status != http.StatusOK {
		t.Fatalf("assign policy = %d (body: %s)", res.Status, truncate(res.Body))
	}
}

// putAccessExpect is putAccess for the cases that must be REFUSED: it returns
// the status so the caller can pin the refusal instead of failing the test.
func putAccessExpect(t *testing.T, env *Env, id string, access map[string]any) int {
	t.Helper()
	return env.Put(t, "/api/keys/"+id, map[string]any{"access": access}).Status
}

func samePatterns(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for _, w := range want {
		if !lo.Contains(got, w) {
			return false
		}
	}
	return true
}

// (a) writes the `access` form and reads the flat /models list back. Both must
// describe the same restriction — the point of the alias is that a client
// speaking either shape reaches one policy, not two.
func TestKeyAccessShapeIsTheSamePolicyAsModels(t *testing.T) {
	env := newEnv(t)
	id := newKeyForAccess(t, env, "access-a")

	want := []string{"cc/claude-opus-5", "gpt-4o"}
	putAccess(t, env, id, map[string]any{"restricted": true, "allow": want})

	got := modelsOfKey(t, env, id)
	if !samePatterns(got.Models, want) {
		t.Errorf("GET /models after writing access = %v, want %v", got.Models, want)
	}
	if !got.Access.Restricted {
		t.Errorf("access.restricted = false after writing a restricted list")
	}
	if !samePatterns(got.Access.Allow, want) {
		t.Errorf("access.allow = %v, want %v", got.Access.Allow, want)
	}
}

// (b) writes the flat `models` form and reads `access` back — the reverse
// direction, which is what the Node dashboard needs from a Go-written key.
//
// The two shapes are not the same language. The flat endpoint keeps its pattern
// semantics (#365), so a glob round-trips through `models` untouched; `access`
// carries only what upstream's shape can express, which for a glob is nothing.
// The key is still reported RESTRICTED — the gate does constrain it — but with
// an empty list rather than a pattern upstream would misread. Reporting it as
// unrestricted would be the fail-open direction the shape must never have.
func TestKeyModelsShapeIsTheSamePolicyAsAccess(t *testing.T) {
	env := newEnv(t)
	id := newKeyForAccess(t, env, "access-b")

	// Exact identities first: these round-trip through both shapes.
	exact := []string{"claude/claude-opus-5", "openai/gpt-4o"}
	// Writing through the key is refused; the policy is the write surface.
	if res := env.Put(t, "/api/keys/"+id+"/models", map[string]any{"models": exact}); res.Status != http.StatusConflict {
		t.Fatalf("PUT /models = %d, want 409", res.Status)
	}
	putAccess(t, env, id, map[string]any{"restricted": true, "allow": exact})

	got := accessOfKey(t, env, id)
	if !got.Restricted {
		t.Fatalf("GET /api/keys access.restricted = false after writing an allowlist")
	}
	if !samePatterns(got.Allow, exact) {
		t.Errorf("GET /api/keys access.allow = %v, want %v", got.Allow, exact)
	}

	// Patterns stay in the flat endpoint's own vocabulary and are reported as a
	// restriction with no Node-expressible entries — never as open.
	patterns := []string{"claude/*", "oc/*"}
	putAccess(t, env, id, map[string]any{"restricted": true, "allow": patterns})

	got = accessOfKey(t, env, id)
	if !got.Restricted {
		t.Fatalf("access.restricted = false for a pattern allowlist; a constrained key was reported open")
	}
	if len(got.Allow) != 0 {
		t.Errorf("access.allow = %v for a pattern-only allowlist, want empty", got.Allow)
	}
	// The patterns themselves are not lost: the flat field still carries them.
	if stored := modelsOfKey(t, env, id); !samePatterns(stored.Models, patterns) {
		t.Errorf("/models = %v, want the stored patterns %v", stored.Models, patterns)
	}
}

// (c) restricted with an empty list is deny-all, not "no restriction". The
// stored form is the deny-all sentinel so the chat gate cannot read the empty
// list as allow-everything.
func TestKeyAccessRestrictedEmptyDeniesEverything(t *testing.T) {
	env := newEnv(t)
	id := newKeyForAccess(t, env, "access-c")

	putAccess(t, env, id, map[string]any{"restricted": true, "allow": []string{}})

	got := accessOfKey(t, env, id)
	if !got.Restricted {
		t.Fatalf("access.restricted = false for a restricted key with an empty allow list")
	}
	if len(got.Allow) != 0 {
		t.Errorf("access.allow = %v, want empty", got.Allow)
	}

	// The stored form must be the deny-all sentinel, not an empty table: an
	// empty table reads as unrestricted to the chat gate.
	models := modelsOfKey(t, env, id)
	if !samePatterns(models.Models, []string{"!*"}) {
		t.Errorf("/models = %v, want the deny-all sentinel [!*]", models.Models)
	}

	// And the unrestricted form must clear it again, or the key can never be
	// opened from the dashboard.
	putAccess(t, env, id, map[string]any{"restricted": false, "allow": []string{}})
	if after := accessOfKey(t, env, id); after.Restricted {
		t.Errorf("access.restricted = true after writing restricted:false")
	}
	if after := modelsOfKey(t, env, id); len(after.Models) != 0 {
		t.Errorf("/models = %v after clearing, want empty", after.Models)
	}
}

// (e) The `access` door must not WIDEN a key. Go's store is a pattern language
// (#365): `["*"]` matches everything and `["-gpt-4o"]` is deny-only, meaning
// "allow everything except gpt-4o". Upstream's shape has neither, so accepting
// them here would store a policy the dashboard calls `restricted` while the
// gate serves every model.
//
// The gate is the oracle, not the response body: a rejected write must leave
// the previous restriction in force, and the request path must still refuse a
// model the seed does not name.
func TestKeyAccessDoorCannotWidenAKey(t *testing.T) {
	env := newEnv(t)
	id, secret := createKey(t, env, "access-e")

	seed := []string{"gpt-4o"}
	putAccess(t, env, id, map[string]any{"restricted": true, "allow": seed})

	widening := []struct {
		name  string
		allow []any
	}{
		{"wildcard", []any{"*"}},
		{"glob", []any{"claude/*"}},
		{"deny-only", []any{"-gpt-4o"}},
		{"bang deny-only", []any{"!gpt-4o"}},
	}
	for _, tc := range widening {
		if got := putAccessExpect(t, env, id, map[string]any{"restricted": true, "allow": tc.allow}); got != http.StatusBadRequest {
			t.Errorf("%s: PUT access = %d, want 400 — the door accepted a pattern the Node shape cannot describe", tc.name, got)
		}
	}

	// The seeded restriction is still what the gate enforces. A 403 here is the
	// proof that none of the refused writes landed, and the request has to carry
	// THIS key: the suite's default credential belongs to a different key whose
	// policy this test never touched, so an unauthenticated-as-id request would
	// answer about the wrong row.
	res := env.Post(t, "/v1/embeddings", map[string]any{"model": "denied-model", "input": "hi"}, WithAPIKey(secret))
	if res.Status != http.StatusForbidden {
		t.Errorf("POST /v1/embeddings = %d after refused widening writes, want 403 (body: %s)", res.Status, truncate(res.Body))
	}
	if got := accessOfKey(t, env, id); !got.Restricted || !samePatterns(got.Allow, seed) {
		t.Errorf("access after refused writes = %+v, want restricted with %v", got, seed)
	}
}

// (f) `access` and `models` report the key's policy modelAccess, and the
// list agrees with the per-key endpoint.
func TestKeyAccessReportsThePolicy(t *testing.T) {
	env := newEnv(t)
	id := newKeyForAccess(t, env, "access-f")
	want := []string{"gpt-4o", "cc/claude-opus-5"}
	putAccess(t, env, id, map[string]any{"restricted": true, "allow": want})

	got := modelsOfKey(t, env, id)
	if !got.Access.Restricted {
		t.Errorf("access.restricted = false for a restricted key")
	}
	if !samePatterns(got.Access.Allow, want) {
		t.Errorf("access.allow = %v, want policy patterns %v", got.Access.Allow, want)
	}
	if !samePatterns(got.Models, want) {
		t.Errorf("/models = %v, want policy patterns %v", got.Models, want)
	}
	if listed := accessOfKey(t, env, id); !samePatterns(listed.Allow, want) {
		t.Errorf("GET /api/keys access.allow = %v, want %v", listed.Allow, want)
	}
}

func TestKeyAccessCorruptPayloadKeepsRestriction(t *testing.T) {
	env := newEnv(t)
	id := newKeyForAccess(t, env, "access-d")

	seed := []string{"cc/claude-opus-5"}
	putAccess(t, env, id, map[string]any{"restricted": true, "allow": seed})

	corrupt := []struct {
		name string
		body map[string]any
	}{
		{"allow is not an array", map[string]any{"restricted": true, "allow": "gpt-4o"}},
		{"allow holds a non-string", map[string]any{"restricted": true, "allow": []any{"ok", 42}}},
		{"restricted flag is missing", map[string]any{"allow": []any{"gpt-4o"}}},
		{"restricted is not a boolean", map[string]any{"restricted": "yes", "allow": []any{"gpt-4o"}}},
	}
	for _, tc := range corrupt {
		res := env.Put(t, "/api/keys/"+id, map[string]any{"access": tc.body})
		if res.Status != http.StatusBadRequest {
			t.Errorf("%s: PUT access = %d, want 400 (body: %s)", tc.name, res.Status, truncate(res.Body))
		}
	}

	got := accessOfKey(t, env, id)
	if !got.Restricted {
		t.Fatalf("access.restricted = false after four refused payloads; the key was widened")
	}
	if !samePatterns(got.Allow, seed) {
		t.Errorf("access.allow = %v, want the seeded %v", got.Allow, seed)
	}
	if models := modelsOfKey(t, env, id); !samePatterns(models.Models, seed) {
		t.Errorf("/models = %v, want the seeded %v", models.Models, seed)
	}
}
