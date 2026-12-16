<script lang="ts">
  import { api, type APIKey, type Combo, type ProviderConnection, type ProviderNode } from '../api/client'
  import ModelPickerModal from './combos/ModelPickerModal.svelte'
  import {
    countPickerModels,
    fetchLiveProviderModels,
    LIVE_CATALOG_PROVIDERS,
  } from './combos/pickerData'
  import { EMPTY_PICKER_EXTRAS, loadPickerExtras, type ResolvedPickerExtras } from './combos/pickerExtras'
  import Button from '../lib/ui/Button.svelte'
  import { renderMarkdown } from '../lib/markdown'

  /**
   * The Playground: a conversation with any model the gateway routes, from the
   * dashboard session, through the engine's own dispatch.
   *
   * The turn reaches the gateway the way a client's does (the same
   * `HandleChatCompletions` path the Gemini surface takes), so routing, combo
   * fallback, personas, the limiter and usage accounting are production code
   * rather than a parallel implementation that can drift.
   *
   * `keyId` scopes every turn: the usage rows are attributed to that key, its
   * budget is spent, and its model allowlist is enforced by the gate the public
   * lane uses. No key is the global scope — a keyless caller, billed to nothing.
   *
   * The conversation lives in this component's state and nowhere else. It is
   * deliberately not persisted: no localStorage, no sessionStorage, no rows.
   * Reloading the page starts a fresh conversation, and the only thing a turn
   * writes on the server is the usage row its own attribution requires.
   */

  interface Props {
    classes?: string
    connections?: ProviderConnection[]
    combos?: Combo[]
    providerNodes?: ProviderNode[]
  }

  interface Turn {
    role: 'user' | 'assistant'
    content: string
    /** The rendered markdown of an assistant turn, kept beside the source. */
    html?: string
    reasoning?: string
    /** Set on an assistant turn while its stream is still arriving. */
    pending?: boolean
    /** Set when the turn failed or was stopped, so the card says which. */
    note?: string
    ms?: number
    model?: string
    tokens?: number | null
    finish?: string
  }

  /**
   * How an assistant reply is shown: as the model wrote it, or as the
   * markdown it wrote it in.
   *
   * Markdown is the default because a model answer is markdown in practice,
   * and the raw asterisks and backticks are noise. Raw stays one click away
   * because rendering is lossy: the exact text is what goes back to the model
   * on the next turn and what the operator copies.
   */
  type ReplyView = 'markdown' | 'raw'

  /** The two ways a reply can be read, in the order they are offered. */
  const REPLY_VIEWS: { value: ReplyView; label: string }[] = [
    { value: 'markdown', label: 'Markdown' },
    { value: 'raw', label: 'Raw' },
  ]

  let { classes = '', connections = [], combos = [], providerNodes = [] }: Props = $props()

  let modelId = $state('')
  let keyId = $state('')
  let prompt = $state('')
  let turns = $state<Turn[]>([])
  let replyView = $state<ReplyView>('markdown')
  let streaming = $state(false)
  let showModelPicker = $state(false)
  let error = $state('')
  let controller: AbortController | null = null
  let logEl: HTMLDivElement | null = $state(null)
  let promptEl: HTMLTextAreaElement | null = $state(null)

  let keys = $state<APIKey[]>([])
  // The Models KPI counts what the picker below actually offers (connected
  // providers + opted-in no-auth + combos), resolved from the same inputs
  // ModelPickerModal uses — not the full static catalog, which counts every
  // provider the gateway knows whether it is connected or not.
  let pickerExtras = $state<ResolvedPickerExtras>(EMPTY_PICKER_EXTRAS)
  let pickerExtrasLoaded = $state(false)
  let liveModels = $state<Record<string, unknown[]>>({})
  let modelCount = $derived(
    countPickerModels(connections, providerNodes, combos, { ...pickerExtras, liveModels })
  )

  let userTurnCount = $derived(turns.filter((t) => t.role === 'user').length)
  let totalTokens = $derived(turns.reduce((sum, t) => sum + (t.tokens ?? 0), 0))
  let selectedKey = $derived(keys.find((k) => k.id === keyId))

  /** Prompts for the empty state: one tap fills the composer, nothing sends. */
  const STARTER_PROMPTS: { icon: string; label: string; prompt: string }[] = [
    {
      icon: 'lightbulb',
      label: 'Explain a concept',
      prompt: 'Explain how an AI gateway routes requests, in simple terms.',
    },
    {
      icon: 'code',
      label: 'Write code',
      prompt: 'Write a small JavaScript function that retries a failed fetch request three times.',
    },
    {
      icon: 'translate',
      label: 'Translate',
      prompt: 'Translate "The gateway is ready" into Indonesian, Japanese, and Spanish.',
    },
    {
      icon: 'summarize',
      label: 'Summarize',
      prompt: 'Summarize the benefits of streaming responses in three bullet points.',
    },
  ]

  function useStarter(text: string): void {
    if (streaming) return
    prompt = text
    promptEl?.focus()
  }

  $effect(() => {
    if (keys.length > 0) return
    api.getApiKeys().then(
      (list) => (keys = Array.isArray(list) ? list : []),
      () => (keys = []),
    )
  })
  $effect(() => {
    if (pickerExtrasLoaded) return
    pickerExtrasLoaded = true
    void loadPickerExtras(api).then((extras) => (pickerExtras = extras))
  })
  // Live-catalogue providers are counted from their live list, like the
  // picker; connections arrive as a prop after mount, so wait for them.
  let liveModelsLoaded = $state(false)
  $effect(() => {
    if (liveModelsLoaded || connections.length === 0) return
    liveModelsLoaded = true
    void fetchLiveProviderModels(connections, LIVE_CATALOG_PROVIDERS, (id) =>
      api.getConnectionModels(id)
    ).then((next) => (liveModels = next))
  })

  // Keep the newest turn in view as it streams. Reading `turns` here makes the
  // effect re-run on every delta, which is exactly when the log grows.
  $effect(() => {
    void turns.length
    void turns[turns.length - 1]?.content
    const el = logEl
    if (el) el.scrollTop = el.scrollHeight
  })

  function message(e: unknown): string {
    return e instanceof Error ? e.message : String(e)
  }

  function stop(): void {
    controller?.abort()
    controller = null
  }

  function reset(): void {
    if (streaming) stop()
    if (renderTimer !== null) {
      clearTimeout(renderTimer)
      renderTimer = null
    }
    turns = []
    error = ''
  }

  /**
   * The rendered form of an assistant turn.
   *
   * The raw text is what the model produced and what goes back to it on the
   * next turn; the rendered form is only ever a view of it.
   */
  function renderTurn(turn: Turn): void {
    turn.html = renderMarkdown(turn.content)
  }

  /**
   * Re-rendering on every delta would re-parse the whole answer per token,
   * which is quadratic on a long reply. The parse is throttled to a fixed
   * rate instead: the reply keeps up with the stream, and the cost stays
   * proportional to the length rather than to the number of tokens.
   */
  const RENDER_INTERVAL_MS = 100
  let lastRenderAt = 0
  let renderTimer: ReturnType<typeof setTimeout> | null = null

  function scheduleRender(turn: Turn): void {
    if (renderTimer !== null) return
    const wait = Math.max(0, RENDER_INTERVAL_MS - (performance.now() - lastRenderAt))
    renderTimer = setTimeout(() => {
      renderTimer = null
      lastRenderAt = performance.now()
      renderTurn(turn)
    }, wait)
  }

  function flushRender(turn: Turn | undefined): void {
    if (renderTimer !== null) {
      clearTimeout(renderTimer)
      renderTimer = null
    }
    if (turn) renderTurn(turn)
  }

  // A pending render must not outlive the page: the timer is cleared when
  // the component goes away.
  $effect(() => {
    return () => {
      if (renderTimer !== null) {
        clearTimeout(renderTimer)
        renderTimer = null
      }
    }
  })

  async function send(): Promise<void> {
    const text = prompt.trim()
    if (!text || !modelId.trim() || streaming) return

    error = ''
    // The history the model sees is the completed turns; the turn being sent is
    // appended after, so an assistant placeholder never enters the payload.
    const history = turns
      .filter((t) => t.content.trim())
      .map((t) => ({ role: t.role, content: t.content }))

    const userTurn: Turn = { role: 'user', content: text }
    const replyTurn: Turn = { role: 'assistant', content: '', pending: true }
    turns = [...turns, userTurn, replyTurn]
    prompt = ''
    streaming = true
    const started = performance.now()

    const ac = new AbortController()
    controller = ac

    try {
      const result = await api.playgroundChatStream(
        {
          model: modelId.trim(),
          messages: [...history, { role: 'user', content: text }],
          ...(keyId ? { keyId } : {}),
        },
        {
          signal: ac.signal,
          onDelta: (kind, chunk) => {
            // Mutate the last turn through the array so Svelte sees the change;
            // a per-token array copy would be O(n²) over a long answer.
            const last = turns[turns.length - 1]
            if (!last || !last.pending) return
            if (kind === 'content') {
              last.content += chunk
              scheduleRender(last)
            } else last.reasoning = (last.reasoning || '') + chunk
          },
        },
      )
      const last = turns[turns.length - 1]
      flushRender(last)
      if (last) {
        last.pending = false
        last.model = result.model || modelId.trim()
        last.tokens = result.tokens
        last.finish = result.finish || (ac.signal.aborted ? 'stopped' : '')
        last.ms = Math.round((performance.now() - started) / 100) / 10
        if (ac.signal.aborted) last.note = 'Stopped'
        if (!result.text && !result.reasoning && !last.note) last.note = 'The model returned no text.'
      }
    } catch (e) {
      const last = turns[turns.length - 1]
      flushRender(last)
      if (ac.signal.aborted) {
        // Stop is a user action, not a failure: keep what arrived and say so.
        if (last) {
          last.pending = false
          last.finish = 'stopped'
          last.note = 'Stopped'
          last.ms = Math.round((performance.now() - started) / 100) / 10
        }
      } else {
        error = message(e)
        if (last) {
          last.pending = false
          last.note = message(e)
        }
      }
    } finally {
      if (controller === ac) controller = null
      streaming = false
    }
  }

  function onKeydown(e: KeyboardEvent): void {
    // Enter sends, Shift+Enter is a newline — the convention every chat client
    // uses, and the reason this is a textarea rather than an input.
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      void send()
    }
  }
