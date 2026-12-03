# Update channel and site tooling repointed from the old repository

Two inherited defaults still pointed at luqman-v1/9router-go, and both
were live:

- The updater polled the old repository's `version.json`
  (`DefaultUpdateURL`) and releases (`DefaultGitHubRepo`), so
  `9router-go update` would have offered the old project's releases.
  Both now address Shannzx10/9router-next; the running binary confirms
  it — `/api/version` reports latest 1.0.0 with no update pending.
- The site generator defaulted its `-repo` flag (and `defaultRepo`)
  to the old repository, and the team generator hardcoded the old
  owner login and byline. The Pages workflow's roster refresh
  therefore committed the old project's contributor roster into
  `wiki/team.md`. Defaults now name Shannzx10/9router-next and the
  owner card is Shannzx10's; `wiki/team.md` was regenerated from this
  repository's live API (owner only), with the Credits and
  Contributing sections moved into the generator-preserved head so
  refreshes no longer drop them.

Sitegen tests were adjusted where they pinned the old project: link
fixtures use this repository's slug, and the team-page bot check
accepts the generator's "No bot accounts" statement for a roster
whose API reports no bots.
