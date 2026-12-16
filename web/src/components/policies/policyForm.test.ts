import { describe, expect, it } from 'bun:test'
import type { Policy } from '../../api/types'
import {
  draftFromPolicy,
  duplicateName,
  emptyPolicyDraft,
  formatMicros,
  groupPolicies,
  microsToUsdText,
  parseModelAccess,
  policyInputFromDraft,
  policySummaryChips,
  usdTextToMicros,
} from './policyForm'

function policy(overrides: Partial<Policy> = {}): Policy {
  return {
    id: 'pol_1',
    name: 'Buyer',
    description: '',
    isTemplate: false,
    keyCount: 0,
    rateLimitRpm: 0,
    rateLimitRph: 0,
    rateLimitRpd: 0,
    rateLimitTpm: 0,
    rateLimitConcurrency: 0,
    queueTimeoutMs: 0,
    tokenQuota: 0,
    contextLimit: 0,
    limitMicros: 0,
    limitTokens: 0,
    budgetPeriod: 'monthly',
    alertPct: 0,
    hardCutoff: false,
    expiryDays: 0,
    modelAccess: [],
    createdAt: '',
    updatedAt: '',
    ...overrides,
  }
}

describe('usd conversion', () => {
  it('round-trips dollars and micro-dollars', () => {
    expect(usdTextToMicros('10')).toBe(10_000_000)
    expect(usdTextToMicros('25.50')).toBe(25_500_000)
    expect(usdTextToMicros('')).toBe(0)
    expect(microsToUsdText(10_000_000)).toBe('10')
    expect(microsToUsdText(25_500_000)).toBe('25.5')
    expect(microsToUsdText(0)).toBe('')
  })

  it('refuses a negative or unreadable amount instead of storing 0', () => {
    expect(usdTextToMicros('-5')).toBeNull()
    expect(usdTextToMicros('ten')).toBeNull()
  })

  it('formats micros for display', () => {
    expect(formatMicros(10_000_000)).toBe('$10')
    expect(formatMicros(10_500_000)).toBe('$10.50')
  })
})

describe('policyInputFromDraft', () => {
  it('parses M/K token scales and every numeric field', () => {
    const draft = {
      ...emptyPolicyDraft(),
      name: '  Buyer  ',
      rateLimitRpm: '60',
      rateLimitTpm: '500K',
      tokenQuota: '10M',
      contextLimit: '200K',
      budgetUsd: '10',
      limitTokens: '2M',
      alertPct: '80',
      hardCutoff: true,
      expiryDays: '30',
      modelAccess: 'openai/*\n!openai/gpt-5*\n\n anthropic/* ',
    }
    const result = policyInputFromDraft(draft)
    expect(result.ok).toBe(true)
    if (!result.ok) return
    expect(result.input.name).toBe('Buyer')
    expect(result.input.rateLimitRpm).toBe(60)
    expect(result.input.rateLimitTpm).toBe(500_000)
    expect(result.input.tokenQuota).toBe(10_000_000)
    expect(result.input.contextLimit).toBe(200_000)
    expect(result.input.limitMicros).toBe(10_000_000)
    expect(result.input.limitTokens).toBe(2_000_000)
    expect(result.input.alertPct).toBe(80)
    expect(result.input.hardCutoff).toBe(true)
    expect(result.input.expiryDays).toBe(30)
    expect(result.input.modelAccess).toEqual(['openai/*', '!openai/gpt-5*', 'anthropic/*'])
  })

  it('blank fields mean no limit', () => {
    const result = policyInputFromDraft({ ...emptyPolicyDraft(), name: 'Open' })
    expect(result.ok).toBe(true)
    if (!result.ok) return
    expect(result.input.rateLimitRpm).toBe(0)
    expect(result.input.limitMicros).toBe(0)
    expect(result.input.modelAccess).toEqual([])
  })

  it('requires a name', () => {
    const result = policyInputFromDraft(emptyPolicyDraft())
    expect(result.ok).toBe(false)
  })

  it('rejects negatives, fractions and unreadable token amounts', () => {
    for (const patch of [
      { rateLimitRpm: '-1' },
      { rateLimitConcurrency: '1.5' },
      { tokenQuota: 'lots' },
      { budgetUsd: '-10' },
      { expiryDays: 'soon' },
    ]) {
      const result = policyInputFromDraft({ ...emptyPolicyDraft(), name: 'X', ...patch })
      expect(result.ok).toBe(false)
    }
  })

  it('caps alertPct at 100', () => {
    const bad = policyInputFromDraft({ ...emptyPolicyDraft(), name: 'X', alertPct: '101' })
    expect(bad.ok).toBe(false)
    const good = policyInputFromDraft({ ...emptyPolicyDraft(), name: 'X', alertPct: '100' })
    expect(good.ok).toBe(true)
  })
})

