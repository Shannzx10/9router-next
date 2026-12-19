<script lang="ts">
  // Port of upstream src/app/(dashboard)/dashboard/providers/[id]/AddApiKeyModal.js
  // Single/Bulk add, credential label per provider, Check (validate) button,
  // Priority + Proxy Pool, provider-specific sub-forms (Azure, Cloudflare
  // Workers AI, Ollama host, Region) and Save/Cancel footer.
  import { untrack } from 'svelte'
  import Button from '../../lib/ui/Button.svelte'
  import Modal from '../../lib/ui/Modal.svelte'
  import { api, type CreateConnectionPayload, type ProxyPool } from '../../api/client'
  import { PROVIDER_CATALOG, isProviderCatalogLoaded, loadProviderCatalog } from '../../lib/providers'
  import { planBulkAdd } from '../../lib/bulk-add'
  import {
    defaultTokenStockForModel,
    formatTokenAmount,
    parseTokenAmount,
  } from './tokenStock'

  interface Props {
    isOpen: boolean
    providerId?: string
    providerName?: string
    /** Custom OpenAI/Anthropic-compatible node — asks for a default model. */
    isCompatible?: boolean
    isAnthropic?: boolean
    /** Names of already saved connections, so bulk auto-naming never collides. */
    existingNames?: string[]
    /** Prefilled connection name (e.g. the model tab the key is added from). */
    defaultName?: string
    /** Model pin written to every key added here (per-key model tab). */
    defaultEnabledModels?: string[]
    /**
     * Catalog models of a per-key provider (each key unlocks one model).
     * Non-empty turns on the model dropdown + token-stock fields; the tab
     * the modal was opened from preselects via defaultEnabledModels.
     */
    perKeyModels?: { id: string; name: string }[]
    /** Provider sells prepaid token stock (Hoonify): show the stock fields. */
    stockTracked?: boolean
    proxyPools?: ProxyPool[]
    /** Save error reported by the parent. */
    error?: string
    onClose: () => void
    onSubmit: (payload: CreateConnectionPayload) => Promise<void> | void
    onBulkDone?: () => void
  }

  let {
    isOpen,
    providerId = '',
    providerName = '',
    isCompatible = false,
    isAnthropic = false,
    existingNames = [],
    defaultName = '',
    defaultEnabledModels = [],
    perKeyModels = [],
    stockTracked = false,
    proxyPools = [],
    error = '',
    onClose,
    onSubmit,
    onBulkDone,
  }: Props = $props()

  const NONE_PROXY_POOL_VALUE = '__none__'
  const BULK_PLACEHOLDER = 'name1|sk-key1\nname2|sk-key2\nsk-key-only-auto-named'

  // Field styling follows the house form look: bordered fields on the page
  // background, so they stay readable inside the tinted section boxes.
  const labelCls = 'block text-sm font-medium text-text-main mb-1.5'
  const inputCls =
    'w-full px-3 py-2 text-sm text-text-main bg-background rounded-lg border border-border placeholder:text-text-muted/70 focus:outline-none focus:border-primary transition-colors'
  const selectWrapCls = 'relative'
  const selectCls =
    'w-full px-3 py-2 pr-10 text-sm text-text-main bg-background border border-border rounded-lg appearance-none focus:outline-none focus:border-primary transition-colors cursor-pointer'

  // The modal stays mounted while closed, so on a direct page load this
  // derived used to evaluate against the still-empty catalog array and
  // freeze: the provider's auth type, website, regions and AWS form
  // stayed unset for the whole session. Read the settled flag so the
  // item resolves once the shared catalog load lands (same pattern as
  // the provider pages).
  let catalogReady = $state(isProviderCatalogLoaded())

  $effect(() => {
    if (catalogReady) return
    loadProviderCatalog().then(
      () => (catalogReady = true),
      () => (catalogReady = true)
    )
  })

  // Provider-specific branches (upstream AddApiKeyModal).
  let catalogItem = $derived.by(() => {
    void catalogReady
    return PROVIDER_CATALOG.find((p) => p.id === providerId)
  })
  let providerAuthType = $derived(catalogItem?.authType || '')
  let providerAuthHint = $derived(catalogItem?.authHint || '')
  let providerWebsite = $derived(catalogItem?.website || '')
  let isCookie = $derived(providerAuthType === 'cookie' || catalogItem?.category === 'webCookie')
  // A browser-login provider stores a pasted session credential, not an API key.
  // The dashboard probe dispatcher already branches on authType 'cookie'
  // (connection_probe.go), so persisting 'apikey' here made every cookie
  // provider take the wrong probe path. Both submit paths read this one value.
  let connectionAuthType = $derived(isCompatible ? 'compatible' : isCookie ? 'cookie' : 'apikey')
  let isOllamaLocal = $derived(providerId === 'ollama-local')
  let isMistral = $derived(providerId === 'mistral')
  let formMistralUsageType = $state<'vibe' | 'api'>('vibe')
  let isXaiApiKey = $derived(providerId === 'xai' && !isCookie)
  let isAzure = $derived(providerId === 'azure')
  let isCloudflareAi = $derived(providerId === 'cloudflare-ai')
  // Gate on the catalog flag, not the provider id: keying off `providerId === 'bedrock'`
  // silently left every later AWS entry with no way to enter a profile at all.
  let usesAwsCredentialForm = $derived(catalogItem?.credentialForm === 'aws')
  let providerRegions = $derived(catalogItem?.regions || null)
  // opendesign pairs a runtime key with a separate account sign-in (control key)
  // for the Design Plan allowance; the control key is sealed into providerSpecificData.
  let isOpenDesign = $derived(providerId === 'opendesign')
  let formOpenDesignControlKey = $state('')

  // DeepSeek's credential is a userToken, not a cookie, so it gets its own
  // label — the field holds a token and calling it a cookie would send the
  // operator to the wrong place in DevTools.
  let isDeepSeekWeb = $derived(providerId === 'deepseek-web')
  let credentialLabel = $derived(
    isMistral && formMistralUsageType === 'vibe'
      ? 'Vibe API Key'
      : isDeepSeekWeb
        ? 'User Token'
        : isCookie
          ? 'Cookie Value'
          : providerId === 'qoder'
            ? 'Personal Access Token (PAT)'
            : 'API Key'
  )
  let credentialPlaceholder = $derived(
    isMistral && formMistralUsageType === 'vibe'
      ? 'API Key from chat.mistral.ai/code/extensions'
      : isDeepSeekWeb
        ? 'the userToken from chat.deepseek.com localStorage'
      : isCookie
        ? providerId === 'grok-web'
          ? 'sso=xxxxx... or just the raw value'
          : providerId === 'gemini-web'
            ? '__Secure-1PSID=...; __Secure-1PSIDTS=...'
            : 'eyJhbGciOi...'
        : isXaiApiKey
          ? 'xai-...'
          : providerId === 'qoder'
            ? 'pt-...'
            : usesAwsCredentialForm
              ? 'AWS secret access key'
              : ''
  )
  let modalTitle = $derived(`Add ${providerName || providerId} ${credentialLabel}`)

  // Form state (single mode)
  let mode = $state<'single' | 'bulk'>('single')
  let formName = $state('')
  let formApiKey = $state('')
  let formDefaultModel = $state('')
  let formPriority = $state(1)
  let formProxyPoolId = $state(NONE_PROXY_POOL_VALUE)
  let formIgnoreRateLimit = $state(false)
  let formOllamaHostUrl = $state('')
  let azureData = $state({
    azureEndpoint: '',
    apiVersion: '2024-10-01-preview',
    deployment: '',
    organization: '',
  })
  let cloudflareAccountId = $state('')
  let region = $state('')
  // The AWS region lives here rather than in the shared `region` state: it is a
  // credential-scoped setting, not one of the catalog's fixed region choices, and the
  // AWS form has to keep working for a provider that declares no `regions` list.
  let awsData = $state({ accessKeyId: '', sessionToken: '', profile: '', region: '' })
  // In profile/SSO mode the connection carries no API key at all — the credential lives
  // in the local AWS config. Declared after awsData so the dependency is real rather
  // than a forward reference.
  let apiKeyOptionalWith = $derived(catalogItem?.apiKeyOptionalWith || '')
  let credentialIsOptional = $derived(apiKeyOptionalWith === 'profile' && awsData.profile.trim())

  let validating = $state(false)
  let validation = $state<'success' | 'failed' | null>(null)
  /** Set when the backend has no probe for this provider — no Valid/Invalid claim. */
  let validationNote = $state('')
  let saving = $state(false)
  /** The throwaway-browser sign-in is running, or its outcome. */
  let browserLogin = $state<'running' | 'done' | 'failed' | null>(null)
  let browserLoginNote = $state('')
  /** The session read out of a browser that was already signed in. */
  let chromeImport = $state<'running' | 'done' | 'failed' | null>(null)
  let chromeImportNote = $state('')
  /** The site's own session cookie, for the providers whose WAF reads one. */
  let formDeepSeekCookie = $state('')

  // Bulk state
  let bulkText = $state('')
  let bulkResult = $state<{ success: number; failed: number } | null>(null)

  // Per-key providers (Hoonify): the key being added unlocks exactly one
  // catalog model, chosen here — preselected from the model tab the modal
  // was opened from — and carries a token stock recorded at creation. The
  // stock fields prefill with the $10 subscription formula for the chosen
  // model; switching model re-prefills only while the operator has not
  // typed their own amounts, and clearing all three fields opts out of
  // stock tracking entirely.
  let isPerKey = $derived(perKeyModels.length > 0)
  let selectedModelId = $state('')
  let stockInput = $state('')
  let stockOutput = $state('')
  let stockCache = $state('')
  let stockEdited = $state(false)
  let nameEdited = $state(false)
  let stockError = $state('')

  function applyStockDefaults(modelId: string) {
    const defaults = defaultTokenStockForModel(modelId)
    stockInput = defaults ? formatTokenAmount(defaults.input) : ''
    stockOutput = defaults ? formatTokenAmount(defaults.output) : ''
    stockCache = defaults ? formatTokenAmount(defaults.cache) : ''
  }

  function handleModelChange(modelId: string) {
    selectedModelId = modelId
    stockError = ''
    if (!stockEdited) applyStockDefaults(modelId)
    if (!nameEdited) {
      formName = perKeyModels.find((m) => m.id === modelId)?.name ?? formName
    }
  }

  /**
   * The tokenStock block for providerSpecificData, or undefined when the
   * operator cleared all three fields (no tracking). A partially filled or
   * unparseable set is an error, never a silently dropped stock. Baseline
   * is creation time with zero usage; the backend re-stamps it on create.
   */
  function buildTokenStock(): Record<string, unknown> | undefined | null {
    const raw = [stockInput, stockOutput, stockCache]
    if (raw.every((v) => !v.trim())) return undefined
    const parsed = raw.map((v) => parseTokenAmount(v))
    if (parsed.some((v) => v === null)) return null
    const [input, output, cache] = parsed as number[]
    if (input + output + cache === 0) return null
    return {
      input,
      output,
      cache,
      baselineAt: new Date().toISOString(),
      baselineUsage: { input: 0, output: 0, cache: 0 },
    }
  }

  /** Per-key fields merged into providerSpecificData for both save paths. */
  function perKeySpecificData(): Record<string, unknown> | undefined | null {
    if (!stockTracked || !selectedModelId) return undefined
    const tokenStock = buildTokenStock()
    if (tokenStock === null) return null
    return {
      enabledModels: [selectedModelId],
      ...(tokenStock ? { tokenStock } : {}),
    }
  }

  let bulkPlaceholder = $derived(
    isCloudflareAi
      ? 'name1|sk-key1|acc123456\nname2|sk-key2|def789012\nsk-key-only-auto-named'
      : providerId === 'qoder'
        ? 'name1|pt-xxxxx\nname2|pt-yyyyy\npt-only-auto-named'
        : BULK_PLACEHOLDER
  )

  // Reset once per open. resetForm reads the very state it seeds
  // (selectedModelId, formName, catalogItem, the default* props), so
  // without untrack those reads become effect dependencies: picking a
  // model in the per-key dropdown re-ran the reset and snapped the
  // selection back to the tab default — the dropdown looked dead.
  $effect(() => {
    if (isOpen) {
      untrack(() => resetForm())
    }
  })

  function resetForm() {
    mode = 'single'
    formMistralUsageType = 'vibe'
    formName = defaultName || (isMistral ? 'Mistral Vibe' : '')
    formApiKey = ''
    formDefaultModel = ''
    formPriority = 1
    formProxyPoolId = NONE_PROXY_POOL_VALUE
    formIgnoreRateLimit = false
    formOllamaHostUrl = ''
    azureData = { azureEndpoint: '', apiVersion: '2024-10-01-preview', deployment: '', organization: '' }
    cloudflareAccountId = ''
    region = catalogItem?.defaultRegion || catalogItem?.regions?.[0]?.id || ''
    awsData = { accessKeyId: '', sessionToken: '', profile: '', region: region }
    validating = false
    validation = null
    validationNote = ''
    saving = false
    bulkText = ''
    bulkResult = null
    stockEdited = false
    nameEdited = false
    stockError = ''
    selectedModelId =
      perKeyModels.find((m) => m.id === defaultEnabledModels[0])?.id ?? perKeyModels[0]?.id ?? ''
    applyStockDefaults(selectedModelId)
    if (isPerKey && !formName) {
      formName = perKeyModels.find((m) => m.id === selectedModelId)?.name ?? ''
    }
  }

  function buildProviderSpecificData(): Record<string, unknown> | undefined {
    if (isMistral) {
      return { usageLane: formMistralUsageType }
    }
    if (isOllamaLocal && formOllamaHostUrl.trim()) {
      return { baseUrl: formOllamaHostUrl.trim() }
    }
    if (isAzure) {
      return {
        azureEndpoint: azureData.azureEndpoint,
        apiVersion: azureData.apiVersion,
        deployment: azureData.deployment,
        organization: azureData.organization,
      }
    }
    if (usesAwsCredentialForm) {
      return {
        accessKeyId: awsData.accessKeyId.trim(),
        profile: awsData.profile.trim(),
        // The session token is a credential, so it is written but never echoed back to
        // the edit form. A static ASIA… key without it fails with a clear message.
        ...(awsData.sessionToken.trim() ? { sessionToken: awsData.sessionToken.trim() } : {}),
        ...(awsData.region.trim() ? { region: awsData.region.trim() } : {}),
      }
    }
    if (isCloudflareAi) {
      return { accountId: cloudflareAccountId }
    }
    if (providerRegions && region) {
      return { region }
    }
    if (providerId === 'deepseek-web' && formDeepSeekCookie.trim()) {
      // The site's own session cookie. It is a credential: the WAF reads it,
      // and the server seals it with the rest.
      return { deepSeekCookie: formDeepSeekCookie.trim() }
    }
    if (isOpenDesign && formOpenDesignControlKey.trim()) {
      // Dual-key auth: the runtime key lives in apiKey; the account sign-in
      // control key (vela_ctrl_…) goes into providerSpecificData so the usage
      // plane can read the Design Plan allowance without touching model traffic.
      return { controlKey: formOpenDesignControlKey.trim() }
    }
    return undefined
  }

  /** Compatible nodes carry their pinned model as providerSpecificData.assignedModel. */
  function providerSpecificDataForSave(): Record<string, unknown> | undefined | null {
    const base = buildProviderSpecificData()
    const assignedModel = isCompatible ? formDefaultModel.trim() : ''
    const perKey = perKeySpecificData()
    if (perKey === null) return null
    const merged = {
      ...(base || {}),
      ...(assignedModel ? { assignedModel } : {}),
      ...(perKey || {}),
    }
    return Object.keys(merged).length ? merged : undefined
  }

  async function runValidation(): Promise<boolean> {
    validating = true
    validationNote = ''
    try {
      const res = await api.validateProvider({
        provider: providerId,
        apiKey: formApiKey,
        providerSpecificData: buildProviderSpecificData(),
      })
      if (!res.supported) {
        validation = null
        validationNote = 'Auto-check is not available for this provider — the key is saved as-is.'
        return false
      }
      validation = res.valid ? 'success' : 'failed'
      validationNote = res.valid ? '' : res.error || 'Invalid API key'
      return res.valid
    } catch (err) {
      validation = 'failed'
      validationNote = err instanceof Error ? err.message : String(err)
      return false
    } finally {
      validating = false
    }
  }

  async function handleValidate() {
    await runValidation()
  }

  /**
   * Open a throwaway browser, sign in to Gemini Web there, and take the
   * session it captured.
   *
   * The browser closes and its profile is deleted as soon as the session is
   * read, so nothing is left running that could rotate the same cookies the
   * router is about to use. That is the whole reason this exists: a session
   * taken from a browser that keeps running is a session that expires, and
   * a sign-out that looks unexplained.
   */
  async function handleBrowserLogin() {
    browserLogin = 'running'
    browserLoginNote = 'A browser window is opening — sign in to Google there. It closes by itself.'
    try {
      const res = await api.geminiWebBrowserLogin()
      formApiKey = res.cookie
      browserLogin = 'done'
      browserLoginNote = 'Signed in. The cookie is filled in below — save the connection.'
      validation = null
      validationNote = ''
    } catch (err) {
      browserLogin = 'failed'
      browserLoginNote = err instanceof Error ? err.message : String(err)
    }
  }

  /**
   * Open a throwaway browser, sign in to DeepSeek Web there, and take the
   * credential it captured.
   *
   * DeepSeek's credential is two things: the userToken the API authenticates
   * with, and the site's own cookies the WAF reads. Only a real sign-in
   * issues the first, and only a browser running the WAF's JavaScript
   * challenge renews the second — so the browser sign-in is what makes
   * refreshing the credential a button instead of a DevTools ritual.
   *
   * The browser closes and its profile is deleted as soon as the credential
   * is read, so nothing is left running that could rotate the same session
   * the router is about to use.
   */
  async function handleDeepSeekBrowserLogin() {
    browserLogin = 'running'
    browserLoginNote = 'A browser window is opening — sign in to DeepSeek there. It closes by itself.'
    try {
      const res = await api.deepSeekWebBrowserLogin()
      formApiKey = res.userToken
      formDeepSeekCookie = res.cookie
      browserLogin = 'done'
      browserLoginNote = 'Signed in. The credential is filled in below — save the connection.'
      validation = null
      validationNote = ''
    } catch (err) {
      browserLogin = 'failed'
      browserLoginNote = err instanceof Error ? err.message : String(err)
    }
  }


  /**
   * Read the credential out of a browser that is already signed in to
   * DeepSeek.
   *
   * This is the convenient way in, and it is the one that matches how the
   * credential is actually held: the site keeps the API's userToken in
   * localStorage and the WAF's cookie in the cookie jar, and a browser the
   * operator is already signed in to has both.
   *
   * The trade is the one the server states: a browser that is running keeps
   * the same session the router renews, and the two cancel each other out.
   */
  async function handleDeepSeekChromeImport() {
    chromeImport = 'running'
    chromeImportNote = 'Reading the browser…'
    try {
      const res = await api.deepSeekWebImportChrome()
      formApiKey = res.userToken
      formDeepSeekCookie = res.cookie
      chromeImport = 'done'
      chromeImportNote = res.warning || 'The credential is filled in below — save the connection.'
      validation = null
      validationNote = ''
    } catch (err) {
      chromeImport = 'failed'
      chromeImportNote = err instanceof Error ? err.message : String(err)
    }
  }
  /**
   * Read the session out of a browser that is already signed in.
   *
   * This is the convenient way in, and it carries a trade the throwaway
   * browser does not: a browser that is running keeps rotating the same
   * session this router renews, and the two cancel each other out. The
   * server says so when it finds one, and the note is shown here.
   */
  async function handleChromeImport() {
    chromeImport = 'running'
    chromeImportNote = 'Reading the browser…'
    try {
      const res = await api.geminiWebImportChrome()
      formApiKey = res.cookie
      chromeImport = 'done'
      chromeImportNote = res.warning || 'The session is filled in below — save the connection.'
      validation = null
      validationNote = ''
    } catch (err) {
      chromeImport = 'failed'
      chromeImportNote = err instanceof Error ? err.message : String(err)
    }
  }

  /**
   * Save is blocked the same way upstream blocks it. The API key is required except when
   * the provider declares a `profile` stand-in and one was typed: in that mode the key
   * lives in the local AWS config and there is nothing to paste.
   */
  let saveDisabled = $derived(
    saving ||
      (!isOllamaLocal && !formName.trim()) ||
      (!credentialIsOptional && !formApiKey.trim()) ||
      (isCompatible && !formDefaultModel.trim()) ||
      (isAzure && (!azureData.azureEndpoint || !azureData.deployment || !azureData.organization)) ||
      (isCloudflareAi && !cloudflareAccountId.trim()) ||
      // Static mode needs both halves of the key pair; profile mode needs a name to
      // resolve, and the API key becomes optional there.
      (usesAwsCredentialForm &&
        (credentialIsOptional
          ? !awsData.profile.trim() || !awsData.region.trim()
          : !awsData.accessKeyId.trim() || !awsData.region.trim()))
  )

  async function handleSubmit(e: SubmitEvent) {
    e.preventDefault()
    if (saveDisabled) return
    const providerSpecificData = providerSpecificDataForSave()
    if (providerSpecificData === null) {
      stockError =
        'Token stock needs all three amounts (like 2M / 1M / 15M), or clear all three to skip tracking.'
      return
    }
    stockError = ''
    saving = true
    try {
      // Validate before saving so the connection gets a real test status.
      const isValid = await runValidation()
      await onSubmit({
        provider: providerId,
        authType: connectionAuthType,
        name: formName.trim(),
        apiKey: formApiKey,
        priority: formPriority,
        proxyPoolId: formProxyPoolId === NONE_PROXY_POOL_VALUE ? null : formProxyPoolId,
        ignoreRateLimit: formIgnoreRateLimit,
        testStatus: isValid ? 'active' : 'unknown',
        providerSpecificData,
        ...(isCompatible ? { defaultModel: formDefaultModel.trim() } : {}),
      })
    } finally {
      saving = false
    }
  }

  async function handleBulkSubmit() {
    const plan = planBulkAdd(bulkText.split('\n'), existingNames, { isCloudflareAi })
    if (!plan.length) return
    const perKey = perKeySpecificData()
    if (perKey === null) {
      stockError =
        'Token stock needs all three amounts (like 2M / 1M / 15M), or clear all three to skip tracking.'
      return
    }
    stockError = ''
    saving = true
    bulkResult = null
    let success = 0
    let failed = 0
    for (const entry of plan) {
      try {
        // Validate each key so bulk-added connections get a real status too.
        const res = await api.validateProvider({
          provider: providerId,
          apiKey: entry.apiKey,
          ...(entry.providerSpecificData ? { providerSpecificData: entry.providerSpecificData } : {}),
        })
        await api.createConnection({
          provider: providerId,
          authType: connectionAuthType,
          name: entry.name,
          apiKey: entry.apiKey,
          priority: 1,
          ignoreRateLimit: formIgnoreRateLimit,
          testStatus: res.supported && res.valid ? 'active' : 'unknown',
          providerSpecificData: {
            ...entry.providerSpecificData,
            ...(perKey || {}),
          },
        })
        success += 1
      } catch {
        failed += 1
      }
    }
    saving = false
    bulkResult = { success, failed }
    if (success > 0) onBulkDone?.()
  }
