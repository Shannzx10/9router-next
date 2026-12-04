<script lang="ts">
  import { api, type SystemVersionInfo } from '../api/client'
  import { marked } from 'marked'
  import { copyToClipboard } from '../lib/clipboard'
  import Modal from '../lib/ui/Modal.svelte'

  let {
    isOpen = $bindable(false),
    updateInfo = null,
    currentVersion = '',
  }: {
    isOpen?: boolean
    updateInfo?: SystemVersionInfo | null
    currentVersion?: string
  } = $props()

  let isUpdating = $state(false)
  let updateStatus = $state<'idle' | 'updating' | 'success' | 'error'>('idle')
  let updateMsg = $state('')
  let copied = $state(false)
  let shutdownCountdown = $state(0)
  let shutdownPending = $state(false)
  let isDisconnected = $state(false)
  let releaseNotesHtml = $state('')
  let isLoadingChangelog = $state(false)
  let notesForKey = $state<string | null>(null)
  let shutdownTimer: ReturnType<typeof setInterval> | null = null
  // Bumped on every dismissal so a late continuation can tell its
  // operation was cancelled and must not act.
  let shutdownToken = 0

  const INSTALL_CMD = '9router-next update'

  marked.setOptions({ gfm: true, breaks: true })

  // marked.parse is synchronous unless `async` is set, so it returns a string
  // and must not be chained with .then().
  function toHtml(md: string): string {
    return marked.parse(md, { async: false }) as string
  }

  $effect(() => {
    const key = updateInfo?.latestVersion ?? ''
    if (!isOpen || notesForKey === key) return
    notesForKey = key
    releaseNotesHtml = ''
    isLoadingChangelog = false
    if (updateInfo?.releaseNotes) {
      releaseNotesHtml = toHtml(updateInfo.releaseNotes)
      return
    }
    isLoadingChangelog = true
    api
      .getChangelog()
      .then((md) => {
        // Ignore a response that arrived after the version moved on.
        if (md && notesForKey === key) releaseNotesHtml = toHtml(md)
      })
      .catch(() => {})
      .finally(() => {
        // Only the request that still owns the key may clear the spinner.
        if (notesForKey === key) isLoadingChangelog = false
      })
  })

  function clearShutdownTimer() {
    if (shutdownTimer !== null) {
      clearInterval(shutdownTimer)
      shutdownTimer = null
    }
    shutdownCountdown = 0
  }

  // Every dismiss path goes through here, so an in-flight update is never
  // abandoned and a pending shutdown countdown never outlives the modal.
  function dismiss() {
    if (isUpdating) return
    // Invalidate anything still awaiting, so a late clipboard result cannot
    // start a countdown behind a closed modal.
    shutdownToken++
    shutdownPending = false
    clearShutdownTimer()
    updateStatus = 'idle'
    updateMsg = ''
    isOpen = false
  }

  async function copyInstallCmd(): Promise<boolean> {
    const ok = await copyToClipboard(INSTALL_CMD)
    if (!ok) {
      return false
    }
    copied = true
    setTimeout(() => {
      copied = false
    }, 2000)
    return true
  }

  async function shutdownServer() {
    try {
      await api.shutdownServer()
      isDisconnected = true
    } catch (err: any) {
      updateStatus = 'error'
      updateMsg = err?.message || 'Could not stop the server. Restart it manually.'
    }
  }

  async function handleAutoUpdate() {
    // An auto update and a manual shutdown must never both be in flight:
    // cancel the countdown and invalidate a clipboard write still in the air.
    clearShutdownTimer()
    shutdownToken++
    shutdownPending = false
    isUpdating = true
    updateStatus = 'updating'
    updateMsg = 'Downloading and applying binary update...'
    try {
      const res = await api.triggerUpdate()
      updateStatus = 'success'
      updateMsg = res?.message || 'Update installed successfully. Process is restarting...'
      setTimeout(() => {
        globalThis.location.reload()
      }, 3500)
    } catch (err: any) {
      updateStatus = 'error'
      updateMsg = err?.message || 'Auto update failed. Please run update command manually.'
      isUpdating = false
    }
  }

  async function handleCopyAndShutdown() {
    if (shutdownPending || shutdownTimer !== null) return
    const token = ++shutdownToken
    shutdownPending = true
    const didCopy = await copyInstallCmd()
    // Dismissed (or superseded) while the clipboard call was in flight.
    if (token !== shutdownToken) return
    shutdownPending = false
    if (!didCopy) {
      updateStatus = 'error'
      updateMsg = `Could not copy "${INSTALL_CMD}". Copy it manually before stopping the server.`
      return
    }
    let remaining = 5
    shutdownCountdown = remaining
    shutdownTimer = setInterval(() => {
      remaining -= 1
      shutdownCountdown = remaining
      if (remaining <= 0) {
        clearShutdownTimer()
        shutdownServer()
      }
    }, 1000)
  }
</script>

