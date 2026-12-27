<script lang="ts">
  // One connection's estimated ML AI run-token budget usage, drawn under its
  // row like Inferway's daily-quota bars: fresh (uncached) input + output used
  // in the current 12h run, the 40M ceiling, and a percent bar. Cached prompt
  // reads are shown separately and excluded from the budget count.
  import type { MlaiUsageConnection } from '../../api/types'
  import { formatTokenAmount } from '../../lib/tokenUnits'
  import { quotaLevel, remainingPct, type QuotaLevel } from './dailyQuota'

  interface Props {
    row: MlaiUsageConnection | null
    /** The per-run allowance (40,000,000 tokens for ML AI). */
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
  const tokens = (n: number) => formatTokenAmount(Math.round(n)) || '0'
</script>

{#if row}
  {@const left = remainingPct(row.usedPct)}
  {@const level = quotaLevel(left)}
  <div class="space-y-1 px-2 pb-2.5 pt-0.5">
    <div class="flex items-center gap-2">
      <span class="w-11 shrink-0 text-[11px] text-text-muted">Run</span>
      <div
        class="h-1.5 min-w-0 flex-1 overflow-hidden rounded-full bg-surface-3"
        role="progressbar"
        aria-label="Estimated ML AI run token usage"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={Math.round(row.usedPct)}
      >
        <div class="h-full rounded-full {BAR_CLASS[level]}" style="width: {row.usedPct}%"></div>
      </div>
      <span
        class="shrink-0 whitespace-nowrap text-[11px] tabular-nums {TEXT_CLASS[level]}"
        title="{row.used.toLocaleString()} of {limit.toLocaleString()} fresh tokens used in this run (estimated; cached prompt tokens excluded)"
      >
        {tokens(row.used)} / {tokens(limit)}
        <span class="font-semibold">{Math.round(row.usedPct)}%</span>
      </span>
    </div>
    <p class="text-[10px] leading-tight text-text-subtle">
      {tokens(row.remaining)} tokens left in this run
      {#if row.expiresAt}
        · expires {new Date(row.expiresAt).toLocaleString()}
      {/if}
      · estimated
    </p>
    {#if (row.cached ?? 0) > 0}
      <p data-mlai-cached class="text-[10px] leading-tight text-text-subtle">
        {tokens(row.cached)} cached prompt tokens excluded
      </p>
    {/if}
  </div>
{/if}
