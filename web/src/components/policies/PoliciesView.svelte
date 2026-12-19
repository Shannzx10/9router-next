<script lang="ts">
  import { onMount } from 'svelte'
  import { Copy, Key, Pencil, Plus, Trash2 } from 'lucide-svelte'
  import { api, ApiError, type Policy } from '../../api/client'
  import { notifications } from '../../lib/notifications'
  import Card from '../../lib/ui/Card.svelte'
  import ConfirmModal from '../../lib/ui/ConfirmModal.svelte'
  import LoadingBlock from '../../lib/ui/LoadingBlock.svelte'
  import PolicyChips from './PolicyChips.svelte'
  import PolicyFormModal from './PolicyFormModal.svelte'
  import { duplicateName, groupPolicies } from './policyForm'

  let policies = $state<Policy[]>([])
  let loading = $state(true)
  let loadError = $state('')
  // The form modal: null closed, 'create', or the policy being edited.
  // Shortened so it reads at a glance on a phone; the header keeps it on one
// full-width line there. Both placements render this same constant.
const HEADER_DESCRIPTION =
  'Every key follows one policy: its rate limits, budget and model access.'
let formTarget = $state<Policy | 'create' | null>(null)
  let deleteTarget = $state<Policy | null>(null)
  let deleting = $state(false)
  let duplicatingId = $state<string | null>(null)

  const groups = $derived(groupPolicies(policies))

  async function load() {
    loading = true
    loadError = ''
    try {
      const res = await api.getPolicies()
      policies = Array.isArray(res) ? res : []
    } catch (err) {
      loadError = err instanceof Error ? err.message : String(err)
    } finally {
      loading = false
    }
  }

  onMount(load)

  function onSaved(saved: Policy) {
    formTarget = null
    notifications.success(`Policy "${saved.name}" saved.`)
    void load()
  }

  async function duplicate(policy: Policy) {
    if (duplicatingId) return
    duplicatingId = policy.id
    try {
      const copy = await api.duplicatePolicy(policy.id, duplicateName(policy, policies))
      notifications.success(`Duplicated as "${copy.name}" — edit it to make it yours.`)
      await load()
      // Open the copy straight away: duplicating is how a template becomes an
      // editable policy, and the next step is always adjusting it.
      const fresh = policies.find((p) => p.id === copy.id)
      if (fresh) formTarget = fresh
    } catch (err) {
      notifications.error(err instanceof Error ? err.message : String(err))
    } finally {
      duplicatingId = null
    }
  }

  async function confirmDelete() {
    const target = deleteTarget
    if (!target || deleting) return
    deleting = true
    try {
      await api.deletePolicy(target.id)
      deleteTarget = null
      notifications.success(`Policy "${target.name}" deleted.`)
      await load()
    } catch (err) {
      deleteTarget = null
      // A 409 carries the assigned-key count: name it, so the operator knows
      // how many keys to move before the delete can succeed.
      const keyCount =
        err instanceof ApiError && err.body && typeof err.body === 'object'
          ? (err.body as { keyCount?: unknown }).keyCount
          : undefined
      if (typeof keyCount === 'number' && keyCount > 0) {
        notifications.error(
          `"${target.name}" is still assigned to ${keyCount} key${keyCount === 1 ? '' : 's'}. Reassign ${keyCount === 1 ? 'it' : 'them'} to another policy first.`,
        )
      } else {
        notifications.error(err instanceof Error ? err.message : String(err))
      }
      void load()
    } finally {
      deleting = false
    }
  }
</script>

