<script lang="ts">
  import { ChevronRight } from 'lucide-svelte'
  import Toggle from '../../lib/ui/Toggle.svelte'
  import ProviderIcon from './ProviderIcon.svelte'
  import { type ProviderStats } from './types'
  import { isProviderTogglePersistent as readProviderTogglePersistent } from '../../lib/compactNumber'

  interface Props {
    id: string
    name: string
    apiType?: string
    stats: ProviderStats
    noAuth?: boolean
    /** No-auth providers are off by default; only an explicit opt-in in
     * settings.enabledNoAuthProviders makes one Ready. */
    noAuthEnabled?: boolean
    onClick: () => void
    onToggleAll?: (active: boolean) => void
  }

  let {
    id,
    name,
    apiType,
    stats,
    noAuth = false,
    noAuthEnabled = false,
    onClick,
    onToggleAll,
  }: Props = $props()

  let isProviderTogglePersistent = $state(readProviderTogglePersistent())
  let isAllDisabled = $derived(stats.allDisabled)
  let toggleClass = $derived(
    isProviderTogglePersistent ? 'opacity-100 transition-opacity' : 'opacity-100 sm:opacity-0 sm:group-hover:opacity-100 transition-opacity'
  )

  // The status line is a row of dot + count segments, in place of the old
  // badge cluster: a red segment for errors and a green one for connected,
  // either or both ("● 6 errors  ● 41 connected"). The raw error text
  // itself stays on the detail page — the card only counts it, never
  // quotes it.
  let statusSegments = $derived.by((): { dot: string; text: string }[] => {
    if (isAllDisabled) return [{ dot: 'bg-text-subtle', text: 'Disabled' }]
    const segments: { dot: string; text: string }[] = []
    if (stats.errorCount > 0)
      segments.push({
        dot: 'bg-error',
        text: `${stats.errorCount} error${stats.errorCount === 1 ? '' : 's'}`,
      })
    if (stats.connected > 0)
      segments.push({ dot: 'bg-success', text: `${stats.connected} connected` })
    if (segments.length > 0) return segments
    if (noAuth && noAuthEnabled) return [{ dot: 'bg-success', text: 'Ready — no auth needed' }]
    if (noAuth) return [{ dot: 'bg-text-subtle', text: 'Disabled — off by default' }]
    return [{ dot: 'bg-text-subtle', text: 'No connections' }]
  })

  let frameClass = $derived(
    isAllDisabled
      ? 'border-border opacity-60'
      : stats.errorCount > 0
        ? 'border-error/40 hover:border-error/60'
        : stats.connected > 0 || (noAuth && noAuthEnabled)
          ? 'border-success/30 hover:border-success/50'
          : 'border-border hover:border-brand-500/40'
  )
</script>

<div
  onclick={onClick}
  onkeydown={(e) => {
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault()
      onClick()
    }
  }}
  role="button"
  tabindex="0"
  class="group h-full min-w-0 cursor-pointer rounded-[10px] border bg-surface p-3.5 text-left shadow-[var(--shadow-soft)] transition-colors focus:outline-none {frameClass}"
>
  <div class="flex min-w-0 items-start gap-3">
    <ProviderIcon {id} {apiType} size="lg" />
    <div class="min-w-0 flex-1">
      <h3
        class="truncate text-sm font-semibold text-text-main transition-colors group-hover:text-brand-500"
      >
        {name}
      </h3>
      <p class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-text-muted">
        {#each statusSegments as segment (segment.text)}
          <span class="inline-flex items-center gap-1.5">
            <span class="size-1.5 shrink-0 rounded-full {segment.dot}"></span>
            {segment.text}
          </span>
        {/each}
      </p>
    </div>

    {#if stats.total > 0}
      <div
        class={toggleClass}
        onclick={(e) => {
          e.stopPropagation()
          onToggleAll?.(isAllDisabled)
        }}
        onkeydown={(e) => {
          if (e.key === 'Enter' || e.key === ' ') {
            e.stopPropagation()
            onToggleAll?.(isAllDisabled)
          }
        }}
        role="button"
        tabindex="0"
      >
        <Toggle size="sm" checked={!isAllDisabled} onChange={() => {}} />
      </div>
    {/if}
  </div>

  <div
    class="mt-3 flex items-center gap-2 border-t border-border pt-2.5 text-[11px] text-text-subtle"
  >
    <span>
      {stats.total} connection{stats.total === 1 ? '' : 's'}
    </span>
    {#if apiType}
      <span class="rounded-full bg-surface-2 px-2 py-0.5 font-semibold text-text-muted">
        {apiType === 'responses' ? 'Responses' : 'Chat'}
      </span>
    {/if}
    <span
      class="ml-auto inline-flex items-center gap-0.5 font-semibold text-text-muted transition-colors group-hover:text-brand-500"
    >
      Open
      <ChevronRight class="h-3.5 w-3.5" />
    </span>
  </div>
</div>
