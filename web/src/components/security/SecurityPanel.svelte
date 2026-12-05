<script lang="ts">
  import { api, type GuardrailLog, type GuardrailPolicy, type VaultStatus } from '../../api/client'
  import Button from '../../lib/ui/Button.svelte'
  import ConfirmModal from '../../lib/ui/ConfirmModal.svelte'
  import LoadingBlock from '../../lib/ui/LoadingBlock.svelte'
  import Modal from '../../lib/ui/Modal.svelte'
  import RibbonLoader from '../../lib/ui/RibbonLoader.svelte'
  import Toggle from '../../lib/ui/Toggle.svelte'
  import { Plus, Trash2 } from 'lucide-svelte'

  type BadgeTone = 'default' | 'neutral' | 'primary' | 'success' | 'warning' | 'danger' | 'error' | 'info' | 'outline'

  const SCOPES = [
    { id: 'global', label: 'Global', hint: 'Applies to every request' },
    { id: 'provider', label: 'Provider', hint: 'One provider, e.g. openai' },
    { id: 'model', label: 'Model', hint: 'One model id, e.g. gpt-4o-mini' },
    { id: 'chain', label: 'Chain', hint: 'One combo / chain' },
    { id: 'apikey', label: 'API key', hint: 'One client key' }
  ] as const

  const DETECTORS = [
    { id: 'pii', label: 'PII', hint: 'Email, IP, NIK, cards, IBAN' },
    { id: 'secrets', label: 'Secrets', hint: 'API keys, bearer tokens, credentials' },
    { id: 'injection', label: 'Prompt injection', hint: 'Override and exfiltration attempts' },
    { id: 'custom', label: 'Custom pattern', hint: 'User-defined regular expressions' }
  ] as const

  const ACTIONS = [
    { id: 'allow', label: 'Allow', hint: 'Detect but never act' },
    { id: 'log_only', label: 'Log only', hint: 'Record the decision (default)' },
    { id: 'warn', label: 'Warn', hint: 'Record and warn' },
    { id: 'mask', label: 'Mask', hint: 'Redact matches before dispatch' },
    { id: 'block', label: 'Block', hint: 'Reject the request with 400' }
  ] as const

  let vault = $state<VaultStatus | null>(null)
  let policies = $state<GuardrailPolicy[]>([])
  let logs = $state<GuardrailLog[]>([])
  let isLoading = $state(false)
  let error = $state<string | null>(null)
  let notice = $state<string | null>(null)

  // Mirrors settings.guardrailsEnabled. Default true: a policy row is an
  // explicit decision, so an unwritten setting must not read as "off".
  let guardrailsEnabled = $state(true)
  let isToggling = $state(false)

  let scopeFilter = $state('all')
  let isEditorOpen = $state(false)
  let formName = $state('')
  let formScope = $state('global')
  let formScopeId = $state('')
  let formDetectors = $state<string[]>(['pii'])
  let formAction = $state('log_only')
  let isCreating = $state(false)
  let editingPolicy = $state<GuardrailPolicy | null>(null)

  let formCustomPatterns = $state<Array<{ name: string; regex: string; replacement?: string }>>([])
  let customName = $state('')
  let customRegex = $state('')
  let customReplacement = $state('')

  let rotateKey = $state('')
  let isRotating = $state(false)
  let pendingDelete = $state<GuardrailPolicy | null>(null)
  let isRotateConfirmOpen = $state(false)

  let visiblePolicies = $derived(
    scopeFilter === 'all' ? policies : policies.filter((p) => p.scope === scopeFilter)
  )
  // Scope tabs carry their own count, so an operator sees which scopes actually
  // have a rule before switching to them.
  let scopeTabs = $derived([
    { id: 'all', label: 'All scopes', count: policies.length },
    ...SCOPES.map((s) => ({
      id: s.id as string,
      label: s.label,
      count: policies.filter((p) => p.scope === s.id).length,
    })),
  ])
  let formActionHint = $derived(ACTIONS.find((a) => a.id === formAction)?.hint ?? '')
  let formScopeHint = $derived(SCOPES.find((s) => s.id === formScope)?.hint ?? '')

  async function load() {
    isLoading = true
    error = null
    try {
      const [vaultRes, logRes, settingsRes] = await Promise.all([
        api.getVaultStatus(),
        api.getGuardrailLogs(50),
        api.getSettings()
      ])
      // Every scope is listed, because a policy scoped to one provider or one
      // key lives under its own scope id and is invisible to a scope-wide read.
      const groups = await Promise.all(SCOPES.map((s) => api.getGuardrailPolicies(s.id)))
      vault = vaultRes
      logs = logRes ?? []
      policies = groups
        .flatMap((group) => group ?? [])
        .sort((a, b) => scopeRank(a.scope) - scopeRank(b.scope) || a.name.localeCompare(b.name))
      const raw = (settingsRes as Record<string, unknown> | undefined)?.guardrailsEnabled
      guardrailsEnabled = typeof raw === 'boolean' ? raw : true
    } catch (err) {
      error = err instanceof Error ? err.message : String(err)
    } finally {
      isLoading = false
    }
  }

  $effect(() => {
    load()
  })

  function scopeRank(scope: string): number {
    const idx = SCOPES.findIndex((s) => s.id === scope)
    return idx === -1 ? SCOPES.length : idx
  }

  // The kill-switch is the escape hatch for a false positive that is blocking
  // real traffic. It has to stop enforcement without deleting the policy,
  // because deleting the policy also deletes the audit trail that explains why
  // it was turned on in the first place.
  async function toggleGuardrails(next: boolean) {
    isToggling = true
    error = null
    try {
      await api.updateSettings({ guardrailsEnabled: next })
      guardrailsEnabled = next
      notice = next ? 'Guardrails are enforcing.' : 'Guardrails paused — policies kept.'
    } catch (err) {
      error = err instanceof Error ? err.message : String(err)
    } finally {
      isToggling = false
    }
  }

  function openEditor(policy: GuardrailPolicy | null = null) {
    if (policy) {
      const cfg = parseConfig(policy.config)
      editingPolicy = policy
      formName = policy.name
      formScope = policy.scope
      formScopeId = policy.scopeId
      formDetectors = cfg.detectors
      formAction = cfg.action
      formCustomPatterns = cfg.customPatterns.map((p) => ({ ...p }))
    } else {
      editingPolicy = null
      formName = ''
      formScope = scopeFilter === 'all' ? 'global' : scopeFilter
      formScopeId = ''
      formDetectors = ['pii']
      formAction = 'log_only'
      formCustomPatterns = []
    }
    customName = ''
    customRegex = ''
    customReplacement = ''
    error = null
    notice = null
    isEditorOpen = true
  }

  function toggleFormDetector(id: string) {
    formDetectors = formDetectors.includes(id)
      ? formDetectors.filter((d) => d !== id)
      : [...formDetectors, id]
  }

  function addCustomPattern() {
    if (!customRegex.trim()) {
      error = 'Regex pattern is required'
      return
    }
    formCustomPatterns = [
      ...formCustomPatterns,
      {
        name: customName.trim() || 'custom',
        regex: customRegex.trim(),
        replacement: customReplacement.trim() || undefined
      }
    ]
    customName = ''
    customRegex = ''
    customReplacement = ''
    error = null
  }

  function removeCustomPattern(index: number) {
    formCustomPatterns = formCustomPatterns.filter((_, i) => i !== index)
  }

  async function savePolicy() {
    error = null
    notice = null
    if (!formName.trim()) {
      error = 'A policy needs a name'
      return
    }
    if (formScope !== 'global' && !formScopeId.trim()) {
      error = `A ${formScope}-scoped policy needs the ${formScope} it applies to`
      return
    }
    if (formDetectors.length === 0) {
      error = 'Select at least one detector'
      return
    }
    if (formDetectors.includes('custom') && formCustomPatterns.length === 0 && customRegex.trim() !== '') {
      addCustomPattern()
    }
    if (formDetectors.includes('custom') && formCustomPatterns.length === 0) {
      error = 'Custom pattern detector requires at least one pattern'
      return
    }
    try {
      isCreating = true
      const config: Record<string, unknown> = {
        detectors: formDetectors,
        action: formAction
      }
      if (formDetectors.includes('custom') && formCustomPatterns.length > 0) {
        config.customPatterns = formCustomPatterns
      }
      if (editingPolicy) {
        await api.updateGuardrailPolicy(editingPolicy.id, {
          name: formName.trim(),
          scope: formScope,
          scopeId: formScope === 'global' ? '' : formScopeId.trim(),
          enabled: editingPolicy.enabled,
          config: JSON.stringify(config)
        })
        notice = `Updated ${formName.trim()}`
      } else {
        await api.createGuardrailPolicy({
          name: formName.trim(),
          scope: formScope,
          scopeId: formScope === 'global' ? '' : formScopeId.trim(),
          config: JSON.stringify(config)
        })
        notice = 'Policy created'
      }
      isEditorOpen = false
      await load()
    } catch (err) {
      error = err instanceof Error ? err.message : String(err)
    } finally {
      isCreating = false
    }
  }

  async function deletePolicy() {
    const policy = pendingDelete
    if (!policy) return
    error = null
    try {
      await api.deleteGuardrailPolicy(policy.id)
      pendingDelete = null
      notice = `Deleted ${policy.name}`
      await load()
    } catch (err) {
      pendingDelete = null
      error = err instanceof Error ? err.message : String(err)
    }
  }

  async function rotateMasterKey() {
    error = null
    notice = null
    if (!rotateKey.trim()) return
    try {
      isRotating = true
      const res = await api.rotateVault(rotateKey.trim())
      rotateKey = ''
      isRotateConfirmOpen = false
      if (res.failures?.length) {
        error = `${res.rewrapped} re-wrapped, ${res.failures.length} failed: ${res.failures.join(', ')}`
      } else {
        notice = `${res.rewrapped} data key(s) re-wrapped under the new master key`
      }
      await load()
    } catch (err) {
      error = err instanceof Error ? err.message : String(err)
    } finally {
      isRotating = false
    }
  }

  function parseConfig(raw: string): { detectors: string[]; action: string; customPatterns: Array<{ name: string; regex: string; replacement?: string }> } {
    try {
      const cfg = JSON.parse(raw) as { detectors?: unknown; action?: unknown; customPatterns?: unknown }
      return {
        detectors: Array.isArray(cfg.detectors) ? cfg.detectors.map(String) : [],
        action: typeof cfg.action === 'string' ? cfg.action : 'log_only',
        customPatterns: Array.isArray(cfg.customPatterns) ? cfg.customPatterns : []
      }
    } catch {
      return { detectors: [], action: 'log_only', customPatterns: [] }
    }
  }

  function actionTone(action: string): BadgeTone {
    if (action === 'block') return 'danger'
    if (action === 'mask') return 'warning'
    if (action === 'warn') return 'info'
    return 'neutral'
  }

  function detectorLabel(id: string): string {
    return DETECTORS.find((d) => d.id === id)?.label ?? id
  }

  function scopeLabel(scope: string): string {
    return SCOPES.find((s) => s.id === scope)?.label ?? scope
  }

  function formatWhen(iso: string): string {
    const date = new Date(iso)
    if (Number.isNaN(date.getTime())) return iso
    return date.toLocaleString(undefined, {
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    })
  }
