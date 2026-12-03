---
type: change
---

Selection and the one-by-one sweep on the provider detail page are
scoped to the tab on screen. Select All used to select every
connection of the provider — one click on the Active tab swept the
Error tab's rows into a Delete Selected (47) — and the sweep
re-probed all tabs regardless of which one was open. Now Select All
adds or clears only the current tab's connections (other tabs keep
their picks, Delete Selected counts the union actually chosen),
isAllSelected describes the current tab, and Test Connection
One-by-One snapshots and probes only the current tab's rows, with
its summary totals to match; the button disables on an empty tab.

Layout alongside: Delete Selected moves into the same row as the
Test button — on a phone the row splits evenly between them
instead of stacking — and Apply Proxy flows after that row.
