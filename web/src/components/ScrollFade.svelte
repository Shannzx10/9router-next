<script lang="ts">
  // Horizontal strip with edge blur fades that appear only when there is more
  // content in that direction, signalling scrollability without a scrollbar.
  import type { Snippet } from 'svelte'

  interface Props {
    children?: Snippet
    outerClass?: string
    scrollerClass?: string
    /** `data-strip` value so tests/consumers can address the strip. */
    strip?: string
  }
  let { children, outerClass = '', scrollerClass = '', strip = '' }: Props = $props()

  let scroller = $state<HTMLDivElement | null>(null)
  let canLeft = $state(false)
  let canRight = $state(false)

  function measure(): void {
    const el = scroller
    if (!el) return
    const max = el.scrollWidth - el.clientWidth
    canLeft = el.scrollLeft > 1
    canRight = max > 1 && el.scrollLeft < max - 1
  }

  $effect(() => {
    const el = scroller
    if (!el) return
    const ro = new ResizeObserver(measure)
    ro.observe(el)
    const mo = new MutationObserver(measure)
    mo.observe(el, { childList: true, subtree: true, attributes: true, attributeFilter: ['src'] })
    measure()
    return () => {
      ro.disconnect()
      mo.disconnect()
    }
  })
</script>

<div class="relative min-w-0 {outerClass}">
  <div
    bind:this={scroller}
    data-strip={strip || undefined}
    onscroll={measure}
    class="flex flex-nowrap items-center gap-2 overflow-x-auto [-ms-overflow-style:none] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden {scrollerClass}"
  >
    {@render children?.()}
  </div>
  {#if canLeft}
    <div
      data-strip-fade="left"
      aria-hidden="true"
      class="pointer-events-none absolute inset-y-0 left-0 w-8 backdrop-blur-[3px] [-webkit-mask-image:linear-gradient(to_right,black,transparent)] [mask-image:linear-gradient(to_right,black,transparent)]"
    ></div>
  {/if}
  {#if canRight}
    <div
      data-strip-fade="right"
      aria-hidden="true"
      class="pointer-events-none absolute inset-y-0 right-0 w-8 backdrop-blur-[3px] [-webkit-mask-image:linear-gradient(to_left,black,transparent)] [mask-image:linear-gradient(to_left,black,transparent)]"
    ></div>
  {/if}
</div>
