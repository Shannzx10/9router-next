<script lang="ts">
  import { copyToClipboard } from '../../lib/clipboard'
  import { api } from '../../api/client'
  import LoadingBlock from '../../lib/ui/LoadingBlock.svelte'
  import Modal from '../../lib/ui/Modal.svelte'
  import Button from '../../lib/ui/Button.svelte'

  interface Props {
    isOpen?: boolean
    providerId: string
    providerName: string
    onClose: () => void
  }

  let {
    isOpen = false,
    providerId,
    providerName,
    onClose,
  }: Props = $props()

  let keys = $state<Array<{ id: string; name: string; authType: string; key: string }>>([])
  let loading = $state(false)
  let copiedId = $state<string | null>(null)

  $effect(() => {
    if (!isOpen) return
    let cancelled = false
    loading = true
    copiedId = null
    api.exportProviderKeys(providerId)
      .then((res) => {
        if (!cancelled) keys = res?.connections || []
      })
      .catch(() => {
        if (!cancelled) keys = []
      })
      .finally(() => {
        if (!cancelled) loading = false
      })
    return () => {
      cancelled = true
    }
  })

  async function copy(item: { id: string; key: string }) {
    await copyToClipboard(item.key)
    copiedId = item.id
    setTimeout(() => {
      if (copiedId === item.id) copiedId = null
    }, 1500)
  }

  async function copyAll() {
    const text = keys.filter((k) => k.key).map((k) => `${k.name}: ${k.key}`).join('\n')
    await copyToClipboard(text)
    copiedId = '__all__'
    setTimeout(() => {
      if (copiedId === '__all__') copiedId = null
    }, 1500)
  }

  const withKeys = $derived(keys.filter((k) => k.key))
</script>

<Modal {isOpen} {onClose} title="Export Keys" icon="vpn_key" size="lg">
  <div class="flex flex-col gap-2">
    <div class="flex items-center gap-2">
      <p class="min-w-0 flex-1 truncate text-xs text-text-muted">{providerName || providerId}</p>
      {#if !loading && withKeys.length > 0}
        <span class="rounded-full border border-border bg-surface-2 px-2 py-0.5 text-[10px] font-semibold text-text-muted">
          {withKeys.length} keys
        </span>
      {/if}
    </div>
    {#if loading}
      <LoadingBlock class="py-6" />
    {:else if withKeys.length === 0}
      <p class="py-6 text-center text-sm text-text-muted">No keys stored for this provider.</p>
    {:else}
      {#each withKeys as item (item.id)}
        <div class="flex items-center justify-between gap-3 rounded-lg border border-border bg-surface-2/40 px-3 py-2.5">
          <div class="min-w-0 flex-1">
            <p class="truncate text-xs text-text-muted">{item.name}</p>
            <p class="break-all font-mono text-sm text-text-main">{item.key}</p>
          </div>
          <button
            type="button"
            onclick={() => copy(item)}
            title="Copy key"
            class="shrink-0 cursor-pointer rounded-lg p-1.5 transition-colors hover:bg-surface-3 {copiedId === item.id ? 'text-green-500' : 'text-text-muted hover:text-brand-500'}"
          >
            <span class="material-symbols-outlined text-[18px]">
              {copiedId === item.id ? 'check' : 'content_copy'}
            </span>
          </button>
        </div>
      {/each}
    {/if}
  </div>

  {#snippet footer()}
    <Button variant="ghost" onclick={onClose}>Close</Button>
    {#if !loading && withKeys.length > 0}
      <Button variant="primary" onclick={copyAll}>
        <span class="material-symbols-outlined text-[18px]">
          {copiedId === '__all__' ? 'check' : 'content_copy'}
        </span>
        {copiedId === '__all__' ? 'Copied' : 'Copy All'}
      </Button>
    {/if}
  {/snippet}
</Modal>
