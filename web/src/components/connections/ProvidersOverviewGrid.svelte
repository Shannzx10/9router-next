<script lang="ts">
  import { ChevronDown, Download, Plus, Search } from 'lucide-svelte'
  import type { Snippet } from 'svelte'
  import { api, type ProviderConnection, type ProviderNode } from '../../api/client'
  import Button from '../../lib/ui/Button.svelte'
  import { PROVIDER_CATALOG, isChatProvider, isProviderCatalogLoaded, loadProviderCatalog } from '../../lib/providers'
  import ProviderCard from './ProviderCard.svelte'
  import { getProviderStats, isConnectionError, matchesFilter, matchesSearch, providerAuthTypes } from './types'

  interface Props {
    connections: ProviderConnection[]
    providerNodes: ProviderNode[]
    onSelectProvider: (id: string) => void
    onToggleAll: (id: string, active: boolean) => void
    /** Opens the unified add-custom-provider dialog; the modal owns the type. */
    onAddCustom: () => void
    /** Opens the import surface. Optional so existing callers keep working. */
    onImport?: () => void
  }

  let {
    connections = [],
    providerNodes = [],
    onSelectProvider,
    onToggleAll,
    onAddCustom,
    onImport,
  }: Props = $props()

  let searchQuery = $state('')
  let catalogReady = $state(isProviderCatalogLoaded())

  $effect(() => {
    if (catalogReady) return
    loadProviderCatalog().then(
      () => (catalogReady = true),
      () => (catalogReady = true)
    )
  })
  // No-auth providers are off by default: the list reads the same
  // settings.enabledNoAuthProviders opt-in the detail page toggles, so a
  // disabled provider never shows Ready here while Disabled there.
  let enabledNoAuthProviders = $state<string[]>([])
  $effect(() => {
    api
      .getSettings()
      .then((s) => (enabledNoAuthProviders = s.enabledNoAuthProviders ?? []))
      .catch(() => (enabledNoAuthProviders = []))
  })
  const isNoAuthEnabled = (p: { id: string; alias?: string }) =>
    enabledNoAuthProviders.includes(p.id) ||
    (!!p.alias && enabledNoAuthProviders.includes(p.alias))

  let statusFilter = $state<'all' | 'connected' | 'error' | 'disabled' | 'not_connected'>('all')
  let showAllApikey = $state(false)

  // Sections collapse independently; expanded is the default, so the record
  // only ever holds the sections the operator chose to minimize. A
  // minimized card keeps just its icon, title, and description — the
  // actions and the provider list hide.
  let collapsedSections = $state<Record<string, boolean>>({})

  function toggleSection(key: string): void {
    collapsedSections = { ...collapsedSections, [key]: !collapsedSections[key] }
  }

  const APIKEY_INITIAL_VISIBLE = 20

  const STATUS_FILTERS: { value: typeof statusFilter; label: string }[] = [
    { value: 'all', label: 'All' },
    { value: 'connected', label: 'Connected' },
    { value: 'error', label: 'Error' },
    { value: 'disabled', label: 'Disabled' },
    { value: 'not_connected', label: 'Not Connected' },
  ]

  // Page-head totals, counted over everything (never the filtered view):
  // every provider this page can show, every stored connection, and how
  // many of those connections currently sit in an error state.
  let totalProviders = $derived.by(() => {
    void catalogReady
    return (
      providerNodes.length +
      PROVIDER_CATALOG.filter(
        (p) =>
          isChatProvider(p) &&
          !p.hidden &&
          (p.category === 'oauth' ||
            p.category === 'free' ||
            p.category === 'freeTier' ||
            p.category === 'apikey' ||
            p.category === 'webCookie' ||
            p.category === 'nextOnly')
        ).length
    )
  })
  let errorConnections = $derived(connections.filter(isConnectionError).length)

  // 1. Custom Providers
  let customNodes = $derived(
    providerNodes
      .filter((n) => matchesSearch(n.name, searchQuery, n.id) && matchesFilter(getProviderStats(connections, n.id), statusFilter))
      .map((n) => ({ ...n, stats: getProviderStats(connections, n.id) }))
  )

  // 2. OAuth Providers
  let oauthProviders = $derived.by(() => {
    void catalogReady
    return PROVIDER_CATALOG
      .filter((p) => isChatProvider(p) && !p.hidden && p.category === 'oauth' && matchesSearch(p.name, searchQuery, p.id, p.alias) && matchesFilter(getProviderStats(connections, p.id, providerAuthTypes(p, ['oauth'])), statusFilter))
      .map((p) => ({ ...p, stats: getProviderStats(connections, p.id, providerAuthTypes(p, ['oauth'])) }))
      .sort((a, b) => (b.stats.connected > 0 ? 1 : 0) - (a.stats.connected > 0 ? 1 : 0) || a.name.localeCompare(b.name))
  })

  // 3. Free Tier Providers
  let freeTierProviders = $derived.by(() => {
    void catalogReady
    return PROVIDER_CATALOG
      .filter((p) => isChatProvider(p) && !p.hidden && (p.category === 'free' || p.category === 'freeTier') && matchesSearch(p.name, searchQuery, p.id, p.alias) && matchesFilter(getProviderStats(connections, p.id), statusFilter, p.noAuth, !!p.noAuth && !isNoAuthEnabled(p)))
      .map((p) => ({ ...p, stats: getProviderStats(connections, p.id) }))
      .sort((a, b) => (b.stats.connected > 0 || (b.noAuth && isNoAuthEnabled(b)) ? 1 : 0) - (a.stats.connected > 0 || (a.noAuth && isNoAuthEnabled(a)) ? 1 : 0) || a.name.localeCompare(b.name))
  })

  // 4. API Key Providers
  let apikeyProviders = $derived.by(() => {
    void catalogReady
    return PROVIDER_CATALOG
      .filter((p) => isChatProvider(p) && !p.hidden && (p.category === 'apikey' || p.category === 'webCookie') && matchesSearch(p.name, searchQuery, p.id, p.alias) && matchesFilter(getProviderStats(connections, p.id, providerAuthTypes(p, ['apikey', 'api_key'])), statusFilter))
      .map((p) => ({ ...p, stats: getProviderStats(connections, p.id, providerAuthTypes(p, ['apikey', 'api_key'])) }))
      .sort((a, b) => (b.stats.connected > 0 ? 1 : 0) - (a.stats.connected > 0 ? 1 : 0) || a.name.localeCompare(b.name))
  })

  // The fork's own shelf: providers that exist in 9router-next and not in
  // upstream 9router (Hoonify, SubQ). Rendered right under Custom Providers.
  let nextOnlyProviders = $derived.by(() => {
    void catalogReady
    return PROVIDER_CATALOG
      .filter((p) => isChatProvider(p) && !p.hidden && p.category === 'nextOnly' && matchesSearch(p.name, searchQuery, p.id, p.alias) && matchesFilter(getProviderStats(connections, p.id, providerAuthTypes(p, ['apikey', 'api_key'])), statusFilter))
      .map((p) => ({ ...p, stats: getProviderStats(connections, p.id, providerAuthTypes(p, ['apikey', 'api_key'])) }))
      .sort((a, b) => (b.stats.connected > 0 ? 1 : 0) - (a.stats.connected > 0 ? 1 : 0) || a.name.localeCompare(b.name))
  })
  let visibleApikeyProviders = $derived(
    showAllApikey || searchQuery.trim() !== '' || statusFilter !== 'all'
      ? apikeyProviders
      : apikeyProviders.slice(0, APIKEY_INITIAL_VISIBLE)
  )
