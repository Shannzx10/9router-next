/**
 * The Models page must list a custom compatible node's curated "Available
 * Models" rows only, not every model the node's /models endpoint advertises.
 *
 * The Playground model picker already reads only the node's custom models;
 * Models reads /api/models/offered (the /v1/models builder), so the builder
 * must stop auto-fetching the live feed for a compatible node whose operator
 * registered custom LLM rows. This test seeds such a node with 6 curated rows
 * and a live feed containing one extra id, then asserts the browser renders
 * only the 6 rows under the node's display name.
 */
import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'
import { startDashboard, type Dashboard } from './harness'

const PORT = 21022
const UPSTREAM_PORT = 21023
const NODE_SUFFIX = 'e2ecurated'
const NODE_ID = `openai-compatible-chat-${NODE_SUFFIX}`
const PREFIX = 'e2ecurated'
const NODE_NAME = 'Novita AI E2E'
const CURATED = [
  'inclusionai/ling-3.0-flash',
  'qwen/qwen3.8-flash',
  'qwen/qwen4-35b-a3b',
  'tencent/hy4-flash',
  'xiaomimimo/mimo-v2.6-flash',
  'zai-org/glm-5.3-flash',
]
const LIVE_ONLY = 'vendor/live-only-model'

let app: Dashboard
let page: Page
let stopUpstream: (() => void) | undefined

beforeAll(async () => {
  const server = Bun.serve({
    port: UPSTREAM_PORT,
    fetch(req) {
      if (new URL(req.url).pathname === '/v1/models') {
        return Response.json({
          object: 'list',
          data: [...CURATED, LIVE_ONLY].map((id) => ({ id })),
        })
      }
      return new Response('not found', { status: 404 })
    },
  })
  stopUpstream = () => void server.stop(true)
  app = await startDashboard(PORT)
  page = app.page
}, 90_000)

afterAll(async () => {
  await app.stop()
  stopUpstream?.()
})

describe('Models page curated custom node', () => {
  test('shows only the operator-added available models, not the live /models feed', async () => {
    const node = await page.request.post(`${app.baseURL}/api/provider-nodes`, {
      data: {
        name: NODE_NAME,
        prefix: PREFIX,
        type: 'openai-compatible',
        apiType: 'chat',
        baseUrl: `http://127.0.0.1:${UPSTREAM_PORT}/v1`,
        urlSuffix: NODE_SUFFIX,
      },
    })
    expect(node.ok()).toBe(true)
    const conn = await page.request.post(`${app.baseURL}/api/connections`, {
      data: { provider: NODE_ID, name: NODE_NAME, apiKey: 'e2e-dummy-key', authType: 'apiKey', isActive: 1 },
    })
    expect(conn.ok()).toBe(true)
    for (const id of CURATED) {
      const saved = await page.request.post(`${app.baseURL}/api/models/custom`, {
        data: {
          key: `${NODE_ID}|${id}|llm`,
          value: { providerAlias: NODE_ID, id, type: 'llm', name: id },
        },
      })
      expect(saved.ok()).toBe(true)
    }
    await page.goto(`${app.baseURL}/dashboard/models`)
    await page.getByRole('heading', { name: NODE_NAME }).waitFor({ state: 'visible', timeout: 20_000 })
    const section = page.locator('section').filter({ has: page.getByRole('heading', { name: NODE_NAME }) })
    await section.getByText('6 models', { exact: true }).waitFor({ state: 'visible' })
    for (const id of CURATED) {
      await section.getByText(id, { exact: true }).waitFor({ state: 'visible' })
    }
    expect(await section.getByText(LIVE_ONLY, { exact: true }).count()).toBe(0)
    expect(await page.getByText('7 models', { exact: true }).count()).toBe(0)
    // SearXNG is a webSearch seat, not an LLM; its model must not appear in
    // /v1/models (and therefore not on this page).
    expect(await page.getByRole('heading', { name: 'SearXNG' }).count()).toBe(0)
    expect(await page.getByText('searxng/search', { exact: true }).count()).toBe(0)
  }, 60_000)
})
