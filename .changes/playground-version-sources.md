### Playground retry versions keep their web-search sources

- `ReplyVersion` now snapshots the reply's cited sources alongside content,
  reasoning, model and timing metadata. Retrying with web search off creates a
  source-less version as expected, while paging back to an earlier searched
  version restores its source pill and source panel intact (artifacts continue
  to follow the displayed version's content).
- Added a live-browser e2e test driving search → reply with source + artifact →
  retry with search off → pager back to version 1.
