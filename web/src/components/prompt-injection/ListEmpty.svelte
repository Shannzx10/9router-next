<script lang="ts">
  import type { Snippet } from 'svelte'

  // The dashed empty state shared by every list on the page: an icon, the
  // reason the list is empty in one line, what that means for traffic, and an
  // optional way out (the page-level no-match panel offers "Clear filters").
  let {
    icon = 'inbox',
    title,
    hint,
    action,
  }: {
    icon?: string
    title: string
    hint?: string
    action?: Snippet
  } = $props()
</script>

<div class="px-3.5 py-3.5">
  <div class="flex flex-col items-center justify-center gap-1.5 rounded-lg border border-dashed border-border px-4 py-8 text-center">
    <span class="material-symbols-outlined text-[24px] text-text-subtle" aria-hidden="true">{icon}</span>
    <p class="text-xs font-medium text-text-main">{title}</p>
    {#if hint}
      <p class="max-w-sm text-[11px] leading-snug text-text-muted">{hint}</p>
    {/if}
    {#if action}
      {@render action()}
    {/if}
  </div>
</div>
