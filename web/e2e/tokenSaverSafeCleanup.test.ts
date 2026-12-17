/**
 * Safe whitespace cleanup: the dashboard toggle for the lossless formatting
 * stage (blank-line merge + trailing-whitespace strip + duplicate system
 * message drop, fenced code untouched).
 *
 * The fold's arithmetic is unit-tested in internal/tokensaver and the stage is
 * driven end to end in internal/integration. What this e2e adds is the half
 * those gates cannot see: the operator flips the switch, saves, reloads, and
 * the API hands the same boolean back.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'

import { startDashboard, waitAttribute, type Dashboard } from './harness'

const PORT = 21006
const SLOW = 60_000

let app: Dashboard
let page: Page

function cleanupSwitch(page: Page) {
  return page.getByRole('switch', { name: 'Safe whitespace cleanup' })
}

beforeAll(async () => {
  app = await startDashboard(PORT)
  page = app.page
}, SLOW)

afterAll(async () => {
  await app.stop()
})

describe('safe whitespace cleanup toggle', () => {
  test(
    'starts off, saves on, and shows on again after a reload',
    async () => {
      await page.goto(`${app.baseURL}/dashboard/token-saver`)
      await cleanupSwitch(page).waitFor()
      expect(await cleanupSwitch(page).getAttribute('aria-checked')).toBe('false')

      // The switch follows the saved value, not an optimistic one: poll past
      // the settings write and past the post-reload initial fetch.
      await cleanupSwitch(page).click()
      await waitAttribute(cleanupSwitch(page), 'aria-checked', 'true')

      await page.reload()
      await page.goto(`${app.baseURL}/dashboard/token-saver`)
      await cleanupSwitch(page).waitFor()
      await waitAttribute(cleanupSwitch(page), 'aria-checked', 'true')
    },
    SLOW,
  )
})
