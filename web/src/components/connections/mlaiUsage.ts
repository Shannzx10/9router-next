import type { MlaiUsageConnection } from '../../api/types'

/** One provider's summed estimate across every ML AI connection. */
export interface MlaiUsageTotals {
  used: number
  /** Cached prompt tokens reused across connections (excluded from used). */
  cached: number
  /** One run budget times the number of connections. */
  limit: number
  remaining: number
  usedPct: number
  activeCount: number
  connectionCount: number
}

/**
 * Sums the per-connection estimates. Each connection is its own run token with
 * a full per-run budget, so N connections hold N budgets.
 */
export function aggregateMlaiUsage(
  connections: MlaiUsageConnection[],
  perRunLimit: number,
): MlaiUsageTotals {
  const used = connections.reduce((sum, c) => sum + c.used, 0)
  const cached = connections.reduce((sum, c) => sum + (c.cached ?? 0), 0)
  const limit = perRunLimit * connections.length
  return {
    used,
    cached,
    limit,
    remaining: Math.max(limit - used, 0),
    usedPct: limit > 0 ? Math.min(100, (used / limit) * 100) : 0,
    activeCount: connections.filter((c) => c.isActive).length,
    connectionCount: connections.length,
  }
}

/** Soonest expiry among connections that carry one, or null. */
export function earliestMlaiRunExpiry(connections: MlaiUsageConnection[]): string | null {
  let earliest: number | null = null
  for (const c of connections) {
    if (!c.expiresAt) continue
    const t = Date.parse(c.expiresAt)
    if (!Number.isFinite(t)) continue
    if (earliest === null || t < earliest) earliest = t
  }
  return earliest === null ? null : new Date(earliest).toISOString()
}
