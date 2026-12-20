### Changed
- **SubQ and Inferway serve their curated catalogue in `/v1/models`.** Both
  publish a live OpenAI-style feed, and upstream's rule is that the feed
  replaces the static list unless the connection pins `enabledModels` — with
  no pin UI for these providers, adding one model still advertised the
  provider's whole live feed (8 SubQ, 24 Inferway rows). The registry now marks
  them `CuratedCatalog`: the dashboard catalogue is the source of truth, and
  the live feed stays available for discovery ("Check Latest Models"). Pinned
  by `TestHandleModels_CuratedCatalog`; live ids observed from the real feeds
  must never leak into the listing.
