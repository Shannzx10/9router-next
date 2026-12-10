<script lang="ts">
  import { Globe, Layers, Plus, Search, Trash2, X } from 'lucide-svelte'
  import { api, type Combo, type ProviderConnection } from '../../api/client'
  import { getProvidersByKind, type ProviderCatalogItem } from '../../lib/providers'
  import { notifications } from '../../lib/notifications'
  import Button from '../../lib/ui/Button.svelte'
  import ConfirmModal from '../../lib/ui/ConfirmModal.svelte'
  import Modal from '../../lib/ui/Modal.svelte'
  import ProviderArtwork from '../providers/ProviderArtwork.svelte'
  import MediaProviderCard from './MediaProviderCard.svelte'
  import { toggleKindDisabled } from './mediaTypes'
  import {
    MEDIA_STATUS_FILTERS,
    matchesMediaQuery,
    matchesMediaStatus,
    type MediaStatusFilter,
  } from './mediaFilters'

  interface Props {
    connections?: ProviderConnection[]
    combos?: Combo[]
    /** App flips this true when the provider catalog has landed; the catalog
     *  array itself is not a rune, so it must be a dependency here. */
    catalogLoaded?: boolean
    onRefresh: () => void
    onSelectProvider: (kind: 'webSearch' | 'webFetch', providerId: string) => void
  }

  let {
    connections = [],
    combos = [],
    catalogLoaded = true,
    onRefresh,
    onSelectProvider,
  }: Props = $props()

  let searchProviders = $derived(catalogLoaded ? getProvidersByKind('webSearch') : [])
  let fetchProviders = $derived(catalogLoaded ? getProvidersByKind('webFetch') : [])
  let searchCombos = $derived(combos.filter((c) => c.kind === 'webSearch'))
  let fetchCombos = $derived(combos.filter((c) => c.kind === 'webFetch'))

  // One search bar and one status row above both sections, so narrowing the
  // page narrows Search and Fetch together — the operator is looking for a
  // provider, not for a capability.
  let query = $state('')
  let statusFilter = $state<MediaStatusFilter>('all')
  let needle = $derived(query.trim().toLowerCase())
  let filtered = $derived(needle.length > 0 || statusFilter !== 'all')

  let visibleSearchProviders = $derived(
    searchProviders.filter(
      (p) =>
        matchesMediaQuery(p, needle) &&
        matchesMediaStatus(p, connections, statusFilter, 'webSearch')
    )
  )
  let visibleFetchProviders = $derived(
    fetchProviders.filter(
      (p) =>
        matchesMediaQuery(p, needle) &&
        matchesMediaStatus(p, connections, statusFilter, 'webFetch')
    )
  )

  let creatingKind = $state<'webSearch' | 'webFetch' | null>(null)
  let newComboName = $state('')
  let managingCombo = $state<Combo | null>(null)
  let manageName = $state('')
  let manageModels = $state<string[]>([])
  let isSubmitting = $state(false)
  let confirmDeleteOpen = $state(false)

  function parseModels(combo: Combo): string[] {
    if (Array.isArray(combo.models)) return combo.models
    try {
      const p = JSON.parse(combo.models || '[]')
      return Array.isArray(p) ? p : [combo.models]
    } catch {
      return combo.models ? [combo.models] : []
    }
  }

  function openCreateDialog(kind: 'webSearch' | 'webFetch') {
    creatingKind = kind
    const base = kind === 'webSearch' ? 'search-combo' : 'fetch-combo'
    let name = base,
      i = 1
    const existing = new Set(combos.map((c) => c.name))
    while (existing.has(name)) name = `${base}-${i++}`
    newComboName = name
  }

  // Per-kind, like every other media surface: switching a provider off in the
  // Web Search section must not silence it for Web Fetch or chat.
  async function handleToggleProvider(
    kind: 'webSearch' | 'webFetch',
    providerId: string,
    newActive: boolean
  ) {
    const list = connections.filter((c) => c.provider === providerId && c.isActive === 1)
    const results = await Promise.allSettled(
      list.map((c) =>
        api.updateConnection(c.id, {
          providerSpecificData: {
            ...((c.providerSpecificData || {}) as Record<string, any>),
            disabledKinds: toggleKindDisabled(c, kind, newActive),
          },
        })
      )
    )
    const failed = results.filter((r) => r.status === 'rejected').length
    if (failed > 0) {
      notifications.error(
        `Failed to ${newActive ? 'enable' : 'disable'} this provider (${failed} connection${failed === 1 ? '' : 's'}).`
      )
    }
    onRefresh()
  }

  async function handleCreateCombo() {
    if (!creatingKind || !newComboName.trim()) return
    isSubmitting = true
    try {
      await api.createCombo({ name: newComboName.trim(), kind: creatingKind, models: [] })
      notifications.success(`Combo "${newComboName.trim()}" created`)
      creatingKind = null
      onRefresh()
    } catch (err) {
      notifications.error(
        `Failed to create combo: ${err instanceof Error ? err.message : String(err)}`
      )
    } finally {
      isSubmitting = false
    }
  }

  function openManageDialog(combo: Combo) {
    managingCombo = combo
    manageName = combo.name
    const suffix = combo.kind === 'webFetch' ? '/fetch' : '/search'
    manageModels = parseModels(combo).map((m) => (m.includes('/') ? m : `${m}${suffix}`))
  }

  function addModelToManage(p: ProviderCatalogItem) {
    const suffix = managingCombo?.kind === 'webFetch' ? '/fetch' : '/search'
    const id = `${p.id}${suffix}`
    if (!manageModels.includes(id) && !manageModels.includes(p.id)) {
      manageModels = [...manageModels, id]
    }
  }

  function removeModelFromManage(idx: number) {
    manageModels = manageModels.filter((_, i) => i !== idx)
  }

  async function handleSaveCombo() {
    if (!managingCombo || !manageName.trim()) return
    isSubmitting = true
    try {
      await api.updateCombo(managingCombo.id, {
        name: manageName.trim(),
        models: manageModels,
        kind: managingCombo.kind,
      })
      notifications.success('Combo saved')
      managingCombo = null
      onRefresh()
    } catch (err) {
      notifications.error(`Failed to update combo: ${err instanceof Error ? err.message : String(err)}`)
    } finally {
      isSubmitting = false
    }
  }

  async function handleDeleteCombo() {
    if (!managingCombo) return
    isSubmitting = true
    try {
      await api.deleteCombo(managingCombo.id)
      notifications.success(`Combo "${managingCombo.name}" deleted`)
      managingCombo = null
      confirmDeleteOpen = false
      onRefresh()
    } catch (err) {
      notifications.error(`Failed to delete combo: ${err instanceof Error ? err.message : String(err)}`)
    } finally {
      isSubmitting = false
    }
  }

  let totalProviders = $derived(searchProviders.length + fetchProviders.length)

  const labelCls = 'mb-1 block text-[10px] font-semibold uppercase tracking-wider text-text-subtle'
  const fieldCls =
    'w-full rounded-lg border border-border bg-surface-2 px-2.5 text-xs text-text-main placeholder:text-text-subtle focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500'
