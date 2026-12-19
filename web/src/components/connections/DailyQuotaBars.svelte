<script lang="ts">
  // One connection's share of the free daily allowance (Inferway), drawn
  // under its row exactly like the Hoonify stock bars: equivalents used
  // today, the per-account ceiling, and a small percent bar.
  import type { DailyQuotaConnection } from '../../api/types'
  import { formatTokenAmount } from '../../lib/tokenUnits'
  import { quotaLevel, remainingPct, type QuotaLevel } from './dailyQuota'

  interface Props {
    row: DailyQuotaConnection | null
    /** The per-account allowance (2,000,000 for Inferway). */
    limit: number
  }
  let { row, limit }: Props = $props()

  const BAR_CLASS: Record<QuotaLevel, string> = {
    ok: 'bg-primary',
    low: 'bg-warning',
    critical: 'bg-error',
  }
  const TEXT_CLASS: Record<QuotaLevel, string> = {
    ok: 'text-text-muted',
    low: 'text-warning',
    critical: 'text-error',
  }
</script>

{#if row}
  {@const left = remainingPct(row.usedPct)}
  {@const level = quotaLevel(left)}
  <div class="space-y-1 px-2 pb-2.5 pt-0.5">
    <div class="flex items-center gap-2">
      <span class="w-11 shrink-0 text-[11px] text-text-muted">Today</span>
      <div
        class="h-1.5 min-w-0 flex-1 overflow-hidden rounded-full bg-surface-3"
        role="progressbar"
        aria-label="Free daily quota used"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={Math.round(row.usedPct)}
      >
        <div class="h-full rounded-full {BAR_CLASS[level]}" style="width: {row.usedPct}%"></div>
      </div>
      <span
        class="shrink-0 whitespace-nowrap text-[11px] tabular-nums {TEXT_CLASS[level]}"
        title="{Math.round(row.usedEquivalents).toLocaleString()} of {limit.toLocaleString()} token-equivalents used today (estimated)"
      >
        {formatTokenAmount(Math.round(row.usedEquivalents))} / {formatTokenAmount(limit)} eq
        <span class="font-semibold">{Math.round(row.usedPct)}%</span>
      </span>
    </div>
    <p class="text-[10px] leading-tight text-text-subtle">
      {formatTokenAmount(Math.round(row.remainingEquivalents))} equivalents left today
    </p>
  </div>
{/if}
