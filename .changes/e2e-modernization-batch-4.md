### Changed
- **e2e modernization, batch 4: three more post-redesign suites pin their
  current contracts.** (Solo-census-driven: every file had to fail alone
  before it was touched; several census flags turned out to be parallel-load
  flakes and recovered without edits.)
  - `unifiedControls` (0 → 10 passing): the account menu dropped the
    light/dark **toggle** with the theme-families redesign — every family is
    a dark appearance and `.dark` is pinned unconditionally (lib/theme.ts),
    so "Switch to … mode" pins a menu item that ships no more; the quota
    actions menu similarly dropped the manual "Refresh all" verb, folded
    into the "Auto-refresh 60s" checkbox. Both groups now assert exactly
    the items the menus carry (Donate / Change Log / Logout; Mask emails /
    Disable depleted / Enable with quota + Expiring first / Auto-refresh).
  - `mobileDropdowns` (0 → 4 passing): the Usage section *picker* retired
    with the redesign — the four sections render as direct tab buttons
    (Overview / Cache Analytics / Compression Analytics / Details), so the
    section-panel placement test retired with the panel: there is no
    section listbox left to clamp. The view picker ("Prompt Cache") and the
    "Cache analytics actions" menu still place against the viewport and
    stay pinned, including the right-edge case.
  - `planBadge` (0 → 3 passing): two rots. The stub's `expiresAt` was
    pinned to a calendar date that slipped into the past — the badge
    correctly renders "Ended <date>" there, while the suite pins the
    future-facing "Renews by"; the expiry is now computed relative to the
    run (`now + 5d`), which cannot rot again. And the account cards
    re-rounded to `rounded-[10px]`, so the badge lookup had to move from
    the old `rounded-[14px]` container.
