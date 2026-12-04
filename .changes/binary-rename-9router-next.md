### Changed

- **The binary, CLI, service, and release assets are now `9router-next`.** The
  product has been called 9router-next since v1.0.0, but the executable still
  carried the upstream name: `9router-go update`, `9router-go-<os>-<arch>`
  assets, `9router-go.service`, and the OpenWrt package. Everything
  user-facing now uses the product name: `9router-next update`, installer
  paths, self-update target and User-Agent, systemd/OpenRC/runit/launchd unit
  names, cron/autostart entries, Docker entrypoint, tray asset, and the
  `9router-next` + `luci-app-9router-next` OpenWrt packages. The Go module path
  (`9router/proxy`) and the upstream Skills catalog (`luqman-v1/9router-go`)
  stay as they are: the first is internal, the second is upstream content.
