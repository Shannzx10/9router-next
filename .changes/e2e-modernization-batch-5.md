### Changed
- **e2e modernization, batch 5: the Usage-section cluster and the custom-node
  import suite follow their post-redesign surfaces.**
  - `usageRequestEconomy`, `usageStatsViews`, `usageDetailsPanels` (6 tests):
    the four Usage sections are direct **`role="tab"` buttons** now — the old
    section dropdown (button + `option` picks) and the "Usage & Analytics"
    top-bar title both left with the redesign, and ARIA means the show must
    go on through `getByRole('tab')`: an explicit `role="tab"` on the button
    removes it from the `getByRole('button')` result set entirely, which is
    why even the "page painted" gates hung. The request-economy assertions
    themselves (one dashboard read across five section switches, the
    connection poll off connection-less tabs, the `?views=` breakdown
    split) are unchanged and pass against the tab flow.
  - `modelImportPreview` (rewritten to 1 passing test): the staging modal it
    drove — "Import from /models" with search/chips/bulk actions on a
    custom node — retired with the §3.D gate, which renders that toolbar
    only for providers with genuine dynamic discovery upstream (cline,
   clinepass, the qoders, ollama, openrouter). Custom `openai-compatible`
    nodes get "Check Latest Models": an inline "N new model(s) not yet
    added" panel with a per-row Add. The rewritten suite pins what that
    redesign owes the operator: opening writes nothing, Add writes exactly
    its row, and the landed key carries the node alias. The chip-selection
    test retired with the modal it guarded (no multi-select staging
    surface ships anymore).
