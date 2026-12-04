### Fixed

- **The changelog modal no longer keeps an empty `[Unreleased]` after a
  fragment merges.** It fetched only when `html` was empty, so a page loaded
  before the fragment stayed stale until a full reload. It now fetches on every
  open; the endpoint already assembles `CHANGELOG.md` plus `.changes/*.md`.
