### Added
- **Models page: control what `/v1/models` offers.** A new sidebar entry under
  Policies lists the models the endpoint currently publishes (read from the
  same pipeline a client sees via `GET /api/models/offered`, so the page and
  the endpoint cannot disagree), grouped by provider, with one visibility
  toggle per model and a search box.
  - Visibility is its own KV scope (`hiddenModels`, `GET /api/models/visibility`
    + `PUT /api/models/visibility/{provider}`): hiding withdraws a model from
    the listing but it keeps routing. The per-provider disable list (which does
    stop routing) is untouched and stays on each provider page.
  - Hidden entries that are no longer offered stay listed (marked
    "not offered") so they can be un-hidden; combo entries are skipped because
    the scope is per provider model.
  - The `/v1/models` builder honors both lists through one matcher; pinned by
    `TestHandleModels_HiddenModels` and by `modelsVisibility` unit tests for the
    row merge.
