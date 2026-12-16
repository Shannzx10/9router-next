<script lang="ts">
  // Per-model token stock totals for a per-key provider (Hoonify), above
  // the Connections card: each key is a prepaid bucket for one model, so
  // the operator's first question on this page is how much of each model
  // is left across all its keys. The sums are the same estimate the row
  // bars show — gateway-recorded usage only — totalled by
  // aggregateModelTokenStock; this component only renders them.
  import type { ConnectionTokenStock } from '../../api/client'
  import type { PerKeyModelGroup } from './perKeyModelTabs'
  import {
    aggregateModelTokenStock,
    formatTokenAmount,
    type StockLevel,
  } from './tokenStock'

  interface Props {
    /** Model groups from groupConnectionsByModel, in catalog order. */
    groups: PerKeyModelGroup<{ id: string }>[]
    /** Configured stocks by connection id, from the token-stock endpoint. */
    stocks: Record<string, ConnectionTokenStock>
  }

  let { groups, stocks }: Props = $props()

  const BUCKETS = [
    { key: 'input', label: 'Input' },
    { key: 'output', label: 'Output' },
    { key: 'cache', label: 'Cache' },
  ] as const

  // Same thresholds and colours as the per-key bars (TokenStockBars):
  // amber under 20%, red under 5%, brand primary while healthy.
  const BAR_CLASS: Record<StockLevel, string> = {
    ok: 'bg-primary',
    low: 'bg-warning',
    critical: 'bg-error',
    empty: 'bg-error',
  }
  const TEXT_CLASS: Record<StockLevel, string> = {
    ok: 'text-text-muted',
    low: 'text-warning',
    critical: 'text-error',
    empty: 'text-error',
  }

  let totals = $derived(aggregateModelTokenStock(groups, stocks))
</script>

<div class="bg-surface border border-border-subtle rounded-[10px] shadow-[var(--shadow-soft)] p-4 sm:p-5">
  <div class="mb-4 flex items-start gap-3">
    <div class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-brand-500 text-white shadow-sm">
      <span class="material-symbols-outlined text-[20px]">data_usage</span>
    </div>
    <div class="min-w-0">
      <h2 class="text-base font-semibold">Token stock by model</h2>
      <p class="text-[11px] text-text-subtle">
        Estimated Input / Output / Cache remaining across each model's keys, from gateway usage.
      </p>
    </div>
  </div>

  <div class="grid grid-cols-2 gap-3 xl:grid-cols-4">
    {#each totals as total (total.modelId)}
      <div class="min-w-0 rounded-[10px] border border-border-subtle bg-surface-2 p-3">
        <div class="mb-2 flex items-center justify-between gap-2">
          <h3 class="min-w-0 truncate text-[13px] font-semibold" title={total.modelName}>
            {total.modelName}
          </h3>
          <span
            class="shrink-0 rounded-full border border-border bg-surface px-1.5 py-0.5 text-[10px] font-semibold text-text-muted"
          >
            {total.keyCount} {total.keyCount === 1 ? 'key' : 'keys'}
          </span>
        </div>

        {#if total.configuredCount === 0}
          <p class="py-1 text-[11px] leading-snug text-text-subtle">
            {total.keyCount === 0 ? 'No keys yet' : 'No stock set'}
          </p>
        {:else}
          <div class="space-y-1.5">
            {#each BUCKETS as { key, label } (key)}
              {@const bucket = total[key]}
              <div>
                <div class="mb-0.5 flex items-baseline justify-between gap-1 text-[11px]">
                  <span class="text-text-muted">{label}</span>
                  <span
                    class="whitespace-nowrap tabular-nums {TEXT_CLASS[bucket.level]}"
                    title="{bucket.remaining.toLocaleString()} of {bucket.total.toLocaleString()} {label.toLowerCase()} tokens remaining across {total.configuredCount} tracked {total.configuredCount === 1 ? 'key' : 'keys'} (estimated)"
                  >
                    {formatTokenAmount(bucket.remaining)} / {formatTokenAmount(bucket.total)}
                    <span class="font-semibold">{Math.round(bucket.percent)}%</span>
                  </span>
                </div>
                <div
                  class="h-1.5 overflow-hidden rounded-full bg-surface-3"
                  role="progressbar"
                  aria-label="{total.modelName} {label} tokens remaining"
                  aria-valuemin={0}
                  aria-valuemax={100}
                  aria-valuenow={Math.round(bucket.percent)}
                >
                  <div
                    class="h-full rounded-full {BAR_CLASS[bucket.level]}"
                    style="width: {bucket.percent}%"
                  ></div>
                </div>
              </div>
            {/each}
          </div>
          {#if total.configuredCount < total.keyCount}
            <p class="pt-1.5 text-[10px] leading-tight text-text-subtle">
              {total.configuredCount} of {total.keyCount} keys tracked
            </p>
          {/if}
        {/if}
      </div>
    {/each}
  </div>
</div>
