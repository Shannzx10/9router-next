### Changed
- **The Skills tab now serves skill content from this repository.** The
  featured-card raw URLs, the ``blob`` links and the paste-this-to-your-AI
  banner previously pointed at the maintenance upstream this project forked
  from (`luqman-v1/9router-go`); repointing them at
  `Shannzx10/9router-next` also turns the local `skills/` folder into the
  live source of that content, so the deletion staged for it in the repo
  sweep was reverted. The capability SKILL.md cross-references and the
  skills README table were repointed the same way, the README's "Dashboard"
  link and the web-fetch example URL now point at `https://kurouter.tech`,
  and product-name mentions in the skill bodies read `9router-next`.
  `NINEROUTER_URL`/`NINEROUTER_KEY` are unchanged: they are self-consistent
  instructions, and renaming them would break existing users for nothing.
- **SkillsView guards.** `SkillsView.test.ts` pins the repo constant (and
  fails it if the maintenance upstream comes back), and a new
  `web/e2e/skillsRepoLinks.test.ts` drives the real dashboard in Chromium
  (§6.H): the banner and every card URL must resolve under this repo, the
  page must carry no `luqman-v1`/`9router-go` text, and the Copy prompt
  button must put this repo's entry SKILL.md URL on the clipboard.
- **AGENTS.md is environment-neutral.** The upstream-parity protocol and
  the codebase-mapping table referenced the previous maintainer's absolute
  macOS checkout path; the guidelines now refer to an on-demand
  `../9router` clone made beside this repo (`git clone
  https://github.com/decolua/9router ../9router`). Every `rtk`-prefixed
  command in the verification recipes and cheat-sheet is plain `git`/`go`
  now — that wrapper is not part of this project.
- **ARCHITECTURE.md version claims corrected.** The header asserted
  "Current Go release: v1.9.9" while `VERSION` and `version.json` both say
  **1.0.0** (the first release carrying the 9router-next name). The
  version section now states the current release from those two sources,
  records the inherited v0.5.85 baseline/partial v0.5.86 parity as
  changelog history rather than a live claim, and notes that subsystem
  fixtures carry their own upstream snapshots (the thinking-levels fixture
  records v0.5.109).
- **`.gitignore`: the `.ds-token` entry is gone.** Its comment named
  `scripts/deepseek-web-live.sh`, whose deletion (see the repo-cleanup
  fragment) left no producer or reader for that file anywhere in the tree.
