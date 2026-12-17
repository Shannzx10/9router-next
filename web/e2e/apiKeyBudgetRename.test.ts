/**
 * Rename, budget read and quota reset on an API key.
 *
 * These three verbs came back once the backend grew their contracts
 * (PUT /api/keys/{id}, GET /api/keys/{id}/budget,
 * POST /api/keys/{id}/reset-quota). Each assertion is the observable result
 * an operator sees: the card carries the new name after saving, the expanded
 * detail shows spent against the policy's ceilings, and accepting the reset
 * confirmation reports the reset — a helper-level test would pass with the
 * buttons wired to nothing.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'

import { keyCard, openKeyMenu, startDashboard, type Dashboard } from './harness'

const SLOW = 60_000

let app: Dashboard
let page: Dashboard['page']

beforeAll(async () => {
  app = await startDashboard(20541)
  page = app.page
}, SLOW)

afterAll(async () => {
  await app?.stop()
})

/** Seeds a quota+budget policy and a key under it, through the dashboard API. */
async function seedKey(name: string): Promise<void> {
  await page.evaluate(async (keyName) => {
    const policyRes = await fetch('/api/policies', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        name: `E2E Policy`,
        description: '',
        rateLimitRpm: 0,
        rateLimitRph: 0,
        rateLimitRpd: 0,
        rateLimitTpm: 0,
        rateLimitConcurrency: 0,
        queueTimeoutMs: 0,
        tokenQuota: 250_000,
        contextLimit: 0,
        limitMicros: 10_000_000,
        limitTokens: 1_000_000,
        budgetPeriod: 'monthly',
        alertPct: 80,
        hardCutoff: true,
        expiryDays: 0,
        modelAccess: [],
      }),
    })
    if (!policyRes.ok) throw new Error(`policy create: ${policyRes.status}`)
    const policy = await policyRes.json()
    const keyRes = await fetch('/api/keys', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name: keyName, policyId: policy.id }),
    })
    if (!keyRes.ok) throw new Error(`key create: ${keyRes.status}`)
  }, name)
  await page.reload()
  await keyCard(page, name).waitFor()
}

describe('api key rename, budget and quota reset', () => {
  test('renaming in the edit dialog renames the card', async () => {
    await seedKey('E2E Rename Before')

    await openKeyMenu(page, 'E2E Rename Before')
    await page.getByRole('menuitem', { name: 'Edit key' }).click()
    await page.locator('#edit-key-name').fill('E2E Rename After')
    await page.getByRole('button', { name: 'Save', exact: true }).click()

    await keyCard(page, 'E2E Rename After').waitFor()
    expect(await keyCard(page, 'E2E Rename Before').count()).toBe(0)
  }, SLOW)

  // A Svelte 5 fine-grained reactivity regression this suite caught in the
  // wild: the expander read {@const expanded} AFTER toggling, which compiles
  // to a lazily-evaluated derived — so on expand it read the post-toggle
  // true, short-circuited, and never issued the /api/policies + budget
  // reads. The card stayed frozen on "Limits | Loading…" while the backend
  // answered the budget contract fine (200, armed:true). The expanded card
  // now shows the spent-vs-ceiling rows and the reset verb — and the
  // assertions below are the fail-on-base evidence: they time out on any
  // binary built before the fix.
  test('expanded detail shows spent vs ceiling and resets the quota', async () => {
    await seedKey('E2E Budget Key')
    const card = keyCard(page, 'E2E Budget Key')

    // The card header is the expand toggle.
    // The detail renders twice in the DOM (inline panel + phone sheet,
    // one hidden by CSS); the inline instance is first on desktop.
    await card.getByRole('button', { name: /E2E Budget Key/ }).first().click()

    await card.getByText('Quota & budget').first().waitFor()
    // Period cost and lifetime quota, each spent against its own ceiling.
    await card.getByText('$0.00 / $10.00').first().waitFor()
    await card.getByText('0 / 250K tok').first().waitFor()

    // The confirmation is the shared in-app ConfirmModal now.
    await card.getByRole('button', { name: 'Reset quota for E2E Budget Key' }).first().click()
    await page.getByRole('dialog').getByRole('button', { name: 'Reset', exact: true }).click()
    await page.getByText(/Quota reset for "E2E Budget Key"/).waitFor()
  }, SLOW)
})
