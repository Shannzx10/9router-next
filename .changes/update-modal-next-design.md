### Changed

- **The update modal now uses the shared dashboard modal shell.** It opens
  through `lib/ui/Modal.svelte` like the Endpoint, Playground, and Providers
  dialogs: icon + title header, body sections on `bg-surface`, inner
  `rounded-lg border-border` boxes on `bg-bg`, and a footer action bar. Release
  notes and the terminal command use the same surface language as the rest of
  the next dashboard; the stale `1.9.1` version fallback is gone. Escape,
  overlay close, scroll lock, and the in-flight update guard still run through
  the shared escape stack.
