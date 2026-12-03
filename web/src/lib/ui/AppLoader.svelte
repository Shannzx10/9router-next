<!--
  AppLoader — the one global loading screen (9router-next).

  A small centred ribbon (RibbonLoader) on a backdrop in the theme's own
  background colour. It replaces every per-page spinner the dashboard used
  to grow (the auth check's "Loading...", the canvas's "Connecting to
  gateway..." block) — the ribbon sits where that spinner and its caption
  used to sit. While `active` is true the overlay covers everything, and
  the page underneath renders for real, so when the overlay fades the page
  is already there — fully loaded, not a skeleton.

  The fade is the CSS transition from the original design (.6s, then the
  element hides and the ribbon unmounts, stopping its loop, so an idle
  dashboard pays nothing for it).
-->
<script lang="ts">
  import RibbonLoader from './RibbonLoader.svelte'

  let { active = false }: { active?: boolean } = $props()

  let done = $state(false)
  let gone = $state(true)
  let hideTimer: ReturnType<typeof setTimeout> | undefined

  $effect(() => {
    if (active) {
      if (hideTimer) clearTimeout(hideTimer)
      gone = false
      done = false
    } else if (!gone) {
      // Fade first, then hide for real once the transition has run —
      // removing the node mid-fade would snap.
      done = true
      hideTimer = setTimeout(() => {
        gone = true
      }, 700)
    }
  })
</script>

{#if !gone}
  <!-- The overlay is only a backdrop in the theme's own background colour —
       the loader itself is the small centred ribbon where the old spinner
       and its caption used to sit, not a full-screen black stage. -->
  <div
    role="status"
    aria-label="Loading"
    class="fixed inset-0 z-[300] flex items-center justify-center bg-bg transition-opacity duration-[600ms] {done
      ? 'invisible opacity-0'
      : 'opacity-100'}"
  >
    <RibbonLoader class="h-44 w-44 sm:h-52 sm:w-52" />
    <span class="sr-only">Loading...</span>
  </div>
{/if}
