### Fixed
- **Duplicate combo name answers 409, not a 500 with the raw SQLite
  sentence.** Creating a combo whose name already exists (or renaming one
  onto another's name) hit the `UNIQUE` constraint on `combos.name` and came
  back as `internal_server_error` with `constraint failed: UNIQUE constraint
  failed: combos.name (2067)` in the message. The create and rename paths now
  check the owner first and refuse with the typed
  `409 {"code":"COMBO_NAME_CONFLICT", …}` the other name guards already use;
  a combo keeping its own name on rename is still accepted. Pinned by
  `TestComboDuplicateNameIs409` in `internal/handlers/dashboard`.
