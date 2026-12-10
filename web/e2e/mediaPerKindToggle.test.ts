/**
 * Media provider index — the card switch is per service.
 *
 * The switch used to write `isActive` on every connection of the provider, so
 * turning a provider off on the Text-to-Image page also silenced chat on the
 * same account. It now writes `providerSpecificData.disabledKinds` for the kind
 * the page is showing, exactly like the detail panel. Only a browser can prove
 * which request the click sends and what the card reads afterwards.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'

import { startDashboard, type Dashboard } from './harness'

const PORT = 20511
const SLOW = 30_000

let app: Dashboard

beforeAll(async () => {
  app = await startDashboard(PORT)
}, SLOW)

afterAll(async () => {
  await app?.stop()
})

describe('media provider card switch', () => {
  test(
    'switching a service off sends disabledKinds for that kind and leaves isActive alone',
    async () => {
      const page = app.page

      // Seed one real connection through the UI the operator uses.
      await page.goto(`${app.baseURL}/dashboard/media-providers/image`)
      const stabilityCard = page.getByRole('link', { name: /Stability AI/i })
      await stabilityCard.waitFor()
      await stabilityCard.click()
      await page.getByRole('heading', { name: 'Connections', exact: true }).waitFor()
      await page.getByRole('button', { name: /Add Connection/i }).click()
      await page.getByRole('heading', { name: 'Add Stability AI Connection' }).waitFor()
      await page.locator('input[placeholder="Enter API key"]').fill('sk-per-kind-e2e')
      await page.locator('input[placeholder="e.g. Primary Account"]').fill('Per Kind')
      await page.getByRole('button', { name: 'Add Connection', exact: true }).click()
      await page.getByText('Per Kind').first().waitFor()

      await page.goto(`${app.baseURL}/dashboard/media-providers/image`)
      // The switch names the service it controls: a provider-wide label here
      // would be the bug this test exists for.
      const offSwitch = page.getByRole('switch', {
        name: 'Disable Stability AI for Text to Image',
      })
      await offSwitch.waitFor()

      const putPromise = page.waitForRequest(
        (req) => req.url().includes('/api/connections/') && req.method() === 'PUT',
      )
      await offSwitch.click()
      const put = await putPromise
      const sent = put.postDataJSON() as Record<string, unknown>
      expect(sent.providerSpecificData).toMatchObject({ disabledKinds: ['image'] })
      // A provider-wide disable would have carried isActive; this must not.
      expect('isActive' in sent).toBe(false)

      const onSwitch = page.getByRole('switch', { name: 'Enable Stability AI for Text to Image' })
      await onSwitch.waitFor()

      const card = page.locator('a[aria-label="Stability AI"]').locator('xpath=ancestor::div[1]')
      await card.getByText('Disabled', { exact: true }).waitFor()

      // The row is still globally active: only this kind was switched off.
      const conns = await page.evaluate(async () => {
        const res = await fetch('/api/connections')
        return res.json() as Promise<Array<Record<string, unknown>>>
      })
      const created = conns.find((c) => c.provider === 'stability-ai')
      if (!created) throw new Error('expected the stability-ai connection to exist')
      expect(created.isActive).toBe(1)
      expect(created.providerSpecificData).toMatchObject({ disabledKinds: ['image'] })

      // Survives a reload — this is persisted state, not a local toggle.
      await page.reload()
      await page.getByRole('switch', { name: 'Enable Stability AI for Text to Image' }).waitFor()
    },
    SLOW,
  )
})
