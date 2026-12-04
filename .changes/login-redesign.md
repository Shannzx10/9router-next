### Changed

- **The login page now uses the same surface language as Endpoint, Playground,
  and Providers.** One 10px card holds both the brand rail and the form, with an
  internal divider on desktop and a stacked layout inside the same card on
  mobile — not two cards with a viewport-sized gap. Controls use `rounded-lg` on
  `bg-bg`, 44px tap targets, and the established `bg-surface`/`border-border`/
  `shadow-soft` tokens. The second page-level loader and the unused monospace
  text in the default-password hint are gone; the global `AppLoader` is the only
  loading surface. Login, first-run setup, OIDC/SAML, password rotation, and
  rate-limit states are unchanged.
