/**
 * Harness for the dashboard E2E suite.
 *
 * The suite drives a real `9router-next` binary against a real SQLite file and
 * a real Chromium, because the regressions it exists to catch live in the DOM.
 *
 * Every other gate in this repo is structurally blind to them: `tsc` reads
 * types, `vite build` bundles, the svelte-check ratchet counts diagnostics, and
 * `go test ./...` exercises the HTTP API without ever rendering a component. A
 * destructive action losing its confirmation dialog passes all four. That is not
 * hypothetical — collapsing the API-key row controls into a menu (#224) dropped
 * the `confirm()` on delete and regenerate, and every one of those gates stayed
 * green. The `confirm` assertions below exist so that cannot happen twice.
 */

import { spawn, type ChildProcess } from 'node:child_process'
import { existsSync, mkdtempSync, rmSync } from 'node:fs'
import { connect } from 'node:net'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'

import { chromium, type Browser, type Locator, type Page } from '@playwright/test'

/** Dashboard password for the throwaway instance. */
export const PASSWORD = 'e2e-password'

const REPO_ROOT = resolve(import.meta.dirname, '..', '..')
// The release build appends .exe on Windows and nothing elsewhere; CI runs
// this suite on ubuntu, so the name has to follow the platform or the suite
// only ever works on the machine that wrote it.
// Checked before the spawn, in startDashboard: bun reports a rejected beforeAll
// as a 5s hook timeout followed by an afterAll crash on the undefined handle,
// so one missing file used to read as six failures.
const BINARY = join(REPO_ROOT, process.platform === 'win32' ? '9router-next.exe' : '9router-next')

export interface Dashboard {
  page: Page
  baseURL: string
  /** Closes the browser and deletes the throwaway SQLite database. */
  stop: () => Promise<void>
}

/**
 * Boots the gateway on an isolated data dir and logs a Chromium session into
 * the dashboard.
 *
 * `DATA_DIR` rather than `HOME_DIR`: the binary resolves its home directory in
 * `config.ResolveDataDir` and ignores `HOME_DIR`, so a test that set it would
 * boot against the developer's real database.
 *
 * `port` is a parameter rather than a shared constant because `bun test` runs
 * each file in its own process: two suites booting on one port would race, and
 * the loser's `afterAll` would close a browser the winner was still driving.
 *
 * `options.login: false` boots the browser on `/login` without authenticating,
 * for tests about the logged-out surface (the login form and its loader).
 */
export async function startDashboard(
  port: number,
  options: { login?: boolean } = {},
): Promise<Dashboard> {
  if (!existsSync(BINARY)) {
    throw new Error(`gateway binary not found at ${BINARY}; build it before running the e2e suite`)
  }
  await assertPortFree(port)

  const dataDir = mkdtempSync(join(tmpdir(), '9router-e2e-'))
  const server = spawn(BINARY, [], {
    cwd: REPO_ROOT,
    env: {
      ...process.env,
      DATA_DIR: dataDir,
      PORT: String(port),
      INITIAL_PASSWORD: PASSWORD,
      // Token savers rewrite the prompt upstream, which would make byte-level
      // assertions on proxied bodies fail for reasons unrelated to this suite.
      RTK_ENABLED: 'false',
      CAVEMAN_ENABLED: 'false',
      PONYTAIL_ENABLED: 'false',
    },
    stdio: 'ignore',
  })

  const baseURL = `http://127.0.0.1:${port}`
  await waitForServer(baseURL, server)

  const browser: Browser = await chromium.launch()
  const page = await browser.newPage({ viewport: { width: 1440, height: 900 } })

  await page.goto(`${baseURL}/login`)
  if (options.login !== false) {
    // getByLabel('Password') also matches the "Show password" toggle button, so
    // the field is addressed by its id instead.
    await page.locator('#login-password').fill(PASSWORD)
    await page.getByRole('button', { name: 'Login', exact: true }).click()
    await page.waitForURL('**/dashboard/**')
  }

  return {
    page,
    baseURL,
    stop: async () => {
      await browser.close()
      // A plain SIGTERM leaves gateways behind on this codebase: the process
      // traps it for a graceful shutdown and hangs on a live dashboard's SSE
      // streams, so every stop() that fired mid-stream minted a zombie that
      // squatted its port. The next run on that port then "booted" against
      // the zombie's stale database (foreign keys from earlier suites, state
      // from days ago) and failed in ways the code could not explain. Kill
      // twice, then delete the directory.
      server.kill()
      const exited = new Promise<boolean>((resolve) => server.once('exit', () => resolve(true)))
      const graceful = await Promise.race([
        exited,
        new Promise<boolean>((resolve) => setTimeout(() => resolve(false), 1_000)),
      ])
      if (!graceful) server.kill('SIGKILL')
      // Windows keeps the SQLite file locked briefly after the process exits,
      // so the delete is best-effort: a leftover temp dir is not a test failure.
      try {
        rmSync(dataDir, { recursive: true, force: true })
      } catch {}
    },
  }
}

