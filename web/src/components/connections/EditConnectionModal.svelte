<script lang="ts">
  // The single Edit Connection modal, shared by the Providers tab and the
  // Quota Tracker (issue #158). Both used to keep their own copy of the same
  // nine `edit*` variables and the same markup, so any rule added here had to
  // be written twice. This component owns the state, the probe and the save.
  //
  // Credentials and the blocked-key rule are shared with credential.ts
  // (issue #154).
  import { onMount } from 'svelte'
  import { api, type ProviderConnection, type TokenStockAmounts } from '../../api/client'
  import Modal from '../../lib/ui/Modal.svelte'
  import {
    credentialPlaceholder,
    credentialUpdate,
    probeReplacementKey,
    type CredentialCheck
  } from './credential'
  import {
    emailPrivacy,
    formatEmailLabel,
    submittedConnectionName
  } from '../../lib/privacy'
  import { getModelsByProviderId, PROVIDER_ID_TO_ALIAS } from '../../lib/models'
  import { fetchProviderModelsData, isChatModel } from './types'
  import { connectionModelId, type PerKeyModelTab } from './perKeyModelTabs'
  import { formatTokenAmount, parseTokenAmount } from './tokenStock'

  export interface ConnectionUpdate {
    name?: string
    priority?: number
    apiKey?: string
    testStatus?: string
    /**
     * Operator flag: keep serving this connection while its account-scoped
     * rate-limit cooldown is active. Omitted means unchanged.
     */
    ignoreRateLimit?: boolean
    /** Partial provider-specific data; the backend merges it into the row. */
    providerSpecificData?: Record<string, unknown>
    /**
     * Per-key token stock change, present only when the operator actually
     * edited the amounts: amounts record a new stock (baseline resets),
     * null removes tracking. Absent means untouched — a plain rename must
     * never reset the usage baseline.
     */
    tokenStock?: TokenStockAmounts | null
  }

  type TestStatus = 'ok' | 'error' | null

  interface Props {
    connection: ProviderConnection
    /** Dismiss without saving. Also what every dismiss control calls. */
    onClose: () => void
    /** Persist the accumulated payload, then let the caller refresh its list. */
    onSave: (payload: ConnectionUpdate) => Promise<void> | void
    /**
     * How a failed save reaches the user. Required on purpose: this prop was
     * optional, and the Quota Tracker omitted it, so a failed save silently
     * swallowed the error and left the user clicking Save on a modal that
     * refused to close. Making it required turns that into a type error at the
     * call site instead.
     */
    onSaveError: (message: string) => void
    /**
     * Catalog models for a per-key provider (Hoonify), where each key
     * unlocks exactly one model. When given, the modal shows a model
     * dropdown seeded from the connection's current assignment and every
     * save writes it back as the enabledModels pin — so renaming a legacy
     * key (whose tab assignment still came from its name) can no longer
     * orphan it from its model tab. Omit for ordinary providers.
     */
    perKeyModels?: PerKeyModelTab[]
    /** Provider sells prepaid token stock (Hoonify): show the stock fields. */
    stockTracked?: boolean
    /**
     * The connection's recorded token stock (per-key providers), prefilled
     * into the stock fields; null/omitted when none is configured. Only
     * rendered alongside perKeyModels.
     */
    initialTokenStock?: TokenStockAmounts | null
    /** Label for the Test Connection action. */
    testLabel?: string
    /** True to show a spinner glyph beside Test while it runs. */
    testSpinner?: boolean
  }

  let {
    connection,
    onClose,
    onSave,
    onSaveError,
    perKeyModels = [],
    stockTracked = false,
    initialTokenStock = null,
    testLabel = 'Test Connection',
    testSpinner = true
  }: Props = $props()

  // Seeded masked when privacy masking is on, so screen sharing does not
  // reveal the account email in the form. `originalName` keeps the untouched
  // value from the row: a masked label is a rendering, not a rename, and must
  // never be written back as the connection's name. `seededName` is what the
  // field actually opened with — save compares against that rather than
  // re-deriving the mask from live store state, which would go stale the
  // moment masking is toggled elsewhere while this modal is open.
  let originalName = $state(connection.name || '')
  let seededName = $state(formatEmailLabel(connection.name || '', $emailPrivacy))
  let name = $state(seededName)
  let priority = $state<number>(connection.priority ?? 1)
  // The value the priority field was seeded with. Saving sends priority only
  // when the field actually changed: a NULL-priority row has no number of its
  // own, so seeding the input with 1 and always sending it turned a plain
  // rename into an assignment of rank 1, colliding with whichever row already
  // held it.
  let seededPriority = $state<number>(connection.priority ?? 1)
  let ignoreRateLimit = $state<boolean>(connection.ignoreRateLimit === true)
  let seededIgnoreRateLimit = $state<boolean>(connection.ignoreRateLimit === true)
  let testStatus = $state<TestStatus>(null)
  let testError = $state<string | null>(null)
  let isTesting = $state(false)
  let isSaving = $state(false)
  // A typed replacement key plus the verdict of the last probe against it.
  // Both are per-open and never persisted.
  let apiKey = $state('')
  let keyCheck = $state<CredentialCheck>(null)
  let keyError = $state<string | null>(null)
  let isCheckingKey = $state(false)

  const isOAuth = $derived(connection.authType === 'oauth')

  // Per-key model assignment. Seeded from the same resolution the model
  // tabs group by (pin, then assignedModel, then legacy name match), so
  // the dropdown opens on the tab the key currently sits in. Empty means
  // unresolved — the operator picks explicitly; save never guesses.
  const isPerKey = $derived(perKeyModels.length > 0)
  let selectedModelId = $state(connectionModelId(connection, perKeyModels) ?? '')

  // Token stock (per-key only), edited here rather than in a dialog of its
  // own: one Edit modal per key. Prefill in the shorthand the bars print
  // ("15M"), but only when that form round-trips exactly — formatTokenAmount
  // rounds for display, and prefilling "1.23M" for a recorded 1,234,567
  // would shrink the stock (and reset its baseline) on an unchanged save.
  // A lossy amount prefills as its exact number.
  function seedStock(amount: number | undefined): string {
    if (amount === undefined) return ''
    const formatted = formatTokenAmount(amount)
    return parseTokenAmount(formatted) === amount ? formatted : String(amount)
  }
  const STOCK_FIELDS = [
    { key: 'input', label: 'Input', placeholder: 'e.g. 2M' },
    { key: 'output', label: 'Output', placeholder: 'e.g. 1M' },
    { key: 'cache', label: 'Cache', placeholder: 'e.g. 15M' },
  ] as const
  type StockFieldKey = (typeof STOCK_FIELDS)[number]['key']
  let stockValues = $state<Record<StockFieldKey, string>>({
    input: seedStock(initialTokenStock?.input),
    output: seedStock(initialTokenStock?.output),
    cache: seedStock(initialTokenStock?.cache),
  })
  let stockFieldErrors = $state<Partial<Record<StockFieldKey, string>>>({})

  /**
   * The stock change this save carries: undefined when the amounts match
   * what is recorded (baseline untouched), null when all three were
   * cleared over a recorded stock, amounts when they changed. Returns
   * 'invalid' after painting field errors for a partial or unparseable set.
   */
  function stockChange(): TokenStockAmounts | null | undefined | 'invalid' {
    const raw = STOCK_FIELDS.map(({ key }) => stockValues[key].trim())
    if (raw.every((v) => v === '')) {
      stockFieldErrors = {}
      return initialTokenStock ? null : undefined
    }
    const amounts = {} as TokenStockAmounts
    const errors: Partial<Record<StockFieldKey, string>> = {}
    for (const { key, label } of STOCK_FIELDS) {
      const parsed = parseTokenAmount(stockValues[key])
      if (parsed === null) {
        errors[key] = `Enter the ${label.toLowerCase()} stock, like 2M or 2000000 — or clear all three.`
      } else {
        amounts[key] = parsed
      }
    }
    if (Object.keys(errors).length === 0 && amounts.input + amounts.output + amounts.cache === 0) {
      errors.input = 'At least one bucket needs a stock above zero — or clear all three.'
    }
    stockFieldErrors = errors
    if (Object.keys(errors).length > 0) return 'invalid'
    if (
      initialTokenStock &&
      amounts.input === initialTokenStock.input &&
      amounts.output === initialTokenStock.output &&
      amounts.cache === initialTokenStock.cache
    ) {
      return undefined
    }
    return amounts
  }

  // Codex accounts are subscribed to a subset of the catalogue, and asking one
  // for a model it was not granted answers 400. The backend already skips an
  // account whose providerSpecificData.enabledModels does not contain the
  // requested model; this is the editor for that list. An empty list leaves the
  // account unrestricted.
  const isCodex = $derived(connection.provider === 'codex')
  function seededCodexModels(): string[] {
    const raw = connection.providerSpecificData?.enabledModels
    return Array.isArray(raw) ? raw.filter((m): m is string => typeof m === 'string') : []
  }
  // The built-in catalogue lags the provider: a model the user added by hand on
  // the provider page (a customModels kv row) never appears in it, so the
  // account editor could not grant it. Union the provider's own model list —
  // catalogue, then custom models, then anything already saved on this account
  // so a row that no longer exists anywhere can still be unchecked.
  let providerModels = $state<string[]>([])
  const seededEnabledModels = seededCodexModels()
  const codexCatalog = $derived(
    isCodex
      ? [
          ...new Set([
            ...getModelsByProviderId('codex').map((model) => model.id),
            ...providerModels,
            ...seededEnabledModels,
          ]),
        ]
      : [],
  )
  let enabledModels = $state<string[]>(seededCodexModels())
  onMount(async () => {
    if (!isCodex) return
    const alias = PROVIDER_ID_TO_ALIAS[connection.provider] || connection.provider
    const { customModels } = await fetchProviderModelsData(connection.provider, alias)
    providerModels = customModels
      .filter(
        (m) => (m.providerAlias === alias || m.providerAlias === connection.provider) && isChatModel(m),
      )
      .map((m) => m.id)
  })
  function toggleCodexModel(id: string) {
    enabledModels = enabledModels.includes(id)
      ? enabledModels.filter((model) => model !== id)
      : [...enabledModels, id]
  }

  /** On-demand probe of the typed key, for the Check button beside the field. */
  async function checkReplacementKey() {
    if (!apiKey.trim()) return
    isCheckingKey = true
    keyError = null
    try {
      const { check, error } = await probeReplacementKey(connection, apiKey)
      keyCheck = check
      keyError = error
    } finally {
      isCheckingKey = false
    }
  }

  // Typing again invalidates the previous verdict: the last check answered a
  // different key than the one on screen now.
  function resetKeyCheck() {
    keyCheck = null
    keyError = null
  }

  async function testConnection() {
    isTesting = true
    testStatus = null
    testError = null
    try {
      const res = await api.testConnection(connection.id)
      if (res?.valid) {
        testStatus = 'ok'
      } else {
        testStatus = 'error'
        testError = res?.error || 'Test failed'
      }
    } catch (err) {
      testStatus = 'error'
      testError = err instanceof Error ? err.message : 'Test failed'
    } finally {
      isTesting = false
    }
  }

  async function save() {
    // Validate the stock fields before anything is written: a partial set
    // blocks the whole save rather than silently dropping the stock edit.
    const stock = stockTracked ? stockChange() : undefined
    if (stock === 'invalid') return
    isSaving = true
    try {
      const submitted = submittedConnectionName(name, originalName, seededName)
      const payload: ConnectionUpdate = {
        name: submitted
      }
      // Omit an untouched priority: a NULL-priority row has no number of its
      // own, so always sending the seeded 1 would rewrite a plain rename into
      // a rank-1 assignment, tying with whoever already holds it and
      // recreating the un-reorderable pair the reorder endpoint repairs.
      if (priority !== seededPriority) {
        payload.priority = priority
      }
      if (ignoreRateLimit !== seededIgnoreRateLimit) {
        payload.ignoreRateLimit = ignoreRateLimit
      }
      if (isCodex) {
        const next = [...enabledModels].sort()
        const prev = [...seededEnabledModels].sort()
        if (next.length !== prev.length || next.some((model, i) => model !== prev[i])) {
          payload.providerSpecificData = { enabledModels }
        }
      }
      if (isPerKey && selectedModelId) {
        // Always written, even when unchanged: a legacy key grouped by
        // name alone gets its pin persisted by this save, so the rename
        // in the same payload cannot orphan it from its model tab.
        payload.providerSpecificData = {
          ...payload.providerSpecificData,
          enabledModels: [selectedModelId],
        }
      }
      if (stock !== undefined) payload.tokenStock = stock
      const rotation = credentialUpdate(apiKey)
      if (rotation) {
        // A key the provider rejects is never written: the stored one is the
        // only thing keeping this account in rotation.
        const { check, error } = await probeReplacementKey(connection, rotation.apiKey)
        keyCheck = check
        keyError = error
        // Returning leaves the modal open with the reason on screen; the
        // stored key is still the one keeping this account in rotation.
        if (error) return
        payload.apiKey = rotation.apiKey
        // Only a provider that actually answered may mark the row active
        // again; an unsupported probe proves nothing about the new key.
        if (check === 'valid') payload.testStatus = 'active'
      }
      await onSave(payload)
    } catch (err) {
      onSaveError(`Failed to save connection: ${err instanceof Error ? err.message : String(err)}`)
    } finally {
      isSaving = false
    }
  }
