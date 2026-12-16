### Removed
- **`web/src/components/SettingsView.svelte` is dead code, deleted.** The
  283-LoC component is imported nowhere (production mounts
  `ProfileSettingsView` for the settings tab; a full-tree search finds zero
  references) and ships no behavior. It forked the settings surface by
  accident during an earlier rename: anybody editing *it* to change
  operator-visible settings would see their edit silently do nothing.
  Because it was never imported, the SPA bundle is untouched — main JS
  brotli measures 350,493 bytes before and 350,505 after (§6.F: identical
  within noise). Verified with the full web gates on the change:
  `bun test src scripts` 1235 pass, `make vet-svelte` clean.
