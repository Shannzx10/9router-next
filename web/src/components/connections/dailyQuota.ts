import type { DailyQuotaConnection } from '../../api/types'

/** Severity of a free daily allowance, from the share left. */
export type QuotaLevel = 'ok' | 'low' | 'critical'

/**
 * The operator's thresholds: yellow warning under 20% REMAINING, red under
 * 5%. Remaining, not used, is what decides a tone here: at 95% used the next
 * request may already be refused.
 */
export function quotaLevel(remainingPct: number): QuotaLevel {
  if (remainingPct < 5) return 'critical'
  if (remainingPct < 20) return 'low'
  return 'ok'
}

/** Share of the allowance left, clamped to 0..100. */
export function remainingPct(usedPct: number): number {
  return Math.min(100, Math.max(0, 100 - usedPct))
}

/** One provider's whole allowance: every account's share summed. */
export interface DailyQuotaTotals {
  used: number
  /** Per-account limit times the number of accounts. */
  limit: number
  remaining: number
  usedPct: number
  activeCount: number
  keyCount: number
}

/**
 * Sums the per-account rows. The quota is per account per model, so N
 * accounts hold N times the single-account allowance; a connection with no
 * usage still contributes its full share.
 */
export function aggregateDailyQuota(
  connections: DailyQuotaConnection[],
  perAccountLimit: number,
): DailyQuotaTotals {
  const used = connections.reduce((sum, c) => sum + c.usedEquivalents, 0)
  const limit = perAccountLimit * connections.length
  return {
    used,
    limit,
    remaining: Math.max(limit - used, 0),
    usedPct: limit > 0 ? Math.min(100, (used / limit) * 100) : 0,
    activeCount: connections.filter((c) => c.isActive).length,
    keyCount: connections.length,
  }
}
