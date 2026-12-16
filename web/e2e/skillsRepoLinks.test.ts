/**
 * The Skills tab's copied prompt and card links, driven through the real
 * dashboard.
 *
 * The tab hands out raw.githubusercontent.com URLs an operator is meant to
 * paste straight into an AI agent. Those URLs pointed at the maintenance
 * upstream this project forked away from (`luqman-v1/9router-go`) until the
 * repoint to this repository; a green type-check does not prove the value a
 * user actually copies (AGENTS.md §6.H.1: a changed clipboard value needs a
 * live-browser gate). This suite renders the page in Chromium, asserts every
 * served skill URL resolves under this repository, and reads the clipboard
 * after a Copy press.
 *
 * The contract pinned here: what Copy puts on the clipboard is
 * `https://raw.githubusercontent.com/Shannzx10/9router-next/.../SKILL.md` —
 * a file that exists in this repo, not the upstream it continues from.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'

import { startDashboard, type Dashboard } from './harness'

const PORT = 20520
/** The repository the Skills tab must serve all skill content from. */
const REPO_PREFIX = 'https://raw.githubusercontent.com/Shannzx10/9router-next/'

let app: Dashboard
let page: Page

/** Reads the clipboard the page writes to. */
async function clipboardText(): Promise<string> {
  return page.evaluate(() => navigator.clipboard.readText())
}

/** Polls the clipboard until it holds the expected text or times out. */
async function waitForClipboard(expected: string, timeoutMs = 5_000): Promise<void> {
  const deadline = Date.now() + timeoutMs
  while (Date.now() < deadline) {
    if ((await clipboardText()) === expected) return
    await page.waitForTimeout(100)
  }
  expect(await clipboardText()).toBe(expected)
}

/**
 * Grants the clipboard permissions Chromium needs for readText, and focuses
 * the document so a copy triggered by a button press is allowed.
 */
async function allowClipboard(): Promise<void> {
  const context = page.context()
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])
}

/**
 * The raw URLs the skill cards render (the banner's span carries the whole
 * paste-instruction and so does not start with the scheme).
 */
async function renderedRawUrls(): Promise<string[]> {
  return page.evaluate(() =>
    Array.from(document.querySelectorAll('span.break-all'))
      .map((el) => (el.textContent ?? '').trim())
      .filter((t) => t.startsWith('https://raw.githubusercontent.com/')),
  )
}

beforeAll(async () => {
  app = await startDashboard(PORT)
  page = app.page
  await allowClipboard()
}, 90_000)

afterAll(async () => {
  await app.stop()
})

describe('skills tab serves this repository', () => {
  test('the banner and every card URL resolve under this repo', async () => {
    await page.goto(`${app.baseURL}/dashboard/skills`)
    await page.waitForLoadState('networkidle')

    const body = (await page.textContent('body')) ?? ''
    expect(body).toContain(`${REPO_PREFIX}refs/heads/main/skills/9router/SKILL.md`)
    // No surface on the tab may point back at the maintenance upstream.
    expect(body).not.toContain('luqman-v1/')
    expect(body).not.toContain('9router-go')

    const urls = await renderedRawUrls()
    expect(urls.length).toBeGreaterThan(0)
    for (const url of urls) {
      expect(url.startsWith(REPO_PREFIX)).toBe(true)
    }
  })

  test('Copy prompt puts this repo\u2019s entry URL on the clipboard', async () => {
    const copyPrompt = page
      .locator('button')
      .filter({ hasText: 'Copy prompt' })
      .first()
    await copyPrompt.click()
    await waitForClipboard(
      'Read this skill and use it: https://raw.githubusercontent.com/Shannzx10/9router-next/refs/heads/main/skills/9router/SKILL.md',
    )
  })
})