</script>

<form onsubmit={handleSubmit}>
<Modal {isOpen} {onClose} title={modalTitle} icon="vpn_key" size="md">
        <!-- Mode switcher -->
        <div class="mb-4 grid grid-cols-2 gap-1 rounded-[10px] bg-surface-2 p-1">
          <button
            type="button"
            onclick={() => {
              mode = 'single'
              bulkResult = null
            }}
            class="cursor-pointer rounded-[8px] py-1.5 text-xs font-semibold transition-colors {mode === 'single'
              ? 'bg-brand-500 text-white shadow-sm'
              : 'text-text-muted hover:text-text-main'}"
          >
            Single
          </button>
          <button
            type="button"
            onclick={() => {
              mode = 'bulk'
              bulkResult = null
            }}
            class="cursor-pointer rounded-[8px] py-1.5 text-xs font-semibold transition-colors {mode === 'bulk'
              ? 'bg-brand-500 text-white shadow-sm'
              : 'text-text-muted hover:text-text-main'}"
          >
            Bulk Add
          </button>
        </div>

        {#if isPerKey}
          <!-- Per-key model + token stock: applies to the single key and to
               every key in a bulk paste alike, so it sits above both modes. -->
          <div class="mb-4 rounded-lg border border-border bg-surface-2/40 p-3">
            <div class="flex items-center gap-1.5">
              <span class="material-symbols-outlined text-[16px] text-text-muted">smart_toy</span>
              <span class="text-xs font-semibold text-text-main">Model{stockTracked ? ' & token stock' : ''}</span>
            </div>
            <div class="mt-3">
              <label for="connModel" class={labelCls}>Model for this key</label>
              <div class={selectWrapCls}>
                <select
                  id="connModel"
                  value={selectedModelId}
                  onchange={(e) => handleModelChange(e.currentTarget.value)}
                  class={selectCls}
                >
                  {#each perKeyModels as m (m.id)}
                    <option value={m.id}>{m.name}</option>
                  {/each}
                </select>
                <div class="absolute inset-y-0 right-0 flex items-center pr-3 pointer-events-none text-text-muted">
                  <span class="material-symbols-outlined text-[20px]">expand_more</span>
                </div>
              </div>
            </div>
            {#if stockTracked}
            <div class="mt-3 grid grid-cols-3 gap-2">
              <div>
                <label for="stockInput" class={labelCls}>Input</label>
                <input
                  id="stockInput"
                  type="text"
                  inputmode="decimal"
                  bind:value={stockInput}
                  oninput={() => { stockEdited = true; stockError = '' }}
                  placeholder="2M"
                  class="{inputCls} px-2.5 text-center font-mono"
                />
              </div>
              <div>
                <label for="stockOutput" class={labelCls}>Output</label>
                <input
                  id="stockOutput"
                  type="text"
                  inputmode="decimal"
                  bind:value={stockOutput}
                  oninput={() => { stockEdited = true; stockError = '' }}
                  placeholder="1M"
                  class="{inputCls} px-2.5 text-center font-mono"
                />
              </div>
              <div>
                <label for="stockCache" class={labelCls}>Cache</label>
                <input
                  id="stockCache"
                  type="text"
                  inputmode="decimal"
                  bind:value={stockCache}
                  oninput={() => { stockEdited = true; stockError = '' }}
                  placeholder="15M"
                  class="{inputCls} px-2.5 text-center font-mono"
                />
              </div>
            </div>
            {#if stockError}
              <p class="mt-2 text-xs font-medium text-red-600 dark:text-red-400" role="alert">{stockError}</p>
            {:else}
              <p class="mt-2 text-[11px] leading-relaxed text-text-muted">
                Prefilled with the $10 plan for this model (one block, remainder all-in
                cache ≫ input ≫ output). Edit freely, or clear all three to skip stock
                tracking. Remaining stock is estimated from gateway usage.
              </p>
            {/if}
            {/if}
          </div>
        {/if}

        {#if mode === 'bulk'}
            <div class="rounded-lg border border-border bg-surface-2/40 p-3">
              <div class="flex items-center gap-1.5">
                <span class="material-symbols-outlined text-[16px] text-text-muted">playlist_add</span>
                <span class="text-xs font-semibold text-text-main">Bulk add</span>
              </div>
              <p class="mt-2 text-xs text-text-muted">
                {#if isCloudflareAi}
                  One key per line. Format: <code>name|apiKey|accountId</code> or just <code>apiKey</code> (auto-named by index).
                {:else if providerId === 'qoder'}
                  One PAT per line. Format: <code>name|pt-...</code> or just <code>pt-...</code> (auto-named by index).
                {:else}
                  One key per line. Format: <code>name|apiKey</code> or just <code>apiKey</code> (auto-named by index).
                {/if}
              </p>
              <textarea
                class="mt-2 min-h-[140px] w-full resize-y rounded-lg border border-border bg-background p-3 font-mono text-xs text-text-main placeholder:text-text-muted/70 focus:border-primary focus:outline-none"
                placeholder={bulkPlaceholder}
                bind:value={bulkText}
              ></textarea>
              {#if bulkResult}
                {#if bulkResult.failed > 0}
                  <div class="mt-3 flex items-center gap-2 rounded-lg border border-amber-500/30 bg-amber-500/10 px-3 py-2">
                    <span class="material-symbols-outlined text-base text-amber-600 dark:text-amber-400">warning</span>
                    <p class="text-xs font-medium text-amber-600 dark:text-amber-400">
                      {bulkResult.success} added, {bulkResult.failed} failed
                    </p>
                  </div>
                {:else}
                  <div class="mt-3 flex items-center gap-2 rounded-lg border border-green-500/30 bg-green-500/10 px-3 py-2">
                    <span class="material-symbols-outlined text-base text-green-600 dark:text-green-400">check_circle</span>
                    <p class="text-xs font-medium text-green-600 dark:text-green-400">{bulkResult.success} added</p>
                  </div>
                {/if}
              {/if}
            </div>
        {:else}
              <div class="flex flex-col gap-3">
                <!-- Connection -->
                <div class="rounded-lg border border-border bg-surface-2/40 p-3">
                  <div class="flex items-center gap-1.5">
                    <span class="material-symbols-outlined text-[16px] text-text-muted">vpn_key</span>
                    <span class="text-xs font-semibold text-text-main">Connection</span>
                  </div>
                  <div class="mt-3 flex flex-col gap-4">
            {#if isMistral}
              <div class="flex flex-col gap-1.5">
                <span class={labelCls}>Usage Lane / Key Type</span>
                <div class="grid grid-cols-2 gap-2">
                  <button
                    type="button"
                    class="flex cursor-pointer flex-col items-start rounded-lg border p-2.5 text-left transition-all {formMistralUsageType === 'vibe' ? 'border-primary bg-primary/10 ring-1 ring-primary' : 'border-border bg-background hover:bg-surface-3'}"
                    onclick={() => {
                      formMistralUsageType = 'vibe'
                      if (!formName || formName === 'Mistral API') formName = 'Mistral Vibe'
                    }}
                  >
                    <div class="flex items-center gap-1.5 font-medium text-xs text-text-main">
                      <span class="size-2 rounded-full bg-purple-500"></span>
                      Vibe API Key
                    </div>
                    <span class="text-[11px] text-text-muted mt-0.5">$300/mo quota (Vibe Code)</span>
                  </button>
                  <button
                    type="button"
                    class="flex cursor-pointer flex-col items-start rounded-lg border p-2.5 text-left transition-all {formMistralUsageType === 'api' ? 'border-primary bg-primary/10 ring-1 ring-primary' : 'border-border bg-background hover:bg-surface-3'}"
                    onclick={() => {
                      formMistralUsageType = 'api'
                      if (!formName || formName === 'Mistral Vibe') formName = 'Mistral API'
                    }}
                  >
                    <div class="flex items-center gap-1.5 font-medium text-xs text-text-main">
                      <span class="size-2 rounded-full bg-blue-500"></span>
                      Standard API Key
                    </div>
                    <span class="text-[11px] text-text-muted mt-0.5">Pay-as-you-go per token (PAYG)</span>
                  </button>
                </div>
                <div class="text-xs text-text-muted mt-0.5">
                  {#if formMistralUsageType === 'vibe'}
                    💡 Get key at: <a href="https://chat.mistral.ai/code/extensions" target="_blank" rel="noopener noreferrer" class="text-primary hover:underline">chat.mistral.ai/code/extensions</a> (Advanced section)
                  {:else}
                    💡 Get key at: <a href="https://console.mistral.ai/api-keys" target="_blank" rel="noopener noreferrer" class="text-primary hover:underline">console.mistral.ai/api-keys</a>
                  {/if}
                </div>
              </div>
            {/if}

            <div>
              <label for="connName" class={labelCls}>
                Name <span class="text-red-500">*</span>
              </label>
              <input
                id="connName"
                type="text"
                required
                bind:value={formName}
                oninput={() => (nameEdited = true)}
                placeholder={isOllamaLocal ? 'Ollama Local' : 'Production Key'}
                class={inputCls}
              />
            </div>

            {#if isOllamaLocal}
              <div class="flex gap-2">
                <div class="flex-1">
                  <label for="ollamaHost" class={labelCls}>Ollama Host URL</label>
                  <input
                    id="ollamaHost"
                    type="text"
                    bind:value={formOllamaHostUrl}
                    placeholder="http://localhost:11434"
                    class="{inputCls} font-mono"
                  />
                </div>
                <div class="pt-8">
                  <Button variant="secondary" onclick={handleValidate} disabled={validating || saving}>
                    {validating ? 'Checking...' : 'Check'}
                  </Button>
                </div>
              </div>
            {:else}
              <div class="flex gap-2">
                <div class="flex-1">
                  <label for="connApiKey" class={labelCls}>
                    {credentialLabel}{#if credentialIsOptional}<span class="text-text-muted text-xs font-normal"> (optional in profile mode)</span>{/if}
                  </label>
                  <input
                    id="connApiKey"
                    type={isCookie ? 'text' : 'password'}
                    required={!credentialIsOptional}
                    bind:value={formApiKey}
                    placeholder={credentialPlaceholder}
                    class="{inputCls} font-mono"
                  />
                </div>
                <div class="pt-8">
                  <Button
                    variant="secondary"
                    onclick={handleValidate}
                    disabled={!formApiKey || validating || saving}
                  >
                    {validating ? 'Checking...' : 'Check'}
                  </Button>
                </div>
              </div>
            {/if}

            {#if validation === 'success' || validation === 'failed'}
              {#if validation === 'success'}
                <div class="flex items-start gap-2 rounded-lg border border-green-500/30 bg-green-500/10 px-3 py-2">
                  <span class="material-symbols-outlined shrink-0 text-base text-green-600 dark:text-green-400">check_circle</span>
                  <p class="text-xs font-medium text-green-600 dark:text-green-400">
                    Valid{#if validationNote}<span class="font-normal text-text-muted"> — {validationNote}</span>{/if}
                  </p>
                </div>
              {:else}
                <div class="flex items-start gap-2 rounded-lg border border-red-500/30 bg-red-500/10 px-3 py-2">
                  <span class="material-symbols-outlined shrink-0 text-base text-red-600 dark:text-red-400">error</span>
                  <p class="break-words text-xs font-medium text-red-600 dark:text-red-400">
                    Invalid{#if validationNote}<span class="font-normal"> — {validationNote}</span>{/if}
                  </p>
                </div>
              {/if}
            {:else if validationNote}
              <p class="break-words text-xs text-text-muted">{validationNote}</p>
            {/if}
                  </div>
                </div>

            {#if usesAwsCredentialForm}
              <div class="flex flex-col gap-3 rounded-lg border border-border bg-surface-2/40 p-3">
                <div class="flex items-center gap-1.5">
                  <span class="material-symbols-outlined text-[16px] text-text-muted">cloud</span>
                  <span class="text-xs font-semibold text-text-main">AWS Bedrock Credentials</span>
                </div>
                <div>
                  <label for="awsAccessKeyId" class={labelCls}>Access Key ID</label>
                  <input
                    id="awsAccessKeyId"
                    type="text"
                    bind:value={awsData.accessKeyId}
                    placeholder="AKIA… / ASIA…"
                    class="{inputCls} font-mono"
                  />
                </div>
                <div>
                  <label for="awsSessionToken" class={labelCls}>Session Token</label>
                  <input
                    id="awsSessionToken"
                    type="password"
                    bind:value={awsData.sessionToken}
                    placeholder="Only for temporary (ASIA…) keys"
                    class="{inputCls} font-mono"
                  />
                </div>
                <div>
                  <label for="awsProfile" class={labelCls}>Profile</label>
                  <input
                    id="awsProfile"
                    type="text"
                    bind:value={awsData.profile}
                    placeholder="Name from ~/.aws/config"
                    class="{inputCls} font-mono"
                  />
                </div>
                <div>
                  <label for="awsRegion" class={labelCls}>Region</label>
                  <input
                    id="awsRegion"
                    type="text"
                    bind:value={awsData.region}
                    placeholder="us-east-1"
                    class="{inputCls} font-mono"
                  />
                </div>
                <p class="text-xs text-text-muted mt-2">
                  SSO / profile (recommended): fill in Profile and Region, leave the API key empty,
                  then run <code>aws sso login --profile &lt;name&gt;</code> — credentials refresh
                  automatically. Static keys: put the AWS secret access key above and the key id
                  here, adding a Session Token for temporary keys. A profile, if set, takes
                  precedence over static keys.
                </p>
              </div>
            {/if}

            {#if isXaiApiKey}
              <p class="text-xs text-text-muted">
                Use a direct xAI API key from console.x.ai. This is separate from Grok Build OAuth.
              </p>
            {/if}
            {#if isCookie && providerAuthHint}
              <div class="flex gap-2.5 rounded-lg border border-border bg-surface-2/40 p-3">
                <span class="material-symbols-outlined mt-0.5 shrink-0 text-[16px] text-text-muted">info</span>
                <p class="min-w-0 text-xs leading-relaxed text-text-muted">
                  {providerAuthHint}
                  {#if providerWebsite}
                    {' '}
                    <a href={providerWebsite} target="_blank" rel="noopener noreferrer" class="text-primary underline">
                      Open {providerWebsite.replace(/^https?:\/\//, '')}
                    </a>
                  {/if}
                </p>
              </div>
            {/if}

            {#if providerId === 'gemini-web'}
              <!--
                The warning is here rather than only in the catalog hint because
                this is where the credential is pasted, and the mistake it warns
                about is the one that signs the account out. Sectioned like the
                DeepSeek box below: the throwaway browser first, then the two
                manual alternatives.
              -->
              <div class="rounded-lg border border-warning/40 bg-warning/10 p-3">
                <div class="flex items-center gap-1.5">
                  <span class="material-symbols-outlined text-[16px] text-warning">warning</span>
                  <span class="text-xs font-semibold text-text-main">Sign in through a throwaway browser</span>
                </div>
                <p class="text-xs text-text-muted mt-2">
                  Google rotates <span class="font-mono">__Secure-1PSIDTS</span> every few minutes, and the
                  session is bound to it. A browser that is still open keeps rotating the same session this
                  router is about to use, and the two cancel each other out — which signs the account out. The
                  button below opens a browser with a profile of its own, reads the session out of it, then
                  closes it and deletes the profile, so nothing is left running that could rotate it.
                </p>
                <div class="mt-3">
                  <Button
                    type="button"
                    variant="secondary"
                    fullWidth
                    onclick={handleBrowserLogin}
                    disabled={browserLogin === 'running'}
                  >
                    {browserLogin === 'running' ? 'Waiting for the sign-in...' : 'Open a throwaway browser'}
                  </Button>
                </div>
                {#if browserLoginNote}
                  <p
                    class="text-xs mt-2 {browserLogin === 'failed' ? 'text-red-500' : 'text-text-muted'}"
                  >
                    {browserLoginNote}
                  </p>
                {/if}
                <div class="mt-3 flex flex-col gap-3 border-t border-warning/20 pt-3">
                  <div>
                    <p class="text-xs font-semibold text-text-main">No browser to open?</p>
                    <p class="text-xs text-text-muted mt-0.5">
                      Open an Incognito window instead, sign in, copy the whole cookie header
                      (DevTools → Application → Cookies, including
                      <span class="font-mono">__Secure-1PSIDTS</span>), then close the Incognito window
                      <span class="font-semibold">without signing out</span>.
                    </p>
                  </div>
                  <div>
                    <p class="text-xs font-semibold text-text-main">Already signed in a browser?</p>
                    <p class="text-xs text-text-muted mt-0.5">
                      Read the session out of it instead — that browser is running,
                      so it keeps rotating the same session and the two will cancel each other out. Close it
                      first, or use the throwaway browser above.
                    </p>
                    <div class="mt-2">
                      <Button
                        type="button"
                        variant="secondary"
                        onclick={handleChromeImport}
                        disabled={chromeImport === 'running'}
                      >
                        {chromeImport === 'running' ? 'Reading the browser...' : 'Read it from an open browser'}
                      </Button>
                    </div>
                    {#if chromeImportNote}
                      <p
                        class="text-xs mt-2 {chromeImport === 'failed' ? 'text-red-500' : 'text-text-muted'}"
                      >
                        {chromeImportNote}
                      </p>
                    {/if}
                  </div>
                </div>
                <p class="text-xs text-text-muted mt-3 border-t border-warning/20 pt-3">
                  To run the router without renewing anything at all, set
                  <span class="font-mono">GEMINI_WEB_ROTATION=off</span> in the environment.
                </p>
              </div>
            {/if}

            {#if providerId === 'deepseek-web'}
              <!--
                DeepSeek's credential is two halves, and only a browser can
                produce them: the userToken the API authenticates with, and
                the site's own cookies the WAF reads. The warning is here
                rather than only in the catalog hint because this is where the
                credential is pasted. The box is sectioned — what the
                throwaway browser does, then the two manual alternatives —
                so the wall of warnings reads as steps instead of prose.
              -->
              <div class="rounded-lg border border-warning/40 bg-warning/10 p-3">
                <div class="flex items-center gap-1.5">
                  <span class="material-symbols-outlined text-[16px] text-warning">warning</span>
                  <span class="text-xs font-semibold text-text-main">Sign in through a throwaway browser</span>
                </div>
                <p class="text-xs text-text-muted mt-2">
                  The API authenticates with a <span class="font-mono">userToken</span> that only a real
                  sign-in issues — there is no refresh token to exchange — and the site's WAF reads a cookie
                  that only a browser running its JavaScript challenge renews. The button below opens a
                  browser with a profile of its own, reads both out of it, then closes it and deletes the
                  profile, so nothing is left running that could rotate them.
                </p>
                <div class="mt-3">
                  <Button
                    type="button"
                    variant="secondary"
                    fullWidth
                    onclick={handleDeepSeekBrowserLogin}
                    disabled={browserLogin === 'running'}
                  >
                    {browserLogin === 'running' ? 'Waiting for the sign-in...' : 'Open a throwaway browser'}
                  </Button>
                </div>
                {#if browserLoginNote}
                  <p
                    class="text-xs mt-2 {browserLogin === 'failed' ? 'text-red-500' : 'text-text-muted'}"
                  >
                    {browserLoginNote}
                  </p>
                {/if}
                <div class="mt-3 flex flex-col gap-3 border-t border-warning/20 pt-3">
                  <div>
                    <p class="text-xs font-semibold text-text-main">No browser to open?</p>
                    <p class="text-xs text-text-muted mt-0.5">
                      Open an Incognito window instead, sign in to
                      chat.deepseek.com, copy the <span class="font-mono">userToken</span> from DevTools →
                      Application → Local Storage, and copy the cookie header from DevTools → Application →
                      Cookies, then close the Incognito window
                      <span class="font-semibold">without signing out</span>.
                    </p>
                  </div>
                  <div>
                    <p class="text-xs font-semibold text-text-main">Already signed in a browser?</p>
                    <p class="text-xs text-text-muted mt-0.5">
                      Read the credential out of it instead — that browser is
                      running, so it keeps the same session and the two will cancel each other out. Close it
                      first, or use the throwaway browser above.
                    </p>
                    <div class="mt-2">
                      <Button
                        type="button"
                        variant="secondary"
                        onclick={handleDeepSeekChromeImport}
                        disabled={chromeImport === 'running'}
                      >
                        {chromeImport === 'running' ? 'Reading the browser...' : 'Read it from an open browser'}
                      </Button>
                    </div>
                    {#if chromeImportNote}
                      <p
                        class="text-xs mt-2 {chromeImport === 'failed' ? 'text-red-500' : 'text-text-muted'}"
                      >
                        {chromeImportNote}
                      </p>
                    {/if}
                  </div>
                </div>
              </div>
            {/if}

            {#if providerId === 'deepseek-web' || isOpenDesign}
              <div class="flex flex-col gap-4 rounded-lg border border-border bg-surface-2/40 p-3">
                <div class="flex items-center gap-1.5">
                  <span class="material-symbols-outlined text-[16px] text-text-muted">cookie</span>
                  <span class="text-xs font-semibold text-text-main">Session credential</span>
                </div>
            {#if providerId === 'deepseek-web'}
              <div>
                <label for="connDeepSeekCookie" class={labelCls}>
                  Session cookie <span class="text-text-muted text-xs font-normal">(the site's own)</span>
                </label>
                <input
                  id="connDeepSeekCookie"
                  type="text"
                  bind:value={formDeepSeekCookie}
                  placeholder="ds_session_id=…; aws-waf-token=…"
                  class="{inputCls} font-mono"
                />
                <p class="text-xs text-text-muted mt-1">
                  The WAF reads this cookie, so a request without it is a request the site does not
                  recognise. It is sealed with the rest of the credential.
                </p>
              </div>
            {/if}
            {#if isOpenDesign}
              <div>
                <label for="connOpenDesignControlKey" class={labelCls}>
                  Control key <span class="text-text-muted text-xs font-normal">(vela_ctrl_…)</span>
                </label>
                <input
                  id="connOpenDesignControlKey"
                  type="text"
                  bind:value={formOpenDesignControlKey}
                  placeholder="vela_ctrl_live_…"
                  class="{inputCls} font-mono"
                />
                <p class="text-xs text-text-muted mt-1">
                  Account sign-in key for the Design Plan allowance read. It never touches model
                  traffic; it is stored in provider-specific data only.
                </p>
              </div>
            {/if}
              </div>
            {/if}

            <!-- Routing holds only conditional fields (Region, Default
                 Model, the Ollama host note); for providers where none
                 of them apply the box rendered as an empty shell, so it
                 only exists when at least one field does. -->
            {#if providerRegions || isCompatible || isOllamaLocal}
            <div class="flex flex-col gap-4 rounded-lg border border-border bg-surface-2/40 p-3">
              <div class="flex items-center gap-1.5">
                <span class="material-symbols-outlined text-[16px] text-text-muted">route</span>
                <span class="text-xs font-semibold text-text-main">Routing</span>
              </div>
            {#if providerRegions}
              <div>
                <label for="connRegion" class={labelCls}>Region</label>
                <div class={selectWrapCls}>
                  <select
                    id="connRegion"
                    bind:value={region}
                    class={selectCls}
                  >
                    {#each providerRegions as r (r.id)}
                      <option value={r.id}>{r.label}</option>
                    {/each}
                  </select>
                  <div class="absolute inset-y-0 right-0 flex items-center pr-3 pointer-events-none text-text-muted">
                    <span class="material-symbols-outlined text-[20px]">expand_more</span>
                  </div>
                </div>
              </div>
            {/if}

            {#if isCompatible}
              <div>
                <label for="connDefaultModel" class={labelCls}>
                  Default Model <span class="text-red-500">*</span>
                </label>
                <input
                  id="connDefaultModel"
                  type="text"
                  bind:value={formDefaultModel}
                  placeholder={isAnthropic ? 'claude-3-5-sonnet-latest' : 'gpt-4o-mini'}
                  class="{inputCls} font-mono"
                />
              </div>
            {/if}

            {#if isOllamaLocal}
              <p class="text-xs text-text-muted">
                Leave blank to use <code>http://localhost:11434</code>. For remote Ollama, enter the full host URL (e.g. <code>http://192.168.1.10:11434</code>).
              </p>
            {/if}
            </div>
            {/if}

            {#if isCloudflareAi}
              <div class="flex flex-col gap-3 rounded-lg border border-border bg-surface-2/40 p-3">
                <div class="flex items-center gap-1.5">
                  <span class="material-symbols-outlined text-[16px] text-text-muted">public</span>
                  <span class="text-xs font-semibold text-text-main">Cloudflare Workers AI</span>
                </div>
                <div>
                  <label for="cfAccountId" class={labelCls}>Account ID</label>
                  <input
                    id="cfAccountId"
                    type="text"
                    bind:value={cloudflareAccountId}
                    placeholder="abc123def456..."
                    class="{inputCls} font-mono"
                  />
                </div>
                <p class="text-xs text-text-muted mt-2">
                  Find your Account ID in the right sidebar of
                  <a href="https://dash.cloudflare.com" target="_blank" rel="noopener noreferrer" class="text-primary underline"
                    >dash.cloudflare.com</a
                  >
                </p>
              </div>
            {/if}

            {#if isAzure}
              <div class="rounded-lg border border-border bg-surface-2/40 p-3">
                <div class="flex items-center gap-1.5">
                  <span class="material-symbols-outlined text-[16px] text-text-muted">window</span>
                  <span class="text-xs font-semibold text-text-main">Azure OpenAI Configuration</span>
                </div>
                <div class="mt-3 flex flex-col gap-3">
                  <div>
                    <label for="azureEndpoint" class={labelCls}>Azure Endpoint</label>
                    <input
                      id="azureEndpoint"
                      type="text"
                      bind:value={azureData.azureEndpoint}
                      placeholder="https://your-resource.openai.azure.com"
                      class="{inputCls} font-mono"
                    />
                  </div>
                  <div>
                    <label for="azureDeployment" class={labelCls}>Deployment Name</label>
                    <input
                      id="azureDeployment"
                      type="text"
                      bind:value={azureData.deployment}
                      placeholder="gpt-4"
                      class="{inputCls} font-mono"
                    />
                  </div>
                  <div>
                    <label for="azureApiVersion" class={labelCls}>API Version</label>
                    <input
                      id="azureApiVersion"
                      type="text"
                      bind:value={azureData.apiVersion}
                      placeholder="2024-10-01-preview"
                      class="{inputCls} font-mono"
                    />
                  </div>
                  <div>
                    <label for="azureOrganization" class={labelCls}>Organization</label>
                    <input
                      id="azureOrganization"
                      type="text"
                      bind:value={azureData.organization}
                      placeholder="Organization ID"
                      class="{inputCls} font-mono"
                    />
                  </div>
                </div>
              </div>
            {/if}

            {#if error}
              <div class="rounded-lg border border-red-500/30 bg-red-500/10 px-3 py-2">
                <p class="break-words text-xs text-red-600 dark:text-red-400" role="alert">{error}</p>
              </div>
            {/if}

            <div class="flex flex-col gap-4 rounded-lg border border-border bg-surface-2/40 p-3">
              <div class="flex items-center gap-1.5">
                <span class="material-symbols-outlined text-[16px] text-text-muted">tune</span>
                <span class="text-xs font-semibold text-text-main">Serving</span>
              </div>
            {#if isCompatible}
              <p class="text-xs text-text-muted">
                Enter the model ID exactly as your compatible endpoint expects it. This model will be saved as the
                connection default.
              </p>
            {/if}

            <div>
              <label for="connPriority" class={labelCls}>Priority</label>
              <input
                id="connPriority"
                type="number"
                min="1"
                bind:value={formPriority}
                class={inputCls}
              />
            </div>

            <div>
              <label for="connProxyPool" class={labelCls}>Proxy Pool</label>
              <div class={selectWrapCls}>
                <select
                  id="connProxyPool"
                  bind:value={formProxyPoolId}
                  class={selectCls}
                >
                  <option value={NONE_PROXY_POOL_VALUE}>None</option>
                  {#each proxyPools as pool (pool.id)}
                    <option value={pool.id}>{pool.name}</option>
                  {/each}
                </select>
                <div class="absolute inset-y-0 right-0 flex items-center pr-3 pointer-events-none text-text-muted">
                  <span class="material-symbols-outlined text-[20px]">expand_more</span>
                </div>
              </div>
            </div>

            {#if proxyPools.length === 0}
              <p class="text-xs text-text-muted">
                No active proxy pools available. Create one in Proxy Pools page first.
              </p>
            {/if}

            <div>
              <label class="flex items-center gap-2 text-xs text-text-main">
                <input
                  type="checkbox"
                  checked={formIgnoreRateLimit}
                  onchange={() => (formIgnoreRateLimit = !formIgnoreRateLimit)}
                  class="accent-primary"
                />
                <span class="font-medium">Ignore rate limit</span>
              </label>
              <p class="mt-1 text-[11px] text-text-subtle">
                Keep serving this connection while its rate-limit cooldown is active, instead of
                waiting the window out. Model locks and OAuth re-login parks still apply.
              </p>
            </div>
            </div>
              </div>
        {/if}

  {#snippet footer()}
    {#if mode === 'bulk'}
      <Button onclick={onClose} variant="secondary">Cancel</Button>
      <Button onclick={handleBulkSubmit} disabled={saving || !bulkText.trim()}>
        {saving ? 'Adding...' : 'Add All Keys'}
      </Button>
    {:else}
      <Button onclick={onClose} variant="secondary">Cancel</Button>
      <Button type="submit" disabled={saveDisabled}>
        {saving ? 'Saving...' : 'Save'}
      </Button>
    {/if}
  {/snippet}
</Modal>
</form>
