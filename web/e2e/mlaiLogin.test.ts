/**
 * ML AI login flow must stay wired end-to-end in the browser.
 *
 * The provider is OAuth-category with a single "Login with ML AI" action.
 * Clicking it must call the authorize endpoint, show the PKCE authorization
 * URL, and submit the pasted loopback callback URL with the verifier remembered
 * from authorize to /api/oauth/mlai/exchange. The endpoints are intercepted in
 * Chromium (as qoderDeviceOAuth does), so the test stays offline while still
 * exercising the real Svelte modal and form submission.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page, Request } from '@playwright/test'

import { startDashboard, type Dashboard } from './harness'

const PORT = 21021

const AUTHORIZE = {
  url: 'https://code.ml.ai/clients/auth?port=38441&state=st-e2e&challenge=ch-e2e&surface=laptop&label=9router-next',
  authUrl: 'https://code.ml.ai/clients/auth?port=38441&state=st-e2e&challenge=ch-e2e&surface=laptop&label=9router-next',
  state: 'st-e2e',
  codeVerifier: 'verifier-e2e',
  codeChallenge: 'ch-e2e',
  redirectUri: 'http://127.0.0.1:38441/',
}

let app: Dashboard
let page: Page

function interceptLogin(): { exchanges: Request[]; authorizes: Request[] } {
  const exchanges: Request[] = []
  const authorizes: Request[] = []
  const json = (body: unknown) => ({ status: 200, contentType: 'application/json', body: JSON.stringify(body) })
  page.route('**/api/oauth/mlai/authorize', (route) => {
    authorizes.push(route.request())
    return route.fulfill(json(AUTHORIZE))
  })
  page.route('**/api/oauth/mlai/exchange', (route) => {
    exchanges.push(route.request())
    return route.fulfill(json({
      success: true,
      status: 'authorized',
      id: 'mlai-e2e',
      connectionId: 'mlai-e2e',
      provider: 'mlai',
      name: 'ML AI',
      expiresAt: new Date(Date.now() + 12 * 3600_000).toISOString(),
    }))
  })
  return { exchanges, authorizes }
}

beforeAll(async () => {
  app = await startDashboard(PORT)
  page = app.page
  await page.addInitScript(() => {
    window.open = () => null
  })
}, 90_000)

afterAll(async () => {
  await app?.stop()
})

describe('mlai login flow', () => {
  test('provider page exposes the login action without an API key form', async () => {
    const { authorizes, exchanges } = interceptLogin()
    await page.goto(`${app.baseURL}/dashboard/providers/mlai`)
    await page.waitForLoadState('networkidle')

    // The catalog serves mlai as OAuth and the dashboard renders its single model.
    await page.getByText('mlai/mlai-code').first().waitFor({ state: 'visible', timeout: 20_000 })
    const loginButton = page.getByRole('button', { name: /Login with ML AI/i }).first()
    await loginButton.waitFor({ state: 'visible', timeout: 20_000 })
    await loginButton.click()

    expect(authorizes.length).toBe(1)
    const catalog = await page.evaluate(async () => {
      const res = await fetch('/api/providers/catalog')
      return res.json() as Promise<{ sections: { key: string; providers: { id: string; category: string; authModes?: string[] }[] }[] }>
    })
    const mlai = catalog.sections.flatMap((s) => s.providers).find((p) => p.id === 'mlai')
    expect(mlai?.category).toBe('nextOnly')
    expect(mlai?.authModes).toEqual(['oauth'])
    const dialog = page.getByRole('dialog', { name: 'Connect ML AI' })
    await dialog.waitFor({ state: 'visible' })
    const urlInput = dialog.locator('input[readonly]').first()
    expect(await urlInput.inputValue()).toContain('https://code.ml.ai/clients/auth')
    expect(await dialog.getByText('Log in via ML AI, then paste the callback').count()).toBe(1)

    const callback = 'http://127.0.0.1:38441/?code=code-e2e-123&state=st-e2e'
    await dialog.getByPlaceholder(/38441/).fill(callback)
    await dialog.getByRole('button', { name: 'Connect', exact: true }).click()
    await dialog.waitFor({ state: 'hidden' })

    expect(exchanges.length).toBe(1)
    const sent = JSON.parse(exchanges[0].postData() ?? '{}')
    expect(sent.code).toBe(callback)
    expect(sent.codeVerifier).toBe('verifier-e2e')
  }, 60_000)
})


