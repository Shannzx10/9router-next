/**
 * Playground attachments adapt to the selected model's capabilities:
 * - a text-only model rejects image and PDF attachments and shows why;
 * - a model with vision + pdf caps accepts both, sends PDFs as OpenAI `file`
 *   blocks, and previews the PDF in the shared preview dialog;
 * - switching models while unsupported attachments are staged disables Send
 *   and highlights the offending tiles until they are removed.
 */
import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import type { Page } from '@playwright/test'
import { startDashboard, type Dashboard } from './harness'

const PORT = 21034
const UPSTREAM_PORT = 21035
const SLOW = 60_000
const PNG = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==',
  'base64',
)
const PDF = Buffer.from(
  '%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj\n3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 200 200]>>endobj\ntrailer<</Root 1 0 R>>\n%%EOF\n',
)
const CUSTOM_MODEL = 'deepseek-vision-pdf'

let app: Dashboard
let page: Page
let stopUpstream: (() => void) | undefined
let lastRequest: Record<string, unknown> | null = null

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
    async fetch(req) {
      if (new URL(req.url).pathname.endsWith('/chat/completions')) {
        lastRequest = (await req.json()) as Record<string, unknown>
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
      name: 'playground-caps-e2e',
      apiKey: 'sk-upstream',
      authType: 'apiKey',
      isActive: 1,
      data: { apiKey: 'sk-upstream', baseUrl: `http://127.0.0.1:${UPSTREAM_PORT}/chat/completions` },
    },
  })
  if (!conn.ok()) throw new Error(`seed connection failed: ${conn.status()} ${await conn.text()}`)
  // A custom model under the deepseek alias that declares vision + PDF caps.
  // Name is omitted so the picker lists it even though the provider has a
  // hardcoded catalog (picker rule: (name || id) === id).
  const custom = await page.request.post(`${app.baseURL}/api/models/custom`, {
    data: {
      key: `ds|${CUSTOM_MODEL}|llm`,
      value: { providerAlias: 'ds', id: CUSTOM_MODEL, type: 'llm', caps: { vision: true, pdf: true } },
    },
  })
  if (!custom.ok()) throw new Error(`seed custom model failed: ${custom.status()} ${await custom.text()}`)
  const capsRes = await page.request.get(`${app.baseURL}/api/models/caps?provider=ds`)
  const caps = ((await capsRes.json()) as { caps?: Record<string, { vision?: boolean; pdf?: boolean }> }).caps ?? {}
  expect(caps['deepseek-chat']?.vision).toBe(false)
  expect(caps['deepseek-chat']?.pdf).toBe(false)
  expect(caps[CUSTOM_MODEL]?.vision).toBe(true)
  expect(caps[CUSTOM_MODEL]?.pdf).toBe(true)
}, 120_000)

afterAll(async () => {
  await app.stop()
  stopUpstream?.()
})

async function openPlayground(): Promise<void> {
  await page.setViewportSize({ width: 390, height: 850 })
  await page.goto(`${app.baseURL}/dashboard/playground`, { waitUntil: 'domcontentloaded', timeout: SLOW })
}

async function selectModel(name: string | RegExp): Promise<void> {
  await page.getByRole('button', { name: 'Select a model' }).click()
  const picker = page.getByRole('dialog')
  await picker.getByRole('button', { name }).first().click()
  await picker.waitFor({ state: 'hidden', timeout: SLOW })
}

const fileInput = () => page.locator('input[type="file"]')
const alert = () => page.locator('p[role="alert"]')
const strip = () => page.locator('[data-strip="composer-attachments"]')

