<script lang="ts">
  import { onMount } from 'svelte'
  import { getStoredAPIKey, type APIKey, type ProviderConnection } from '../../api/client'
  import { copyToClipboard } from '../../lib/clipboard'
  import { emailPrivacy, formatEmailLabel } from '../../lib/privacy'
  import type { ProviderCatalogItem } from '../../lib/providers'
  import type { MediaKind } from './mediaTypes'
  import {
    buildExampleCurl,
    defaultResponseFor,
    exampleEndpoint as endpointFor,
    exampleRequestBody,
    resolveQualifiedModel as qualify,
    type ExampleKind,
    type ExampleParams,
  } from './mediaExample'

  interface Props {
    provider: ProviderCatalogItem
    kind: MediaKind
    models: Array<{ id: string; name?: string }>
    connections: ProviderConnection[]
    apiKeys?: APIKey[]
  }

  let { provider, kind, models, connections, apiKeys = [] }: Props = $props()

  // TTS and STT have dedicated cards; this runner only mounts other kinds.
  let exampleKind = $derived(kind as ExampleKind)

  let activeApiKey = $state('')
  let selectedConnId = $state('')
  let selectedModelId = $state('')
  let exampleInput = $state('')
  let exampleQuestion = $state('Does this request require urgent attention?')
  let searchType = $state('web')
  let maxResults = $state(5)
  let country = $state('')
  let language = $state('')
  let fetchFormat = $state('markdown')
  let fetchMaxChars = $state(0)
  let copiedCurl = $state(false)
  let isTestingExample = $state(false)
  let exampleResponse = $state<string | null>(null)
  let exampleLatency = $state<number | null>(null)

  let selectedModelObj = $derived(models.find((m) => m.id === selectedModelId) ?? null)

  const DEFAULTS: Partial<Record<MediaKind, string>> = {
    video: 'A serene lake at sunset',
    image: 'A cute cat wearing a hat',
    embedding: 'The quick brown fox jumps over the lazy dog',
    systemone: 'My payments have failed for three days and I am losing sales. Please help now.',
    webSearch: 'What is the latest news about AI?',
    webFetch: 'https://example.com',
  }

  $effect(() => {
    exampleInput = DEFAULTS[kind] ?? ''
  })

  $effect(() => {
    const active = apiKeys.find((k) => k.isActive === 1 && k.key)
    if (active?.key) activeApiKey = active.key
  })

  $effect(() => {
    if (models.length > 0 && !selectedModelId) selectedModelId = models[0].id
  })

  onMount(() => {
    const stored = getStoredAPIKey()
    if (stored) activeApiKey = stored
  })

  function resolveQualifiedModel(rawModelId: string): string {
    return qualify(provider, rawModelId)
  }

  let origin = $derived(
    typeof window !== 'undefined' ? window.location.origin : 'http://localhost:20130'
  )

  let exampleEndpoint = $derived(endpointFor(exampleKind, origin))

  let params = $derived<ExampleParams>({
    kind: exampleKind,
    provider,
    qualifiedModel: resolveQualifiedModel(selectedModelId || models[0]?.id || ''),
    origin,
    apiKey: activeApiKey,
    input: exampleInput,
    question: exampleQuestion,
    searchType,
    maxResults,
    country,
    language,
    fetchFormat,
    fetchMaxChars,
    fieldShape: (selectedModelObj as any)?.payloadShape === 'fields',
  })

  let exampleCurl = $derived(buildExampleCurl(params))
  let defaultResponse = $derived(defaultResponseFor(exampleKind, selectedModelId))

  function copyCurl() {
    copyToClipboard(exampleCurl)
    copiedCurl = true
    setTimeout(() => {
      copiedCurl = false
    }, 2000)
  }

  function requestHeaders(): Record<string, string> {
    const headers: Record<string, string> = {}
    if (activeApiKey) headers['Authorization'] = `Bearer ${activeApiKey}`
    if (selectedConnId) {
      headers['x-connection-id'] = selectedConnId
      headers['x-provider-connection-id'] = selectedConnId
    }
    return headers
  }

  async function sendExample(qualifiedModel: string, headers: Record<string, string>) {
    // One body builder for both the cURL snippet and the live request: two copies
    // drift, and then the snippet the operator copies is not what Run sends.
    const body = exampleRequestBody({ ...params, qualifiedModel })
    return fetch(endpointFor(exampleKind, ''), {
      method: 'POST',
      headers: { ...headers, 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    })
  }

  async function handleTestExample() {
    isTestingExample = true
    exampleResponse = null
    const start = performance.now()
    try {
      const qualifiedModel = resolveQualifiedModel(selectedModelId || models[0]?.id || '')
      const res = await sendExample(qualifiedModel, requestHeaders())
      if (!res) return
      exampleLatency = Math.round(performance.now() - start)
      const cType = res.headers.get('content-type') || ''
      if (cType.includes('application/json')) {
        exampleResponse = JSON.stringify(await res.json(), null, 2)
      } else if (cType.includes('audio/') || cType.includes('octet-stream')) {
        const blob = await res.blob()
        exampleResponse = `// Received binary: ${blob.type || 'application/octet-stream'} (${blob.size} bytes)`
      } else {
        exampleResponse = (await res.text()) || `Status: ${res.status} ${res.statusText}`
      }
    } catch (err) {
      exampleResponse = `Error: ${err instanceof Error ? err.message : String(err)}`
      exampleLatency = Math.round(performance.now() - start)
    } finally {
      isTestingExample = false
    }
  }

  let requestModel = $derived(selectedModelId || models[0]?.id || '')
  let requestAuth = $derived(activeApiKey || 'YOUR_KEY')

  const labelCls = 'w-full shrink-0 text-[10px] font-semibold uppercase tracking-wider text-text-subtle sm:w-24'
  const valueCls =
    'block w-full min-w-0 truncate rounded-lg border border-border-subtle bg-surface-2 px-2.5 py-1.5 font-mono text-[11px] text-text-main'
  const fieldCls =
    'h-8 w-full rounded-lg border border-border bg-surface-2 px-2.5 font-mono text-[11px] text-text-main focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500'
  const rowCls = 'flex min-w-0 flex-col gap-1.5 sm:flex-row sm:items-center sm:gap-3'
</script>

<section
  class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]"