describe('mlai run token usage stats', () => {
  test('renders the estimated budget card and per-connection bars', async () => {
    const created = await page.request.post(`${app.baseURL}/api/connections`, {
      data: {
        provider: 'mlai',
        authType: 'oauth',
        name: 'ML AI Stats E2E',
        apiKey: 'mlrun_e2e_stats',
        data: { apiKey: 'mlrun_e2e_stats', expiresAt: new Date(Date.now() + 6 * 3600_000).toISOString() },
      },
    })
    if (!created.ok()) throw new Error(`seed mlai: ${created.status()} ${await created.text()}`)
    const body = (await created.json()) as { id?: string; connection?: { id?: string } }
    const connId = body.id ?? body.connection?.id ?? ''
    await page.route('**/api/connections/mlai-usage*', (route) =>
      route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          provider: 'mlai',
          limit: 40_000_000,
          connections: [
            {
              id: connId,
              name: 'ML AI Stats E2E',
              isActive: true,
              used: 20_000_000,
              cached: 12_000_000,
              remaining: 20_000_000,
              usedPct: 50,
              runStartedAt: new Date(Date.now() - 6 * 3600_000).toISOString(),
              expiresAt: new Date(Date.now() + 6 * 3600_000).toISOString(),
            },
          ],
        }),
      }),
    )
    await page.goto(`${app.baseURL}/dashboard/providers/mlai`)
    await page.getByRole('heading', { name: 'ML AI run token usage' }).waitFor({ state: 'visible', timeout: 20_000 })
    await page.getByText('1 of 1 active').waitFor({ state: 'visible' })
    await page.getByText('20M / 40M').first().waitFor({ state: 'visible' })
    expect(await page.getByRole('progressbar', { name: 'Estimated ML AI fresh run token budget used across all connections' }).count()).toBe(1)
    await page.getByText('Excludes 12M cached prompt tokens reused from cache.').waitFor({ state: 'visible' })
    await page
      .getByText('ML AI Stats E2E')
      .first()
      .waitFor({ state: 'visible' })
    expect(await page.getByRole('progressbar', { name: 'Estimated ML AI run token usage' }).count()).toBe(1)
    // The generic risk notice shares the info card's layout and only differs in
    // warning colour: same rounded surface, padding, icon tile and text style.
    const risk = page.locator('[data-risk-notice]')
    const info = page.locator('[data-provider-notice]')
    await risk.waitFor({ state: 'visible' })
    await info.waitFor({ state: 'visible' })
    const geometry = await page.evaluate(() => {
      const box = (sel: string) => {
        const card = document.querySelector(sel) as HTMLElement | null
        const glyph = card?.querySelector('.material-symbols-outlined') as HTMLElement | null
        const icon = glyph?.parentElement ?? null
        const text = card?.querySelector('p') as HTMLElement | null
        const cs = card ? getComputedStyle(card) : null
        const ics = icon ? getComputedStyle(icon) : null
        const tcs = text ? getComputedStyle(text) : null
        return {
          radius: cs?.borderRadius,
          padding: cs?.padding,
          iconSize: ics ? `${ics.width}x${ics.height}` : '',
          textSize: tcs?.fontSize,
          textLineHeight: tcs?.lineHeight,
        }
      }
      return { risk: box('[data-risk-notice]'), info: box('[data-provider-notice]') }
    })
    expect(geometry.risk).toEqual(geometry.info)
  }, 60_000)
})
