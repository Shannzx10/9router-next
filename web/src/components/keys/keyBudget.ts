import type { ApiKeyBudget, Policy } from '../../api/client'
import { formatTokenAmount } from '../../lib/tokenUnits'

// The expanded key detail's spent-vs-ceiling read. A key has two ceilings
// that look alike and are not: the policy's per-period budget (cost and/or
// tokens, measured by GET /api/keys/{id}/budget in the current window) and
// its lifetime token quota (counted from the last reset-quota stamp, which
// the list's usedTokens already reflects). The rows are built here, once, so
// the markup only renders them and the two ceilings can never be conflated
// in a template expression.

export type BudgetTone = 'ok' | 'warn' | 'danger'

export interface BudgetRow {
  id: 'cost' | 'period-tokens' | 'lifetime-tokens'
  label: string
  /** "12.3K / 250K tok" — spent against ceiling, in one glance. */
  value: string
  /** Bar fill, 0-100. Overspend reads as a full bar, never past it. */
  pct: number
  tone: BudgetTone
}

/** Whether the detail shows a budget section at all for this policy. */
export function hasQuotaOrBudget(
  policy: Pick<Policy, 'tokenQuota' | 'limitMicros' | 'limitTokens'> | null | undefined,
): boolean {
  if (!policy) return false
  return policy.tokenQuota > 0 || policy.limitMicros > 0 || policy.limitTokens > 0
}

/** Whether the policy carries a per-period ceiling worth a budget read. */
export function hasPeriodBudget(
  policy: Pick<Policy, 'limitMicros' | 'limitTokens'> | null | undefined,
): boolean {
  if (!policy) return false
  return policy.limitMicros > 0 || policy.limitTokens > 0
}

/** Spent as a percentage of ceiling, clamped to the bar. No ceiling, no fill. */
export function spentPct(spent: number, ceiling: number): number {
  if (!Number.isFinite(spent) || !Number.isFinite(ceiling) || ceiling <= 0) return 0
  return Math.min(100, Math.max(0, (spent / ceiling) * 100))
}

/**
 * Micro-dollars for a spent figure. Two decimals would read a real $0.004
 * spend as "$0.00" — indistinguishable from nothing spent — so sub-cent
 * amounts keep enough digits to stay truthful.
 */
export function formatBudgetMicros(micros: number): string {
  const usd = (Number.isFinite(micros) ? micros : 0) / 1_000_000
  if (usd !== 0 && Math.abs(usd) < 0.01) return `$${usd.toFixed(4)}`
  return `$${usd.toFixed(2)}`
}

function compactTokens(n: number): string {
  return formatTokenAmount(n) || '0'
}

// Per row, not per key: the budget read's overall status fires on whichever
// axis crossed first, and painting the other axis's bar with it would blame
// the wrong ceiling. The warn threshold is the policy's own alertPct when
// one is set, so the bar warns where the operator asked to be warned.
function toneFor(pct: number, alertPct = 0): BudgetTone {
  if (pct >= 100) return 'danger'
  if (pct >= (alertPct > 0 ? alertPct : 80)) return 'warn'
  return 'ok'
}

/**
 * The spent-vs-ceiling rows for one key. Period rows come from the budget
 * read (absent until it loads, and skipped entirely when its `note` says
 * spend is unmeasurable — a zero there would claim a fresh key); the
 * lifetime row comes from the list's usedTokens against the policy quota.
 */
export function budgetRows(
  policy: Pick<Policy, 'tokenQuota' | 'budgetPeriod'>,
  budget: ApiKeyBudget | null,
  usedTokens: number,
): BudgetRow[] {
  const rows: BudgetRow[] = []
  if (budget && !budget.note) {
    const period = budget.period || policy.budgetPeriod
    if (budget.limitMicros > 0) {
      const pct = spentPct(budget.spentMicros, budget.limitMicros)
      rows.push({
        id: 'cost',
        label: `Budget (${period})`,
        value: `${formatBudgetMicros(budget.spentMicros)} / ${formatBudgetMicros(budget.limitMicros)}`,
        pct,
        tone: toneFor(pct, budget.alertPct),
      })
    }
    if (budget.limitTokens > 0) {
      const pct = spentPct(budget.spentTokens, budget.limitTokens)
      rows.push({
        id: 'period-tokens',
        label: `Tokens (${period})`,
        value: `${compactTokens(budget.spentTokens)} / ${compactTokens(budget.limitTokens)} tok`,
        pct,
        tone: toneFor(pct, budget.alertPct),
      })
    }
  }
  if (policy.tokenQuota > 0) {
    const pct = spentPct(usedTokens, policy.tokenQuota)
    rows.push({
      id: 'lifetime-tokens',
      label: 'Lifetime quota',
      value: `${compactTokens(usedTokens)} / ${compactTokens(policy.tokenQuota)} tok`,
      pct,
      tone: toneFor(pct),
    })
  }
  return rows
}
