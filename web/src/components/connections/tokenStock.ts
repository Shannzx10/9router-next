// Pure helpers for a connection's token stock: the shorthand operators type
// ("15M", "500k"), the compact form the bars print, and how alarming a
// remaining bucket is. No fetching, no DOM — TokenStockBars and
// the edit modal render what these decide.

const MULTIPLIERS: Record<string, number> = {
  k: 1_000,
  m: 1_000_000,
  b: 1_000_000_000,
}

// A plain number ("15000000", "15.5") or a thousands-grouped one
// ("15,000,000"), optionally suffixed k/m/b. Grouping must be well-formed:
// "15,00" is a typo, not fifteen hundred, and silently reading it as 1500
// would record a stock a thousand times too small.
const AMOUNT_PATTERN =
  /^(\d{1,3}(?:,\d{3})+|\d+)(?:\.(\d+))?\s*([kmb])?$/i

/**
 * Parse an operator-typed token amount: "15M", "15.5M", "15000000",
 * "15,000,000", "500k", "1.5B" (case-insensitive, surrounding space ok).
 * Returns null for anything else — empty, signed, a fractional token count
 * ("1.5" with no suffix, "1.2345k"), or a magnitude past exact integer
 * range. Zero parses; whether zero is acceptable is the caller's rule.
 */
export function parseTokenAmount(input: string): number | null {
  const match = AMOUNT_PATTERN.exec(input.trim())
  if (!match) return null
  const whole = match[1].replace(/,/g, '')
  const fraction = match[2] ?? ''
  const multiplier = match[3] ? MULTIPLIERS[match[3].toLowerCase()] : 1
  const value = Number(fraction ? `${whole}.${fraction}` : whole) * multiplier
  if (!Number.isFinite(value) || value > Number.MAX_SAFE_INTEGER) return null
  // "15.5M" is 15,500,000 exactly, but binary floats land a hair off some
  // products; only a value that is an integer up to float noise counts.
  const rounded = Math.round(value)
  if (Math.abs(value - rounded) > 1e-6) return null
  return rounded
}

const UNITS: { suffix: string; size: number }[] = [
  { suffix: 'B', size: 1_000_000_000 },
  { suffix: 'M', size: 1_000_000 },
  { suffix: 'k', size: 1_000 },
]

/**
 * Compact display form: 999 -> "999", 500_000 -> "500k", 1_500_000 ->
 * "1.5M", 15_000_000 -> "15M". Display only — it rounds (1_234_567 ->
 * "1.23M"), so it must never be written back as a recorded stock; the
 * dialog prefills the exact number when this form would not round-trip.
 */
export function formatTokenAmount(n: number): string {
  if (!Number.isFinite(n)) return '0'
  const sign = n < 0 ? '-' : ''
  const abs = Math.abs(Math.round(n))
  // Largest unit the value reaches; UNITS is ordered biggest first, so a
  // smaller index is a bigger unit.
  let i = UNITS.findIndex(({ size }) => abs >= size)
  if (i === -1) return `${sign}${abs}`
  for (;;) {
    const { suffix, size } = UNITS[i]
    const scaled = abs / size
    // Two decimals under 10 ("1.23M"), one above ("15.5M", "500k" after the
    // trailing zero is trimmed). Rounding can push 999.99k up to "1000k";
    // that is "1M", so promote to the bigger unit instead of printing four
    // digits.
    const text = scaled.toFixed(scaled < 10 ? 2 : 1).replace(/\.?0+$/, '')
    if (Number(text) < 1000 || i === 0) return `${sign}${text}${suffix}`
    i--
  }
}

/** Remaining share of a bucket, 0–100. A bucket with no stock reads 0. */
export function stockPercent(remaining: number, total: number): number {
  if (!Number.isFinite(remaining) || !Number.isFinite(total) || total <= 0) return 0
  return Math.min(100, Math.max(0, (remaining / total) * 100))
}

export interface TokenStockDefault {
  input: number
  output: number
  cache: number
}

/**
 * Default stock prefilled when a per-key (Hoonify) key is added: the
 * operator's $10 subscription formula per model — one 1M/1M/1M block plus
 * the remainder spent all-in cache ≫ input ≫ output, matching how a coding
 * agent actually drains the buckets. Keyed by catalog model id
 * (case-insensitive); a model with no entry gets no prefill. These are
 * starting values in an editable form, never recorded silently.
 */