{#if isOpen}
  <Modal
    {isOpen}
    onClose={dismiss}
    title={updateInfo?.latestVersion
      ? `Update 9router-next to v${updateInfo.latestVersion}`
      : 'Update 9router-next'}
    icon="upgrade"
    size="xl"
  >
    <div class="flex flex-col gap-4">
      <p class="text-xs text-text-muted">
        Current version: {currentVersion ? `v${currentVersion}` : 'unknown'}
      </p>

      {#if releaseNotesHtml || updateInfo?.releaseNotes || isLoadingChangelog}
        <div class="flex flex-col gap-1.5">
          <span class="text-xs font-medium text-text-muted">Changes & release notes</span>
          <div class="max-h-60 overflow-y-auto rounded-lg border border-border bg-bg p-4 text-xs leading-relaxed text-text-main changelog-body custom-scrollbar">
            {#if isLoadingChangelog}
              <div class="flex items-center justify-center gap-2 py-6 text-text-muted">
                <span class="material-symbols-outlined animate-spin text-[20px] text-brand-500">progress_activity</span>
                <span>Loading changes...</span>
              </div>
            {:else if releaseNotesHtml}
              <!-- eslint-disable-next-line svelte/no-at-html-tags -->
              {@html releaseNotesHtml}
            {:else if updateInfo?.releaseNotes}
              <p class="whitespace-pre-line">{updateInfo.releaseNotes}</p>
            {/if}
          </div>
        </div>
      {/if}

      <div class="flex flex-col gap-1.5">
        <span class="text-xs font-medium text-text-muted">Terminal command</span>
        <div class="flex items-center gap-2 rounded-lg border border-border bg-bg p-2.5">
          <code class="flex-1 truncate font-mono text-xs text-brand-500 select-all">
            {INSTALL_CMD}
          </code>
          <button
            type="button"
            onclick={copyInstallCmd}
            class="flex shrink-0 items-center gap-1 rounded-lg border border-border bg-surface px-2.5 py-1 text-xs text-text-main transition-colors hover:bg-surface-2 cursor-pointer"
          >
            <span class="material-symbols-outlined text-[14px]">content_copy</span>
            <span>{copied ? 'Copied!' : 'Copy'}</span>
          </button>
        </div>
      </div>

      {#if updateStatus === 'updating'}
        <div class="flex items-center gap-2 rounded-lg border border-blue-500/30 bg-blue-500/10 p-3 text-xs text-blue-400">
          <span class="material-symbols-outlined animate-spin text-[18px]">progress_activity</span>
          <span>{updateMsg}</span>
        </div>
      {:else if updateStatus === 'success'}
        <div class="flex items-center gap-2 rounded-lg border border-emerald-500/30 bg-emerald-500/10 p-3 text-xs text-emerald-400">
          <span class="material-symbols-outlined text-[18px]">check_circle</span>
          <span>{updateMsg}</span>
        </div>
      {:else if updateStatus === 'error'}
        <div class="flex items-center gap-2 rounded-lg border border-red-500/30 bg-red-500/10 p-3 text-xs text-red-400">
          <span class="material-symbols-outlined text-[18px]">error</span>
          <span>{updateMsg}</span>
        </div>
      {/if}
    </div>

    {#snippet footer()}
      <button
        type="button"
        onclick={dismiss}
        disabled={isUpdating}
        class="h-9 rounded-lg px-3.5 text-xs font-medium text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main cursor-pointer disabled:opacity-50"
      >
        Cancel
      </button>
      <button
        type="button"
        onclick={handleCopyAndShutdown}
        disabled={isUpdating || shutdownCountdown > 0}
        class="h-9 rounded-lg border border-border px-3.5 text-xs font-medium text-text-main transition-colors hover:bg-surface-2 cursor-pointer disabled:opacity-50"
      >
        {shutdownCountdown > 0 ? `Stopping in ${shutdownCountdown}s...` : 'Copy & shutdown'}
      </button>
      <button
        type="button"
        onclick={handleAutoUpdate}
        disabled={isUpdating}
        class="flex h-9 cursor-pointer items-center gap-1.5 rounded-lg bg-primary px-4 text-xs font-semibold text-white shadow-sm transition-colors hover:bg-primary-hover disabled:opacity-50"
      >
        <span class="material-symbols-outlined text-[16px]">autorenew</span>
        <span>{isUpdating ? 'Updating...' : 'Auto update'}</span>
      </button>
    {/snippet}
  </Modal>
{/if}

<!-- Disconnected Overlay -->
{#if isDisconnected}
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-6">
    <div class="text-center p-8 bg-surface border border-border-subtle rounded-2xl shadow-2xl max-w-sm w-full animate-in fade-in">
      <div class="flex items-center justify-center size-14 rounded-full bg-red-500/20 text-red-500 mx-auto mb-4">
        <span class="material-symbols-outlined text-[28px]">power_off</span>
      </div>
      <h2 class="text-lg font-semibold text-text-main mb-1">Server Stopped</h2>
      <p class="text-xs text-text-muted mb-4">
        Now run <code class="px-1.5 py-0.5 rounded bg-surface-2 font-mono text-amber-500">9router-next update</code> in your terminal.
      </p>
      <button
        type="button"
        onclick={() => globalThis.location.reload()}
        class="w-full py-2 px-4 rounded-lg bg-primary hover:bg-primary-hover text-white text-xs font-semibold transition-colors cursor-pointer"
      >
        Reload Dashboard
      </button>
    </div>
  </div>
{/if}
