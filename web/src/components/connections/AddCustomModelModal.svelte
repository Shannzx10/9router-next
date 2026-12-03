<script lang="ts">
  // Port of upstream AddCustomModelModal.js (dashboard/providers/[id]).
  import Button from '../../lib/ui/Button.svelte'
  import Modal from '../../lib/ui/Modal.svelte'
  import { api, type CustomModelBatchEntry } from '../../api/client'
  import { parseModelIds, summarizeBulkModels } from '../../lib/bulk-models'
  import { parseExtraBodyInput } from '../../lib/extraBody'
  import { extraBodyToText } from '../../lib/customModelEdit'
  import ExtraBodyField from './ExtraBodyField.svelte'
  import type { CustomModelData } from './types'
  import { MODEL_TYPE_OPTIONS, type CustomModelType } from './modelTypeOptions'

  /**
   * One capability's condition. 'auto' follows backend detection and
   * stores nothing; 'on'/'off' are the operator's manual word, stored as
   * a capability pin (the same store the Model capabilities editor
   * writes), because the custom row's own caps map is additive-only —
   * a saved false there could never turn a detected capability off, so
   * a plain toggle lied about what "off" meant.
   */
  export type CapMode = 'auto' | 'on' | 'off'

  export interface ModelCaps {
    vision: CapMode
    reasoning: CapMode
    jailbreak: CapMode
  }

  /** The operator's own declaration of what the endpoint takes. 0 = unknown. */
  export interface ModelLimits {
    contextWindow: number
    maxOutput: number
  }

  interface Props {
    isOpen: boolean
    /** Storage alias of the provider (e.g. "oc") — used to strip the alias prefix and to test. */
    providerAlias: string
    onSave: (
      modelId: string,
      caps: ModelCaps,
      limits: ModelLimits,
      modelType: CustomModelType,
      extraBody?: Record<string, unknown>,
    ) => Promise<void> | void
    /** Called after a bulk save, so the parent reloads the list the paste changed. */
    onBulkSaved?: () => void
    onClose: () => void
    /** Stored custom row to edit: id is locked, bulk paste is off, fields are prefilled. */
    editing?: CustomModelData | null
  }

  let { isOpen, providerAlias, onSave, onBulkSaved, onClose, editing = null }: Props = $props()

  // Port of CAPACITY_META (upstream shared/constants/models.js).
  const CAPACITY_META: Record<string, { label: string; desc: string }> = {
    vision: { label: 'Vision', desc: 'Supports image input' },
    reasoning: { label: 'Reasoning', desc: 'Supports reasoning / thinking' },
    jailbreak: { label: 'Jailbreak', desc: 'Uncensored / unrestricted — accepts prompts a filtered model refuses' },
  }

  const defaultCaps = (): ModelCaps => ({ vision: 'auto', reasoning: 'auto', jailbreak: 'auto' })
  const defaultLimits = (): ModelLimits => ({ contextWindow: 0, maxOutput: 0 })

  let modelId = $state('')
  let caps = $state<ModelCaps>(defaultCaps())
  let limits = $state<ModelLimits>(defaultLimits())
  // What the model is, not what it can do: the row's `type` decides which lane
  // serves it and which key the dashboard stores it under (upstream
  // decolua/9router@850eb573). Guessing it from the id filed a transcription
  // model whose name carries no hint as chat.
  let modelType = $state<CustomModelType>('llm')
  let testStatus = $state<'testing' | 'ok' | 'error' | null>(null)
  let testError = $state('')
  let saving = $state(false)

  // One field, one rule: whatever is typed or pasted is parsed, and the shape decides
  // what happens. The first version put this behind a `Single | Bulk Add` switch that
  // defaulted to Single, so pasting "model1 model2 model3" saved one model whose id was
  // that whole string — the operator had to know the switch existed before the feature
  // could help them. A separator in the field is now the trigger, which is what pasting
  // a column of ids looks like anyway.
  let bulkSaving = $state(false)
  let bulkError = $state('')
  let bulkResult = $state<{ added: string[]; skipped: Array<{ id: string; reason: string; code: string }> } | null>(
    null,
  )
  let plan = $derived(parseModelIds(modelId, providerAlias))
  // More than one id, or something the paste half-failed on: either way the answer is a
  // list, so the list is shown before anything is written.
  let isPaste = $derived(!editing && (plan.ids.length > 1 || plan.duplicates.length > 0 || plan.invalid.length > 0))

  function parseLimit(raw: string): number {
    const n = Number.parseInt(raw, 10)
    return Number.isFinite(n) && n > 0 ? n : 0
  }

  // max_output_tokens is drawn from the same window, so declaring both with
  // the output larger than the window is a contradiction rather than a value
  // the gateway can publish — but only a chat model is sized by a window at
  // all, and a row that carries neither field cannot contradict itself.
  let limitsError = $derived(
    modelType === 'llm' && limits.contextWindow > 0 && limits.maxOutput > limits.contextWindow
      ? 'Max output cannot exceed the context window.'
      : '',
  )

  // Operator request-body overrides; the gateway honours them on OpenRouter only.
  let extraBodyText = $state('')
  let showExtraBody = $derived(providerAlias === 'openrouter' && modelType === 'llm' && !isPaste)
  let extraBody = $derived(showExtraBody ? parseExtraBodyInput(extraBodyText) : { value: undefined, error: '' })

  // What detection currently resolves for the model being edited, and
  // whether the operator has touched the capability selects yet — the
  // override fetch below lands asynchronously and must not stomp a
  // choice made while it was in flight.
  let detectedCaps = $state<{ vision: boolean; reasoning: boolean; jailbreak: boolean } | null>(null)
  let capsTouched = $state(false)

  // Reset state when modal opens (upstream parity).
  $effect(() => {
    if (isOpen) {
      modelId = editing?.id ?? ''
      // A stored row flag that is on reads as Manual On (it was forcing
      // the capability on); anything else is Auto, because a stored
      // false never decided anything — detection did.
      caps = {
        vision: editing?.caps?.vision === true ? 'on' : 'auto',
        reasoning: editing?.caps?.reasoning === true ? 'on' : 'auto',
        jailbreak: editing?.caps?.jailbreak === true ? 'on' : 'auto',
      }
      detectedCaps = null
      capsTouched = false
      if (editing) {
        // The pins and the detected values live behind the caps
        // override endpoint, the same one the Model capabilities
        // editor reads. A pin outranks the row flag, so it wins the
        // initial mode when one exists.
        const target = editing.id
        api
          .getModelCapsOverride(providerAlias, target)
          .then((data) => {
            if (!isOpen || editing?.id !== target) return
            const det = data.detected ?? {}
            detectedCaps = {
              vision: det.vision === true,
              reasoning: det.reasoning === true,
              jailbreak: det.jailbreak === true,
            }
            if (!capsTouched) {
              const pins = data.capsOverride ?? {}
              const next = { ...caps }
              for (const key of ['vision', 'reasoning', 'jailbreak'] as const) {
                if (typeof pins[key] === 'boolean') next[key] = pins[key] ? 'on' : 'off'
              }
              caps = next
            }
          })
          .catch(() => {})
      }
      limits = { contextWindow: editing?.contextWindow ?? 0, maxOutput: editing?.maxOutput ?? 0 }
      modelType = (editing?.type as CustomModelType | undefined) ?? 'llm'
      testStatus = null
      testError = ''
      bulkResult = null
      bulkError = ''
      extraBodyText = extraBodyToText(editing?.extraBody)
    }
  })

  /** Strip provider's own alias prefix (e.g. "cc/model" -> "model" for cc provider). */
  function stripAlias(id: string): string {
    const prefix = `${providerAlias}/`
    return id.startsWith(prefix) ? id.slice(prefix.length) : id
  }

  let cleanId = $derived(plan.ids.length === 1 ? plan.ids[0] : stripAlias(modelId.trim()))

  async function handleTest() {
    if (!cleanId || testStatus === 'testing') return
    testStatus = 'testing'
    testError = ''
    try {
      const data = await api.testModel(`${providerAlias}/${cleanId}`, modelType)
      testStatus = data.ok ? 'ok' : 'error'
      testError = data.error || ''
    } catch (err) {
      testStatus = 'error'
      testError = err instanceof Error ? err.message : String(err)
    }
  }

  // One button, two destinations: a single clean id keeps the single-save path (it can
  // be tested against the provider first), anything longer goes to the batch endpoint so
  // that one bad line cannot take the others down with it.
  async function handleSubmit() {
    if (limitsError || extraBody.error) return
    if (isPaste) {
      if (bulkSaving || plan.ids.length === 0) return
      bulkSaving = true
      bulkError = ''
      try {
        // The response names every id it stored and every id it refused, so the counts
        // below are what landed instead of what was asked for. One entry per id, each
        // carrying the same capabilities: the form applies them to the whole paste
        // (D10), and the endpoint stays general for a caller that does not.
        // The batch endpoint takes plain flags: Manual On forces the
        // capability on for every pasted row; Auto and Manual Off both
        // store false, which the additive row caps read as "no force"
        // — the same outcome a paste has today. Pins are per-model and
        // belong to the single-save path only.
        const bulkCaps = {
          vision: caps.vision === 'on',
          reasoning: caps.reasoning === 'on',
          jailbreak: caps.jailbreak === 'on',
        }
        bulkResult = await api.saveCustomModelsBulk({
          providerAlias,
          type: modelType,
          models: plan.ids.map(
            (id): CustomModelBatchEntry =>
              modelType === 'llm' ? { id, type: modelType, ...bulkCaps, ...limits } : { id, type: modelType },
          ),
        })
        onBulkSaved?.()
      } catch (err) {
        bulkResult = null
        bulkError = err instanceof Error ? err.message : String(err)
      } finally {
        bulkSaving = false
      }
      return
    }
    if (!cleanId || saving) return
    saving = true
    try {
      await onSave(cleanId, { ...caps }, { ...limits }, modelType, extraBody.value)
    } finally {
      saving = false
    }
  }

  function handleKeyDown(e: KeyboardEvent) {
    if (e.key === 'Enter') {
      e.preventDefault()
      handleTest()
    }
  }