</script>

<div class="flex min-w-0 flex-col gap-4">

  {#if error}
    <div class="flex items-start gap-2 rounded-[10px] border border-error/40 bg-error/10 px-3.5 py-2.5 text-[11px] text-error" role="alert">
      <span class="material-symbols-outlined text-[15px] leading-none" aria-hidden="true">error</span>
      <span class="min-w-0 break-words">{error}</span>
    </div>
  {/if}
  {#if notice}
    <div class="flex items-start gap-2 rounded-[10px] border border-success/40 bg-success/10 px-3.5 py-2.5 text-[11px] text-text-main">
      <span class="material-symbols-outlined text-[15px] leading-none text-success" aria-hidden="true">check_circle</span>
      <span class="min-w-0 break-words">{notice}</span>
    </div>
  {/if}

  <!-- Page header. Same frame as the Usage, Quota and CLI tools pages: icon
       chip, title with the live policy count, one line of context and the two
       verbs. The scope filter keeps its own row because it narrows the table
       rather than acting on the whole page. -->
  <div class="overflow-hidden rounded-[14px] border border-border bg-surface shadow-[var(--shadow-soft)]">
    <div class="flex items-start gap-3 px-4 py-3.5 sm:px-5">
      <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500">
        <span class="material-symbols-outlined text-[18px]" aria-hidden="true">shield_lock</span>
      </span>
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-center gap-2">
          <h1 class="text-sm font-semibold text-text-main">Security</h1>
          <span class="rounded-full border border-border bg-surface-2 px-2 py-0.5 text-[10px] font-semibold text-text-muted">
            {visiblePolicies.length === policies.length
              ? `${policies.length} polic${policies.length === 1 ? 'y' : 'ies'}`
              : `${visiblePolicies.length} of ${policies.length}`}
          </span>
          <span
            class="inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-[10px] font-medium {guardrailsEnabled
              ? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-400'
              : 'border-amber-500/30 bg-amber-500/10 text-amber-400'}"
          >
            <span class="size-1.5 rounded-full {guardrailsEnabled ? 'bg-emerald-400' : 'bg-amber-400'}"></span>
            {guardrailsEnabled ? 'Enforcing' : 'Paused'}
          </span>
        </div>
        <p class="mt-0.5 text-[11px] text-text-muted">
          Credential vault, guardrail policies and the audit trail — all local, no external service.
        </p>
      </div>
      <div class="flex shrink-0 items-center gap-1.5">
        <button
          type="button"
          onclick={load}
          disabled={isLoading}
          class="flex size-8 items-center justify-center rounded-lg border border-border text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main disabled:opacity-50"
          title="Reload vault status, policies and audit log"
          aria-label="Refresh security data"
        >
          {#if isLoading}
            <RibbonLoader class="h-4 w-4 shrink-0" />
          {:else}
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">refresh</span>
          {/if}
        </button>
        <button
          type="button"
          onclick={() => openEditor()}
          class="inline-flex h-8 items-center gap-1.5 rounded-lg bg-brand-500 px-2 text-xs font-semibold text-white shadow-sm transition-colors hover:bg-brand-600 sm:px-3"
          title="New policy"
          aria-label="New policy"
        >
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add</span>
          <span class="hidden sm:inline">New policy</span>
        </button>
      </div>
    </div>

    <div class="flex flex-col gap-2 border-t border-border-subtle px-4 py-2.5 sm:flex-row sm:items-center sm:justify-between sm:px-5">
      <div class="-mx-1 flex items-center gap-1 overflow-x-auto px-1 sm:mx-0 sm:px-0" role="group" aria-label="Filter policies by scope">
        {#each scopeTabs as tab (tab.id)}
          <button
            type="button"
            onclick={() => (scopeFilter = tab.id)}
            aria-pressed={scopeFilter === tab.id}
            class="flex h-7 shrink-0 items-center gap-1.5 rounded-md border px-2.5 text-[11px] font-medium transition-colors {scopeFilter === tab.id
              ? 'border-brand-500/30 bg-brand-500/10 text-brand-500'
              : 'border-transparent text-text-muted hover:bg-surface-2 hover:text-text-main'}"
          >
            {tab.label}
            <span class="text-[10px] tabular-nums text-text-subtle">{tab.count}</span>
          </button>
        {/each}
      </div>
      <span class="hidden text-[10px] text-text-subtle sm:block">Most specific match wins</span>
    </div>
  </div>

  <!-- Vault + guardrail summary. Read from the API, so it answers "is the vault
       sealed and are the policies live" without opening the panels below. -->
  <div class="grid min-w-0 grid-cols-2 gap-3 md:grid-cols-4">
    <div class="flex min-w-0 flex-col rounded-[10px] border border-border bg-surface p-3.5 shadow-[var(--shadow-soft)]">
      <div class="flex items-center justify-between gap-2">
        <span class="min-w-0 truncate text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Vault</span>
        <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-brand-500/10 text-brand-500">
          <span class="material-symbols-outlined text-[14px] leading-none" aria-hidden="true">lock</span>
        </span>
      </div>
      <span class="mt-2 truncate text-[15px] font-bold leading-tight {vault && !vault.enabled ? 'text-amber-400' : 'text-text-main'}">
        {vault ? (vault.enabled ? 'AES-256-GCM' : 'Plaintext') : '—'}
      </span>
      <span class="mt-0.5 leading-snug text-[10px] text-text-muted">Credentials at rest</span>
    </div>

    <div class="flex min-w-0 flex-col rounded-[10px] border border-border bg-surface p-3.5 shadow-[var(--shadow-soft)]">
      <div class="flex items-center justify-between gap-2">
        <span class="min-w-0 truncate text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Sealed</span>
        <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-emerald-500/10 text-emerald-400">
          <span class="material-symbols-outlined text-[14px] leading-none" aria-hidden="true">enhanced_encryption</span>
        </span>
      </div>
      <span class="mt-2 text-[22px] font-bold leading-tight text-success">{vault?.sealedCount ?? '—'}</span>
      <span class="mt-0.5 leading-snug text-[10px] text-text-muted">Credential slots encrypted</span>
    </div>

    <div class="flex min-w-0 flex-col rounded-[10px] border border-border bg-surface p-3.5 shadow-[var(--shadow-soft)]">
      <div class="flex items-center justify-between gap-2">
        <span class="min-w-0 truncate text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Plaintext</span>
        <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-amber-500/10 text-amber-400">
          <span class="material-symbols-outlined text-[14px] leading-none" aria-hidden="true">lock_open</span>
        </span>
      </div>
      <span class="mt-2 text-[22px] font-bold leading-tight {vault && vault.plaintextCount > 0 ? 'text-warning' : 'text-text-main'}">
        {vault?.plaintextCount ?? '—'}
      </span>
      <span class="mt-0.5 leading-snug text-[10px] text-text-muted">Rows awaiting sealing</span>
    </div>

    <div class="flex min-w-0 flex-col rounded-[10px] border border-border bg-surface p-3.5 shadow-[var(--shadow-soft)]">
      <div class="flex items-center justify-between gap-2">
        <span class="min-w-0 truncate text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Guardrails</span>
        <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-sky-500/10 text-sky-400">
          <span class="material-symbols-outlined text-[14px] leading-none" aria-hidden="true">shield</span>
        </span>
      </div>
      <span class="mt-2 text-[22px] font-bold leading-tight text-text-main">{policies.length}</span>
      <span class="mt-0.5 leading-snug text-[10px] text-text-muted">
        {guardrailsEnabled ? 'Policies enforcing' : 'Policies paused'}
      </span>
    </div>
  </div>

  <div class="grid grid-cols-1 gap-3 lg:grid-cols-2">
    <!-- Credential vault -->
    <section class="flex min-w-0 flex-col overflow-hidden rounded-[14px] border border-border bg-surface shadow-[var(--shadow-soft)]">
      <div class="flex items-start gap-3 border-b border-border-subtle px-3.5 py-3">
        <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500">
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">lock</span>
        </span>
        <div class="min-w-0 flex-1">
          <h2 class="text-sm font-semibold text-text-main">Credential vault</h2>
          <p class="mt-0.5 text-[11px] text-text-muted">Envelope encryption for provider secrets.</p>
        </div>
        {#if vault}
          <span
            class="shrink-0 rounded-full border px-2 py-0.5 text-[10px] font-medium {vault.enabled
              ? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-400'
              : 'border-border bg-surface-2 text-text-muted'}"
          >
            {vault.enabled ? 'Enabled' : 'Disabled'}
          </span>
        {/if}
      </div>

      <div class="flex flex-1 flex-col gap-3 bg-surface-2/30 px-3.5 py-3.5">
        {#if isLoading && !vault}
          <LoadingBlock label="Reading vault status…" size="h-12 w-12" class="py-2" />
        {:else if vault && !vault.enabled}
          <div class="flex items-start gap-2.5 rounded-lg border border-warning/25 bg-warning/5 p-3">
            <span class="material-symbols-outlined mt-0.5 text-[16px] text-warning" aria-hidden="true">warning</span>
            <p class="text-[11px] leading-relaxed text-text-muted">
              Credentials are stored in plaintext. Set
              <span class="font-mono text-text-main">ROUTER_MASTER_KEY</span>
              to a base64 32-byte value and restart the gateway to encrypt them. This is opt-in —
              nothing changes until you set it.
            </p>
          </div>
        {:else if vault}
          <div class="space-y-2.5">
            <div class="space-y-1">
              <label for="rotate-key" class="block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Rotate master key</label>
              <input
                id="rotate-key"
                type="password"
                bind:value={rotateKey}
                placeholder="base64 32-byte key"
                class="h-8 w-full rounded-lg border border-border bg-surface px-2.5 font-mono text-[11px] text-text-main placeholder:text-text-subtle focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
              />
              <p class="text-[10px] leading-relaxed text-text-subtle">
                Re-wraps every data key without re-encrypting a secret. Keep ROUTER_MASTER_KEY_PREVIOUS on the old key so this can be undone.
              </p>
            </div>
            <Button
              variant="primary"
              size="sm"
              disabled={!rotateKey.trim()}
              onclick={() => (isRotateConfirmOpen = true)}
            >
              Rotate key
            </Button>
          </div>
        {:else}
          <p class="text-[11px] text-text-muted">Vault status unavailable.</p>
        {/if}
      </div>
    </section>

    <!-- Guardrail enforcement -->
    <section class="flex min-w-0 flex-col overflow-hidden rounded-[14px] border border-border bg-surface shadow-[var(--shadow-soft)]">
      <div class="flex items-start gap-3 border-b border-border-subtle px-3.5 py-3">
        <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500">
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">shield</span>
        </span>
        <div class="min-w-0 flex-1">
          <h2 class="text-sm font-semibold text-text-main">Guardrails</h2>
          <p class="mt-0.5 text-[11px] text-text-muted">Offline detection, no external service.</p>
        </div>
        <div class="shrink-0 pt-0.5">
          <Toggle
            checked={guardrailsEnabled}
            disabled={isToggling}
            label="Enforce guardrails"
            onchange={toggleGuardrails}
          />
        </div>
      </div>

      <div class="flex flex-1 flex-col gap-2 bg-surface-2/30 px-3.5 py-3.5">
        <p class="text-[11px] leading-relaxed text-text-muted">
          {guardrailsEnabled
            ? 'Policies are scanning prompts and responses on every request.'
            : 'Policies are kept but not enforced — the escape hatch for a false positive.'}
        </p>
        <p class="text-[11px] leading-relaxed text-text-subtle">
          Policies layer from least to most specific (global → provider → model → chain → API key).
          The most specific matching policy wins; a request with no policy passes through
          unscanned.
        </p>
      </div>
    </section>
  </div>

  <!-- Policies -->
  <section class="overflow-hidden rounded-[14px] border border-border bg-surface shadow-[var(--shadow-soft)]">
    <div class="flex flex-wrap items-center gap-2 border-b border-border-subtle px-3.5 py-2.5">
      <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-brand-500/10 text-brand-500">
        <span class="material-symbols-outlined text-[14px] leading-none" aria-hidden="true">policy</span>
      </span>
      <h2 class="text-[11px] font-semibold text-text-main">Guardrail policies</h2>
      <span class="rounded-full border border-border bg-surface-2 px-1.5 py-0.5 text-[10px] font-semibold text-text-muted">
        {visiblePolicies.length}
      </span>
      <span class="ml-auto hidden text-[10px] text-text-subtle sm:block">global → provider → model → chain → API key</span>
    </div>

    {#if isLoading && policies.length === 0}
      <LoadingBlock label="Loading policies…" class="py-8" />
    {:else if visiblePolicies.length === 0}
      <div class="px-3.5 py-3.5">
        <div class="flex flex-col items-center justify-center gap-1.5 rounded-lg border border-dashed border-border px-4 py-8 text-center">
          <span class="material-symbols-outlined text-[24px] text-text-subtle" aria-hidden="true">shield_question</span>
          <p class="text-xs font-medium text-text-main">
            No policy{scopeFilter === 'all' ? '' : ` at ${scopeLabel(scopeFilter)} scope`}
          </p>
          <p class="text-[11px] text-text-muted">Traffic at this scope passes through unscanned.</p>
        </div>
      </div>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full text-left">
          <thead class="border-b border-border-subtle bg-surface-2/60 text-[10px] uppercase tracking-wider text-text-subtle">
            <tr>
              <th class="whitespace-nowrap px-3.5 py-2 font-semibold">Name</th>
              <th class="whitespace-nowrap px-3.5 py-2 font-semibold">Scope</th>
              <th class="whitespace-nowrap px-3.5 py-2 font-semibold">Detectors</th>
              <th class="whitespace-nowrap px-3.5 py-2 font-semibold">Action</th>
              <th class="hidden whitespace-nowrap px-3.5 py-2 font-semibold md:table-cell">Created</th>
              <th class="px-3.5 py-2"></th>
            </tr>
          </thead>
          <tbody>
            {#each visiblePolicies as policy (policy.id)}
              {@const cfg = parseConfig(policy.config)}
              <tr class="border-b border-border-subtle/60 align-top last:border-0">
                <td class="px-3.5 py-2.5">
                  <div class="text-[11px] font-medium text-text-main">{policy.name}</div>
                  {#if policy.scopeId}
                    <div class="mt-0.5 truncate font-mono text-[10px] text-text-subtle">{policy.scopeId}</div>
                  {/if}
                </td>
                <td class="px-3.5 py-2.5">
                  <span class="rounded border border-border bg-surface-2 px-1.5 py-0.5 text-[10px] text-text-muted">
                    {scopeLabel(policy.scope)}
                  </span>
                </td>
                <td class="px-3.5 py-2.5">
                  <div class="flex flex-wrap gap-1">
                    {#each cfg.detectors as detector (detector)}
                      <span class="rounded border border-brand-500/25 bg-brand-500/10 px-1.5 py-0.5 text-[10px] text-brand-500">
                        {detectorLabel(detector)}
                      </span>
                    {/each}
                  </div>
                </td>
                <td class="px-3.5 py-2.5">
                  <span
                    class="rounded border px-1.5 py-0.5 font-mono text-[10px] {cfg.action === 'block'
                      ? 'border-rose-500/30 bg-rose-500/10 text-rose-400'
                      : cfg.action === 'mask'
                        ? 'border-amber-500/30 bg-amber-500/10 text-amber-400'
                        : cfg.action === 'warn'
                          ? 'border-sky-500/30 bg-sky-500/10 text-sky-400'
                          : 'border-border bg-surface-2 text-text-muted'}"
                  >
                    {cfg.action}
                  </span>
                </td>
                <td class="hidden whitespace-nowrap px-3.5 py-2.5 font-mono text-[10px] text-text-subtle md:table-cell">
                  {formatWhen(policy.createdAt)}
                </td>
                <td class="px-3.5 py-2.5">
                  <div class="flex items-center justify-end gap-0.5">
                    <button
                      type="button"
                      onclick={() => openEditor(policy)}
                      title="Edit policy"
                      aria-label={`Edit ${policy.name}`}
                      class="flex size-7 items-center justify-center rounded-md text-text-muted transition-colors hover:bg-brand-500/10 hover:text-brand-500"
                    >
                      <span class="material-symbols-outlined text-[15px]" aria-hidden="true">edit</span>
                    </button>
                    <button
                      type="button"
                      onclick={() => (pendingDelete = policy)}
                      title="Delete policy"
                      aria-label={`Delete ${policy.name}`}
                      class="flex size-7 items-center justify-center rounded-md text-text-muted transition-colors hover:bg-error/10 hover:text-error"
                    >
                      <span class="material-symbols-outlined text-[15px]" aria-hidden="true">delete</span>
                    </button>
                  </div>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </section>

  <!-- Audit log -->
  <section class="overflow-hidden rounded-[14px] border border-border bg-surface shadow-[var(--shadow-soft)]">
    <div class="flex flex-wrap items-center gap-2 border-b border-border-subtle px-3.5 py-2.5">
      <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-sky-500/10 text-sky-400">
        <span class="material-symbols-outlined text-[14px] leading-none" aria-hidden="true">history</span>
      </span>
      <h2 class="text-[11px] font-semibold text-text-main">Audit log</h2>
      <span class="rounded-full border border-border bg-surface-2 px-1.5 py-0.5 text-[10px] font-semibold text-text-muted">
        Last {logs.length} decisions
      </span>
      <span class="ml-auto hidden text-[10px] text-text-subtle sm:block">Most recent first</span>
    </div>

    {#if logs.length === 0}
      <div class="px-3.5 py-3.5">
        <div class="flex flex-col items-center justify-center gap-1.5 rounded-lg border border-dashed border-border px-4 py-8 text-center">
          <span class="material-symbols-outlined text-[24px] text-text-subtle" aria-hidden="true">receipt_long</span>
          <p class="text-xs font-medium text-text-main">No guardrail decisions recorded yet</p>
          <p class="text-[11px] text-text-muted">A match writes a row here once policies are enforcing.</p>
        </div>
      </div>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full text-left">
          <thead class="border-b border-border-subtle bg-surface-2/60 text-[10px] uppercase tracking-wider text-text-subtle">
            <tr>
              <th class="whitespace-nowrap px-3.5 py-2 font-semibold">When</th>
              <th class="whitespace-nowrap px-3.5 py-2 font-semibold">Detector</th>
              <th class="hidden whitespace-nowrap px-3.5 py-2 font-semibold sm:table-cell">Direction</th>
              <th class="whitespace-nowrap px-3.5 py-2 font-semibold">Action</th>
              <th class="hidden whitespace-nowrap px-3.5 py-2 font-semibold md:table-cell">Severity</th>
            </tr>
          </thead>
          <tbody>
            {#each logs as entry (entry.id)}
              <tr class="border-b border-border-subtle/60 last:border-0">
                <td class="whitespace-nowrap px-3.5 py-2.5 font-mono text-[10px] text-text-subtle">
                  {formatWhen(entry.createdAt)}
                </td>
                <td class="whitespace-nowrap px-3.5 py-2.5 font-mono text-[11px] text-text-main">{entry.detector}</td>
                <td class="hidden whitespace-nowrap px-3.5 py-2.5 text-[11px] text-text-muted sm:table-cell">{entry.direction}</td>
                <td class="px-3.5 py-2.5">
                  <span
                    class="rounded border px-1.5 py-0.5 font-mono text-[10px] {actionTone(entry.action) === 'danger'
                      ? 'border-rose-500/30 bg-rose-500/10 text-rose-400'
                      : actionTone(entry.action) === 'warning'
                        ? 'border-amber-500/30 bg-amber-500/10 text-amber-400'
                        : actionTone(entry.action) === 'info'
                          ? 'border-sky-500/30 bg-sky-500/10 text-sky-400'
                          : 'border-border bg-surface-2 text-text-muted'}"
                  >
                    {entry.action}
                  </span>
                </td>
                <td class="hidden whitespace-nowrap px-3.5 py-2.5 font-mono text-[10px] text-text-subtle md:table-cell">
                  {entry.severity || '—'}
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </section>
</div>

<!-- Create / edit policy -->
<Modal
  isOpen={isEditorOpen}
  title={editingPolicy ? 'Edit guardrail policy' : 'New guardrail policy'}
  icon="policy"
  size="lg"
  onClose={() => (isEditorOpen = false)}
>
  <form
    id="guardrail-policy-form"
    class="space-y-4"
    onsubmit={(e) => {
      e.preventDefault()
      savePolicy()
    }}
  >
    <div class="space-y-1">
      <label for="policy-name" class="block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">
        Name <span class="text-error">*</span>
      </label>
      <input
        id="policy-name"
        type="text"
        bind:value={formName}
        placeholder="e.g. Block PII in prompts"
        required
        class="h-9 w-full rounded-lg border border-border bg-surface-2 px-2.5 text-xs text-text-main placeholder:text-text-subtle focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
      />
    </div>

    <div class="flex flex-col gap-1.5">
      <label for="policy-scope" class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Scope</label>
      <select
        id="policy-scope"
        bind:value={formScope}
        class="h-9 w-full cursor-pointer rounded-lg border border-border bg-surface-2 px-2.5 text-xs text-text-main focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
      >
        {#each SCOPES as option (option.id)}
          <option value={option.id}>{option.label}</option>
        {/each}
      </select>
      <p class="text-[10px] text-text-subtle">{formScopeHint}</p>
    </div>

    {#if formScope !== 'global'}
      <div class="space-y-1">
        <label for="policy-scope-id" class="block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">
          {formScope === 'apikey' ? 'API key id' : `${formScope} id`} <span class="text-error">*</span>
        </label>
        <input
          id="policy-scope-id"
          type="text"
          bind:value={formScopeId}
          placeholder={formScope === 'provider'
            ? 'openai'
            : formScope === 'model'
              ? 'gpt-4o-mini'
              : formScope === 'chain'
                ? 'combo name'
                : 'key id'}
          required
          class="h-9 w-full rounded-lg border border-border bg-surface-2 px-2.5 font-mono text-[11px] text-text-main placeholder:text-text-subtle focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
        />
      </div>
    {/if}

    <div>
      <span class="mb-1.5 block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Detectors</span>
      <div class="flex flex-wrap gap-1.5">
        {#each DETECTORS as detector (detector.id)}
          <button
            type="button"
            onclick={() => toggleFormDetector(detector.id)}
            title={detector.hint}
            aria-pressed={formDetectors.includes(detector.id)}
            class="cursor-pointer rounded-lg border px-2.5 py-1 text-[11px] transition-colors {formDetectors.includes(
              detector.id
            )
              ? 'border-brand-500/30 bg-brand-500/10 text-brand-500'
              : 'border-border bg-surface-2 text-text-muted hover:text-text-main'}"
          >
            {detector.label}
          </button>
        {/each}
      </div>
    </div>

    {#if formDetectors.includes('custom')}
      <div class="space-y-3 border-t border-border-subtle pt-4">
        <h4 class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Custom patterns</h4>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <div class="space-y-1">
            <label for="custom-name" class="block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Name</label>
            <input
              id="custom-name"
              type="text"
              bind:value={customName}
              placeholder="e.g. API key"
              class="h-8 w-full rounded-lg border border-border bg-surface-2 px-2.5 text-[11px] text-text-main placeholder:text-text-subtle focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
            />
          </div>
          <div class="space-y-1">
            <label for="custom-regex" class="block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Regex pattern</label>
            <input
              id="custom-regex"
              type="text"
              bind:value={customRegex}
              placeholder="e.g. sk-[a-zA-Z0-9]{32}"
              class="h-8 w-full rounded-lg border border-border bg-surface-2 px-2.5 font-mono text-[11px] text-text-main placeholder:text-text-subtle focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
            />
          </div>
          <div class="space-y-1">
            <label for="custom-replacement" class="block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Replacement (optional)</label>
            <input
              id="custom-replacement"
              type="text"
              bind:value={customReplacement}
              placeholder="e.g. [REDACTED]"
              class="h-8 w-full rounded-lg border border-border bg-surface-2 px-2.5 font-mono text-[11px] text-text-main placeholder:text-text-subtle focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
            />
          </div>
        </div>
        <Button variant="outline" size="sm" onclick={addCustomPattern} disabled={!customRegex.trim()}>
          <Plus size={14} />
          Add pattern
        </Button>
        {#if formCustomPatterns.length > 0}
          <div class="space-y-2">
            {#each formCustomPatterns as pattern, index (index)}
              <div class="flex items-center gap-2 rounded-lg border border-border bg-surface-2 px-2.5 py-1.5">
                <div class="flex-1 min-w-0">
                  <div class="font-mono text-[11px] text-text-main truncate">{pattern.name}</div>
                  <div class="font-mono text-[10px] text-text-subtle truncate">{pattern.regex}</div>
                  {#if pattern.replacement}
                    <div class="font-mono text-[10px] text-text-muted truncate">→ {pattern.replacement}</div>
                  {/if}
                </div>
                <button
                  type="button"
                  onclick={() => removeCustomPattern(index)}
                  title="Remove pattern"
                  class="flex size-7 shrink-0 items-center justify-center rounded-md text-text-muted transition-colors hover:bg-error/10 hover:text-error"
                >
                  <Trash2 size={14} />
                </button>
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {/if}

    <div class="flex flex-col gap-1.5">
      <label for="policy-action" class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Action</label>
      <select
        id="policy-action"
        bind:value={formAction}
        class="h-9 w-full cursor-pointer rounded-lg border border-border bg-surface-2 px-2.5 text-xs text-text-main focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
      >
        {#each ACTIONS as option (option.id)}
          <option value={option.id}>{option.label}</option>
        {/each}
      </select>
      <p class="text-[10px] text-text-subtle">{formActionHint}</p>
    </div>
  </form>

  {#snippet footer()}
    <Button variant="ghost" onclick={() => (isEditorOpen = false)} disabled={isCreating}>
      Cancel
    </Button>
    <Button
      variant="primary"
      loading={isCreating}
      disabled={isCreating}
      onclick={savePolicy}
    >
      {editingPolicy ? 'Save changes' : 'Create policy'}
    </Button>
  {/snippet}
</Modal>

<ConfirmModal
  isOpen={!!pendingDelete}
  title="Delete policy"
  message={pendingDelete
    ? `Delete "${pendingDelete.name}"? Its audit history stays, but the rule stops applying immediately.`
    : ''}
  confirmText="Delete"
  onClose={() => (pendingDelete = null)}
  onConfirm={deletePolicy}
/>

<ConfirmModal
  isOpen={isRotateConfirmOpen}
  title="Rotate master key"
  message="Credentials are re-wrapped under the new key. Keep ROUTER_MASTER_KEY_PREVIOUS on the old key, otherwise sealed credentials become unreadable."
  confirmText="Rotate"
  variant="primary"
  loading={isRotating}
  onClose={() => (isRotateConfirmOpen = false)}
  onConfirm={rotateMasterKey}
/>
