---
type: fix
---

Provider detail: fixed the Thinking picker (and every capability
chip) never appearing on a direct URL load. loadData gated its
/api/models/caps fetch on PROVIDER_CATALOG_MAP, a module-level
map the shared catalog fetch fills asynchronously; on a cold load
loadData won the race, read the empty map as "not a catalog
provider", and never fetched caps — modelCaps stayed empty, so
computeProviderThinkingOptions returned null and the picker never
rendered until the operator navigated away and back (by then the
catalog had landed). loadData now awaits the shared
loadProviderCatalog() before evaluating the gate; the call is
idempotent and shares its inflight promise, and a failed fetch
falls through with the empty map as before. Same family as the
earlier catalog-freeze fix, this time in the imperative load path
rather than a derived.
