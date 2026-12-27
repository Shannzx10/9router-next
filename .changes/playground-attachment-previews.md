### Playground image attachment previews

- Image attachments now render as thumbnail previews (no filename text) in the
  composer and in the sent user turn; text files keep their name chips.
- Both attachment rows are single-line horizontal scrollers like the artifact
  strip, so many files scroll sideways instead of wrapping.
- Pinned by a mobile-viewport browser e2e test covering thumbnail count, no
  visible filenames, and nowrap/overflow-x scrolling in both places.
- Attachment strips now show a soft backdrop-blur fade at the right edge while
  more content is available to scroll (and on the left once scrolled), built in
  a reusable `ScrollFade` component. The composer and user bubble clip the
  strip inside their rounded surfaces so thumbnails no longer bleed outside
  the box at either scroll extreme.
