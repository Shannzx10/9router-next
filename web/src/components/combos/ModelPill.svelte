<script lang="ts">
  import { Brain, Eye } from 'lucide-svelte'

  interface Props {
    label: string
    value: string
    isAdded: boolean
    /** Flattened out of the model's caps so the props compare by value: an
     *  object prop is a fresh identity on every picker rebuild and reads as a
     *  change to all ~1000 pills at once. */
    vision?: boolean
    reasoning?: boolean
    /** One handler for the whole list, so a pill is never handed a fresh
     *  closure per render pass. */
    onToggle: (value: string) => void
    /** Flattened boolean for the same reason as caps: the picker marks a
     *  model the gateway saw refuse with a 410, so the operator knows before
     *  putting it in a combo. */
    deprecated?: boolean
  }

  let { label, value, isAdded, vision = false, reasoning = false, onToggle, deprecated = false }: Props = $props()

  function handleClick() {
    onToggle(value)
  }

  // The pill carries a boolean flag, so a cooled-down model reads as
  // temporarily unavailable rather than permanently retired.
  const deprecatedStatusTitle = $derived(deprecated ? 'Temporarily unavailable — cooling down' : '')
  const deprecatedStatusLabel = $derived(deprecated ? 'Cooling down' : '')
</script>

<button
  type="button"
  {value}
  onclick={handleClick}
  class={`inline-flex items-center gap-1 rounded-md border px-2 py-1 text-[11px] font-medium transition-colors cursor-pointer ${
    isAdded
      ? 'border-brand-500/50 bg-brand-500/10 text-brand-500'
      : 'border-border bg-surface-2 text-text-main hover:border-brand-500/40 hover:bg-brand-500/5'
  }`}
>
  {#if isAdded}
    <span class="material-symbols-outlined shrink-0 text-[12px] leading-none">check</span>
  {/if}
  <span class="truncate">{label}</span>
  {#if vision}
    <span class="inline-flex shrink-0" title="Vision — Supports image input">
      <Eye class={`h-3 w-3 ${isAdded ? 'text-brand-500' : 'text-blue-400'}`} />
    </span>
  {/if}
  {#if reasoning}
    <span class="inline-flex shrink-0" title="Reasoning / Thinking">
      <Brain class={`h-3 w-3 ${isAdded ? 'text-brand-500' : 'text-amber-400'}`} />
    </span>
  {/if}
  {#if deprecated}
    <span
      class={`shrink-0 rounded-full border px-1.5 py-px text-[9px] font-semibold leading-none ${
        isAdded ? 'border-brand-500/40 text-brand-500' : 'border-warning/30 bg-warning/10 text-warning'
      }`}
      title={deprecatedStatusTitle}
    >{deprecatedStatusLabel}</span>
  {/if}
</button>
