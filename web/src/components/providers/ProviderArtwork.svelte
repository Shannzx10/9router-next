<script lang="ts">
  // Provider artwork, with a fallback that never costs a request.
  //
  // A provider can be in the catalog without shipping a PNG under
  // /providers/<id>.png. Every surface that asked for one anyway produced a
  // 404 per tile, and the console filled with them. A catalogue id, an alias
  // and a configured custom-endpoint node were all resolved the same way, so
  // the miss could come from any of them.
  //
  // This is ProviderIcon's job — the initials badge in the provider's brand
  // colour — promoted out of the connections folder and made event-driven, so a
  // tile that appears after mount (a combo edit, a lazy analytics row) swaps the
  // image instead of silently rendering an empty box. An <img> whose src never
  // changes cannot fire onerror for a src set later, which is why the previous
  // call sites hid the image instead.

  import { getIconPath, getProviderGlyph } from '../connections/types'
  import { isProviderCatalogLoaded, loadProviderCatalog } from '../../lib/providers'
  import { customNodeIcon } from '../../lib/customNodeIcons.svelte'
  import { SvelteMap } from 'svelte/reactivity'
  interface Props {
    /** Provider id or alias; falls back to the glyph when absent. */
    id?: string | null
    /** apiType picks between the OpenAI chat and Responses glyphs. */
    apiType?: string
    /** Alt text; the provider's display name when omitted. */
    alt?: string
    class?: string
    /** Inline style forwarded to the image, for per-surface sizing. */
    style?: string
  }

  let { id, apiType, alt, class: klass = '', style }: Props = $props()

  // getIconPath/getProviderGlyph resolve through the shared catalog, a
  // plain array filled in place by an async fetch. A derived reading it
  // directly freezes on whatever was there at mount — on a direct page
  // load that is an empty catalog, so the artwork kept the generic
  // OpenAI glyph and grey initials for the whole session. Flip a $state
  // flag when the shared load settles and let the deriveds read it, the
  // same pattern the provider pages use. The load is shared and
  // idempotent, so one flag per tile costs nothing.
  let catalogReady = $state(isProviderCatalogLoaded())

  $effect(() => {
    if (catalogReady) return
    loadProviderCatalog().then(
      () => (catalogReady = true),
      () => (catalogReady = true)
    )
  })

  // A custom provider node's operator-chosen logo wins over the shipped
  // generic compatible artwork; the registry is reactive, so saving an
  // icon in the edit dialog updates tiles already on screen.
  const customSrc = $derived(customNodeIcon(id))
  const genericSrc = $derived.by(() => {
    void catalogReady
    return getIconPath(id, apiType)
  })
  const glyph = $derived.by(() => {
    void catalogReady
    return getProviderGlyph(id)
  })
  const label = $derived(alt ?? glyph.name)

  // Keyed on the source, so switching providers re-attempts the artwork instead
  // of inheriting the previous provider's failure. The fallback chain is
  // custom icon -> shipped artwork -> initials badge: a dead custom URL
  // degrades to the generic mark, not to an empty box.
  const failed = new SvelteMap<string, boolean>()
  const src = $derived(
    customSrc && !failed.get(customSrc) ? customSrc : genericSrc
  )
  const showImage = $derived(!failed.get(src))

  function handleError() {
    failed.set(src, true)
  }
</script>

{#if showImage}
  <img
    {src}
    alt={label}
    class={klass}
    {style}
    loading="lazy"
    decoding="async"
    onerror={handleError}
  />
{:else}
  <span
    class={klass}
    style={style}
    role="img"
    aria-label={label}
    title={label}
  >{glyph.initials}</span>
{/if}