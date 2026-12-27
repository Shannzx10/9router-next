<script lang="ts">
  import { onDestroy, onMount } from 'svelte'
  import { Check, Copy, Eye, EyeOff, Link2 } from 'lucide-svelte'
  import { api, type DeveloperScope, type DeveloperToken } from '../api/client'
  import { copyToClipboard } from '../lib/clipboard'
  import { notifications } from '../lib/notifications'
  import Button from '../lib/ui/Button.svelte'
  import Card from '../lib/ui/Card.svelte'
  import ConfirmModal from '../lib/ui/ConfirmModal.svelte'
  import Input from '../lib/ui/Input.svelte'
  import Modal from '../lib/ui/Modal.svelte'

  interface EndpointDoc {
    method: 'GET' | 'POST' | 'PUT' | 'DELETE'
    path: string
    scope: string
    summary: string
    body?: string
  }
  interface EndpointGroup {
    id: string
    title: string
    icon: string
    subtitle: string
    endpoints: EndpointDoc[]
  }

  const API_GROUPS: EndpointGroup[] = [
    {
      id: 'token',
      title: 'Token',
      icon: 'verified_user',
      subtitle: 'Verify the credential before using it',
      endpoints: [
        { method: 'GET', path: '/api/developer/v1/me', scope: 'any scope', summary: 'Return the token name, granted scopes and timestamps.' },
      ],
    },
    {
      id: 'keys',
      title: 'API Keys',
      icon: 'key',
      subtitle: 'Mint and manage client API keys',
      endpoints: [
        { method: 'GET', path: '/api/developer/v1/keys', scope: 'keys:read', summary: 'List keys with masked secrets, policy and status metadata.' },
        {
          method: 'POST',
          path: '/api/developer/v1/keys',
          scope: 'keys:write',
          summary: 'Create an API key. policyId defaults to template-unlimited; the plaintext sk- key is returned once.',
          body: '{"name":"my-app","policyId":"template-unlimited"}',
        },
        {
          method: 'PUT',
          path: '/api/developer/v1/keys/{id}',
          scope: 'keys:write',
          summary: 'Update a key name, expiry or metadata.',
          body: '{"name":"my-app-renamed"}',
        },
        { method: 'DELETE', path: '/api/developer/v1/keys/{id}', scope: 'keys:write', summary: 'Delete a key; it stops authenticating immediately.' },
        {
          method: 'PUT',
          path: '/api/developer/v1/keys/{id}/policy',
          scope: 'keys:write',
          summary: 'Move a key to another policy.',
          body: '{"policyId":"template-buyer-chat"}',
        },
        { method: 'POST', path: '/api/developer/v1/keys/{id}/rotate', scope: 'keys:write', summary: 'Mint a replacement secret in place; returns the new key once.' },
        { method: 'PUT', path: '/api/developer/v1/keys/{id}/toggle', scope: 'keys:write', summary: 'Enable or disable a key. Body {"isActive":false} sets it explicitly.' },
        { method: 'GET', path: '/api/developer/v1/keys/{id}/models', scope: 'keys:read', summary: 'Read the key model allowlist.' },
        { method: 'PUT', path: '/api/developer/v1/keys/{id}/models', scope: 'keys:write', summary: 'Set the key model allowlist.', body: '{"models":["deepseek/*"]}' },
        { method: 'GET', path: '/api/developer/v1/keys/{id}/budget', scope: 'keys:read', summary: 'Read current-period spend against the policy budget.' },
      ],
    },
    {
      id: 'policies',
      title: 'Policies',
      icon: 'policy',
      subtitle: 'Limits, budgets and model access',
      endpoints: [
        { method: 'GET', path: '/api/developer/v1/policies', scope: 'policies:read', summary: 'List every policy, templates first.' },
        {
          method: 'POST',
          path: '/api/developer/v1/policies',
          scope: 'policies:write',
          summary: 'Create a policy. Templates are read-only; create a custom one instead.',
          body: '{"name":"SDK Policy","rateLimitRpm":60,"limitTokens":5000000,"budgetPeriod":"monthly","hardCutoff":true}',
        },
        { method: 'GET', path: '/api/developer/v1/policies/{id}', scope: 'policies:read', summary: 'Read one policy.' },
        {
          method: 'PUT',
          path: '/api/developer/v1/policies/{id}',
          scope: 'policies:write',
          summary: 'Replace a policy definition (templates answer 409).',
          body: '{"name":"SDK Policy","rateLimitRpm":120}',
        },
        { method: 'DELETE', path: '/api/developer/v1/policies/{id}', scope: 'policies:write', summary: 'Delete an unused policy; keys still assigned answer 409.' },
        {
          method: 'POST',
          path: '/api/developer/v1/policies/{id}/duplicate',
          scope: 'policies:write',
          summary: 'Copy a policy (including a template) into an editable one.',
          body: '{"name":"SDK Policy Copy"}',
        },
      ],
    },
    {
      id: 'combos',
      title: 'Combos',
      icon: 'layers',
      subtitle: 'Routing groups and fallback strategy',
      endpoints: [
        { method: 'GET', path: '/api/developer/v1/combos', scope: 'combos:read', summary: 'List model combos and their routing strategies.' },
        {
          method: 'POST',
          path: '/api/developer/v1/combos',
          scope: 'combos:write',
          summary: 'Create a combo from a model list.',
          body: '{"name":"my-fallback","models":["deepseek/deepseek-chat","openai/gpt-4o-mini"],"strategy":"fallback"}',
        },
        {
          method: 'PUT',
          path: '/api/developer/v1/combos/{id}',
          scope: 'combos:write',
          summary: 'Update a combo.',
          body: '{"name":"my-fallback","models":["deepseek/deepseek-chat"],"strategy":"fallback"}',
        },
        { method: 'DELETE', path: '/api/developer/v1/combos/{id}', scope: 'combos:write', summary: 'Delete a combo.' },
      ],
    },
  ]

  let scopes = $state<DeveloperScope[]>([])
  let tokens = $state<DeveloperToken[]>([])
  let loading = $state(true)
  let loadError = $state('')
  let origin = $state('')

  let showCreate = $state(false)
  let formName = $state('')
  let formScopes = $state<string[]>([])
  let formExpiry = $state('')
  let formError = $state('')
  let submitting = $state(false)
  let reveal = $state<{ name: string; token: string } | null>(null)

  let confirmTarget = $state<DeveloperToken | null>(null)
  let revoking = $state(false)
  let copied = $state('')
  let expandedEndpoint = $state<string | null>(null)
  let copyTimer: ReturnType<typeof setTimeout> | null = null
  // Tokens render masked by default, exactly like the API key table: the
  // reveal toggle shows the full secret for a few seconds and a copy always
  // reads the full token regardless of whether it is currently visible.
  let shownTokenIds = $state<Set<string>>(new Set())
  const REVEAL_MS = 5000
  const revealTimers = new Map<string, ReturnType<typeof setTimeout>>()

  $effect(() => () => {
    if (copyTimer) clearTimeout(copyTimer)
  })

  onDestroy(() => {
    for (const timer of revealTimers.values()) clearTimeout(timer)
    revealTimers.clear()
  })

  $effect(() => {
    if (!reveal) return
    const onEsc = (ev: KeyboardEvent) => {
      if (ev.key === 'Escape') reveal = null
    }
    document.addEventListener('keydown', onEsc)
    return () => document.removeEventListener('keydown', onEsc)
  })

  const baseUrl = $derived(origin || 'http://localhost:20130')
  const quickStart = $derived(
    [
      `BASE="${baseUrl}"`,
      'TOKEN="9rd_..." # the developer token you created above',
      '',
      '# Mint a client API key (policyId defaults to template-unlimited)',
      'curl -sS -X POST "$BASE/api/developer/v1/keys" \\',
      '  -H "Authorization: Bearer $TOKEN" \\',
      '  -H "Content-Type: application/json" \\',
      `  -d '{"name":"my-app"}'`,
      '',
      '# Use the returned sk- key against the inference API',
      'curl -sS "$BASE/v1/chat/completions" \\',
      '  -H "Authorization: Bearer sk-..." \\',
      '  -H "Content-Type: application/json" \\',
      `  -d '{"model":"mlai/mlai-code","messages":[{"role":"user","content":"Hello"}]}'`,
    ].join('\n'),
  )

  async function load(): Promise<void> {
    loading = true
    loadError = ''
    try {
      const [scopeList, tokenList] = await Promise.all([api.getDeveloperScopes(), api.getDeveloperTokens()])
      scopes = Array.isArray(scopeList) ? scopeList : []
      tokens = Array.isArray(tokenList) ? tokenList : []
    } catch (err) {
      loadError = err instanceof Error ? err.message : String(err)
    } finally {
      loading = false
    }
  }

  onMount(() => {
    origin = window.location.origin
    void load()
  })

  function scopeLabel(id: string): string {
    return scopes.find((s) => s.id === id)?.label ?? id
  }

  function formatDate(value?: string): string {
    if (!value) return '—'
    const date = new Date(value)
    if (!Number.isFinite(date.getTime())) return value
    return date.toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })
  }

  function isExpired(value?: string): boolean {
    return !!value && Date.parse(value) <= Date.now()
  }

  async function copyText(text: string, key: string): Promise<void> {
    if (!(await copyToClipboard(text))) {
      notifications.error('Could not copy to clipboard')
      return
    }
    copied = key
    if (copyTimer) clearTimeout(copyTimer)
    copyTimer = setTimeout(() => {
      if (copied === key) copied = ''
    }, 1500)
  }

  function maskToken(value: string): string {
    if (!value) return ''
    if (value.length <= 10) return value
    const head = value.slice(0, 6)
    const tail = value.slice(-4)
    return head + '•'.repeat(value.length - head.length - tail.length) + tail
  }

  function clearRevealTimer(id: string): void {
    const existing = revealTimers.get(id)
    if (existing !== undefined) {
      clearTimeout(existing)
      revealTimers.delete(id)
    }
  }

  function toggleTokenVisibility(id: string): void {
    const next = new Set(shownTokenIds)
    if (next.has(id)) {
      next.delete(id)
      clearRevealTimer(id)
    } else {
      next.add(id)
      clearRevealTimer(id)
      revealTimers.set(
        id,
        setTimeout(() => {
          const after = new Set(shownTokenIds)
          after.delete(id)
          shownTokenIds = after
          revealTimers.delete(id)
        }, REVEAL_MS),
      )
    }
    shownTokenIds = next
  }

  async function copyDeveloperToken(token: DeveloperToken): Promise<void> {
    if (!token.token) {
      notifications.error('The full token for this entry is not stored, so it cannot be copied. Revoke it and create a new one.')
      return
    }
    await copyText(token.token, `token:${token.id}`)
  }

  function openCreate(): void {
    formName = ''
    formScopes = scopes.map((s) => s.id)
    formExpiry = ''
    formError = ''
    showCreate = true
  }

  function toggleScope(id: string): void {
    formScopes = formScopes.includes(id) ? formScopes.filter((s) => s !== id) : [...formScopes, id]
  }

  async function submitCreate(): Promise<void> {
    if (submitting) return
    formError = ''
    const name = formName.trim()
    if (!name) {
      formError = 'Name is required.'
      return
    }
    if (formScopes.length === 0) {
      formError = 'Select at least one scope.'
      return
    }
    let expiresAt: string | undefined
    if (formExpiry) {
      const when = new Date(formExpiry)
      if (!Number.isFinite(when.getTime()) || when.getTime() <= Date.now()) {
        formError = 'Expiry must be in the future.'
        return
      }
      expiresAt = when.toISOString()
    }
    submitting = true
    try {
      const created = await api.createDeveloperToken({ name, scopes: formScopes, ...(expiresAt ? { expiresAt } : {}) })
      showCreate = false
      reveal = { name: created.name, token: created.token }
      notifications.success(`Developer token "${created.name}" created.`)
      await load()
    } catch (err) {
      formError = err instanceof Error ? err.message : String(err)
    } finally {
      submitting = false
    }
  }

  async function revokeToken(): Promise<void> {
    const target = confirmTarget
    if (!target || revoking) return
    revoking = true
    try {
      await api.deleteDeveloperToken(target.id)
      notifications.success(`Developer token "${target.name}" revoked.`)
      confirmTarget = null
      await load()
    } catch (err) {
      notifications.error(err instanceof Error ? err.message : String(err))
    } finally {
      revoking = false
    }
  }

  function closeReveal(): void {
    reveal = null
    copied = ''
  }

  function endpointKey(endpoint: EndpointDoc): string {
    return `${endpoint.method} ${endpoint.path}`
  }

  function endpointCurl(endpoint: EndpointDoc): string {
    const lines = [
      `curl -sS -X ${endpoint.method} "${baseUrl}${endpoint.path}" \\`,
      '  -H "Authorization: Bearer $9ROUTER_DEV_TOKEN"',
    ]
    if (endpoint.body) {
      lines[1] += ' \\'
      lines.push('  -H "Content-Type: application/json" \\', `  -d '${endpoint.body}'`)
    }
    return lines.join('\n')
  }

  function methodClasses(method: EndpointDoc['method']): string {
    switch (method) {
      case 'GET':
        return 'bg-emerald-500/10 text-emerald-500 border-emerald-500/25'
      case 'POST':
        return 'bg-sky-500/10 text-sky-500 border-sky-500/25'
      case 'PUT':
        return 'bg-amber-500/10 text-amber-500 border-amber-500/25'
      default:
        return 'bg-red-500/10 text-red-500 border-red-500/25'
    }
  }