</script>

<Modal {isOpen} {onClose} title={editing ? 'Edit Model' : 'Add Custom Model'} icon="smart_toy">
  <div class="flex flex-col gap-3">
    <!-- Identity: what the model is and the id it answers to, in one box. -->
    <div class="flex flex-col gap-3 rounded-lg border border-border bg-surface-2/40 p-3">
      <div>
        <label class="mb-1.5 block text-xs font-medium text-text-main" for="add-custom-model-type">Model type</label>
        <select
          id="add-custom-model-type"
          value={modelType}
          disabled={!!editing || saving || bulkSaving || testStatus === 'testing'}
          onchange={(e) => {
            modelType = (e.target as HTMLSelectElement).value as CustomModelType
            testStatus = null
            testError = ''
          }}
          class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm focus:border-primary focus:outline-none disabled:cursor-not-allowed disabled:opacity-50"
        >
          {#each MODEL_TYPE_OPTIONS as option (option.value)}
            <option value={option.value}>{option.label}</option>
          {/each}
        </select>
        <p class="mt-1 text-xs text-text-muted">
          Stored as the model's kind, which is what decides the endpoint a client is
          forwarded to. Leave it on Chat / LLM unless the id would be misread.
        </p>
      </div>

      <div>
        <label class="mb-1.5 block text-xs font-medium text-text-main" for="add-custom-model-id">Model ID</label>
        <div class="flex gap-2">
          <input
            id="add-custom-model-id"
            type="text"
            value={modelId}
            oninput={(e) => {
              modelId = (e.target as HTMLInputElement).value
              bulkResult = null
              testStatus = null
              testError = ''
            }}
            readonly={!!editing}
            onkeydown={handleKeyDown}
            placeholder="e.g. claude-opus-4-5 — paste a list to add several"
            class="flex-1 rounded-lg border border-border bg-background px-3 py-2 text-sm focus:border-primary focus:outline-none"
          />
          {#if !isPaste}
            <Button
              variant="secondary"
              loading={testStatus === 'testing'}
              onclick={handleTest}
              disabled={!modelId.trim() || testStatus === 'testing'}
            >
              {#if testStatus !== 'testing'}
                <span class="material-symbols-outlined text-[18px]">science</span>
              {/if}
              {testStatus === 'testing' ? 'Testing...' : 'Test'}
            </Button>
          {/if}
        </div>
        {#if isPaste}
          <p class="mt-1 text-xs text-text-muted">
            {plan.ids.length} id{plan.ids.length === 1 ? '' : 's'} to add
            {#if plan.duplicates.length > 0}· {plan.duplicates.length} repeated in the paste{/if}
            {#if plan.invalid.length > 0}· {plan.invalid.length} rejected{/if}
            — separated by spaces, commas or newlines, a
            <code class="rounded bg-sidebar px-1 font-mono">{providerAlias}/</code> prefix is stripped, and the
            capabilities and token limits below apply to every id.
          </p>
          {#if plan.ids.length > 0}
            <div class="mt-2 flex flex-wrap gap-1">
              {#each plan.ids as id (id)}
                <code class="rounded bg-sidebar px-1.5 py-0.5 font-mono text-xs">{id}</code>
              {/each}
            </div>
          {/if}
          {#if plan.invalid.length > 0}
            <ul class="mt-1 space-y-0.5 text-xs text-red-500">
              {#each plan.invalid as id (id)}
                <li><code class="font-mono">{id}</code> — not a usable id (pipe, quotes or angle brackets)</li>
              {/each}
            </ul>
          {/if}
        {:else}
          <p class="mt-1 text-xs text-text-muted">
            Sent to provider as:
            <code class="rounded bg-sidebar px-1 font-mono">{cleanId || 'model-id'}</code>
          </p>
        {/if}
      </div>
    </div>

    {#if bulkResult}
      <div
        class="rounded-lg border px-3 py-2 {bulkResult.skipped.length > 0
          ? 'border-amber-500/30 bg-amber-500/10'
          : 'border-green-500/30 bg-green-500/10'}"
      >
        <div
          class="flex items-center gap-2 text-sm font-medium {bulkResult.skipped.length > 0
            ? 'text-amber-600 dark:text-amber-400'
            : 'text-green-600 dark:text-green-400'}"
        >
          <span class="material-symbols-outlined text-base">check_circle</span>
          {summarizeBulkModels(plan, bulkResult.added.length)}
        </div>
        {#if bulkResult.skipped.length > 0}
          <ul class="mt-1.5 space-y-0.5 text-xs text-text-muted">
            {#each bulkResult.skipped as skip (skip.id)}
              <li>
                <code class="font-mono">{skip.id}</code>
                — {skip.reason}
              </li>
            {/each}
          </ul>
        {/if}
      </div>
    {/if}
    {#if bulkError}
      <div class="rounded-lg border border-red-500/30 bg-red-500/10 px-3 py-2">
        <p class="text-xs text-red-600 dark:text-red-400" role="alert">{bulkError}</p>
      </div>
    {/if}

    {#if modelType === 'llm'}
      <div class="rounded-lg border border-border bg-surface-2/40 p-3">
        <div class="flex items-center gap-1.5">
          <span class="material-symbols-outlined text-[16px] text-text-muted">bolt</span>
          <span class="text-xs font-semibold text-text-main">Capabilities</span>
        </div>
        <p class="mt-1 text-xs text-text-muted">
          Auto follows detection. On or Off is your manual word and overrides it.
        </p>
        <div class="divide-y divide-border-subtle">
          {#each Object.entries(CAPACITY_META) as [key, meta]}
            <div class="flex items-center justify-between gap-3 py-2">
              <div class="leading-tight">
                <div class="text-sm">{meta.label}</div>
                <div class="text-xs text-text-muted">{meta.desc}</div>
                {#if detectedCaps}
                  <div class="text-xs text-text-muted">
                    Auto: {detectedCaps[key as keyof ModelCaps] ? 'on' : 'off'}
                  </div>
                {/if}
              </div>
              <select
                aria-label={`${meta.label} mode`}
                value={caps[key as keyof ModelCaps]}
                onchange={(e) => {
                  capsTouched = true
                  caps = { ...caps, [key]: (e.target as HTMLSelectElement).value as CapMode }
                }}
                class="cursor-pointer rounded-lg border border-border bg-background px-2 py-1 text-xs text-text-main outline-none focus:border-primary"
              >
                <option value="auto">Auto</option>
                <option value="on">On</option>
                <option value="off">Off</option>
              </select>
            </div>
          {/each}
        </div>
      </div>

      <div class="rounded-lg border border-border bg-surface-2/40 p-3">
        <div class="flex items-center gap-1.5">
          <span class="material-symbols-outlined text-[16px] text-text-muted">data_usage</span>
          <span class="text-xs font-semibold text-text-main">Token limits</span>
          <span class="text-[11px] text-text-subtle">optional</span>
        </div>
        <div class="mt-2.5 grid gap-3 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-xs text-text-muted" for="add-custom-model-ctx">Context window</label>
            <input
              id="add-custom-model-ctx"
              type="text"
              inputmode="numeric"
              placeholder="e.g. 131072"
              value={limits.contextWindow || ''}
              oninput={(e) => {
                limits = { ...limits, contextWindow: parseLimit((e.target as HTMLInputElement).value) }
              }}
              class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm focus:border-primary focus:outline-none"
            />
          </div>
          <div>
            <label class="mb-1 block text-xs text-text-muted" for="add-custom-model-out">Max output</label>
            <input
              id="add-custom-model-out"
              type="text"
              inputmode="numeric"
              placeholder="e.g. 8192"
              value={limits.maxOutput || ''}
              oninput={(e) => {
                limits = { ...limits, maxOutput: parseLimit((e.target as HTMLInputElement).value) }
              }}
              aria-describedby={limitsError ? 'add-custom-model-limits-error' : undefined}
              aria-invalid={limitsError ? 'true' : undefined}
              class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm focus:border-primary focus:outline-none"
            />
          </div>
        </div>
        <p class="mt-2 text-xs text-text-muted">
          Published to <code class="rounded bg-sidebar px-1 font-mono">/v1/models</code> instead of a guessed
          value. Leave blank to keep the default.
        </p>
        {#if limitsError}
          <p id="add-custom-model-limits-error" class="mt-1 text-xs text-red-600 dark:text-red-400" role="alert">
            {limitsError}
          </p>
        {/if}
      </div>
    {/if}

    {#if showExtraBody}
      <ExtraBodyField bind:value={extraBodyText} error={extraBody.error} />
    {/if}

    {#if testStatus === 'ok'}
      <div class="flex items-center gap-2 rounded-lg border border-green-500/30 bg-green-500/10 px-3 py-2 text-sm text-green-600 dark:text-green-400">
        <span class="material-symbols-outlined text-base">check_circle</span>
        Model is reachable
      </div>
    {/if}
    {#if testStatus === 'error'}
      <div class="flex items-start gap-2 rounded-lg border border-red-500/30 bg-red-500/10 px-3 py-2 text-sm text-red-600 dark:text-red-400">
        <span class="material-symbols-outlined shrink-0 text-base">cancel</span>
        <span>{testError || 'Model not reachable'}</span>
      </div>
    {/if}
  </div>

  {#snippet footer()}
    <Button onclick={onClose} variant="ghost" size="sm">Cancel</Button>
    <Button
      onclick={handleSubmit}
      size="sm"
      disabled={plan.ids.length === 0 || saving || bulkSaving || !!limitsError || !!extraBody.error}
    >
      {#if saving || bulkSaving}
        {editing ? 'Saving...' : 'Adding...'}
      {:else if editing}
        Save
      {:else if isPaste}
        Add {plan.ids.length} Model{plan.ids.length === 1 ? '' : 's'}
      {:else}
        Add Model
      {/if}
    </Button>
  {/snippet}
</Modal>
