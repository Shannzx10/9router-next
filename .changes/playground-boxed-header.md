### Playground toolbar moved into a boxed second header

- The model picker, new-conversation `+`, artifacts chip and session settings
  now sit inside one rounded, bordered sticky header box instead of floating
  bare over the transcript. The bar is full-bleed to the viewport edges (the transcript section no
  longer clips its overflow) and sits slightly higher under the app chrome; the model selector drops its
  inner pill background so the whole bar reads as a single control surface.
- The informational turn/token badge was removed from the header, leaving only
  artifacts, `+` and settings there.
