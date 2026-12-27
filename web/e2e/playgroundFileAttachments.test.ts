/**
 * Plain-text file attachments show file-icon tiles (no filename) in the
 * composer and sent user turn. Clicking opens a text preview; non-previewable
 * binary data shows a styled empty state instead.
 */
import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'
import { startDashboard, type Dashboard } from './harness'

const PORT = 21032
const UPSTREAM_PORT = 21033
const SLOW = 60_000
let app: Dashboard
let page: Page
let stopUpstream: (() => void) | undefined

function stream(reply: string): string {
  return (
    'data: ' +
    JSON.stringify({
      object: 'chat.completion.chunk',
      model: 'deepseek-chat',
      choices: [{ index: 0, delta: { content: reply }, finish_reason: null }],
    }) +
    '\n\n' +
    'data: ' +
    JSON.stringify({
      object: 'chat.completion.chunk',
      model: 'deepseek-chat',
      choices: [{ index: 0, delta: {}, finish_reason: 'stop' }],
    }) +
    '\n\n'
  )
}

beforeAll(async () => {
  const server = Bun.serve({
    port: UPSTREAM_PORT,
    fetch(req) {
      if (new URL(req.url).pathname.endsWith('/chat/completions')) {
        return new Response(stream('Noted.'), { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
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
      name: 'playground-files-e2e',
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

describe('playground plaintext file attachments', () => {
  test('shows file icon tiles without names and previews text or an empty state', async () => {
    await page.setViewportSize({ width: 390, height: 800 })
    await page.goto(`${app.baseURL}/dashboard/playground`, { waitUntil: 'domcontentloaded', timeout: SLOW })
    await page.getByRole('button', { name: 'Select a model' }).click()
    const picker = page.getByRole('dialog')
    await picker.getByRole('button', { name: 'DeepSeek V3.2 Chat' }).click()
    await picker.waitFor({ state: 'hidden', timeout: SLOW })
    await page.locator('input[type="file"]').setInputFiles([
      { name: 'notes.txt', mimeType: 'text/plain', buffer: Buffer.from('hello plaintext preview') },
      { name: 'app.js', mimeType: 'text/javascript', buffer: Buffer.from('console.log("hi")') },
      {
        name: 'data.bin',
        mimeType: 'application/octet-stream',
        buffer: Buffer.from([0, 1, 2, 3, 255, 254, 0, 7, 8, 0, 1, 2, 4, 5, 0]),
      },
    ])
    const strip = page.locator('[data-strip="composer-attachments"]')
    await strip.waitFor({ state: 'visible' })
    await strip.getByRole('button', { name: 'Preview data.bin' }).waitFor({ state: 'visible', timeout: SLOW })
    expect(await strip.getByRole('button', { name: /^Preview / }).count()).toBe(3)
    const stripText = await strip.innerText()
    expect(stripText).toContain('notes.txt')
    expect(stripText).toContain('app.js')
    expect(stripText).toContain('data.bin')
    // File tiles are icon-only; no filename node.
    expect(await strip.locator('img').count()).toBe(0)

    const modal = page.locator('[data-file-preview]')
    const filePanel = modal.locator('[data-file-panel]')
    await strip.getByRole('button', { name: 'Preview notes.txt' }).click()
    await modal.waitFor({ state: 'visible' })
    expect(await modal.locator('pre').innerText()).toBe('hello plaintext preview')
    const notesPanelHeight = (await filePanel.boundingBox())?.height ?? 0
    await modal.getByRole('button', { name: 'Close file preview' }).click()
    await modal.waitFor({ state: 'hidden' })

    await strip.getByRole('button', { name: 'Preview data.bin' }).click()
    await modal.waitFor({ state: 'visible' })
    await modal.locator('[data-preview-empty]').waitFor({ state: 'visible' })
    expect(await modal.locator('[data-preview-empty]').innerText()).toContain('Preview unavailable')
    const binPanelHeight = (await filePanel.boundingBox())?.height ?? 0
    // Fixed-size preview panel regardless of whether the file has text or an
    // empty state.
    expect(Math.round(notesPanelHeight)).toBe(Math.round(binPanelHeight))
    await page.keyboard.press('Escape')
    await modal.waitFor({ state: 'hidden' })

    await page.getByLabel('Prompt to send').fill('Check these files.')
    await page.getByRole('button', { name: 'Send' }).click()
    const log = page.getByRole('log', { name: 'Conversation' })
    await log.getByText('Noted.', { exact: true }).waitFor({ timeout: SLOW })
    const sent = log.locator('[data-strip="turn-attachments"]')
    await sent.waitFor({ state: 'visible' })
    await sent.getByRole('button', { name: 'Preview app.js' }).waitFor({ state: 'visible' })
    expect(await sent.getByRole('button', { name: /^Preview / }).count()).toBe(3)
    const sentText = await sent.innerText()
    expect(sentText).toContain('notes.txt')
    expect(sentText).toContain('app.js')

    await sent.getByRole('button', { name: 'Preview app.js' }).click()
    await modal.waitFor({ state: 'visible' })
    expect(await modal.locator('pre').innerText()).toBe('console.log("hi")')
    expect(await modal.locator('.tok-string').first().innerText()).toBe('"hi"')
    await page.keyboard.press('Escape')
    await modal.waitFor({ state: 'hidden' })
  }, 120_000)
})
