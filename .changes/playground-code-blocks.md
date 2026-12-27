### Modern Playground code blocks and balanced artifact spacing

- Fenced code blocks now render with a slim header bar (language label + accent
  dot + Copy button with inline SVG), a darker rounded body, thin custom
  horizontal scrollbar, and lightweight syntax highlighting for JavaScript/
  TypeScript, Go, Python, JSON, SQL, shell and other C-like languages. Copy
  uses delegated clicks inside the Markdown reply and shows a transient
  "Copied" state.
- Inline artifact cards now carry matching top/bottom spacing (equal gap to
  the reply above and the Copy/Retry badges below).
- Pinned by Go-independent markdown unit tests and the playground Markdown
  browser e2e test (code header, highlighted token, copy state, spacing
  symmetry).
- Syntax highlighting expanded to HTML (tags, attributes, embedded script/
  style blocks), CSS, YAML/TOML, shell, JSON, SQL and C-like languages.
- Artifact file extension aliases normalize language names (`javascript` →
  `artifact-1.js`, `python` → `.py`, etc.) in both the inline card and drawer.
- User messages gained Copy and Edit (last user turn) actions with Save &
  Resend, plus a per-message version pager that restores the matching old
  prompt and assistant reply (undo/revert).
- User-message and assistant-reply pagers are now synchronized in both
  directions: switching the user prompt version updates the shown reply, and
  switching the reply version restores the prompt version that produced it.
