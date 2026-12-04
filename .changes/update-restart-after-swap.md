### Fixed

- **Self-update no longer leaves the new binary on disk while the old process
  keeps running.** `PerformSelfUpdate` renames the running image to `.old` and
  removes it after the swap; on Linux, `os.Executable()` follows `/proc/self/exe`
  and therefore points at that now-deleted name, so `RestartSelf` failed with
  `resolve symlink: lstat ...old: no such file or directory`. The updater now
  remembers the executable path it captured before the swap and restarts from
  it. Verified end to end: a 1.0.0 instance updated from a 1.0.1 fixture,
  checksum matched, the process restarted, and `/api/version` reported 1.0.1.
