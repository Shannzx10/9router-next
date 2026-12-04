### Changed

- **Vision / Audio Adapter is now one tidy section.** The loose heading and two
  separate cards became a single 10px surface with a section header and two
  divider-separated adapter rows. Each row has an enable toggle in its header,
  a `rounded-lg bg-bg` model-pool box, model chips with caps plus reorder/remove
  controls, an **Add model** action, and a footer with **Round robin** and the
  pool status. Reorder/remove controls are visible on mobile and reveal on hover
  on desktop, so they are no longer unreachable without a mouse. The two rows
  share one snippet instead of duplicated markup.
