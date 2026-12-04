### Changed

- **The model picker is rebuilt on the shared modal shell.** The Add Model to
  Combo / Add Vision / Add Audio / Select Judge / Select Router / key policy /
  Playground picker now uses the same header, body spacing, and footer bar as
  the other dialogs: a behaviour hint under a framed row, one `h-9` search
  field with regex/`!exclude` badges, sticky combos and provider group headers
  with count chips, and a footer showing how many models are selected plus a
  Done button. Model chips are calmer `rounded-md` tokens on `bg-surface-2`
  (brand tint + check when selected) instead of filled white pills, and the
  empty state is a dashed panel with an icon.
