/**
 * A force-stopped reply shows its stopped state in the compact reply metadata,
 * without the oversized warning badge (and its icon) that used to appear.
 */
import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'
import { startDashboard, type Dashboard } from './harness'

const PORT = 21030
const UPSTREAM_PORT = 21031
const SLOW = 60_000
const enc = new TextEncoder()
let app: Dashboard
let page: Page
let stopUpstream: (() => void) | undefined

function chunk(delta: Record<string, unknown>, finish: string | null = null): string {
  return (
    'data: ' +
    JSON.stringify({
      object: 'chat.completion.chunk',
      model: 'deepseek-chat',
      choices: [{ index: 0, delta, finish_reason: finish }],
    }) +
    '\n\n'
  )
}

beforeAll(async () => {
  const server = Bun.serve({
    port: UPSTREAM_PORT,
    fetch(req) {
      if (!new URL(req.url).pathname.endsWith('/chat/completions')) {
        return new Response('not found', { status: 404 })
      }
      const body = new ReadableStream({
        async start(controller) {
          controller.enqueue(enc.encode(chunk({ content: 'partial reply' })))
          await Bun.sleep(8000)
          try {
            controller.enqueue(enc.encode(chunk({}, 'stop')))
            controller.close()
          } catch {
            /* client aborted */
          }
        },
      })
      return new Response(body, { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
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
      name: 'playground-stop-e2e',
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

describe('playground stopped reply state', () => {
  test('forced stop shows compact metadata, not a large Stopped badge', async () => {
    await page.goto(`${app.baseURL}/dashboard/playground`, { waitUntil: 'domcontentloaded', timeout: SLOW })
    await page.getByRole('button', { name: 'Select a model' }).click()
    const picker = page.getByRole('dialog')
    await picker.getByRole('button', { name: 'DeepSeek V3.2 Chat' }).click()
    await picker.waitFor({ state: 'hidden', timeout: SLOW })
    const log = page.getByRole('log', { name: 'Conversation' })
    await page.getByLabel('Prompt to send').fill('Start then stop.')
    await page.getByRole('button', { name: 'Send' }).click()
    await log.getByText('partial reply', { exact: true }).waitFor({ timeout: SLOW })
    await page.getByRole('button', { name: 'Stop' }).click()
    await page.getByRole('button', { name: 'Send' }).waitFor({ state: 'visible', timeout: SLOW })
    const text = await log.innerText()
    expect(text.toLowerCase()).toContain('stopped')
    expect(await log.locator('[data-turn-note]').count()).toBe(0)
    expect(await log.getByText('Stopped', { exact: true }).count()).toBe(0)
  }, 120_000)
})
