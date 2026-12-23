### Playground plaintext attachment tiles and previews

- Non-image attachments (`.txt`, `.js`, `.html`, etc.) render as file tiles
  with the file icon plus a truncated filename in the composer and sent user
  turn (images remain preview-only).
- Clicking a file tile opens the shared preview dialog: plaintext files show
  their content in a scrollable monospace pane with filename/size metadata,
  while empty or non-previewable/binary data shows a centered "Preview
  unavailable" / "This file is empty" empty state.
- Expanded the composer file picker to accept common plaintext extensions
  (`.txt`, `.html`, `.css`, source files, config files, etc.).
- Covered by a live-browser e2e test for `.txt`, `.js`, and binary `.bin`
  attachments in both composer and sent turn.
- The file preview panel has a fixed height (`min(70dvh, 560px)`) instead of
  shrinking/growing with content, and plaintext content is syntax-highlighted
  using the same language families as fenced reply code blocks.