describe('playground attachment model caps', () => {
  test('text-only model rejects image and PDF attachments', async () => {
    await openPlayground()
    await selectModel('DeepSeek V3.2 Chat')
    // Caps fetch resolves before the accept list drops the blocked types.
    await page.waitForFunction(() => {
      const input = document.querySelector('input[type="file"]')
      const accept = input?.getAttribute('accept') ?? ''
      return accept.length > 0 && !accept.includes('image/*') && !accept.includes('.pdf')
    })

    await fileInput().setInputFiles({ name: 'shot.png', mimeType: 'image/png', buffer: PNG })
    await alert().filter({ hasText: "doesn't support image attachments" }).waitFor({ state: 'visible', timeout: SLOW })
    expect(await strip().count()).toBe(0)

    await fileInput().setInputFiles({ name: 'doc.pdf', mimeType: 'application/pdf', buffer: PDF })
    await alert().filter({ hasText: "doesn't support PDF attachments" }).waitFor({ state: 'visible', timeout: SLOW })
    expect(await strip().count()).toBe(0)

    // Plain text files still attach on any model.
    await fileInput().setInputFiles({ name: 'notes.txt', mimeType: 'text/plain', buffer: Buffer.from('hello') })
    await strip().getByRole('button', { name: 'Preview notes.txt' }).waitFor({ state: 'visible', timeout: SLOW })
  }, 120_000)

  test('vision + PDF model attaches, gates unsupported switch, sends file blocks and previews PDF', async () => {
    await openPlayground()
    await selectModel(/deepseek-vision-pdf/)
    await page.waitForFunction(() => {
      const input = document.querySelector('input[type="file"]')
      const accept = input?.getAttribute('accept') ?? ''
      return accept.includes('image/*') && accept.includes('.pdf')
    })

    await fileInput().setInputFiles([
      { name: 'shot.png', mimeType: 'image/png', buffer: PNG },
      { name: 'doc.pdf', mimeType: 'application/pdf', buffer: PDF },
      { name: 'notes.txt', mimeType: 'text/plain', buffer: Buffer.from('hello text') },
    ])
    await strip().getByRole('button', { name: 'Preview doc.pdf' }).waitFor({ state: 'visible', timeout: SLOW })
    expect(await strip().getByRole('button', { name: /^Preview / }).count()).toBe(3)
    expect(await strip().innerText()).toContain('doc.pdf')

    // PDF tile opens the preview dialog with the browser's PDF frame.
    await strip().getByRole('button', { name: 'Preview doc.pdf' }).click()
    const modal = page.locator('[data-file-preview]')
    await modal.waitFor({ state: 'visible' })
    const frame = modal.locator('[data-pdf-frame]')
    expect(await frame.getAttribute('src')).toMatch(/^data:application\/pdf;base64,/)
    await modal.getByRole('button', { name: 'Close file preview' }).click()
    await modal.waitFor({ state: 'hidden' })

    // Switching to a text-only model mid-draft blocks sending and names the
    // offending types; removing them clears the block.
    await page.getByLabel('Prompt to send').fill('Read the attachments.')
    await selectModel('DeepSeek V3.2 Chat')
    const blocked = page.locator('[data-attachment-blocked]')
    await blocked.waitFor({ state: 'visible', timeout: SLOW })
    expect(await blocked.innerText()).toContain('images or PDF files')
    expect(await page.getByRole('button', { name: 'Send' }).isDisabled()).toBe(true)
    await strip().getByRole('button', { name: 'Remove shot.png' }).click()
    expect(await blocked.innerText()).toContain('PDF files')
    await strip().getByRole('button', { name: 'Remove doc.pdf' }).click()
    await blocked.waitFor({ state: 'hidden' })
    expect(await page.getByRole('button', { name: 'Send' }).isDisabled()).toBe(false)

    // Switching back restores the attachment types and send with all three.
    await strip().getByRole('button', { name: 'Remove notes.txt' }).click()
    await selectModel(/deepseek-vision-pdf/)
    await page.waitForFunction(() => {
      const input = document.querySelector('input[type="file"]')
      const accept = input?.getAttribute('accept') ?? ''
      return accept.includes('image/*') && accept.includes('.pdf')
    })
    await fileInput().setInputFiles([
      { name: 'shot.png', mimeType: 'image/png', buffer: PNG },
      { name: 'doc.pdf', mimeType: 'application/pdf', buffer: PDF },
      { name: 'notes.txt', mimeType: 'text/plain', buffer: Buffer.from('hello text') },
    ])
    await strip().getByRole('button', { name: 'Preview notes.txt' }).waitFor({ state: 'visible', timeout: SLOW })
    await page.getByRole('button', { name: 'Send' }).click()
    const log = page.getByRole('log', { name: 'Conversation' })
    await log.getByText('Noted.', { exact: true }).waitFor({ timeout: SLOW })

    // The upstream request carried an OpenAI image_url, a file block with the
    // PDF data URL, and the text attachment.
    const messages = (lastRequest?.messages ?? []) as Array<{ role?: string; content?: unknown }>
    const lastUser = [...messages].reverse().find((m) => m.role === 'user')
    const parts = Array.isArray(lastUser?.content) ? (lastUser.content as Array<Record<string, any>>) : []
    expect(parts.some((p) => p.type === 'image_url' && String(p.image_url?.url).startsWith('data:image/png;base64,'))).toBe(true)
    const filePart = parts.find((p) => p.type === 'file')
    expect(filePart).toBeTruthy()
    expect(String(filePart?.file?.file_data)).toMatch(/^data:application\/pdf;base64,/)
    expect(filePart?.file?.filename).toBe('doc.pdf')
    expect(parts.some((p) => p.type === 'text' && String(p.text).includes('Attached file notes.txt'))).toBe(true)

    // The sent turn keeps the three tiles and previews the PDF again.
    const sent = log.locator('[data-strip="turn-attachments"]')
    await sent.waitFor({ state: 'visible' })
    expect(await sent.getByRole('button', { name: /^Preview / }).count()).toBe(3)
    await sent.getByRole('button', { name: 'Preview doc.pdf' }).click()
    await modal.waitFor({ state: 'visible' })
    expect(await modal.locator('[data-pdf-frame]').getAttribute('src')).toMatch(/^data:application\/pdf;base64,/)
    await page.keyboard.press('Escape')
    await modal.waitFor({ state: 'hidden' })
  }, 120_000)
})
