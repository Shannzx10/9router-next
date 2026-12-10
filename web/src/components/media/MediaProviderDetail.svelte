<script lang="ts">
  import { api, type APIKey, type ProviderConnection, type Settings } from '../../api/client'
  import { emailPrivacy } from '../../lib/privacy'
  import { getModelKind, getModelsByProviderId, PROVIDER_ID_TO_ALIAS } from '../../lib/models'
  import { parseCustomModelsResponse, subscribeCustomModelsChanged } from '../../lib/customModels'
  import type { ProviderCatalogItem } from '../../lib/providers'
  import ProviderArtwork from '../providers/ProviderArtwork.svelte'
  import { type MediaKind, MEDIA_KIND_INFO } from './mediaTypes'
  import MediaConnectionsPanel from './MediaConnectionsPanel.svelte'
  import MediaExampleCard from './MediaExampleCard.svelte'
  import MediaModelsPanel from './MediaModelsPanel.svelte'
  import NoAuthProxyCard from './NoAuthProxyCard.svelte'
  import SttExampleCard from './SttExampleCard.svelte'
  import TtsExampleCard from './TtsExampleCard.svelte'

  interface Props {
    provider: ProviderCatalogItem
    kind: MediaKind
    connections?: ProviderConnection[]
    apiKeys?: APIKey[]
    settings?: Settings
    onBack: () => void
    onRefresh: () => void
  }

  let { provider, kind, connections = [], apiKeys = [], settings = {}, onBack, onRefresh }: Props =
    $props()

  const KIND_LABELS: Record<string, string> = {
    video: 'Video',
    embedding: 'Embedding',
    tts: 'Text To Speech',
    stt: 'Speech To Text',
    image: 'Text to Image',
    systemone: 'System One',
    webSearch: 'Web Search',
    webFetch: 'Web Fetch',
  }

  const KIND_PATHS: Record<string, string> = {
    video: '/dashboard/media-providers/video',
    embedding: '/dashboard/media-providers/embedding',
    tts: '/dashboard/media-providers/tts',
    stt: '/dashboard/media-providers/stt',
    image: '/dashboard/media-providers/image',
    systemone: '/dashboard/media-providers/systemone',
    webSearch: '/dashboard/media-providers/web',
    webFetch: '/dashboard/media-providers/web',
  }

  let kindTitle = $derived(KIND_LABELS[kind] || MEDIA_KIND_INFO[kind]?.title || kind)
  let parentPath = $derived(KIND_PATHS[kind] || `/dashboard/media-providers/${kind}`)
  let kindIcon = $derived(MEDIA_KIND_INFO[kind]?.icon || 'perm_media')

  let providerConns = $derived(connections.filter((c) => c.provider === provider.id))
  let activeCount = $derived(providerConns.filter((c) => c.isActive === 1).length)

  // Models — upstream parity (ModelsCard kindFilter): builtin filtered by kind
  // plus custom models for this provider+kind (providerAlias match, builtin dedupe).
  let customKindModels = $state<Array<{ id: string; name?: string }>>([])
  let rawModels = $derived(getModelsByProviderId(provider.id))
  let mediaModels = $derived.by(() => {
    const builtin = rawModels.filter((m) => getModelKind(m) === kind)
    const seen = new Set(builtin.map((m) => m.id))
    return [...builtin, ...customKindModels.filter((m) => m.id && !seen.has(m.id))]
  })

  $effect(() => {
    const pid = provider.id
    const k = kind
    const storageAlias = provider.alias || PROVIDER_ID_TO_ALIAS[pid] || pid
    const loadCustom = () => {
      api
        .getCustomModels?.()
        .then((d: any) => {
          customKindModels = parseCustomModelsResponse(d).filter(
            (m: any) =>
              getModelKind(m) === k && (m.providerAlias === storageAlias || m.providerAlias === pid)
          )
        })
        .catch(() => {})
    }
    loadCustom()
    return subscribeCustomModelsChanged(loadCustom)
  })

  // Config attributes
  const FIELD_SCHEMA: Record<string, { label: string; format: (v: any) => string; isLink?: boolean; mono?: boolean }> = {
    mode: { label: 'Mode', format: (v) => v },
    defaultModel: { label: 'Model', format: (v) => v, mono: true },
    baseUrl: { label: 'Endpoint', format: (v) => v, isLink: true, mono: true },
    costPerQuery: { label: 'Cost / call', format: (v) => (v === 0 ? 'Free' : `$${Number(v).toFixed(4)}`) },
    pricingUrl: { label: 'Pricing', format: () => 'View pricing', isLink: true },
    freeTier: { label: 'Free tier', format: (v) => v },
    freeMonthlyQuota: {
      label: 'Free quota',
      format: (v) => (v === 0 ? '—' : v >= 999999 ? 'Unlimited' : `${Number(v).toLocaleString()} / mo`),
    },
    searchTypes: { label: 'Types', format: (v) => (Array.isArray(v) ? v.join(', ') : String(v)) },
    formats: { label: 'Formats', format: (v) => (Array.isArray(v) ? v.join(', ') : String(v)) },
    maxMaxResults: { label: 'Max results', format: (v) => String(v) },
    maxCharacters: { label: 'Max chars', format: (v) => Number(v).toLocaleString() },
  }

  let effectiveConfig = $derived.by(() => {
    const cfgKey =
      kind === 'webFetch'
        ? 'fetchConfig'
        : kind === 'tts'
          ? 'ttsConfig'
          : kind === 'stt'
            ? 'sttConfig'
            : kind === 'embedding'
              ? 'embeddingConfig'
              : kind === 'systemone'
                ? 'systemoneConfig'
                : ''
    if (cfgKey) return (provider as any)[cfgKey] || null
    if (kind === 'webSearch') {
      if ((provider as any).searchConfig) return (provider as any).searchConfig
      if ((provider as any).searchViaChat) {
        const svc = (provider as any).searchViaChat
        return {
          mode: 'chat-completions',
          defaultModel: svc.defaultModel,
          pricingUrl: svc.pricingUrl,
          freeTier: svc.freeTier,
        }
      }
      return { mode: 'chat-completions', defaultModel: mediaModels[0]?.id || provider.alias || provider.id }
    }
    if (kind === 'video' || kind === 'image') {
      return { mode: 'chat-completions', defaultModel: mediaModels[0]?.id || provider.alias || provider.id }
    }
    return null
  })

  let configRows = $derived.by(() => {
    if (!effectiveConfig) return []
    return Object.entries(FIELD_SCHEMA)
      .filter(([key]) => effectiveConfig[key] !== undefined && effectiveConfig[key] !== null && effectiveConfig[key] !== '')
      .map(([key, schema]) => ({
        key,
        label: schema.label,
        value: schema.format(effectiveConfig[key]),
        isLink: schema.isLink,
        mono: schema.mono,
        raw: effectiveConfig[key],
      }))
  })
