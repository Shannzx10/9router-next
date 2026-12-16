/**
 * Per-key token stock: the operator-entered Input/Output/Cache stock must
 * round-trip through the real dashboard.
 *
 * Hoonify has no usage endpoint, so the bars are a local estimate. The unit
 * tests cover the remaining computation and the amount parsing; this pins
 * the wiring: a Hoonify connection row offers "Set token stock", which
 * opens the Edit Connection modal (stock fields live there, no separate
 * dialog); it accepts shorthand (2M/1M/15M), saving renders the three
 * bars with the
 * estimate caption, and the values survive a reload (server state, not
 * client state).
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'

import { startDashboard, type Dashboard } from './harness'

const PORT = 20514
const PROVIDER_ID = 'hoonify'

let app: Dashboard
let page: Page

beforeAll(async () => {
  app = await startDashboard(PORT)
  page = app.page

  const created = await page.request.post(`${app.baseURL}/api/connections`, {
    data: {
      provider: PROVIDER_ID,
      authType: 'apikey',
      name: 'GLM-5.3',
      apiKey: 'hooni_e2e_fake_key',
      providerSpecificData: { enabledModels: ['zai-org/GLM-5.3'] },
    },
  })
  expect(created.ok()).toBe(true)
}, 90_000)

afterAll(async () => {
  await app?.stop()
})

describe('per-key token stock', () => {
  test('set stock from the row, bars render and survive reload', async () => {
    await page.goto(`${app.baseURL}/dashboard/providers/${PROVIDER_ID}`)

    const setButton = page.getByRole('button', { name: 'Set token stock' })
    await setButton.waitFor({ state: 'visible' })
    await setButton.click()

    await page.getByLabel('Input', { exact: true }).fill('2M')
    await page.getByLabel('Output', { exact: true }).fill('1M')
    await page.getByLabel('Cache', { exact: true }).fill('15M')
    await page.getByRole('button', { name: 'Save' }).click()

    await page.getByText('Estimated from gateway usage').waitFor({ state: 'visible' })
    await expect(
      page.getByRole('progressbar', { name: 'Cache tokens remaining' }).getAttribute('aria-valuenow'),
    ).resolves.toBe('100')

    // Server state: the endpoint reports the stock, and a reload re-renders it.
    const res = await page.request.get(
      `${app.baseURL}/api/connections/token-stock?provider=${PROVIDER_ID}`,
    )
    expect(res.ok()).toBe(true)
    const body = (await res.json()) as {
      stocks: Record<string, { stock: { input: number; output: number; cache: number } }>
    }
    const stocks = Object.values(body.stocks)
    expect(stocks).toHaveLength(1)
    expect(stocks[0].stock).toEqual({ input: 2_000_000, output: 1_000_000, cache: 15_000_000 })

    // The summary card above Connections totals the same stock per model:
    // GLM carries the key's buckets, the other models read as empty.
    await page.getByRole('heading', { name: 'Token stock by model' }).waitFor({ state: 'visible' })
    await expect(
      page
        .getByRole('progressbar', { name: 'GLM-5.3 Cache tokens remaining' })
        .getAttribute('aria-valuenow'),
    ).resolves.toBe('100')
    await page.getByText('No keys yet').first().waitFor({ state: 'visible' })

    await page.reload()
    await page.getByText('Estimated from gateway usage').waitFor({ state: 'visible' })
    // Both the summary card and the key row print the cache total.
    await page.getByText('15M / 15M').first().waitFor({ state: 'visible' })
    await page.getByRole('heading', { name: 'Token stock by model' }).waitFor({ state: 'visible' })
  })

  test('add modal model dropdown selection sticks and re-prefills stock + name', async () => {
    await page.goto(`${app.baseURL}/dashboard/providers/${PROVIDER_ID}`)

    await page.getByRole('button', { name: 'Add', exact: true }).click()
    const modelSelect = page.getByLabel('Model for this key')
    await modelSelect.waitFor({ state: 'visible' })
    // Opened from the GLM tab: GLM preselected with its $10 stock defaults.
    await expect(modelSelect.inputValue()).resolves.toBe('zai-org/GLM-5.3')
    await expect(page.getByLabel('Input', { exact: true }).inputValue()).resolves.toBe('2M')

    await modelSelect.selectOption('Qwen/Qwen3.6-27B')

    // Regression: the open-reset effect tracked the state it seeded, so a
    // selection change re-ran the reset and snapped back to GLM. Poll so a
    // snap-back after the change event is caught, not just the instant value.
    await expect
      .poll(() => modelSelect.inputValue(), { timeout: 3_000 })
      .toBe('Qwen/Qwen3.6-27B')
    await expect(page.getByLabel('Input', { exact: true }).inputValue()).resolves.toBe('4M')
    await expect(page.getByLabel('Output', { exact: true }).inputValue()).resolves.toBe('2M')
    await expect(page.getByLabel('Cache', { exact: true }).inputValue()).resolves.toBe('15M')
    await expect(page.locator('#connName').inputValue()).resolves.toBe('Qwen3.6-27B')
  })
})
