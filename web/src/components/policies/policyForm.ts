// Policy form logic, kept pure so it can be unit-tested without a DOM.
//
// A policy is edited as text: token amounts read as scales ("10M"), the cost
// budget as dollars, model access as one pattern per line. The draft below is
// that text form; policyInputFromDraft is the one place it becomes the wire
// shape, and it refuses anything it cannot read exactly — a limit silently
// stored as 0 reads as "unlimited", the opposite of what was typed.

import type { BudgetPeriod, Policy, PolicyInput } from '../../api/types'
import { formatTokenAmount, parseTokenAmount } from '../../lib/tokenUnits'

export const BUDGET_PERIODS: { value: BudgetPeriod; label: string }[] = [
  { value: 'daily', label: 'Daily' },
  { value: 'weekly', label: 'Weekly' },
  { value: 'monthly', label: 'Monthly' },
  { value: 'total', label: 'Total (never resets)' },
]

export function isBudgetPeriod(value: string): value is BudgetPeriod {
  return BUDGET_PERIODS.some((p) => p.value === value)
}

/** The editable text form of a policy. Blank numeric fields mean "no limit". */
export interface PolicyDraft {
  name: string
  description: string
  rateLimitRpm: string
  rateLimitRph: string
  rateLimitRpd: string
  rateLimitTpm: string
  rateLimitConcurrency: string
  queueTimeoutMs: string
  tokenQuota: string
  contextLimit: string
  /** Dollars, as typed ("25", "25.50"). Converted to limitMicros on save. */
  budgetUsd: string
  limitTokens: string
  budgetPeriod: BudgetPeriod
  alertPct: string
  hardCutoff: boolean
  expiryDays: string
  /** One pattern per line; a leading `!` denies. Blank means all models. */
  modelAccess: string
}

function numText(value: number): string {
  return value > 0 ? String(value) : ''
}

/** Micro-dollars to the dollar text the form shows, without trailing zeros. */
export function microsToUsdText(micros: number): string {
  if (!Number.isFinite(micros) || micros <= 0) return ''
  return String(micros / 1_000_000)
}

/** Dollar text to micro-dollars; null when it is not a non-negative amount. */
export function usdTextToMicros(raw: string): number | null {
  const text = raw.trim()
  if (!text) return 0
  const usd = Number(text)
  if (!Number.isFinite(usd) || usd < 0) return null
  return Math.round(usd * 1_000_000)
}

export function emptyPolicyDraft(): PolicyDraft {
  return {
    name: '',
    description: '',
    rateLimitRpm: '',
    rateLimitRph: '',
    rateLimitRpd: '',
    rateLimitTpm: '',
    rateLimitConcurrency: '',
    queueTimeoutMs: '',
    tokenQuota: '',
    contextLimit: '',
    budgetUsd: '',
    limitTokens: '',
    budgetPeriod: 'monthly',
    alertPct: '',
    hardCutoff: false,
    expiryDays: '',
    modelAccess: '',
  }
}

export function draftFromPolicy(policy: Policy): PolicyDraft {
  return {
    name: policy.name,
    description: policy.description ?? '',
    rateLimitRpm: numText(policy.rateLimitRpm),
    rateLimitRph: numText(policy.rateLimitRph),
    rateLimitRpd: numText(policy.rateLimitRpd),
    rateLimitTpm: formatTokenAmount(policy.rateLimitTpm),
    rateLimitConcurrency: numText(policy.rateLimitConcurrency),
    queueTimeoutMs: numText(policy.queueTimeoutMs),
    tokenQuota: formatTokenAmount(policy.tokenQuota),
    contextLimit: formatTokenAmount(policy.contextLimit),
    budgetUsd: microsToUsdText(policy.limitMicros),
    limitTokens: formatTokenAmount(policy.limitTokens),
    budgetPeriod: isBudgetPeriod(policy.budgetPeriod) ? policy.budgetPeriod : 'monthly',
    alertPct: numText(policy.alertPct),
    hardCutoff: policy.hardCutoff,
    expiryDays: numText(policy.expiryDays),
    modelAccess: (policy.modelAccess ?? []).join('\n'),
  }
}

