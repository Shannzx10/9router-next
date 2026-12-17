/**
 * The Endpoint page is one stacked column at every width.
 *
 * It used to be a two-column arrangement on `xl` (connections in a 370px
 * rail, API keys beside it), which left a tall empty area under the shorter
 * column on a desktop viewport while tablet and mobile filled their space.
 * The layout is now a single column everywhere: API Keys sits BELOW the API
 * Endpoint card, sharing its left edge.
 *
 * That is exactly the kind of contract only a live browser can see: the
 * classes could be right while another wrapper still forces a row, and
 * `tsc`/`vite build`/`go test` all stay green either way. The assertion is
 * geometric on the rendered page: same x, larger y.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'

import { startDashboard, waitAttribute, type Dashboard } from './harness'

const PORT = 21013
const SLOW = 60_000

let app: Dashboard
let page: Page

beforeAll(async () => {
  app = await startDashboard(PORT)
  page = app.page
  await page.setViewportSize({ width: 1440, height: 900 })
}, SLOW)

afterAll(async () => {
  await app.stop()
})

describe('endpoint page composition', () => {
  test('desktop stacks API Keys below API Endpoint in one column', async () => {
    await page.goto(`${app.baseURL}/dashboard/endpoint`, { waitUntil: 'domcontentloaded' })
    const endpointHeading = page.getByRole('heading', { name: 'API Endpoint' })
    const keysHeading = page.getByRole('heading', { name: 'API Keys' })
    await endpointHeading.waitFor({ timeout: 15_000 })
    await keysHeading.waitFor({ timeout: 15_000 })
    const endpointBox = await endpointHeading.boundingBox()
    const keysBox = await keysHeading.boundingBox()
    expect(endpointBox).not.toBeNull()
    expect(keysBox).not.toBeNull()
    if (!endpointBox || !keysBox) return

    // Stacked, not side by side: the keys heading starts below the endpoint
    // one, and both live in the same column.
    expect(keysBox.y).toBeGreaterThan(endpointBox.y)
    expect(Math.abs(keysBox.x - endpointBox.x)).toBeLessThanOrEqual(2)
  }, SLOW)

  // The two tunnel rows are controls, not decoration: pressing Enable must
  // produce an answer (a request and its error text, or a connection), never
  // a silent dead click. On a fresh gateway the answer is a security guard,
  // and it has to be the guard's sentence the operator sees.
  test('tunnel Enable surfaces the gateway answer on the card', async () => {
    await page.goto(`${app.baseURL}/dashboard/endpoint`, { waitUntil: 'domcontentloaded' })
    await page.getByRole('button', { name: 'Tunnel actions' }).click()
    await page.locator('[role^="menuitem"]').filter({ hasText: /Enable/ }).first().click()
    await page
      .getByText(/security required/i)
      .first()
      .waitFor({ timeout: 15_000 })
  }, SLOW)

  test('tailscale Enable surfaces its guard on the card', async () => {
    await page.goto(`${app.baseURL}/dashboard/endpoint`, { waitUntil: 'domcontentloaded' })
    await page.getByRole('button', { name: 'Tailscale actions' }).click()
    await page.locator('[role^="menuitem"]').filter({ hasText: /Enable/ }).first().click()
    await page
      .getByText(/security required/i)
      .first()
      .waitFor({ timeout: 15_000 })
  }, SLOW)

  // The tunnel guard tells the operator to enable "Require API key", which
  // used to exist nowhere in the UI (the notice that could flip it only
  // appears once a tunnel is already on). The switch now lives in the tunnel
  // settings modal's Global tab, and this pins that it is reachable from the
  // endpoint page and round-trips through the settings API.
  test('the require-API-key switch the tunnel guard points to is reachable', async () => {
    await page.goto(`${app.baseURL}/dashboard/endpoint`, { waitUntil: 'domcontentloaded' })
    await page.getByRole('button', { name: 'Local actions' }).click()
    await page.locator('[role^="menuitem"]').filter({ hasText: /Settings/ }).first().click()

    const sw = page.getByRole('switch', { name: 'Require API key' })
    await sw.waitFor({ timeout: 15_000 })
    const before = (await sw.getAttribute('aria-checked')) ?? 'false'
    const flip = async () => {
      await Promise.all([
        page.waitForResponse(
          (r) => r.url().includes('/api/settings') && r.request().method() === 'PUT' && r.ok(),
        ),
        sw.click(),
      ])
    }
    await flip()
    await waitAttribute(sw, 'aria-checked', before === 'true' ? 'false' : 'true')
    await flip()
    await waitAttribute(sw, 'aria-checked', before)
  }, SLOW)
})
