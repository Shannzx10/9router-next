/**
 * Artifacts workspace modal: file list + tabbed viewer with syntax highlight,
 * line numbers, copy feedback, sandboxed live preview for HTML/SVG/Markdown,
 * full-screen mobile presentation, and direct open from a turn's artifact card.
 */
import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'
import { startDashboard, type Dashboard } from './harness'

const PORT = 21036
const UPSTREAM_PORT = 21037
const SLOW = 60_000
const MODEL = 'deepseek-chat'
const REPLY = [
  'Here is a page and a script.',
  '',
  '```html',
  '<!doctype html>',
  '<html>',
  '<body>',
  '  <h1 id="title">Artifact Preview</h1>',
  '  <button id="go" onclick="document.getElementById(\'title\').textContent=\'Clicked\'">Go</button>',
  '</body>',
  '</html>',
  '```',
  '',
  '```javascript',
  'const answer = 42',
  'console.log(answer)',
  '```',
  '',
  '```markdown',
  '# Notes',
  '',
  '- **Bold** item',
  '```',
].join('\n')

function replyStream(): string {
  const chunk = (content: string) =>
    'data: ' +
    JSON.stringify({
      object: 'chat.completion.chunk',
      model: MODEL,
      choices: [{ index: 0, delta: { content }, finish_reason: null }],
    }) +
    '\n\n'
  const done =
    'data: ' +
    JSON.stringify({
      object: 'chat.completion.chunk',
      model: MODEL,
      choices: [{ index: 0, delta: {}, finish_reason: 'stop' }],
    }) +
    '\n\n'
  return chunk(REPLY.slice(0, 60)) + chunk(REPLY.slice(60)) + done
}

let app: Dashboard
let page: Page
let stopUpstream: (() => void) | undefined