</script>
<div class="space-y-4">
  <Card padding="md" radius="10px" class="space-y-4">
    <div class="relative min-h-12 pl-[60px] pr-1">
      <div class="absolute left-0 top-1/2 -translate-y-1/2 rounded-[10px] bg-brand-500/10 p-3 text-brand-500">
        <span class="flex h-6 w-6 items-center justify-center" aria-hidden="true">
          <span class="material-symbols-outlined text-[24px] leading-none">developer_mode</span>
        </span>
      </div>
      <div class="flex min-w-0 items-center gap-2">
        <h2 class="min-w-0 text-xl font-bold text-text-main sm:text-2xl">Developer API</h2>
        <span class="shrink-0 rounded-md border border-brand-500/30 bg-brand-500/10 px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider text-brand-500">v1</span>
      </div>
      <p class="text-[11px] text-text-subtle">
        Manage API keys, policies and combos from another project with a scoped developer token — separate from inference API keys.
      </p>
    </div>
    <div class="flex items-center gap-2 rounded-lg bg-surface-2 px-3">
      <Link2 class="h-4 w-4 shrink-0 text-text-subtle" aria-hidden="true" />
      <input
        type="text"
        readonly
        value={origin || '…'}
        data-developer-base-url
        aria-label="Developer API base URL"
        class="w-full min-w-0 rounded-none border-0 bg-transparent py-2.5 font-mono text-sm text-text-main selection:bg-brand-500/30 focus:outline-none"
      />
      <button
        type="button"
        onclick={() => void copyText(baseUrl, 'base')}
        aria-label="Copy base URL"
        title="Copy URL"
        data-copied={copied === 'base' ? 'true' : undefined}
        class="shrink-0 rounded-md p-1.5 text-text-muted transition-colors hover:bg-surface-3 hover:text-text-main cursor-pointer"
      >
        {#if copied === 'base'}
          <Check class="h-4 w-4 text-success" />
        {:else}
          <Copy class="h-4 w-4" />
        {/if}
      </button>
    </div>
  </Card>

  <div class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_360px]">
    <Card padding="md" radius="10px" class="min-w-0 space-y-4">
      <div class="relative min-h-9">
        <div class="flex items-start gap-3 pr-28">
          <span class="flex size-9 shrink-0 items-center justify-center rounded-[10px] bg-brand-500/10 text-brand-500">
            <span class="material-symbols-outlined text-[19px]" aria-hidden="true">key</span>
          </span>
          <div>
            <h3 class="text-sm font-semibold text-text-main">Developer tokens</h3>
            <p class="mt-0.5 text-[11px] text-text-subtle">
              <code class="font-code text-text-muted">9rd_</code> credentials for the Developer API. Shown once at creation.
            </p>
          </div>
        </div>
        <button
          type="button"
          onclick={openCreate}
          disabled={loading && scopes.length === 0}
          class="absolute -top-2 right-0 inline-flex items-center gap-1.5 rounded-lg bg-brand-500 px-4 py-1.5 text-xs font-semibold text-white transition hover:bg-brand-600 disabled:cursor-not-allowed disabled:opacity-50 cursor-pointer"
        >
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add</span>
          New token
        </button>
      </div>

      {#if loading}
        <div class="space-y-2.5" aria-label="Loading developer tokens">
          {#each [0, 1] as item (item)}
            <div class="h-24 animate-pulse rounded-[10px] border border-border-subtle bg-surface-2/40"></div>
          {/each}
        </div>
      {:else if loadError}
        <div class="rounded-[10px] border border-rose-500/30 bg-rose-500/10 px-4 py-3 text-xs leading-relaxed text-rose-600 dark:text-rose-400">
          <p class="font-semibold">Developer API data could not be loaded.</p>
          <p>{loadError}</p>
          <button
            type="button"
            onclick={() => void load()}
            class="mt-2 rounded-lg border border-rose-500/30 px-3 py-1.5 text-[11px] font-semibold transition hover:bg-rose-500/10 cursor-pointer"
          >
            Retry
          </button>
        </div>
      {:else if tokens.length === 0}
        <div class="flex flex-col items-center justify-center gap-3 rounded-[10px] border border-dashed border-border bg-bg/40 px-4 py-10 text-center" data-developer-tokens-empty>
          <span class="inline-flex size-14 items-center justify-center rounded-[10px] bg-brand-500/10 text-brand-500">
            <span class="material-symbols-outlined text-[28px]" aria-hidden="true">key</span>
          </span>
          <div class="space-y-1">
            <p class="text-sm font-medium text-text-main">No developer tokens yet</p>
            <p class="mx-auto max-w-sm text-xs leading-relaxed text-text-muted">
              Create a scoped token to call the Developer API from a script, CI job or another service.
            </p>
          </div>
          <button
            type="button"
            onclick={openCreate}
            class="inline-flex items-center gap-1.5 rounded-lg bg-brand-500 px-4 py-2 text-xs font-semibold text-white transition hover:bg-brand-600 cursor-pointer"
          >
            <span class="material-symbols-outlined text-[15px]" aria-hidden="true">add</span>
            Create your first token
          </button>
        </div>
      {:else}
        <ul class="space-y-2.5" data-developer-token-list>
          {#each tokens as token (token.id)}
            {@const shown = shownTokenIds.has(token.id)}
            {@const full = token.token || ''}
            <li data-developer-token={token.id} class="rounded-[10px] border border-border bg-surface p-4 shadow-[var(--shadow-soft)]">
              <div class="flex items-start justify-between gap-3">
                <div class="min-w-0 flex-1">
                  <div class="flex flex-wrap items-center gap-2">
                    <span class="truncate text-sm font-semibold text-text-main">{token.name}</span>
                    {#if isExpired(token.expiresAt)}
                      <span class="rounded-md border border-amber-500/30 bg-amber-500/10 px-1.5 py-0.5 text-[9px] font-semibold uppercase tracking-wide text-amber-500">expired</span>
                    {/if}
                  </div>
                  <div class="mt-2 flex w-full max-w-xl min-w-0 items-center gap-1.5 rounded-lg border border-border bg-bg py-1 pl-3 pr-1">
                    <code data-developer-token-value class="min-w-0 flex-1 select-all break-all font-mono text-[11px] text-text-main sm:truncate">
                      {shown && full ? full : full ? maskToken(full) : `${token.prefix}…`}
                    </code>
                    {#if full}
                      <button
                        type="button"
                        onclick={() => toggleTokenVisibility(token.id)}
                        aria-label={shown ? `Hide token ${token.name}` : `Show token ${token.name}`}
                        title={shown ? 'Hide token' : 'Show token'}
                        class="shrink-0 rounded-md p-1.5 text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main cursor-pointer"
                      >
                        {#if shown}
                          <EyeOff class="h-3.5 w-3.5" />
                        {:else}
                          <Eye class="h-3.5 w-3.5" />
                        {/if}
                      </button>
                    {/if}
                    <button
                      type="button"
                      onclick={() => void copyDeveloperToken(token)}
                      disabled={!full}
                      aria-label={`Copy token ${token.name}`}
                      title="Copy token"
                      data-copied={copied === `token:${token.id}` ? 'true' : undefined}
                      class="shrink-0 rounded-md p-1.5 text-text-muted transition-colors hover:bg-surface-2 hover:bg-surface-2 hover:text-brand-500 disabled:cursor-not-allowed disabled:opacity-40 cursor-pointer"
                    >
                      {#if copied === `token:${token.id}`}
                        <Check class="h-3.5 w-3.5 text-success" />
                      {:else}
                        <Copy class="h-3.5 w-3.5" />
                      {/if}
                    </button>
                  </div>
                  <div class="mt-2 flex flex-wrap gap-1.5">
                    {#each token.scopes as scopeId (scopeId)}
                      <span
                        title={scopeLabel(scopeId)}
                        class="inline-flex items-center gap-1 rounded-md border border-border-subtle bg-surface-2 px-2 py-0.5 font-code text-[10px] text-text-muted"
                      >
                        {scopeId}
                      </span>
                    {/each}
                  </div>
                  <p class="mt-2 flex flex-wrap gap-x-3 gap-y-0.5 text-[10px] text-text-subtle">
                    <span>Created {formatDate(token.createdAt)}</span>
                    <span>Last used {token.lastUsedAt ? formatDate(token.lastUsedAt) : 'never'}</span>
                    {#if token.expiresAt}<span>Expires {formatDate(token.expiresAt)}</span>{/if}
                  </p>
                </div>
                <button
                  type="button"
                  onclick={() => (confirmTarget = token)}
                  aria-label={`Revoke ${token.name}`}
                  title="Revoke token"
                  class="flex size-8 shrink-0 items-center justify-center rounded-lg text-text-muted transition-colors hover:bg-rose-500/10 hover:text-rose-500 cursor-pointer"
                >
                  <span class="material-symbols-outlined text-[17px]" aria-hidden="true">delete</span>
                </button>
              </div>
            </li>
          {/each}
        </ul>
      {/if}
    </Card>

    <Card padding="md" radius="10px" class="min-w-0 space-y-3">
      <div>
        <h3 class="text-sm font-semibold text-text-main">Quick start</h3>
        <p class="mt-0.5 text-[11px] text-text-subtle">Mint a client key, then call the gateway with it.</p>
      </div>
      <div class="overflow-hidden rounded-[10px] border border-border-subtle bg-bg-alt">
        <div class="flex items-center justify-between border-b border-border-subtle bg-surface-2 px-3 py-1.5">
          <span class="flex items-center gap-1.5 font-code text-[10px] uppercase tracking-wider text-text-subtle">
            <span class="size-1.5 rounded-full bg-brand-500"></span> bash
          </span>
          <button
            type="button"
            onclick={() => void copyText(quickStart, 'quick')}
            class="inline-flex h-7 items-center gap-1 rounded-md px-2 text-[10px] font-medium text-text-muted transition hover:bg-surface-3 hover:text-text-main cursor-pointer"
          >
            <span class="material-symbols-outlined text-[14px]" aria-hidden="true">{copied === 'quick' ? 'check' : 'content_copy'}</span>
            {copied === 'quick' ? 'Copied' : 'Copy'}
          </button>
        </div>
        <pre data-quick-start class="overflow-x-auto p-3 font-code text-[10.5px] leading-relaxed text-text-main custom-scrollbar">{quickStart}</pre>
      </div>
      <p class="flex items-start gap-1.5 text-[10px] leading-relaxed text-text-subtle">
        <span class="material-symbols-outlined shrink-0 text-[14px] text-brand-500" aria-hidden="true">info</span>
        Inference calls always use the <code class="font-code">sk-</code> key returned by the API; developer tokens only manage resources.
      </p>
    </Card>
  </div>

  <div data-developer-reference>
    <Card padding="md" radius="10px" class="space-y-4">
      <div class="flex items-start gap-3">
        <span class="flex size-9 shrink-0 items-center justify-center rounded-[10px] bg-brand-500/10 text-brand-500">
          <span class="material-symbols-outlined text-[19px]" aria-hidden="true">menu_book</span>
        </span>
        <div>
          <h3 class="text-sm font-semibold text-text-main">API reference</h3>
          <p class="mt-0.5 text-[11px] text-text-subtle">
            Base path <code class="font-code text-text-muted">/api/developer/v1</code> · authenticate with
            <code class="font-code text-text-muted">Authorization: Bearer 9rd_…</code> · scopes are enforced per route.
          </p>
        </div>
      </div>
      <div class="grid gap-3 md:grid-cols-2">
        {#each API_GROUPS as group (group.id)}
          <section class="overflow-hidden rounded-[10px] border border-border-subtle" data-api-group={group.id}>
            <div class="flex items-center gap-2 border-b border-border-subtle bg-surface-2 px-3 py-2">
              <span class="material-symbols-outlined text-[18px] text-brand-500" aria-hidden="true">{group.icon}</span>
              <div>
                <h4 class="text-xs font-semibold text-text-main">{group.title}</h4>
                <p class="text-[10px] text-text-subtle">{group.subtitle}</p>
              </div>
            </div>
            <ul class="divide-y divide-border-subtle">
              {#each group.endpoints as endpoint (endpointKey(endpoint))}
                {@const key = endpointKey(endpoint)}
                {@const open = expandedEndpoint === key}
                <li class="bg-surface transition-colors hover:bg-surface-2/40" data-endpoint={`${endpoint.method} ${endpoint.path}`}>
                  <div class="flex items-start gap-2 px-2.5 py-2">
                    <button
                      type="button"
                      onclick={() => (expandedEndpoint = open ? null : key)}
                      aria-expanded={open}
                      class="flex min-w-0 flex-1 items-start gap-2 text-left cursor-pointer"
                    >
                      <span class="mt-0.5 inline-flex h-5 w-12 shrink-0 items-center justify-center rounded-md border font-code text-[9px] font-bold {methodClasses(endpoint.method)}">
                        {endpoint.method}
                      </span>
                      <span class="min-w-0 flex-1">
                        <span class="flex flex-wrap items-center gap-x-2 gap-y-1">
                          <code class="truncate font-code text-[11px] font-medium text-text-main">{endpoint.path}</code>
                          <span class="shrink-0 rounded-md border border-brand-500/25 bg-brand-500/10 px-1.5 py-0.5 font-code text-[9px] text-brand-500">{endpoint.scope}</span>
                        </span>
                        <span class="mt-0.5 block text-[10px] leading-snug text-text-muted">{endpoint.summary}</span>
                      </span>
                    </button>
                    <button
                      type="button"
                      onclick={() => void copyText(endpointCurl(endpoint), key)}
                      aria-label={`Copy ${endpoint.method} ${endpoint.path} example`}
                      title="Copy cURL"
                      class="mt-0.5 flex size-6 shrink-0 items-center justify-center rounded-md text-text-subtle transition-colors hover:bg-surface-2 hover:text-text-main cursor-pointer"
                    >
                      <span class="material-symbols-outlined text-[14px]" aria-hidden="true">{copied === key ? 'check' : 'content_copy'}</span>
                    </button>
                  </div>
                  {#if open}
                    <div class="border-t border-border-subtle bg-bg-alt px-2.5 py-2">
                      <pre class="overflow-x-auto rounded-lg border border-border-subtle bg-bg p-2.5 font-code text-[10px] leading-relaxed text-text-main custom-scrollbar">{endpointCurl(endpoint)}</pre>
                    </div>
                  {/if}
                </li>
              {/each}
            </ul>
          </section>
        {/each}
      </div>
    </Card>
  </div>
</div>

<Modal isOpen={showCreate} onClose={() => (showCreate = false)} title="Create developer token" icon="key" size="lg">
  <div class="space-y-4">
    <Input label="Name" id="developer-token-name" placeholder="e.g. Billing service" bind:value={formName} required />
    <div>
      <p class="text-sm font-medium text-text-main">Scopes <span class="text-red-500">*</span></p>
      <p class="mt-0.5 text-[11px] text-text-subtle">Grant only what this integration needs. Each route checks its scope.</p>
      <div class="mt-2 grid gap-2 sm:grid-cols-2">
        {#each scopes as scope (scope.id)}
          {@const checked = formScopes.includes(scope.id)}
          <label
            data-scope-option={scope.id}
            class="flex cursor-pointer items-start gap-2.5 rounded-[10px] border p-2.5 transition-colors {checked
              ? 'border-brand-500/50 bg-brand-500/10'
              : 'border-border-subtle bg-surface-2/40 hover:border-border'}"
          >
            <input
              type="checkbox"
              class="mt-0.5 size-4 shrink-0 accent-brand-500"
              checked={checked}
              onchange={() => toggleScope(scope.id)}
              aria-label={scope.label}
            />
            <span class="min-w-0">
              <span class="flex flex-wrap items-center gap-1.5">
                <span class="text-xs font-semibold text-text-main">{scope.label}</span>
                <code class="font-code text-[9px] text-brand-500">{scope.id}</code>
              </span>
              <span class="mt-0.5 block text-[10px] leading-snug text-text-muted">{scope.description}</span>
            </span>
          </label>
        {/each}
      </div>
    </div>
    <Input
      label="Expires (optional)"
      id="developer-token-expiry"
      type="datetime-local"
      bind:value={formExpiry}
      hint="Leave empty for a token that never expires."
    />
    {#if formError}
      <p role="alert" class="rounded-lg bg-rose-500/10 px-3 py-2 text-xs font-medium text-rose-600 dark:text-rose-400">{formError}</p>
    {/if}
  </div>
  {#snippet footer()}
    <Button variant="ghost" onclick={() => (showCreate = false)} disabled={submitting}>Cancel</Button>
    <Button icon="key" loading={submitting} onclick={() => void submitCreate()}>Create token</Button>
  {/snippet}
</Modal>

<Modal isOpen={reveal !== null} onClose={closeReveal} title="Developer token created" icon="key" size="lg">
  {#if reveal}
    <div class="space-y-4">
      <div class="flex items-start gap-2.5 rounded-[10px] border border-amber-500/30 bg-amber-500/10 p-3 text-[11px] leading-relaxed text-amber-500">
        <span class="material-symbols-outlined shrink-0 text-[17px]" aria-hidden="true">warning</span>
        <p>You can reveal or copy this token again from the list below. <strong>Keep it secret.</strong></p>
      </div>
      <div>
        <p class="text-[11px] text-text-subtle">Token for <span class="font-semibold text-text-main">{reveal.name}</span></p>
        <div class="mt-1.5 flex items-center gap-2 rounded-[10px] border border-border bg-bg-alt p-2 pl-3">
          <code data-developer-token-secret class="min-w-0 flex-1 break-all font-code text-[12px] text-text-main">{reveal.token}</code>
          <Button
            size="sm"
            variant={copied === 'reveal' ? 'success' : 'secondary'}
            icon={copied === 'reveal' ? 'check' : 'content_copy'}
            onclick={() => void copyText(reveal?.token ?? '', 'reveal')}
          >
            {copied === 'reveal' ? 'Copied' : 'Copy'}
          </Button>
        </div>
      </div>
    </div>
  {/if}
  {#snippet footer()}
    <Button variant="primary" onclick={closeReveal}>Done</Button>
  {/snippet}
</Modal>

<ConfirmModal
  isOpen={confirmTarget !== null}
  onClose={() => (confirmTarget = null)}
  onConfirm={() => void revokeToken()}
  title="Revoke developer token"
  message={`Revoke "${confirmTarget?.name ?? ''}"? Any integration using it will start receiving 401 immediately.`}
  confirmText="Revoke token"
  variant="danger"
  loading={revoking}
/>