{#snippet policyCard(policy: Policy)}
  <li class="flex flex-col gap-3 rounded-[10px] border border-border bg-surface p-4 shadow-[var(--shadow-soft)]">
    <div class="flex items-start gap-2.5">
      <span class="flex size-9 shrink-0 items-center justify-center rounded-[10px] {policy.isTemplate ? 'bg-surface-2 text-text-muted' : 'bg-brand-500/10 text-brand-500'}">
        <span class="material-symbols-outlined text-[18px]" aria-hidden="true">{policy.isTemplate ? 'bookmark' : 'policy'}</span>
      </span>
      <div class="min-w-0 flex-1">
        <p class="truncate text-sm font-semibold text-text-main">{policy.name}</p>
        {#if policy.description}
          <p class="mt-0.5 text-[11px] leading-relaxed text-text-subtle">{policy.description}</p>
        {/if}
      </div>
      <span class="inline-flex shrink-0 items-center gap-1 rounded-md bg-surface-2 px-2 py-0.5 text-[11px] font-medium text-text-muted" title="Keys assigned to this policy">
        <Key class="w-3 h-3" />
        {policy.keyCount}
      </span>
    </div>

    <PolicyChips {policy} />

    <div class="mt-auto flex flex-wrap items-center gap-1.5 border-t border-border-subtle pt-3">
      {#if policy.isTemplate}
        <!-- Templates are read-only by design: the way to change one is to
             duplicate it into an editable policy. -->
        <button
          type="button"
          onclick={() => duplicate(policy)}
          disabled={duplicatingId !== null}
          class="inline-flex h-8 items-center gap-1.5 rounded-lg bg-brand-500 px-3 text-[11px] font-semibold text-white transition hover:bg-brand-600 disabled:opacity-50 cursor-pointer"
        >
          <Copy class="w-3.5 h-3.5" />
          {duplicatingId === policy.id ? 'Duplicating…' : 'Duplicate to edit'}
        </button>
        <span class="text-[10px] text-text-subtle">Template — assign as-is, or duplicate to customize.</span>
      {:else}
        <button
          type="button"
          onclick={() => (formTarget = policy)}
          class="inline-flex h-8 items-center gap-1.5 rounded-lg border border-border bg-surface-2 px-3 text-[11px] font-medium text-text-main transition hover:bg-surface-3 cursor-pointer"
        >
          <Pencil class="w-3.5 h-3.5" />
          Edit
        </button>
        <button
          type="button"
          onclick={() => duplicate(policy)}
          disabled={duplicatingId !== null}
          class="inline-flex h-8 items-center gap-1.5 rounded-lg border border-border bg-surface-2 px-3 text-[11px] font-medium text-text-main transition hover:bg-surface-3 disabled:opacity-50 cursor-pointer"
        >
          <Copy class="w-3.5 h-3.5" />
          Duplicate
        </button>
        <button
          type="button"
          onclick={() => (deleteTarget = policy)}
          class="ml-auto inline-flex h-8 items-center gap-1.5 rounded-lg border border-rose-500/30 px-3 text-[11px] font-medium text-rose-500 transition hover:bg-rose-500/10 cursor-pointer"
        >
          <Trash2 class="w-3.5 h-3.5" />
          Delete
        </button>
      {/if}
    </div>
  </li>
{/snippet}

<div class="space-y-4">
  <Card padding="md" radius="10px" class="space-y-4">
    <!-- Same reading order as the endpoint page: icon, title tight over its
         description. The icon is an ordinary box centred against the block
         but taken out of the flow, so it cannot push the description away
         from the title; the action sits in the title row's corner and the
         description runs the full column width under it. -->
    <div class="relative min-h-12 pl-[60px] pr-1">
      <div class="absolute left-0 top-1/2 -translate-y-1/2 p-3 rounded-[10px] bg-brand-500/10 text-brand-500">
        <span class="flex h-6 w-6 items-center justify-center" aria-hidden="true">
          <span class="material-symbols-outlined text-[24px] leading-none">policy</span>
        </span>
      </div>
      <div class="flex min-w-0 items-center gap-3">
        <h2 class="min-w-0 flex-1 pr-28 text-xl sm:text-2xl font-bold text-text-main">Policies</h2>
      </div>
      <button
        type="button"
        onclick={() => (formTarget = 'create')}
        class="absolute right-1 -top-2 inline-flex items-center gap-1.5 px-4 py-1.5 rounded-lg bg-brand-500 hover:bg-brand-600 text-white text-xs font-semibold transition cursor-pointer"
      >
        <Plus class="w-3.5 h-3.5" />
        <span class="hidden sm:inline">New Policy</span>
        <span class="sm:hidden">New</span>
      </button>
      <p class="text-[11px] text-text-subtle">{HEADER_DESCRIPTION}</p>
    </div>

    {#if loading}
      <LoadingBlock label="Loading policies…" />
    {:else if loadError}
      <div class="rounded-[10px] border border-rose-500/30 bg-rose-500/10 px-4 py-3 text-xs leading-relaxed text-rose-600 dark:text-rose-400">
        <p class="font-semibold">Policies could not be loaded.</p>
        <p>{loadError}</p>
        <button
          type="button"
          onclick={load}
          class="mt-2 rounded-lg border border-rose-500/30 px-3 py-1.5 text-[11px] font-semibold transition hover:bg-rose-500/10 cursor-pointer"
        >
          Retry
        </button>
      </div>
    {:else if policies.length === 0}
      <div class="text-center py-12 space-y-3">
        <div class="inline-flex items-center justify-center w-14 h-14 rounded-[10px] bg-brand-500/10 text-brand-500">
          <span class="material-symbols-outlined text-[28px]" aria-hidden="true">policy</span>
        </div>
        <div class="space-y-1">
          <p class="text-text-main font-medium text-sm">No policies yet</p>
          <p class="mx-auto max-w-sm text-xs leading-relaxed text-text-muted">
            API keys need a policy before they can be created. Make your first one — start
            unrestricted, or set the limits a buyer key should live under.
          </p>
        </div>
        <button
          type="button"
          onclick={() => (formTarget = 'create')}
          class="inline-flex items-center gap-1.5 px-4 py-2 rounded-lg bg-brand-500 hover:bg-brand-600 text-white text-xs font-semibold transition cursor-pointer"
        >
          <Plus class="w-3.5 h-3.5" />
          Create Policy
        </button>
      </div>
    {:else}
      {#if groups.mine.length > 0}
        <section class="space-y-2.5">
          <h3 class="px-1 text-[11px] font-bold uppercase tracking-wider text-text-subtle">My Policies</h3>
          <ul class="grid grid-cols-1 gap-3 lg:grid-cols-2">
            {#each groups.mine as policy (policy.id)}
              {@render policyCard(policy)}
            {/each}
          </ul>
        </section>
      {/if}
      {#if groups.templates.length > 0}
        <section class="space-y-2.5">
          <h3 class="px-1 text-[11px] font-bold uppercase tracking-wider text-text-subtle">Templates</h3>
          <ul class="grid grid-cols-1 gap-3 lg:grid-cols-2">
            {#each groups.templates as policy (policy.id)}
              {@render policyCard(policy)}
            {/each}
          </ul>
        </section>
      {/if}
    {/if}
  </Card>
</div>

{#if formTarget}
  <PolicyFormModal
    policy={formTarget === 'create' ? null : formTarget}
    onClose={() => (formTarget = null)}
    {onSaved}
  />
{/if}

<ConfirmModal
  isOpen={deleteTarget !== null}
  title="Delete policy"
  message={deleteTarget
    ? deleteTarget.keyCount > 0
      ? `"${deleteTarget.name}" is assigned to ${deleteTarget.keyCount} key${deleteTarget.keyCount === 1 ? '' : 's'}. Deleting is refused while keys use it — reassign them first.`
      : `Delete "${deleteTarget.name}"? No keys use it. This cannot be undone.`
    : ''}
  confirmText="Delete"
  variant="danger"
  loading={deleting}
  onClose={() => (deleteTarget = null)}
  onConfirm={confirmDelete}
/>
