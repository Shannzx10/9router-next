### Fixed

- **Update, install, and release links now point at `9router-next`.** The
  self-updater already polled this repository's manifest, but `install.sh`,
  `install.ps1`, `install-noavx.sh`, the release and Telegram helpers, the issue
  templates, and the OpenWrt feed docs still named `luqman-v1/9router-go` — so a
  fresh install fetched a repository that is not this edition, and the updater's
  GitHub Releases fallback had no release to resolve assets or a digest against.
  The updater's built-in version default is now `1.0.0`, matching `VERSION`.