/**
 * Fails when something already answers on `port`.
 *
 * A leftover gateway from a crashed run keeps its port and its stale
 * database. The next suite on that port spawns a binary that cannot bind,
 * while the browser happily reaches the orphan: tests then fail with
 * mysteries like a UNIQUE constraint in a supposedly fresh database. Fail
 * fast, with the reason, instead.
 */
async function assertPortFree(port: number): Promise<void> {
  await new Promise<void>((resolve, reject) => {
    const socket = connect({ port, host: '127.0.0.1' })
    socket.setTimeout(500)
    socket.once('connect', () => {
      socket.destroy()
      reject(new Error(`port ${port} is already serving (leftover gateway?); kill it before running this suite`))
    })
    socket.once('timeout', () => {
      socket.destroy()
      resolve()
    })
    socket.once('error', () => {
      socket.destroy()
      resolve()
    })
  })
}

/** Resolves once the gateway answers, and fails fast if the process died. */async function waitForServer(baseURL: string, server: ChildProcess): Promise<void> {
  const deadline = Date.now() + 30_000
  while (Date.now() < deadline) {
    if (server.exitCode !== null) {
      throw new Error(`gateway exited during boot with code ${server.exitCode}`)
    }
    try {
      const res = await fetch(`${baseURL}/api/version`)
      if (res.ok) return
    } catch {
      // Not listening yet.
    }
    await delay(200)
  }
  throw new Error('gateway did not start listening within 30s')
}

/** Sleeps between gateway boot polls. */
function delay(ms: number): Promise<void> {
  const { promise, resolve } = Promise.withResolvers<void>()
  setTimeout(resolve, ms)
  return promise
}

/**
 * Creates a key through the UI and waits for its card to appear.
 *
 * A key needs a policy: the dialog preselects the first template once the
 * policy list lands, so the submit waits for that preselection — the exact
 * flow an operator's default path takes.
 */
export async function createKey(page: Page, name: string): Promise<string> {
  await page.getByRole('button', { name: 'Create Key' }).click()
  await page.getByLabel('Key Name').fill(name)
  await page.waitForFunction(
    () => (document.querySelector('#key-policy-input') as HTMLSelectElement | null)?.value,
  )
  await page.getByLabel('Key Name').press('Enter')
  await page.getByRole('button', { name: 'Done' }).click()
  await keyCard(page, name).waitFor()
  return name
}

/**
 * The card for one key. The endpoint's key list renders cards at every
 * width now — the pre-redesign table rows are gone, so every row-scoped
 * lookup in the suite moves to this one.
 */
export function keyCard(page: Page, keyName: string) {
  return page.getByRole('listitem').filter({ hasText: keyName })
}

/**
 * Polls a locator's attribute until it reaches `want`.
 *
 * Dashboard switches re-render asynchronously: after a click they follow the
 * settings write, after a reload they follow the initial fetch. An instant
 * read races both and flakes under parallel load. Polling is spelled out here
 * because bun:test has no `expect.poll`, and every saver suite needs the same
 * loop.
 */
export async function waitAttribute(
  locator: Locator,
  name: string,
  want: string,
  timeoutMs = 15_000,
): Promise<void> {
  const deadline = Date.now() + timeoutMs
  for (;;) {
    const got = await locator.getAttribute(name)
    if (got === want) return
    if (Date.now() > deadline) {
      throw new Error(`timed out waiting for ${name}="${want}" (last read: ${got})`)
    }
    await locator.page().waitForTimeout(100)
  }
}

/**
 * Opens the per-key "Actions for <name>" kebab menu on one key card.
 *
 * The destructive actions (Edit / Regenerate / Pause / Delete) live behind a
 * `more_horiz` kebab that only renders inside the card's expanded panel, so
 * the expander has to be opened first. The expander toggles — a second click
 * would collapse the card again — so the click is guarded by the button's
 * own aria-expanded state.
 */
export async function openKeyMenu(page: Page, keyName: string): Promise<void> {
  const card = keyCard(page, keyName)
  const expander = card.getByRole('button').filter({ hasText: keyName }).first()
  if ((await expander.getAttribute('aria-expanded')) !== 'true') {
    await expander.click()
  }
  await card.getByRole('button', { name: `Actions for ${keyName}` }).click()
}

/**
 * Opens the Usage trend panel on the Overview section and waits for its chart.
 *
 * The panel starts collapsed — a chevron row at the bottom of the page, the
 * way upstream draws it — so the chart, its keyboard stops and its data table
 * are not in the DOM at all until the disclosure is opened. Every assertion
 * about them has to open it first, the way a reader reaches it.
 */
export async function openUsageTrend(page: Page): Promise<void> {
  await page.getByRole('button', { name: 'Toggle Usage trend' }).click()
  await page.getByRole('img', { name: 'Usage trend chart' }).waitFor()
}
