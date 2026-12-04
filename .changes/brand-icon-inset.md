### Fixed

- **The brand mark is inset inside its black tile instead of bleeding to the
  edges.** Sidebar (36px tile) and login (44px tile) now render the default
  `favicon.svg` with a 6px black gutter on every side (`object-contain`); custom
  white-label logos keep their previous full-bleed `object-cover` treatment.
