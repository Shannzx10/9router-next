/**
 * Developer API page: scoped 9rd_ token management (create once, reveal, list,
 * revoke), documentation reference, and the real `/api/developer/v1` surface
 * authenticated by those tokens rather than a dashboard session or an inference
 * API key.
 */
import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'
import { startDashboard, type Dashboard } from './harness'

const PORT = 21038
const SLOW = 60_000
let app: Dashboard
let page: Page
let automationToken = ''
let readOnlyToken = ''

beforeAll(async () => {
  app = await startDashboard(PORT)
  page = app.page
  await page.request.put(`${app.baseURL}/api/settings`, {
    data: { navVisibility: { hidden: [], order: [] } },
  })
}, 120_000)

afterAll(async () => {
  await app.stop()
})

async function openDeveloperPage(): Promise<void> {
  await page.goto(`${app.baseURL}/dashboard/developer`, { waitUntil: 'domcontentloaded', timeout: SLOW })
  await page.getByRole('heading', { name: 'Developer API' }).waitFor({ state: 'visible', timeout: SLOW })
}

async function createTokenViaUI(name: string, uncheckScopes: string[] = []): Promise<string> {
  await page.getByRole('button', { name: 'New token' }).click()
  const modal = page.getByRole('dialog', { name: 'Create developer token' })
  await modal.waitFor({ state: 'visible' })
  await modal.locator('#developer-token-name').fill(name)
  for (const label of uncheckScopes) {
    const checkbox = modal.getByLabel(label, { exact: true })
    if (await checkbox.isChecked()) await checkbox.uncheck()
  }
  await modal.getByRole('button', { name: 'Create token' }).click()
  const reveal = page.getByRole('dialog', { name: 'Developer token created' })
  await reveal.waitFor({ state: 'visible', timeout: SLOW })
  const secret = (await reveal.locator('[data-developer-token-secret]').innerText()).trim()
  expect(secret.startsWith('9rd_')).toBe(true)
  await reveal.getByRole('button', { name: 'Done' }).click()
  await reveal.waitFor({ state: 'hidden' })
  return secret
}

