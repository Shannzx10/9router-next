/**
 * Web Fetch & Search page — the shared search/filter bar and the combo route.
 *
 * The six per-kind media pages gained a search box and status pills; the web
 * page, which lists two provider sections plus combos, still had neither. This
 * suite pins both controls in a real browser, plus the redirect that old
 * `/media-providers/combo/:id` bookmarks now receive.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'

import { startDashboard, type Dashboard } from './harness'

const PORT = 20512
const SLOW = 30_000
const PAGE = '/dashboard/media-providers/web'

let app: Dashboard

beforeAll(async () => {
  app = await startDashboard(PORT)
}, SLOW)

afterAll(async () => {
  await app?.stop()
})

describe('web providers search', () => {
  test(
    'one search box narrows both sections and clearing restores them',
    async () => {
      const page = app.page
      await page.goto(`${app.baseURL}${PAGE}`)
      await page.getByRole('heading', { name: /Web Search/i }).first().waitFor()

      const searchCards = page.locator('a[href^="/dashboard/media-providers/webSearch/"]')
      await searchCards.first().waitFor()
      const total = await searchCards.count()
      expect(total).toBeGreaterThan(1)

      const search = page.getByRole('textbox', { name: 'Search providers' })
      await search.fill('searxng')
      await page.waitForFunction(
        ([selector, before]) => document.querySelectorAll(selector as string).length < (before as number),
        ['a[href^="/dashboard/media-providers/webSearch/"]', total] as const,
      )
      const searxng = page.getByRole('link', { name: /SearXNG/i })
      await searxng.waitFor()
      expect(await searxng.isVisible()).toBe(true)

      await page.getByRole('button', { name: 'Clear search' }).click()
      await page.waitForFunction(
        ([selector, before]) => document.querySelectorAll(selector as string).length === (before as number),
        ['a[href^="/dashboard/media-providers/webSearch/"]', total] as const,
      )
    },
    SLOW,
  )

  test(
    'the status pills are present and a value that matches nothing shows the filter empty state',
    async () => {
      const page = app.page
      await page.goto(`${app.baseURL}${PAGE}`)
      await page.getByRole('heading', { name: /Web Search/i }).first().waitFor()

      const group = page.getByRole('group', { name: 'Filter by status' })
      await group.waitFor()
      expect(await group.getByRole('button').count()).toBe(6)

      // A fresh data dir has no connections, so Connected matches no provider.
      await page.getByRole('button', { name: 'Connected', exact: true }).click()
      await page.getByText('No provider matches the filter').first().waitFor()
      await page.getByRole('button', { name: /Clear filters/i }).first().click()

      // Restored: All is selected again and the section renders its grid.
      expect(
        await page.getByRole('button', { name: 'All', exact: true }).getAttribute('aria-pressed'),
      ).toBe('true')
      await page.locator('a[href^="/dashboard/media-providers/webSearch/"]').first().waitFor()
    },
    SLOW,
  )
})

describe('old combo deep link', () => {
  test(
    'a /media-providers/combo/:id URL lands on the web page and says where combos live',
    async () => {
      const page = app.page
      await page.goto(`${app.baseURL}/dashboard/media-providers/combo/old-combo-id`)

      await page.waitForURL(`**${PAGE}`)
      await page
        .getByText('Combos are managed in a dialog on the Web Fetch & Search page.')
        .waitFor()
      await page.getByRole('heading', { name: /Web Search/i }).first().waitFor()
    },
    SLOW,
  )
})