describe('draftFromPolicy', () => {
  it('round-trips a stored policy back to the same input', () => {
    const stored = policy({
      description: 'Resale',
      rateLimitRpm: 60,
      rateLimitTpm: 500_000,
      tokenQuota: 10_000_000,
      contextLimit: 200_000,
      limitMicros: 10_000_000,
      limitTokens: 2_000_000,
      budgetPeriod: 'weekly',
      alertPct: 80,
      hardCutoff: true,
      expiryDays: 30,
      modelAccess: ['openai/*', '!openai/gpt-5*'],
    })
    const result = policyInputFromDraft(draftFromPolicy(stored))
    expect(result.ok).toBe(true)
    if (!result.ok) return
    expect(result.input).toEqual({
      name: stored.name,
      description: stored.description,
      rateLimitRpm: 60,
      rateLimitRph: 0,
      rateLimitRpd: 0,
      rateLimitTpm: 500_000,
      rateLimitConcurrency: 0,
      queueTimeoutMs: 0,
      tokenQuota: 10_000_000,
      contextLimit: 200_000,
      limitMicros: 10_000_000,
      limitTokens: 2_000_000,
      budgetPeriod: 'weekly',
      alertPct: 80,
      hardCutoff: true,
      expiryDays: 30,
      modelAccess: ['openai/*', '!openai/gpt-5*'],
    })
  })
})

describe('parseModelAccess', () => {
  it('keeps deny patterns and drops blank lines', () => {
    expect(parseModelAccess(' a/* \n\n!b/*\n')).toEqual(['a/*', '!b/*'])
    expect(parseModelAccess('')).toEqual([])
  })
})

describe('policySummaryChips', () => {
  it('shows only the limits that are set', () => {
    const chips = policySummaryChips(
      policy({ rateLimitRpm: 60, limitMicros: 10_000_000, expiryDays: 30 }),
    ).map((c) => c.label)
    expect(chips).toEqual(['60 RPM', '$10/month', 'Keys expire in 30d'])
  })

  it('an unrestricted policy reads as No limits', () => {
    expect(policySummaryChips(policy()).map((c) => c.label)).toEqual(['No limits'])
  })

  it('counts model patterns and calls out denies', () => {
    const chips = policySummaryChips(policy({ modelAccess: ['a/*', '!b/*'] })).map((c) => c.label)
    expect(chips).toContain('2 model patterns (1 deny)')
  })

  it('hard cutoff and alert only show beside a budget', () => {
    const bare = policySummaryChips(policy({ hardCutoff: true, alertPct: 80 })).map((c) => c.label)
    expect(bare).toEqual(['No limits'])
    const armed = policySummaryChips(
      policy({ hardCutoff: true, alertPct: 80, limitTokens: 1_000_000 }),
    ).map((c) => c.label)
    expect(armed).toContain('Hard cutoff')
    expect(armed).toContain('Alert at 80%')
  })
})

describe('groupPolicies / duplicateName', () => {
  it('splits templates from mine, each by name', () => {
    const { templates, mine } = groupPolicies([
      policy({ id: '1', name: 'Zeta' }),
      policy({ id: '2', name: 'Template B', isTemplate: true }),
      policy({ id: '3', name: 'Alpha' }),
      policy({ id: '4', name: 'Template A', isTemplate: true }),
    ])
    expect(templates.map((p) => p.name)).toEqual(['Template A', 'Template B'])
    expect(mine.map((p) => p.name)).toEqual(['Alpha', 'Zeta'])
  })

  it('offers a copy name that is not taken', () => {
    const source = policy({ name: 'Buyer' })
    expect(duplicateName(source, [source])).toBe('Buyer copy')
    expect(duplicateName(source, [source, policy({ id: '2', name: 'Buyer copy' })])).toBe(
      'Buyer copy 2',
    )
  })
})
