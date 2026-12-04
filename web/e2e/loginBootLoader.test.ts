/**
 * Regression: an unauthenticated boot showed the ribbon loader forever.
 *
 * `isLoading` starts true and `loadData()` is what clears it, but `loadData()`
 * only runs after a session exists. With requireLogin on, `checkAuth()` sent
 * the operator to `/login` while the global loader stayed active on top of the
 * form, so the only visible thing was an animation that never ended.
 */
import { afterAll, beforeAll, expect, test } from 'bun:test'
import { startDashboard, type Dashboard } from './harness'

let app: Dashboard

beforeAll(async () => {
  app = await startDashboard(20549, { login: false })
}, 60_000)

afterAll(async () => {
  await app.stop()
})

test('unauthenticated boot reveals the login form', async () => {
  // Force the state the operator's instance is in: login required, no session.
  await app.page.route('**/api/settings/require-login', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ requireLogin: true, authenticated: false, tunnelDashboardAccess: false }),
    }),
  )
  await app.page.reload()

  // The loader fades and unmounts only when both auth checking and the data
  // load are inactive. Waiting for the form to render is not enough — a stuck
  // loader is an overlay on top of it — so require the overlay to be gone.
  await app.page.locator('#login-password').waitFor({ state: 'visible', timeout: 10_000 })
  await app.page.getByRole('status', { name: 'Loading' }).waitFor({ state: 'hidden', timeout: 10_000 })
  expect(new URL(app.page.url()).pathname).toBe('/login')
})
