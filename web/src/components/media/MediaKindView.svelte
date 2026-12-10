<script lang="ts">
  import { onMount } from 'svelte'
  import {
    api,
    type ProviderConnection,
    type ProviderNode,
    type ProviderNodeLimitsPatch,
  } from '../../api/client'
  import { getProvidersByKind, type ProviderCatalogItem } from '../../lib/providers'
  import { hasAnyNodeLimitPatch } from '../../lib/node-limits'
  import { notifications } from '../../lib/notifications'
  import AddCompatibleNodeModal from '../connections/AddCompatibleNodeModal.svelte'
  import MediaProviderCard from './MediaProviderCard.svelte'
  import { MEDIA_KIND_INFO, getMediaProviderStats, type MediaKind } from './mediaTypes'

  type StatusFilter = 'all' | 'connected' | 'error' | 'disabled' | 'ready' | 'setup'

  interface Props {
    kind: MediaKind
    connections?: ProviderConnection[]
    /** Flips true once App has fetched the provider catalog. The catalog array
     *  is not a rune, so a derived lookup read before that point would cache an
     *  empty list for the life of the view. */
    catalogLoaded?: boolean
    onRefresh: () => void
    onSelectProvider?: (kind: string, id: string) => void
  }

  let {
    kind,
    connections = [],
    catalogLoaded = true,
    onRefresh,
    onSelectProvider,
  }: Props = $props()

  let customNodes = $state<ProviderNode[]>([])
  let showCustomModal = $state(false)

  let kindConfig = $derived(MEDIA_KIND_INFO[kind])
  let isEmbedding = $derived(kind === 'embedding')

  let providers = $derived(catalogLoaded ? getProvidersByKind(kind) : [])

  let customProviders = $derived(
    customNodes.map(
      (n) =>
        ({
          id: n.id,
          name: n.name || 'Custom Embedding',
          category: 'custom' as const,
          alias: n.prefix || n.id,
          color: '#6366F1',
          icon: 'data_array',
          serviceKinds: ['embedding'],
          noAuth: true,
        }) as ProviderCatalogItem
    )
  )

  let allProviders = $derived([...providers, ...customProviders])

  // --- filtering ------------------------------------------------------------
  let query = $state('')
  let statusFilter = $state<StatusFilter>('all')
  let needle = $derived(query.trim().toLowerCase())

  const matches = (provider: ProviderCatalogItem) =>
    !needle ||
    [provider.name, provider.id, provider.alias ?? '', ...(provider.serviceKinds ?? [])]
      .join(' ')
      .toLowerCase()
      .includes(needle)

  const matchesStatus = (provider: ProviderCatalogItem) => {
    if (statusFilter === 'all') return true
    const stats = getMediaProviderStats(connections, provider.id, !!provider.noAuth)
    if (statusFilter === 'connected') return stats.status === 'connected'
    if (statusFilter === 'error') return stats.status === 'error'
    if (statusFilter === 'disabled') return stats.status === 'disabled'
    if (statusFilter === 'ready') return stats.status === 'ready'
    return stats.status === 'none'
  }

  let visibleProviders = $derived(
    allProviders.filter((p) => matches(p) && matchesStatus(p))
  )
  let filtered = $derived(needle.length > 0 || statusFilter !== 'all')

  // --- page-head totals -----------------------------------------------------
  let kindConnections = $derived(
    connections.filter((c) => allProviders.some((p) => p.id === c.provider))
  )
  let connectedTotal = $derived(
    allProviders.reduce(
      (sum, p) => sum + getMediaProviderStats(connections, p.id, !!p.noAuth).active,
      0
    )
  )
  let errorTotal = $derived(
    allProviders.reduce(
      (sum, p) => sum + getMediaProviderStats(connections, p.id, !!p.noAuth).errorCount,
      0
    )
  )

  const statusFilters: Array<{ id: StatusFilter; label: string }> = [
    { id: 'all', label: 'All' },
    { id: 'connected', label: 'Connected' },
    { id: 'error', label: 'Error' },
    { id: 'disabled', label: 'Disabled' },
    { id: 'ready', label: 'Ready' },
    { id: 'setup', label: 'Setup' },
  ]

  onMount(() => {
    if (!isEmbedding) return
    api
      .getProviderNodes()
      .then((nodes) => {
        customNodes = (nodes || []).filter((n) => n.type === 'custom-embedding')
      })
      .catch(() => {})
  })

  async function handleToggleProvider(providerId: string, newActive: boolean) {
    const list = connections.filter((c) => c.provider === providerId)
    await Promise.allSettled(
      list.map((c) => api.updateConnection(c.id, { isActive: newActive ? 1 : 0 }))
    )
    onRefresh()
  }

  async function handleCreateCustomNode(data: {
    name: string
    prefix: string
    baseUrl: string
    type: string
    urlSuffix?: string
    limits: ProviderNodeLimitsPatch
  }) {
    const node = await api.createProviderNode({
      name: data.name,
      prefix: data.prefix,
      baseUrl: data.baseUrl,
      type: data.type,
      urlSuffix: data.urlSuffix || undefined,
    })
    // Second request by necessity: the limits endpoint needs the id this create
    // just answered with. A failure here is reported, and the node stays usable.
    if (hasAnyNodeLimitPatch(data.limits)) {
      try {
        await api.setProviderNodeLimits(node.id, data.limits)
      } catch (err) {
        notifications.error(
          `Provider node created, but its capacity limits did not save: ${err instanceof Error ? err.message : String(err)}`
        )
      }
    }
    customNodes = [...customNodes, node]
    showCustomModal = false
    onRefresh()
  }
