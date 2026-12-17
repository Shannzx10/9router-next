/**
 * Prompt injection variants keep their identity separate from their label.
 *
 * The variant `name` is the model id a client asks for; the optional display
 * label is only for the list. The dashboard used to spread the entry fields
 * after `{ name, model }`, so an empty display name sent `name: null` and the
 * API rejected the save with "Variant needs a custom name". A filled label was
 * worse: it silently renamed the variant to the label. This drives the live
 * form and checks both values after the round-trip.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'

import { startDashboard, type Dashboard } from './harness'

const SLOW = 60_000

let app: Dashboard
let page: Dashboard['page']

beforeAll(async () => {
  app = await startDashboard(20533)
  page = app.page
  // The backing-model field is a picker trigger now (the shared
  // ModelPickerModal), so it needs a connection to list a model from.
  const conn = await page.request.post(`${app.baseURL}/api/connections`, {
    data: { provider: 'openai', name: 'pi-e2e', apiKey: 'sk-fake', authType: 'apikey', isActive: 1 },
  })
  expect(conn.ok()).toBe(true)
}, SLOW)

afterAll(async () => {
  await app?.stop()
})

describe('prompt injection variant identity', () => {
  beforeAll(async () => {
    await page.goto(`${app.baseURL}/dashboard/prompt-injection`)
    await page.getByRole('button', { name: 'New variant' }).waitFor({ timeout: 30_000 })
  }, SLOW)

  test('a label travels as label, not as the variant name', async () => {
    await page.getByRole('button', { name: 'New variant' }).click()
    await page.locator('#pi-variant-name').fill('e2e-variant')
    // The backing model is chosen through the shared picker now: the pill's
    // accessible name is the catalog's human name, its value attribute is
    // the wire id the variant stores.
    await page.getByRole('button', { name: /Backing/ }).click()
    const search = page.getByLabel('Search models')
    await search.waitFor()
    await search.fill('gpt-4o-mini')
    await page.getByRole('button', { name: 'GPT-4o Mini' }).click()
    await page.locator('.fixed.inset-0 textarea').fill('Answer in three sentences.')
    await page.locator('.fixed.inset-0 input[placeholder^="Label shown"]').fill('E2E label')
    await page.getByRole('button', { name: 'Create', exact: true }).click()

    // The list renders the display label, so a row carrying it proves the save
    // reached the API and came back.
    await page.getByText('E2E label', { exact: true }).waitFor()

    // The identity is still the requested model id — the contract a client's
    // `model: "e2e-variant"` request resolves through.
    const stored = await page.evaluate(async () => {
      const doc = (await (await fetch('/api/prompt-injection')).json()) as {
        variants: Record<string, { name: string | null; model: string }>
      }
      return doc.variants['e2e-variant'] ?? null
    })
    expect(stored?.name).toBe('E2E label')
    expect(stored?.model).toBe('openai/gpt-4o-mini')
  }, SLOW)

  test('the editor reopens with the identity and the label separated', async () => {
    await page.getByRole('button', { name: 'Edit E2E label' }).click()
    expect(await page.locator('#pi-variant-name').inputValue()).toBe('e2e-variant')
    expect(await page.locator('.fixed.inset-0 input[placeholder^="Label shown"]').inputValue()).toBe('E2E label')
    await page.getByRole('button', { name: 'Cancel' }).click()
  }, SLOW)

  test('deleting the variant clears the row', async () => {
    await page.getByRole('button', { name: 'Delete E2E label' }).click()
    await page
      .locator('.fixed.inset-0')
      .getByRole('button', { name: 'Delete', exact: true })
      .click()
    await page.getByText('E2E label', { exact: true }).waitFor({ state: 'detached' })
  }, SLOW)
})
