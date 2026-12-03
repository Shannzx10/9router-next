# Remove the light/dark mode toggle — theme families are the appearance control

The dashboard no longer has a light/dark mode. Each theme family in
Settings → Display is one dark appearance, so the separate mode the TopBar
account menu used to toggle ("Switch to light/dark mode") is gone, along
with its state, the stored mode keys' effect, and the unused ThemeToggle
component.

- TopBar: the mode menu item, `isDark` state, mode-reading effect, and
  `toggleTheme`/`applyTheme` are removed.
- `lib/theme.ts`: `applyThemeFamily` pins the `.dark` class for every
  family (the class remains as the implementation hook the token blocks
  and Tailwind's dark variant read; nothing toggles it). The `darkOnly`
  flag is gone; Sakura's picker entry now describes and previews its dark
  palette.
- `index.css`: the light surface blocks for Material You, Classic, and
  Sakura are deleted — each family now defines exactly one surface set.
- `lib/ui/ThemeToggle.svelte` is deleted (it had no callers left).
