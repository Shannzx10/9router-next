/**
 * Combo Member Attempt Cap (#1518): the dashboard control for the setting the
 * combo fallback loops read.
 *
 * The e2e gate exists because the value has to survive the round trip an
 * operator actually performs: type it, save, reload, and the field still shows
 * it. A unit test on the resolver proves the arithmetic and nothing about
 * whether the control is wired to the API at all.
 */
import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'
import { startDashboard, type Dashboard } from './harness'

const PORT = 20471
const SLOW = 60_000
let app: Dashboard
let page: Page

function capInput(page: Page) {
  return page.locator('#combo-member-cap')
}

function settingsGet(page: Page) {
  return (r: { url(): string; request(): { method(): string }; ok(): boolean }) =>
    r.url().includes('/api/settings') && r.request().method() === 'GET' && r.ok()
}

/** Wait for the settings view to finish loading the seeded value. */
async function openSettings(page: Page, expectValue: string): Promise<void> {
  const nav = page.getByRole('link', { name: /Settings/ })
  if ((await nav.count()) > 0) await nav.click()
  await capInput(page).waitFor()
  await page.waitForFunction(
    (v) => (document.querySelector('#combo-member-cap') as HTMLInputElement | null)?.value === v,
    expectValue,
  )
}

/** Reload, wait for the settings view and return what the API persisted. */
async function reloadSettings(page: Page): Promise<Record<string, unknown>> {
  const loaded = page.waitForResponse(settingsGet(page))
  await page.reload()
  await loaded
  await capInput(page).waitFor()
  const res = await page.request.get(`${app.baseURL}/api/settings`)
  if (!res.ok()) throw new Error(`read settings failed: ${res.status()} ${await res.text()}`)
  return (await res.json()) as Record<string, unknown>
}

beforeAll(async () => {
  app = await startDashboard(PORT)
  page = app.page
  // Seed a non-default value so the test can tell when loadSettings has
  // applied before it types: filling while the initial GET is still in
  // flight lets the response overwrite the typed value back to 0.
  const seeded = await page.request.put(`${app.baseURL}/api/settings`, {
    data: { comboMemberAttemptCap: 7 },
  })
  if (!seeded.ok()) throw new Error(`seed settings failed: ${seeded.status()} ${await seeded.text()}`)
}, SLOW)

afterAll(async () => {
  await app.stop()
})

describe('combo member attempt cap', () => {
  test(
    'saves the value and shows it again after a reload',
    async () => {
      await openSettings(page, '7')
      await capInput(page).fill('4')
      // Wait for the write: reloading first would abort the in-flight PUT
      // and the reload would read the old value back.
      await Promise.all([
        page.waitForResponse(
          (r) => r.url().includes('/api/settings') && r.request().method() === 'PUT' && r.ok(),
        ),
        page.getByRole('button', { name: /Save/ }).first().click(),
      ])
      // The value comes from the API, not from the field it was typed into:
      // a reload drops every piece of client state.
      const body = await reloadSettings(page)
      expect(body.comboMemberAttemptCap).toBe(4)
      await page.waitForFunction(
        () => (document.querySelector('#combo-member-cap') as HTMLInputElement | null)?.value === '4',
      )
      expect(await capInput(page).inputValue()).toBe('4')
    },
    SLOW,
  )
  test(
    'disabling with 0 is stored as off rather than dropped',
    async () => {
      await openSettings(page, '4')
      await capInput(page).fill('0')
      await Promise.all([
        page.waitForResponse(
          (r) => r.url().includes('/api/settings') && r.request().method() === 'PUT' && r.ok(),
        ),
        page.getByRole('button', { name: /Save/ }).first().click(),
      ])
      const body = await reloadSettings(page)
      expect(body.comboMemberAttemptCap).toBe(0)
      await capInput(page).waitFor()
      expect(await capInput(page).inputValue()).toBe('0')
    },
    SLOW,
  )
})
