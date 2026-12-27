### Models page respects custom node's curated Available Models

- A custom OpenAI/Anthropic-compatible node with operator-registered custom LLM
  models no longer auto-fetches its live `/models` feed when building
  `/v1/models` (and therefore `/api/models/offered`). Only the curated rows
  the operator added under **Available Models** are offered, matching the
  Playground model picker's logic; a node with no custom rows still discovers
  models from its live feed.
- The Models page resolves a custom node's group title from its node name
  instead of showing its raw id.
- Covered by Go tests for both curated and fresh compatible nodes plus a
  live-browser e2e test for the Models page.
- SearXNG's `search` seat is classified as `webSearch` and excluded from the
  `/v1/models` LLM listing (it still serves `/v1/search` and appears on the
  media Web Search page).
