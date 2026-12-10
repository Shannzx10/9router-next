<script lang="ts">
  import { api, type ProviderConnection, type Settings } from '../../api/client'
  import { emailPrivacy, formatEmailLabel } from '../../lib/privacy'
  import { notifications } from '../../lib/notifications'
  import Button from '../../lib/ui/Button.svelte'
  import ConfirmModal from '../../lib/ui/ConfirmModal.svelte'
  import Modal from '../../lib/ui/Modal.svelte'
  import Toggle from '../../lib/ui/Toggle.svelte'
  import type { ProviderCatalogItem } from '../../lib/providers'
  import type { MediaKind } from './mediaTypes'

  interface Props {
    provider: ProviderCatalogItem
    kind: MediaKind
    kindTitle: string
    connections?: ProviderConnection[]
    settings?: Settings
    onRefresh: () => void
  }

  let {
    provider,
    kind,
    kindTitle,
    connections = [],
    settings = {},
    onRefresh,
  }: Props = $props()

  let providerConns = $derived(connections.filter((c) => c.provider === provider.id))

  // --- round robin ---------------------------------------------------------
  let isRoundRobin = $state(false)
  let stickyLimit = $state('1')

  $effect(() => {
    const strategy = settings?.providerStrategies?.[provider.id]
    isRoundRobin = strategy?.fallbackStrategy === 'round-robin'
    stickyLimit = String(strategy?.stickyRoundRobinLimit ?? 1)
  })

  async function saveStrategy(strategy: 'round-robin' | 'priority') {
    const current = settings?.providerStrategies || {}
    const updated = {
      ...current,
      [provider.id]: {
        ...(current[provider.id] || {}),
        fallbackStrategy: strategy,
        stickyRoundRobinLimit: Number(stickyLimit) || 1,
      },
    }
    try {
      await api.updateSettings({ providerStrategies: updated })
      onRefresh()
    } catch (err) {
      notifications.error(
        `Failed to update strategy: ${err instanceof Error ? err.message : String(err)}`
      )
    }
  }

  function onRoundRobinChange(next: boolean) {
    isRoundRobin = next
    void saveStrategy(next ? 'round-robin' : 'priority')
  }

  function onStickyLimitChange() {
    if (!isRoundRobin) return
    void saveStrategy('round-robin')
  }

  // --- add connection ------------------------------------------------------
  let showAddConnModal = $state(false)
  let newConnKey = $state('')
  let newConnName = $state('')
  let newConnError = $state('')
  let isSavingConn = $state(false)

  function openAddConn() {
    newConnKey = ''
    newConnName = ''
    newConnError = ''
    showAddConnModal = true
  }

  async function handleSaveNewConnection() {
    if (!newConnKey.trim()) {
      newConnError = 'API Key is required.'
      return
    }
    isSavingConn = true
    newConnError = ''
    try {
      await api.createConnection({
        provider: provider.id,
        authType: 'apikey',
        apiKey: newConnKey.trim(),
        name: newConnName.trim() || undefined,
      })
      showAddConnModal = false
      newConnKey = ''
      newConnName = ''
      notifications.success('Connection added')
      onRefresh()
    } catch (err) {
      newConnError = err instanceof Error ? err.message : String(err)
    } finally {
      isSavingConn = false
    }
  }

  // --- edit connection -----------------------------------------------------
  let editingConn = $state<ProviderConnection | null>(null)
  let editConnName = $state('')
  let isEditingActive = $state(true)
  let isSavingEdit = $state(false)

  function handleOpenEditConn(conn: ProviderConnection) {
    editingConn = conn
    editConnName = formatEmailLabel(conn.displayName || conn.name, $emailPrivacy) || ''
    isEditingActive = conn.isActive === 1
  }

  async function handleSaveEditedConn() {
    if (!editingConn) return
    isSavingEdit = true
    try {
      const payload: { name?: string; isActive?: number } = {
        isActive: isEditingActive ? 1 : 0,
      }
      const trimmed = editConnName.trim()
      const original = (editingConn.displayName || editingConn.name || '').trim()
      const masked = formatEmailLabel(original, $emailPrivacy).trim()
      if (trimmed !== original && trimmed !== masked) {
        payload.name = trimmed || undefined
      }
      await api.updateConnection(editingConn.id, payload)
      editingConn = null
      notifications.success('Connection updated')
      onRefresh()
    } catch (err) {
      notifications.error(`Save failed: ${err instanceof Error ? err.message : String(err)}`)
    } finally {
      isSavingEdit = false
    }
  }

  // --- delete connection ---------------------------------------------------
  let deleteConnTarget = $state<ProviderConnection | null>(null)
  let deleteConnBusy = $state(false)

  async function confirmDeleteConn() {
    if (!deleteConnTarget) return
    deleteConnBusy = true
    try {
      await api.deleteConnection(deleteConnTarget.id)
      notifications.success('Connection deleted')
      deleteConnTarget = null
      onRefresh()
    } catch (err) {
      notifications.error(`Delete failed: ${err instanceof Error ? err.message : String(err)}`)
    } finally {
      deleteConnBusy = false
    }
  }

  // --- per-kind enable + priority reorder ----------------------------------
  let reorderingConnId = $state<string | null>(null)

  function isConnKindActive(conn: ProviderConnection): boolean {
    if (conn.isActive !== 1) return false
    if (conn.mediaEnabled === false || conn.isMediaActive === false) return false
    const psd = (conn.providerSpecificData || {}) as Record<string, any>
    if (psd.mediaEnabled === false || psd.isMediaActive === false) return false
    const disabled = (Array.isArray(psd.disabledKinds)
      ? psd.disabledKinds
      : conn.disabledKinds || []) as string[]
    return !disabled.includes(kind) && !disabled.includes('media')
  }

  async function handleToggleConnActive(conn: ProviderConnection) {
    // Global lock wins: a connection disabled on Providers stays off here.
    if (conn.isActive !== 1) return
    const currentActive = isConnKindActive(conn)
    const psd = (conn.providerSpecificData || {}) as Record<string, any>
    const currentDisabled = (Array.isArray(psd.disabledKinds)
      ? [...psd.disabledKinds]
      : [...(conn.disabledKinds || [])]) as string[]
    const nextDisabled = currentActive
      ? Array.from(new Set([...currentDisabled, kind]))
      : currentDisabled.filter((k) => k !== kind)
    try {
      await api.updateConnection(conn.id, {
        providerSpecificData: { ...psd, disabledKinds: nextDisabled },
      })
      onRefresh()
    } catch (err) {
      notifications.error(
        `Failed to toggle connection: ${err instanceof Error ? err.message : String(err)}`
      )
    }
  }

  // Single server-side transactional call: two independent PUTs could leave two
  // rows sharing a priority, which made every later click a no-op.
  async function handleMovePriority(idx: number, delta: -1 | 1) {
    const conn = providerConns[idx]
    if (!conn || reorderingConnId) return
    if (!providerConns[idx + delta]) return
    reorderingConnId = conn.id
    try {
      await api.reorderConnection(conn.id, delta < 0 ? 'up' : 'down')
      onRefresh()
    } catch (err) {
      notifications.error(`Reorder failed: ${err instanceof Error ? err.message : String(err)}`)
    } finally {
      reorderingConnId = null
    }
  }

  const iconBtn =
    'flex size-7 shrink-0 cursor-pointer items-center justify-center rounded-md text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main disabled:cursor-not-allowed disabled:opacity-30'
