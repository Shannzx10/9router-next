<script lang="ts">
  import { copyToClipboard } from '../../lib/clipboard'
  import { api } from '../../api/client'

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

{#if isOpen}
  <div class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <div
      class="fixed inset-0 bg-black/40 backdrop-blur-[2px]"
      role="button"
      tabindex="-1"
      aria-label="Close modal"
      onclick={onClose}
      onkeydown={(e) => {
        if (e.key === 'Escape') onClose()
      }}
    ></div>
    <div class="relative flex max-h-[85vh] w-full max-w-lg flex-col rounded-[14px] border border-border-subtle bg-surface p-5 shadow-[var(--shadow-elev)]">
      <div class="flex items-center gap-3 border-b border-border-subtle pb-4">
        <div class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-brand-500 text-white shadow-sm">
          <span class="material-symbols-outlined text-[20px]">vpn_key</span>
        </div>
        <div class="min-w-0 flex-1">
          <div class="flex items-center gap-2">
            <h3 class="text-base font-semibold text-text-main">Export Keys</h3>
            {#if !loading && withKeys.length > 0}
              <span class="rounded-full border border-border bg-surface-2 px-2 py-0.5 text-[10px] font-semibold text-text-muted">
                {withKeys.length}
              </span>
            {/if}
          </div>
          <p class="truncate text-[11px] text-text-subtle">{providerName || providerId}</p>
        </div>
        <button
          type="button"
          onclick={onClose}
          aria-label="Close"
          class="shrink-0 cursor-pointer rounded-[10px] p-1.5 text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main"
        >
          <span class="material-symbols-outlined text-[20px]">close</span>
        </button>
      </div>

      <div class="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto py-4">
        {#if loading}
          <p class="py-6 text-center text-sm text-text-muted">Loading…</p>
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

      {#if !loading && withKeys.length > 0}
        <div class="flex items-center justify-between border-t border-border-subtle pt-4">
          <button
            type="button"
            onclick={copyAll}
            class="inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-[8px] bg-brand-500 px-4 text-xs font-semibold text-white shadow-sm transition-all duration-150 ease-out hover:bg-brand-600 active:scale-[0.97]"
          >
            <span class="material-symbols-outlined text-[18px]">
              {copiedId === '__all__' ? 'check' : 'content_copy'}
            </span>
            {copiedId === '__all__' ? 'Copied' : 'Copy All'}
          </button>
          <button
            type="button"
            onclick={onClose}
            class="inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-[8px] border border-border bg-surface-2 px-4 text-xs font-semibold text-text-main transition-all duration-150 ease-out hover:bg-surface-3 active:scale-[0.97]"
          >
            Close
          </button>
        </div>
      {/if}
    </div>
  </div>
{/if}
