<script lang="ts">
  import type { Snippet } from 'svelte'
  import Menu from '../../lib/ui/Menu.svelte'
  import MenuItem from '../../lib/ui/MenuItem.svelte'

  // One framed panel for a target kind. The header carries the icon, the
  // kind, its live count and the action that adds another one; the body is a
  // divided list so every kind reads the same way. A section with several
  // rows also gets one bulk menu instead of a button per verb.
  let {
    icon,
    title,
    subtitle,
    count,
    actions,
    bulk,
    children,
  }: {
    icon: string
    title: string
    subtitle?: string
    count: number
    actions?: Snippet
    bulk?: {
      noun: string
      busy: boolean
      allEnabled?: boolean
      anyEnabled?: boolean
      onEnableAll?: () => void
      onDisableAll?: () => void
      onDeleteAll?: () => void
    }
    children: Snippet
  } = $props()
</script>

<section class="overflow-hidden rounded-[14px] border border-border bg-surface shadow-[var(--shadow-soft)]">
  <div class="flex items-start gap-3 border-b border-border-subtle px-3.5 py-3">
    <span class="mt-0.5 flex size-7 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500">
      <span class="material-symbols-outlined text-[16px]" aria-hidden="true">{icon}</span>
    </span>
    <div class="min-w-0 flex-1">
      <div class="flex flex-wrap items-center gap-1.5">
        <h2 class="text-sm font-semibold text-text-main">{title}</h2>
        <span class="rounded-full border border-border bg-surface-2 px-1.5 py-0.5 text-[10px] font-semibold tabular-nums text-text-muted">
          {count}
        </span>
      </div>
      {#if subtitle}
        <p class="mt-0.5 text-[11px] leading-snug text-text-muted">{subtitle}</p>
      {/if}
    </div>
    {#if actions || bulk}
      <div class="flex shrink-0 items-center gap-1.5">
        {#if bulk}
          <Menu
            label={`Bulk actions for ${title}`}
            triggerIcon="checklist"
            iconOnly
            hideLabel
            disabled={bulk.busy}
          >
            {#if bulk.onEnableAll}
              <MenuItem
                label="Enable all"
                icon="toggle_on"
                disabled={bulk.busy || bulk.allEnabled}
                onSelect={bulk.onEnableAll}
              />
            {/if}
            {#if bulk.onDisableAll}
              <MenuItem
                label="Disable all"
                icon="toggle_off"
                disabled={bulk.busy || !bulk.anyEnabled}
                onSelect={bulk.onDisableAll}
              />
            {/if}
            {#if bulk.onDeleteAll}
              <MenuItem
                label={`Delete all ${bulk.noun}…`}
                icon="delete_sweep"
                danger
                disabled={bulk.busy}
                onSelect={bulk.onDeleteAll}
              />
            {/if}
          </Menu>
        {/if}
        {#if actions}
          {@render actions()}
        {/if}
      </div>
    {/if}
  </div>
  <div class="divide-y divide-border-subtle/60">
    {@render children()}
  </div>
</section>
