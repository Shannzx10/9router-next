/**
 * The Policies header at phone width.
 *
 * The description used to be a long sentence squeezed between the section icon
 * and the New Policy button; at 390px it wrapped into a thin ragged column.
 * The copy is one short line now, and the header is a two-row grid beside the
 * icon: title (with New at the far right of that row) and the description
 * directly under it, sharing the title's left edge.
 */
import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'

import { startDashboard, type Dashboard } from './harness'

const PORT = 21020
const SLOW = 60_000
const DESCRIPTION = 'Every key follows one policy: its rate limits, budget and model access.'

let app: Dashboard
let page: Page

beforeAll(async () => {
  app = await startDashboard(PORT)
  page = app.page
}, SLOW)

afterAll(async () => {
  await app.stop()
})

describe('policies header', () => {
  test('description sits under the title, both aligned beside the icon', async () => {
    await page.setViewportSize({ width: 390, height: 844 })
    await page.goto(`${app.baseURL}/dashboard/policies`, { waitUntil: 'domcontentloaded' })
    const main = page.locator('main')
    const title = main.getByRole('heading', { name: 'Policies', exact: true })
    await title.waitFor({ timeout: 15_000 })
    // One copy of the sentence: the two-breakpoint duplicate is gone.
    const desc = main.getByText(DESCRIPTION)
    expect(await desc.count()).toBe(1)
    const newBtn = main.getByRole('button', { name: 'New', exact: true })
    const titleBox = await title.boundingBox()
    const descBox = await desc.boundingBox()
    const btnBox = await newBtn.boundingBox()
    expect(titleBox).not.toBeNull()
    expect(descBox).not.toBeNull()
    expect(btnBox).not.toBeNull()
    if (!titleBox || !descBox || !btnBox) return

    // Same left edge as the title (the icon's column is to their left)...
    expect(Math.abs(descBox.x - titleBox.x)).toBeLessThanOrEqual(2)
    // ...on the row below it...
    expect(descBox.y).toBeGreaterThan(titleBox.y + titleBox.height - 1)
    // ...the New button sits in the corner, clear of the description...
    expect(btnBox.y).toBeLessThanOrEqual(titleBox.y)
    expect(btnBox.y + btnBox.height).toBeLessThan(descBox.y)
    // ...with the description spanning the same right edge as the button.
    expect(Math.abs(descBox.x + descBox.width - (btnBox.x + btnBox.width))).toBeLessThanOrEqual(2)

  }, SLOW)
})
