<script lang="ts">
  // Port of the toast stack in upstream DashboardLayout.js. The card keeps the
  // surface frame used by the rest of the dashboard; only the icon carries the
  // semantic colour, so a success toast does not repaint the whole card green.
  import { notifications, type NotificationType } from '../notifications'

  function toastStyle(type: NotificationType): { chip: string; icon: string } {
    if (type === 'success') {
      return { chip: 'bg-emerald-500/10 text-emerald-400', icon: 'check_circle' }
    }
    if (type === 'error') {
      return { chip: 'bg-rose-500/10 text-rose-400', icon: 'error' }
    }
    if (type === 'warning') {
      return { chip: 'bg-amber-500/10 text-amber-400', icon: 'warning' }
    }
    return { chip: 'bg-brand-500/10 text-brand-500', icon: 'info' }
  }
</script>

<div class="pointer-events-none fixed right-4 top-4 z-[80] flex w-[min(92vw,360px)] flex-col gap-2">
  {#each $notifications as n (n.id)}
    {@const style = toastStyle(n.type)}
    <div class="pointer-events-auto flex items-start gap-2.5 rounded-lg border border-border bg-surface px-3 py-2.5 shadow-[var(--shadow-elev)] fade-in">
      <span class="flex size-6 shrink-0 items-center justify-center rounded-full {style.chip}">
        <span class="material-symbols-outlined text-[15px] leading-none">{style.icon}</span>
      </span>
      <div class="min-w-0 flex-1">
        {#if n.title}
          <p class="mb-0.5 text-xs font-semibold text-text-main">{n.title}</p>
        {/if}
        <p class="whitespace-pre-wrap break-words text-xs leading-relaxed text-text-muted">{n.message}</p>
      </div>
      {#if n.dismissible}
        <button
          type="button"
          onclick={() => notifications.removeNotification(n.id)}
          class="-mr-1 shrink-0 rounded p-1 text-text-subtle transition-colors hover:bg-surface-2 hover:text-text-main cursor-pointer"
          aria-label="Dismiss notification"
        >
          <span class="material-symbols-outlined text-[15px] leading-none">close</span>
        </button>
      {/if}
    </div>
  {/each}
</div>
