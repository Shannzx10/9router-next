<script lang="ts">
  // Models: what the /v1/models listing offers. Visibility only — a hidden
  // model still routes; it is just not advertised. Rows come from the live
  // listing (the same pipeline a client sees), not the static catalogue, so a
  // toggle always refers to a model that exists right now.
  import { onMount } from 'svelte'

  import { api, type ProviderNode } from '../api/client'
  import Card from '../lib/ui/Card.svelte'
  import Toggle from '../lib/ui/Toggle.svelte'
  import { notifications } from '../lib/notifications'
  import { PROVIDER_CATALOG } from '../lib/providers'
  import { buildVisibilityRows, type OfferedModel, type VisibilityRow } from './modelsVisibility'

  interface Props {
    navigate?: (tab: 'connections') => void
    providerNodes?: ProviderNode[]
  }
  let { navigate, providerNodes = [] }: Props = $props()

  interface ProviderGroup {
    provider: string
    providerName: string
    rows: VisibilityRow[]
  }

  let hidden = $state<Record<string, string[]>>({})
  let offered = $state<OfferedModel[]>([])
  let loading = $state(true)
  let loadError = $state('')
  let search = $state('')
  let savingKey = $state('')

  function providerName(provider: string): string {
    const node = providerNodes.find((n) => n.id === provider || n.prefix === provider)
    if (node?.name) return node.name
    const item = PROVIDER_CATALOG.find((p) => p.id === provider || p.alias === provider)
    return item?.name ?? provider
  }

  async function load(): Promise<void> {
    loading = true
    try {
      const [visibility, listing] = await Promise.all([
        api.getHiddenModels(),
        api.getOfferedModels(),
      ])
      hidden = visibility ?? {}
      offered = listing.models ?? []
      loadError = ''
    } catch (err) {
      loadError = err instanceof Error ? err.message : String(err)
    } finally {
      loading = false
    }
  }
  onMount(load)

  async function setVisible(provider: string, id: string, visible: boolean): Promise<void> {
    const before = hidden[provider] ?? []
    const next = visible ? before.filter((m) => m !== id) : [...before, id]
    hidden = { ...hidden, [provider]: next }
    savingKey = `${provider}|${id}`
    try {
      const res = await api.saveHiddenModels(provider, next)
      hidden = { ...hidden, [provider]: res.hidden ?? next }
    } catch (err) {
      hidden = { ...hidden, [provider]: before }
      notifications.error(
        `Could not save visibility: ${err instanceof Error ? err.message : String(err)}`,
      )
    } finally {
      savingKey = ''
    }
  }

  let groups = $derived.by((): ProviderGroup[] => {
    const byProvider = new Map<string, ProviderGroup>()
    for (const row of buildVisibilityRows(offered, hidden)) {
      let group = byProvider.get(row.provider)
      if (!group) {
        group = { provider: row.provider, providerName: providerName(row.provider), rows: [] }
        byProvider.set(row.provider, group)
      }
      group.rows.push(row)
    }
    return [...byProvider.values()].sort((a, b) => a.providerName.localeCompare(b.providerName))
  })

  let filteredGroups = $derived.by((): ProviderGroup[] => {
    const q = search.trim().toLowerCase()
    if (!q) return groups
    return groups
      .map((g) => ({
        ...g,
        rows: g.rows.filter(
          (row) =>
            row.modelId.toLowerCase().includes(q) ||
            (row.publishedId ?? '').toLowerCase().includes(q) ||
            g.providerName.toLowerCase().includes(q) ||
            g.provider.toLowerCase().includes(q),
        ),
      }))
      .filter((g) => g.rows.length > 0)
  })

  let totalRows = $derived(groups.reduce((n, g) => n + g.rows.length, 0))
  let hiddenCount = $derived(groups.reduce((n, g) => n + g.rows.filter((r) => r.hidden).length, 0))
</script>

