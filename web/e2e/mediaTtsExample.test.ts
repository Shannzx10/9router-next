/**
 * TTS provider detail — the language picker.
 *
 * The picker used to be a page-local overlay. It is a shared `Modal` now, so it
 * has to behave like every other dialog: named for a screen reader and closed
 * by Escape without navigating away. Only a browser can assert that.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'

import { startDashboard, type Dashboard } from './harness'

const PORT = 20513
const SLOW = 30_000

let app: Dashboard

beforeAll(async () => {
  app = await startDashboard(PORT)
}, SLOW)

afterAll(async () => {
  await app?.stop()
})

describe('tts example card', () => {
  test(
    'the language picker opens as a named dialog and Escape closes only it',
    async () => {
      const page = app.page
      await page.goto(`${app.baseURL}/dashboard/media-providers/tts/edge-tts`)

      await page.getByRole('heading', { name: 'Example', exact: true }).waitFor()
      // The example speaks the gateway's own speech endpoint, not a provider URL.
      const endpoint = page.getByText('/v1/audio/speech')
      await endpoint.first().waitFor()

      await page.getByRole('button', { name: 'Select language' }).click()
      const dialog = page.getByRole('dialog', { name: 'Select Language' })
      await dialog.waitFor()
      expect(await dialog.getAttribute('aria-modal')).toBe('true')

      await page.keyboard.press('Escape')
      await dialog.waitFor({ state: 'hidden' })

      // Still on the detail page: closing a dialog is not a navigation.
      await page.getByRole('heading', { name: 'Example', exact: true }).waitFor()
      expect(new URL(page.url()).pathname).toBe('/dashboard/media-providers/tts/edge-tts')
    },
    SLOW,
  )
})