describe('developer api page', () => {
  test('shows base URL, token form, docs reference and creates a working scoped token', async () => {
    await page.setViewportSize({ width: 1280, height: 900 })
    await openDeveloperPage()
    // Sidebar entry exists and the base URL matches the gateway origin.
    await page.getByRole('link', { name: 'Developer API' }).waitFor({ state: 'visible' })
    expect(await page.locator('[data-developer-base-url]').inputValue()).toBe(app.baseURL)
    await page.locator('[data-developer-tokens-empty]').waitFor({ state: 'visible' })

    // Copy base URL shows feedback (same icon-in-field control as Endpoint).
    const copyUrl = page.getByRole('button', { name: 'Copy base URL' })
    await copyUrl.click()
    await page.locator('[aria-label="Copy base URL"][data-copied="true"]').waitFor({ state: 'visible' })

    // API reference: expand an endpoint and copy its curl example.
    const docRow = page.locator('[data-endpoint="GET /api/developer/v1/keys"]')
    await docRow.waitFor({ state: 'visible' })
    await docRow.getByRole('button', { name: /GET/ }).first().click()
    await docRow.locator('pre').waitFor({ state: 'visible' })
    const example = await docRow.locator('pre').innerText()
    expect(example).toContain(`${app.baseURL}/api/developer/v1/keys`)
    expect(example).toContain('Authorization: Bearer $9ROUTER_DEV_TOKEN')
    await docRow.getByRole('button', { name: 'Copy GET /api/developer/v1/keys example' }).click()
    await docRow.getByRole('button', { name: 'Copy GET /api/developer/v1/keys example' }).waitFor({ state: 'visible' })

    // Create a token with every scope (default selection).
    await page.getByRole('button', { name: 'New token' }).click()
    const modal = page.getByRole('dialog', { name: 'Create developer token' })
    await modal.waitFor({ state: 'visible' })
    expect(await modal.locator('[data-scope-option]').count()).toBe(6)
    await modal.getByRole('button', { name: 'Cancel' }).click()
    await modal.waitFor({ state: 'hidden' })

    automationToken = await createTokenViaUI('E2E Automation')
    // The token appears in the list by name/prefix, and the secret is gone
    // from the DOM after the reveal dialog closes.
    const row = page.locator('[data-developer-token]', { hasText: 'E2E Automation' })
    await row.waitFor({ state: 'visible' })
    expect(await row.innerText()).toContain('keys:write')
    // The token is masked by default, revealable, hideable, and copyable like
    // API keys on the Endpoint page.
    const tokenValue = row.locator('[data-developer-token-value]')
    expect(await tokenValue.innerText()).toContain('•')
    expect(await tokenValue.innerText()).not.toBe(automationToken)
    expect(await page.locator('body').innerText()).not.toContain(automationToken)
    await row.getByRole('button', { name: 'Show token E2E Automation' }).click()
    await page.waitForFunction(
      (secret) =>
        document.querySelector('[data-developer-token] [data-developer-token-value]')?.textContent?.trim() ===
        secret,
      automationToken,
    )
    expect((await tokenValue.innerText()).trim()).toBe(automationToken)
    await row.getByRole('button', { name: 'Hide token E2E Automation' }).click()
    await row.getByRole('button', { name: 'Show token E2E Automation' }).waitFor({ state: 'visible' })
    expect(await tokenValue.innerText()).toContain('•')
    await row.getByRole('button', { name: 'Copy token E2E Automation' }).click()
    await row.locator('[aria-label="Copy token E2E Automation"][data-copied="true"]').waitFor({ state: 'visible' })

    // The token works on the real Developer API without a dashboard session.
    const auth = { Authorization: `Bearer ${automationToken}` }
    const me = await page.request.get(`${app.baseURL}/api/developer/v1/me`, { headers: auth })
    expect(me.ok()).toBe(true)
    const meBody = (await me.json()) as { name?: string; scopes?: string[] }
    expect(meBody.name).toBe('E2E Automation')
    expect(meBody.scopes).toContain('keys:write')
    expect(meBody.scopes).toContain('policies:write')

    const policyRes = await page.request.post(`${app.baseURL}/api/developer/v1/policies`, {
      headers: auth,
      data: { name: 'E2E SDK Policy', rateLimitRpm: 45 },
    })
    expect(policyRes.ok()).toBe(true)
    const policy = (await policyRes.json()) as { id: string; name: string }
    expect(policy.name).toBe('E2E SDK Policy')

    const keyRes = await page.request.post(`${app.baseURL}/api/developer/v1/keys`, {
      headers: auth,
      data: { name: 'e2e-key', policyId: policy.id },
    })
    expect(keyRes.ok()).toBe(true)
    const createdKey = (await keyRes.json()) as { id: string; key: string; policyId: string }
    expect(createdKey.key.startsWith('sk-')).toBe(true)
    expect(createdKey.policyId).toBe(policy.id)

    // Listing through the Developer API masks the secret.
    const listRes = await page.request.get(`${app.baseURL}/api/developer/v1/keys`, { headers: auth })
    expect(listRes.ok()).toBe(true)
    const listText = await listRes.text()
    expect(listText).toContain(createdKey.id)
    expect(listText).not.toContain(createdKey.key)

    // The minted sk- key is a real inference credential on the gateway.
    const models = await page.request.get(`${app.baseURL}/v1/models`, {
      headers: { Authorization: `Bearer ${createdKey.key}` },
    })
    expect(models.ok()).toBe(true)

    // Refresh: the list persists, the secret does not.
    await page.reload({ waitUntil: 'domcontentloaded' })
    await row.waitFor({ state: 'visible' })
    expect(await page.locator('body').innerText()).not.toContain(automationToken)
  }, 120_000)

  test('enforces scopes and revokes tokens from the list', async () => {
    await openDeveloperPage()
    // Leave only keys:read checked so writes are refused.
    readOnlyToken = await createTokenViaUI('E2E Read Only', [
      'Manage API keys',
      'Read policies',
      'Manage policies',
      'Read combos',
      'Manage combos',
    ])
    const auth = { Authorization: `Bearer ${readOnlyToken}` }
    const list = await page.request.get(`${app.baseURL}/api/developer/v1/keys`, { headers: auth })
    expect(list.ok()).toBe(true)
    const denied = await page.request.post(`${app.baseURL}/api/developer/v1/keys`, {
      headers: auth,
      data: { name: 'should-fail' },
    })
    expect(denied.status()).toBe(403)
    expect(await denied.text()).toContain('insufficient_scope')

    // An inference API key is not a developer token.
    const bad = await page.request.get(`${app.baseURL}/api/developer/v1/me`, {
      headers: { Authorization: 'Bearer sk-not-a-developer-token' },
    })
    expect(bad.status()).toBe(401)

    // Revoke the automation token from the UI and prove it stops working.
    await page.locator('[data-developer-token]', { hasText: 'E2E Automation' }).getByRole('button', { name: 'Revoke E2E Automation' }).click()
    const confirm = page.getByRole('dialog', { name: 'Revoke developer token' })
    await confirm.waitFor({ state: 'visible' })
    await confirm.getByRole('button', { name: 'Revoke token' }).click()
    await confirm.waitFor({ state: 'hidden' })
    await page.locator('[data-developer-token]', { hasText: 'E2E Automation' }).waitFor({ state: 'hidden' })
    const revoked = await page.request.get(`${app.baseURL}/api/developer/v1/me`, {
      headers: { Authorization: `Bearer ${automationToken}` },
    })
    expect(revoked.status()).toBe(401)

    // Mobile layout stays within the viewport and the token form is reachable.
    await page.setViewportSize({ width: 390, height: 844 })
    await openDeveloperPage()
    await page.getByRole('button', { name: 'New token' }).waitFor({ state: 'visible' })
    await page.locator('[data-developer-base-url]').waitFor({ state: 'visible' })
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
    expect(overflow).toBeLessThanOrEqual(1)
  }, 120_000)
})
