<!--
  NotificationsBell — the header bell for app notifications.

  Warnings used to be banners inside the page that raised them; they now
  publish to lib/notifications and surface here, so the page itself stays
  clean and every warning is in one place. The panel follows the Menu
  component's placement approach (portalled, fixed, measured against the
  trigger) for the same reason: the header's backdrop-blur would otherwise
  become the panel's containing block and lay it out off-screen.
-->
<script lang="ts">
  import { AlertTriangle, Bell, CheckCheck, Info, X } from 'lucide-svelte'
  import {
    dismissNotification,
    visibleNotifications,
    type AppNotification,
  } from '../notifications.svelte'
  import { portal } from './portal'
  import { maxPanelWidth, placePanel, placementStyle } from './menuPosition'

  const items = $derived(visibleNotifications())

  let open = $state(false)
  let trigger: HTMLButtonElement | null = $state(null)
  let panel: HTMLDivElement | null = $state(null)
  let panelStyle = $state('')

  function place(): void {
    if (!trigger || !panel) return
    panelStyle = placementStyle(
      placePanel({
        align: 'right',
        rect: trigger.getBoundingClientRect(),
        panelWidth: panel.offsetWidth,
      }),
    )
  }

  function close(): void {
    open = false
  }

  function onKeydown(event: KeyboardEvent): void {
    if (event.key === 'Escape') {
      close()
      trigger?.focus()
    }
    if (event.key === 'Tab') close()
  }

  $effect(() => {
    if (!open) return
    function handleDocClick(e: MouseEvent): void {
      const target = e.target as HTMLElement | null
      if (!trigger?.contains(target) && !panel?.contains(target)) close()
    }
    function reposition(): void {
      place()
    }
    document.addEventListener('click', handleDocClick)
    document.addEventListener('keydown', onKeydown)
    window.addEventListener('resize', reposition)
    window.addEventListener('scroll', reposition, true)
    return () => {
      document.removeEventListener('click', handleDocClick)
      document.removeEventListener('keydown', onKeydown)
      window.removeEventListener('resize', reposition)
      window.removeEventListener('scroll', reposition, true)
    }
  })

  $effect(() => {
    if (open && panel) place()
  })

  function severityIcon(n: AppNotification) {
    return n.severity === 'info' ? Info : AlertTriangle
  }
</script>

<div class="relative shrink-0">
  <button
    bind:this={trigger}
    type="button"
    aria-haspopup="dialog"
    aria-expanded={open}
    aria-label={items.length > 0 ? `Notifications, ${items.length} unread` : 'Notifications'}
    title="Notifications"
    onclick={() => (open = !open)}
    class="relative flex items-center justify-center rounded-full border border-border bg-surface-2 p-2 text-text-muted transition-colors hover:border-brand-500/40 hover:text-text-main cursor-pointer"
  >
    <Bell class="h-4 w-4" />
    {#if items.length > 0}
      <span
        class="absolute -right-1 -top-1 flex h-4 min-w-4 items-center justify-center rounded-full bg-danger px-1 text-[9px] font-bold text-white"
        aria-hidden="true"
      >
        {items.length}
      </span>
    {/if}
  </button>

  {#if open}
    <div
      use:portal
      bind:this={panel}
      role="dialog"
      aria-label="Notifications"
      tabindex="-1"
      style="{panelStyle};width:min(22rem, {maxPanelWidth()})"
      onkeydown={onKeydown}
      class="fixed z-50 rounded-[20px] border border-border bg-surface p-2 shadow-[var(--shadow-elev)]"
    >
      <div class="flex items-center justify-between px-2 pb-1.5 pt-1">
        <p class="text-xs font-bold text-text-main">Notifications</p>
        <span class="text-[11px] text-text-subtle">
          {items.length === 0 ? 'All clear' : `${items.length} active`}
        </span>
      </div>
      {#if items.length === 0}
        <div class="flex flex-col items-center gap-1.5 px-3 py-6 text-center">
          <CheckCheck class="h-6 w-6 text-success" />
          <p class="text-xs text-text-muted">No notifications. Everything looks good.</p>
        </div>
      {:else}
        <ul class="max-h-[60vh] space-y-1.5 overflow-y-auto">
          {#each items as n (n.id)}
            {@const Icon = severityIcon(n)}
            <li
              class="rounded-2xl p-3 {n.severity === 'info'
                ? 'bg-info/10'
                : n.severity === 'danger'
                  ? 'bg-danger/10'
                  : 'bg-amber-500/10'}"
            >
              <div class="flex items-start gap-2">
                <Icon
                  class="mt-0.5 h-4 w-4 shrink-0 {n.severity === 'info'
                    ? 'text-info'
                    : n.severity === 'danger'
                      ? 'text-danger'
                      : 'text-amber-500'}"
                />
                <div class="min-w-0 flex-1">
                  <p class="text-xs font-semibold text-text-main">{n.title}</p>
                  <p class="mt-0.5 text-[11px] leading-relaxed text-text-muted">{n.message}</p>
                  {#if n.actionLabel && n.onAction}
                    <button
                      type="button"
                      onclick={() => {
                        n.onAction?.()
                        close()
                      }}
                      class="mt-1.5 text-[11px] font-semibold text-brand-500 underline hover:opacity-80 cursor-pointer"
                    >
                      {n.actionLabel}
                    </button>
                  {/if}
                </div>
                {#if n.dismissible}
                  <button
                    type="button"
                    onclick={() => dismissNotification(n.id)}
                    aria-label={`Dismiss: ${n.title}`}
                    class="shrink-0 rounded-full p-1 text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main cursor-pointer"
                  >
                    <X class="h-3.5 w-3.5" />
                  </button>
                {/if}
              </div>
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  {/if}
</div>