/** One pattern per line, trimmed, blanks dropped, order kept. */
export function parseModelAccess(raw: string): string[] {
  return raw
    .split('\n')
    .map((line) => line.trim())
    .filter(Boolean)
}

export type PolicyDraftResult =
  | { ok: true; input: PolicyInput }
  | { ok: false; error: string }

function wholeNumber(raw: string, label: string): number | string {
  const text = raw.trim()
  if (!text) return 0
  const value = Number(text)
  if (!Number.isInteger(value) || value < 0) {
    return `${label} must be a whole number, or left blank for no limit.`
  }
  return value
}

function tokenAmount(raw: string, label: string): number | string {
  const text = raw.trim()
  if (!text) return 0
  const value = parseTokenAmount(text)
  if (value === null) {
    return `${label} is not a token amount. Use a number, or a scale like 500K, 2M or 1B.`
  }
  return value
}

/**
 * The draft as the wire shape, or the first problem with it. Every numeric
 * field is non-negative; alertPct is additionally capped at 100.
 */
export function policyInputFromDraft(draft: PolicyDraft): PolicyDraftResult {
  const name = draft.name.trim()
  if (!name) return { ok: false, error: 'A policy needs a name.' }

  const fields: [keyof PolicyDraft, string, 'whole' | 'tokens'][] = [
    ['rateLimitRpm', 'Requests per minute', 'whole'],
    ['rateLimitRph', 'Requests per hour', 'whole'],
    ['rateLimitRpd', 'Requests per day', 'whole'],
    ['rateLimitTpm', 'Tokens per minute', 'tokens'],
    ['rateLimitConcurrency', 'Concurrency', 'whole'],
    ['queueTimeoutMs', 'Queue timeout', 'whole'],
    ['tokenQuota', 'Lifetime token quota', 'tokens'],
    ['contextLimit', 'Context limit', 'tokens'],
    ['limitTokens', 'Budget tokens per period', 'tokens'],
    ['alertPct', 'Alert at', 'whole'],
    ['expiryDays', 'Key expiry', 'whole'],
  ]
  const numbers = {} as Record<string, number>
  for (const [key, label, kind] of fields) {
    const raw = draft[key] as string
    const value = kind === 'tokens' ? tokenAmount(raw, label) : wholeNumber(raw, label)
    if (typeof value === 'string') return { ok: false, error: value }
    numbers[key] = value
  }
  if (numbers.alertPct > 100) {
    return { ok: false, error: 'Alert at must be between 0 and 100 (% of budget).' }
  }

  const limitMicros = usdTextToMicros(draft.budgetUsd)
  if (limitMicros === null) {
    return { ok: false, error: 'Budget (USD) must be a number like 25 or 25.50, or left blank.' }
  }

  return {
    ok: true,
    input: {
      name,
      description: draft.description.trim(),
      rateLimitRpm: numbers.rateLimitRpm,
      rateLimitRph: numbers.rateLimitRph,
      rateLimitRpd: numbers.rateLimitRpd,
      rateLimitTpm: numbers.rateLimitTpm,
      rateLimitConcurrency: numbers.rateLimitConcurrency,
      queueTimeoutMs: numbers.queueTimeoutMs,
      tokenQuota: numbers.tokenQuota,
      contextLimit: numbers.contextLimit,
      limitMicros,
      limitTokens: numbers.limitTokens,
      budgetPeriod: draft.budgetPeriod,
      alertPct: numbers.alertPct,
      hardCutoff: draft.hardCutoff,
      expiryDays: numbers.expiryDays,
      modelAccess: parseModelAccess(draft.modelAccess),
    },
  }
}

/** Micro-dollars as a dollar figure for display ("$10", "$10.50"). */
export function formatMicros(micros: number): string {
  const usd = micros / 1_000_000
  return `$${Number.isInteger(usd) ? usd.toLocaleString() : usd.toFixed(2)}`
}