beforeAll(async () => {
  const server = Bun.serve({
    port: UPSTREAM_PORT,
    fetch(req) {
      if (new URL(req.url).pathname.endsWith('/chat/completions')) {
        return new Response(replyStream(), { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
      }
      return new Response('not found', { status: 404 })
    },
  })
  stopUpstream = () => void server.stop(true)
  app = await startDashboard(PORT)
  page = app.page
  await page.request.put(`${app.baseURL}/api/settings`, {
    data: { navVisibility: { hidden: [], order: [] } },
  })
  const conn = await page.request.post(`${app.baseURL}/api/connections`, {
    data: {
      provider: 'deepseek',
      name: 'playground-artifacts-e2e',
      apiKey: 'sk-upstream',
      authType: 'apiKey',
      isActive: 1,
      data: { apiKey: 'sk-upstream', baseUrl: `http://127.0.0.1:${UPSTREAM_PORT}/chat/completions` },
    },
  })
  if (!conn.ok()) throw new Error(`seed connection failed: ${conn.status()} ${await conn.text()}`)
}, 120_000)

afterAll(async () => {
  await app.stop()
  stopUpstream?.()
})

describe('playground artifacts workspace modal', () => {
  test('opens from a turn card, highlights code, previews HTML/Markdown safely, and works on mobile', async () => {
    await page.setViewportSize({ width: 1280, height: 900 })
    await page.goto(`${app.baseURL}/dashboard/playground`, { waitUntil: 'domcontentloaded', timeout: SLOW })
    await page.getByRole('button', { name: 'Select a model' }).click()
    const picker = page.getByRole('dialog')
    await picker.getByRole('button', { name: 'DeepSeek V3.2 Chat' }).click()
    await picker.waitFor({ state: 'hidden', timeout: SLOW })
    await page.getByLabel('Prompt to send').fill('Build a page and a script.')
    await page.getByRole('button', { name: 'Send' }).click()
    const log = page.getByRole('log', { name: 'Conversation' })
    await log.getByText('Here is a page and a script.').first().waitFor({ timeout: SLOW })
    const cards = log.locator('[data-turn-artifacts]')
    await cards.waitFor({ state: 'visible' })
    expect(await cards.getByRole('button', { name: /^Open artifact-/ }).count()).toBe(3)

    // Clicking the HTML card opens the workspace on that file.
    await cards.getByRole('button', { name: 'Open artifact-1.html' }).click()
    const dialog = page.getByRole('dialog', { name: 'Artifacts' })
    await dialog.waitFor({ state: 'visible' })
    expect(await dialog.locator('[data-artifact-title]').innerText()).toBe('artifact-1.html')
    expect(await dialog.locator('[data-artifact-item]').count()).toBe(3)
    expect(await dialog.locator('[data-artifact-item][aria-current="true"]').innerText()).toContain('artifact-1.html')

    // Code view: line-number gutter (single text node), highlighted tokens, copy feedback.
    const gutter = dialog.locator('[data-artifact-gutter]')
    const htmlGutter = (await gutter.innerText()).trim().split('\n')
    expect(htmlGutter[0]).toBe('1')
    expect(htmlGutter.length).toBe(8)
    expect(await dialog.locator('[data-artifact-code] .tok-tag').count()).toBeGreaterThan(0)
    const copy = dialog.getByRole('button', { name: 'Copy artifact' })
    await copy.click()
    await dialog.locator('[aria-label="Copy artifact"][data-copied="true"]').waitFor({ state: 'visible' })
    expect(await copy.innerText()).toContain('Copied')
    expect(await dialog.getByRole('button', { name: 'Download artifact' }).count()).toBe(1)

    // HTML preview runs in a sandboxed iframe (opaque origin, scripts allowed).
    await dialog.locator('[data-artifact-view="preview"]').click()
    const frameEl = dialog.locator('iframe[data-artifact-preview="html"]')
    await frameEl.waitFor({ state: 'visible' })
    const sandbox = await frameEl.getAttribute('sandbox')
    expect(sandbox).toBe('allow-scripts allow-forms allow-popups')
    expect(sandbox).not.toContain('allow-same-origin')
    const frame = page.frameLocator('iframe[data-artifact-preview="html"]')
    await frame.locator('#title').waitFor({ state: 'visible' })
    expect(await frame.locator('#title').innerText()).toBe('Artifact Preview')
    await frame.locator('#go').click()
    await frame.locator('#title', { hasText: 'Clicked' }).waitFor({ state: 'visible' })

    // JS artifact: no preview toggle, highlighted code with gutter.
    await dialog.locator('[data-artifact-item]', { hasText: 'artifact-2.js' }).click()
    expect(await dialog.locator('[data-artifact-title]').innerText()).toBe('artifact-2.js')
    expect(await dialog.locator('[data-artifact-view="preview"]').count()).toBe(0)
    expect(await dialog.locator('[data-artifact-code] .tok-keyword').first().innerText()).toBe('const')
    expect((await gutter.innerText()).trim().split('\n').length).toBe(3)

    // Markdown artifact renders through the safe markdown renderer.
    await dialog.locator('[data-artifact-item]', { hasText: 'artifact-3.md' }).click()
    await dialog.locator('[data-artifact-view="preview"]').click()
    const md = dialog.locator('[data-artifact-preview="markdown"]')
    await md.waitFor({ state: 'visible' })
    expect(await md.locator('h1').innerText()).toBe('Notes')
    expect(await md.locator('strong').innerText()).toBe('Bold')

    // Escape closes; the header button re-opens on the newest artifact.
    await page.keyboard.press('Escape')
    await dialog.waitFor({ state: 'hidden' })
    await page.getByRole('button', { name: 'Artifacts' }).click()
    await dialog.waitFor({ state: 'visible' })
    expect(await dialog.locator('[data-artifact-title]').innerText()).toBe('artifact-3.md')
    await dialog.getByRole('button', { name: 'Close artifacts' }).click()
    await dialog.waitFor({ state: 'hidden' })

    // Backdrop click dismisses on desktop.
    await cards.getByRole('button', { name: 'Open artifact-2.js' }).click()
    await dialog.waitFor({ state: 'visible' })
    await page.mouse.click(8, 8)
    await dialog.waitFor({ state: 'hidden' })

    // Mobile: full-screen sheet with file tabs instead of the sidebar.
    await page.setViewportSize({ width: 390, height: 844 })
    await cards.getByRole('button', { name: 'Open artifact-1.html' }).click()
    await dialog.waitFor({ state: 'visible' })
    const box = await dialog.boundingBox()
    expect(Math.round(box?.width ?? 0)).toBe(390)
    expect(Math.round(box?.height ?? 0)).toBe(844)
    const tabs = dialog.locator('[data-artifact-tabs]')
    await tabs.waitFor({ state: 'visible' })
    expect(await tabs.getByRole('button').count()).toBe(3)
    expect(await dialog.locator('aside').isVisible()).toBe(false)
    await tabs.getByRole('button', { name: /artifact-2\.js/ }).click()
    expect(await dialog.locator('[data-artifact-title]').innerText()).toBe('artifact-2.js')
  }, 120_000)
})
