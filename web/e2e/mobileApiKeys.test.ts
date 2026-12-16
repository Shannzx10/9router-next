/**
 * API-key list layout on a phone-width viewport (#224, follow-up comment).
 *
 * The reported bug was the API-keys table on v1.9.11-exp7: the list is five
 * columns wide by construction, so at 390px the `overflow-x-auto` wrapper held
 * 500px of content inside a 292px box. The policy and actions columns sat
 * outside the viewport with no way to scroll to them, and the secret cell broke
 * one character per line.
 *
 * Below `md` the list renders as cards. These tests assert the thing the bug
 * was about — that nothing is pushed out of the viewport — rather than that a
 * card element exists, which is the assertion that would still pass against a
 * card list that overflowed.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { createKey, keyCard, startDashboard, type Dashboard } from './harness'


let app: Dashboard
let page: Page

// Booting the gateway and creating keys through the modal takes longer than
// bun's 5s default hook budget, so the hooks carry the same allowance the other
// dashboard suites use.
const SLOW = 60_000

beforeAll(async () => {
  app = await startDashboard(20414)
  page = app.page
}, SLOW)

afterAll(async () => {
  await app.stop()
})

/** Viewport-independent metrics for the API-key list.
 *
 * The list is cards at every width now (issue #199's redesign) — the old
 * dual-render model, a table above md and a `ul.md:hidden` below, is gone
 * with the table itself. Every metric reads the one list that exists.
 */
async function layout(page: Page) {
  return page.evaluate(() => {
    const list = document.querySelector('ul.grid')
    const card = list?.firstElementChild
    return {
      docScrollWidth: document.documentElement.scrollWidth,
      innerWidth: window.innerWidth,
      listDisplay: list ? getComputedStyle(list).display : null,
      tableCount: document.querySelectorAll('table').length,
      cards: list?.children.length ?? 0,
      cardWidth: card?.getBoundingClientRect().width ?? 0,
      // A secret broken one character per line is dozens of lines tall; on one
      // line the cell is well under 40px.
      secretHeight: card?.querySelector('code')?.getBoundingClientRect().height ?? 0,
    }
  })
}

/**
 * Opens a phone card so its detail cells and footer actions are in the DOM.
 *
 * The card is a disclosure: the header row is the toggle and the body — secret,
 * policy, usage, the Regenerate button and the overflow menu — renders only
 * while it is expanded. A test that reaches for "Actions for …" without
 * opening the card first finds nothing, which is the card working as designed
 * rather than a defect.
 */
async function expandCard(page: Page, keyName: string): Promise<void> {
  await keyCard(page, keyName).getByRole('button', { expanded: false }).first().click()
  await keyCard(page, keyName).getByRole('button', { expanded: true }).first().waitFor()
}

describe('api keys at 390px', () => {
  beforeAll(async () => {
    await page.setViewportSize({ width: 390, height: 844 })
    await page.goto(`${app.baseURL}/dashboard/endpoint`)
    await page.getByRole('heading', { name: 'API Keys' }).waitFor({ timeout: 15_000 })
    await createKey(page, 'Layout Probe A')
    await createKey(page, 'Layout Probe B')
  }, SLOW)

  test('no cell is pushed out of the viewport', async () => {
    // The document's own scrollWidth is NOT the assertion here: the broken
    // build clipped the table inside `overflow-x-auto`, so the document stayed
    // 390px wide while two columns sat unreachably to the right. That is what
    // makes the bug easy to miss — nothing scrolled, so nothing looked broken.
    // The cell rects are the thing that was actually wrong.
    const m = await layout(page)
    expect(m.docScrollWidth).toBeLessThanOrEqual(m.innerWidth)

    const offscreen = await page.evaluate(() => {
      // The u-turned flow above kept a table fallback here for the dual-render
      // days; the list is cards at every width now, so the grid is the root.
      const root = document.querySelector('ul.grid')
      if (!root) return null
      const width = window.innerWidth
      return [...root.querySelectorAll('code, button, p, span, td')].flatMap((el) => {
        const r = el.getBoundingClientRect()
        return r.width > 0 && (r.left < 0 || r.right > width) ? [el.textContent?.trim() ?? el.tagName] : []
      })
    })
    expect(offscreen).toEqual([])
  })

  test('the key list is cards at every width', async () => {
    const m = await layout(page)

    expect(m.cards).toBe(2)
    expect(m.listDisplay).not.toBe('none')
    // The pre-redesign list swapped in a table above md; the redesign removed
    // the table from the key list entirely, so one rendering serves 390px
    // and 1440px alike.
    expect(m.tableCount).toBe(0)
  })

  test('a card fits the viewport instead of scrolling inside it', async () => {
    const m = await layout(page)

    expect(m.cardWidth).toBeGreaterThan(0)
    expect(m.cardWidth).toBeLessThanOrEqual(m.innerWidth)
  })

  test('the secret stays on one line', async () => {
    const m = await layout(page)

    expect(m.secretHeight).toBeLessThan(40)
  })

  test('the row menu opens fully on screen from the card', async () => {
    await expandCard(page, 'Layout Probe A')
    await page.getByRole('button', { name: 'Actions for Layout Probe A' }).first().click()

    const panel = page.locator('[role="menu"]')
    await panel.waitFor()
    const box = await panel.boundingBox()
    if (!box) throw new Error('api-key menu has no bounding box')
    const viewport = page.viewportSize()

    expect(box.x).toBeGreaterThanOrEqual(0)
    expect(box.x + box.width).toBeLessThanOrEqual(viewport!.width)
    expect(box.y + box.height).toBeLessThanOrEqual(viewport!.height)
  })

  test('a key can be paused from the card menu', async () => {
    const card = keyCard(page, 'Layout Probe B')
    await expandCard(page, 'Layout Probe B')
    await card.getByRole('button', { name: 'Actions for Layout Probe B' }).click()
    await page.locator('[role="menuitem"]').filter({ hasText: 'Pause key' }).click()

    // Card-scoped, not body-scoped: the filter bar already shows the word
    // "Paused" in its counts pill from the very first paint, so a body-text
    // wait returns before the pause lands and reads stale state. The card's
    // own status label is the observer-visible consequence of the pause.
    await card.getByText('Paused').first().waitFor({ timeout: 10_000 })
    expect((await card.innerText()).trim()).toContain('Paused')
  })
})

describe('api keys at 1440px', () => {
  beforeAll(async () => {
    await page.setViewportSize({ width: 1440, height: 900 })
    await page.goto(`${app.baseURL}/dashboard/endpoint`)
    await page.getByRole('heading', { name: 'API Keys' }).waitFor({ timeout: 15_000 })
    // The heading lands before the keys fetch resolves, and layout() reads
    // the list container — wait for it rather than racing the re-render.
    await page.locator('ul.grid').waitFor({ timeout: 15_000 })
  }, SLOW)

  test('the card list serves the desktop width', async () => {
    const m = await layout(page)

    // The redesign removed the table from the key list at every width, so the
    // pre-redesign pin ("the table is restored at md and above") pins a
    // layout that no longer ships. The operator-visible guarantees move
    // with it: the same cards render, and nothing overflows at 1440px.
    expect(m.cards).toBeGreaterThan(0)
    expect(m.listDisplay).not.toBe('none')
    expect(m.tableCount).toBe(0)
    expect(m.docScrollWidth).toBeLessThanOrEqual(m.innerWidth)
  })
})