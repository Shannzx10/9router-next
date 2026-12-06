<script lang="ts">
  import Toggle from '../../lib/ui/Toggle.svelte'
  import { updatedLabel } from './ui'

  // One injection row: name, target coordinates as compact pills, the
  // one-line preview, then the switch and the two verbs. Every target kind
  // renders through this so a row looks the same on all five lists.
  type Tone = 'brand' | 'neutral' | 'info'

  let {
    title,
    subtitle = '',
    tags = [],
    enabled = true,
    busy = false,
    toggleLabel = 'Enabled',
    updatedAt = null,
    onToggle,
    onEdit,
    onDelete,
    onUse,
  }: {
    title: string
    subtitle?: string
    tags?: Array<{ label: string; tone: Tone }>
    enabled?: boolean
    busy?: boolean
    toggleLabel?: string
    updatedAt?: string | null
    onToggle?: (value: boolean) => void
    onEdit?: () => void
    onDelete?: () => void
    onUse?: () => void
  } = $props()

  let updated = $derived(updatedLabel(updatedAt))

  const toneClass: Record<Tone, string> = {
    brand: 'border-brand-500/25 bg-brand-500/10 text-brand-500',
    neutral: 'border-border bg-surface-2 text-text-muted',
    info: 'border-sky-500/30 bg-sky-500/10 text-sky-400',
  }
</script>

<div class="flex items-start gap-1.5 px-3.5 py-2.5 sm:items-center">
  <div class="min-w-0 flex-1">
    <div class="flex flex-wrap items-center gap-1.5">
      <span class="min-w-0 max-w-full truncate text-[12px] font-medium text-text-main">{title}</span>
      {#each tags as tag, i (i)}
        <span class="shrink-0 rounded border px-1.5 py-0.5 text-[10px] {toneClass[tag.tone]}">{tag.label}</span>
      {/each}
      {#if !enabled}
        <span class="shrink-0 rounded border border-amber-500/30 bg-amber-500/10 px-1.5 py-0.5 text-[10px] text-amber-400">
          disabled
        </span>
      {/if}
      {#if updated}
        <span class="shrink-0 text-[10px] tabular-nums text-text-subtle" title={updatedAt ?? ''}>{updated}</span>
      {/if}
    </div>
    {#if subtitle}
      <p class="mt-0.5 truncate text-[11px] text-text-muted">{subtitle}</p>
    {/if}
  </div>

  {#if onUse}
    <button
      type="button"
      onclick={onUse}
      title={`Use ${title} as a variant`}
      class="inline-flex h-7 shrink-0 items-center rounded-md border border-border px-2 text-[11px] font-medium text-text-main transition-colors hover:border-brand-500/30 hover:text-brand-500"
    >
      Use
    </button>
  {/if}
  {#if onToggle}
    <div class="shrink-0 pt-0.5 sm:pt-0">
      <Toggle checked={enabled} label={toggleLabel} size="sm" disabled={busy} onChange={onToggle} />
    </div>
  {/if}
  {#if onEdit}
    <button
      type="button"
      onclick={onEdit}
      title={`Edit ${title}`}
      aria-label={`Edit ${title}`}
      class="flex size-7 shrink-0 items-center justify-center rounded-md text-text-muted transition-colors hover:bg-brand-500/10 hover:text-brand-500"
    >
      <span class="material-symbols-outlined text-[15px]" aria-hidden="true">edit</span>
    </button>
  {/if}
  {#if onDelete}
    <button
      type="button"
      onclick={onDelete}
      title={`Delete ${title}`}
      aria-label={`Delete ${title}`}
      class="flex size-7 shrink-0 items-center justify-center rounded-md text-text-muted transition-colors hover:bg-error/10 hover:text-error"
    >
      <span class="material-symbols-outlined text-[15px]" aria-hidden="true">delete</span>
    </button>
  {/if}
</div>