function compact(value: number): string {
  return formatTokenAmount(value) || String(value)
}

export interface PolicyChip {
  label: string
  tone: 'info' | 'warn'
}

/**
 * The active limits of a policy as summary chips — only what is actually set,
 * so an unrestricted policy reads as one "No limits" chip instead of a wall
 * of zeros. Shared by the policy cards and every policy picker, so a policy
 * describes itself the same way wherever it is chosen.
 */
export function policySummaryChips(policy: Policy): PolicyChip[] {
  const chips: PolicyChip[] = []
  const period = isBudgetPeriod(policy.budgetPeriod) ? policy.budgetPeriod : 'monthly'
  const per = period === 'total' ? 'total' : `/${period === 'daily' ? 'day' : period === 'weekly' ? 'week' : 'month'}`

  if (policy.rateLimitRpm > 0) chips.push({ label: `${policy.rateLimitRpm.toLocaleString()} RPM`, tone: 'info' })
  if (policy.rateLimitRph > 0) chips.push({ label: `${policy.rateLimitRph.toLocaleString()} req/hour`, tone: 'info' })
  if (policy.rateLimitRpd > 0) chips.push({ label: `${policy.rateLimitRpd.toLocaleString()} req/day`, tone: 'info' })
  if (policy.rateLimitTpm > 0) chips.push({ label: `${compact(policy.rateLimitTpm)} tok/min`, tone: 'info' })
  if (policy.rateLimitConcurrency > 0)
    chips.push({ label: `${policy.rateLimitConcurrency} concurrent`, tone: 'info' })
  if (policy.limitMicros > 0)
    chips.push({ label: `${formatMicros(policy.limitMicros)}${per === 'total' ? ' budget' : per}`, tone: 'info' })
  if (policy.limitTokens > 0)
    chips.push({ label: `${compact(policy.limitTokens)} tok${per === 'total' ? ' budget' : per}`, tone: 'info' })
  if (policy.tokenQuota > 0) chips.push({ label: `${compact(policy.tokenQuota)} tok lifetime`, tone: 'info' })
  if (policy.contextLimit > 0) chips.push({ label: `${compact(policy.contextLimit)} ctx`, tone: 'info' })
  const patterns = policy.modelAccess ?? []
  if (patterns.length > 0) {
    const denied = patterns.filter((p) => p.startsWith('!')).length
    chips.push({
      label: `${patterns.length} model pattern${patterns.length === 1 ? '' : 's'}${denied > 0 ? ` (${denied} deny)` : ''}`,
      tone: 'info',
    })
  }
  if (policy.expiryDays > 0)
    chips.push({ label: `Keys expire in ${policy.expiryDays}d`, tone: 'info' })
  if (policy.hardCutoff && (policy.limitMicros > 0 || policy.limitTokens > 0))
    chips.push({ label: 'Hard cutoff', tone: 'warn' })
  if (policy.alertPct > 0 && (policy.limitMicros > 0 || policy.limitTokens > 0))
    chips.push({ label: `Alert at ${policy.alertPct}%`, tone: 'info' })

  if (chips.length === 0) chips.push({ label: 'No limits', tone: 'warn' })
  return chips
}

/** Templates first, then the operator's own — the order every surface lists. */
export function groupPolicies(policies: Policy[]): { templates: Policy[]; mine: Policy[] } {
  const byName = (a: Policy, b: Policy) => a.name.localeCompare(b.name)
  return {
    templates: policies.filter((p) => p.isTemplate).sort(byName),
    mine: policies.filter((p) => !p.isTemplate).sort(byName),
  }
}

/** The name a duplicate is offered under: "X copy", then "X copy 2", … */
export function duplicateName(policy: Policy, existing: Policy[]): string {
  const taken = new Set(existing.map((p) => p.name))
  const base = `${policy.name} copy`
  if (!taken.has(base)) return base
  let n = 2
  while (taken.has(`${base} ${n}`)) n += 1
  return `${base} ${n}`
}
