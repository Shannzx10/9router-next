import { describe, expect, test } from 'bun:test'
import type { MlaiUsageConnection } from '../../api/types'
import { aggregateMlaiUsage, earliestMlaiRunExpiry } from './mlaiUsage'

const row = (over: Partial<MlaiUsageConnection> = {}): MlaiUsageConnection => ({
  id: 'conn-1',
  name: 'ML AI',
  isActive: true,
  used: 0,
  cached: 0,
  remaining: 40_000_000,
  usedPct: 0,
  runStartedAt: '2026-12-19T00:00:00Z',
  expiresAt: '2026-12-19T12:00:00Z',
  ...over,
})

describe('aggregateMlaiUsage', () => {
  test('each connection carries its own 40M run budget', () => {
    const totals = aggregateMlaiUsage(
      [row({ id: 'a', used: 10_000_000, remaining: 30_000_000, usedPct: 25 }), row({ id: 'b', used: 0, usedPct: 0 })],
      40_000_000,
    )
    expect(totals.used).toBe(10_000_000)
    expect(totals.limit).toBe(80_000_000)
    expect(totals.remaining).toBe(70_000_000)
    expect(totals.usedPct).toBe(12.5)
    expect(totals.activeCount).toBe(2)
    expect(totals.connectionCount).toBe(2)
  })
  test('sums cached prompt reads separately from budget usage', () => {
    const totals = aggregateMlaiUsage(
      [
        row({ id: 'a', used: 4_000_000, cached: 88_000_000, remaining: 36_000_000, usedPct: 10 }),
        row({ id: 'b', used: 1_000_000, cached: 2_000_000, remaining: 39_000_000, usedPct: 2.5 }),
      ],
      40_000_000,
    )
    expect(totals.used).toBe(5_000_000)
    expect(totals.cached).toBe(90_000_000)
    expect(totals.usedPct).toBe(6.25)
  })
  test('empty list is zero, not NaN', () => {
    const totals = aggregateMlaiUsage([], 40_000_000)
    expect(totals.used).toBe(0)
    expect(totals.limit).toBe(0)
    expect(totals.usedPct).toBe(0)
  })
  test('over-budget usage clamps percent and remaining', () => {
    const totals = aggregateMlaiUsage([row({ used: 50_000_000, remaining: 0, usedPct: 100 })], 40_000_000)
    expect(totals.usedPct).toBe(100)
    expect(totals.remaining).toBe(0)
  })
})

describe('earliestMlaiRunExpiry', () => {
  test('returns the soonest valid expiry', () => {
    const got = earliestMlaiRunExpiry([
      row({ id: 'a', expiresAt: '2026-12-19T14:00:00Z' }),
      row({ id: 'b', expiresAt: '2026-12-19T12:00:00Z' }),
      row({ id: 'c', expiresAt: undefined }),
    ])
    expect(got).toBe('2026-12-19T12:00:00.000Z')
  })
  test('returns null when no connection carries an expiry', () => {
    expect(earliestMlaiRunExpiry([row({ expiresAt: undefined })])).toBeNull()
  })
})
