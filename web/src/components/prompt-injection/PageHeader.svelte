<script lang="ts">
  import RibbonLoader from '../../lib/ui/RibbonLoader.svelte'
  import Menu from '../../lib/ui/Menu.svelte'
  import MenuItem from '../../lib/ui/MenuItem.svelte'
  import type { KindFilter } from './ui'

  // The page header: icon chip, live counts, the verbs, and the kind filter
  // plus search in a divider row — the same frame as Usage, Security and CLI.
  let {
    headerCount,
    totalTargets,
    enabledCount,
    tabs,
    active,
    query,
    loading,
    onFilter,
    onQuery,
    onRefresh,
    onNewVariant,
    onPreview,
    onExport,
    onImport,
  }: {
    headerCount: string
    totalTargets: number
    enabledCount: number
    tabs: Array<{ id: KindFilter; label: string; count: number }>
    active: KindFilter
    query: string
    loading: boolean
    onFilter: (id: KindFilter) => void
    onQuery: (value: string) => void
    onRefresh: () => void
    onNewVariant: () => void
    onPreview: () => void
    onExport: () => void
    onImport: () => void
  } = $props()
</script>

<div class="overflow-hidden rounded-[14px] border border-border bg-surface shadow-[var(--shadow-soft)]">
  <div class="flex items-start gap-3 px-4 py-3.5 sm:px-5">
    <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500">
      <span class="material-symbols-outlined text-[18px]" aria-hidden="true">text_snippet</span>
    </span>
    <div class="min-w-0 flex-1">
      <div class="flex flex-wrap items-center gap-2">
        <h1 class="text-sm font-semibold text-text-main">Prompt injection</h1>
        <span class="rounded-full border border-border bg-surface-2 px-2 py-0.5 text-[10px] font-semibold text-text-muted">
          {headerCount}
        </span>
        {#if totalTargets > 0}
          <span class="inline-flex items-center gap-1 rounded-full border border-emerald-500/30 bg-emerald-500/10 px-2 py-0.5 text-[10px] font-medium text-emerald-400">
            <span class="size-1.5 rounded-full bg-emerald-400"></span>
            {enabledCount} enabled
          </span>
        {/if}
      </div>
      <p class="mt-0.5 text-[11px] text-text-muted">
        Prompts attached to requests by target. A request stacks its matches in order:
        <span class="text-text-main">global → key → variant → model → key + model</span>.
      </p>
    </div>
    <div class="flex shrink-0 items-center gap-1.5">
      <button
        type="button"
        onclick={onPreview}
        class="flex size-8 items-center justify-center rounded-lg border border-border text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main"
        title="Preview the stack a request would carry"
        aria-label="Preview request stack"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">stacks</span>
      </button>
      <Menu label="Prompt injection data" triggerIcon="more_horiz" iconOnly hideLabel>
        <MenuItem label="Export JSON" icon="download" onSelect={onExport} />
        <MenuItem label="Import JSON…" icon="upload" onSelect={onImport} />
      </Menu>
      <button
        type="button"
        onclick={onRefresh}
        disabled={loading}
        class="flex size-8 items-center justify-center rounded-lg border border-border text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main disabled:opacity-50"
        title="Reload prompts, variants and templates"
        aria-label="Refresh prompt injections"
      >
        {#if loading}
          <RibbonLoader class="h-4 w-4 shrink-0" />
        {:else}
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">refresh</span>
        {/if}
      </button>
      <button
        type="button"
        onclick={onNewVariant}
        class="inline-flex h-8 items-center gap-1.5 rounded-lg bg-brand-500 px-2 text-xs font-semibold text-white shadow-sm transition-colors hover:bg-brand-600 sm:px-3"
        title="New variant"
        aria-label="New variant"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add</span>
        <span class="hidden sm:inline">New variant</span>
      </button>
    </div>
  </div>

  <div class="flex flex-col gap-2 border-t border-border-subtle px-4 py-2.5 sm:flex-row sm:items-center sm:justify-between sm:px-5">
    <div class="-mx-1 flex items-center gap-1 overflow-x-auto px-1 sm:mx-0 sm:px-0" role="group" aria-label="Filter injections by target kind">
      {#each tabs as tab (tab.id)}
        <button
          type="button"
          onclick={() => onFilter(tab.id)}
          aria-pressed={active === tab.id}
          class="flex h-7 shrink-0 items-center gap-1.5 rounded-md border px-2.5 text-[11px] font-medium transition-colors {active === tab.id
            ? 'border-brand-500/30 bg-brand-500/10 text-brand-500'
            : 'border-transparent text-text-muted hover:bg-surface-2 hover:text-text-main'}"
        >
          {tab.label}
          <span class="text-[10px] tabular-nums text-text-subtle">{tab.count}</span>
        </button>
      {/each}
    </div>

    <div class="relative w-full sm:w-56">
      <span class="material-symbols-outlined pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-[16px] text-text-subtle" aria-hidden="true">search</span>
      <input
        type="text"
        value={query}
        oninput={(e) => onQuery(e.currentTarget.value)}
        placeholder="Filter injections…"
        aria-label="Filter injections"
        class="h-8 w-full rounded-lg border border-border bg-surface-2 pl-8 pr-8 text-xs text-text-main placeholder:text-text-subtle focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
      />
      {#if query}
        <button
          type="button"
          onclick={() => onQuery('')}
          class="absolute right-1.5 top-1/2 flex size-5 -translate-y-1/2 items-center justify-center rounded text-text-subtle transition-colors hover:bg-surface-3 hover:text-text-main"
          aria-label="Clear search"
        >
          <span class="material-symbols-outlined text-[14px]">close</span>
        </button>
      {/if}
    </div>
  </div>
</div>
