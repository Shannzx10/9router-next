<script lang="ts">
  import { onMount } from 'svelte'
  import { copyToClipboard } from '../../lib/clipboard'
  import ConfirmModal from '../../lib/ui/ConfirmModal.svelte'
  import LoadingBlock from '../../lib/ui/LoadingBlock.svelte'
  import RibbonLoader from '../../lib/ui/RibbonLoader.svelte'
  import PiModelsEditor from './PiModelsEditor.svelte'
  import {
    api,
    type APIKey,
    type CliToolSettingsApplyPayload,
  } from '../../api/client'

  interface Props {
    toolId: string
    toolName: string
    apiKeys?: APIKey[]
    installed?: boolean
    has9Router?: boolean
    envVars?: Record<string, string>
    instructions?: string[]
    onStatusChange?: () => void
  }

  let {
    toolId,
    toolName,
    apiKeys = [],
    installed = false,
    has9Router = false,
    envVars,
    instructions = [],
    onStatusChange,
  }: Props = $props()

  // State
  let loading = $state(true)
  let applying = $state(false)
  let resetting = $state(false)
  let message = $state<{ type: 'success' | 'error'; text: string } | null>(null)
  let activeTab = $state<'form' | 'manual'>('form')
  let copiedSnippetId = $state<string | null>(null)
  let resetConfirmOpen = $state(false)

  // Form values
  let baseUrl = $state('')
  let selectedApiKey = $state('')
  let customApiKey = $state('')
  let hasStoredApiKey = $state(false)
  let model = $state('')
  let piModels = $state<any[]>([])
  let piInitialEntries = $state<any[]>([])
  // Claude Code specific
  let tierSonnet = $state('')
  let tierOpus = $state('')
  let tierHaiku = $state('')
  let tierFable = $state('')
  let autoCompactWindow = $state('default')
  let customCompactWindow = $state('')

  // Files info & available models
  let targetFiles = $state<Array<{ path: string; format: string; purpose: string }>>([])
  let availableModels = $state<string[]>([])

  // SSR origin fallback
  let localOrigin = $state(typeof window !== 'undefined' ? window.location.origin : 'http://localhost:20130')

  onMount(() => {
    if (typeof window !== 'undefined') {
      localOrigin = window.location.origin
    }
    loadData()
  })

  let effectiveApiKey = $derived(
    selectedApiKey === '__custom__'
      ? customApiKey.trim()
      : selectedApiKey.trim()
  )

  let manualApiKey = $derived(
    effectiveApiKey || (hasStoredApiKey ? 'stored-token' : apiKeys[0]?.key || 'your-9router-api-key')
  )

  async function loadData() {
    loading = true
    message = null
    try {
      // 1. Fetch available combos and custom models for auto-suggest
      const [combosRes, modelsRes, settingsRes] = await Promise.allSettled([
        api.getCombos(),
        api.getCustomModels(),
        api.getCliToolSettings(toolId),
      ])

      const modelList = new Set<string>()
      if (combosRes.status === 'fulfilled' && Array.isArray(combosRes.value)) {
        for (const c of combosRes.value) {
          if (c.name) modelList.add(c.name)
          if (c.id && c.id !== c.name) modelList.add(c.id)
        }
      }
      if (modelsRes.status === 'fulfilled' && modelsRes.value?.models) {
        for (const m of modelsRes.value.models) {
          if (m.id) modelList.add(m.id)
        }
      }
      // Add common default aliases
      if (toolId === 'claude') {
        modelList.add('sonnet')
        modelList.add('opus')
        modelList.add('haiku')
        modelList.add('claude-sonnet-5-5[1m]')
        modelList.add('claude-opus-5-5[1m]')
        modelList.add('claude-haiku-5-5')
      }
      availableModels = Array.from(modelList)

      // 2. Populate from current settings
      if (settingsRes.status === 'fulfilled') {
        const data = settingsRes.value
        targetFiles = data.files || []

        const cfg = data.currentConfig || {}
        baseUrl = cfg.baseUrl || localOrigin
        hasStoredApiKey = !!cfg.hasApiKey
        if (cfg.hasApiKey) {
          selectedApiKey = ''
          customApiKey = ''
        } else if (cfg.apiKey) {
          // If the key matches an existing api key, select it, otherwise set custom
          const match = apiKeys.find((k) => k.key === cfg.apiKey)
          if (match) {
            selectedApiKey = match.key
          } else {
            selectedApiKey = '__custom__'
            customApiKey = cfg.apiKey
          }
        } else if (apiKeys[0]?.key) {
          selectedApiKey = apiKeys[0].key
        }

        model = cfg.model || ''
        if (toolId === 'pi') {
          const prov = (cfg as any)?.providers?.['9router'] || {}
          piInitialEntries = Array.isArray(prov?.models) ? prov.models : []
        }
        if (cfg.tiers) {
          tierSonnet = cfg.tiers.sonnet || ''
          tierOpus = cfg.tiers.opus || ''
          tierHaiku = cfg.tiers.haiku || ''
          tierFable = cfg.tiers.fable || ''
        }

        if (cfg.autoCompactWindow) {
          const raw = String(cfg.autoCompactWindow).trim()
          if (['100000', '150000', '180000', '200000', '330000'].includes(raw)) {
            autoCompactWindow = raw
          } else {
            autoCompactWindow = 'custom'
            customCompactWindow = raw
          }
        } else {
          autoCompactWindow = 'default'
        }
      } else {
        baseUrl = localOrigin
        if (apiKeys[0]?.key) {
          selectedApiKey = apiKeys[0].key
        }
      }
    } catch (err: any) {
      console.warn('Failed to load tool settings:', err)
    } finally {
      loading = false
    }
  }

  async function handleApply() {
    message = null
    const url = baseUrl.trim() || localOrigin
    if (!url) {
      message = { type: 'error', text: 'Base URL is required' }
      return
    }

    applying = true
    try {
      const payload: CliToolSettingsApplyPayload = {
        baseUrl: url,
        model: model.trim(),
      }
      if (toolId === 'pi' && piModels.length > 0) {
        payload.models = piModels
      }
      if (effectiveApiKey) {
        payload.apiKey = effectiveApiKey
      }

      if (toolId === 'claude') {
        const tiers: Record<string, string> = {}
        if (tierSonnet.trim()) tiers.sonnet = tierSonnet.trim()
        if (tierOpus.trim()) tiers.opus = tierOpus.trim()
        if (tierHaiku.trim()) tiers.haiku = tierHaiku.trim()
        if (tierFable.trim()) tiers.fable = tierFable.trim()
        if (Object.keys(tiers).length > 0) {
          payload.tiers = tiers
        }

        if (autoCompactWindow !== 'default') {
          payload.autoCompactWindow =
            autoCompactWindow === 'custom' ? customCompactWindow.trim() : autoCompactWindow
        }
      }

      const res = await api.applyCliToolSettings(toolId, payload)
      if (res.success) {
        if (payload.apiKey) {
          hasStoredApiKey = true
          selectedApiKey = ''
          customApiKey = ''
        }
        const backupNote =
          res.backups && res.backups.length > 0
            ? ` (Backup saved: ${res.backups[0].split('/').pop()})`
            : ''
        message = {
          type: 'success',
          text: `Settings successfully applied to ${toolName} config!${backupNote}`,
        }
        if (onStatusChange) onStatusChange()
      } else {
        message = { type: 'error', text: res.message || 'Failed to apply settings' }
      }
    } catch (err: any) {
      message = { type: 'error', text: err?.message || 'Error applying settings' }
    } finally {
      applying = false
    }
  }

  async function handleReset() {
    resetConfirmOpen = false
    resetting = true
    message = null
    try {
      const url = baseUrl.trim() || localOrigin
      const res = await api.resetCliToolSettings(toolId, url)
      if (res.success) {
        message = {
          type: 'success',
          text: `${toolName} configuration has been reset.`,
        }
        hasStoredApiKey = false
        selectedApiKey = apiKeys[0]?.key || ''
        customApiKey = ''
        model = ''
        tierSonnet = ''
        tierOpus = ''
        tierHaiku = ''
        tierFable = ''
        autoCompactWindow = 'default'
        customCompactWindow = ''
        if (onStatusChange) onStatusChange()
      } else {
        message = { type: 'error', text: res.message || 'Failed to reset settings' }
      }
    } catch (err: any) {
      message = { type: 'error', text: err?.message || 'Error resetting settings' }
    } finally {
      resetting = false
    }
  }

  function copyText(text: string, id: string) {
    copyToClipboard(text)
    copiedSnippetId = id
    setTimeout(() => {
      if (copiedSnippetId === id) copiedSnippetId = null
    }, 2000)
  }
