import { describe, expect, test } from 'bun:test'

import { aggregateDailyQuota, quotaLevel, remainingPct } from './dailyQuota'
import type { DailyQuotaConnection } from '../../api/types'

const row = (used: number, isActive = true): DailyQuotaConnection => ({
  id: `c-${used}`,
  name: `Key ${used}`,
  isActive,
  usedEquivalents: used,
  remainingEquivalents: Math.max(2_000_000 - used, 0),
  usedPct: Math.min(100, (used / 2_000_000) * 100),
})

describe('daily quota levels', () => {
  test('remaining share decides the tone', () => {
    // Yellow under 20% remaining, red under 5%.
    expect(quotaLevel(80)).toBe('ok')
    expect(quotaLevel(20)).toBe('ok')
    expect(quotaLevel(19.9)).toBe('low')
    expect(quotaLevel(5)).toBe('low')
    expect(quotaLevel(4.9)).toBe('critical')
    expect(quotaLevel(0)).toBe('critical')
  })

  test('remaining is the complement of used, clamped', () => {
    expect(remainingPct(0)).toBe(100)
    expect(remainingPct(42.5)).toBe(57.5)
    expect(remainingPct(100)).toBe(0)
    expect(remainingPct(130)).toBe(0)
    expect(remainingPct(-10)).toBe(100)
  })
})

describe('aggregate daily quota', () => {
  test('sums every account against N times the per-account limit', () => {
    const totals = aggregateDailyQuota([row(500_000), row(1_500_000), row(0, false)], 2_000_000)
    expect(totals.used).toBe(2_000_000)
    expect(totals.limit).toBe(6_000_000)
    expect(totals.remaining).toBe(4_000_000)
    expect(Math.round(totals.usedPct * 100) / 100).toBe(33.33)
    expect(totals.keyCount).toBe(3)
    expect(totals.activeCount).toBe(2)
  })

  test('empty provider and overspend clamp honestly', () => {
    expect(aggregateDailyQuota([], 2_000_000).remaining).toBe(0)
    expect(aggregateDailyQuota([], 2_000_000).usedPct).toBe(0)
    const over = aggregateDailyQuota([row(2_500_000)], 2_000_000)
    expect(over.remaining).toBe(0)
    expect(over.usedPct).toBe(100)
  })
})