</script>

<div class="flex flex-col gap-4 {classes}">
  <!-- Page head: what this is, plus the session at a glance. -->
  <section
    class="rounded-[10px] border border-border bg-surface p-4 shadow-[var(--shadow-soft)] sm:p-5"
  >
    <div class="flex flex-col gap-4 lg:flex-row lg:items-center">
      <div class="min-w-0 flex-1">
        <div class="flex items-center gap-3">
          <div
            class="flex size-11 shrink-0 items-center justify-center rounded-lg bg-brand-500 text-white shadow-sm"
          >
            <span class="material-symbols-outlined text-[24px]">play_circle</span>
          </div>
          <h2 class="text-lg font-bold tracking-tight text-text-main">Chat Playground</h2>
        </div>
        <p class="mt-3 max-w-2xl text-xs leading-relaxed text-text-muted">
          Test any routed model through the gateway's real dispatch path — routing, fallback,
          limits, and usage accounting included. Nothing is stored; the conversation ends with
          this page.
        </p>
      </div>
      <div class="grid w-full shrink-0 grid-cols-3 gap-2 lg:w-auto">
        {#each [{ value: pickerExtrasLoaded ? String(modelCount) : '—', label: 'Models' }, { value: String(keys.length), label: 'API keys' }, { value: String(userTurnCount), label: 'Turns' }] as stat (stat.label)}
          <div class="rounded-lg border border-border bg-surface-2 px-3 py-2 text-center">
            <div class="text-sm font-bold text-text-main">{stat.value}</div>
            <div class="text-[10px] font-medium tracking-wider text-text-subtle uppercase">
              {stat.label}
            </div>
          </div>
        {/each}
      </div>
    </div>
  </section>

  <div class="grid items-start gap-4 xl:grid-cols-[320px_minmax(0,1fr)]">
    <!-- Session setup rail -->
    <aside
      class="rounded-[10px] border border-border bg-surface p-4 shadow-[var(--shadow-soft)] sm:p-5 xl:sticky xl:top-4"
    >
      <div class="flex items-center justify-between gap-2">
        <h3 class="flex items-center gap-2 text-sm font-bold text-text-main">
          <span class="material-symbols-outlined text-[19px] text-brand-500">tune</span>
          Session setup
        </h3>
        {#if streaming}
          <span
            class="inline-flex items-center gap-1.5 rounded-full bg-brand-500/10 px-2.5 py-1 text-[11px] font-semibold text-brand-500"
          >
            <span class="size-1.5 animate-pulse rounded-full bg-brand-500"></span>
            Streaming
          </span>
        {:else}
          <span
            class="inline-flex items-center gap-1.5 rounded-full bg-surface-2 px-2.5 py-1 text-[11px] font-semibold text-text-muted"
          >
            <span class="size-1.5 rounded-full bg-success"></span>
            Ready
          </span>
        {/if}
      </div>

      <div class="mt-5 space-y-4">
        <div class="space-y-1.5">
          <span class="flex items-center gap-1.5 text-xs font-semibold text-text-main">
            <span class="material-symbols-outlined text-[16px] text-text-muted">smart_toy</span>
            Model
          </span>
          <button
            type="button"
            onclick={() => (showModelPicker = true)}
            aria-label="Select a model"
            class="flex h-11 w-full cursor-pointer items-center gap-2 rounded-lg border border-border bg-bg px-3 text-left transition-colors hover:border-brand-500/50 focus:border-brand-500"
          >
            <span
              class="min-w-0 flex-1 truncate font-code text-sm {modelId
                ? 'text-text-main'
                : 'text-text-subtle'}"
            >
              {modelId || 'Select a model…'}
            </span>
            <span class="material-symbols-outlined shrink-0 text-[19px] text-text-muted">
              expand_more
            </span>
          </button>
          <span class="block text-[11px] leading-relaxed text-text-subtle">
            Browse combos and provider models in the picker — the same one Combos uses.
          </span>
        </div>

        <label class="block space-y-1.5">
          <span class="flex items-center gap-1.5 text-xs font-semibold text-text-main">
            <span class="material-symbols-outlined text-[16px] text-text-muted">key</span>
            API key scope
          </span>
          <select
            bind:value={keyId}
            aria-label="API key to bill the turn to"
            class="h-11 w-full cursor-pointer rounded-lg border border-border bg-bg px-3 text-sm text-text-main outline-none focus:border-brand-500"
          >
            <option value="">Global scope — no key</option>
            {#each keys as k (k.id)}
              <option value={k.id}>{k.name || k.keyDisplay || k.id}{k.policyName ? ` — ${k.policyName}` : ''}</option>
            {/each}
          </select>
          <span class="block text-[11px] leading-relaxed text-text-subtle">
            {selectedKey
              ? `Turns are billed to this key; its policy${selectedKey.policyName ? ` (${selectedKey.policyName})` : ''} sets the limits and model access.`
              : 'Keyless turns run in the global scope and are billed to nothing.'}
          </span>
        </label>
      </div>

      <div class="mt-5 border-t border-border pt-4">
        <span class="text-xs font-semibold text-text-main">Reply view</span>
        <div
          class="mt-2 flex gap-1 rounded-lg border border-border bg-bg p-1"
          role="group"
          aria-label="Reply view"
        >
          {#each REPLY_VIEWS as option (option.value)}
            <button
              type="button"
              aria-pressed={replyView === option.value}
              onclick={() => (replyView = option.value)}
              class="flex-1 cursor-pointer rounded-lg px-2.5 py-1.5 text-[11px] font-semibold transition-colors {replyView ===
              option.value
                ? 'bg-surface text-text-main shadow-sm'
                : 'text-text-muted hover:text-text-main'}"
            >
              {option.label}
            </button>
          {/each}
        </div>
        <p class="mt-2 text-[11px] leading-relaxed text-text-subtle">
          Markdown renders the reply; Raw shows the exact text the model produced.
        </p>
      </div>

      <div class="mt-5 space-y-2 border-t border-border pt-4 text-xs">
        <div class="flex items-center justify-between">
          <span class="text-text-muted">Turns</span>
          <span class="font-semibold text-text-main">{userTurnCount}</span>
        </div>
        <div class="flex items-center justify-between">
          <span class="text-text-muted">Output tokens</span>
          <span class="font-semibold text-text-main">{totalTokens || '—'}</span>
        </div>
        <div class="flex items-center justify-between gap-3">
          <span class="shrink-0 text-text-muted">Scope</span>
          <span class="truncate font-semibold text-text-main">
            {selectedKey
              ? `${selectedKey.name || selectedKey.keyDisplay || selectedKey.id}${selectedKey.policyName ? ` · ${selectedKey.policyName}` : ''}`
              : 'Global'}
          </span>
        </div>
      </div>

      {#if turns.length > 0}
        <Button variant="outline" fullWidth onclick={reset} icon="restart_alt" class="mt-5">
          New conversation
        </Button>
      {/if}

      <p class="mt-5 flex gap-2 rounded-lg bg-surface-2 px-3 py-2.5 text-[11px] leading-relaxed text-text-muted">
        <span class="material-symbols-outlined mt-px shrink-0 text-[16px]">lock</span>
        No conversation is saved anywhere. Reloading this page starts over; only the usage row of
        each turn is recorded.
      </p>
    </aside>

    <!-- Conversation stage -->
    <section
      class="flex min-h-[600px] min-w-0 flex-col overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]"
    >
      <header
        class="flex flex-wrap items-center gap-3 border-b border-border px-4 py-3 sm:px-5"
      >
        <div
          class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-text-muted"
        >
          <span class="material-symbols-outlined text-[20px]">forum</span>
        </div>
        <div class="min-w-0 flex-1">
          <div class="truncate font-code text-sm font-semibold text-text-main">
            {modelId.trim() || 'No model selected'}
          </div>
          <div class="truncate text-[11px] text-text-subtle">
            {selectedKey
              ? `Billed to ${selectedKey.name || selectedKey.keyDisplay || selectedKey.id}`
              : 'Global scope — no key'}
            · replies shown as {replyView}
          </div>
        </div>
        {#if turns.length > 0}
          <span class="rounded-full bg-surface-2 px-2.5 py-1 text-[11px] font-semibold text-text-muted">
            {userTurnCount} turn{userTurnCount === 1 ? '' : 's'}{totalTokens
              ? ` · ${totalTokens} tok`
              : ''}
          </span>
        {/if}
      </header>

      <div
        bind:this={logEl}
        class="flex max-h-[58dvh] min-h-[300px] flex-1 flex-col gap-5 overflow-y-auto bg-bg/50 px-3 py-4 sm:px-5 sm:py-5"
        aria-label="Conversation"
        role="log"
      >
        {#if turns.length === 0}
          <div class="flex flex-1 flex-col items-center justify-center py-8 text-center">
            <div
              class="flex size-14 items-center justify-center rounded-full bg-brand-500/10 text-brand-500"
            >
              <span class="material-symbols-outlined text-[30px]">play_circle</span>
            </div>
            <h3 class="mt-4 text-base font-bold text-text-main">Start a conversation</h3>
            <p class="mt-1 max-w-sm text-xs leading-relaxed text-text-muted">
              Choose a model on the left, then send a prompt. The reply streams in with the model
              the gateway resolved, its token count, and the finish reason.
            </p>
            <div class="mt-5 grid w-full max-w-lg gap-2 sm:grid-cols-2">
              {#each STARTER_PROMPTS as starter (starter.label)}
                <button
                  type="button"
                  onclick={() => useStarter(starter.prompt)}
                  class="flex cursor-pointer items-center gap-2.5 rounded-lg border border-border bg-surface px-3 py-2.5 text-left transition-colors hover:border-brand-500/40 hover:bg-surface-2"
                >
                  <span class="material-symbols-outlined shrink-0 text-[19px] text-brand-500">
                    {starter.icon}
                  </span>
                  <span class="text-xs font-semibold text-text-main">{starter.label}</span>
                </button>
              {/each}
            </div>
          </div>
        {:else}
          {#each turns as turn, i (i)}
            <article class="flex gap-2.5 {turn.role === 'user' ? 'flex-row-reverse' : ''}">
              <div
                class="flex size-8 shrink-0 items-center justify-center rounded-full {turn.role ===
                'user'
                  ? 'bg-brand-500/15 text-brand-500'
                  : 'bg-surface-3 text-text-muted'}"
              >
                <span class="material-symbols-outlined text-[18px]">
                  {turn.role === 'user' ? 'person' : 'smart_toy'}
                </span>
              </div>
              <div
                class="flex min-w-0 max-w-[88%] flex-col gap-1.5 sm:max-w-[80%] {turn.role ===
                'user'
                  ? 'items-end'
                  : 'items-start'}"
              >
                <div
                  class="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[11px] text-text-subtle {turn.role ===
                  'user'
                    ? 'flex-row-reverse'
                    : ''}"
                >
                  <span class="font-semibold tracking-wider text-text-muted uppercase">
                    {turn.role === 'user' ? 'You' : 'Reply'}
                  </span>
                  {#if turn.role === 'assistant' && turn.model}
                    <span class="font-code">{turn.model}</span>
                  {/if}
                  {#if turn.role === 'assistant' && turn.pending}
                    <span class="inline-flex items-center gap-1 font-semibold text-brand-500">
                      <span class="size-1.5 animate-pulse rounded-full bg-brand-500"></span>
                      streaming
                    </span>
                  {/if}
                  {#if turn.role === 'assistant' && !turn.pending && (turn.ms != null || turn.tokens != null || turn.finish)}
                    <span>
                      {turn.ms != null ? `${turn.ms}s` : ''}{turn.tokens != null
                        ? ` · ${turn.tokens} tok`
                        : ''}{turn.finish ? ` · ${turn.finish}` : ''}
                    </span>
                  {/if}
                </div>

                <div
                  class="px-4 py-3 {turn.role === 'user'
                    ? 'rounded-[10px] rounded-tr-[3px] bg-brand-500 text-white shadow-sm'
                    : 'rounded-[10px] rounded-tl-[3px] border border-border bg-surface shadow-[var(--shadow-soft)]'}"
                >
                  {#if turn.role === 'user'}
                    <p class="text-sm break-words whitespace-pre-wrap">{turn.content}</p>
                  {:else if turn.pending && !turn.content}
                    <p class="flex items-center gap-1.5 text-sm text-text-subtle">
                      <span class="size-1.5 animate-pulse rounded-full bg-brand-500"></span>
                      <span
                        class="size-1.5 animate-pulse rounded-full bg-brand-500 [animation-delay:150ms]"
                      ></span>
                      <span
                        class="size-1.5 animate-pulse rounded-full bg-brand-500 [animation-delay:300ms]"
                      ></span>
                      <span class="ml-1">Waiting for the model…</span>
                    </p>
                  {:else if replyView === 'markdown'}
                    <!-- The rendered form. `turn.html` is the sanitized parse of
                         `turn.content`, produced by the markdown renderer; it is
                         never the model's own HTML. -->
                    <div class="markdown-body text-sm break-words text-text-main">
                      {@html turn.html ?? ''}
                    </div>
                  {:else}
                    <p class="text-sm break-words whitespace-pre-wrap text-text-main">
                      {turn.content}
                    </p>
                  {/if}

                  {#if turn.reasoning}
                    <details
                      class="mt-3 border-t pt-2.5 text-xs text-text-muted {turn.role === 'user'
                        ? 'border-white/25'
                        : 'border-border'}"
                    >
                      <summary class="cursor-pointer font-semibold select-none">Reasoning</summary>
                      <p class="mt-1.5 font-code break-words whitespace-pre-wrap text-text-subtle">
                        {turn.reasoning}
                      </p>
                    </details>
                  {/if}
                </div>

                {#if turn.note && turn.note !== error}
                  <p
                    class="inline-flex items-center gap-1.5 rounded-full bg-warning/10 px-2.5 py-1 text-[11px] font-medium text-warning"
                  >
                    <span class="material-symbols-outlined text-[14px]">info</span>
                    {turn.note}
                  </p>
                {/if}
              </div>
            </article>
          {/each}
        {/if}
      </div>

      <!-- Composer -->
      <div class="border-t border-border px-3 py-3 sm:px-5 sm:py-4">
        {#if error}
          <p
            class="mb-3 flex items-start gap-2 rounded-lg bg-error/10 px-3 py-2.5 text-xs font-medium text-error"
            role="alert"
          >
            <span class="material-symbols-outlined shrink-0 text-[17px]">error</span>
            {error}
          </p>
        {/if}
        <div
          class="rounded-[10px] border border-border bg-bg transition-colors focus-within:border-brand-500"
        >
          <textarea
            bind:this={promptEl}
            bind:value={prompt}
            onkeydown={onKeydown}
            rows="3"
            aria-label="Prompt to send"
            placeholder="Ask anything…"
            class="max-h-48 min-h-[76px] w-full resize-y bg-transparent px-4 pt-3 pb-1 text-sm text-text-main outline-none placeholder:text-text-subtle"
          ></textarea>
          <div class="flex items-center gap-3 px-3 pb-2.5">
            <p class="hidden flex-1 text-[11px] text-text-subtle sm:block">
              <span class="font-semibold text-text-muted">Enter</span> to send ·
              <span class="font-semibold text-text-muted">Shift + Enter</span> for a new line
            </p>
            <p class="flex-1 text-[11px] text-text-subtle sm:hidden">
              {modelId.trim() ? modelId.trim() : 'Pick a model first'}
            </p>
            {#if streaming}
              <Button variant="danger" size="sm" onclick={stop} icon="stop">Stop</Button>
            {:else}
              <Button
                variant="primary"
                size="sm"
                onclick={() => void send()}
                disabled={!modelId.trim() || !prompt.trim()}
                icon="send"
              >
                Send
              </Button>
            {/if}
          </div>
        </div>
      </div>
    </section>
  </div>

  <ModelPickerModal
    isOpen={showModelPicker}
    target="playground"
    {connections}
    {combos}
    {providerNodes}
    addedModelValues={modelId ? [modelId] : []}
    onSelect={(val) => {
      modelId = val
      showModelPicker = false
    }}
    onDeselect={() => {
      modelId = ''
      showModelPicker = false
    }}
    onClose={() => (showModelPicker = false)}
  />
</div>
