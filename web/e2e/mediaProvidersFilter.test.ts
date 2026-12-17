/**
 * Media providers index — search and status filter.
 *
 * The media kind pages used to render a bare provider grid with no way to
 * narrow it, so an operator with 100+ catalogued providers had to scroll. This
 * suite boots the real gateway and pins the two controls that now sit above the
 * grid: the search box and the status pills. Both are user-visible behaviour a
 * unit test can only assert in the source, never in the browser.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'

import { startDashboard, type Dashboard } from './harness'

const PORT = 20499
const SLOW = 30_000
const KIND_PATH = '/dashboard/media-providers/image'
const CARD = 'a[href^="/dashboard/media-providers/image/"]'

let app: Dashboard

beforeAll(async () => {
  app = await startDashboard(PORT)
}, SLOW)

afterAll(async () => {
  await app?.stop()
})

describe('media providers index filters', () => {
  test(
    'search narrows the provider grid and clearing restores it',
    async () => {
      const page = app.page
      await page.goto(`${app.baseURL}${KIND_PATH}`)
      await page.getByRole('heading', { name: /Text to Image Models & Providers/i }).waitFor()

      const cards = page.locator(CARD)
      await cards.first().waitFor()
      const total = await cards.count()
      expect(total).toBeGreaterThan(1)

      const search = page.getByRole('textbox', { name: 'Search providers' })
      await search.fill('stability')

      await page.waitForFunction(
        ([selector, before]) => document.querySelectorAll(selector as string).length < (before as number),
        [CARD, total] as const,
      )

      // The provider whose name matches is still reachable, unchanged.
      const stability = page.getByRole('link', { name: /Stability AI/i })
      await stability.waitFor()
      expect(await stability.isVisible()).toBe(true)

      await page.getByRole('button', { name: 'Clear search' }).click()
      await page.waitForFunction(
        ([selector, before]) => document.querySelectorAll(selector as string).length === (before as number),
        [CARD, total] as const,
      )
    },
    SLOW,
  )

  test(
    'a status filter with no matching provider shows the empty state, and Clear filters restores the grid',
    async () => {
      const page = app.page
      const cards = page.locator(CARD)
      const total = await cards.count()

      await page.getByRole('button', { name: 'Connected', exact: true }).click()
      await page.getByText('No provider matches the filter').waitFor()
      expect(await cards.count()).toBe(0)

      await page.getByRole('button', { name: /Clear filters/i }).click()
      await page.waitForFunction(
        ([selector, before]) => document.querySelectorAll(selector as string).length === (before as number),
        [CARD, total] as const,
      )
    },
    SLOW,
  )
})

describe('media provider detail sections', () => {
  test(
    'renders the connections panel, the models panel and the example runner',
    async () => {
      const page = app.page
      await page.goto(`${app.baseURL}/dashboard/media-providers/image/stability-ai`)

      await page.getByRole('heading', { name: 'Connections', exact: true }).waitFor()
      await page.getByRole('heading', { name: 'Models', exact: true }).waitFor()
      await page.getByRole('heading', { name: 'Example', exact: true }).waitFor()

      // Round robin is a named switch now; an unnamed one is unusable from a
      // screen reader and unreachable from a role-based test.
      const roundRobin = page.getByRole('switch', { name: 'Round robin' })
      await roundRobin.waitFor()
      expect(await roundRobin.isVisible()).toBe(true)
    },
    SLOW,
  )
})

describe('web search combos', () => {
  test(
    'deleting a combo asks for confirmation in a dialog before removing it',
    async () => {
      const page = app.page
      // Seed one combo through the API the page reads. The name is unique on
      // purpose: the dashboard seeds its own `search-combo`, and reusing that
      // name made this test a race against the seed (UNIQUE constraint → 500
      // whenever the seed landed first).
      const created = await page.evaluate(async () => {
        const res = await fetch('/api/combos', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ name: 'e2e-search-combo', kind: 'webSearch', models: '[]' }),
        })
        return { ok: res.ok, status: res.status, body: await res.text() }
      })
      if (!created.ok) throw new Error(`combo create answered ${created.status}: ${created.body}`)
      expect(created.ok).toBe(true)

      await page.goto(`${app.baseURL}/dashboard/media-providers/web`)
      const comboRow = page.getByRole('button', { name: /e2e-search-combo/i })
      await comboRow.waitFor()
      await comboRow.click()

      await page.getByRole('heading', { name: 'Manage combo' }).waitFor()
      await page.getByRole('button', { name: /Delete/i }).click()

      // A dialog, not window.confirm: window.confirm blocks the page and gives
      // the operator no context, and it cannot be asserted from here at all.
      const confirm = page.getByRole('dialog', { name: 'Delete combo' })
      await confirm.waitFor()
      await confirm.getByRole('button', { name: 'Cancel', exact: true }).click()
      await confirm.waitFor({ state: 'hidden' })

      // Cancelling really cancelled: the combo is still on the page.
      expect(await page.getByRole('button', { name: /e2e-search-combo/i }).count()).toBe(1)
    },
    SLOW,
  )
})
