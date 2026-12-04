### Fixed

- **An unauthenticated boot no longer hangs on the ribbon loader.** `isLoading`
  starts true and `loadData()` clears it, but `loadData()` only runs after a
  session exists; with require-login on, the operator was sent to `/login` while
  the global `AppLoader` stayed active over the form. The login form now holds
  that global loader while it reads `/api/auth/status` and calls `onReady` when
  the form can render; the spinner + `Loading...` that used to live inside
  `LoginView` is gone. The login success handler re-arms `isLoading` so the
  loader still covers the dashboard's own boot fetch. A regression E2E boots
  logged out with login required, forces the unauthenticated state, and requires
  the login form to be visible *and* the loader overlay to be gone; it fails on
  the previous code.
