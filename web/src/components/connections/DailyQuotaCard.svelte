<script lang="ts">
  // TOTAL free daily allowance for one provider (Inferway), above the
  // Connections card: every account's share summed. The per-key numbers live
  // on each connection row (DailyQuotaBars); this card answers the other
  // question, how much is left across all keys. The provider has no balance
  // API, so the numbers are the gateway's own ledger read back, and the
  // wording says "estimated" because a key used outside the gateway spends
  // the same allowance invisibly.
  import type { DailyQuotaResponse } from '../../api/types'
  import { formatTokenAmount } from '../../lib/tokenUnits'
  import {
    aggregateDailyQuota,
    quotaLevel,
    remainingPct,
    type QuotaLevel,
  } from './dailyQuota'

  interface Props {
    quota: DailyQuotaResponse | null
  }
  let { quota }: Props = $props()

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
</script>

<div class="bg-surface border border-border-subtle rounded-[10px] shadow-[var(--shadow-soft)] p-4 sm:p-5">
  <div class="mb-4 flex items-start gap-3">
    <div class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-brand-500 text-white shadow-sm">
      <span class="material-symbols-outlined text-[20px]">hourglass_top</span>
    </div>
    <div class="min-w-0">
      <h2 class="text-base font-semibold">Free daily quota</h2>
      <p class="text-[11px] text-text-subtle">
        Total across every key, estimated from this gateway's usage since 00:00 UTC.
        Usage of these keys outside the gateway is not counted.
      </p>
    </div>
  </div>

  {#if quota}
    {@const totals = aggregateDailyQuota(quota.connections, quota.limit)}
    {@const left = remainingPct(totals.usedPct)}
    {@const level = quotaLevel(left)}
    <div class="rounded-[10px] border border-border-subtle bg-surface-2 p-3">
      <div class="mb-2 flex items-center justify-between gap-2">
        <span class="text-[11px] font-semibold uppercase tracking-wider text-text-subtle">
          All keys today
        </span>
        <span
          class="shrink-0 rounded-full border border-border bg-surface px-1.5 py-0.5 text-[10px] font-semibold text-text-muted"
        >
          {totals.activeCount} of {totals.keyCount} keys active
        </span>
      </div>
      <div class="mb-1 flex items-baseline justify-between gap-2 text-[11px]">
        <span class="text-text-muted">Equivalents used</span>
        <span class="whitespace-nowrap tabular-nums {TEXT_CLASS[level]}">
          {formatTokenAmount(Math.round(totals.used))} / {formatTokenAmount(totals.limit)}
          <span class="font-semibold">{Math.round(totals.usedPct)}%</span>
        </span>
      </div>
      <div
        class="h-1.5 overflow-hidden rounded-full bg-surface-3"
        role="progressbar"
        aria-label="Total free daily quota used across all keys"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={Math.round(totals.usedPct)}
      >
        <div class="h-full rounded-full {BAR_CLASS[level]}" style="width: {totals.usedPct}%"></div>
      </div>
      <p class="mt-1.5 text-[11px] {TEXT_CLASS[level]}">
        {formatTokenAmount(Math.round(totals.remaining))} equivalents left
      </p>
      <p class="pt-1 text-[10px] leading-tight text-text-subtle">
        Resets {new Date(quota.resetsAt).toLocaleString()} (00:00 UTC / 07:00 WIB).
      </p>
    </div>
  {:else}
    <p class="text-[11px] text-text-subtle">Loading the quota estimate…</p>
  {/if}
</div>
