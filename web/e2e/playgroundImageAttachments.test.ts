/**
 * Image attachments show previews (never filenames) both in the composer and
 * in the sent user turn, and a long attachment row scrolls horizontally like
 * the artifact strip.
 */
import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'
import { startDashboard, type Dashboard } from './harness'

const PORT = 21028
const UPSTREAM_PORT = 21029
const SLOW = 60_000
// 1x1 PNG (red pixel)
const PNG = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==',
  'base64',
)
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
        return new Response(stream('Got it.'), { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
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
      name: 'playground-attachments-e2e',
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

describe('playground image attachments', () => {
  test('shows image previews without filenames and scrolls sideways', async () => {
    await page.setViewportSize({ width: 390, height: 800 })
    await page.goto(`${app.baseURL}/dashboard/playground`, { waitUntil: 'domcontentloaded', timeout: SLOW })
    await page.getByRole('button', { name: 'Select a model' }).click()
    const picker = page.getByRole('dialog')
    // A vision-capable model: image attachments are gated on model caps.
    await picker.getByRole('button', { name: 'DeepSeek V4 Flash Vision (Exp)' }).click()
    await picker.waitFor({ state: 'hidden', timeout: SLOW })
    const files = Array.from({ length: 6 }, (_, i) => ({
      name: `photo-${i + 1}.png`,
      mimeType: 'image/png',
      buffer: PNG,
    }))
    await page.locator('input[type="file"]').setInputFiles(files)
    const strip = page.locator('[data-strip="composer-attachments"]')
    await strip.waitFor({ state: 'visible' })
    // Files are read sequentially; wait for the sixth thumbnail to render.
    await strip.locator('img').nth(5).waitFor({ state: 'visible', timeout: SLOW })
    expect(await strip.locator('img').count()).toBe(6)
    const stripText = await strip.innerText()
    expect(stripText).not.toContain('photo-1.png')
    const stripMetrics = await strip.evaluate((el) => {
      const cs = getComputedStyle(el)
      return {
        wrap: cs.flexWrap,
        overflowX: cs.overflowX,
        scrollable: el.scrollWidth > el.clientWidth,
      }
    })
    expect(stripMetrics.wrap).toBe('nowrap')
    expect(stripMetrics.overflowX).toBe('auto')
    expect(stripMetrics.scrollable).toBe(true)
    // Clicking a composer thumbnail opens the full-size lightbox.
    await strip.locator('button[aria-label="Preview photo-1.png"]').click()
    const lightbox = page.locator('[data-image-lightbox]')
    await lightbox.waitFor({ state: 'visible' })
    expect(await lightbox.locator('img').getAttribute('src')).toMatch(/^data:image\/png/)
    await lightbox.getByRole('button', { name: 'Close image preview' }).click()
    await lightbox.waitFor({ state: 'hidden' })
    // Right-edge blur appears while more content sits to the right; scrolling
    // to the end moves the cue to the left edge instead.
    const stripOuter = strip.locator('xpath=..')
    await stripOuter.locator('[data-strip-fade="right"]').waitFor({ state: 'visible' })
    expect(await stripOuter.locator('[data-strip-fade="left"]').count()).toBe(0)
    await strip.evaluate((el) => {
      el.scrollLeft = el.scrollWidth
      el.dispatchEvent(new Event('scroll'))
    })
    await stripOuter.locator('[data-strip-fade="left"]').waitFor({ state: 'visible' })
    expect(await stripOuter.locator('[data-strip-fade="right"]').count()).toBe(0)

    await page.getByLabel('Prompt to send').fill('Describe these images.')
    await page.getByRole('button', { name: 'Send' }).click()
    const log = page.getByRole('log', { name: 'Conversation' })
    await log.getByText('Got it.', { exact: true }).waitFor({ timeout: SLOW })
    const sent = log.locator('[data-strip="turn-attachments"]')
    await sent.waitFor({ state: 'visible' })
    expect(await sent.locator('img').count()).toBe(6)
    const sentText = await sent.innerText()
    expect(sentText).not.toContain('photo-1.png')
    const src = await sent.locator('img').first().getAttribute('src')
    expect(src?.startsWith('data:image/png')).toBe(true)
    const sentMetrics = await sent.evaluate((el) => ({
      wrap: getComputedStyle(el).flexWrap,
      overflowX: getComputedStyle(el).overflowX,
      scrollable: el.scrollWidth > el.clientWidth,
    }))
    expect(sentMetrics.wrap).toBe('nowrap')
    expect(sentMetrics.overflowX).toBe('auto')
    expect(sentMetrics.scrollable).toBe(true)
    const sentOuter = sent.locator('xpath=..')
    await sentOuter.locator('[data-strip-fade="right"]').waitFor({ state: 'visible' })
    expect(await sentOuter.locator('[data-strip-fade="left"]').count()).toBe(0)
    // Sent previews open the same lightbox; Escape closes it.
    await sent.locator('button[aria-label="Preview photo-1.png"]').click()
    await lightbox.waitFor({ state: 'visible' })
    expect(await lightbox.locator('img').getAttribute('src')).toMatch(/^data:image\/png/)
    await page.keyboard.press('Escape')
    await lightbox.waitFor({ state: 'hidden' })
  }, 120_000)
})