<div class="space-y-4">
  <Card padding="md" radius="10px" class="space-y-4">
    <div class="relative min-h-12 pl-[60px] pr-1">
      <div class="absolute left-0 top-1/2 -translate-y-1/2 p-3 rounded-[10px] bg-brand-500/10 text-brand-500">
        <span class="flex h-6 w-6 items-center justify-center" aria-hidden="true">
          <span class="material-symbols-outlined text-[24px] leading-none">view_module</span>
        </span>
      </div>
      <h2 class="text-xl sm:text-2xl font-bold text-text-main">Models</h2>
      <p class="text-[11px] text-text-subtle">
        What <code class="font-mono">/v1/models</code> offers right now. Hiding only withdraws a
        model from the listing — it keeps routing, and nothing is disabled at its provider.
      </p>
    </div>

    <div class="grid grid-cols-3 gap-2 sm:max-w-md">
      <div class="rounded-[10px] border border-border-subtle bg-surface-2 px-3 py-2">
        <p class="text-[10px] font-medium text-text-muted">Providers</p>
        <p class="text-base font-semibold text-text-main">{groups.length}</p>
      </div>
      <div class="rounded-[10px] border border-border-subtle bg-surface-2 px-3 py-2">
        <p class="text-[10px] font-medium text-text-muted">Models</p>
        <p class="text-base font-semibold text-text-main">{totalRows}</p>
      </div>
      <div class="rounded-[10px] border border-border-subtle bg-surface-2 px-3 py-2">
        <p class="text-[10px] font-medium text-text-muted">Hidden</p>
        <p class="text-base font-semibold {hiddenCount > 0 ? 'text-warning' : 'text-text-main'}">{hiddenCount}</p>
      </div>
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <label class="relative min-w-0 flex-1">
        <span class="material-symbols-outlined pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-[16px] text-text-muted">search</span>
        <input
          type="text"
          bind:value={search}
          placeholder="Search providers or models..."
          aria-label="Search providers or models"
          class="w-full rounded-lg border border-border bg-bg py-2 pl-9 pr-3 text-xs text-text-main placeholder-text-muted/70 focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-500/30"
        />
      </label>
      <span class="shrink-0 rounded-full border border-border bg-surface-2 px-2.5 py-1 text-[11px] font-medium text-text-muted">
        {hiddenCount} hidden of {totalRows}
      </span>
    </div>

    {#if loading}
      <p class="py-6 text-center text-xs text-text-muted">Loading models…</p>
    {:else if loadError}
      <div class="rounded-[10px] border border-rose-500/30 bg-rose-500/10 px-4 py-3 text-xs leading-relaxed text-rose-600 dark:text-rose-400">
        <p class="font-semibold">Models could not be loaded.</p>
        <p>{loadError}</p>
      </div>
    {:else if filteredGroups.length === 0 && search.trim()}
      <p class="py-6 text-center text-xs text-text-muted">Nothing matches the current search.</p>
    {:else if filteredGroups.length === 0}
      <!-- A quiet page explains itself instead of showing one gray line. -->
      <div class="flex flex-col items-center gap-2 px-4 py-8 text-center">
        <div class="inline-flex size-11 shrink-0 items-center justify-center rounded-full bg-brand-500/10 text-brand-500">
          <span class="material-symbols-outlined text-[20px]">view_module</span>
        </div>
        <p class="text-sm font-medium text-text-main">No models are being offered yet</p>
        <p class="max-w-sm text-xs leading-relaxed text-text-muted">
          Connect a provider and its models appear here automatically — then hide the ones
          <code class="font-mono">/v1/models</code> should not advertise.
        </p>
        <button
          type="button"
          onclick={() => navigate?.('connections')}
          class="mt-1 inline-flex items-center gap-1.5 rounded-lg bg-brand-500 px-3 py-1.5 text-xs font-semibold text-white transition hover:bg-brand-600 cursor-pointer"
        >
          <span class="material-symbols-outlined text-[16px]">dns</span>
          Open Providers
        </button>
      </div>
    {:else}
      <div class="space-y-4">
        {#each filteredGroups as group (group.provider)}
          <section class="rounded-[10px] border border-border-subtle">
            <header class="flex items-center justify-between gap-2 border-b border-border-subtle bg-surface-2/60 px-3 py-2">
              <h3 class="min-w-0 truncate text-xs font-semibold text-text-main">{group.providerName}</h3>
              <span class="shrink-0 text-[10px] font-medium text-text-subtle">{group.rows.length} models</span>
            </header>
            <div>
              {#each group.rows as row (row.provider + '|' + row.modelId)}
                <div class="flex items-center justify-between gap-3 border-b border-border-subtle px-3 py-1.5 last:border-b-0">
                  <div class="min-w-0 flex items-center gap-2 text-[11px]">
                    <span class="min-w-0 truncate text-text-main" title={row.publishedId ?? row.modelId}>
                      {row.modelId}
                    </span>
                    {#if !row.offered}
                      <span class="shrink-0 rounded border border-border bg-surface-2 px-1 py-px text-[9px] font-medium text-text-subtle">not offered</span>
                    {/if}
                  </div>
                  <Toggle
                    checked={!row.hidden}
                    disabled={savingKey === `${row.provider}|${row.modelId}`}
                    label={`Show ${row.modelId} in /v1/models`}
                    size="sm"
                    onChange={(visible: boolean) => void setVisible(row.provider, row.modelId, visible)}
                  />
                </div>
              {/each}
            </div>
          </section>
        {/each}
      </div>
    {/if}
  </Card>
</div>
