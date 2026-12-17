/**
 * The e2e suite boots one real gateway binary per test file, and `bun test`
 * runs those files concurrently — two files declaring the same port means one
 * gateway cannot bind while the winner is still serving, so every test in the
 * loser's file fails with mass beforeAll/hook errors that read like browser
 * flake. The suite hit exactly that: nine port values were shared by two or
 * three files each (20451..20503), which is what a local full-suite run
 * reports as dozens of instant failures while a lucky CI timing hides it.
 *
 * The convention this pins: a fixed port is a per-file constant, and every
 * `PORT`/`UPSTREAM_PORT` value across the suite must be globally unique — the
 * upstream fakes bind TCP too, so they join the same namespace. The CI shards
 * currently run e2e with `continue-on-error`, which is why drift here never
 * showed up as a red job: this meta-test makes it a deterministic failure
 * before any gateway spawns, instead of a timing-dependent one after.
 */
import { readFileSync, readdirSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, test } from 'bun:test'

const E2E_DIR = import.meta.dir

/** port value -> files declaring it, for both bindable namespaces. */
function portDeclarations(): Map<number, string[]> {
  const byPort = new Map<number, string[]>()
  for (const file of readdirSync(E2E_DIR).filter((f) => f.endsWith('.test.ts'))) {
    const source = readFileSync(join(E2E_DIR, file), 'utf8')
    // Both shapes bind a port: the per-file constant and an inline
    // startDashboard(N) literal (requestDetailModal used the latter and was
    // invisible here while colliding with autoPingSchedule).
    for (const match of source.matchAll(/const (?:UPSTREAM_)?PORT = (\d+)|startDashboard\((\d+)\)/g)) {
      const port = Number(match[1] ?? match[2])
      byPort.set(port, [...(byPort.get(port) ?? []), file])
    }
  }
  return byPort
}

describe('e2e port allocation', () => {
  test('every fixed port in the suite is unique across all test files', () => {
    const duplicates = [...portDeclarations()]
      .filter(([, files]) => files.length > 1)
      .map(([port, files]) => `${port}: ${files.join(', ')}`)
    expect(duplicates).toEqual([])
  })
})
