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
    const errorLine = page.getByText(/security required/i).first()
    await errorLine.waitFor({ timeout: 15_000 })
    // The sentence wraps instead of truncating: a `truncate` span leaves
    // scrollWidth above clientWidth with the rest behind an ellipsis.
    expect(await errorLine.evaluate((el) => el.scrollWidth <= el.clientWidth + 1)).toBe(true)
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

  // The off-state menu used to carry only Enable; Settings lived exclusively
  // in the on-state menu, so the modal's own knobs were unreachable unless a
  // tunnel was already running. And the modal now opens on ONE section
  // (chosen by the menu that opened it) instead of a three-tab strip.
  test('an off tunnel menu offers Enable and Settings, and the modal shows one section', async () => {
    await page.goto(`${app.baseURL}/dashboard/endpoint`, { waitUntil: 'domcontentloaded' })
    await page.getByRole('button', { name: 'Tunnel actions' }).click()
    const items = page.locator('[role^="menuitem"]')
    expect(await items.filter({ hasText: /Enable/ }).count()).toBe(1)
    expect(await items.filter({ hasText: /Settings/ }).count()).toBe(1)
    await items.filter({ hasText: /Settings/ }).first().click()

    await page.getByRole('heading', { name: 'Tunnel Settings' }).waitFor({ timeout: 15_000 })
    // No tab strip, and no Global-only rows leak into the Cloudflare section.
    expect(await page.getByRole('tab').count()).toBe(0)
    await page.getByText('Cloudflare Tunnel', { exact: true }).waitFor()
    expect(await page.getByText('Dashboard access').count()).toBe(0)
    await page.keyboard.press('Escape')
  }, SLOW)

  // One panel, three shapes: bottom sheet on phones, a centred vertical
  // dialog on tablets, a centred landscape rectangle on desktop.
  test('the settings modal is a sheet on mobile, vertical on tablet, landscape on desktop', async () => {
    const panel = () =>
      page
        .getByRole('heading', { name: 'Tunnel Settings' })
        .locator('xpath=ancestor::div[contains(@class,"rounded")][1]')
    const openFromLocal = async () => {
      await page.getByRole('button', { name: 'Local actions' }).click()
      await page.locator('[role^="menuitem"]').filter({ hasText: /Settings/ }).first().click()
      await page.getByRole('heading', { name: 'Tunnel Settings' }).waitFor({ timeout: 15_000 })
    }
    await page.goto(`${app.baseURL}/dashboard/endpoint`, { waitUntil: 'domcontentloaded' })

    await page.setViewportSize({ width: 390, height: 844 })
    await openFromLocal()
    let box = await panel().boundingBox()
    expect(box).not.toBeNull()
    if (box) {
      expect(Math.round(box.x + box.width)).toBe(390) // full width
      expect(Math.round(box.y + box.height)).toBe(844) // anchored to the bottom
    }
    await page.keyboard.press('Escape')

    await page.setViewportSize({ width: 768, height: 1024 })
    await openFromLocal()
    box = await panel().boundingBox()
    expect(box).not.toBeNull()
    if (box) expect(box.height).toBeGreaterThan(box.width) // portrait
    await page.keyboard.press('Escape')

    await page.setViewportSize({ width: 1440, height: 900 })
    await openFromLocal()
    box = await panel().boundingBox()
    expect(box).not.toBeNull()
    if (box) expect(box.width).toBeGreaterThan(box.height) // landscape
  }, SLOW)
})
