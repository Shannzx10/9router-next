/**
 * User-message actions in the Playground: Copy, Edit last message with
 * Save & Resend, and a message pager to switch back to the previous edited
 * version (with its matching assistant reply) — the undo/revert flow.
 */
import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'
import { startDashboard, type Dashboard } from './harness'

const PORT = 21026
const UPSTREAM_PORT = 21027
const SLOW = 60_000
let app: Dashboard
let page: Page
let stopUpstream: (() => void) | undefined

function stream(reply: string): string {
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
  return chunk(reply) + done
}

beforeAll(async () => {
  const server = Bun.serve({
    port: UPSTREAM_PORT,
    async fetch(req) {
      if (!new URL(req.url).pathname.endsWith('/chat/completions')) {
        return new Response('not found', { status: 404 })
      }
      const body = (await req.json()) as { messages?: { role: string; content: unknown }[] }
      const last = [...(body.messages ?? [])].reverse().find((m) => m.role === 'user')
      const prompt = typeof last?.content === 'string' ? last.content : ''
      const reply = prompt.includes('Hi') ? 'NEW reply' : 'OLD reply'
      return new Response(stream(reply), { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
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
      name: 'playground-user-edit-e2e',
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

describe('playground user message actions', () => {
  test('copy, edit last user message with resend, and page between versions', async () => {
    await page.goto(`${app.baseURL}/dashboard/playground`, { waitUntil: 'domcontentloaded', timeout: SLOW })
    await page.getByRole('button', { name: 'Select a model' }).click()
    const picker = page.getByRole('dialog')
    await picker.getByRole('button', { name: 'DeepSeek V3.2 Chat' }).click()
    await picker.waitFor({ state: 'hidden', timeout: SLOW })
    const log = page.getByRole('log', { name: 'Conversation' })
    await page.getByLabel('Prompt to send').fill('Hello')
    await page.getByRole('button', { name: 'Send' }).click()
    await log.getByText('OLD reply', { exact: true }).waitFor({ timeout: SLOW })

    const userCard = page.locator('article').filter({ has: page.locator('[data-user-bubble]') }).first()
    const copyBtn = userCard.locator('[data-user-action="copy"]')
    await copyBtn.click()
    await userCard.locator('[data-user-action="copy"]', { hasText: 'Copied' }).waitFor({ state: 'visible' })
    const editBtn = userCard.locator('[data-user-action="edit"]')
    await editBtn.waitFor({ state: 'visible' })
    await editBtn.click()
    const editor = log.locator('[data-user-editor] textarea')
    await editor.waitFor({ state: 'visible' })
    expect(await editor.inputValue()).toBe('Hello')
    await editor.fill('Hi there')
    await log.getByRole('button', { name: 'Save & Resend' }).click()
    await log.getByText('NEW reply', { exact: true }).waitFor({ timeout: SLOW })
    await userCard.locator('[data-user-bubble]').getByText('Hi there', { exact: true }).waitFor({ timeout: SLOW })

    // New user message and reply are both version 2/2; paging back restores
    // the old prompt together with its old assistant reply.
    await userCard.locator('[data-user-pager]').getByText('2/2', { exact: true }).waitFor({ state: 'visible' })
    await userCard.getByRole('button', { name: 'Previous message' }).click()
    await userCard.locator('[data-user-bubble]').getByText('Hello', { exact: true }).waitFor({ timeout: SLOW })
    await log.getByText('OLD reply', { exact: true }).waitFor({ timeout: SLOW })
    await userCard.locator('[data-user-pager]').getByText('1/2', { exact: true }).waitFor({ state: 'visible' })
    await userCard.getByRole('button', { name: 'Next message' }).click()
    await userCard.locator('[data-user-bubble]').getByText('Hi there', { exact: true }).waitFor({ timeout: SLOW })
    await log.getByText('NEW reply', { exact: true }).waitFor({ timeout: SLOW })

    // Reverse direction: paging the reply back to version 1 also returns the
    // user prompt to "Hello"; paging forward restores "Hi there".
    const replyPager = log.locator('[data-version-pager]').first()
    await replyPager.getByText('2/2', { exact: true }).waitFor({ state: 'visible' })
    await replyPager.getByRole('button', { name: 'Previous version' }).click()
    await log.getByText('OLD reply', { exact: true }).waitFor({ timeout: SLOW })
    await userCard.locator('[data-user-bubble]').getByText('Hello', { exact: true }).waitFor({ timeout: SLOW })
    await userCard.locator('[data-user-pager]').getByText('1/2', { exact: true }).waitFor({ state: 'visible' })
    await replyPager.getByRole('button', { name: 'Next version' }).click()
    await log.getByText('NEW reply', { exact: true }).waitFor({ timeout: SLOW })
    await userCard.locator('[data-user-bubble]').getByText('Hi there', { exact: true }).waitFor({ timeout: SLOW })
    await userCard.locator('[data-user-pager]').getByText('2/2', { exact: true }).waitFor({ state: 'visible' })
  }, 120_000)
})
