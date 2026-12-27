### Playground artifacts workspace modal redesign

- The Artifacts panel is now a modern workspace modal: full-screen sheet on
  phones (with a horizontal file-tab strip) and a centered two-pane dialog on
  desktop (file sidebar + active file viewer), with a dimmed backdrop and
  Escape/backdrop dismissal.
- The active file viewer adds syntax highlighting (shared token palette), a
  sticky line-number gutter, a Copy button with "Copied" feedback, a Download
  button, and per-file language/size/turn metadata.
- Renderable artifacts get a Preview/Code toggle: HTML and SVG render in a
  sandboxed iframe (`sandbox="allow-scripts allow-forms allow-popups"`, no
  same-origin access), and Markdown previews through the safe markdown
  renderer. Non-previewable languages hide the toggle.
- Turn artifact cards are now clickable to open the workspace directly on that
  file (keeping the inline copy/download actions), and the header Artifacts
  button opens on the newest artifact.
- Covered by the new live-browser e2e
  `web/e2e/playgroundArtifactsModal.test.ts` (desktop sidebar + mobile tabs,
  highlighting/gutter/copy feedback, sandboxed preview script execution,
  Markdown preview, Escape/backdrop/close paths, card deep-link).
