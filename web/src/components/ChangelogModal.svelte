<script lang="ts">
  import { api } from '../api/client'
  import { marked } from 'marked'
  import { pushEscapeHandler } from '../lib/ui/escapeStack'
  import RibbonLoader from '../lib/ui/RibbonLoader.svelte'

  let {
    isOpen = false,
    onClose = () => {},
  }: {
    isOpen?: boolean
    onClose?: () => void
  } = $props()

  let html = $state('')
  let loading = $state(false)
  let error = $state('')

  marked.setOptions({ gfm: true, breaks: true })

  async function fetchChangelog() {
    loading = true
    error = ''
    try {
      const md = await api.getChangelog()
      html = await marked.parse(md)
    } catch (err: any) {
      error = err?.message || 'Failed to load change log'
    } finally {
      loading = false
    }
  }

  $effect(() => {
    // Fetch on every open, not only the first one. The changelog is assembled
    // from CHANGELOG.md + the live .changes/ fragments, so a page that was
    // loaded before a fragment merged must not keep showing an empty
    // [Unreleased] section until a full reload.
    if (isOpen) fetchChangelog()
  })

  // Escape closes only the topmost dialog, so a dialog opened over this one is
  // dismissed without taking this one with it.
  $effect(() => {
    if (!isOpen) return
    return pushEscapeHandler(onClose)
  })

  // Lock body scroll while modal is open
  $effect(() => {
    if (!isOpen) return
    const prev = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.body.style.overflow = prev
    }
  })
</script>

{#if isOpen}
  <div
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 backdrop-blur-sm p-4"
    onclick={(e) => {
      if (e.target === e.currentTarget) onClose()
    }}
  >
    <!-- Modal Card -->
    <div
      class="w-full max-w-3xl bg-surface border border-border rounded-2xl shadow-2xl flex flex-col max-h-[85vh] overflow-hidden"
    >
      <!-- Header -->
      <div class="flex items-center justify-between px-4 sm:px-6 py-4 border-b border-border shrink-0">
        <div class="flex items-center gap-2">
          <span class="material-symbols-outlined text-primary text-[22px]">history</span>
          <h2 class="text-base font-bold text-text-main">Change Log</h2>
        </div>
        <div class="flex items-center gap-2">
          <a
            href="https://github.com/Shannzx10/9router-next/releases"
            target="_blank"
            rel="noopener noreferrer"
            class="hidden sm:inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium text-text-muted hover:text-text-main hover:bg-surface-2 border border-border transition-colors"
          >
            <span class="material-symbols-outlined text-[16px]">open_in_new</span>
            GitHub Releases
          </a>
          <button
            type="button"
            onclick={onClose}
            class="text-text-muted hover:text-text-main cursor-pointer"
            aria-label="Close"
          >
            <span class="material-symbols-outlined text-[20px]">close</span>
          </button>
        </div>
      </div>

      <!-- Body -->
      <div class="p-4 sm:p-6 overflow-y-auto flex-1 custom-scrollbar">
        {#if loading}
          <div class="flex flex-col items-center justify-center py-16 text-text-muted gap-3">
            <RibbonLoader class="h-24 w-24" />
            <p class="text-sm font-medium">Loading change log...</p>
          </div>
        {:else if error}
          <div class="flex flex-col items-center justify-center py-12 text-center gap-4">
            <div class="w-12 h-12 rounded-full bg-red-500/10 text-red-500 flex items-center justify-center">
              <span class="material-symbols-outlined text-[24px]">error</span>
            </div>
            <div class="max-w-md">
              <p class="text-sm font-semibold text-text-main">Failed to load change log</p>
              <p class="text-xs text-text-muted mt-1">{error}</p>
            </div>
            <div class="flex items-center gap-3">
              <button
                type="button"
                onclick={fetchChangelog}
                class="px-4 py-2 text-xs font-semibold rounded-lg bg-primary hover:bg-primary-hover text-white transition-colors cursor-pointer"
              >
                Retry
              </button>
              <a
                href="https://github.com/Shannzx10/9router-next/blob/main/CHANGELOG.md"
                target="_blank"
                rel="noopener noreferrer"
                class="px-4 py-2 text-xs font-medium rounded-lg border border-border-subtle text-text-main hover:bg-surface-2 transition-colors"
              >
                View on GitHub
              </a>
            </div>
          </div>
        {:else if html}
          <div class="changelog-body text-text-main">
            <!-- eslint-disable-next-line svelte/no-at-html-tags -->
            {@html html}
          </div>
        {/if}
      </div>

      <!-- Footer -->
      <div class="flex items-center justify-between px-4 sm:px-6 py-3.5 border-t border-border bg-surface shrink-0">
        <a
          href="https://github.com/Shannzx10/9router-next/blob/main/CHANGELOG.md"
          target="_blank"
          rel="noopener noreferrer"
          class="text-xs text-text-muted hover:text-primary transition-colors flex items-center gap-1"
        >
          <span>View on GitHub</span>
          <span class="material-symbols-outlined text-[14px]">arrow_outward</span>
        </a>
        <button
          type="button"
          onclick={onClose}
          class="px-4 py-2 text-xs font-semibold rounded-lg bg-surface-2 hover:bg-surface-3 text-text-main transition-colors cursor-pointer border border-border"
        >
          Close
        </button>
      </div>
    </div>
  </div>
{/if}
