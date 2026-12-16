/**
 * The Proxy Pools "Deploy Relay" dropdown must render on the design-system
 * surface token, pinned through the real gateway in Chromium (AGENTS.md
 * §6.H: a rendering change is gated by a live-browser test, not by a green
 * type-check).
 *
 * The regression this pins: the dropdown hand-rolled `bg-white
 * dark:bg-zinc-900` — default Tailwind palette classes that ignore the §6.C
 * tokens. The dashboard pins `.dark` unconditionally (lib/theme.ts — every
 * theme family is a dark appearance), so the menu always rendered on cold
 * zinc-900 instead of the active family's surface: visibly off-family on
 * Material You, more so on Sakura and Night Owl. The fix swaps the raw
 * palette for `bg-surface` + `border-border`; this suite asserts the
 * *computed* menu background equals a live probe element carrying
 * `bg-surface`, so any future class edit that reverts to a raw palette
 * value fails here even though the dropdown still opens.
 *
 * The sibling fix in ProviderDetailView (bulk-select checkboxes
 * `border-gray-300` → `border-border`) rides the same token-wiring contract;
 * those checkboxes need `providerConnections.length > 0` and a fresh
 * deployment seeds none, which is why this file pins the always-present
 * dropdown instead.
 */
import { afterAll, beforeAll, describe, expect, test } from 'bun:test'

import { startDashboard, type Dashboard } from './harness'

const PORT = 20552

let app: Dashboard
let page: ReturnType<Dashboard['page']>

beforeAll(async () => {
  app = await startDashboard(PORT, { login: true })
  page = app.page
})

afterAll(async () => {
  await app.stop()
})

describe('proxy-pools Deploy Relay menu renders on the surface token', () => {
  test('menu background matches a live bg-surface probe', async () => {
    await page.goto(`${app.baseURL}/dashboard/proxy-pools`)
    await page.waitForTimeout(900)
    await page.locator('button:has-text("Deploy Relay")').first().click()

    const menu = page.locator('div.z-50.rounded-xl').first()
    await menu.waitFor({ state: 'visible', timeout: 5_000 })

    const menuBg = await menu.evaluate((el) => getComputedStyle(el).backgroundColor)
    const surfaceBg = await page.evaluate(() => {
      const probe = document.createElement('div')
      probe.className = 'bg-surface'
      document.body.appendChild(probe)
      const value = getComputedStyle(probe).backgroundColor
      probe.remove()
      return value
    })

    expect(menuBg).toBe(surfaceBg)
  })
})
