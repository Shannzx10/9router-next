---
type: changed
---

Token stock editing merged into the Edit Connection modal for per-key
providers (operator request, not upstream parity): Input/Output/Cache
fields sit under the model dropdown, prefilled with the recorded stock.
Only an actual amount change re-baselines usage — a rename leaves the
baseline untouched; clearing all three stops tracking. The standalone
token-stock dialog, its pencil button on the stock bars, and the
"Token stock" row-menu item are removed; the bars are display-only and
the empty-state "Set token stock" prompt opens the edit modal.
