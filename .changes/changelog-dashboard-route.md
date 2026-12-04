### Fixed

- **`GET /api/changelog` is now served to a dashboard session, not only to an
  API key.** It was registered in `SetupRoutes` (the API-key group), so the SPA
  — which calls it with its session cookie — got a 401 and silently fell back
  to `raw.githubusercontent.com/.../CHANGELOG.md`. That file has no `.changes/`
  fragments, so `[Unreleased]` rendered empty. The route now lives in
  `SetupDashboardRoutes` under `RequireDashboardAuth`; `GET /changelog` stays in
  the public API-key group.
