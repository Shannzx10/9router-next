---
type: Changed
---

The Import from /models staging panel (Preview Fetch Models) now speaks the same dialog language as the rest of the provider pages. It keeps its own wide shell on purpose — the shared Modal tops out narrower and scrolls as one body, while this panel pins its search, toolbar, and running totals around a scrolling chip list — but its header is now the house header (brand icon chip, title, count pill, standard close button), its backdrop matches, and its dismiss mechanics are the shared ones: Escape goes through the escape stack so it no longer closes the panel when a dialog is stacked above it (the old raw window listener did), and the body scroll locks while it is open. Chips, filters, batch actions, and pagination are unchanged.
