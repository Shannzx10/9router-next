<script lang="ts">
  import type { ProviderConnection } from '../../api/client'
  import type { ProviderCatalogItem } from '../../lib/providers'
  import Toggle from '../../lib/ui/Toggle.svelte'
  import ProviderArtwork from '../providers/ProviderArtwork.svelte'
  import { isConnectionKindEnabled } from './mediaTypes'

  interface Props {
    provider: ProviderCatalogItem
    kind: string
    /** Human name of the service, used by the switch's accessible label. */
    kindLabel?: string
    connections: ProviderConnection[]
    isCustom?: boolean
    onToggle?: (providerId: string, newActive: boolean) => void
    onSelect?: () => void
  }

  let {
    provider,
    kind,
    kindLabel = '',
    connections = [],
    isCustom = false,
    onToggle,
    onSelect,
  }: Props = $props()

  function getEffectiveStatus(conn: ProviderConnection): string {
    const isCooldown = Object.entries(conn).some(
      ([k, v]) => k.startsWith('modelLock_') && v && new Date(v as string).getTime() > Date.now()
    )
    return conn.testStatus === 'unavailable' && !isCooldown ? 'active' : (conn.testStatus || 'active')
  }

  let isNoAuth = $derived(!!provider.noAuth)
  let providerConns = $derived(connections.filter((c) => c.provider === provider.id))
  // The switch, the badge and the dimming all describe this service, not the
  // whole provider: an account kept on for chat but switched off for Image must
  // read "Disabled" on the Text-to-Image page and stay lit on the chat page.
  let enabledForKind = $derived(providerConns.filter((c) => isConnectionKindEnabled(c, kind)))
  let connected = $derived(
    enabledForKind.filter((c) => {
      const s = getEffectiveStatus(c)
      return s === 'active' || s === 'success'
    }).length
  )
  let error = $derived(
    enabledForKind.filter((c) => {
      const s = getEffectiveStatus(c)
      return s === 'error' || s === 'expired' || s === 'unavailable'
    }).length
  )
  let total = $derived(providerConns.length)
  let allDisabled = $derived(total > 0 && enabledForKind.length === 0)

  let bgColor = $derived(
    provider.color && provider.color.length > 7
      ? provider.color
      : (provider.color ?? '#888888') + '15'
  )

  function handleSelect(e: MouseEvent) {
    if (!onSelect) return
    e.preventDefault()
    onSelect()
  }

  const toneClass: Record<'ok' | 'error' | 'muted', string> = {
    ok: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-500',
    error: 'border-red-500/30 bg-red-500/10 text-red-500',
    muted: 'border-border bg-surface-2 text-text-muted',
  }

  let state = $derived.by(() => {
    if (isCustom) return { tone: 'muted' as const, label: 'Custom' }
    if (total === 0 && isNoAuth) return { tone: 'ok' as const, label: 'Ready' }
    if (allDisabled) return { tone: 'muted' as const, label: 'Disabled' }
    if (total === 0) return { tone: 'muted' as const, label: 'No connections' }
    if (connected > 0) return { tone: 'ok' as const, label: `${connected} connected` }
    if (error > 0) return { tone: 'error' as const, label: `${error} error` }
    return { tone: 'muted' as const, label: `${total} added` }
  })
</script>

<!--
  The card is a link, and a switch is a button. Nesting the switch inside the
  anchor produces interactive content inside interactive content, which is both
  invalid HTML and unusable with a keyboard: Enter on the switch would follow the
  link. The anchor is therefore an overlay behind the content and the switch sits
  above it in its own stacking context.
-->
<div
  class="group relative flex h-full flex-col gap-2.5 rounded-[10px] border border-border bg-surface p-3 shadow-[var(--shadow-soft)] transition-colors focus-within:border-brand-500 hover:border-brand-500/40 {allDisabled
    ? 'opacity-60'
    : ''}"
>
  <a
    href={`/dashboard/media-providers/${kind}/${provider.id}`}
    onclick={handleSelect}
    aria-label={provider.name}
    class="absolute inset-0 z-0 rounded-[10px] focus:outline-none"
  ></a>

  <div class="pointer-events-none relative z-10 flex min-w-0 items-start justify-between gap-2">
    <div class="flex min-w-0 items-center gap-2.5">
      <div
        class="flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-border-subtle"
        style="background-color: {bgColor}"
      >
        <ProviderArtwork id={provider.id} class="max-h-[26px] max-w-[26px] rounded object-contain" />
      </div>
      <div class="min-w-0">
        <h3
          class="truncate text-[13px] font-semibold text-text-main transition-colors group-hover:text-brand-500"
        >
          {provider.name}
        </h3>
        <p class="truncate font-mono text-[10px] text-text-subtle">{provider.alias || provider.id}</p>
      </div>
    </div>
    {#if total > 0 && onToggle}
      <div class="pointer-events-auto mt-0.5 shrink-0">
        <Toggle
          size="sm"
          checked={!allDisabled}
          label={allDisabled
            ? `Enable ${provider.name} for ${kindLabel || kind}`
            : `Disable ${provider.name} for ${kindLabel || kind}`}
          title={allDisabled
            ? `Enable for ${kindLabel || kind} (other services unaffected)`
            : `Disable for ${kindLabel || kind} (other services unaffected)`}
          onChange={(next) => onToggle?.(provider.id, next)}
        />
      </div>
    {/if}
  </div>

  <div class="pointer-events-none relative z-10 flex flex-wrap items-center gap-1.5">
    <span class="rounded border px-1.5 py-0.5 text-[10px] font-medium {toneClass[state.tone]}">
      {state.label}
    </span>
    {#if error > 0 && connected > 0}
      <span class="rounded border px-1.5 py-0.5 text-[10px] font-medium {toneClass.error}">
        {error} error
      </span>
    {/if}
    {#if total > 0}
      <span class="rounded border border-border bg-surface-2 px-1.5 py-0.5 text-[10px] text-text-muted">
        {total} {total === 1 ? 'connection' : 'connections'}
      </span>
    {/if}
  </div>
</div>
