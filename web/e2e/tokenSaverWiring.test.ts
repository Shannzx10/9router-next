/**
 * Token Saver wiring: the dashboard switches for the two savers that shipped
 * unreachable — context compaction by model budget, and the exact-match
 * response cache that only the semantic cache's switch could arm.
 *
 * The fold itself is unit-tested in internal/tokensaver and driven through the
 * real router in internal/integration. What this e2e adds is the half those
 * gates cannot see: the operator flips each switch, saves, reloads, and the
 * API hands the same boolean back. A control wired to nothing passes every
 * other gate in this repo — which is exactly how the compaction stage shipped.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Locator, Page } from '@playwright/test'

import { startDashboard, waitAttribute, type Dashboard } from './harness'

const PORT = 21007
const SLOW = 60_000

let app: Dashboard
let page: Page

const compactSwitch = (page: Page) =>
  page.getByRole('switch', { name: 'Compact aged tool output' })

const exactCacheSwitch = (page: Page) =>
  page.getByRole('switch', { name: 'Prompt / Response Cache' })

const semanticCacheSwitch = (page: Page) =>
  page.getByRole('switch', { name: 'Semantic cache' })

/**
 * Polls a switch's `aria-checked` until it reaches `want`. Both the post-click
 * re-render and the post-reload initial fetch land asynchronously, so any
 * instant read races them and flakes under load. Polling is spelled out
 * because bun:test has no expect.poll.
 */
async function waitSwitch(sw: () => Locator, want: 'true' | 'false'): Promise<void> {
  const deadline = Date.now() + 15_000
  while (Date.now() < deadline) {
    if ((await sw().getAttribute('aria-checked')) === want) return
    await page.waitForTimeout(100)
  }
  expect(await sw().getAttribute('aria-checked')).toBe(want)
}

async function setSwitch(sw: () => Locator, want: 'true' | 'false'): Promise<void> {
  await sw().click()
  await waitSwitch(sw, want)
}

beforeAll(async () => {
  app = await startDashboard(PORT)
  page = app.page
}, SLOW)

afterAll(async () => {
  await app.stop()
})

describe('token saver wiring toggles', () => {
  test(
    'context compaction starts off, saves on, and shows on again after a reload',
    async () => {
      await page.goto(`${app.baseURL}/dashboard/token-saver`)
      await compactSwitch(page).waitFor()
      expect(await compactSwitch(page).getAttribute('aria-checked')).toBe('false')

      await setSwitch(() => compactSwitch(page), 'true')
      expect(await compactSwitch(page).getAttribute('aria-checked')).toBe('true')

      await page.reload()
      await page.goto(`${app.baseURL}/dashboard/token-saver`)
      await compactSwitch(page).waitFor()
      await waitAttribute(compactSwitch(page), 'aria-checked', 'true')

      await setSwitch(() => compactSwitch(page), 'false')
      expect(await compactSwitch(page).getAttribute('aria-checked')).toBe('false')
    },
    SLOW,
  )

  test(
    'the exact-match cache has its own switch and does not arm the semantic one',
    async () => {
      await page.goto(`${app.baseURL}/dashboard/token-saver`)
      await exactCacheSwitch(page).waitFor()
      expect(await exactCacheSwitch(page).getAttribute('aria-checked')).toBe('false')
      expect(await semanticCacheSwitch(page).getAttribute('aria-checked')).toBe('false')

      await setSwitch(() => exactCacheSwitch(page), 'true')
      expect(await exactCacheSwitch(page).getAttribute('aria-checked')).toBe('true')
      // The semantic switch must stay where it was: the two caches are
      // independent settings, and this is the reachability fix on the surface
      // an operator actually sees.
      expect(await semanticCacheSwitch(page).getAttribute('aria-checked')).toBe('false')

      await page.reload()
      await page.goto(`${app.baseURL}/dashboard/token-saver`)
      await exactCacheSwitch(page).waitFor()
      await waitAttribute(exactCacheSwitch(page), 'aria-checked', 'true')
      expect(await semanticCacheSwitch(page).getAttribute('aria-checked')).toBe('false')
    },
    SLOW,
  )
})