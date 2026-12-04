<script lang="ts">
  import type { Combo, ComboRulesPreview, SmartRule } from '../../api/client'
  import { api } from '../../api/client'
  import { getModelCaps } from '../../lib/models'
  import Button from '../../lib/ui/Button.svelte'
  import Modal from '../../lib/ui/Modal.svelte'
  import {
    COMBO_SORT_OPTIONS,
    DEFAULT_SMART_RULE_MAX_MEMBERS,
    DEFAULT_FIRST_TOKEN_GRACE_SECONDS,
    graceMsToSeconds,
    graceSecondsToMs,
    MAX_FIRST_TOKEN_TIMEOUT_SECONDS,
    secondsToTimeoutMs,
    timeoutMsToSeconds,
    parseSmartRules,
    SMART_RULE_MODES,
    smartRuleSummary,
    sortComboMembers
  } from './types'
  import type { ComboSortKey, ModelMetaMap } from './types'

  interface Props {
    isOpen: boolean
    editingCombo: Combo | null
    models: string[]
    isSaving?: boolean
    /** Server-side refusal (e.g. the name collides with a combo, alias or
     * custom model id). Shown inline so a 409 is never a silent no-op. */
    saveError?: string
    onClose: () => void
    /** Stored timeout (ms) of the combo being edited; 0/undefined = disabled. */
    responseTimeoutMs?: number
    /** Stored grace (ms) after a timeout; undefined = default. */
    responseGraceMs?: number
    /** `graceMs` undefined means "use the default" and clears the stored value. */
    onSave: (
      name: string,
      models: string[],
      matchRules: SmartRule[],
      timeoutMs: number,
      graceMs: number | undefined,
      customPrompt: string
    ) => Promise<void> | void
    onOpenModelPicker: () => void
    onUpdateModels: (models: string[]) => void
  }

  let {
    isOpen,
    editingCombo,
    models,
    isSaving = false,
    saveError = '',
    responseTimeoutMs = 0,
    responseGraceMs = undefined,
    onClose,
    onSave,
    onOpenModelPicker,
    onUpdateModels,
  }: Props = $props()

  let modalName = $state(editingCombo?.name || '')
  let modalNameError = $state('')
  // Seeded once per open: the modal is remounted by the {#key} in CombosView.
  let timeoutInput = $state<string | number | null>(String(timeoutMsToSeconds(responseTimeoutMs) || ''))
  let timeoutMs = $derived(secondsToTimeoutMs(timeoutInput))
  let graceInput = $state<string | number | null>(graceMsToSeconds(responseGraceMs))
  let graceMs = $derived(graceSecondsToMs(graceInput))
  let customPrompt = $state(editingCombo?.customPrompt || '')
  let graceError = $derived(
    graceMs === null
      ? `Enter 0–${MAX_FIRST_TOKEN_TIMEOUT_SECONDS} seconds, or leave empty for the default`
      : ''
  )
  let timeoutError = $derived(
    timeoutMs === null
      ? `Enter 0–${MAX_FIRST_TOKEN_TIMEOUT_SECONDS} seconds, or leave empty to disable`
      : ''
  )
  let editingIdx = $state<number | null>(null)
  let editDraft = $state('')
  let draggedIdx = $state<number | null>(null)
  let dragOverIdx = $state<number | null>(null)

  // Smart rules. The modal is remounted per open (the {#key} block in
  // CombosView), so reading the stored list once here is the reset.
  let rules = $state<SmartRule[]>(parseSmartRules(editingCombo?.matchRules))
  let rulePreview = $state<ComboRulesPreview | null>(null)
  let rulePreviewError = $state('')
  // Load matching models: the write half of the preview. The button only
  // exists while a rule has something to say, and the delta it reports is
  // what the operator sees after pressing it.
  let isLoadingModels = $state(false)
  let loadError = $state('')
  let loadDelta = $state<{ added: number; removed: number } | null>(null)
  // A rule with no pattern cannot match anything, so the load button stays
  // hidden until there is something to load. This is the same "appears after
  // input, disappears when empty" rule the operator asked for.
  let rulesHavePattern = $derived(rules.some((r) => r.pattern.trim().length > 0))
  // The membership the rules would produce, straight from the preview. It is
  // what the per-model exclude acts on, so the operator sees the effect of an
  // exclusion on the same list they excluded it from.
  let previewMembers = $derived(rulePreview?.models ?? [])
  // The rule that currently claims a model, so an exclusion lands on the rule
  // that would otherwise re-add it. A model no rule claims is already a member
  // and has nothing to exclude.
  function ruleOwning(member: string): SmartRule | undefined {
    return rules.find(
      (r) => r.effect !== 'exclude' && Array.isArray(r.resolved) && r.resolved.includes(member)
    )
  }
  function excludeMember(member: string) {
    const owner = ruleOwning(member)
    if (!owner) return
    if (!Array.isArray(owner.excluded)) owner.excluded = []
    if (!owner.excluded.includes(member)) owner.excluded = [...owner.excluded, member]
    // The preview is a function of the rules, so it re-runs on its own; the
    // excluded model drops out of the list above without a manual refresh.
    loadDelta = null
  }

  function addRule() {
    rules = [
      ...rules,
      {
        id: `r${rules.length + 1}-${Date.now().toString(36)}`,
        pattern: '',
        mode: 'glob',
        effect: 'include',
        enabled: true,
        maxMembers: DEFAULT_SMART_RULE_MAX_MEMBERS,
        allKinds: false
      }
    ]
  }

  function removeRule(idx: number) {
    rules = rules.filter((_, i) => i !== idx)
  }
  // Load matching models: preview first so the operator sees the delta, then
  // write it. The merge is the server's job — it keeps the models the operator
  // pinned by hand and drops only the ones no rule claims any more — so this
  // function never computes the membership itself.
  async function loadMatchingModels() {
    if (!editingCombo || isLoadingModels) return
    isLoadingModels = true
    loadError = ''
    try {
      const res = await api.loadComboRules(editingCombo.id, rules)
      loadDelta = { added: res.added.length, removed: res.removed.length }
      // The server's answer is the new membership; adopting it keeps the
      // editor's list and the stored row in step without a refetch.
      if (res.changed && Array.isArray(res.models)) {
        onUpdateModels(res.models)
      }
    } catch (e) {
      loadDelta = null
      loadError = e instanceof Error ? e.message : String(e)
    } finally {
      isLoadingModels = false
    }
  }
  // Sort: a one-shot reorder of the stored list. The operator picks an option,
  // the list is rewritten, and anything can be dragged back afterwards — none
  // of these is a standing order the gateway re-applies on every rule run,
  // which is what kept the alphabetical maxMembers cut from fighting the
  // manual ordering.
  let sortKey = $state<ComboSortKey>('manual')
  let sortNote = $state('')
  let modelMeta = $state<ModelMetaMap | null>(null)

  // Draft model testing state
  let isTestingDraft = $state(false)
  let draftTestResults = $state<Record<string, { ok: boolean; latencyMs: number; error?: string }>>({})
  let draftActiveModel = $state<string | null>(null)
  // Four of the options need data the editor does not already hold, so it is
  // fetched lazily on first use rather than on every open.
  async function ensureMeta() {
    if (modelMeta) return
    try {
      const res = await api.getModelMeta()
      modelMeta = res.meta
    } catch {
      // A failed read must not block the other sorts: the options simply
      // behave as "nothing known", which leaves the order unchanged rather
      // than guessing at it.
      modelMeta = {}
    }
  }
  async function applySort(key: ComboSortKey) {
    sortKey = key
    if (key === 'latency' || key === 'context-window' || key === 'capabilities' || key === 'kind') {
      await ensureMeta()
    }
    const sorted = sortComboMembers(models, key, modelMeta ?? undefined)
    if (sorted.length !== models.length) return
    let changed = false
    for (let i = 0; i < sorted.length; i++) {
      if (sorted[i] !== models[i]) {
        changed = true
        break
      }
    }
    if (!changed) {
      sortNote = 'already in this order'
      return
    }
    onUpdateModels(sorted)
    sortNote = key === 'shuffle' ? 'shuffled once' : 'sorted'
  }

  async function handleTestDraftModels() {
    if (models.length === 0 || isTestingDraft) return
    isTestingDraft = true
    draftActiveModel = null
    // Clear previous results for a fresh run
    draftTestResults = {}
    try {
      for (const model of models) {
        draftActiveModel = model
        try {
          const res = await api.testComboModels(editingCombo?.id || 'draft', { models: [model], kind: 'llm' })
          const r = res.results?.find((x) => x.model === model)
          if (r) {
            draftTestResults[model] = { ok: r.ok, latencyMs: r.latencyMs, error: r.error }
          } else {
            draftTestResults[model] = { ok: false, latencyMs: 0, error: 'No result' }
          }
        } catch (e) {
          draftTestResults[model] = { ok: false, latencyMs: 0, error: e instanceof Error ? e.message : String(e) }
        }
      }
    } finally {
      isTestingDraft = false
      draftActiveModel = null
    }
  }

  function rulePreviewFor(id: string) {
    return rulePreview?.rules.find((r) => r.id === id)
  }

  // The preview is a dry run against the live model set, so it needs a saved
  // combo to ask about. While creating there is nothing to preview yet.
  let rulesKey = $derived(JSON.stringify(rules))
  $effect(() => {
    const key = rulesKey
    if (!editingCombo) {
      rulePreview = null
      rulePreviewError = ''
      return
    }
    const timer = setTimeout(() => {
      void runRulePreview(key)
    }, 400)
    return () => clearTimeout(timer)
  })

  async function runRulePreview(key: string) {
    // A newer edit supersedes the run already in flight, so its answer is
    // dropped rather than shown as if it described the current rules.
    if (key !== rulesKey) return
    if (!editingCombo) return
    rulePreviewError = ''
    try {
      rulePreview = await api.previewComboRules(editingCombo.id, rules)
    } catch (e) {
      rulePreview = null
      rulePreviewError = e instanceof Error ? e.message : String(e)
    }
  }

  function handleDragStart(e: DragEvent, idx: number) {
    draggedIdx = idx
    if (e.dataTransfer) {
      e.dataTransfer.effectAllowed = 'move'
      e.dataTransfer.setData('text/plain', String(idx))
    }
  }

  function handleDragOver(e: DragEvent, idx: number) {
    e.preventDefault()
    if (e.dataTransfer) {
      e.dataTransfer.dropEffect = 'move'
    }
    dragOverIdx = idx
  }

  function handleDragLeave(idx: number) {
    if (dragOverIdx === idx) {
      dragOverIdx = null
    }
  }

  function handleDrop(e: DragEvent, targetIdx: number) {
    e.preventDefault()
    if (draggedIdx === null || draggedIdx === targetIdx) {
      draggedIdx = null
      dragOverIdx = null
      return
    }
    const arr = [...models]
    const [moved] = arr.splice(draggedIdx, 1)
    arr.splice(targetIdx, 0, moved)
    onUpdateModels(arr)
    draggedIdx = null
    dragOverIdx = null
  }

  function handleDragEnd() {
    draggedIdx = null
    dragOverIdx = null
  }
  const VALID_NAME_REGEX = /^[a-zA-Z0-9_.-]+$/

  function validateModalName(name: string): boolean {
    if (!name.trim()) {
      modalNameError = 'Name is required'
      return false
    }
    if (!VALID_NAME_REGEX.test(name.trim())) {
      modalNameError = 'Only letters, numbers, -, _ and . allowed'
      return false
    }
    modalNameError = ''
    return true
  }

  function handleSave() {
    if (!validateModalName(modalName)) return
    if (timeoutMs === null || graceMs === null) return
    onSave(modalName.trim(), models, rules, timeoutMs, graceMs, customPrompt.trim())
  }

  function moveModel(idx: number, delta: number) {
    const arr = [...models]
    const target = idx + delta
    if (target < 0 || target >= arr.length) return
    const temp = arr[idx]
    arr[idx] = arr[target]
    arr[target] = temp
    onUpdateModels(arr)
  }

  function removeModel(idx: number) {
    onUpdateModels(models.filter((_, i) => i !== idx))
    if (editingIdx === idx) editingIdx = null
  }

  function startEdit(idx: number, model: string) {
    editingIdx = idx
    editDraft = model
  }

  function commitEdit(idx: number) {
    const trimmed = editDraft.trim()
    if (trimmed && trimmed !== models[idx]) {
      const arr = [...models]
      arr[idx] = trimmed
      onUpdateModels(arr)
    }
    editingIdx = null
  }
