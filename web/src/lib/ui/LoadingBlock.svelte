<!--
  LoadingBlock — the ribbon + caption a surface shows while it waits.

  The global AppLoader and the changelog modal already say "loading" with the
  twisted ribbon; content sections used to say it with a circular spinner, so
  the dashboard spoke two visual languages for the same state. This is the one
  in-place loader: same RibbonLoader, same caption register, sized down for a
  card, a table body or a modal section.

  `size` and `class` are pass-throughs; the defaults suit a full panel. An idle
  surface pays nothing — the ribbon loop only runs while mounted.
-->
<script lang="ts">
  import RibbonLoader from './RibbonLoader.svelte'

  let {
    label = '',
    size = 'h-16 w-16',
    class: className = 'py-10',
  }: { label?: string; size?: string; class?: string } = $props()
</script>

<div
  class="flex flex-col items-center justify-center gap-2 {className}"
  role="status"
  aria-label={label || 'Loading'}
>
  <RibbonLoader class={size} />
  {#if label}
    <p class="text-[11px] font-medium text-text-muted" aria-hidden="true">{label}</p>
  {/if}
</div>
