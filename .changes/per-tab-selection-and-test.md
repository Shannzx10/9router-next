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

Layout alongside, superseded the same day: the Connections card
header is now just the title and one kebab menu at the top right.
The menu holds Test Connection One-by-One (plus Stop test while a
sweep runs), Round Robin On/Off, Custom headers, Apply Proxy when
pools exist, and Delete Selected (with its count) whenever a
selection exists — the two wrapping button rows are gone. The
Round Robin sticky-limit input, which only matters while Round
Robin is on, renders as one slim row under the header in that
case instead of living beside the old switch.
