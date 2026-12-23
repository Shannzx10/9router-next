<script lang="ts">
  // Estimated token usage of the ML AI run tokens, above the Connections card.
  // ML AI has no balance API: each run token carries a 40M-token budget and the
  // estimate counts fresh (uncached) input + output from the gateway's own
  // ledger since that run was minted (12h window). Cached prompt reads are
  // shown separately because counting them made the bar hit 100% while the run
  // still had budget left.
  import type { MlaiUsageResponse } from '../../api/types'
  import { formatTokenAmount } from '../../lib/tokenUnits'
  import { quotaLevel, remainingPct, type QuotaLevel } from './dailyQuota'
  import { aggregateMlaiUsage, earliestMlaiRunExpiry } from './mlaiUsage'

  interface Props {
    usage: MlaiUsageResponse | null
  }
  let { usage }: Props = $props()

  const BAR_CLASS: Record<QuotaLevel, string> = {
    ok: 'bg-primary',
    low: 'bg-warning',
    critical: 'bg-error',
  }
  const TEXT_CLASS: Record<QuotaLevel, string> = {
    ok: 'text-text-main',
    low: 'text-warning',
    critical: 'text-error',
  }
  const tokens = (n: number) => formatTokenAmount(Math.round(n)) || '0'
</script>

<div class="bg-surface border border-border-subtle rounded-[10px] shadow-[var(--shadow-soft)] p-4 sm:p-5">
  <div class="mb-4 flex items-start gap-3">
    <div class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-brand-500 text-white shadow-sm">
      <span class="material-symbols-outlined text-[20px]">token</span>
    </div>
    <div class="min-w-0">
      <h2 class="text-base font-semibold">ML AI run token usage</h2>
      <p class="text-[11px] text-text-subtle">
        Estimated from fresh (uncached) input + output in this gateway since each 12-hour
        run token was minted. Each run carries a 40M-token budget; cached prompt reuse and
        usage outside the gateway are not counted.
      </p>
    </div>
  </div>
  {#if usage}
    {@const totals = aggregateMlaiUsage(usage.connections, usage.limit)}
    {@const left = remainingPct(totals.usedPct)}
    {@const level = quotaLevel(left)}
    {@const earliest = earliestMlaiRunExpiry(usage.connections)}
    <div class="rounded-[10px] border border-border-subtle bg-surface-2 p-3">
      <div class="mb-2 flex items-center justify-between gap-2">
        <span class="text-[11px] font-semibold uppercase tracking-wider text-text-subtle">
          All connections
        </span>
        <span
          class="shrink-0 rounded-full border border-border bg-surface px-1.5 py-0.5 text-[10px] font-semibold text-text-muted"
        >
          {totals.activeCount} of {totals.connectionCount} active
        </span>
      </div>
      <div class="mb-1 flex items-baseline justify-between gap-2 text-[11px]">
        <span class="text-text-muted">Tokens used</span>
        <span class="whitespace-nowrap tabular-nums {TEXT_CLASS[level]}">
          {tokens(totals.used)} / {tokens(totals.limit)}
          <span class="font-semibold">{Math.round(totals.usedPct)}%</span>
        </span>
      </div>
      <div
        class="h-1.5 overflow-hidden rounded-full bg-surface-3"
        role="progressbar"
        aria-label="Estimated ML AI fresh run token budget used across all connections"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={Math.round(totals.usedPct)}
      >
        <div class="h-full rounded-full {BAR_CLASS[level]}" style="width: {totals.usedPct}%"></div>
      </div>
      <p class="mt-1.5 text-[11px] {TEXT_CLASS[level]}">
        {tokens(totals.remaining)} tokens left in current runs
      </p>
      {#if totals.cached > 0}
        <p data-mlai-cached class="pt-0.5 text-[10px] leading-tight text-text-subtle">
          Excludes {tokens(totals.cached)} cached prompt tokens reused from cache.
        </p>
      {/if}
      <p class="pt-1 text-[10px] leading-tight text-text-subtle">
        Auto-renews ~90 min before expiry and when a run is used up (402 billing_limit).
        {#if earliest}
          Next expiry {new Date(earliest).toLocaleString()}.
        {/if}
      </p>
    </div>
  {:else}
    <p class="text-[11px] text-text-subtle">Loading the run token estimate…</p>
  {/if}
</div>
