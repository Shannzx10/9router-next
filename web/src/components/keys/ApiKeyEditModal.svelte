<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import { Loader2, X } from 'lucide-svelte'
  import { api, type APIKey, type Policy } from '../../api/client'
  import LoadingBlock from '../../lib/ui/LoadingBlock.svelte'
  import PolicySelect from '../policies/PolicySelect.svelte'

  interface Props {
    apiKey: APIKey
    onClose: () => void
    onSaved: () => void
    /** Opens the Policies page (the no-policies guidance). */
    onOpenPolicies?: () => void
  }

  let { apiKey, onClose, onSaved, onOpenPolicies }: Props = $props()

  // A key's limits are its policy's limits, so the governance half of
  // editing a key is choosing which policy governs it; the limits
  // themselves are edited on the Policies page, where every key they
  // affect is counted. The name is the key's own, so it is edited here.
  let policies = $state<Policy[]>([])
  let loading = $state(true)
  let loadError = $state('')
  let name = $state(untrack(() => apiKey.name ?? ''))
  let policyId = $state(untrack(() => apiKey.policyId ?? ''))
  let error = $state('')
  let saving = $state(false)

  const nameChanged = $derived(name.trim() !== (apiKey.name ?? ''))
  const policyChanged = $derived(policyId !== '' && policyId !== apiKey.policyId)
  const changed = $derived(nameChanged || policyChanged)

  onMount(async () => {
    try {
      const res = await api.getPolicies()
      policies = Array.isArray(res) ? res : []
    } catch (err) {
      loadError = err instanceof Error ? err.message : String(err)
    } finally {
      loading = false
    }
  })

  async function save(e: SubmitEvent) {
    e.preventDefault()
    if (name.trim().length > 200) {
      error = 'Name is too long — 200 characters at most.'
      return
    }
    // A policy must be chosen only when the picker is actually in play: a
    // rename alone must still save when the policy list failed to load.
    if (!loadError && !loading && !policyId) {
      error = 'Choose a policy — every key needs exactly one.'
      return
    }
    if (!changed) {
      onClose()
      return
    }
    error = ''
    saving = true
    try {
      // One partial PUT carrying only what changed: an omitted field keeps
      // its stored value, and name: '' clears the name.
      await api.updateApiKey(apiKey.id, {
        ...(nameChanged ? { name: name.trim() } : {}),
        ...(policyChanged ? { policyId } : {}),
      })
      onSaved()
    } catch (err) {
      error = err instanceof Error ? err.message : String(err)
    } finally {
      saving = false
    }
  }
</script>

<div
  class="fixed inset-0 z-[100] flex items-end justify-center bg-black/75 backdrop-blur-sm p-0 sm:items-center sm:p-4"
  onclick={(e) => {
    if (e.target === e.currentTarget) onClose()
  }}
  role="presentation"
>
  <div
    class="w-full max-w-md max-h-[92dvh] overflow-y-auto rounded-t-[14px] sm:rounded-[14px] bg-surface border border-border shadow-2xl"
    role="dialog"
    aria-modal="true"
    aria-label={`Edit API key ${apiKey.name || ''}`}
  >
    <div class="flex items-center justify-between gap-3 border-b border-border px-4 py-3.5 sm:px-6">
      <div class="min-w-0">
        <h3 class="truncate text-base font-bold text-text-main">Edit API Key</h3>
        <p class="truncate text-[11px] text-text-subtle">
          {apiKey.name || 'Client Token'} · {apiKey.keyDisplay || ''}
        </p>
      </div>
      <button
        type="button"
        onclick={onClose}
        class="shrink-0 rounded-lg p-2 text-text-muted transition hover:bg-surface-2 hover:text-text-main cursor-pointer"
        aria-label="Close"
      >
        <X class="w-4 h-4" />
      </button>
    </div>

    <form onsubmit={save} class="space-y-4 px-4 py-4 sm:px-6 sm:py-5">
      <div class="space-y-1.5">
        <label for="edit-key-name" class="block text-xs font-semibold text-text-muted">Name</label>
        <input
          id="edit-key-name"
          type="text"
          bind:value={name}
          maxlength={200}
          placeholder="Client Token"
          autocomplete="off"
          class="w-full px-3 py-2 rounded-[10px] bg-bg border border-border text-sm text-text-main placeholder:text-text-subtle focus:outline-none focus:border-brand-500"
        />
        <p class="text-[11px] leading-relaxed text-text-subtle">
          Shown in this list only — renaming never changes the secret. Clear it to fall back to
          the masked key.
        </p>
      </div>

      {#if loading}
        <LoadingBlock label="Loading policies…" />
      {:else if loadError}
        <p class="rounded-[10px] border border-rose-500/30 bg-rose-500/10 px-3 py-2.5 text-xs leading-relaxed text-rose-600 dark:text-rose-400" role="alert">
          Policies could not be loaded: {loadError}
        </p>
      {:else}
        <PolicySelect
          {policies}
          bind:value={policyId}
          id="edit-key-policy"
          label="Policy"
          {onOpenPolicies}
        />
        <p class="text-[11px] leading-relaxed text-text-subtle">
          Reassigning changes this key's rate limits, budgets and model access immediately.
          To change the limits themselves, edit the policy on the Policies page.
        </p>
        {#if apiKey.expiresAt}
          <p class="text-[11px] text-text-subtle">
            This key expires {new Date(apiKey.expiresAt).toLocaleString()}.
          </p>
        {/if}
      {/if}

      {#if error}
        <p class="rounded-[10px] border border-rose-500/30 bg-rose-500/10 px-3 py-2.5 text-xs leading-relaxed text-rose-600 dark:text-rose-400" role="alert">
          {error}
        </p>
      {/if}

      <div class="flex gap-2 pt-1">
        <button
          type="submit"
          disabled={saving || (loading && !nameChanged) || (!loadError && !loading && !policyId)}
          class="flex-1 py-2.5 px-4 rounded-[10px] bg-brand-500 hover:bg-brand-600 disabled:opacity-50 text-white font-semibold text-xs transition cursor-pointer flex items-center justify-center gap-1.5"
        >
          {#if saving}
            <Loader2 class="w-3.5 h-3.5 animate-spin" />
            <span>Saving…</span>
          {:else}
            <span>{changed ? 'Save' : 'Done'}</span>
          {/if}
        </button>
        <button
          type="button"
          onclick={onClose}
          class="flex-1 py-2.5 px-4 rounded-[10px] bg-surface-2 hover:bg-surface-3 text-text-main font-semibold text-xs transition cursor-pointer border border-border"
        >
          Cancel
        </button>
      </div>
    </form>
  </div>
</div>