</script>

<div class="flex animate-fade-in flex-col gap-4">
  <!-- Page head -->
  <section class="rounded-[10px] border border-border bg-surface p-4 shadow-[var(--shadow-soft)] sm:p-5">
    <div class="flex flex-col gap-4 lg:flex-row lg:items-center">
      <div class="min-w-0 flex-1">
        <div class="flex items-center gap-3">
          <div class="flex size-11 shrink-0 items-center justify-center rounded-lg bg-brand-500 text-white shadow-sm">
            <span class="material-symbols-outlined text-[24px]" aria-hidden="true">{kindConfig.icon}</span>
          </div>
          <div class="min-w-0">
            <h1 class="flex flex-wrap items-center gap-2 text-lg font-bold tracking-tight text-text-main">
              {kindConfig.title}
              <span class="rounded-full bg-surface-2 px-2 py-0.5 text-[11px] font-semibold text-text-muted">
                {allProviders.length}
              </span>
              {#if filtered}
                <span class="text-[11px] font-medium text-text-subtle">
                  {visibleProviders.length} shown
                </span>
              {/if}
            </h1>
          </div>
        </div>
        <p class="mt-3 max-w-2xl text-xs leading-relaxed text-text-muted">
          {kindConfig.description} Connect one provider once and every model it serves becomes
          available to the gateway.
        </p>
      </div>
      <div class="flex w-full shrink-0 flex-col gap-2 sm:flex-row sm:items-center lg:w-auto">
        <div class="grid flex-1 grid-cols-3 gap-2 sm:flex-none">
          {#each [{ value: kindConnections.length, label: 'Connections', danger: false }, { value: connectedTotal, label: 'Active', danger: false }, { value: errorTotal, label: 'Errors', danger: errorTotal > 0 }] as stat (stat.label)}
            <div class="rounded-lg border border-border bg-surface-2 px-3 py-2 text-center">
              <div class="text-sm font-bold {stat.danger ? 'text-error' : 'text-text-main'}">{stat.value}</div>
              <div class="text-[10px] font-medium uppercase tracking-wider text-text-subtle">{stat.label}</div>
            </div>
          {/each}
        </div>
        {#if isEmbedding}
          <button type="button" onclick={() => (showCustomModal = true)} class="inline-flex h-9 shrink-0 items-center justify-center gap-1.5 rounded-lg bg-brand-500 px-3 text-xs font-semibold text-white shadow-sm transition-colors hover:bg-brand-600">
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add</span>
            Add Custom Embedding
          </button>
        {/if}
      </div>
    </div>
  </section>

  <!-- Search + status filter -->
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
        {#each statusFilters as f (f.id)}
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

  <!-- Providers -->
  <section class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]">
    <div class="flex items-start gap-3 border-b border-border-subtle px-4 py-3.5 sm:px-5">
      <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500">
        <span class="material-symbols-outlined text-[18px]" aria-hidden="true">apps</span>
      </span>
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-center gap-1.5">
          <h2 class="text-sm font-semibold text-text-main">Providers</h2>
          <span class="rounded-full border border-border bg-surface-2 px-1.5 py-0.5 text-[10px] font-semibold tabular-nums text-text-muted">
            {visibleProviders.length}
          </span>
        </div>
        <p class="mt-0.5 text-[11px] leading-snug text-text-muted">
          {filtered ? `${visibleProviders.length} of ${allProviders.length} match the filter.` : kindConfig.description}
        </p>
      </div>
    </div>

    {#if allProviders.length === 0}
      <div class="flex flex-col items-center justify-center gap-1.5 px-4 py-12 text-center">
        <span class="material-symbols-outlined text-[28px] text-text-subtle" aria-hidden="true">{kindConfig.icon}</span>
        <p class="text-xs font-medium text-text-main">{kindConfig.emptyMessage}</p>
        <p class="text-[11px] text-text-muted">Providers are catalogued by the gateway; none currently advertises this capability.</p>
      </div>
    {:else if visibleProviders.length === 0}
      <div class="flex flex-col items-center justify-center gap-1.5 px-4 py-12 text-center">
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
            {connections}
            isCustom={customProviders.some((p) => p.id === provider.id)}
            onToggle={handleToggleProvider}
            onSelect={() => onSelectProvider?.(kind, provider.id)}
          />
        {/each}
      </div>
    {/if}
  </section>
</div>

{#if isEmbedding && showCustomModal}
  <AddCompatibleNodeModal
    isOpen={showCustomModal}
    type="custom-embedding"
    allowedTypes={['custom-embedding']}
    onClose={() => (showCustomModal = false)}
    onSubmit={handleCreateCustomNode}
  />
{/if}