</script>

<Modal
  {isOpen}
  onClose={onClose}
  title={editingCombo ? 'Edit Combo' : 'Create Combo'}
  icon="layers"
  size="xl"
>
  <div class="flex flex-col gap-3">
    <!-- Identity -->
    <div class="rounded-lg border border-border bg-surface-2/40 p-3">
      <p class="mb-3 text-sm font-medium text-text-main">Combo details</p>
      <div class="flex flex-col gap-3">
        <div>
          <label for="combo-name" class="text-xs font-medium text-text-main">Name</label>
          <input
            id="combo-name"
            bind:value={modalName}
            placeholder="my-combo"
            aria-invalid={!!modalNameError}
            class="mt-1 h-9 w-full rounded-lg border bg-bg px-3 text-sm text-text-main placeholder-text-muted/70 focus:outline-none focus:border-brand-500 {modalNameError ? 'border-red-500' : 'border-border'}"
          />
          {#if modalNameError}
            <p class="mt-1 text-[10px] text-danger" role="alert">{modalNameError}</p>
          {:else}
            <p class="mt-1 text-[10px] text-text-muted">Only letters, numbers, -, _ and . allowed.</p>
          {/if}
        </div>
        <div>
          <label for="combo-prompt" class="text-xs font-medium text-text-main">Custom system prompt</label>
          <textarea
            id="combo-prompt"
            bind:value={customPrompt}
            placeholder="Leave empty to use the global system prompt"
            rows={3}
            class="mt-1 min-h-[72px] w-full rounded-lg border border-border bg-bg px-3 py-2 text-sm text-text-main placeholder-text-muted/70 focus:outline-none focus:border-brand-500"
          ></textarea>
          <p class="mt-1 text-[10px] text-text-muted">
            Optional. Replaces the global prompt prefix/suffix for requests routed
            through this combo.
          </p>
        </div>
      </div>
    </div>

    <!-- Response handling -->
    <div class="rounded-lg border border-border bg-surface-2/40 p-3">
      <p class="mb-3 text-sm font-medium text-text-main">Response handling</p>
      <div class="divide-y divide-border">
        <div class="grid gap-2 pb-3 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-start">
          <div class="min-w-0">
            <label for="combo-response-timeout" class="text-xs font-medium text-text-main">Model response timeout</label>
            <p class="mt-0.5 text-[10px] leading-relaxed text-text-muted">
              Wait this long for a model's first usable response, then try the next
              model. Empty or 0 disables it.
            </p>
            {#if timeoutError}
              <p class="mt-1 text-[10px] text-danger" role="alert">{timeoutError}</p>
            {/if}
          </div>
          <div class="flex items-center gap-2 sm:justify-end">
            <input
              id="combo-response-timeout"
              type="number"
              min="0"
              max={MAX_FIRST_TOKEN_TIMEOUT_SECONDS}
              step="any"
              placeholder="Off"
              bind:value={timeoutInput}
              class="h-9 w-24 rounded-lg border bg-bg px-2.5 text-right text-sm text-text-main focus:outline-none focus:border-brand-500 {timeoutError ? 'border-red-500' : 'border-border'}"
            />
            <span class="text-[10px] text-text-muted">sec</span>
          </div>
        </div>

        <div class="grid gap-2 pt-3 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-start {timeoutMs ? '' : 'opacity-50'}">
          <div class="min-w-0">
            <label for="combo-response-grace" class="text-xs font-medium text-text-main">Grace period after timeout</label>
            <p class="mt-0.5 text-[10px] leading-relaxed text-text-muted">
              Keep a timed-out model out of this combo for this long. Empty uses
              {DEFAULT_FIRST_TOKEN_GRACE_SECONDS / 60} minutes; 0 retries on the next request.
            </p>
            {#if graceError}
              <p class="mt-1 text-[10px] text-danger" role="alert">{graceError}</p>
            {/if}
          </div>
          <div class="flex items-center gap-2 sm:justify-end">
            <input
              id="combo-response-grace"
              type="number"
              min="0"
              max={MAX_FIRST_TOKEN_TIMEOUT_SECONDS}
              step="any"
              placeholder={String(DEFAULT_FIRST_TOKEN_GRACE_SECONDS)}
              disabled={!timeoutMs}
              bind:value={graceInput}
              class="h-9 w-24 rounded-lg border bg-bg px-2.5 text-right text-sm text-text-main focus:outline-none focus:border-brand-500 disabled:cursor-not-allowed {graceError ? 'border-red-500' : 'border-border'}"
            />
            <span class="text-[10px] text-text-muted">sec</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Smart rules: the source of membership, so it sits above the list it
         feeds. With twenty members the list fills the modal, and a rules
         editor below it was only reachable by scrolling past the result to
         reach the mechanism that produced it. -->
    <div class="rounded-lg border border-border bg-surface-2/40 p-3">
      <div class="mb-3 flex flex-wrap items-center gap-2">
        <div class="flex items-center gap-2">
          <p class="text-sm font-medium text-text-main">Smart rules</p>
          <span class="rounded-full border border-border bg-surface-2 px-2 py-0.5 text-[10px] font-semibold text-text-muted">
            {rules.length}
          </span>
        </div>
        <Button icon="add" variant="ghost" size="sm" onclick={addRule} class="ml-auto">
          Add rule
        </Button>
      </div>
      <p class="mb-3 max-w-2xl text-[10px] leading-relaxed text-text-muted">
        A model that matches a rule joins this combo by itself, and leaves it when
        it disappears. Models you pick below are yours to keep.
      </p>

      {#if rules.length === 0}
        <div class="rounded-lg border border-dashed border-border bg-bg px-4 py-5 text-center">
          <span class="material-symbols-outlined text-[24px] text-text-muted/40">rule</span>
          <p class="mt-1 text-xs font-medium text-text-main">No smart rules</p>
          <p class="mt-0.5 text-[10px] text-text-muted">
            The combo holds only the models you pick until a rule matches one.
          </p>
        </div>
      {:else}
        <div class="flex flex-col gap-2">
          {#each rules as rule, idx (rule.id)}
            <div class="rounded-lg border border-border bg-bg p-3">
              <div class="flex items-center gap-2">
                <input
                  type="checkbox"
                  checked={rule.enabled}
                  onchange={(e) => (rule.enabled = e.currentTarget.checked)}
                  class="size-4 shrink-0 cursor-pointer accent-brand-500"
                  aria-label="Enable rule"
                  title={rule.enabled ? 'Rule is on' : 'Rule is off'}
                />
                <input
                  type="text"
                  value={rule.pattern}
                  oninput={(e) => (rule.pattern = e.currentTarget.value)}
                  placeholder="kenari/deepseek*"
                  aria-label="Rule pattern"
                  class="h-9 min-w-0 flex-1 rounded-lg border border-border bg-surface-2 px-3 font-mono text-xs text-text-main focus:border-brand-500 focus:outline-none"
                />
                <button
                  type="button"
                  onclick={() => removeRule(idx)}
                  class="flex size-9 shrink-0 items-center justify-center rounded-lg text-text-muted transition-colors hover:bg-red-500/10 hover:text-red-400 cursor-pointer"
                  title="Remove rule"
                  aria-label="Remove rule"
                >
                  <span class="material-symbols-outlined text-[18px]">close</span>
                </button>
              </div>

              <div class="mt-2 grid grid-cols-2 gap-2 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_6rem_auto]">
                <label class="flex min-w-0 flex-col gap-1">
                  <span class="text-[10px] text-text-muted">Match</span>
                  <select
                    value={rule.mode}
                    onchange={(e) => (rule.mode = e.currentTarget.value as SmartRule['mode'])}
                    class="h-9 w-full rounded-lg border border-border bg-surface-2 px-2 text-[11px] text-text-main focus:border-brand-500 focus:outline-none cursor-pointer"
                    title="How the pattern is matched"
                  >
                    {#each SMART_RULE_MODES as mode (mode.value)}
                      <option value={mode.value}>{mode.label}</option>
                    {/each}
                  </select>
                </label>
                <label class="flex min-w-0 flex-col gap-1">
                  <span class="text-[10px] text-text-muted">Effect</span>
                  <select
                    value={rule.effect}
                    onchange={(e) => (rule.effect = e.currentTarget.value as SmartRule['effect'])}
                    class="h-9 w-full rounded-lg border border-border bg-surface-2 px-2 text-[11px] text-text-main focus:border-brand-500 focus:outline-none cursor-pointer"
                    title="Add matching models, or keep them out"
                  >
                    <option value="include">Add</option>
                    <option value="exclude">Exclude</option>
                  </select>
                </label>
                <label class="flex min-w-0 flex-col gap-1">
                  <span class="text-[10px] text-text-muted">Max models</span>
                  <input
                    type="number"
                    min="0"
                    value={rule.maxMembers}
                    oninput={(e) => (rule.maxMembers = Math.max(0, Number(e.currentTarget.value) || 0))}
                    class="h-9 w-full rounded-lg border border-border bg-surface-2 px-2 text-[11px] text-text-main focus:border-brand-500 focus:outline-none"
                    title="0 means no cap"
                    aria-label="Maximum models from this rule"
                  />
                </label>
                <label class="flex h-9 items-center gap-1.5 self-end text-[10px] text-text-muted" title="Also match embedding, image, tts and stt models">
                  <input
                    type="checkbox"
                    checked={rule.allKinds}
                    onchange={(e) => (rule.allKinds = e.currentTarget.checked)}
                    class="size-3.5 cursor-pointer accent-brand-500"
                  />
                  <span>all kinds</span>
                </label>
              </div>

              <p class="mt-2 border-t border-border pt-2 text-[10px] leading-relaxed text-text-muted">
                {smartRuleSummary(rule, rulePreviewFor(rule.id))}
              </p>
            </div>
          {/each}
        </div>
      {/if}

      <!-- Load matching models: the write half of the preview above. It only
           exists while a rule has something to say, so an operator who is not
           using rules never sees a button that would do nothing. -->
      {#if rulesHavePattern && editingCombo}
        <div class="mt-3 flex flex-wrap items-center gap-2">
          <Button
            icon="layers"
            variant="outline"
            size="sm"
            loading={isLoadingModels}
            onclick={loadMatchingModels}
          >
            {isLoadingModels ? 'Loading…' : 'Load matching models'}
          </Button>
          {#if loadDelta}
            <span class="text-[10px] {loadDelta.added > 0 || loadDelta.removed > 0 ? 'text-text-muted' : 'text-text-subtle'}">
              {loadDelta.added > 0 || loadDelta.removed > 0
                ? `+${loadDelta.added} match${loadDelta.added === 1 ? '' : 'es'}${loadDelta.removed > 0 ? `, −${loadDelta.removed} stale` : ''}`
                : 'already up to date'}
            </span>
          {/if}
        </div>
      {/if}
      {#if loadError}
        <p class="mt-1 text-[10px] text-danger break-words">{loadError}</p>
      {/if}
      {#if rulePreviewError}
        <p class="mt-1 text-[10px] text-danger break-words">{rulePreviewError}</p>
      {/if}

      <!-- What the rules would put in the combo, with a per-model exclude.
           Excluding here records the model in the owning rule's excluded list
           rather than rewriting the pattern: the pattern stays readable, and
           the exclusion survives every later reconcile. -->
      {#if previewMembers.length > 0}
        <div class="mt-3 rounded-lg border border-border bg-bg p-3">
          <div class="mb-2 flex flex-wrap items-center justify-between gap-2">
            <span class="text-[10px] font-medium text-text-muted">
              {previewMembers.length} model{previewMembers.length === 1 ? '' : 's'} would join
            </span>
            <button
              type="button"
              onclick={loadMatchingModels}
              disabled={isLoadingModels}
              class="text-[10px] font-medium text-brand-500 hover:underline cursor-pointer disabled:opacity-50"
            >
              Load all
            </button>
          </div>
          <div class="flex flex-wrap gap-1.5">
            {#each previewMembers as member}
              {@const owner = ruleOwning(member)}
              <span
                class="inline-flex items-center gap-1 rounded-md border border-border bg-surface-2 px-2 py-0.5 font-mono text-[10px] text-text-main"
                title={owner ? `owned by rule ${owner.id}` : 'already a member'}
              >
                <span class="max-w-[220px] truncate">{member}</span>
                {#if owner}
                  <button
                    type="button"
                    onclick={() => excludeMember(member)}
                    class="shrink-0 rounded p-0.5 text-text-muted transition-colors hover:bg-red-500/10 hover:text-red-400 cursor-pointer"
                    title="Exclude this model from the rule that claims it"
                  >
                    <span class="material-symbols-outlined text-[12px]">close</span>
                  </button>
                {/if}
              </span>
            {/each}
          </div>
        </div>
      {/if}
    </div>
    <!-- Models -->
    <div class="rounded-lg border border-border bg-surface-2/40 p-3">
      <div class="mb-3 flex flex-wrap items-center gap-2">
        <div class="flex items-center gap-2">
          <p class="text-sm font-medium text-text-main">Models</p>
          <span class="rounded-full border border-border bg-surface-2 px-2 py-0.5 text-[10px] font-semibold text-text-muted">
            {models.length}
          </span>
        </div>
        <div class="flex flex-wrap items-center gap-2 sm:ml-auto">
          <select
            value={sortKey}
            onchange={(e) => applySort(e.currentTarget.value as ComboSortKey)}
            class="h-8 rounded-lg border border-border bg-bg px-2 text-[11px] text-text-main focus:border-brand-500 focus:outline-none cursor-pointer shrink-0"
            aria-label="Sort models"
            title="Reorder the members once. You can drag anything back afterwards."
          >
            {#each COMBO_SORT_OPTIONS as opt (opt.value)}
              <option value={opt.value} title={opt.hint}>{opt.label}</option>
            {/each}
          </select>
          {#if sortNote}
            <span class="text-[10px] text-text-subtle shrink-0">{sortNote}</span>
          {/if}
          <Button
            icon="add"
            variant="outline"
            size="sm"
            onclick={onOpenModelPicker}
            class="whitespace-nowrap"
          >
            Add Models
          </Button>
          <Button
            icon="play_circle"
            variant="ghost"
            size="sm"
            loading={isTestingDraft}
            disabled={models.length === 0}
            onclick={handleTestDraftModels}
            title={models.length === 0 ? "No models to test" : "Test draft models (dead/alive check)"}
            class="whitespace-nowrap"
          >
            Test Models
          </Button>
          {#if Object.keys(draftTestResults).length > 0}
            {@const alive = Object.values(draftTestResults).filter((r) => r.ok).length}
            {@const total = Object.keys(draftTestResults).length}
            <span class="inline-flex shrink-0 items-center gap-1 rounded-full border border-emerald-500/30 bg-emerald-500/10 px-2 py-0.5 text-[10px] font-medium text-emerald-400">
              <span class="size-1.5 rounded-full bg-emerald-400"></span>
              {alive}/{total} alive
            </span>
          {/if}
        </div>
      </div>

      {#if models.length === 0}
        <div class="rounded-lg border border-dashed border-border bg-bg px-4 py-6 text-center">
          <span class="material-symbols-outlined text-[24px] text-text-muted/40">layers</span>
          <p class="mt-1 text-xs text-text-muted">No models added yet</p>
        </div>
      {:else}
        <div class="flex max-h-[55vh] flex-col gap-2 overflow-y-auto custom-scrollbar sm:max-h-[350px]">
          {#each models as model, idx}
            {@const caps = getModelCaps(model)}
            {@const res = draftTestResults[model]}
            {@const isModelActive = isTestingDraft && draftActiveModel === model}
            <div
              class="group flex min-w-0 items-center gap-2 rounded-lg border border-border bg-bg px-3 py-2 transition-colors {draggedIdx === idx ? 'opacity-40' : dragOverIdx === idx ? 'border-brand-500 bg-brand-500/5' : 'hover:bg-sidebar/50'}"
              draggable="true"
              ondragstart={(e) => handleDragStart(e, idx)}
              ondragover={(e) => handleDragOver(e, idx)}
              ondragleave={() => handleDragLeave(idx)}
              ondrop={(e) => handleDrop(e, idx)}
              ondragend={handleDragEnd}
            >
              <span class="material-symbols-outlined shrink-0 cursor-grab text-base text-text-muted active:cursor-grabbing" title="Drag to reorder">drag_indicator</span>
              <span class="w-4 shrink-0 text-center text-[10px] font-medium tabular-nums text-text-subtle">{idx + 1}</span>
              <span class="material-symbols-outlined shrink-0 text-base {isModelActive ? 'animate-spin text-brand-500' : res ? (res.ok ? 'text-emerald-400' : 'text-rose-400') : 'text-text-muted'}">
                {isModelActive ? 'progress_activity' : res ? (res.ok ? 'check_circle' : 'cancel') : 'smart_toy'}
              </span>

              {#if editingIdx === idx}
                <input
                  autofocus
                  bind:value={editDraft}
                  onblur={() => commitEdit(idx)}
                  onkeydown={(e) => {
                    if (e.key === 'Enter') commitEdit(idx)
                    if (e.key === 'Escape') editingIdx = null
                  }}
                  class="min-w-0 flex-1 rounded-lg border border-brand-500/40 bg-surface-2 px-2 py-0.5 font-mono text-xs text-text-main outline-none"
                />
              {:else}
                <div
                  class="flex min-w-0 flex-1 cursor-text flex-col gap-1 rounded px-1 py-0.5 hover:bg-surface-2"
                  onclick={() => startEdit(idx, model)}
                  onkeydown={(e) => e.key === 'Enter' && startEdit(idx, model)}
                  role="textbox"
                  tabindex="0"
                  title={res ? (res.ok ? `Alive · ${res.latencyMs}ms` : `Dead · ${res.error || 'Failed'}`) : isModelActive ? 'Testing...' : 'Click to edit'}
                >
                  <div class="flex min-w-0 flex-wrap items-center gap-1.5">
                    <code class="block max-w-full truncate rounded bg-sidebar px-1.5 py-0.5 font-mono text-xs text-text-muted">
                      {model}
                    </code>
                    {#if res?.ok}
                      <span class="text-[10px] text-text-muted">{res.latencyMs}ms</span>
                    {/if}
                  </div>
                  <span class="flex min-w-0 items-center gap-1 pl-1">
                    <span class="inline-flex items-center gap-0.5">
                      {#if caps.vision}
                        <div class="relative inline-flex group/tt">
                          <span class="material-symbols-outlined leading-none cursor-help text-text-muted/70" style="font-size: 12px;">visibility</span>
                          <div class="pointer-events-none absolute bottom-full left-1/2 -translate-x-1/2 mb-1.5 z-50 w-max max-w-56 rounded px-2 py-1 text-[11px] leading-snug bg-gray-900 text-white opacity-0 group-hover/tt:opacity-100 transition-opacity duration-150 whitespace-normal shadow-lg">
                            Vision — Supports image input
                          </div>
                        </div>
                      {/if}
                      {#if caps.reasoning}
                        <div class="relative inline-flex group/tt">
                          <span class="material-symbols-outlined leading-none cursor-help text-text-muted/70" style="font-size: 12px;">neurology</span>
                          <div class="pointer-events-none absolute bottom-full left-1/2 -translate-x-1/2 mb-1.5 z-50 w-max max-w-56 rounded px-2 py-1 text-[11px] leading-snug bg-gray-900 text-white opacity-0 group-hover/tt:opacity-100 transition-opacity duration-150 whitespace-normal shadow-lg">
                            Reasoning — Supports reasoning / thinking
                          </div>
                        </div>
                      {/if}
                    </span>
                  </span>
                </div>
              {/if}

              <div class="flex shrink-0 items-center gap-0.5 opacity-100 transition-opacity sm:opacity-0 sm:group-hover:opacity-100">
                <button
                  type="button"
                  onclick={() => moveModel(idx, -1)}
                  disabled={idx === 0}
                  class="rounded p-0.5 {idx === 0 ? 'cursor-not-allowed text-text-muted/20' : 'cursor-pointer text-text-muted hover:bg-sidebar hover:text-brand-500'}"
                  title="Move up"
                >
                  <span class="material-symbols-outlined text-sm">arrow_upward</span>
                </button>
                <button
                  type="button"
                  onclick={() => moveModel(idx, 1)}
                  disabled={idx === models.length - 1}
                  class="rounded p-0.5 {idx === models.length - 1 ? 'cursor-not-allowed text-text-muted/20' : 'cursor-pointer text-text-muted hover:bg-sidebar hover:text-brand-500'}"
                  title="Move down"
                >
                  <span class="material-symbols-outlined text-sm">arrow_downward</span>
                </button>
                <button
                  type="button"
                  onclick={() => removeModel(idx)}
                  class="cursor-pointer rounded p-0.5 text-text-muted hover:bg-red-500/10 hover:text-red-400"
                  title="Remove"
                >
                  <span class="material-symbols-outlined text-sm">close</span>
                </button>
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </div>

    {#if saveError}
      <p class="text-xs text-danger break-words" role="alert">{saveError}</p>
    {/if}
  </div>

  {#snippet footer()}
    <Button onclick={onClose} variant="ghost">
      Cancel
    </Button>
    <Button
      onclick={handleSave}
      disabled={!modalName.trim() || !!modalNameError || timeoutMs === null || graceMs === null || isSaving}
      loading={isSaving}
    >
      {isSaving ? 'Saving...' : editingCombo ? 'Save' : 'Create'}
    </Button>
  {/snippet}
</Modal>