</script>

<section
  class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]"
>
  <div class="flex flex-col gap-3 border-b border-border-subtle px-4 py-3.5 sm:flex-row sm:items-center sm:px-5">
    <span
      class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500"
    >
      <span class="material-symbols-outlined text-[18px]" aria-hidden="true">key</span>
    </span>
    <div class="min-w-0 flex-1">
      <div class="flex flex-wrap items-center gap-1.5">
        <h2 class="text-sm font-semibold text-text-main">Connections</h2>
        <span
          class="rounded-full border border-border bg-surface-2 px-1.5 py-0.5 text-[10px] font-semibold tabular-nums text-text-muted"
        >
          {providerConns.length}
        </span>
      </div>
      <p class="mt-0.5 text-[11px] leading-snug text-text-muted">
        Credentials used for {kindTitle} requests. Priority order decides which one is tried first.
      </p>
    </div>
    <div class="flex flex-wrap items-center gap-2">
      <div class="flex items-center gap-2 rounded-lg border border-border bg-surface-2 px-2.5 py-1.5">
        <span class="text-[11px] font-medium text-text-muted">Round robin</span>
        <Toggle
          size="sm"
          checked={isRoundRobin}
          label="Round robin"
          onChange={onRoundRobinChange}
        />
        {#if isRoundRobin}
          <label class="flex items-center gap-1 border-l border-border pl-2 text-[11px] text-text-muted">
            Sticky
            <input
              type="number"
              min="1"
              bind:value={stickyLimit}
              onchange={onStickyLimitChange}
              class="w-12 rounded border border-border bg-surface px-1 py-0.5 text-center text-[11px] text-text-main focus:border-brand-500 focus:outline-none"
            />
          </label>
        {/if}
      </div>
      {#if !showAddConnModal}
        <Button size="sm" onclick={openAddConn}>
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add</span>
          Add Connection
        </Button>
      {/if}
    </div>
  </div>

  {#if providerConns.length === 0}
    <div class="flex flex-col items-center justify-center gap-1.5 px-4 py-10 text-center">
      <span class="material-symbols-outlined text-[28px] text-text-subtle" aria-hidden="true"
        >key_off</span
      >
      <p class="text-xs font-medium text-text-main">No connections yet for {provider.name}.</p>
      <p class="max-w-sm text-[11px] leading-relaxed text-text-muted">
        Add an API key to route {kindTitle} requests through this provider.
      </p>
    </div>
  {:else}
    <ul class="divide-y divide-border-subtle/60">
      {#each providerConns as conn, idx (conn.id)}
        {@const isLocked = conn.isActive !== 1}
        {@const isKindActive = isConnKindActive(conn)}
        <li class="flex flex-col gap-2 px-4 py-2.5 sm:flex-row sm:items-center sm:gap-3 sm:px-5">
          <div class="flex min-w-0 flex-1 items-center gap-2">
            <div class="flex shrink-0 flex-col items-center">
              <button
                type="button"
                disabled={idx === 0 || !!reorderingConnId}
                onclick={() => handleMovePriority(idx, -1)}
                class="{iconBtn} h-3.5"
                title="Move up"
                aria-label={`Move ${conn.name || conn.id} up`}
              >
                <span class="material-symbols-outlined text-[14px]">keyboard_arrow_up</span>
              </button>
              <button
                type="button"
                disabled={idx === providerConns.length - 1 || !!reorderingConnId}
                onclick={() => handleMovePriority(idx, 1)}
                class="{iconBtn} h-3.5"
                title="Move down"
                aria-label={`Move ${conn.name || conn.id} down`}
              >
                <span class="material-symbols-outlined text-[14px]">keyboard_arrow_down</span>
              </button>
            </div>
            <span
              class="flex size-7 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-text-muted"
            >
              <span class="material-symbols-outlined text-[16px]" aria-hidden="true">key</span>
            </span>
            <div class="min-w-0">
              <p class="truncate text-xs font-semibold text-text-main">
                {formatEmailLabel(
                  conn.displayName || conn.name || conn.email || conn.id,
                  $emailPrivacy
                )}
              </p>
              <p class="text-[10px] text-text-subtle">
                Priority #{idx + 1}{conn.email && conn.name ? ` · ${conn.email}` : ''}
              </p>
            </div>
            <button
              type="button"
              disabled={isLocked}
              onclick={() => handleToggleConnActive(conn)}
              title={isLocked
                ? 'Disabled for all services on the Providers page'
                : isKindActive
                  ? `Disable for ${kindTitle}`
                  : `Enable for ${kindTitle}`}
              class="shrink-0 rounded-full border px-2 py-0.5 text-[10px] font-semibold transition-colors disabled:cursor-not-allowed disabled:opacity-60 {isLocked
                ? 'border-border bg-surface-2 text-text-muted'
                : isKindActive
                  ? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-500'
                  : 'border-border bg-surface-2 text-text-muted'}"
            >
              {isLocked ? 'locked' : isKindActive ? 'active' : 'disabled'}
            </button>
          </div>
          <div class="flex shrink-0 items-center gap-1.5 pl-9 sm:pl-0">
            <button
              type="button"
              onclick={() => handleOpenEditConn(conn)}
              class="inline-flex h-7 items-center gap-1 rounded-md border border-border bg-surface px-2 text-[11px] font-medium text-text-main transition-colors hover:border-brand-500/40 hover:text-brand-500"
            >
              <span class="material-symbols-outlined text-[14px]" aria-hidden="true">edit</span>
              Edit
            </button>
            <button
              type="button"
              onclick={() => (deleteConnTarget = conn)}
              class="inline-flex h-7 items-center gap-1 rounded-md border border-rose-500/20 bg-surface px-2 text-[11px] font-medium text-rose-500 transition-colors hover:bg-rose-500/10"
            >
              <span class="material-symbols-outlined text-[14px]" aria-hidden="true">delete</span>
              Delete
            </button>
          </div>
        </li>
      {/each}
    </ul>
  {/if}
</section>

<Modal
  isOpen={showAddConnModal}
  onClose={() => (showAddConnModal = false)}
  title={`Add ${provider.name} Connection`}
  icon="key"
  size="md"
>
  <div class="space-y-3">
    {#if newConnError}
      <div
        class="rounded-lg border border-rose-500/30 bg-rose-500/10 px-2.5 py-2 text-[11px] text-rose-500"
      >
        {newConnError}
      </div>
    {/if}
    <div>
      <label for="media-conn-key" class="mb-1 block text-[10px] font-semibold uppercase tracking-wider text-text-subtle"
        >API Key / Token</label
      >
      <input
        id="media-conn-key"
        type="password"
        bind:value={newConnKey}
        placeholder="Enter API key"
        class="h-9 w-full rounded-lg border border-border bg-surface-2 px-2.5 font-mono text-xs text-text-main focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
      />
    </div>
    <div>
      <label for="media-conn-name" class="mb-1 block text-[10px] font-semibold uppercase tracking-wider text-text-subtle"
        >Display Name (optional)</label
      >
      <input
        id="media-conn-name"
        type="text"
        bind:value={newConnName}
        placeholder="e.g. Primary Account"
        class="h-9 w-full rounded-lg border border-border bg-surface-2 px-2.5 text-xs text-text-main focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
      />
    </div>
  </div>
  {#snippet footer()}
    <Button variant="secondary" onclick={() => (showAddConnModal = false)}>Cancel</Button>
    <Button onclick={handleSaveNewConnection} loading={isSavingConn}>Add Connection</Button>
  {/snippet}
</Modal>

<Modal
  isOpen={!!editingConn}
  onClose={() => (editingConn = null)}
  title="Edit Connection"
  icon="key"
  size="md"
>
  <div class="space-y-3">
    <div>
      <label for="media-conn-edit-name" class="mb-1 block text-[10px] font-semibold uppercase tracking-wider text-text-subtle"
        >Display Name</label
      >
      <input
        id="media-conn-edit-name"
        type="text"
        bind:value={editConnName}
        class="h-9 w-full rounded-lg border border-border bg-surface-2 px-2.5 text-xs text-text-main focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
      />
    </div>
    <div class="flex items-center justify-between rounded-lg border border-border bg-surface-2 px-2.5 py-2">
      <div class="min-w-0">
        <p class="text-xs font-medium text-text-main">Active</p>
        <p class="text-[10px] text-text-muted">Turn off to stop using this credential everywhere.</p>
      </div>
      <Toggle size="sm" checked={isEditingActive} label="Active" onChange={(v) => (isEditingActive = v)} />
    </div>
  </div>
  {#snippet footer()}
    <Button variant="secondary" onclick={() => (editingConn = null)}>Cancel</Button>
    <Button onclick={handleSaveEditedConn} loading={isSavingEdit}>Save</Button>
  {/snippet}
</Modal>

<ConfirmModal
  isOpen={!!deleteConnTarget}
  onClose={() => (deleteConnTarget = null)}
  onConfirm={confirmDeleteConn}
  title="Delete connection"
  message={deleteConnTarget
    ? `Delete the connection "${deleteConnTarget.displayName || deleteConnTarget.name || deleteConnTarget.id}"? Requests will stop using it immediately.`
    : ''}
  confirmText="Delete"
  loading={deleteConnBusy}
/>
