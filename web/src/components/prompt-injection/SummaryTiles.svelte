<script lang="ts">
  import type { PromptInjectionEntry } from '../../api/types'

  // The four compact tiles shared by the redesigned pages: uppercase label,
  // inset icon chip, value, one-line caption. Counted from the same payload
  // the lists render, so it answers "what is attached and what is paused".
  let {
    total,
    enabled,
    variants,
    globalEntry,
    templates,
  }: {
    total: number
    enabled: number
    variants: number
    globalEntry: PromptInjectionEntry | null
    templates: number
  } = $props()
</script>

<div class="grid min-w-0 grid-cols-2 gap-3 md:grid-cols-4">
  <div class="flex min-w-0 flex-col rounded-[10px] border border-border bg-surface p-3.5 shadow-[var(--shadow-soft)]">
    <div class="flex items-center justify-between gap-2">
      <span class="min-w-0 truncate text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Targets</span>
      <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-brand-500/10 text-brand-500">
        <span class="material-symbols-outlined text-[14px] leading-none" aria-hidden="true">format_list_bulleted</span>
      </span>
    </div>
    <span class="mt-2 text-[22px] font-bold leading-tight text-text-main">{total}</span>
    <span class="mt-0.5 leading-snug text-[10px] text-text-muted">{enabled} enabled, {total - enabled} paused</span>
  </div>

  <div class="flex min-w-0 flex-col rounded-[10px] border border-border bg-surface p-3.5 shadow-[var(--shadow-soft)]">
    <div class="flex items-center justify-between gap-2">
      <span class="min-w-0 truncate text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Variants</span>
      <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-sky-500/10 text-sky-400">
        <span class="material-symbols-outlined text-[14px] leading-none" aria-hidden="true">alt_route</span>
      </span>
    </div>
    <span class="mt-2 text-[22px] font-bold leading-tight text-text-main">{variants}</span>
    <span class="mt-0.5 leading-snug text-[10px] text-text-muted">Custom-named models</span>
  </div>

  <div class="flex min-w-0 flex-col rounded-[10px] border border-border bg-surface p-3.5 shadow-[var(--shadow-soft)]">
    <div class="flex items-center justify-between gap-2">
      <span class="min-w-0 truncate text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Global</span>
      <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-emerald-500/10 text-emerald-400">
        <span class="material-symbols-outlined text-[14px] leading-none" aria-hidden="true">public</span>
      </span>
    </div>
    <span class="mt-2 truncate text-[15px] font-bold leading-tight {!globalEntry ? 'text-text-subtle' : globalEntry.enabled ? 'text-text-main' : 'text-amber-400'}">
      {!globalEntry ? 'None' : globalEntry.enabled ? 'On' : 'Paused'}
    </span>
    <span class="mt-0.5 leading-snug text-[10px] text-text-muted">Applied before every target</span>
  </div>

  <div class="flex min-w-0 flex-col rounded-[10px] border border-border bg-surface p-3.5 shadow-[var(--shadow-soft)]">
    <div class="flex items-center justify-between gap-2">
      <span class="min-w-0 truncate text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Templates</span>
      <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-amber-500/10 text-amber-400">
        <span class="material-symbols-outlined text-[14px] leading-none" aria-hidden="true">bookmark</span>
      </span>
    </div>
    <span class="mt-2 text-[22px] font-bold leading-tight text-text-main">{templates}</span>
    <span class="mt-0.5 leading-snug text-[10px] text-text-muted">Library only — never fires</span>
  </div>
</div>
