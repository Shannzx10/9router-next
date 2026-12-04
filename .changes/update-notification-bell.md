### Changed

- **Update availability now lives in the header notification bell, not the
  sidebar.** The green card under the brand duplicated the same fact in the
  navigation column; the update check now publishes an `AppNotification` with
  an "Update now" action that opens the existing `UpdateModal`. The sidebar is
  navigation-only again, and the update warning sits beside every other
  actionable notification. The notification id includes the latest version, so
  a new release reappears even after the previous one was dismissed.