export const DEFAULT_TOKEN_STOCK_BY_MODEL: Record<string, TokenStockDefault> = {
  'zai-org/glm-5.3': { input: 2_000_000, output: 1_000_000, cache: 15_000_000 },
  'qwen/qwen3.6-27b': { input: 4_000_000, output: 2_000_000, cache: 15_000_000 },
  'google/gemma-4-31b-it': { input: 15_000_000, output: 5_000_000, cache: 70_000_000 },
  'thinkingmachines/inkling-small': { input: 7_000_000, output: 3_000_000, cache: 29_000_000 },
}

/** The $10-formula default stock for a model id, or null when unknown. */
export function defaultTokenStockForModel(modelId: string): TokenStockDefault | null {
  return DEFAULT_TOKEN_STOCK_BY_MODEL[modelId.trim().toLowerCase()] ?? null
}

/** One bucket's aggregated stock across a model's keys. */
export interface TokenStockBucketTotal {
  /** Recorded stock summed over the keys that have stock configured. */
  total: number
  /** Estimated remaining summed over the same keys. */
  remaining: number
  /** total − remaining; never negative even if a key overspent its stock. */
  used: number
  /** Remaining share of the total, 0–100 (stockPercent semantics). */
  percent: number
  level: StockLevel
}

/** A model's token stock totalled over all of its keys. */
export interface ModelTokenStockTotal {
  modelId: string
  modelName: string
  /** Every key grouped under the model, tracked or not. */
  keyCount: number
  /** Keys with stock configured — the only ones in the sums. */
  configuredCount: number
  input: TokenStockBucketTotal
  output: TokenStockBucketTotal
  cache: TokenStockBucketTotal
}

/** The slice of a connection's stock the aggregation reads. */
export interface TokenStockLike {
  stock: TokenStockDefault
  remaining: TokenStockDefault
}

const BUCKET_KEYS = ['input', 'output', 'cache'] as const

function bucketTotal(total: number, remaining: number): TokenStockBucketTotal {
  return {
    total,
    remaining,
    used: Math.max(0, total - remaining),
    percent: stockPercent(remaining, total),
    level: stockLevel(remaining, total),
  }
}

/**
 * Total each model's estimated stock over its keys, for the summary card
 * above the Connections box. Groups come from groupConnectionsByModel
 * (catalog order, one per model); `stocks` is the token-stock endpoint's
 * map, which only carries keys with stock configured — an unconfigured
 * key still counts toward keyCount but contributes nothing to the sums,
 * so a partially tracked model reads as exactly that instead of silently
 * treating the untracked key as empty. Remaining and stock are summed
 * separately, so the percent is the model's true remaining share, not an
 * average of per-key percents.
 */
export function aggregateModelTokenStock(
  groups: {
    tab: { id: string; name: string }
    connections: { id?: string }[]
  }[],
  stocks: Record<string, TokenStockLike>,
): ModelTokenStockTotal[] {
  return groups.map(({ tab, connections }) => {
    const sums = {
      input: { total: 0, remaining: 0 },
      output: { total: 0, remaining: 0 },
      cache: { total: 0, remaining: 0 },
    }
    let configuredCount = 0
    for (const conn of connections) {
      const entry = conn.id ? stocks[conn.id] : undefined
      if (!entry) continue
      configuredCount++
      for (const key of BUCKET_KEYS) {
        sums[key].total += entry.stock[key]
        sums[key].remaining += entry.remaining[key]
      }
    }
    return {
      modelId: tab.id,
      modelName: tab.name,
      keyCount: connections.length,
      configuredCount,
      input: bucketTotal(sums.input.total, sums.input.remaining),
      output: bucketTotal(sums.output.total, sums.output.remaining),
      cache: bucketTotal(sums.cache.total, sums.cache.remaining),
    }
  })
}

export type StockLevel = 'ok' | 'low' | 'critical' | 'empty'

/**
 * How alarming a bucket is: under 20% remaining is low (amber), under 5%
 * critical (red), and nothing left — or nothing recorded — is empty.
 * Exactly 20% is still ok and exactly 5% is low, not critical.
 */
export function stockLevel(remaining: number, total: number): StockLevel {
  if (!Number.isFinite(remaining) || !Number.isFinite(total) || total <= 0 || remaining <= 0) {
    return 'empty'
  }
  const percent = (remaining / total) * 100
  if (percent < 5) return 'critical'
  if (percent < 20) return 'low'
  return 'ok'
}
