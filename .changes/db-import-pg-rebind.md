### `db import` works against PostgreSQL again

- `internal/dbmigrate.Import` now opens PostgreSQL through `db.OpenDatabase`
  instead of a raw `sql.Open("pgx")`, so the `?` → `$n` placeholder rebind
  wrapper wraps schema bootstrap too. Previously `EnsureSchemaPostgres`'s
  policy-template seed reached PG with SQLite-style `?` placeholders and failed
  with `syntax error at or near ","`, which broke the PG smoke round-trip.
- The PG integration tests now use the same rebind connection for setup and
  split multi-statement `Exec` calls, so they can bootstrap a fresh database
  themselves.
- Fixed two lint findings: unchecked `resp.Body.Close` in `internal/mlai` and
  gofmt drift in `internal/searxng`.
