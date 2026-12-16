package dashboard

import (
	"strings"

	"9router/proxy/internal/providers"
)

// Model access in the shape the Node dashboard reads (upstream
// src/shared/utils/keyAccess.js). The patterns live on the key's policy;
// this file maps them to {restricted, allow} for list responses. Writes go
// through the policy editor — there is no per-key access write any more.
//
// The two shapes are NOT the same language, and the bridge has to say so.
// Upstream's allow list is a set of exact resolved identities — its own header
// states "No wildcards, no deny mode". Go's store predates this bridge and is a
// pattern language (#365): `*` globs, and `!term`/`-term` deny. A set with no
// positive entry is deny-only, which means "allow everything except these".
//
// So the same rows mean different policies on each side, and the mapping is
// where that difference has to be resolved rather than papered over:
//
//   - Reading reports `restricted` only for a set the Node shape can describe.
//     Rows written through the flat endpoint in pattern syntax are still shown
//     verbatim in that endpoint's own `models` field, but they are not dressed
//     up as a restriction the Node shape would honour — and the expressible
//     rows beside them are not published as if they were the whole policy,
//     because a set containing a glob allows more than its plain entries say.
//   - `access` reports the key's policy modelAccess, because "what may
//     this key call" is the question the field answers.

// keyAccess is the response-side access object, matching upstream's shape.
type keyAccess struct {
	Restricted bool     `json:"restricted"`
	Allow      []string `json:"allow"`
}

// accessFromPatterns maps a stored allowlist to the access object.
//
// An empty list is unrestricted. Anything else is restricted — including the
// deny-all sentinel, which is the one state that must not read as unrestricted.
//
// A set holding even one row the Node shape cannot express is reported as
// RESTRICTED with an EMPTY list, never as restricted-with-a-subset and never as
// unrestricted. That direction is the whole point: upstream's own comment says
// a corrupt or unparsable allow list "can
// only ever shrink what a restricted key may call (to nothing); it can never
// turn a restricted key into an unrestricted one" — the same rule has to hold
// for a shape mismatch, or the dashboard would advertise an open key that the
// gate is in fact constraining. The flat `models` field on the same response
// still carries the stored patterns verbatim, so an operator who needs the
// exact rows has them.
func accessFromPatterns(patterns []string) keyAccess {
	if len(patterns) == 0 {
		return keyAccess{Restricted: false, Allow: []string{}}
	}
	allow := nodeExpressibleIdentity(patterns)
	if len(allow) != len(patterns) {
		// At least one row is outside the Node shape — a glob, a deny entry,
		// the deny-all sentinel. The set as a whole is then not a list of
		// models, so the expressible rows among them must NOT be published on
		// their own: `["gpt-4o", "*"]` would be reported as "this key may call
		// gpt-4o" while the gate allows everything, which is the understatement
		// that made the whole field unsafe. The one answer left is the shape
		// upstream uses for "restricted, allows nothing", and it errs toward
		// saying the key is narrower than it is — the direction upstream's own
		// comment promises. The exact rows stay visible in the flat `models`
		// field on the same response.
		return keyAccess{Restricted: true, Allow: []string{}}
	}
	return keyAccess{Restricted: true, Allow: allow}
}

// nodeExpressibleIdentity keeps the entries upstream's shape can carry and
// drops the ones only Go's pattern language understands. A `*` in any position
// is a glob upstream has no meaning for, and a leading `!` or `-` is a deny
// entry its shape has no slot for. Order is preserved, as upstream normalizes
// it.
func nodeExpressibleIdentity(patterns []string) []string {
	out := make([]string, 0, len(patterns))
	for _, pattern := range patterns {
		entry := strings.TrimSpace(pattern)
		if entry == "" || strings.Contains(entry, "*") {
			continue
		}
		if _, deny := providers.IsDenyEntry(entry); deny {
			continue
		}
		out = append(out, entry)
	}
	return out
}