</script>

{#snippet sectionBlock(
  title: string,
  description: string,
  Icon: typeof Search,
  iconName: string,
  kind: 'webSearch' | 'webFetch',
  providers: ProviderCatalogItem[],
  visibleProviders: ProviderCatalogItem[],
  sectionCombos: Combo[]
)}
  <section class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]">
    <div class="flex items-start gap-3 border-b border-border-subtle px-4 py-3.5 sm:px-5">
      <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500">
        <span class="material-symbols-outlined text-[18px]" aria-hidden="true">{iconName}</span>
      </span>
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-center gap-1.5">
          <h2 class="text-sm font-semibold text-text-main">{title}</h2>
          <span class="rounded-full border border-border bg-surface-2 px-1.5 py-0.5 text-[10px] font-semibold tabular-nums text-text-muted">
            {visibleProviders.length}{filtered ? ` / ${providers.length}` : ''}
          </span>
          {#if sectionCombos.length > 0}
            <span class="rounded-full border border-border bg-surface-2 px-1.5 py-0.5 text-[10px] font-semibold tabular-nums text-text-muted">
              {sectionCombos.length} combos
            </span>
          {/if}
        </div>
        <p class="mt-0.5 text-[11px] leading-snug text-text-muted">{description}</p>
      </div>
      <Button size="sm" onclick={() => openCreateDialog(kind)}>
        <Plus class="mr-1 h-3.5 w-3.5" /> Create Combo
      </Button>
    </div>

    {#if sectionCombos.length > 0}
      <div class="divide-y divide-border-subtle/60 border-b border-border-subtle">
        {#each sectionCombos as combo (combo.id)}
          {@const models = parseModels(combo)}
          <button
            type="button"
            onclick={() => openManageDialog(combo)}
            class="group flex w-full items-center gap-3 px-4 py-2.5 text-left transition-colors hover:bg-surface-2 sm:px-5"
          >
            <span class="flex size-7 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500">
              <Layers class="h-3.5 w-3.5" />
            </span>
            <code class="min-w-0 flex-1 truncate font-mono text-xs font-medium text-text-main transition-colors group-hover:text-brand-500">
              {combo.name}
            </code>
            <div class="hidden flex-wrap items-center gap-1 sm:flex">
              {#each models.slice(0, 6) as model}
                {@const pid = model.includes('/') ? model.split('/')[0] : model}
                <span
                  class="flex size-5 items-center justify-center overflow-hidden rounded border border-border/40 bg-black/5 dark:bg-white/5"
                  title={pid}
                >
                  <ProviderArtwork id={pid} alt={pid} class="size-3.5 object-contain text-[8px] font-semibold leading-none" />
                </span>
              {/each}
              {#if models.length > 6}
                <span class="ml-1 text-[10px] text-text-muted">+{models.length - 6}</span>
              {/if}
            </div>
            <span class="shrink-0 text-[11px] font-medium text-text-muted">
              {models.length} {models.length === 1 ? 'model' : 'models'}
            </span>
            <span class="material-symbols-outlined text-[16px] text-text-subtle" aria-hidden="true">chevron_right</span>
          </button>
        {/each}
      </div>
    {/if}

    {#if providers.length === 0}
      <div class="flex flex-col items-center justify-center gap-1.5 px-4 py-10 text-center">
        <Icon class="h-6 w-6 text-text-subtle" />
        <p class="text-xs font-medium text-text-main">No {title.toLowerCase()} providers yet</p>
        <p class="text-[11px] text-text-muted">The gateway catalog does not currently advertise this capability.</p>
      </div>
    {:else if visibleProviders.length === 0}
      <div class="flex flex-col items-center justify-center gap-1.5 px-4 py-10 text-center">
        <span class="material-symbols-outlined text-[28px] text-text-subtle" aria-hidden="true">search_off</span>
        <p class="text-xs font-medium text-text-main">No provider matches the filter</p>
        <p class="text-[11px] text-text-muted">Try another name, model id or status.</p>
        <button
          type="button"
          onclick={() => {
            query = ''
            statusFilter = 'all'
          }}
          class="mt-1 inline-flex h-7 items-center gap-1 rounded-md border border-border bg-surface px-2.5 text-[11px] font-medium text-text-main transition-colors hover:border-brand-500/30 hover:text-brand-500"
        >
          <span class="material-symbols-outlined text-[14px]" aria-hidden="true">filter_alt_off</span>
          Clear filters
        </button>
      </div>
    {:else}
      <div class="grid grid-cols-1 gap-3 p-3 sm:grid-cols-2 sm:p-4 lg:grid-cols-3 xl:grid-cols-4">
        {#each visibleProviders as provider (provider.id)}
          <MediaProviderCard
            {provider}
            {kind}
            kindLabel={title}
            {connections}
            onToggle={(id, next) => handleToggleProvider(kind, id, next)}
            onSelect={() => onSelectProvider(kind, provider.id)}
          />
        {/each}
      </div>
    {/if}
  </section>
{/snippet}

<div class="flex animate-fade-in flex-col gap-4">
  <section class="rounded-[10px] border border-border bg-surface p-4 shadow-[var(--shadow-soft)] sm:p-5">
    <div class="flex flex-col gap-4 lg:flex-row lg:items-center">
      <div class="min-w-0 flex-1">
        <div class="flex items-center gap-3">
          <div class="flex size-11 shrink-0 items-center justify-center rounded-lg bg-brand-500 text-white shadow-sm">
            <span class="material-symbols-outlined text-[24px]" aria-hidden="true">travel_explore</span>
          </div>
          <h1 class="flex flex-wrap items-center gap-2 text-lg font-bold tracking-tight text-text-main">
            Web Fetch &amp; Search
            <span class="rounded-full bg-surface-2 px-2 py-0.5 text-[11px] font-semibold text-text-muted">
              {totalProviders}
            </span>
          </h1>
        </div>
        <p class="mt-3 max-w-2xl text-xs leading-relaxed text-text-muted">
          Live search and URL reading endpoints exposed as gateway models. A combo decides which
          provider serves a request when the first one is unavailable.
        </p>
      </div>
      <div class="grid w-full shrink-0 grid-cols-3 gap-2 lg:w-auto">
        {#each [{ value: searchProviders.length, label: 'Search' }, { value: fetchProviders.length, label: 'Fetch' }, { value: searchCombos.length + fetchCombos.length, label: 'Combos' }] as stat (stat.label)}
          <div class="rounded-lg border border-border bg-surface-2 px-3 py-2 text-center">
            <div class="text-sm font-bold text-text-main">{stat.value}</div>
            <div class="text-[10px] font-medium uppercase tracking-wider text-text-subtle">{stat.label}</div>
          </div>
        {/each}
      </div>
    </div>
  </section>

  <!-- Search + status filter (shared with the per-kind pages) -->
  <div class="rounded-[10px] border border-border bg-surface p-3 shadow-[var(--shadow-soft)] sm:p-4">
    <div class="flex flex-col gap-3 lg:flex-row lg:items-center">
      <div class="relative min-w-0 flex-1">
        <span class="material-symbols-outlined pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-[18px] text-text-muted" aria-hidden="true">search</span>
        <input
          type="text"
          bind:value={query}
          placeholder="Search providers…"
          aria-label="Search providers"
          class="h-10 w-full rounded-lg border border-border bg-bg pr-9 pl-9 text-sm text-text-main transition-colors placeholder:text-text-muted focus:border-brand-500 focus:outline-none"
        />
        {#if query}
          <button
            type="button"
            onclick={() => (query = '')}
            class="absolute right-2 top-1/2 flex size-6 -translate-y-1/2 items-center justify-center rounded text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main"
            aria-label="Clear search"
          >
            <span class="material-symbols-outlined text-[16px]">close</span>
          </button>
        {/if}
      </div>
      <div class="flex flex-wrap gap-1.5" role="group" aria-label="Filter by status">
        {#each MEDIA_STATUS_FILTERS as f (f.id)}
          <button
            type="button"
            aria-pressed={statusFilter === f.id}
            onclick={() => (statusFilter = f.id)}
            class="h-8 cursor-pointer rounded-full px-3 text-[11px] font-semibold transition-colors {statusFilter === f.id
              ? 'bg-brand-500 text-white'
              : 'bg-surface-2 text-text-muted hover:text-text-main'}"
          >
            {f.label}
          </button>
        {/each}
      </div>
    </div>
  </div>

  {@render sectionBlock(
    'Web Search',
    'Search APIs that return ranked results; a provider is reachable as <provider>/search.',
    Search,
    'search',
    'webSearch',
    searchProviders,
    visibleSearchProviders,
    searchCombos
  )}
  {@render sectionBlock(
    'Web Fetch',
    'URL readers that extract page content; a provider is reachable as <provider>/fetch.',
    Globe,
    'language',
    'webFetch',
    fetchProviders,
    visibleFetchProviders,
    fetchCombos
  )}
</div>

<Modal
  isOpen={creatingKind !== null}
  onClose={() => (creatingKind = null)}
  title={creatingKind === 'webFetch' ? 'Create Web Fetch Combo' : 'Create Web Search Combo'}
  icon="alt_route"
  size="md"
>
  <div class="space-y-3">
    <div>
      <label for="new-combo-name" class={labelCls}>Combo name</label>
      <input
        id="new-combo-name"
        type="text"
        bind:value={newComboName}
        class="{fieldCls} h-9 font-mono"
        placeholder="e.g. search-combo-1"
      />
    </div>
    <p class="text-[11px] leading-relaxed text-text-muted">
      A new combo starts empty. Add provider models after creating it.
    </p>
  </div>
  {#snippet footer()}
    <Button variant="secondary" onclick={() => (creatingKind = null)}>Cancel</Button>
    <Button onclick={handleCreateCombo} loading={isSubmitting}>Create</Button>
  {/snippet}
</Modal>

<Modal
  isOpen={!!managingCombo}
  onClose={() => (managingCombo = null)}
  title="Manage combo"
  icon="alt_route"
  size="lg"
>
  {#if managingCombo}
    <div class="space-y-4">
      <div>
        <label for="edit-combo-name" class={labelCls}>Combo name</label>
        <input
          id="edit-combo-name"
          type="text"
          bind:value={manageName}
          class="{fieldCls} h-9 font-mono"
        />
      </div>

      <div>
        <span class={labelCls}>Provider models in combo</span>
        {#if manageModels.length === 0}
          <p class="mb-2 text-[11px] italic text-text-muted">No provider models in this combo yet.</p>
        {:else}
          <div class="mb-3 space-y-1.5">
            {#each manageModels as model, idx (model + idx)}
              <div class="flex items-center justify-between rounded-lg border border-border bg-surface-2 px-2.5 py-1.5 text-[11px]">
                <span class="truncate font-mono text-text-main">{model}</span>
                <button
                  type="button"
                  onclick={() => removeModelFromManage(idx)}
                  class="ml-2 flex size-6 shrink-0 items-center justify-center rounded text-text-muted transition-colors hover:bg-error/10 hover:text-error"
                  title="Remove"
                  aria-label={`Remove ${model}`}
                >
                  <X class="h-3.5 w-3.5" />
                </button>
              </div>
            {/each}
          </div>
        {/if}
        <div class="flex flex-wrap gap-1.5">
          {#each (managingCombo.kind === 'webFetch' ? fetchProviders : searchProviders) as p (p.id)}
            {@const suffix = managingCombo.kind === 'webFetch' ? '/fetch' : '/search'}
            {@const isAdded = manageModels.includes(`${p.id}${suffix}`) || manageModels.includes(p.id)}
            <button
              type="button"
              onclick={() => addModelToManage(p)}
              disabled={isAdded}
              class="inline-flex h-7 items-center gap-1 rounded-md border border-border bg-surface-2 px-2 text-[11px] font-medium text-text-main transition-colors hover:border-brand-500/30 hover:text-brand-500 disabled:cursor-not-allowed disabled:opacity-40"
            >
              <Plus class="h-3.5 w-3.5" /> {p.name}
            </button>
          {/each}
        </div>
      </div>
    </div>
  {/if}
  {#snippet footer()}
    <Button variant="danger" onclick={() => (confirmDeleteOpen = true)}>
      <Trash2 class="mr-1 h-4 w-4" /> Delete
    </Button>
    <div class="flex-1"></div>
    <Button variant="secondary" onclick={() => (managingCombo = null)}>Cancel</Button>
    <Button onclick={handleSaveCombo} loading={isSubmitting}>Save changes</Button>
  {/snippet}
</Modal>

<ConfirmModal
  isOpen={confirmDeleteOpen}
  onClose={() => (confirmDeleteOpen = false)}
  onConfirm={handleDeleteCombo}
  title="Delete combo"
  message={managingCombo ? `Delete combo "${managingCombo.name}"? Requests routed through it will stop.` : ''}
  confirmText="Delete"
  loading={isSubmitting}
/>