</script>

<!-- Mounted only while a connection is being edited, so the shared
     shell is simply always open; it brings the escape stack and scroll
     lock this component used to wire by hand. -->
<Modal isOpen={true} {onClose} title="Edit Connection" icon="edit" size="md">
    <div class="space-y-4">
      <div>
        <label class="block text-xs font-medium text-text-muted mb-1" for="edit-conn-name">Name</label>
        <input
          id="edit-conn-name"
          bind:value={name}
          class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background text-text-main focus:outline-none focus:border-primary"
        />
      </div>

      {#if isPerKey}
        <div>
          <label class="block text-xs font-medium text-text-muted mb-1" for="edit-conn-model">
            Model for this key
          </label>
          <div class="relative">
            <select
              id="edit-conn-model"
              bind:value={selectedModelId}
              class="w-full appearance-none px-2.5 py-1.5 pr-8 text-xs border border-border rounded-md bg-background text-text-main focus:outline-none focus:border-primary cursor-pointer"
            >
              {#if !selectedModelId}
                <option value="" disabled>Select the model this key unlocks</option>
              {/if}
              {#each perKeyModels as m (m.id)}
                <option value={m.id}>{m.name}</option>
              {/each}
            </select>
            <div class="absolute inset-y-0 right-0 flex items-center pr-2 pointer-events-none text-text-muted">
              <span class="material-symbols-outlined text-[18px]">expand_more</span>
            </div>
          </div>
          <p class="mt-1 text-[11px] text-text-subtle">
            The key stays in this model's tab whatever it is renamed to.
          </p>
        </div>
      {/if}

      {#if stockTracked}
        <div>
          <span class="block text-xs font-medium text-text-muted mb-1">Token stock</span>
          <div class="grid grid-cols-3 gap-2">
            {#each STOCK_FIELDS as field (field.key)}
              <div>
                <label class="block text-[11px] text-text-subtle mb-1" for="edit-conn-stock-{field.key}">
                  {field.label}
                </label>
                <input
                  id="edit-conn-stock-{field.key}"
                  type="text"
                  autocomplete="off"
                  autocapitalize="characters"
                  spellcheck="false"
                  placeholder={field.placeholder}
                  bind:value={stockValues[field.key]}
                  oninput={() => {
                    if (stockFieldErrors[field.key]) {
                      stockFieldErrors = { ...stockFieldErrors, [field.key]: undefined }
                    }
                  }}
                  aria-invalid={stockFieldErrors[field.key] ? true : undefined}
                  class="w-full px-2.5 py-1.5 text-xs font-mono text-center border rounded-md bg-background text-text-main focus:outline-none {stockFieldErrors[
                    field.key
                  ]
                    ? 'border-error focus:border-error'
                    : 'border-border focus:border-primary'}"
                />
              </div>
            {/each}
          </div>
          {#each STOCK_FIELDS as field (field.key)}
            {#if stockFieldErrors[field.key]}
              <p class="mt-1 text-xs text-error">{stockFieldErrors[field.key]}</p>
            {/if}
          {/each}
          <p class="mt-1 text-[11px] text-text-subtle">
            Shorthand works (15M, 500k). Changing the amounts resets the usage baseline to now;
            leaving them as-is keeps it. Clear all three to stop tracking. Remaining stock is
            estimated from gateway usage.
          </p>
        </div>
      {/if}

      {#if connection.email}
        <div>
          <span class="block text-xs font-medium text-text-muted mb-1">Email</span>
          <p class="text-xs text-text-main font-medium">{formatEmailLabel(connection.email, $emailPrivacy)}</p>
        </div>
      {/if}

      {#if !isOAuth}
        <div>
          <label class="block text-xs font-medium text-text-muted mb-1" for="edit-conn-key">
            API (leave blank to keep the key on file)
          </label>
          <div class="flex gap-2">
            <input
              id="edit-conn-key"
              type="password"
              autocomplete="off"
              spellcheck="false"
              placeholder={credentialPlaceholder(connection)}
              bind:value={apiKey}
              oninput={resetKeyCheck}
              class="min-w-0 flex-1 px-2.5 py-1.5 text-xs border border-border rounded-md bg-background text-text-main focus:outline-none focus:border-primary"
            />
            <button
              type="button"
              onclick={checkReplacementKey}
              disabled={!apiKey.trim() || isCheckingKey || isSaving}
              class="shrink-0 px-2.5 py-1.5 text-xs font-semibold rounded-[8px] bg-surface-2 hover:bg-surface-3 text-text-main border border-border disabled:opacity-50 cursor-pointer"
            >
              {isCheckingKey ? 'Checking' : 'Check'}
            </button>
          </div>
          {#if keyCheck === 'valid'}
            <p class="mt-1.5 text-xs text-emerald-600 dark:text-emerald-400">The provider accepted this key.</p>
          {:else if keyCheck === 'unsupported'}
            <p class="mt-1.5 text-xs text-text-subtle">
              This provider has no key check, so the new key is saved unverified.
            </p>
          {:else if keyError}
            <p class="mt-1.5 text-xs text-red-500">{keyError}</p>
          {/if}
        </div>
      {/if}

      <div>
        <label class="block text-xs font-medium text-text-muted mb-1" for="edit-conn-priority">Priority</label>
        <input
          id="edit-conn-priority"
          type="number"
          min="1"
          bind:value={priority}
          class="w-full px-2.5 py-1.5 text-xs border border-border rounded-md bg-background text-text-main focus:outline-none focus:border-primary"
        />
      </div>

      <div>
        <label class="flex items-center gap-2 text-xs text-text-main">
          <input
            type="checkbox"
            checked={ignoreRateLimit}
            onchange={() => (ignoreRateLimit = !ignoreRateLimit)}
            class="accent-primary"
          />
          <span class="font-medium">Ignore rate limit</span>
        </label>
        <p class="mt-1 text-[11px] text-text-subtle">
          Keep serving this connection while its rate-limit cooldown is active, instead of waiting
          the window out. Model locks and OAuth re-login parks still apply.
        </p>
      </div>

      {#if isCodex && codexCatalog.length > 0}
        <div>
          <span class="mb-1 block text-xs font-medium text-text-muted">
            Models this account may serve
          </span>
          <p class="mb-2 text-[11px] text-text-subtle">
            Leave every box unchecked to let this account serve the whole catalogue.
          </p>
          <div
            class="max-h-40 space-y-1 overflow-y-auto rounded-md border border-border bg-background p-2"
          >
            {#each codexCatalog as id (id)}
              <label class="flex items-center gap-2 text-xs text-text-main">
                <input
                  type="checkbox"
                  checked={enabledModels.includes(id)}
                  onchange={() => toggleCodexModel(id)}
                  class="accent-primary"
                />
                <span class="font-mono">{id}</span>
              </label>
            {/each}
          </div>
        </div>
      {/if}

      {#if testStatus}
        <div class="text-xs {testStatus === 'ok' ? 'text-green-500' : 'text-red-500'}">
          {testStatus === 'ok' ? 'Connection valid!' : testError || 'Test failed'}
        </div>
      {/if}

    </div>

  {#snippet footer()}
    <div class="flex w-full items-center justify-between">
      <button
        type="button"
        onclick={testConnection}
        disabled={isTesting}
        class="px-3 py-1.5 text-xs font-semibold rounded-[8px] bg-surface-2 hover:bg-surface-3 text-text-main border border-border flex items-center gap-1.5 cursor-pointer disabled:opacity-50"
      >
        {#if testSpinner}
          <span class="material-symbols-outlined text-sm {isTesting ? 'animate-spin' : ''}">
            {isTesting ? 'progress_activity' : 'science'}
          </span>
        {/if}
        {isTesting ? 'Testing...' : testLabel}
      </button>

      <div class="flex gap-2">
        <button
          type="button"
          onclick={onClose}
          class="px-3 py-1.5 text-xs font-semibold rounded-[8px] bg-surface-2 hover:bg-surface-3 text-text-main border border-border cursor-pointer"
        >
          Cancel
        </button>
        <button
          type="button"
          onclick={save}
          disabled={isSaving}
          class="px-3 py-1.5 text-xs font-semibold rounded-[8px] bg-brand-500 hover:bg-brand-600 text-white shadow-sm disabled:opacity-50 cursor-pointer"
        >
          {isSaving ? 'Saving...' : 'Save'}
        </button>
      </div>
    </div>
  {/snippet}
</Modal>