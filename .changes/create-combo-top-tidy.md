### Changed

- **The top of Create/Edit Combo uses the same framed panels as Smart rules
  and Models.** Combo name and custom system prompt are one “Combo details”
  panel with labelled `bg-bg` controls and short hints; timeout and grace are
  one “Response handling” panel with a responsive two-column row per setting,
  right-aligned number + `sec` suffix, and concise help instead of the long
  paragraphs. The old `Input` wrapper and `RESPONSE_TIMEOUT_HELP` paragraph are
  gone from the modal; the exported help stays for the combo card tooltip.