</script>

{#snippet sectionHead(
  icon: string,
  title: string,
  desc: string,
  count: number,
  sectionKey: string,
  actions?: Snippet
)}
  <div class={collapsedSections[sectionKey] ? '' : 'mb-4'}>
    <div class="flex items-center gap-3">
      <div
        class="flex size-10 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500"
      >
        <span class="material-symbols-outlined text-[21px]">{icon}</span>
      </div>
      <div class="min-w-0 flex-1">
        <h2 class="flex flex-wrap items-center gap-2 text-base font-bold text-text-main">
          {title}
          <span
            class="rounded-full bg-surface-2 px-2 py-0.5 text-[11px] font-semibold text-text-muted"
          >
            {count}
          </span>
        </h2>
        <p class="text-[11px] text-text-subtle">{desc}</p>
      </div>
      <button
        type="button"
        onclick={() => toggleSection(sectionKey)}
        aria-expanded={!collapsedSections[sectionKey]}
        aria-label={collapsedSections[sectionKey] ? `Expand ${title}` : `Minimize ${title}`}
        title={collapsedSections[sectionKey] ? 'Expand' : 'Minimize'}
        class="flex size-8 shrink-0 cursor-pointer items-center justify-center rounded-lg text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main"
      >
        <ChevronDown
          class="h-4.5 w-4.5 transition-transform duration-200 {collapsedSections[sectionKey]
            ? ''
            : 'rotate-180'}"
        />
      </button>
    </div>
    {#if actions && !collapsedSections[sectionKey]}
      <div class="mt-3 flex flex-col gap-2 sm:flex-row sm:justify-end">
        {@render actions()}
      </div>
    {/if}
  </div>
{/snippet}

<div class="flex animate-fade-in flex-col gap-4">
  <!-- Page head -->
  <section
    class="rounded-[10px] border border-border bg-surface p-4 shadow-[var(--shadow-soft)] sm:p-5"
  >
    <div class="flex flex-col gap-4 lg:flex-row lg:items-center">
      <div class="min-w-0 flex-1">
        <div class="flex items-center gap-3">
          <div
            class="flex size-11 shrink-0 items-center justify-center rounded-lg bg-brand-500 text-white shadow-sm"
          >
            <span class="material-symbols-outlined text-[24px]">hub</span>
          </div>
          <h2 class="text-lg font-bold tracking-tight text-text-main">Providers</h2>
        </div>
        <p class="mt-3 max-w-2xl text-xs leading-relaxed text-text-muted">
          Connect a provider once and every model it serves becomes available to the gateway —
          sign in with OAuth, paste an API key, or register your own compatible endpoint.
        </p>
      </div>
      <div class="grid w-full shrink-0 grid-cols-3 gap-2 lg:w-auto">
        {#each [{ value: String(totalProviders), label: 'Providers', danger: false }, { value: String(connections.length), label: 'Connections', danger: false }, { value: String(errorConnections), label: 'Errors', danger: errorConnections > 0 }] as stat (stat.label)}
          <div class="rounded-lg border border-border bg-surface-2 px-3 py-2 text-center">
            <div class="text-sm font-bold {stat.danger ? 'text-error' : 'text-text-main'}">
              {stat.value}
            </div>
            <div class="text-[10px] font-medium tracking-wider text-text-subtle uppercase">
              {stat.label}
            </div>
          </div>
        {/each}
      </div>
    </div>
  </section>

  <!-- Search + status filter -->
  <div class="rounded-[10px] border border-border bg-surface p-3 shadow-[var(--shadow-soft)] sm:p-4">
    <div class="flex flex-col gap-3 lg:flex-row lg:items-center">
      <div class="relative min-w-0 flex-1">
        <Search class="absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-text-muted" />
        <input
          type="text"
          bind:value={searchQuery}
          placeholder="Search providers..."
          class="h-10 w-full rounded-lg border border-border bg-bg pr-4 pl-9 text-sm text-text-main transition-colors placeholder:text-text-muted focus:border-brand-500 focus:outline-none"
        />
      </div>
      <div class="flex flex-wrap gap-1.5" role="group" aria-label="Filter by status">
        {#each STATUS_FILTERS as f (f.value)}
          <button
            type="button"
            aria-pressed={statusFilter === f.value}
            onclick={() => (statusFilter = f.value)}
            class="h-8 cursor-pointer rounded-full px-3 text-[11px] font-semibold transition-colors {statusFilter ===
            f.value
              ? 'bg-brand-500 text-white'
              : 'bg-surface-2 text-text-muted hover:text-text-main'}"
          >
            {f.label}
          </button>
        {/each}
      </div>
    </div>
  </div>

  <!-- 1. Custom Providers -->
  <section
    class="rounded-[10px] border border-border bg-surface p-4 shadow-[var(--shadow-soft)] sm:p-5"
  >
    {#snippet customActions()}
      <Button size="sm" onclick={onAddCustom} class="w-full sm:w-auto">
        <Plus class="mr-1 h-4 w-4" /> Add Custom Provider
      </Button>
      {#if onImport}
        <Button size="sm" variant="secondary" onclick={onImport} class="w-full sm:w-auto">
          <Download class="mr-1 h-4 w-4" /> Import
        </Button>
      {/if}
    {/snippet}
    {@render sectionHead(
      'dns',
      'Custom Providers',
      'Your own OpenAI, Anthropic, or embedding endpoints',
      customNodes.length,
      'custom',
      customActions
    )}

    {#if collapsedSections.custom}
      <!-- minimized: header only -->
    {:else if customNodes.length === 0}
      <div class="flex flex-col items-center gap-2 px-4 py-8 text-center">
        <div class="inline-flex size-11 shrink-0 items-center justify-center rounded-full bg-brand-500/10 text-brand-500">
          <span class="material-symbols-outlined text-[20px]">dns</span>
        </div>
        <p class="text-sm font-medium text-text-main">No custom providers yet</p>
        <p class="max-w-sm text-xs leading-relaxed text-text-muted">
          Use <span class="font-medium text-text-main">Add Custom Provider</span> above
          to register an OpenAI-compatible, Anthropic-compatible, or embedding endpoint.
        </p>
      </div>
    {:else}
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
        {#each customNodes as node (node.id)}
          <ProviderCard
            id={node.id}
            name={node.name}
            apiType={node.apiType}
            stats={node.stats}
            onClick={() => onSelectProvider(node.id)}
            onToggleAll={(active) => onToggleAll(node.id, active)}
          />
        {/each}
      </div>
    {/if}
  </section>

  <!-- 1b. 9router-next Providers -->
  {#if nextOnlyProviders.length > 0}
    <section
      class="rounded-[10px] border border-border bg-surface p-4 shadow-[var(--shadow-soft)] sm:p-5"
    >
      {@render sectionHead(
        'hub',
        '9router-next Providers',
        'Available in 9router-next only',
        nextOnlyProviders.length,
        'nextOnly'
      )}
      {#if !collapsedSections.nextOnly}
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
        {#each nextOnlyProviders as p (p.id)}
          <ProviderCard
            id={p.id}
            name={p.name}
            stats={p.stats}
            onClick={() => onSelectProvider(p.id)}
            onToggleAll={(active) => onToggleAll(p.id, active)}
          />
        {/each}
      </div>
      {/if}
    </section>
  {/if}
  <!-- 2. OAuth Providers -->
  {#if oauthProviders.length > 0}
    <section
      class="rounded-[10px] border border-border bg-surface p-4 shadow-[var(--shadow-soft)] sm:p-5"
    >
      {@render sectionHead(
        'key',
        'OAuth Providers',
        'Sign in with the provider account — no API key to manage',
        oauthProviders.length,
        'oauth'
      )}
      {#if !collapsedSections.oauth}
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
        {#each oauthProviders as p (p.id)}
          <ProviderCard
            id={p.id}
            name={p.name}
            stats={p.stats}
            onClick={() => onSelectProvider(p.id)}
            onToggleAll={(active) => onToggleAll(p.id, active)}
          />
        {/each}
      </div>
      {/if}
    </section>
  {/if}

  <!-- 3. Free Tier Providers -->
  {#if freeTierProviders.length > 0}
    <section
      class="rounded-[10px] border border-border bg-surface p-4 shadow-[var(--shadow-soft)] sm:p-5"
    >
      {@render sectionHead(
        'redeem',
        'Free Tier Providers',
        'A free tier is enough to start routing',
        freeTierProviders.length,
        'free'
      )}
      {#if !collapsedSections.free}
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
        {#each freeTierProviders as p (p.id)}
          <ProviderCard
            id={p.id}
            name={p.name}
            stats={p.stats}
            noAuth={p.noAuth}
            noAuthEnabled={isNoAuthEnabled(p)}
            onClick={() => onSelectProvider(p.id)}
            onToggleAll={(active) => onToggleAll(p.id, active)}
          />
        {/each}
      </div>
      {/if}
    </section>
  {/if}

  <!-- 4. API Key Providers -->
  {#if apikeyProviders.length > 0}
    <section
      class="rounded-[10px] border border-border bg-surface p-4 shadow-[var(--shadow-soft)] sm:p-5"
    >
      {@render sectionHead(
        'vpn_key',
        'API Key Providers',
        'Connect with an API key or a browser cookie',
        apikeyProviders.length,
        'apikey'
      )}
      {#if !collapsedSections.apikey}
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
        {#each visibleApikeyProviders as p (p.id)}
          <ProviderCard
            id={p.id}
            name={p.name}
            stats={p.stats}
            onClick={() => onSelectProvider(p.id)}
            onToggleAll={(active) => onToggleAll(p.id, active)}
          />
        {/each}
      </div>
      {/if}
      {#if !collapsedSections.apikey && !showAllApikey && !searchQuery.trim() && statusFilter === 'all' && apikeyProviders.length > visibleApikeyProviders.length}
        <button
          type="button"
          onclick={() => (showAllApikey = true)}
          class="mt-3 flex w-full cursor-pointer items-center justify-center gap-1.5 rounded-[10px] border border-dashed border-border py-2.5 text-xs font-medium text-text-muted transition-colors hover:border-brand-500/40 hover:text-brand-500"
        >
          Show all {apikeyProviders.length} providers
        </button>
      {/if}
    </section>
  {/if}
</div>
