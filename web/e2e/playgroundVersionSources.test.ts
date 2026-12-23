/**
 * A retry without web search must not erase the search sources of the earlier
 * version when the pager switches back to it.
 *
 * Order on a searched reply: Reasoning → response → artifact → sources →
 * actions. Clicking Retry with search off creates version 2 with no sources;
 * paging back to version 1 must restore its "1 source" pill (and keep the
 * artifact card), not show a source-less first version.
 */
import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'
import { startDashboard, type Dashboard } from './harness'

const PORT = 21024
const UPSTREAM_PORT = 21025
const SLOW = 60_000
const REPLY = 'Here is a small function:\n\n```js\nconsole.log(1)\n```\n\nDone.'
const SOURCES = [
  { title: 'Source One', url: 'https://example.com/one', content: 'First snippet for the reply.' },
]

/** SSE stream for the canned markdown reply. */
function stream(): string {
  const chunk = (content: string) =>
    'data: ' +
    JSON.stringify({
      object: 'chat.completion.chunk',
      model: 'deepseek-chat',
      choices: [{ index: 0, delta: { content }, finish_reason: null }],
    }) +
    '\n\n'
  const done =
    'data: ' +
    JSON.stringify({
      object: 'chat.completion.chunk',
      model: 'deepseek-chat',
      choices: [{ index: 0, delta: {}, finish_reason: 'stop' }],
    }) +
    '\n\n'
  return chunk(REPLY) + done
}

let app: Dashboard
let page: Page
let stopUpstream: (() => void) | undefined

beforeAll(async () => {
  const server = Bun.serve({
    port: UPSTREAM_PORT,
    fetch(req) {
      if (new URL(req.url).pathname.endsWith('/chat/completions')) {
        return new Response(stream(), { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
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
      name: 'playground-version-sources-e2e',
      apiKey: 'sk-upstream',
      authType: 'apiKey',
      isActive: 1,
      data: {
        apiKey: 'sk-upstream',
        baseUrl: `http://127.0.0.1:${UPSTREAM_PORT}/chat/completions`,
      },
    },
  })
  if (!conn.ok()) throw new Error(`seed connection failed: ${conn.status()} ${await conn.text()}`)
}, 120_000)

afterAll(async () => {
  await app.stop()
  stopUpstream?.()
})

describe('playground version sources', () => {
  test('paging back to a searched version restores its cited sources', async () => {
    await page.route('**/api/playground/search', (route) =>
      route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ results: SOURCES }) }),
    )
    await page.goto(`${app.baseURL}/dashboard/playground`, { waitUntil: 'domcontentloaded', timeout: SLOW })
    await page.getByRole('button', { name: 'Select a model' }).click()
    const picker = page.getByRole('dialog')
    await picker.getByRole('button', { name: 'DeepSeek V3.2 Chat' }).click()
    await picker.waitFor({ state: 'hidden', timeout: SLOW })
    const log = page.getByRole('log', { name: 'Conversation' })
    const searchToggle = page.getByRole('button', { name: 'Search the web' })
    await searchToggle.click()
    await page.getByLabel('Prompt to send').fill('Explain with a source.')
    await page.getByRole('button', { name: 'Send' }).click()
    await log.getByText('Done.', { exact: true }).waitFor({ timeout: SLOW })
    const sourcesPill = log.getByRole('button', { name: /1 source/ })
    await sourcesPill.waitFor({ state: 'visible' })
    await log.locator('[data-turn-artifacts]').first().waitFor({ state: 'visible' })

    // Retry with search off: new version has no sources.
    await searchToggle.click()
    await log.locator('[data-turn-action="retry"]').first().click()
    await log.getByText('2/2').waitFor({ timeout: SLOW })
    expect(await log.getByRole('button', { name: /1 source/ }).count()).toBe(0)

    // Paging back to version 1 brings the sourced answer back intact.
    await log.getByRole('button', { name: 'Previous version' }).click()
    await log.getByText('1/2').waitFor({ timeout: SLOW })
    await log.getByRole('button', { name: /1 source/ }).waitFor({ state: 'visible' })
    await log.locator('[data-turn-artifacts]').first().waitFor({ state: 'visible' })
  }, 120_000)
})
