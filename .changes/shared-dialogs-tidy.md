### Changed

- **Confirm dialogs read as a decision, not a bare sentence.** The shared
  ConfirmModal keeps its icon in a tinted circle (rose for delete, emerald for
  success, brand otherwise) beside the message, and its actions live in the
  standard modal footer bar.
- **Toasts use the dashboard surface frame.** The card is `bg-surface` with a
  normal border; only the leading icon circle carries the semantic colour
  (success/error/warning/info), so a toast no longer paints the whole card in
  saturated green or red. Dismiss target is a small ghost button, and the stack
  keeps its 360px width with pointer-events scoped to the cards.
