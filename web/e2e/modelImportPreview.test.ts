/**
 * Dynamic catalogue import on a custom node, in the shape the §3.D gate
 * ships: "Import from /models" (the staging modal this suite used to drive)
 * is now rendered only for providers with genuine dynamic discovery
 * upstream — cline, clinepass, the qoders, ollama, openrouter and friends.
 * An openai-compatible custom node gets "Check Latest Models" instead: an
 * inline panel listing the fetched catalogue as "N new model(s) not yet
 * added", one row per id with a per-row Add.
 *
 * The guarantees that carry over, re-pinned against the new surface:
 *  - opening writes nothing (the panel stages the fetch; rows appear, the
 *    custom-models store stays empty),
 *  - Add writes exactly the row it belongs to, nothing else,
 *  - the written key carries the node's provider alias and the model id.
 *
 * The old second test (chip selection narrowing the bulk actions) retired
 * with the modal: the multi-select staging surface no longer exists, and
 * per-row Add is the whole interaction.
 */
import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'

import { parseCustomModelsResponse } from '../src/lib/customModels'
import { startDashboard, type Dashboard } from './harness'

const PORT = 20451
const UPSTREAM_PORT = 20452

const NODE_SUFFIX = 'e2eimportpreview'
const NODE_ID = `openai-compatible-chat-${NODE_SUFFIX}`

/** The fake catalogue: two ids that match "dee", one that does not. */
const DEEPSEEK = 'deepseek-chat'

let app: Dashboard
let page: Page
let stopUpstream: (() => void) | undefined

function modelsBody(): string {
  return JSON.stringify({
    object: 'list',
    data: [
      { id: DEEPSEEK },
      { id: 'deepseek-reasoner' },
      { id: 'zzz-other-model' },
    ],
  })
}

/** The rows the gateway stored, as "<providerAlias>|<id>|llm" keys. */
async function customModelKeys(): Promise<string[]> {
  const res = await page.request.get(`${app.baseURL}/api/models/custom`)
  return parseCustomModelsResponse(await res.json())
    .filter((m) => typeof m.providerAlias === 'string')
    .map((m) => `${m.providerAlias}|${m.id}|llm`)
}

beforeAll(async () => {
  const server = Bun.serve({
    port: UPSTREAM_PORT,
    fetch(req) {
      if (new URL(req.url).pathname === '/v1/models') {
        return new Response(modelsBody(), { headers: { 'Content-Type': 'application/json' } })
      }
      return new Response('not found', { status: 404 })
    },
  })
  stopUpstream = () => {
    void server.stop(true)
  }

  app = await startDashboard(PORT)
  page = app.page
}, 90_000)

afterAll(async () => {
  await app.stop()
  stopUpstream?.()
})

describe('Check Latest Models stages a custom node catalog', () => {
  test('opening writes nothing, and Add writes exactly its row', async () => {
    const node = await page.request.post(`${app.baseURL}/api/provider-nodes`, {
      data: {
        name: 'E2E Import Preview',
        prefix: 'e2epreview',
        type: 'openai-compatible',
        apiType: 'chat',
        baseUrl: `http://127.0.0.1:${UPSTREAM_PORT}/v1`,
        urlSuffix: NODE_SUFFIX,
      },
    })
    expect(node.ok()).toBe(true)

    const conn = await page.request.post(`${app.baseURL}/api/connections`, {
      data: {
        provider: NODE_ID,
        name: 'e2e-import-preview',
        apiKey: 'e2e-dummy-key',
        authType: 'apiKey',
        isActive: 1,
      },
    })
    expect(conn.ok()).toBe(true)

    await page.goto(`${app.baseURL}/dashboard/providers/${NODE_ID}`)

    // 1. Opening the panel writes nothing: rows appear, the store stays empty.
    await page.getByRole('button', { name: /Check Latest Models/ }).click()
    await page.getByText('3 new model(s) not yet added').waitFor({ timeout: 30_000 })
    expect(await customModelKeys()).toEqual([])

    // 2. Add writes exactly that row: one key lands under the node's alias,
    //    and the staged count drops to the two rows that remain.
    const deepseekRow = page
      .locator('code')
      .filter({ hasText: DEEPSEEK })
      .locator('xpath=ancestor::div[.//button][1]')
      .first()
    await deepseekRow.getByRole('button', { name: /Add/ }).click()
    await page.getByText('2 new model(s) not yet added').waitFor({ timeout: 10_000 })
    expect(await customModelKeys()).toEqual([`${NODE_ID}|${DEEPSEEK}|llm`])
  }, 120_000)
})