</script>

<datalist id="cli-tool-models-datalist">
  {#each availableModels as m}
    <option value={m}></option>
  {/each}
</datalist>

<div class="space-y-3.5">
  <!-- Tabs: direct config vs manual setup. The target file rides along on the
       right so the operator knows which file the editor writes before saving. -->
  <div class="flex flex-wrap items-center justify-between gap-2">
    <div class="flex items-center gap-1 rounded-lg border border-border-subtle bg-surface-2 p-1" role="tablist" aria-label="Configuration mode">
      <button
        type="button"
        role="tab"
        aria-selected={activeTab === 'form'}
        onclick={() => (activeTab = 'form')}
        class="inline-flex h-7 items-center gap-1.5 rounded-md px-2.5 text-[11px] font-medium transition-colors {activeTab === 'form'
          ? 'bg-surface text-text-main shadow-sm'
          : 'text-text-muted hover:text-text-main'}"
      >
        <span class="material-symbols-outlined text-[15px]" aria-hidden="true">build</span>
        Configuration editor
      </button>
      <button
        type="button"
        role="tab"
        aria-selected={activeTab === 'manual'}
        onclick={() => (activeTab = 'manual')}
        class="inline-flex h-7 items-center gap-1.5 rounded-md px-2.5 text-[11px] font-medium transition-colors {activeTab === 'manual'
          ? 'bg-surface text-text-main shadow-sm'
          : 'text-text-muted hover:text-text-main'}"
      >
        <span class="material-symbols-outlined text-[15px]" aria-hidden="true">terminal</span>
        Manual setup
      </button>
    </div>

    {#if targetFiles.length > 0}
      <span class="hidden max-w-[240px] items-center gap-1 font-mono text-[10px] text-text-subtle sm:inline-flex" title={targetFiles[0].path}>
        <span class="material-symbols-outlined text-[13px] shrink-0" aria-hidden="true">description</span>
        <span class="truncate">{targetFiles[0].path.split('/').slice(-2).join('/')}</span>
      </span>
    {/if}
  </div>

  <!-- Notification Banner -->
  {#if message}
    <div
      class="flex items-start justify-between gap-2 rounded-lg border px-3 py-2 text-[11px] {message.type === 'success'
        ? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-400'
        : 'border-rose-500/30 bg-rose-500/10 text-rose-400'}"
    >
      <div class="flex min-w-0 items-start gap-1.5">
        <span class="material-symbols-outlined text-[15px] shrink-0" aria-hidden="true">
          {message.type === 'success' ? 'check_circle' : 'error'}
        </span>
        <span class="break-words">{message.text}</span>
      </div>
      <button
        type="button"
        onclick={() => (message = null)}
        class="flex size-5 shrink-0 items-center justify-center rounded text-current opacity-70 transition-opacity hover:opacity-100"
        aria-label="Dismiss message"
      >
        <span class="material-symbols-outlined text-[14px]" aria-hidden="true">close</span>
      </button>
    </div>
  {/if}

  {#if loading}
    <LoadingBlock label="Loading local client configuration…" />
  {:else if activeTab === 'form'}
    <!-- CONFIGURATION FORM -->
    <div class="space-y-4">
      <!-- Target Config File Indicator -->
      {#if targetFiles.length > 0}
        <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border-subtle bg-surface-2/40 px-3 py-2">
          <div class="flex min-w-0 items-center gap-1.5 text-text-muted">
            <span class="material-symbols-outlined text-[15px] text-brand-500 shrink-0" aria-hidden="true">description</span>
            <span class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Config file</span>
            <span class="truncate font-mono text-[10px] text-text-subtle" title={targetFiles[0].path}>
              {targetFiles[0].path}
            </span>
          </div>
          <div class="flex shrink-0 items-center gap-1.5">
            <span class="rounded-full border px-2 py-0.5 text-[10px] font-medium {has9Router ? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-400' : installed ? 'border-amber-500/30 bg-amber-500/10 text-amber-400' : 'border-border bg-surface-2 text-text-subtle'}">
              {has9Router ? 'Connected' : installed ? 'Not configured' : 'Not installed'}
            </span>
            <span class="rounded-full border border-border bg-surface px-1.5 py-0.5 font-mono text-[10px] uppercase text-text-subtle">
              {targetFiles[0].format}
            </span>
          </div>
        </div>
      {/if}

      <!-- Base URL & API Key -->
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
        <div class="space-y-1">
          <label for="cli-base-url" class="block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Gateway base URL</label>
          <input
            id="cli-base-url"
            type="text"
            bind:value={baseUrl}
            placeholder={localOrigin}
            class="h-8 w-full rounded-lg border border-border bg-surface-2 px-2.5 font-mono text-[11px] text-text-main focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
          />
        </div>

        <div class="space-y-1">
          <label for="cli-api-key" class="block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">9Router API key</label>
          {#if apiKeys.length > 0}
            <div class="flex gap-1.5">
              <select
                bind:value={selectedApiKey}
                class="h-8 w-full rounded-lg border border-border bg-surface-2 px-2.5 font-mono text-[11px] text-text-main focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
              >
                {#if hasStoredApiKey}
                  <option value="">(Keep saved token)</option>
                {/if}
                {#each apiKeys as k}
                  <option value={k.key}>
                    {k.name || 'Key'} ({k.key.slice(0, 10)}...)
                  </option>
                {/each}
                <option value="__custom__">Custom key...</option>
              </select>
            </div>
            {#if selectedApiKey === '__custom__' || (!hasStoredApiKey && !selectedApiKey)}
              <input
                type="password"
                bind:value={customApiKey}
                placeholder="sk-9router-..."
                class="mt-1.5 h-8 w-full rounded-lg border border-border bg-surface-2 px-2.5 font-mono text-[11px] text-text-main focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
              />
            {/if}
          {:else}
            {#if hasStoredApiKey}
              <div class="text-[11px] text-text-muted mb-1">Current token is saved in client config. Enter a new key to replace:</div>
            {/if}
            <input
              type="password"
              bind:value={customApiKey}
              placeholder={hasStoredApiKey ? "Leave empty to keep saved token..." : "sk-9router-..."}
              class="h-8 w-full rounded-lg border border-border bg-surface-2 px-2.5 font-mono text-[11px] text-text-main focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
            />
          {/if}
        </div>
      </div>

      <!-- CLAUDE CODE SPECIFIC SECTION -->
      {#if toolId === 'claude'}
        <div class="space-y-3 rounded-lg border border-border bg-surface-2/40 p-3">
          <div class="flex flex-wrap items-center justify-between gap-2 border-b border-border-subtle pb-2">
            <div class="flex items-center gap-2">
              <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-brand-500/10 text-brand-500">
                <span class="material-symbols-outlined text-[14px] leading-none" aria-hidden="true">auto_awesome</span>
              </span>
              <span class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Claude Code model tiers</span>
            </div>
            <span class="font-mono text-[10px] text-text-subtle">~/.claude/settings.json</span>
          </div>

          <!-- Primary Default Model -->
          <div class="space-y-1">
            <div class="flex items-center justify-between gap-2">
              <label for="cli-default-model" class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Default model</label>
              <span class="font-mono text-[10px] text-text-subtle">"model"</span>
            </div>
            <input
              type="text"
              list="cli-tool-models-datalist"
              id="cli-default-model"
              bind:value={model}
              placeholder="e.g. sonnet, opus, or custom combo/model ID"
              class="h-8 w-full rounded-lg border border-border bg-surface px-2.5 font-mono text-[11px] text-text-main focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
            />
          </div>

          <!-- Sonnet Tier -->
          <div class="space-y-1">
            <div class="flex items-center justify-between gap-2">
              <label for="cli-tier-sonnet" class="flex items-center gap-1.5 text-[10px] font-semibold uppercase tracking-wider text-text-subtle">
                <span class="size-1.5 rounded-full bg-amber-500"></span>
                Sonnet tier
              </label>
              <span class="font-mono text-[10px] text-text-subtle">ANTHROPIC_DEFAULT_SONNET_MODEL</span>
            </div>
            <input
              id="cli-tier-sonnet"
              type="text"
              list="cli-tool-models-datalist"
              bind:value={tierSonnet}
              placeholder="e.g. claude-sonnet-5-5[1m], sonnet, or oc/deepseek-v4.1-flash-free"
              class="h-8 w-full rounded-lg border border-border bg-surface px-2.5 font-mono text-[11px] text-text-main focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
            />
          </div>

          <!-- Opus Tier -->
          <div class="space-y-1">
            <div class="flex items-center justify-between gap-2">
              <label for="cli-tier-opus" class="flex items-center gap-1.5 text-[10px] font-semibold uppercase tracking-wider text-text-subtle">
                <span class="size-1.5 rounded-full bg-purple-500"></span>
                Opus tier
              </label>
              <span class="font-mono text-[10px] text-text-subtle">ANTHROPIC_DEFAULT_OPUS_MODEL</span>
            </div>
            <input
              id="cli-tier-opus"
              type="text"
              list="cli-tool-models-datalist"
              bind:value={tierOpus}
              placeholder="e.g. claude-opus-5-5[1m], opus, or combo-opus"
              class="h-8 w-full rounded-lg border border-border bg-surface px-2.5 font-mono text-[11px] text-text-main focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
            />
          </div>

          <!-- Haiku Tier -->
          <div class="space-y-1">
            <div class="flex items-center justify-between gap-2">
              <label for="cli-tier-haiku" class="flex items-center gap-1.5 text-[10px] font-semibold uppercase tracking-wider text-text-subtle">
                <span class="size-1.5 rounded-full bg-teal-500"></span>
                Haiku tier
              </label>
              <span class="font-mono text-[10px] text-text-subtle">ANTHROPIC_DEFAULT_HAIKU_MODEL</span>
            </div>
            <input
              id="cli-tier-haiku"
              type="text"
              list="cli-tool-models-datalist"
              bind:value={tierHaiku}
              placeholder="e.g. claude-haiku-5-5, haiku, or oc/deepseek-v4.1-flash-free"
              class="h-8 w-full rounded-lg border border-border bg-surface px-2.5 font-mono text-[11px] text-text-main focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
            />
          </div>

          <!-- Auto-Compact Window Setting -->
          <div class="space-y-1.5 border-t border-border-subtle pt-2">
            <div class="flex flex-col justify-between gap-2 sm:flex-row sm:items-center">
              <div>
                <span class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Auto-compact window</span>
                <p class="text-[10px] text-text-muted">Compact the context before it hits the token limit (330k DeepSeek, 200k Claude).</p>
              </div>
              <div class="flex shrink-0 items-center gap-0.5 rounded-lg border border-border bg-surface p-0.5" role="group" aria-label="Auto-compact window">
                {#each ['default', '100000', '180000', '200000', '330000', 'custom'] as opt}
                  <button
                    type="button"
                    aria-pressed={autoCompactWindow === opt}
                    class="h-6 rounded-md px-1.5 text-[10px] font-medium transition-colors {autoCompactWindow === opt
                      ? 'bg-brand-500 text-white'
                      : 'text-text-muted hover:text-text-main'}"
                    onclick={() => (autoCompactWindow = opt)}
                  >
                    {opt === 'default'
                      ? 'Default'
                      : opt === '100000'
                        ? '100k'
                        : opt === '180000'
                          ? '180k'
                          : opt === '200000'
                            ? '200k'
                            : opt === '330000'
                              ? '330k'
                              : 'Custom'}
                  </button>
                {/each}
              </div>
            </div>

            {#if autoCompactWindow === 'custom'}
              <div class="flex items-center gap-2 mt-1">
                <input
                  type="number"
                  bind:value={customCompactWindow}
                  placeholder="330000"
                  class="h-8 w-48 rounded-lg border border-border bg-surface px-2.5 font-mono text-[11px] text-text-main focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
                />
                <span class="text-xs text-text-muted">tokens</span>
              </div>
            {/if}
          </div>
        </div>
      {:else}
        <!-- GENERIC CLI TOOLS MODEL SELECTOR (Codex, OpenCode, Droid, Cline, Pi, OMP...) -->
        <div class="space-y-2 rounded-lg border border-border bg-surface-2/40 p-3">
          <div class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2">
              <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-brand-500/10 text-brand-500">
                <span class="material-symbols-outlined text-[14px] leading-none" aria-hidden="true">memory</span>
              </span>
              <label for="cli-model" class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Default model</label>
            </div>
            <span class="font-mono text-[10px] text-text-subtle">
              {toolId === 'codex' ? 'config.toml' : 'settings file'}
            </span>
          </div>
          <input
            id="cli-model"
            type="text"
            list="cli-tool-models-datalist"
            bind:value={model}
            placeholder="e.g. codex-combo, gemini-2.5-pro, or gpt-4.5"
            class="h-8 w-full rounded-lg border border-border bg-surface px-2.5 font-mono text-[11px] text-text-main focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
          />
          <p class="text-[10px] text-text-muted">
            Select a combo or model ID configured in 9Router. Writes to the client's official config file.
          </p>
        </div>

        {#if toolId === 'pi'}
          <div class="space-y-2 rounded-lg border border-border bg-surface-2/40 p-3">
            <span class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Pi models</span>
            <PiModelsEditor initialEntries={piInitialEntries} onChange={(m) => (piModels = m)} />
          </div>
        {/if}
      {/if}

      <!-- Action Buttons -->
      <div class="flex flex-col sm:flex-row items-center justify-between gap-3 pt-2">
        <button
          type="button"
          onclick={() => (resetConfirmOpen = true)}
          disabled={resetting || applying}
          class="inline-flex h-9 w-full items-center justify-center gap-1.5 rounded-lg border border-rose-500/30 bg-rose-500/10 px-3 text-[11px] font-semibold text-rose-400 transition-colors hover:bg-rose-500/20 disabled:opacity-50 sm:w-auto"
        >
          {#if resetting}
            <RibbonLoader class="h-4 w-4 shrink-0" />
            <span>Resetting…</span>
          {:else}
            <span class="material-symbols-outlined text-[15px]" aria-hidden="true">link_off</span>
            <span>Disconnect / reset</span>
          {/if}
        </button>

        <button
          type="button"
          onclick={handleApply}
          disabled={applying || resetting}
          class="inline-flex h-9 w-full items-center justify-center gap-1.5 rounded-lg bg-brand-500 px-4 text-[11px] font-semibold text-white shadow-sm transition-colors hover:bg-brand-600 disabled:opacity-50 sm:w-auto"
        >
          {#if applying}
            <RibbonLoader class="h-4 w-4 shrink-0" />
            <span>Writing config…</span>
          {:else}
            <span class="material-symbols-outlined text-[15px]" aria-hidden="true">save</span>
            <span>Save &amp; apply</span>
          {/if}
        </button>
      </div>
    </div>
  {:else}
    <!-- MANUAL SHELL SETUP TAB -->
    <div class="space-y-3">
      {#if envVars}
        <div class="overflow-hidden rounded-lg border border-border">
          <div class="flex items-center justify-between gap-2 border-b border-border-subtle bg-surface-2/40 px-3 py-2">
            <span class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Environment variables</span>
            <button
              type="button"
              onclick={() => {
                const lines = Object.entries(envVars || {})
                  .map(([k, v]) => `export ${k}="${k.includes('KEY') || k.includes('TOKEN') ? manualApiKey : v}"`)
                  .join('\n')
                copyText(lines, 'all-env')
              }}
              class="inline-flex h-6 items-center gap-1 rounded-md border border-border bg-surface px-2 text-[10px] font-medium text-text-muted transition-colors hover:text-text-main"
            >
              <span class="material-symbols-outlined text-[13px]" aria-hidden="true">
                {copiedSnippetId === 'all-env' ? 'check' : 'content_copy'}
              </span>
              {copiedSnippetId === 'all-env' ? 'Copied' : 'Copy all'}
            </button>
          </div>

          <div class="space-y-1 bg-surface px-3 py-2.5 font-mono text-[11px] leading-relaxed text-text-main select-all">
            {#each Object.entries(envVars) as [key, val]}
              <div class="flex items-center justify-between gap-2">
                <span class="min-w-0 break-all text-text-muted">export {key}="<span class="text-brand-400">{key.includes('KEY') || key.includes('TOKEN') ? manualApiKey : val}</span>"</span>
                <button
                  type="button"
                  onclick={() => copyText(`export ${key}="${key.includes('KEY') || key.includes('TOKEN') ? manualApiKey : val}"`, key)}
                  class="flex size-6 shrink-0 items-center justify-center rounded text-text-subtle transition-colors hover:bg-surface-2 hover:text-text-main"
                  title="Copy this variable"
                  aria-label="Copy {key}"
                >
                  <span class="material-symbols-outlined text-[13px]">
                    {copiedSnippetId === key ? 'check' : 'content_copy'}
                  </span>
                </button>
              </div>
            {/each}
          </div>
        </div>
      {/if}

      {#if instructions && instructions.length > 0}
        <div class="space-y-1.5">
          <h3 class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Setup steps</h3>
          {#each instructions as step, idx}
            <div class="flex items-start gap-2 rounded-lg border border-border-subtle bg-surface-2/30 px-2.5 py-2">
              <span class="mt-0.5 flex size-4 shrink-0 items-center justify-center rounded-full bg-brand-500/10 text-[9px] font-bold text-brand-500">
                {idx + 1}
              </span>
              <span class="min-w-0 flex-1 whitespace-pre-wrap break-words text-[11px] leading-relaxed text-text-muted select-text">
                {step}
              </span>
            </div>
          {/each}
        </div>
      {/if}
    </div>
  {/if}
</div>

<ConfirmModal
  isOpen={resetConfirmOpen}
  title="Disconnect tool"
  message={`Disconnect 9Router and reset ${toolName} settings? The client config returns to its default endpoint.`}
  confirmText="Disconnect"
  loading={resetting}
  onClose={() => (resetConfirmOpen = false)}
  onConfirm={handleReset}
/>
