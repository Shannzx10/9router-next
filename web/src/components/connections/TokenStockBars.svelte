<script lang="ts">
  // One connection's recorded token stock, as three slim bars under its row
  // in a per-key provider's model tab. The numbers are an estimate — the
  // gateway only sees usage that passed through it — and the caption says
  // so, so a bar that disagrees with the provider's own counter reads as
  // expected rather than broken.
  import type { ConnectionTokenStock } from '../../api/client'
  import { formatTokenAmount, stockLevel, stockPercent, type StockLevel } from './tokenStock'

  interface Props {
    /** The recorded stock, or null/undefined when none is configured. */
    stock?: ConnectionTokenStock | null
    /**
     * Opens the Edit Connection modal (stock fields live there now) from
     * the empty-state prompt. Configured bars are display-only; editing
     * goes through the row's (...) menu like every other connection edit.
     */
    onSetUp: () => void
  }

  let { stock = null, onSetUp }: Props = $props()

  const BUCKETS = [
    { key: 'input', label: 'Input' },
    { key: 'output', label: 'Output' },
    { key: 'cache', label: 'Cache' },
  ] as const

  // Amber under 20%, red under 5% (tokenStock.ts owns the thresholds); the
  // healthy bar takes the brand primary so it matches the rest of the row.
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

  let rows = $derived(
    stock
      ? BUCKETS.map(({ key, label }) => {
          const total = stock.stock[key]
          const remaining = stock.remaining[key]
          return {
            key,
            label,
            total,
            remaining,
            percent: stockPercent(remaining, total),
            level: stockLevel(remaining, total),
          }
        })
      : [],
  )
</script>

{#if !stock}
  <div class="px-2 pb-2.5">
    <button
      type="button"
      onclick={onSetUp}
      class="inline-flex cursor-pointer items-center gap-1.5 rounded-[8px] border border-dashed border-border px-2.5 py-1.5 text-[11px] font-medium text-text-muted transition-colors hover:border-primary/50 hover:text-primary"
    >
      <span class="material-symbols-outlined text-[15px]" aria-hidden="true">data_usage</span>
      Set token stock
    </button>
  </div>
{:else}
  <div class="space-y-1 px-2 pb-2.5 pt-0.5">
    {#each rows as row (row.key)}
      <div class="flex items-center gap-2">
        <span class="w-11 shrink-0 text-[11px] text-text-muted">{row.label}</span>
        <div
          class="h-1.5 min-w-0 flex-1 overflow-hidden rounded-full bg-surface-3"
          role="progressbar"
          aria-label="{row.label} tokens remaining"
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={Math.round(row.percent)}
        >
          <div
            class="h-full rounded-full {BAR_CLASS[row.level]}"
            style="width: {row.percent}%"
          ></div>
        </div>
        <span
          class="shrink-0 whitespace-nowrap text-[11px] tabular-nums {TEXT_CLASS[row.level]}"
          title="{row.remaining.toLocaleString()} of {row.total.toLocaleString()} {row.label.toLowerCase()} tokens remaining (estimated)"
        >
          {formatTokenAmount(row.remaining)} / {formatTokenAmount(row.total)}
          <span class="font-semibold">{Math.round(row.percent)}%</span>
        </span>
      </div>
    {/each}
    <p class="pt-0.5 text-[10px] leading-tight text-text-subtle">
      Estimated from gateway usage
    </p>
  </div>
{/if}
