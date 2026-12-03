---
type: fix
---

Opening a provider detail page by direct URL (or a hard refresh on it)
showed no registry notice box: the page had to be reached by clicking
through /providers first. Same catalog-freeze class the overview grid
was fixed for: PROVIDER_CATALOG is a plain array filled in place by
the async load, and the detail view's selectedCatalogItem derived
read it directly, so on a direct load it froze on the empty catalog
and the notice text, provider name, color, website and auth mode
never resolved. The detail view now mirrors the overview — a
catalogReady $state flag flipped when the shared loadProviderCatalog
settles, read by the selectedCatalogItem and shareableProviders
deriveds — so a direct load resolves the catalog entry as soon as
the fetch lands.