</script>

<div class="mx-auto flex max-w-7xl animate-fade-in flex-col gap-4">
  <!-- Page head -->
  <section class="rounded-[10px] border border-border bg-surface p-4 shadow-[var(--shadow-soft)] sm:p-5">
    <a
      class="mb-3 inline-flex cursor-pointer items-center gap-1 text-xs font-medium text-text-muted transition-colors hover:text-brand-500"
      href={parentPath}
      onclick={(e) => {
        e.preventDefault()
        onBack()
      }}
    >
      <span class="material-symbols-outlined text-[16px]" aria-hidden="true">arrow_back</span>
      {kindTitle}
    </a>
    <div class="flex flex-col gap-4 lg:flex-row lg:items-center">
      <div class="flex min-w-0 flex-1 items-center gap-3">
        <div
          class="flex size-11 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-border-subtle"
          style="background-color: {provider.color ? provider.color + '15' : '#88888815'}"
        >
          <ProviderArtwork
            id={provider.id}
            alt={provider.name}
            class="size-7 rounded object-contain text-xs leading-none font-semibold"
          />
        </div>
        <div class="min-w-0">
          <h1
            class="flex flex-wrap items-center gap-2 text-lg font-bold tracking-tight text-text-main"
          >
            {provider.name}
            <span
              class="rounded-full bg-surface-2 px-2 py-0.5 text-[11px] font-semibold tabular-nums text-text-muted"
            >
              {providerConns.length}
            </span>
          </h1>
          <div class="mt-0.5 flex flex-wrap items-center gap-1.5">
            <span
              class="inline-flex items-center gap-1 rounded-full border border-brand-500/30 bg-brand-500/10 px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider text-brand-500"
            >
              <span class="material-symbols-outlined text-[12px]" aria-hidden="true">{kindIcon}</span>
              {kindTitle}
            </span>
            {#each provider.serviceKinds || [] as sk (sk)}
              <span
                class="rounded-full border px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider {sk.toLowerCase() ===
                kind.toLowerCase()
                  ? 'border-brand-500/30 bg-brand-500/10 text-brand-500'
                  : 'border-border bg-surface-2 text-text-muted'}"
              >
                {sk}
              </span>
            {/each}
          </div>
        </div>
      </div>
      <div class="flex w-full shrink-0 flex-col gap-2 sm:flex-row sm:items-center lg:w-auto">
        <div class="grid flex-1 grid-cols-3 gap-2 sm:flex-none">
          {#each [
                { value: providerConns.length, label: 'Connections', danger: false },
                { value: activeCount, label: 'Active', danger: false },
                { value: mediaModels.length, label: 'Models', danger: false },
              ] as stat (stat.label)}
            <div class="rounded-lg border border-border bg-surface-2 px-3 py-2 text-center">
              <div class="text-sm font-bold text-text-main">{stat.value}</div>
              <div class="text-[10px] font-medium uppercase tracking-wider text-text-subtle"
                >{stat.label}</div
              >
            </div>
          {/each}
        </div>
        <div class="flex shrink-0 items-center gap-1.5">
          {#if provider.notice?.apiKeyUrl || provider.website}
            <a
              href={provider.notice?.apiKeyUrl || provider.website}
              target="_blank"
              rel="noopener noreferrer"
              class="inline-flex h-8 items-center gap-1 rounded-lg border border-border bg-surface px-2.5 text-[11px] font-semibold text-text-main transition-colors hover:border-brand-500/40 hover:text-brand-500"
            >
              <span class="material-symbols-outlined text-[14px]" aria-hidden="true">open_in_new</span>
              Get API Key
            </a>
          {/if}
          <!-- Media tabs never mount the Providers view, so without a toggle
               here the masking applied elsewhere is unreachable from the
               seven tabs that mount this component. -->
          <button
            type="button"
            onclick={() => emailPrivacy.toggle()}
            aria-pressed={$emailPrivacy}
            class="inline-flex h-8 items-center gap-1 rounded-lg border px-2.5 text-[11px] font-medium transition-colors cursor-pointer {$emailPrivacy
              ? 'border-brand-500/40 bg-brand-500/10 text-brand-500'
              : 'border-border bg-surface text-text-muted hover:border-brand-500/40 hover:text-brand-500'}"
            title={$emailPrivacy ? 'Show full email' : 'Mask / hide email'}
          >
            <span class="material-symbols-outlined text-[14px]" aria-hidden="true"
              >{$emailPrivacy ? 'visibility_off' : 'visibility'}</span
            >
            <span class="hidden sm:inline">{$emailPrivacy ? 'Email Masked' : 'Mask Email'}</span>
          </button>
        </div>
      </div>
    </div>
  </section>

  <!-- Notice banner (free tier / sign up) -->
  {#if provider.notice?.text}
    <div
      class="flex flex-col gap-2 rounded-[10px] border border-blue-500/30 bg-blue-500/10 px-4 py-2.5 sm:flex-row sm:items-center sm:px-5"
    >
      <span class="material-symbols-outlined text-[16px] text-blue-500 shrink-0" aria-hidden="true"
        >info</span
      >
      <p class="min-w-0 flex-1 text-xs leading-relaxed text-blue-600 dark:text-blue-400">
        {provider.notice.text}
      </p>
      {#if provider.notice.apiKeyUrl}
        <a
          href={provider.notice.apiKeyUrl}
          target="_blank"
          rel="noopener noreferrer"
          class="inline-flex h-7 shrink-0 items-center justify-center rounded-lg bg-blue-500 px-2.5 text-[11px] font-semibold text-white transition-colors hover:bg-blue-600"
        >
          Get API Key
        </a>
      {/if}
    </div>
  {/if}

  <!-- Connections / no-auth proxy -->
  {#if provider.noAuth}
    <NoAuthProxyCard providerId={provider.id} />
  {:else}
    <MediaConnectionsPanel {provider} {kind} {kindTitle} {connections} {settings} {onRefresh} />
  {/if}

  <!-- Models -->
  {#if kind !== 'tts' && kind !== 'webSearch' && kind !== 'webFetch'}
    <MediaModelsPanel {provider} {kind} models={mediaModels} />
  {/if}

  <!-- Config -->
  {#if configRows.length > 0}
    <section
      class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]"
    >
      <div class="flex items-start gap-3 border-b border-border-subtle px-4 py-3.5 sm:px-5">
        <span
          class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500"
        >
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">tune</span>
        </span>
        <div class="min-w-0 flex-1">
          <h2 class="text-sm font-semibold text-text-main">{kindTitle} Config</h2>
          <p class="mt-0.5 text-[11px] leading-snug text-text-muted">
            How this provider is wired for {kindTitle} requests.
          </p>
        </div>
      </div>
      <div class="grid grid-cols-1 gap-x-6 gap-y-2 px-4 py-3.5 sm:grid-cols-2 sm:px-5">
        {#each configRows as r (r.key)}
          <div class="flex min-w-0 items-center gap-3 py-0.5">
            <span class="w-28 shrink-0 text-[10px] font-semibold uppercase tracking-wider text-text-subtle"
              >{r.label}</span
            >
            {#if r.isLink}
              <a
                href={r.raw}
                target="_blank"
                rel="noopener noreferrer"
                class="truncate text-xs text-brand-500 hover:underline {r.mono ? 'font-mono' : ''}"
              >
                {r.value}
              </a>
            {:else}
              <span class="truncate text-xs text-text-main {r.mono ? 'font-mono' : ''}">
                {r.value}
              </span>
            {/if}
          </div>
        {/each}
        {#if provider.notice?.text}
          <div class="flex min-w-0 items-start gap-3 py-0.5 sm:col-span-2">
            <span class="w-28 shrink-0 text-[10px] font-semibold uppercase tracking-wider text-text-subtle"
              >Notice</span
            >
            <span class="text-xs leading-relaxed text-text-main">{provider.notice.text}</span>
          </div>
        {/if}
      </div>
    </section>
  {/if}

  <!-- Example playground -->
  {#if kind === 'tts'}
    <TtsExampleCard providerId={provider.id} {apiKeys} {connections} />
  {:else if kind === 'stt'}
    <SttExampleCard providerId={provider.id} {apiKeys} {connections} />
  {:else}
    <MediaExampleCard {provider} {kind} models={mediaModels} connections={providerConns} {apiKeys} />
  {/if}
</div>
