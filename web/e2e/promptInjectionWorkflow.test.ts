/**
 * Prompt Injection workflow: the parts of the page that only exist in the DOM.
 *
 * Four behaviours shipped together on this screen and none of them is visible
 * to a type-check or a unit test:
 *  - the editor refuses an invalid form inline, before any request is sent;
 *  - the stack preview resolves a request through the same order the engine
 *    uses (global → key → variant → model → key + model) and shows the text;
 *  - the section bulk menu disables/enables every listed row;
 *  - export writes a bundle and import re-applies it through the save
 *    endpoints.
 *
 * The data is seeded through the real API after login so the page is not
 * assumed to ship demo rows.
 */

import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { readFile } from 'node:fs/promises'

import { startDashboard, type Dashboard } from './harness'

const SLOW = 60_000
const MODEL = 'openai/gpt-4o-mini'

let app: Dashboard
let page: Dashboard['page']

beforeAll(async () => {
  app = await startDashboard(20534)
  page = app.page
}, SLOW)

afterAll(async () => {
  await app?.stop()
})

async function seed(): Promise<void> {
  const result = await page.evaluate(
    async ({ model }) => {
      const put = (url: string, body: unknown) =>
        fetch(url, {
          method: 'PUT',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(body),
        })
      const responses = await Promise.all([
        put('/api/prompt-injection/global', {
          mode: 'single',
          content: 'Always answer in British English.',
          position: 'prepend',
          enabled: true,
        }),
        put('/api/prompt-injection/models', {
          model,
          mode: 'single',
          content: 'Model scope prompt.',
          position: 'append',
          enabled: true,
        }),
        put('/api/prompt-injection/variants', {
          name: 'stack-demo',
          model,
          mode: 'single',
          content: 'Variant prompt for stack preview.',
          position: 'append',
          enabled: true,
        }),
        put('/api/prompt-injection/templates', {
          name: 'E2E template',
          mode: 'single',
          content: 'Template body.',
          position: 'prepend',
          enabled: true,
        }),
      ])
      return responses.map((r) => r.status)
    },
    { model: MODEL }
  )
  expect(result).toEqual([200, 200, 200, 200])
}

describe('prompt injection workflow', () => {
  beforeAll(async () => {
    await page.goto(`${app.baseURL}/dashboard/prompt-injection`)
    await page.getByRole('button', { name: 'New variant' }).waitFor({ timeout: 30_000 })
    await seed()
    // A reload is what makes the seeded rows part of the rendered document.
    await page.reload()
    await page.getByText('stack-demo', { exact: true }).waitFor()
  }, SLOW)

  test('the editor reports an invalid form inline and stays open', async () => {
    await page.getByRole('button', { name: 'New variant' }).click()
    await page.getByRole('button', { name: 'Create', exact: true }).click()

    await page.getByText('Give the variant a name.', { exact: true }).waitFor()
    // The modal is still open: the save never fired.
    expect(await page.locator('#pi-variant-name').isVisible()).toBe(true)
    expect(await page.getByText('Write the prompt this injection attaches.', { exact: true }).isVisible()).toBe(true)

    await page.locator('#pi-variant-name').fill('bad/name')
    await page.getByText('The variant name cannot contain “/”.', { exact: true }).waitFor()

    await page.getByRole('button', { name: 'Cancel' }).click()
    await page.locator('#pi-variant-name').waitFor({ state: 'detached' })
  }, SLOW)

  test('the stack preview resolves a variant pick to its backing model', async () => {
    await page.getByRole('button', { name: 'Preview request stack' }).click()
    const dialog = page.locator('.fixed.inset-0').last()
    await dialog.getByRole('heading', { name: 'Stack preview' }).waitFor()

    // The global scope always applies, before any requested model.
    await dialog.getByText('Global injection', { exact: true }).waitFor()

    const picker = dialog.locator('input[placeholder="variant name or provider/model"]')
    await picker.fill('stack-demo')
    await dialog.getByText('Variant', { exact: true }).waitFor()
    await dialog.getByText('Variant prompt for stack preview.', { exact: true }).first().waitFor()
    // A variant pick suppresses the raw model scopes.
    expect(await dialog.getByText('Model', { exact: true }).count()).toBe(0)

    await picker.fill(MODEL)
    await dialog.getByText('Model', { exact: true }).waitFor()
    await dialog.getByText('Model scope prompt.', { exact: true }).first().waitFor()

    await dialog.locator('.border-t').getByRole('button', { name: 'Close', exact: true }).click()
    await dialog.waitFor({ state: 'detached' })
  }, SLOW)

  test('the section bulk menu disables and re-enables every listed variant', async () => {
    await page.getByRole('button', { name: 'Bulk actions for Variants' }).click()
    await page.getByRole('menuitem', { name: 'Disable all' }).click()
    await page.getByText('disabled', { exact: true }).waitFor()

    const disabled = await page.evaluate(async () => {
      const doc = (await (await fetch('/api/prompt-injection')).json()) as {
        variants: Record<string, { enabled: boolean }>
      }
      return doc.variants['stack-demo']?.enabled
    })
    expect(disabled).toBe(false)

    await page.getByRole('button', { name: 'Bulk actions for Variants' }).click()
    await page.getByRole('menuitem', { name: 'Enable all' }).click()
    await page.getByText('disabled', { exact: true }).waitFor({ state: 'detached' })
  }, SLOW)

  test('export writes the bundle and import re-applies it', async () => {
    await page.getByRole('button', { name: 'Prompt injection data' }).click()
    const downloadPromise = page.waitForEvent('download')
    await page.getByRole('menuitem', { name: 'Export JSON' }).click()
    const download = await downloadPromise
    const file = await download.path()
    if (!file) throw new Error('export produced no file')
    const bundle = JSON.parse(await readFile(file, 'utf8')) as {
      kind: string
      version: number
      variants: Record<string, { model: string; content: string }>
      models: Record<string, { content: string }>
    }
    expect(bundle.kind).toBe('9router-next.prompt-injection')
    expect(bundle.version).toBe(1)
    expect(bundle.variants['stack-demo']?.model).toBe(MODEL)

    // Import the same bundle with one coordinate changed, so a row that only
    // exists after the import proves the write path ran.
    bundle.models['openai/gpt-4o'] = {
      ...(bundle.models[MODEL] ?? {}),
      content: 'Imported model prompt.',
    } as (typeof bundle.models)[string]

    await page.locator('input[type="file"]').setInputFiles({
      name: 'prompt-injection.json',
      mimeType: 'application/json',
      buffer: Buffer.from(JSON.stringify(bundle)),
    })

    const confirm = page.locator('.fixed.inset-0').last()
    await confirm.getByRole('heading', { name: 'Import' }).waitFor()
    await confirm.getByRole('button', { name: 'Import', exact: true }).click()
    await page.getByText('Imported', { exact: true }).waitFor()

    const imported = await page.evaluate(async () => {
      const doc = (await (await fetch('/api/prompt-injection')).json()) as {
        prompts: Record<string, { content: string }>
      }
      return doc.prompts['openai/gpt-4o']?.content
    })
    expect(imported).toBe('Imported model prompt.')
  }, SLOW)
})
