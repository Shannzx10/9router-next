/**
 * Runes shim for `bun test`.
 *
 * The lib's shared-state modules are Svelte 5 runes modules (`*.svelte.ts`,
 * imported as `... .svelte`): under Vite and under `svelte-check` the compiler
 * rewrites their `$state(...)` calls, but raw `bun test` loads them as plain
 * TypeScript, where `$state` is an unbound identifier. Every suite that walks
 * through `src/api/endpoints/nodes.ts` (which feeds the custom-node icon
 * registry) then dies at module load with `ReferenceError: $state is not
 * defined` — before a single test runs.
 *
 * One inert identity global is the whole fix: every runes module loads, and
 * its exported functions behave as plain non-reactive JavaScript. The suites
 * assert those functions' outputs and read their sources as text; none
 * asserts reactivity, so a non-reactive binding is exactly what a test wants.
 * `$derived` and `$effect` get the same identity treatment here the day a
 * runes module needs one — none does today.
 */

type RuneCall = {
  (value: unknown): unknown
}

const identity: RuneCall = (value: unknown) => value

// globalThis carries `$state` without declaring it in any .d.ts: production
// code never executes this file (Vite owns the real transform), so the only
// typing the shim needs is the one below.
const globals = globalThis as unknown as Record<string, RuneCall>
globals.$state = identity
