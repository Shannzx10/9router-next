# Repository sweep: inherited non-essentials removed, update manifest repointed

Removed inherited material that does not serve 9router-next:

- `evidence/` (9.3 MB of per-issue capture notes from the old project)
  and the root `screenshots/` folder.
- `docs/` shrank from 12 MB to 136 KB: the eight `pr*-screenshots`
  folders, `docs/screenshots`, `docs/parity`, `docs/superpowers`, and
  the old planning/parity notes (PARITY-REMAINING, DASHBOARD_PROVIDER_
  PARITY, keirouter port plan + screenshots, codex-plan-order RFC,
  provider-limits plan, smart-combo plan, Telegram release notes,
  Antigravity stutter note, jailbreak research note) are gone. Kept:
  OPENWRT, BUILD_DASHBOARD, CODEX_STT, CUSTOM_JSON_API,
  provider-preferences, specs/, logo.svg.
- Root narrative documents of the old project: `COMPARISON.md`,
  `ROADMAP.md`, `CLAUDE.md` (AGENTS.md remains the guide). Dangling
  ROADMAP references in ARCHITECTURE.md and docs/BUILD_DASHBOARD.md
  now point at TECHNICAL_DEBT.md.

`version.json` — the manifest `9router-go update` polls — still
advertised the old project's releases (1.9.17, upstream download URL).
It now describes 9router-next 1.0.0 and points at this repository's
releases.

The sitegen wiki tests were updated to the new documentation policy:
the provider-count check reads the new page's "N+ provider" form, the
mention baseline records the accepted 141 (the Providers page is a
guide now; the dashboard is the catalog), the home-link check covers
the whole home page instead of the removed comparison section, and
wiki/team.md gained the generator's "Not listed" note for the
`imgbot[bot]` account. Full sitegen suite passes; `go build ./...`
passes.
