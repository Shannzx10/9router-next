<script lang="ts">
  import type { Snippet } from 'svelte'

  // One framed panel for a target kind. The header carries the icon, the
  // kind, its live count and the action that adds another one; the body is a
  // divided list so every kind reads the same way.
  let {
    icon,
    title,
    subtitle,
    count,
    actions,
    children,
  }: {
    icon: string
    title: string
    subtitle?: string
    count: number
    actions?: Snippet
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
    {#if actions}
      <div class="flex shrink-0 items-center gap-1.5">
        {@render actions()}
      </div>
    {/if}
  </div>
  <div class="divide-y divide-border-subtle/60">
    {@render children()}
  </div>
</section>
