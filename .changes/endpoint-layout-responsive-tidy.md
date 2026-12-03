### Fixed

- Endpoint page (`/dashboard/endpoint`) responsive tidy, operator-requested (no upstream reference; dashboard-only change):
  - Every modal on the page (Create API Key, Bulk Keys Created, API Key Created, Disable Tunnel, Disable Tailscale) now caps its panel at `max-h-[90dvh]` with `overflow-y-auto`, matching the Tunnel Settings modal, and uses `p-4 sm:p-6` padding. Before this, a tall panel (the Bulk create form especially) could overflow a short viewport — phone landscape, small tablet — with its lower fields and actions unreachable, because the backdrop centres the panel and nothing bounded its height.
  - The three amber security banners stack vertically below `sm` (text above, action below) instead of squeezing the action link beside wrapped text in a narrow card.
  - The API Keys search toolbar wraps below `sm`: the search field takes the full row and Sort / Clear / Create Key move to a second row, instead of the input being compressed to ~a third of the card width beside both controls.
  - The Tunnel Settings modal header and body use `p-4` on phones (`sm:p-6` above), returning 16px of content width per side at phone widths.
  - The created-key secret input gets `min-w-0` so it can shrink beside its Copy button instead of forcing the row wide.
  - Page section gap is `gap-4` below `sm` (`sm:gap-6` above), tightening the phone rhythm without changing desktop spacing.
  - The three endpoint rows are redesigned: a per-kind icon chip (Monitor / Cloud / Waypoints, in the brand / info / indigo tints the rows already used), a labelled Online/Offline status pill instead of a bare dot, a taller `h-11` label bar with `text-sm` labels, a link glyph beside the URL, and the overflow trigger switched from the `menu` (hamburger) glyph to a bordered `more_vert` button — the rows previously read as three identical dot-and-text bars whose only action affordance was an ambiguous hamburger icon.
