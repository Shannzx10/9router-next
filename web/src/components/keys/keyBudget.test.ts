import { describe, expect, it } from 'bun:test'
import type { ApiKeyBudget } from '../../api/client'
import {
  budgetRows,
  formatBudgetMicros,
  hasPeriodBudget,
  hasQuotaOrBudget,
  spentPct,
} from './keyBudget'

function budget(over: Partial<ApiKeyBudget> = {}): ApiKeyBudget {
  return {
    id: 'k1',
    limitMicros: 0,
    limitTokens: 0,
    period: 'monthly',
    alertPct: 0,
    hardCutoff: false,
    armed: false,
    spentMicros: 0,
    spentTokens: 0,
    remainingMicros: 0,
    remainingTokens: 0,
    resetAt: '2027-01-01T00:00:00Z',
    status: 'ok',
    ...over,
  }
}

describe('hasQuotaOrBudget', () => {
  it('is false with no policy and for an unrestricted policy', () => {
    expect(hasQuotaOrBudget(null)).toBe(false)
    expect(hasQuotaOrBudget(undefined)).toBe(false)
    expect(hasQuotaOrBudget({ tokenQuota: 0, limitMicros: 0, limitTokens: 0 })).toBe(false)
  })

  it('is true for any single ceiling', () => {
    expect(hasQuotaOrBudget({ tokenQuota: 1, limitMicros: 0, limitTokens: 0 })).toBe(true)
    expect(hasQuotaOrBudget({ tokenQuota: 0, limitMicros: 1, limitTokens: 0 })).toBe(true)
    expect(hasQuotaOrBudget({ tokenQuota: 0, limitMicros: 0, limitTokens: 1 })).toBe(true)
  })
})

describe('hasPeriodBudget', () => {
  it('ignores the lifetime quota', () => {
    expect(hasPeriodBudget({ limitMicros: 0, limitTokens: 0 })).toBe(false)
    expect(hasPeriodBudget(null)).toBe(false)
    expect(hasPeriodBudget({ limitMicros: 1, limitTokens: 0 })).toBe(true)
  })
})

describe('spentPct', () => {
  it('clamps overspend to a full bar and guards a missing ceiling', () => {
    expect(spentPct(50, 100)).toBe(50)
    expect(spentPct(150, 100)).toBe(100)
    expect(spentPct(10, 0)).toBe(0)
    expect(spentPct(Number.NaN, 100)).toBe(0)
  })
})

describe('formatBudgetMicros', () => {
  it('keeps sub-cent spend visible instead of rounding it to $0.00', () => {
    expect(formatBudgetMicros(0)).toBe('$0.00')
    expect(formatBudgetMicros(4_000)).toBe('$0.0040')
    expect(formatBudgetMicros(10_500_000)).toBe('$10.50')
  })
})

describe('budgetRows', () => {
  const policy = { tokenQuota: 250_000, budgetPeriod: 'monthly' as const }

  it('shows period cost, period tokens and lifetime quota as separate rows', () => {
    const rows = budgetRows(
      policy,
      budget({
        armed: true,
        limitMicros: 10_000_000,
        spentMicros: 2_500_000,
        limitTokens: 1_000_000,
        spentTokens: 900_000,
        status: 'approaching',
      }),
      125_000,
    )
    expect(rows.map((r) => r.id)).toEqual(['cost', 'period-tokens', 'lifetime-tokens'])
    expect(rows[0]).toMatchObject({ label: 'Budget (monthly)', value: '$2.50 / $10.00', pct: 25, tone: 'ok' })
    expect(rows[1].tone).toBe('warn')
    expect(rows[1].pct).toBe(90)
    expect(rows[2]).toMatchObject({ label: 'Lifetime quota', pct: 50, tone: 'ok' })
  })

  it('marks an exhausted budget and a spent lifetime quota as danger', () => {
    const rows = budgetRows(
      policy,
      budget({ armed: true, limitTokens: 100, spentTokens: 100, status: 'exhausted' }),
      250_000,
    )
    expect(rows[0].tone).toBe('danger')
    expect(rows[1].tone).toBe('danger')
  })

  it('omits period rows until the budget read lands, keeping the lifetime row', () => {
    const rows = budgetRows(policy, null, 10)
    expect(rows.map((r) => r.id)).toEqual(['lifetime-tokens'])
  })

  it('omits period rows when spend is unmeasurable rather than claiming zero', () => {
    const rows = budgetRows(
      policy,
      budget({ armed: true, limitMicros: 10_000_000, note: 'hashed secret' }),
      10,
    )
    expect(rows.map((r) => r.id)).toEqual(['lifetime-tokens'])
  })

  it('has no rows for an unrestricted policy', () => {
    expect(budgetRows({ tokenQuota: 0, budgetPeriod: 'monthly' }, budget(), 999)).toEqual([])
  })
})
