### Modernized Playground user bubbles and reasoning accordion

- User turns now render as a soft terracotta-tinted rounded bubble with a thin
  brand border, proper radii and attachment chips; the plain "You" label
  above the bubble is gone.
- Model reasoning is a tiny, subtle inline disclosure — faint "Reasoning"
  label with a small animated chevron, no native triangle, no icon tile or
  full-width card; its expanded text stays thin and muted with a hairline
  left guide. The "Reasoning" label is kept.
- Covered by the Playground browser e2e test (bubble styling, hidden native
  marker, accordion open state).
- Copy and Retry reply actions are now compact 24px bordered badges matching
  the version pager, with crisp inline SVG icons instead of oversized font
  glyphs.
