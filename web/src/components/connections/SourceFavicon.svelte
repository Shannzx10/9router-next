<script lang="ts">
  // A cited source's favicon, proxied through the gateway: the dashboard may
  // not load assets from third-party origins (§6.G), so the browser asks our
  // own origin (/api/providers/favicon) and the server fetches the icon.
  //
  // One fixed-size circle, always: the stack overlaps these with negative
  // spacing, so any height difference would misalign the row.
  interface Props {
    url: string
    sizeClass?: string
  }
  let { url, sizeClass = 'size-5' }: Props = $props()
  let failed = $state(false)
  const host = $derived.by(() => {
    try {
      return new URL(url).host.replace(/^www\./, '')
    } catch {
      return url
    }
  })
  const origin = $derived.by(() => {
    try {
      return new URL(url).origin
    } catch {
      return ''
    }
  })
</script>

<span
  class="{sizeClass} inline-flex shrink-0 items-center justify-center overflow-hidden rounded-full border border-border {failed ||
  !origin
    ? 'bg-surface-2 text-[9px] font-bold uppercase text-brand-500'
    : 'bg-white dark:bg-zinc-900'}"
>
  {#if failed || !origin}
    {(host || 'W').slice(0, 1)}
  {:else}
    <img
      src={`/api/providers/favicon?url=${encodeURIComponent(origin)}`}
      alt={host}
      loading="lazy"
      class="size-3 object-contain"
      onerror={() => (failed = true)}
    />
  {/if}
</span>