>
  <div class="flex flex-col gap-3 border-b border-border-subtle px-4 py-3.5 sm:flex-row sm:items-center sm:px-5">
    <span
      class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500"
    >
      <span class="material-symbols-outlined text-[18px]" aria-hidden="true">play_circle</span>
    </span>
    <div class="min-w-0 flex-1">
      <div class="flex flex-wrap items-center gap-1.5">
        <h2 class="text-sm font-semibold text-text-main">Example</h2>
        <span
          class="rounded-full border border-border bg-surface-2 px-1.5 py-0.5 text-[10px] font-semibold text-text-muted"
        >
          cURL
        </span>
      </div>
      <p class="mt-0.5 text-[11px] leading-snug text-text-muted">
        A ready-to-send request against the gateway. Use Run to send it from the browser.
      </p>
    </div>
    <div class="flex shrink-0 items-center gap-1.5">
      <button
        type="button"
        onclick={copyCurl}
        class="inline-flex h-8 items-center gap-1 rounded-lg border border-border bg-surface px-2.5 text-[11px] font-medium text-text-main transition-colors hover:border-brand-500/40 hover:text-brand-500"
      >
        <span class="material-symbols-outlined text-[14px]" aria-hidden="true"
          >{copiedCurl ? 'check' : 'content_copy'}</span
        >
        {copiedCurl ? 'Copied' : 'Copy'}
      </button>
      <button
        type="button"
        onclick={handleTestExample}
        disabled={isTestingExample}
        class="inline-flex h-8 items-center gap-1 rounded-lg bg-brand-500 px-2.5 text-[11px] font-semibold text-white transition-colors hover:bg-brand-600 disabled:cursor-not-allowed disabled:opacity-50"
      >
        <span class="material-symbols-outlined text-[14px]" aria-hidden="true"
          >{isTestingExample ? 'hourglass_top' : 'play_arrow'}</span
        >
        {isTestingExample ? 'Running…' : 'Run'}
      </button>
    </div>
  </div>

  <div class="flex flex-col gap-2.5 p-4 sm:p-5">
    {#if models.length > 0}
      <div class={rowCls}>
        <span class={labelCls}>Model</span>
        <select bind:value={selectedModelId} class="{fieldCls} sm:flex-1">
          {#each models as m (m.id)}
            <option value={m.id}>{m.name || m.id}</option>
          {/each}
        </select>
      </div>
    {/if}

    <div class={rowCls}>
      <span class={labelCls}>Endpoint</span>
      <code class="{valueCls} sm:flex-1">{exampleEndpoint}</code>
    </div>

    <div class={rowCls}>
      <span class={labelCls}>API Key</span>
      <span class="{valueCls} sm:flex-1">
        {#if activeApiKey}
          {activeApiKey.slice(0, 8)}{'•'.repeat(Math.min(20, Math.max(0, activeApiKey.length - 8)))}
        {:else if connections.length > 0}
          <span class="italic text-text-muted"
            >Using stored key(s) · {connections.length} connection{connections.length > 1
              ? 's'
              : ''}</span
          >
        {:else}
          <span class="italic text-text-muted">No key configured</span>
        {/if}
      </span>
    </div>

    <div class={rowCls}>
      <span class={labelCls}>Connection</span>
      <select bind:value={selectedConnId} class="{fieldCls} sm:flex-1">
        <option value="">Auto (by priority)</option>
        {#each connections as conn (conn.id)}
          <option value={conn.id}
            >{formatEmailLabel(
              conn.displayName || conn.name || conn.email || conn.id.slice(0, 8),
              $emailPrivacy
            )}</option
          >
        {/each}
      </select>
    </div>

    {#if kind === 'video' || kind === 'image'}
      <div class={rowCls}>
        <span class={labelCls}>Prompt</span>
        <input bind:value={exampleInput} class="{fieldCls} sm:flex-1" />
      </div>
    {:else if kind === 'embedding'}
      <div class={rowCls}>
        <span class={labelCls}>Input</span>
        <input bind:value={exampleInput} class="{fieldCls} sm:flex-1" />
      </div>
    {:else if kind === 'systemone'}
      <div class={rowCls}>
        <span class={labelCls}>State</span>
        <input
          bind:value={exampleInput}
          placeholder="Situation, support ticket, or text to evaluate"
          class="{fieldCls} sm:flex-1"
        />
      </div>
      <div class={rowCls}>
        <span class={labelCls}>Question</span>
        <input
          bind:value={exampleQuestion}
          placeholder="Enter evaluation question or criteria"
          class="{fieldCls} sm:flex-1"
        />
      </div>
    {:else if kind === 'webSearch'}
      <div class={rowCls}>
        <span class={labelCls}>Query</span>
        <input bind:value={exampleInput} class="{fieldCls} sm:flex-1" />
      </div>
      <div class={rowCls}>
        <span class={labelCls}>Type</span>
        <select bind:value={searchType} class="{fieldCls} sm:flex-1">
          <option value="web">web</option>
          <option value="news">news</option>
        </select>
      </div>
      <div class={rowCls}>
        <span class={labelCls}>Max results</span>
        <input type="number" min="1" max="100" bind:value={maxResults} class="{fieldCls} sm:flex-1" />
      </div>
      <div class={rowCls}>
        <span class={labelCls}>Country</span>
        <input type="text" bind:value={country} class="{fieldCls} sm:flex-1" />
      </div>
      <div class={rowCls}>
        <span class={labelCls}>Language</span>
        <input type="text" bind:value={language} class="{fieldCls} sm:flex-1" />
      </div>
    {:else if kind === 'webFetch'}
      <div class={rowCls}>
        <span class={labelCls}>URL</span>
        <input bind:value={exampleInput} class="{fieldCls} sm:flex-1" />
      </div>
      <div class={rowCls}>
        <span class={labelCls}>Format</span>
        <select bind:value={fetchFormat} class="{fieldCls} sm:flex-1">
          <option value="markdown">markdown</option>
          <option value="text">text</option>
          <option value="html">html</option>
        </select>
      </div>
      <div class={rowCls}>
        <span class={labelCls}>Max chars</span>
        <input type="number" min="0" bind:value={fetchMaxChars} class="{fieldCls} sm:flex-1" />
      </div>
    {/if}

    <div class="mt-1 grid grid-cols-1 gap-2 lg:grid-cols-2">
      <div class="min-w-0">
        <div class="mb-1 flex items-center justify-between">
          <span class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle"
            >Request</span
          >
          <code class="truncate font-mono text-[10px] text-text-muted"
            >{provider.alias || provider.id} · {requestModel || '—'} · {requestAuth ? 'key set' : 'no key'}</code
          >
        </div>
        <pre
          class="max-h-64 overflow-auto rounded-lg border border-border-subtle bg-surface-2 px-3 py-2.5 font-mono text-[11px] leading-relaxed text-text-main whitespace-pre-wrap break-all">{exampleCurl}</pre>
      </div>
      <div class="min-w-0">
        <div class="mb-1 flex items-center justify-between">
          <span class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle"
            >Response{exampleLatency ? ` · ${exampleLatency} ms` : ''}</span
          >
          {#if exampleResponse}
            <span class="text-[10px] text-text-muted">live</span>
          {/if}
        </div>
        <pre
          class="max-h-64 overflow-auto rounded-lg border border-border-subtle bg-surface-2 px-3 py-2.5 font-mono text-[11px] leading-relaxed whitespace-pre-wrap break-all {exampleResponse
            ? 'text-text-main'
            : 'text-text-muted'}">{exampleResponse || defaultResponse}</pre>
      </div>
    </div>
  </div>
</section>
