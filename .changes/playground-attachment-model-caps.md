### Playground attachments adapt to the selected model's capabilities

- Non-image attachments in the Playground now respect the selected model's
  capability block (`GET /api/models/caps`): image attachments are disabled on
  models without `vision`, and PDF attachments are only offered on models with
  `pdf` support. Rejected picks explain why instead of failing upstream.
- When the selected model changes while unsupported attachments are staged,
  Send is disabled with an inline hint and the offending tiles are highlighted
  until removed.
- PDFs can be attached on PDF-capable models, preview in a fixed-size dialog
  using the browser's PDF viewer, and ride to the gateway as OpenAI `file`
  blocks (`file_data` data URL) — matching upstream's PDF input shape.
- `GET /api/models/caps` now publishes `pdf` alongside `vision` (both static
  catalog rows and custom model caps), so the dashboard can gate attachments.
- OpenAI `file` blocks are translated to Claude `document` blocks for inline
  PDFs in the Claude Messages lane (`provider_claude_messages`), mirroring
  upstream `open-sse/translator/request/openai-to-claude.js` (merged v0.6.5):
  PDF-only, with non-PDF file parts dropped like unrepresentable images.
- Covered by Go unit tests (`TestHandleGetModelCaps_PDFFlag`,
  `TestClaudeDocumentBlock`, `TestEnsureClaudeMessages_FileBecomesDocument`,
  etc.) and live-browser e2e
  (`web/e2e/playgroundAttachmentCaps.test.ts`), with existing image/file
  attachment e2e updated for the vision gate.
