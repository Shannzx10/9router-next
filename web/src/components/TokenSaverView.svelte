<script lang="ts">
  import { onMount, onDestroy } from 'svelte'
  import Toggle from '../lib/ui/Toggle.svelte'
  import Modal from '../lib/ui/Modal.svelte'
  import ConfirmModal from '../lib/ui/ConfirmModal.svelte'
  import Button from '../lib/ui/Button.svelte'
  import { copyToClipboard } from '../lib/clipboard'
  import { api, type Settings } from '../api/client'

  interface Props {
    settings?: Settings
    onRefresh?: () => void
  }

  let { settings = {}, onRefresh }: Props = $props()

  // State
  let rtkEnabled = $state(true)
  let rtkMode = $state<'simple' | 'advance'>('simple')
  let rtkIntensity = $state<'minimal' | 'standard' | 'aggressive'>('standard')
  let rtkMaxLines = $state(100)
  let rtkMaxChars = $state(8000)
  let rtkDeduplicate = $state(true)
  let rtkCategories = $state<Record<string, boolean>>({
    git: true,
    build: true,
    test: true,
    package: true,
    docker: true,
    system: true,
  })
  let rtkFilters = $state<Record<string, boolean>>({})
  let rtkFiltersList = $state<
    Array<{
      id: string
      label: string
      category: string
      description: string
      priority: number
      enabled: boolean
    }>
  >([])
  let rtkFiltersLoading = $state(false)
  let rtkRawRetention = $state<'never' | 'failures' | 'always'>('never')
  // Cross-turn tool-output dedup: a tool result identical to an earlier one in
  // the same conversation is replaced by a short reference to it.
  let toolDedupEnabled = $state(false)
  // Context compaction: tool outputs behind the protected head and tail fold
  // into head/tail stubs once the request outgrows the model's budget.
  let compactEnabled = $state(false)
  // Safe deterministic cleanup: blank-line runs merge, trailing line
  // whitespace goes, duplicate system prompts drop; fenced code stays intact.
  let safeCleanupEnabled = $state(false)

  // RTK Test Bench State
  let rtkTestInput = $state('')
  let rtkTestLoading = $state(false)
  let rtkTestResult = $state<{
    originalTokens: number
    compressedTokens: number
    savedTokens: number
    savedPct: number
    text: string
    detectedCategory: string
    techniquesUsed: string[]
  } | null>(null)

  let headroomEnabled = $state(false)
  let headroomAutostart = $state(false)
  // The engine is the in-process one by default, so compression works without
  // the Python proxy installed. The value is only "external" once an operator
  // picks it, which is why the state default matches the backend default.
  let headroomEngine = $state<'builtin' | 'external'>('builtin')
  let headroomUrl = $state('http://localhost:8787')
  let headroomTimeoutMs = $state(3000)
  let headroomStatus = $state<{
    installed: boolean
    running: boolean
    python: string | null
    loading: boolean
    localUrl?: boolean
    canStart?: boolean
    managedPid?: number | null
    path?: string | null
    version?: string | null
    engine?: 'builtin' | 'external'
  }>({
    installed: false,
    running: false,
    python: null,
    loading: true,
  })

  let isHeadroomModalOpen = $state(false)
  let headroomActionLoading = $state(false)
  let headroomActionError = $state('')

  let headroomExtras = $state<{
    version: string | null
    extras: { code: boolean; ml: boolean }
    available: string[]
    loading: boolean
  }>({
    version: null,
    extras: { code: false, ml: false },
    available: ['code', 'ml'],
    loading: false,
  })

  let pendingExtras = $state<string[]>([])
  let extrasActionLoading = $state(false)
  let extrasActionError = $state('')
  let removingExtra = $state<string | null>(null)
  let installLog = $state('')
  let extrasConfirm = $state<{
    title: string
    message: string
    confirmText: string
    variant: 'primary' | 'danger'
    onConfirm: () => void
  } | null>(null)

  let codeAware = $state(false)
  let kompress = $state(true)
  let restartingProxy = $state(false)
  let logPollInterval: ReturnType<typeof setInterval> | null = null

  let cavemanEnabled = $state(false)
  let cavemanMode = $state<'simple' | 'advance'>('simple')
  let cavemanLevel = $state('full')
  let cavemanAutoClarity = $state(true)
  let cavemanLanguage = $state('en')
  let cavemanInputMode = $state(false)
  let cavemanPreserveKeywords = $state('')

  // Caveman Preview & Test State
  let cavemanPromptPreview = $state('')
  let cavemanPreviewLoading = $state(false)
  let cavemanTestInput = $state('')
  let cavemanTestLoading = $state(false)
  let cavemanTestResult = $state<{
    text: string
    originalTokens: number
    compressedTokens: number
    savedPct: number
  } | null>(null)

  let ponytailEnabled = $state(false)
  let ponytailLevel = $state('full')
  let adhdEnabled = $state(false)
  let adhdLevel = $state('full')
  // A user-authored system prompt, separate from the built-in style savers:
  // house style, language, a coding convention. Prefix is the first thing the
  // model reads; suffix is its last word, which is what survives a turn of
  // untrusted content.
  let systemPromptEnabled = $state(false)
  let reaAllowEnabled = $state(false)
  let systemPromptPrefix = $state('')
  let systemPromptSuffix = $state('')
  let semanticCacheEnabled = $state(false)
  // Exact-match response cache: its own switch, reachable without the
  // semantic one — identical requests replay without a provider call.
  let promptCacheEnabled = $state(false)
  let semanticCacheTTL = $state('1440')
  let semanticCacheMaxEntries = $state('1000')
  let locale = $state('en')

  // Collapsible Card States (Compact by default)
  let rtkExpanded = $state(false)
  let cavemanExpanded = $state(false)
  let ponytailExpanded = $state(false)
  let headroomExpanded = $state(false)
  let adhdExpanded = $state(false)
  let showRecommendedGuide = $state(false)
  let recommendedApplied = $state(false)

  async function applyRecommendedPreset() {
    rtkEnabled = true
    cavemanEnabled = true
    cavemanLevel = 'full'
    adhdEnabled = false
    adhdLevel = 'full'
    ponytailEnabled = false
    headroomEnabled = false
    headroomAutostart = false

    await patchSetting({
      rtkEnabled: true,
      cavemanEnabled: true,
      cavemanLevel: 'full',
      adhdEnabled: false,
      adhdLevel: 'full',
      ponytailEnabled: false,
      headroomEnabled: false,
      headroomAutostart: false,
    })

    recommendedApplied = true
    setTimeout(() => {
      recommendedApplied = false
    }, 3000)
  }

  // Collapsible Filter Categories in RTK Advance mode
  let expandedFilterCategories = $state<Record<string, boolean>>({
    git: true,
    build: false,
    test: false,
    package: false,
    docker: false,
    system: false,
  })

  let copiedInstallCmd = $state(false)
  let copiedLabel = $state('')
  let systemPromptSaved = $state(false)
  let rtkTestError = $state('')
  let cavemanTestError = $state('')

  const WENYAN_LOCALES = ['zh', 'zh-CN', 'zh-TW']
  const CAVEMAN_LEVELS = [
    { id: 'lite', label: 'Lite', desc: 'Drop filler, keep grammar' },
    { id: 'full', label: 'Full', desc: 'Drop articles, fragments OK' },
    { id: 'ultra', label: 'Ultra', desc: 'Telegraphic, max compression' },
    { id: 'wenyan-lite', label: '文 Lite', desc: 'Classical Chinese, light compression', wenyan: true },
    { id: 'wenyan', label: '文 Full', desc: 'Maximum 文言文, 80-90% reduction', wenyan: true },
    { id: 'wenyan-ultra', label: '文 Ultra', desc: 'Extreme classical compression', wenyan: true },
  ]

  const PONYTAIL_LEVELS = [
    { id: 'lite', label: 'Lite', desc: 'Build asked, name lazier option' },
    { id: 'full', label: 'Full', desc: 'Ladder enforced: stdlib/native first' },
    { id: 'ultra', label: 'Ultra', desc: 'YAGNI extremist, deletion first' },
  ]

  const ADHD_LEVELS = [
    { id: 'full', label: 'Full', desc: '10 Rules' },
    { id: 'lite', label: 'Lite', desc: 'Compact' },
  ]

  let isWenyanLocale = $derived(WENYAN_LOCALES.includes(locale))
  let visibleCavemanLevels = $derived(
    isWenyanLocale ? CAVEMAN_LEVELS : CAVEMAN_LEVELS.filter((lvl) => !lvl.wenyan)
  )

  let headroomRunning = $derived(!!headroomStatus.running)
  // The status answers "is compression running", not "is a process running".
  // The built-in engine has no process, so a proxy-derived label read
  // "Not installed" on an instance that was compressing every request — the
  // opposite of the truth. The engine decides the wording, and the process
  // state only matters for the external engine that has one.
  //
  // The toggle gates the whole thing: this row renders whether or not
  // compression is switched on, so a built-in engine with the toggle off must
  // not read "Active" — nothing is being compressed on that request path.
  let headroomActive = $derived(
    headroomEnabled && (headroomEngine === 'external' ? headroomRunning : true)
  )
  let headroomStatusLabel = $derived(
    headroomStatus.loading
      ? 'Checking…'
      : headroomActive
        ? 'Active'
        : headroomStatus.localUrl !== false && !headroomStatus.installed
          ? 'Not installed'
          : headroomStatus.localUrl !== false
            ? 'Stopped'
            : 'External'
  )
  let headroomLocalUrl = $derived(headroomStatus.localUrl !== false)
  let headroomCanStart = $derived(!!headroomStatus.canStart)
  let headroomManaged = $derived(headroomLocalUrl && !!headroomStatus.managedPid)

  // Layer counts for the page header. Every switch belongs to exactly one
  // stage, so the summary answers "what is on" without scrolling the page.
  const INPUT_LAYERS = 5
  const OUTPUT_LAYERS = 3
  const CACHE_LAYERS = 2
  const HOOK_LAYERS = 2
  const TOTAL_LAYERS = INPUT_LAYERS + OUTPUT_LAYERS + CACHE_LAYERS + HOOK_LAYERS

  let inputLayersOn = $derived(
    [rtkEnabled, toolDedupEnabled, compactEnabled, safeCleanupEnabled, headroomEnabled].filter(Boolean)
      .length
  )
  let outputLayersOn = $derived(
    [cavemanEnabled, ponytailEnabled, adhdEnabled].filter(Boolean).length
  )
  let cacheLayersOn = $derived(
    [promptCacheEnabled, semanticCacheEnabled].filter(Boolean).length
  )
  let hookLayersOn = $derived([systemPromptEnabled, reaAllowEnabled].filter(Boolean).length)
  let activeLayers = $derived(inputLayersOn + outputLayersOn + cacheLayersOn + hookLayersOn)

  // Sync props from settings
  $effect(() => {
    if (settings) {
      if (typeof settings.rtkEnabled === 'boolean') rtkEnabled = settings.rtkEnabled
      if (settings.rtkMode === 'simple' || settings.rtkMode === 'advance') rtkMode = settings.rtkMode
      if (settings.rtkIntensity === 'minimal' || settings.rtkIntensity === 'standard' || settings.rtkIntensity === 'aggressive') rtkIntensity = settings.rtkIntensity
      if (typeof settings.rtkMaxLines === 'number' && settings.rtkMaxLines > 0) rtkMaxLines = settings.rtkMaxLines
      if (typeof settings.rtkMaxChars === 'number' && settings.rtkMaxChars > 0) rtkMaxChars = settings.rtkMaxChars
      if (typeof settings.rtkDeduplicate === 'boolean') rtkDeduplicate = settings.rtkDeduplicate
      if (settings.rtkCategories && typeof settings.rtkCategories === 'object') rtkCategories = { ...rtkCategories, ...settings.rtkCategories }
      if (settings.rtkFilters && typeof settings.rtkFilters === 'object') rtkFilters = { ...settings.rtkFilters }
      if (settings.rtkRawRetention === 'never' || settings.rtkRawRetention === 'failures' || settings.rtkRawRetention === 'always') rtkRawRetention = settings.rtkRawRetention
      if (typeof settings.toolDedupEnabled === 'boolean') toolDedupEnabled = settings.toolDedupEnabled
      if (typeof settings.compactEnabled === 'boolean') compactEnabled = settings.compactEnabled
      if (typeof settings.safeCleanupEnabled === 'boolean') safeCleanupEnabled = settings.safeCleanupEnabled

      if (typeof settings.headroomEnabled === 'boolean') headroomEnabled = settings.headroomEnabled
      if (typeof settings.headroomAutostart === 'boolean') headroomAutostart = settings.headroomAutostart
      // An absent engine means the settings row predates the field, which is the
      // built-in engine — the same default the backend normalizes to.
      if (settings.headroomEngine === 'external') headroomEngine = 'external'
      else if (settings.headroomEngine === 'builtin') headroomEngine = 'builtin'
      if (typeof settings.headroomUrl === 'string' && settings.headroomUrl) headroomUrl = settings.headroomUrl
      if (typeof settings.headroomTimeoutMs === 'number' && settings.headroomTimeoutMs > 0) {
        headroomTimeoutMs = settings.headroomTimeoutMs
      }
      if (typeof settings.headroomCodeAware === 'boolean') codeAware = settings.headroomCodeAware
      if (typeof settings.headroomKompress === 'boolean') kompress = settings.headroomKompress

      if (typeof settings.cavemanEnabled === 'boolean') cavemanEnabled = settings.cavemanEnabled
      if (settings.cavemanMode === 'simple' || settings.cavemanMode === 'advance') cavemanMode = settings.cavemanMode
      if (typeof settings.cavemanLevel === 'string' && settings.cavemanLevel) cavemanLevel = settings.cavemanLevel
      if (typeof settings.cavemanAutoClarity === 'boolean') cavemanAutoClarity = settings.cavemanAutoClarity
      if (typeof settings.cavemanLanguage === 'string' && settings.cavemanLanguage) cavemanLanguage = settings.cavemanLanguage
      if (typeof settings.cavemanInputMode === 'boolean') cavemanInputMode = settings.cavemanInputMode
      if (typeof settings.cavemanPreserveKeywords === 'string') cavemanPreserveKeywords = settings.cavemanPreserveKeywords

      if (typeof settings.ponytailEnabled === 'boolean') ponytailEnabled = settings.ponytailEnabled
      if (typeof settings.ponytailLevel === 'string' && settings.ponytailLevel) ponytailLevel = settings.ponytailLevel
      if (typeof settings.adhdEnabled === 'boolean') adhdEnabled = settings.adhdEnabled
      if (typeof settings.adhdLevel === 'string' && settings.adhdLevel) adhdLevel = settings.adhdLevel
      if (typeof settings.systemPromptEnabled === 'boolean') systemPromptEnabled = settings.systemPromptEnabled
      if (typeof settings.reaAllowEnabled === 'boolean') reaAllowEnabled = settings.reaAllowEnabled
      if (typeof settings.systemPromptPrefix === 'string') systemPromptPrefix = settings.systemPromptPrefix
      if (typeof settings.systemPromptSuffix === 'string') systemPromptSuffix = settings.systemPromptSuffix
      if (typeof settings.semanticCacheEnabled === 'boolean') semanticCacheEnabled = settings.semanticCacheEnabled
      if (typeof settings.promptCacheEnabled === 'boolean') promptCacheEnabled = settings.promptCacheEnabled
      if (typeof settings.semanticCacheTTL === 'number' && settings.semanticCacheTTL > 0) semanticCacheTTL = String(settings.semanticCacheTTL)
      if (typeof settings.semanticCacheMaxEntries === 'number' && settings.semanticCacheMaxEntries > 0) semanticCacheMaxEntries = String(settings.semanticCacheMaxEntries)
    }
  })

  // Watch wenyan locale change
  $effect(() => {
    const current = CAVEMAN_LEVELS.find((lvl) => lvl.id === cavemanLevel)
    if (current?.wenyan && !isWenyanLocale) {
      cavemanLevel = 'ultra'
      patchSetting({ cavemanLevel: 'ultra' })
    }
  })

  async function patchSetting(patch: Partial<Settings>) {
    try {
      await api.updateSettings(patch)
      onRefresh?.()
    } catch (error) {
      console.log('Error updating setting:', error)
    }
  }

  async function handleToggleRTK(value: boolean) {
    rtkEnabled = value
    await patchSetting({ rtkEnabled: value })
  }

  function handleSetRtkMode(mode: 'simple' | 'advance') {
    rtkMode = mode
    patchSetting({ rtkMode: mode })
  }

  function handleSelectRtkIntensity(intensity: 'minimal' | 'standard' | 'aggressive') {
    rtkIntensity = intensity
    if (intensity === 'minimal') {
      rtkMaxLines = 200
      rtkMaxChars = 16000
    } else if (intensity === 'aggressive') {
      rtkMaxLines = 50
      rtkMaxChars = 4000
    } else {
      rtkMaxLines = 100
      rtkMaxChars = 8000
    }
    patchSetting({ rtkIntensity: intensity, rtkMaxLines, rtkMaxChars })
  }

  function handleRtkLimitsChange() {
    patchSetting({ rtkMaxLines, rtkMaxChars })
  }

  function handleToggleRtkDeduplicate(value: boolean) {
    rtkDeduplicate = value
    patchSetting({ rtkDeduplicate: value })
  }

  function handleToggleRtkCategory(cat: string) {
    const next = { ...rtkCategories, [cat]: !(rtkCategories[cat] !== false) }
    rtkCategories = next
    patchSetting({ rtkCategories: next })
  }

  function handleToggleIndividualFilter(filterId: string, currentCategory: string) {
    // If filterId is explicitly set, toggle it; otherwise it inherited from category
    const currentEnabled = rtkFilters[filterId] !== undefined
      ? rtkFilters[filterId]
      : (rtkCategories[currentCategory] !== false)
    const nextVal = !currentEnabled
    const nextFilters = { ...rtkFilters, [filterId]: nextVal }
    rtkFilters = nextFilters
    patchSetting({ rtkFilters: nextFilters })
  }

  function toggleFilterCategoryExpand(catKey: string) {
    expandedFilterCategories = {
      ...expandedFilterCategories,
      [catKey]: !expandedFilterCategories[catKey]
    }
  }

  function handleSelectRtkRetention(retention: 'never' | 'failures' | 'always') {
    rtkRawRetention = retention
    patchSetting({ rtkRawRetention: retention })
  }

  async function handleToggleToolDedup(value: boolean) {
    toolDedupEnabled = value
    await patchSetting({ toolDedupEnabled: value })
  }

  async function handleToggleCompact(value: boolean) {
    compactEnabled = value
    await patchSetting({ compactEnabled: value })
  }

  async function handleToggleSafeCleanup(value: boolean) {
    safeCleanupEnabled = value
    await patchSetting({ safeCleanupEnabled: value })
  }

  async function handleTogglePromptCache(value: boolean) {
    promptCacheEnabled = value
    await patchSetting({ promptCacheEnabled: value })
  }

  function handleSetRtkPreset(type: 'git' | 'test' | 'docker') {
    if (type === 'git') {
      rtkTestInput = `diff --git a/internal/tokensaver/rtk.go b/internal/tokensaver/rtk.go
index 89abcde..1234567 100644
--- a/internal/tokensaver/rtk.go
+++ b/internal/tokensaver/rtk.go
@@ -10,6 +10,12 @@
 func CompressText(s string) string {
-    return s
+    return CompressTextWithConfig(s, DefaultRTKConfig())
 }
@@ -40,6 +46,15 @@
+func DeduplicateLines(s string) (string, bool) {
+    // line collapse logic
+}`
    } else if (type === 'test') {
      rtkTestInput = `PASS src/components/TokenSaverView.test.ts
  ● Token Saver Settings
    ✓ should render simple and advance tabs (12 ms)
    ✓ should update intensity (8 ms)
FAIL src/api/client.test.ts
  ● API Client testRtk
    Expected status 200, received 500
    at Object.<anonymous> (src/api/client.test.ts:42:18)
    at runMicrotasks (<anonymous>)
    at processTicksAndRejections (node:internal/process/task_queues:95:5)
    at runNextTicks (node:internal/process/task_queues:64:3)
Test Suites: 1 failed, 1 passed, 2 total
Tests: 1 failed, 2 passed, 3 total
Snapshots: 0 total
Time: 2.456 s`
    } else if (type === 'docker') {
      rtkTestInput = `CONTAINER ID   IMAGE          COMMAND                  CREATED         STATUS         PORTS                    NAMES
a1b2c3d4e5f6   postgres:16    "docker-entrypoint.s…"   2 hours ago     Up 2 hours     0.0.0.0:5432->5432/tcp   db-primary
f6e5d4c3b2a1   redis:7-alpine "docker-entrypoint.s…"   2 hours ago     Up 2 hours     0.0.0.0:6379->6379/tcp   cache-redis
1234567890ab   nginx:alpine   "/docker-entrypoint.…"   2 hours ago     Up 2 hours     0.0.0.0:80->80/tcp       web-proxy`
    }
  }

  async function handleRunRtkTest() {
    if (!rtkTestInput.trim()) return
    rtkTestLoading = true
    rtkTestError = ''
    try {
      const res = await api.testRtk({
        text: rtkTestInput,
        config: {
          mode: rtkMode,
          intensity: rtkIntensity,
          maxLines: rtkMaxLines,
          maxChars: rtkMaxChars,
          deduplicate: rtkDeduplicate,
          categories: rtkCategories,
          rawRetention: rtkRawRetention,
        },
      })
      rtkTestResult = res
    } catch (e: any) {
      rtkTestError = e?.message || 'The compression test failed. Is the gateway reachable?'
      console.error('Failed to run RTK test', e)
    } finally {
      rtkTestLoading = false
    }
  }

  function handleSetCavemanMode(mode: 'simple' | 'advance') {
    cavemanMode = mode
    patchSetting({ cavemanMode: mode })
  }

  function handleToggleCavemanAutoClarity(value: boolean) {
    cavemanAutoClarity = value
    patchSetting({ cavemanAutoClarity: value })
  }

  function handleSelectCavemanLanguage(lang: string) {
    cavemanLanguage = lang
    patchSetting({ cavemanLanguage: lang })
    loadCavemanPreview()
  }

  function handleToggleCavemanInputMode(value: boolean) {
    cavemanInputMode = value
    patchSetting({ cavemanInputMode: value })
  }

  function handleCavemanPreserveKeywordsBlur() {
    patchSetting({ cavemanPreserveKeywords })
  }

  async function loadCavemanPreview() {
    cavemanPreviewLoading = true
    try {
      const res = await api.testCaveman({
        level: cavemanLevel,
        language: cavemanLanguage,
        mode: 'preview',
        text: '',
      })
      cavemanPromptPreview = res.text
    } catch (e) {
      console.error('Failed to load caveman preview', e)
    } finally {
      cavemanPreviewLoading = false
    }
  }

  function handleSetCavemanPreset(type: 'polite' | 'troubleshoot' | 'indonesia') {
    if (type === 'polite') {
      cavemanTestInput = 'Hello, can you please help me to write a quicksort algorithm in Go? Thank you very much!'
    } else if (type === 'troubleshoot') {
      cavemanTestInput = 'Hi there, could you please help me debug this database connection timeout issue? Thanks!'
    } else if (type === 'indonesia') {
      cavemanTestInput = 'Halo, tolong bantu saya untuk membuat function validasi email di Svelte. Terima kasih!'
    }
  }

  async function handleRunCavemanTest() {
    if (!cavemanTestInput.trim()) return
    cavemanTestError = ''
    cavemanTestLoading = true
    try {
      const res = await api.testCaveman({
        text: cavemanTestInput,
        level: cavemanLevel,
        language: cavemanLanguage,
        preserveKeywords: cavemanPreserveKeywords,
      })
      cavemanTestResult = res
    } catch (e: any) {
      cavemanTestError = e?.message || 'The prompt test failed. Is the gateway reachable?'
      console.error('Failed to run Caveman test', e)
    } finally {
      cavemanTestLoading = false
    }
  }

  async function handleToggleHeadroom(value: boolean) {
    const nextUrl = headroomUrl.trim() || 'http://localhost:8787'
    headroomUrl = nextUrl
    headroomEnabled = value
    // The engine is written with the toggle so the two never disagree: a saved
    // row with headroomEnabled true and an unset engine resolves to the
    // built-in engine on the backend, and the panel must show that same choice.
    await patchSetting({ headroomEnabled: value, headroomUrl: nextUrl, headroomEngine: headroomEngine })
  }
  async function handleHeadroomEngineChange(value: 'builtin' | 'external') {
    headroomEngine = value
    await patchSetting({ headroomEngine: value })
    refreshHeadroomStatus()
  }

  async function handleToggleHeadroomAutostart(value: boolean) {
    headroomAutostart = value
    await patchSetting({ headroomAutostart: value })
  }

  async function handleHeadroomUrlBlur() {
    const next = headroomUrl.trim() || 'http://localhost:8787'
    headroomUrl = next
    await patchSetting({ headroomUrl: next })
    refreshHeadroomStatus()
  }

  async function handleHeadroomTimeoutBlur() {
    const raw = Math.round(Number(headroomTimeoutMs))
    const next = Number.isFinite(raw) && raw > 0 ? raw : 3000
    headroomTimeoutMs = next
    await patchSetting({ headroomTimeoutMs: next })
  }

  async function refreshHeadroomStatus() {
    headroomStatus = { ...headroomStatus, loading: true }
    try {
      const data = await api.getHeadroomStatus()
      headroomStatus = {
        installed: !!data.installed,
        running: !!data.running,
        python: data.python ?? null,
        loading: false,
        localUrl: data.localUrl,
        canStart: data.canStart,
        managedPid: data.managedPid,
        path: data.path,
        version: data.version,
        engine: data.engine === 'external' ? 'external' : 'builtin',
      }
      if (!data.installed) {
        headroomExtras = {
          version: null,
          extras: { code: false, ml: false },
          available: ['code', 'ml'],
          loading: false,
        }
        pendingExtras = []
        return
      }
      try {
        const ed = await api.getHeadroomExtras()
        headroomExtras = {
          version: ed.version ?? null,
          extras: (ed.extras as { code: boolean; ml: boolean }) || { code: false, ml: false },
          available: ed.available || ['code', 'ml'],
          loading: false,
        }
        pendingExtras = []
      } catch {
        headroomExtras = {
          version: null,
          extras: { code: false, ml: false },
          available: ['code', 'ml'],
          loading: false,
        }
        pendingExtras = []
      }
    } catch {
      headroomStatus = {
        installed: false,
        running: false,
        python: null,
        loading: false,
      }
      headroomExtras = {
        version: null,
        extras: { code: false, ml: false },
        available: ['code', 'ml'],
        loading: false,
      }
      pendingExtras = []
    }
  }

  async function handleHeadroomStart() {
    headroomActionError = ''
    headroomActionLoading = true
    try {
      const res = await api.startHeadroom()
      if (res.error) throw new Error(res.error)
      await refreshHeadroomStatus()
    } catch (e: any) {
      headroomActionError = e.message || 'Failed to start proxy'
    } finally {
      headroomActionLoading = false
    }
  }

  async function handleHeadroomStop() {
    headroomActionLoading = true
    try {
      await api.stopHeadroom()
      await refreshHeadroomStatus()
    } catch (e: any) {
      headroomActionError = e.message || 'Failed to stop proxy'
    } finally {
      headroomActionLoading = false
    }
  }

  function togglePendingExtra(extra: string) {
    if (pendingExtras.includes(extra)) {
      pendingExtras = pendingExtras.filter((e) => e !== extra)
    } else {
      pendingExtras = [...pendingExtras, extra]
    }
  }

  function startLogPolling() {
    installLog = ''
    if (logPollInterval) clearInterval(logPollInterval)
    const tick = async () => {
      try {
        const d = await api.getHeadroomExtras(true)
        if (typeof d.log === 'string') installLog = d.log
      } catch {}
    }
    tick()
    logPollInterval = setInterval(tick, 1500)
  }

  function stopLogPolling() {
    if (logPollInterval) {
      clearInterval(logPollInterval)
      logPollInterval = null
    }
  }

  onDestroy(() => {
    stopLogPolling()
  })

  async function installExtrasConfirmed() {
    if (pendingExtras.length === 0) return
    extrasActionLoading = true
    extrasActionError = ''
    startLogPolling()
    try {
      const data = await api.installHeadroomExtras(pendingExtras)
      headroomExtras = {
        ...headroomExtras,
        version: data.version ?? headroomExtras.version,
        extras: (data.extras as { code: boolean; ml: boolean }) || headroomExtras.extras,
      }
      pendingExtras = []
    } catch (e: any) {
      extrasActionError = e.message || 'Install failed'
    } finally {
      stopLogPolling()
      extrasActionLoading = false
    }
  }

  async function removeExtraConfirmed(extra: string) {
    removingExtra = extra
    extrasActionError = ''
    startLogPolling()
    try {
      const data = await api.uninstallHeadroomExtras([extra])
      headroomExtras = {
        ...headroomExtras,
        version: data.version ?? headroomExtras.version,
        extras: (data.extras as { code: boolean; ml: boolean }) || headroomExtras.extras,
      }
    } catch (e: any) {
      extrasActionError = e.message || 'Remove failed'
    } finally {
      stopLogPolling()
      removingExtra = null
    }
  }

  function handleInstallExtras() {
    if (pendingExtras.length === 0) return
    if (pendingExtras.includes('ml')) {
      extrasConfirm = {
        title: 'Install [ml]',
        message: '[ml] downloads ~1 GB (torch + huggingface-hub). Continue?',
        confirmText: 'Install',
        variant: 'primary',
        onConfirm: installExtrasConfirmed,
      }
      return
    }
    installExtrasConfirmed()
  }

  function handleRemoveExtra(extra: string) {
    extrasConfirm = {
      title: `Remove [${extra}]`,
      message: `Remove [${extra}] and its packages?`,
      confirmText: 'Remove',
      variant: 'danger',
      onConfirm: () => removeExtraConfirmed(extra),
    }
  }

  async function toggleExtraActive(extra: string, value: boolean) {
    extrasActionError = ''
    if (extra === 'code') codeAware = value
    if (extra === 'ml') kompress = value
    const key = extra === 'code' ? 'headroomCodeAware' : 'headroomKompress'
    await patchSetting({ [key]: value })
    if (!headroomStatus.running) return
    restartingProxy = true
    try {
      const res = await api.restartHeadroom()
      if (res.error) throw new Error(res.error)
      await refreshHeadroomStatus()
    } catch (e: any) {
      extrasActionError = e.message || 'Restart failed'
    } finally {
      restartingProxy = false
    }
  }

  function handleToggleCaveman(value: boolean) {
    cavemanEnabled = value
    patchSetting({ cavemanEnabled: value })
  }

  function handleSelectCavemanLevel(levelId: string) {
    cavemanLevel = levelId
    patchSetting({ cavemanLevel: levelId })
    loadCavemanPreview()
  }

  function handleTogglePonytail(value: boolean) {
    ponytailEnabled = value
    patchSetting({ ponytailEnabled: value })
  }

  function handleSelectPonytailLevel(levelId: string) {
    ponytailLevel = levelId
    patchSetting({ ponytailLevel: levelId })
  }

  function handleToggleADHD(value: boolean) {
    adhdEnabled = value
    patchSetting({ adhdEnabled: value })
  }

  function handleSelectADHDLevel(levelId: string) {
    adhdLevel = levelId
    patchSetting({ adhdLevel: levelId })
  }

  function handleToggleSystemPrompt(value: boolean) {
    systemPromptEnabled = value
    patchSetting({ systemPromptEnabled: value })
  }

  function handleToggleReaAllow(value: boolean) {
    reaAllowEnabled = value
    patchSetting({ reaAllowEnabled: value })
  }

  async function saveSystemPrompt() {
    await patchSetting({
      systemPromptPrefix,
      systemPromptSuffix,
    })
    systemPromptSaved = true
    setTimeout(() => (systemPromptSaved = false), 2000)
  }

  function copyInstallCommand() {
    copyToClipboard('pip install "headroom-ai[proxy]"')
    copiedInstallCmd = true
    setTimeout(() => (copiedInstallCmd = false), 2000)
  }

  // Copy buttons are one tap from a phone with nothing else confirming the
  // action, so each one flips its own label for a moment.
  function copyWithFeedback(text: string, key: string) {
    copyToClipboard(text)
    copiedLabel = key
    setTimeout(() => {
      if (copiedLabel === key) copiedLabel = ''
    }, 1600)
  }

  onMount(async () => {
    try {
      const savedLocale = localStorage.getItem('9router-locale') || localStorage.getItem('locale')
      if (savedLocale) locale = savedLocale
    } catch {}

    try {
      const data = await api.getSettings()
      if (data) {
        rtkEnabled = data.rtkEnabled !== false
        if (data.rtkMode === 'simple' || data.rtkMode === 'advance') rtkMode = data.rtkMode
        if (data.rtkIntensity === 'minimal' || data.rtkIntensity === 'standard' || data.rtkIntensity === 'aggressive') rtkIntensity = data.rtkIntensity
        if (typeof data.rtkMaxLines === 'number' && data.rtkMaxLines > 0) rtkMaxLines = data.rtkMaxLines
        if (typeof data.rtkMaxChars === 'number' && data.rtkMaxChars > 0) rtkMaxChars = data.rtkMaxChars
        if (typeof data.rtkDeduplicate === 'boolean') rtkDeduplicate = data.rtkDeduplicate
        if (data.rtkCategories && typeof data.rtkCategories === 'object') rtkCategories = { ...rtkCategories, ...data.rtkCategories }
        if (data.rtkFilters && typeof data.rtkFilters === 'object') rtkFilters = { ...data.rtkFilters }
        if (data.rtkRawRetention === 'never' || data.rtkRawRetention === 'failures' || data.rtkRawRetention === 'always') rtkRawRetention = data.rtkRawRetention

        headroomEnabled = !!data.headroomEnabled
        headroomAutostart = data.headroomAutostart === true
        headroomUrl = data.headroomUrl || 'http://localhost:8787'
        // Same normalization as the settings effect: anything that is not the
        // external engine means the built-in one.
        headroomEngine = data.headroomEngine === 'external' ? 'external' : 'builtin'
        if (typeof data.headroomTimeoutMs === 'number') headroomTimeoutMs = data.headroomTimeoutMs
        codeAware = data.headroomCodeAware === true
        kompress = data.headroomKompress !== false

        cavemanEnabled = !!data.cavemanEnabled
        if (data.cavemanMode === 'simple' || data.cavemanMode === 'advance') cavemanMode = data.cavemanMode
        cavemanLevel = data.cavemanLevel || 'full'
        if (typeof data.cavemanAutoClarity === 'boolean') cavemanAutoClarity = data.cavemanAutoClarity
        if (typeof data.cavemanLanguage === 'string' && data.cavemanLanguage) cavemanLanguage = data.cavemanLanguage
        if (typeof data.cavemanInputMode === 'boolean') cavemanInputMode = data.cavemanInputMode
        if (typeof data.cavemanPreserveKeywords === 'string') cavemanPreserveKeywords = data.cavemanPreserveKeywords

        ponytailEnabled = !!data.ponytailEnabled
        ponytailLevel = data.ponytailLevel || 'full'
        adhdEnabled = !!data.adhdEnabled
        adhdLevel = data.adhdLevel || 'full'
      }
    } catch {}

    try {
      rtkFiltersLoading = true
      const res = await api.getRTKFilters()
      if (res && res.filters) {
        rtkFiltersList = res.filters
      }
    } catch (e) {
      console.log('Error fetching RTK filters:', e)
    } finally {
      rtkFiltersLoading = false
    }

    loadCavemanPreview()
    refreshHeadroomStatus()
  })
</script>

{#snippet statusChip(on: boolean, activeLabel: string)}
  <span
    class="rounded-full border px-2 py-0.5 text-[10px] font-semibold {on
      ? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-400'
      : 'border-border bg-surface-2 text-text-muted'}"
  >
    {on ? activeLabel : 'Disabled'}
  </span>
{/snippet}

<div class="flex min-w-0 flex-col gap-4">
  <!-- Page header. Same frame as the Usage, Quota and Providers pages: icon
       chip, title with a live layer count, one line of context, and the verbs
       on the right. The recommended preset is the only bulk action here. -->
  <div class="overflow-hidden rounded-[14px] border border-border bg-surface shadow-[var(--shadow-soft)]">
    <div class="flex items-start gap-3 px-4 py-3.5 sm:px-5">
      <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500">
        <span class="material-symbols-outlined text-[18px]" aria-hidden="true">bolt</span>
      </span>
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-center gap-2">
          <h1 class="text-sm font-semibold text-text-main">Token saver</h1>
          <span class="rounded-full border border-border bg-surface-2 px-2 py-0.5 text-[10px] font-semibold text-text-muted">
            {activeLayers} of {TOTAL_LAYERS} layers on
          </span>
          {#if recommendedApplied}
            <span class="inline-flex items-center gap-1 rounded-full border border-emerald-500/30 bg-emerald-500/10 px-2 py-0.5 text-[10px] font-medium text-emerald-400">
              <span class="material-symbols-outlined text-[12px] leading-none">check</span>
              Preset applied
            </span>
          {/if}
        </div>
        <p class="mt-0.5 text-[11px] text-text-muted">
          Compress tool output, steer reply style, and cache repeats before they cost tokens.
        </p>
      </div>
      <div class="flex shrink-0 items-center gap-1.5">
        <button
          type="button"
          onclick={applyRecommendedPreset}
          class="inline-flex h-8 items-center gap-1.5 rounded-lg bg-brand-500 px-2 text-xs font-semibold text-white shadow-sm transition-colors hover:bg-brand-600 sm:px-3"
          title="Apply RTK Full + Caveman Full"
          aria-label="Apply recommended preset"
        >
          <span class="material-symbols-outlined text-[16px]">
            {recommendedApplied ? 'check' : 'auto_fix_high'}
          </span>
          <span class="hidden sm:inline">{recommendedApplied ? 'Applied' : 'Apply recommended'}</span>
        </button>
        <button
          type="button"
          onclick={() => (showRecommendedGuide = !showRecommendedGuide)}
          class="flex size-8 items-center justify-center rounded-lg text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main"
          title={showRecommendedGuide ? 'Hide the stack guide' : 'How the layers fit together'}
          aria-label="Toggle recommended stack guide"
          aria-expanded={showRecommendedGuide}
        >
          <span class="material-symbols-outlined text-[18px] transition-transform {showRecommendedGuide ? 'rotate-180' : ''}">
            expand_more
          </span>
        </button>
      </div>
    </div>
  </div>

  {#if showRecommendedGuide}
    <section class="overflow-hidden rounded-[14px] border border-border bg-surface shadow-[var(--shadow-soft)]">
      <div class="flex items-start gap-3 border-b border-border-subtle px-3.5 py-3">
        <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500">
          <span class="material-symbols-outlined text-[18px]">recommend</span>
        </span>
        <div class="min-w-0 flex-1">
          <h2 class="text-sm font-semibold text-text-main">The developer stack</h2>
          <p class="mt-0.5 text-[11px] text-text-muted">
            They run at different stages of the request, so they stack rather than compete.
          </p>
        </div>
      </div>
      <div class="space-y-3 bg-surface-2/30 px-3.5 py-3.5">
        <div class="grid grid-cols-1 gap-2.5 md:grid-cols-3">
          <div class="rounded-lg border border-border bg-surface p-3">
            <div class="flex items-center gap-2">
              <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-brand-500/10 text-brand-500">
                <span class="material-symbols-outlined text-[14px] leading-none">terminal</span>
              </span>
              <span class="text-[11px] font-semibold text-text-main">1. RTK · terminal output</span>
            </div>
            <p class="mt-1.5 text-[11px] leading-relaxed text-text-muted">
              Compresses raw bash logs, git diffs, package manager output and compiler errors before they enter the prompt — 60–90% fewer input tokens.
            </p>
          </div>
          <div class="rounded-lg border border-border bg-surface p-3">
            <div class="flex items-center gap-2">
              <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-emerald-500/10 text-emerald-400">
                <span class="material-symbols-outlined text-[14px] leading-none">chat</span>
              </span>
              <span class="text-[11px] font-semibold text-text-main">2. Caveman · reply economy</span>
            </div>
            <p class="mt-1.5 text-[11px] leading-relaxed text-text-muted">
              Tells the model to drop polite filler and redundant framing, cutting output bloat. Auto-Clarity bypass keeps safety intact.
            </p>
          </div>
          <div class="rounded-lg border border-border bg-surface p-3">
            <div class="flex items-center gap-2">
              <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-sky-500/10 text-sky-400">
                <span class="material-symbols-outlined text-[14px] leading-none">format_list_numbered</span>
              </span>
              <span class="text-[11px] font-semibold text-text-main">3. ADHD · action first</span>
            </div>
            <p class="mt-1.5 text-[11px] leading-relaxed text-text-muted">
              Structured action steps, numbered workflows, zero conversational fluff. Pairs well with Caveman for coding.
            </p>
          </div>
        </div>
        <div class="flex items-start gap-2 rounded-lg border border-amber-500/25 bg-amber-500/5 p-2.5">
          <span class="material-symbols-outlined mt-0.5 text-[14px] text-amber-400">info</span>
          <p class="text-[11px] leading-relaxed text-text-muted">
            <strong class="font-semibold text-text-main">Cache-friendly tip:</strong> keep
            <code class="rounded bg-surface-2 px-1 py-0.5 font-mono">Headroom</code> and dynamic input rewriting off with modern LLMs
            (Claude 3.5+, Gemini 1.5/2.0) to preserve upstream prompt-cache discounts, and leave
            <code class="rounded bg-surface-2 px-1 py-0.5 font-mono">Ponytail</code> off for serious programming sessions.
          </p>
        </div>
      </div>
    </section>
  {/if}

  <!-- Layer summary. Counted from the switches below, so it answers "what is
       actually on" without scrolling the whole page. -->
  <div class="grid min-w-0 grid-cols-2 gap-3 md:grid-cols-4">
    <div class="flex min-w-0 flex-col rounded-[10px] border border-border bg-surface p-3.5 shadow-[var(--shadow-soft)]">
      <div class="flex items-center justify-between gap-2">
        <span class="min-w-0 truncate text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Input</span>
        <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-brand-500/10 text-brand-500">
          <span class="material-symbols-outlined text-[14px] leading-none">compress</span>
        </span>
      </div>
      <span class="mt-2 text-[22px] font-bold leading-tight text-text-main">
        {inputLayersOn}<span class="text-sm font-semibold text-text-subtle">/{INPUT_LAYERS}</span>
      </span>
      <span class="mt-0.5 leading-snug text-[10px] text-text-muted">RTK, dedup, compaction, cleanup, Headroom</span>
    </div>
    <div class="flex min-w-0 flex-col rounded-[10px] border border-border bg-surface p-3.5 shadow-[var(--shadow-soft)]">
      <div class="flex items-center justify-between gap-2">
        <span class="min-w-0 truncate text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Output</span>
        <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-emerald-500/10 text-emerald-400">
          <span class="material-symbols-outlined text-[14px] leading-none">chat</span>
        </span>
      </div>
      <span class="mt-2 text-[22px] font-bold leading-tight text-text-main">
        {outputLayersOn}<span class="text-sm font-semibold text-text-subtle">/{OUTPUT_LAYERS}</span>
      </span>
      <span class="mt-0.5 leading-snug text-[10px] text-text-muted">Caveman, Ponytail, ADHD</span>
    </div>
    <div class="flex min-w-0 flex-col rounded-[10px] border border-border bg-surface p-3.5 shadow-[var(--shadow-soft)]">
      <div class="flex items-center justify-between gap-2">
        <span class="min-w-0 truncate text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Cache</span>
        <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-sky-500/10 text-sky-400">
          <span class="material-symbols-outlined text-[14px] leading-none">database</span>
        </span>
      </div>
      <span class="mt-2 text-[22px] font-bold leading-tight text-text-main">
        {cacheLayersOn}<span class="text-sm font-semibold text-text-subtle">/{CACHE_LAYERS}</span>
      </span>
      <span class="mt-0.5 leading-snug text-[10px] text-text-muted">Exact and semantic response cache</span>
    </div>
    <div class="flex min-w-0 flex-col rounded-[10px] border border-border bg-surface p-3.5 shadow-[var(--shadow-soft)]">
      <div class="flex items-center justify-between gap-2">
        <span class="min-w-0 truncate text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Hooks</span>
        <span class="flex size-6 shrink-0 items-center justify-center rounded-md bg-amber-500/10 text-amber-400">
          <span class="material-symbols-outlined text-[14px] leading-none">tune</span>
        </span>
      </div>
      <span class="mt-2 text-[22px] font-bold leading-tight text-text-main">
        {hookLayersOn}<span class="text-sm font-semibold text-text-subtle">/{HOOK_LAYERS}</span>
      </span>
      <span class="mt-0.5 leading-snug text-[10px] text-text-muted">Custom system prompt, REA</span>
    </div>
  </div>

  <!-- ═══ Input compression ═══════════════════════════════════════════════ -->
  <section class="flex min-w-0 flex-col gap-2.5">
    <div class="flex items-center gap-2 px-1">
      <span class="material-symbols-outlined text-[16px] text-text-subtle">south_east</span>
      <h2 class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Input compression</h2>
      <span class="rounded-full border border-border bg-surface-2 px-2 py-0.5 text-[10px] font-medium text-text-muted">
        {inputLayersOn}/{INPUT_LAYERS} on
      </span>
    </div>

    <!-- RTK -->
    <section id="rtk" class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]">
      <div class="flex items-start gap-3 px-3.5 py-3">
        <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-text-muted">
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">terminal</span>
        </span>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="text-sm font-semibold text-text-main">Compress tool output</h3>
            <a
              href="https://github.com/rtk-ai/rtk"
              target="_blank"
              rel="noreferrer"
              class="text-[11px] font-medium text-brand-500 hover:underline"
            >
              RTK
            </a>
            {@render statusChip(rtkEnabled, 'Active')}
          </div>
          <p class="mt-0.5 text-[11px] text-text-muted">
            git/grep/ls/tree/logs → 60–90% fewer input tokens ({rtkFiltersList.length || 55} OmniRoute filters)
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-1.5">
          {#if rtkEnabled}
            <button
              type="button"
              onclick={() => (rtkExpanded = !rtkExpanded)}
              class="flex size-7 items-center justify-center rounded-md text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main"
              title={rtkExpanded ? 'Hide settings' : 'Configure'}
              aria-label={rtkExpanded ? 'Hide RTK settings' : 'Configure RTK'}
              aria-expanded={rtkExpanded}
            >
              <span class="material-symbols-outlined text-[18px] transition-transform {rtkExpanded ? 'rotate-180' : ''}">
                expand_more
              </span>
            </button>
          {/if}
          <Toggle checked={rtkEnabled} onChange={() => handleToggleRTK(!rtkEnabled)} />
        </div>
      </div>

      {#if rtkEnabled && rtkExpanded}
        <div class="border-t border-border bg-surface-2/30 px-3.5 py-3.5">
          <div class="flex items-center justify-between gap-2">
            <div class="inline-flex rounded-lg border border-border bg-surface p-0.5">
              <button
                type="button"
                onclick={() => handleSetRtkMode('simple')}
                class="rounded-md px-3 py-1 text-xs font-medium transition-colors {rtkMode === 'simple'
                  ? 'bg-brand-500 text-white shadow-sm'
                  : 'text-text-muted hover:text-text-main'}"
              >
                Simple
              </button>
              <button
                type="button"
                onclick={() => handleSetRtkMode('advance')}
                class="rounded-md px-3 py-1 text-xs font-medium transition-colors {rtkMode === 'advance'
                  ? 'bg-brand-500 text-white shadow-sm'
                  : 'text-text-muted hover:text-text-main'}"
              >
                Advance
              </button>
            </div>
            <span class="hidden text-[10px] font-semibold uppercase tracking-wider text-text-subtle sm:inline">
              mode: <span class="font-mono normal-case">{rtkMode}</span>
            </span>
          </div>

          {#if rtkMode === 'simple'}
            <div class="mt-3 space-y-4">
              <div>
                <p class="mb-1.5 text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Compression intensity</p>
                <div class="flex flex-wrap items-center gap-1.5">
                  {#each [
                    { id: 'minimal', label: 'Minimal', desc: 'Preserve maximal context (2x lines & chars)' },
                    { id: 'standard', label: 'Standard', desc: 'Balanced token savings & context' },
                    { id: 'aggressive', label: 'Aggressive', desc: 'Maximum compression (50% lines & chars)' }
                  ] as item}
                    <button
                      type="button"
                      onclick={() => handleSelectRtkIntensity(item.id as any)}
                      class="rounded-lg border px-3 py-1.5 text-xs font-medium transition-colors {rtkIntensity === item.id
                        ? 'border-brand-500 bg-brand-500 text-white shadow-sm'
                        : 'border-border bg-surface text-text-muted hover:bg-surface-2 hover:text-text-main'}"
                      title={item.desc}
                    >
                      {item.label}
                    </button>
                  {/each}
                </div>
              </div>

              <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div class="flex flex-col gap-1.5">
                  <label for="rtk-max-lines" class="flex items-center justify-between text-[10px] font-semibold uppercase tracking-wider text-text-subtle">
                    <span>Max lines per result</span>
                    <span class="font-mono text-brand-500">{rtkMaxLines}</span>
                  </label>
                  <input
                    id="rtk-max-lines"
                    type="range"
                    min="20"
                    max="500"
                    step="10"
                    bind:value={rtkMaxLines}
                    onchange={handleRtkLimitsChange}
                    class="w-full cursor-pointer accent-brand-500"
                  />
                </div>
                <div class="flex flex-col gap-1.5">
                  <label for="rtk-max-chars" class="flex items-center justify-between text-[10px] font-semibold uppercase tracking-wider text-text-subtle">
                    <span>Max characters</span>
                    <span class="font-mono text-brand-500">{rtkMaxChars}</span>
                  </label>
                  <input
                    id="rtk-max-chars"
                    type="range"
                    min="1000"
                    max="30000"
                    step="1000"
                    bind:value={rtkMaxChars}
                    onchange={handleRtkLimitsChange}
                    class="w-full cursor-pointer accent-brand-500"
                  />
                </div>
              </div>

              <div class="flex items-center justify-between gap-3 border-t border-border-subtle pt-3">
                <div class="min-w-0">
                  <p class="text-xs font-medium text-text-main">Consecutive line deduplication</p>
                  <p class="text-[11px] text-text-muted">Collapse repeated log entries into “… (repeated N times)”.</p>
                </div>
                <Toggle checked={rtkDeduplicate} onChange={() => handleToggleRtkDeduplicate(!rtkDeduplicate)} />
              </div>

              <div class="border-t border-border-subtle pt-3">
                <p class="mb-1.5 text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Active category filters</p>
                <div class="flex flex-wrap items-center gap-1.5">
                  {#each [
                    { id: 'git', label: 'Git (diff/log/status)' },
                    { id: 'build', label: 'Build (tsc/eslint/vite/go)' },
                    { id: 'test', label: 'Test runners (jest/vitest/pytest)' },
                    { id: 'package', label: 'Package managers (npm/pnpm/pip)' },
                    { id: 'docker', label: 'Docker / system (containers/ls/ps)' }
                  ] as cat}
                    <span class="inline-flex items-center gap-1 rounded-md border border-brand-500/20 bg-brand-500/10 px-2 py-1 text-[11px] font-medium text-brand-500">
                      <span class="material-symbols-outlined text-[13px] leading-none">check_circle</span>
                      {cat.label}
                    </span>
                  {/each}
                </div>
              </div>
            </div>
          {:else}
            <div class="mt-3 space-y-4">
              <div class="flex items-center justify-between gap-2">
                <div>
                  <p class="text-xs font-medium text-text-main">Granular filter controls (55 filters)</p>
                  <p class="text-[11px] text-text-muted">Toggle a category, or drill into individual tool filters.</p>
                </div>
                {#if rtkFiltersLoading}
                  <span class="flex items-center gap-1 text-[11px] text-text-muted">
                    <span class="material-symbols-outlined animate-spin text-[13px]">refresh</span>
                    Loading…
                  </span>
                {/if}
              </div>

              {#each [
                { key: 'git', label: 'Git commands', desc: 'git diff, status, log, branch' },
                { key: 'build', label: 'Compilers & build', desc: 'tsc, eslint, vite, webpack, go, gradle, make, nx, turbo, ruff, biome' },
                { key: 'test', label: 'Test runners', desc: 'jest, vitest, pytest, go test, cargo test, playwright' },
                { key: 'package', label: 'Package managers', desc: 'npm, pnpm, pip, poetry, uv, bundle, composer' },
                { key: 'docker', label: 'Cloud & containers', desc: 'docker, kubectl, aws, gcloud, gh, terraform, tofu, rsync, curl, wget' },
                { key: 'system', label: 'System tools', desc: 'ls, ps, df, du, find, grep, stacktraces, json, generic' }
              ] as group}
                {@const catFilters = rtkFiltersList.filter(f => f.category === group.key)}
                {@const isCatOn = rtkCategories[group.key] !== false}
                {@const isExpanded = !!expandedFilterCategories[group.key]}

                <div class="overflow-hidden rounded-lg border border-border bg-surface">
                  <div class="flex items-center justify-between gap-2 px-2.5 py-2">
                    <div class="flex min-w-0 flex-1 items-center gap-2">
                      <button
                        type="button"
                        onclick={() => toggleFilterCategoryExpand(group.key)}
                        class="flex size-6 shrink-0 items-center justify-center rounded text-text-muted hover:bg-surface-2 hover:text-text-main"
                        title={isExpanded ? 'Collapse' : 'Expand'}
                      >
                        <span class="material-symbols-outlined text-[16px] transition-transform {isExpanded ? 'rotate-90' : ''}">
                          chevron_right
                        </span>
                      </button>
                      <button
                        type="button"
                        class="min-w-0 flex-1 bg-transparent p-0 text-left"
                        onclick={() => toggleFilterCategoryExpand(group.key)}
                      >
                        <div class="flex items-center gap-2">
                          <span class="text-xs font-semibold text-text-main">{group.label}</span>
                          <span class="rounded-full px-1.5 py-0.5 font-mono text-[9px] {isCatOn ? 'bg-brand-500/10 text-brand-500' : 'bg-surface-2 text-text-muted'}">
                            {catFilters.length} filters
                          </span>
                        </div>
                        <p class="truncate text-[10px] text-text-muted">{group.desc}</p>
                      </button>
                    </div>
                    <div class="flex shrink-0 items-center gap-2">
                      <span class="hidden text-[10px] font-medium {isCatOn ? 'text-brand-500' : 'text-text-muted'} sm:inline">
                        {isCatOn ? 'Enabled' : 'Disabled'}
                      </span>
                      <Toggle size="sm" checked={isCatOn} onChange={() => handleToggleRtkCategory(group.key)} />
                    </div>
                  </div>

                  {#if isExpanded}
                    <div class="grid grid-cols-1 gap-2 border-t border-border-subtle bg-surface-2/30 p-2.5 md:grid-cols-2">
                      {#each catFilters as f (f.id)}
                        {@const isFilterOn = rtkFilters[f.id] !== undefined ? rtkFilters[f.id] : isCatOn}
                        <div class="flex items-start justify-between gap-2 rounded-md border border-border-subtle bg-surface px-2 py-1.5">
                          <div class="min-w-0 flex-1">
                            <div class="flex items-center gap-1.5">
                              <span class="text-[11px] font-medium text-text-main">{f.label}</span>
                              <span class="font-mono text-[9px] text-text-subtle">({f.id})</span>
                            </div>
                            <p class="mt-0.5 text-[10px] leading-tight text-text-muted">{f.description}</p>
                          </div>
                          <Toggle size="sm" checked={isFilterOn} onChange={() => handleToggleIndividualFilter(f.id, group.key)} />
                        </div>
                      {/each}
                    </div>
                  {/if}
                </div>
              {/each}

              <div class="flex flex-wrap items-center justify-between gap-2 border-t border-border-subtle pt-3">
                <div class="min-w-0">
                  <p class="text-xs font-medium text-text-main">Raw output retention</p>
                  <p class="text-[11px] text-text-muted">Keep uncompressed tool output for debugging.</p>
                </div>
                <div class="flex items-center gap-1.5">
                  {#each [
                    { id: 'never', label: 'Never' },
                    { id: 'failures', label: 'On failures' },
                    { id: 'always', label: 'Always' }
                  ] as ret}
                    <button
                      type="button"
                      onclick={() => handleSelectRtkRetention(ret.id as any)}
                      class="rounded-md border px-2.5 py-1 text-[11px] font-medium transition-colors {rtkRawRetention === ret.id
                        ? 'border-brand-500 bg-brand-500 text-white'
                        : 'border-border bg-surface text-text-muted hover:bg-surface-2'}"
                    >
                      {ret.label}
                    </button>
                  {/each}
                </div>
              </div>

              <!-- Live test bench -->
              <div class="rounded-lg border border-border bg-surface">
                <div class="flex flex-wrap items-center justify-between gap-2 border-b border-border-subtle px-3 py-2">
                  <span class="flex items-center gap-1.5 text-[11px] font-semibold text-text-main">
                    <span class="material-symbols-outlined text-[14px] text-brand-500">science</span>
                    Live test bench
                  </span>
                  <div class="flex flex-wrap items-center gap-1.5">
                    <span class="text-[10px] uppercase tracking-wider text-text-subtle">Presets</span>
                    <button
                      type="button"
                      onclick={() => handleSetRtkPreset('git')}
                      class="rounded-md border border-border bg-surface-2 px-2 py-0.5 text-[10px] text-text-muted hover:text-text-main"
                    >
                      git diff
                    </button>
                    <button
                      type="button"
                      onclick={() => handleSetRtkPreset('test')}
                      class="rounded-md border border-border bg-surface-2 px-2 py-0.5 text-[10px] text-text-muted hover:text-text-main"
                    >
                      npm test
                    </button>
                    <button
                      type="button"
                      onclick={() => handleSetRtkPreset('docker')}
                      class="rounded-md border border-border bg-surface-2 px-2 py-0.5 text-[10px] text-text-muted hover:text-text-main"
                    >
                      docker logs
                    </button>
                  </div>
                </div>
                <div class="space-y-2 p-3">
                  <textarea
                    bind:value={rtkTestInput}
                    rows={4}
                    placeholder="Paste sample tool output here (git diff, npm test, docker logs)…"
                    class="w-full rounded-md border border-border bg-surface-2 px-3 py-2 font-mono text-[11px] text-text-main focus:outline-none focus:ring-1 focus:ring-brand-500"
                  ></textarea>
                  <div class="flex justify-end gap-2">
                    {#if rtkTestInput}
                      <button
                        type="button"
                        onclick={() => { rtkTestInput = ''; rtkTestResult = null }}
                        class="rounded-md px-3 py-1.5 text-xs text-text-muted hover:text-text-main"
                      >
                        Clear
                      </button>
                    {/if}
                    <button
                      type="button"
                      onclick={handleRunRtkTest}
                      disabled={rtkTestLoading || !rtkTestInput.trim()}
                      class="inline-flex items-center gap-1.5 rounded-lg bg-brand-500 px-3 py-1.5 text-xs font-semibold text-white shadow-sm transition-colors hover:bg-brand-600 disabled:opacity-50"
                    >
                      {#if rtkTestLoading}
                        <span class="material-symbols-outlined animate-spin text-[14px]">refresh</span>
                        Compressing…
                      {:else}
                        <span class="material-symbols-outlined text-[14px]">compress</span>
                        Compress output
                      {/if}
                    </button>
                  </div>

                  {#if rtkTestError}
                    <p class="flex items-start gap-1.5 rounded-md border border-rose-500/30 bg-rose-500/10 px-2.5 py-2 text-[11px] text-rose-400">
                      <span class="material-symbols-outlined text-[14px]">error</span>
                      {rtkTestError}
                    </p>
                  {/if}

                  {#if rtkTestResult}
                    <div class="space-y-2 rounded-md border border-border bg-surface-2/40 p-2.5">
                      <div class="flex flex-wrap items-center justify-between gap-2 text-[11px]">
                        <div class="flex flex-wrap items-center gap-1.5">
                          <span class="rounded bg-brand-500/15 px-1.5 py-0.5 font-mono font-medium text-brand-500">
                            {rtkTestResult.detectedCategory}
                          </span>
                          {#each rtkTestResult.techniquesUsed as tech}
                            <span class="rounded bg-surface px-1.5 py-0.5 font-mono text-[10px] text-text-muted">{tech}</span>
                          {/each}
                        </div>
                        <div class="flex flex-wrap items-center gap-2 font-mono text-[11px]">
                          <span class="text-text-muted">{rtkTestResult.originalTokens} tok</span>
                          <span class="text-text-subtle">→</span>
                          <span class="font-medium text-emerald-400">{rtkTestResult.compressedTokens} tok</span>
                          <span class="rounded bg-emerald-500/15 px-1.5 py-0.5 font-bold text-emerald-400">-{rtkTestResult.savedPct}%</span>
                        </div>
                      </div>
                      <div class="relative">
                        <pre class="max-h-48 overflow-auto whitespace-pre-wrap rounded bg-surface px-2.5 py-2 font-mono text-[11px] text-text-main">{rtkTestResult.text}</pre>
                        <button
                          type="button"
                          onclick={() => copyWithFeedback(rtkTestResult?.text || '', 'rtk')}
                          class="absolute right-2 top-2 rounded border border-border bg-surface px-2 py-0.5 text-[10px] text-text-muted hover:text-text-main"
                        >
                          {copiedLabel === 'rtk' ? 'Copied' : 'Copy'}
                        </button>
                      </div>
                    </div>
                  {/if}
                </div>
              </div>
            </div>
          {/if}
        </div>
      {/if}
    </section>

    <!-- Dedup -->
    <section class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]">
      <div class="flex items-start gap-3 px-3.5 py-3">
        <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-text-muted">
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">content_copy</span>
        </span>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="text-sm font-semibold text-text-main">Deduplicate repeated tool output</h3>
            {@render statusChip(toolDedupEnabled, 'Active')}
          </div>
          <p class="mt-0.5 text-[11px] text-text-muted">
            A tool result identical to an earlier one in the conversation becomes a short reference — re-sent history stops being billed twice.
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-1.5">
          <Toggle
            checked={toolDedupEnabled}
            label="Deduplicate repeated tool output"
            onChange={() => handleToggleToolDedup(!toolDedupEnabled)}
          />
        </div>
      </div>
    </section>

    <!-- Compaction -->
    <section class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]">
      <div class="flex items-start gap-3 px-3.5 py-3">
        <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-text-muted">
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">unfold_less</span>
        </span>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="text-sm font-semibold text-text-main">Compact aged tool output</h3>
            {@render statusChip(compactEnabled, 'Active')}
          </div>
          <p class="mt-0.5 text-[11px] text-text-muted">
            Once a conversation outgrows the serving model's budget, tool outputs behind the protected head and tail fold into short stubs. The system prompt, first request and recent turns are never folded.
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-1.5">
          <Toggle
            checked={compactEnabled}
            label="Compact aged tool output"
            onChange={() => handleToggleCompact(!compactEnabled)}
          />
        </div>
      </div>
    </section>

    <!-- Safe cleanup -->
    <section class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]">
      <div class="flex items-start gap-3 px-3.5 py-3">
        <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-text-muted">
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">cleaning_services</span>
        </span>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="text-sm font-semibold text-text-main">Safe whitespace cleanup</h3>
            {@render statusChip(safeCleanupEnabled, 'Active')}
          </div>
          <p class="mt-0.5 text-[11px] text-text-muted">
            Merges blank-line runs, strips trailing line whitespace — fenced code stays byte-identical — and drops a repeated system message. Lossless, so provider caches still hit.
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-1.5">
          <Toggle
            checked={safeCleanupEnabled}
            label="Safe whitespace cleanup"
            onChange={() => handleToggleSafeCleanup(!safeCleanupEnabled)}
          />
        </div>
      </div>
    </section>

    <!-- Headroom -->
    <section class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]">
      <div class="flex items-start gap-3 px-3.5 py-3">
        <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-text-muted">
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">cloud_sync</span>
        </span>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="text-sm font-semibold text-text-main">Compress context</h3>
            <a
              href="https://github.com/chopratejas/headroom"
              target="_blank"
              rel="noreferrer"
              class="text-[11px] font-medium text-brand-500 hover:underline"
            >
              Headroom
            </a>
            <span class="rounded-full border px-2 py-0.5 text-[10px] font-semibold {headroomActive
              ? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-400'
              : 'border-amber-500/30 bg-amber-500/10 text-amber-400'}">
              {headroomStatusLabel}
            </span>
            <button
              type="button"
              onclick={() => (isHeadroomModalOpen = true)}
              class="rounded-md border border-border bg-surface-2 px-2 py-0.5 text-[10px] font-medium text-text-main hover:bg-surface-3"
            >
              {headroomActive ? 'Manage' : 'Setup'}
            </button>
          </div>
          <p class="mt-0.5 text-[11px] text-text-muted">
            Compress prompts via /v1/compress before routing to the model.
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-1.5">
          {#if headroomStatus.installed}
            <button
              type="button"
              onclick={() => (headroomExpanded = !headroomExpanded)}
              class="flex size-7 items-center justify-center rounded-md text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main"
              title={headroomExpanded ? 'Hide settings' : 'Configure'}
              aria-label={headroomExpanded ? 'Hide Headroom settings' : 'Configure Headroom'}
              aria-expanded={headroomExpanded}
            >
              <span class="material-symbols-outlined text-[18px] transition-transform {headroomExpanded ? 'rotate-180' : ''}">
                expand_more
              </span>
            </button>
          {/if}
          <Toggle checked={headroomEnabled} onChange={() => handleToggleHeadroom(!headroomEnabled)} />
        </div>
      </div>

      {#if headroomStatus.installed && headroomExpanded}
        <div class="space-y-3 border-t border-border bg-surface-2/30 px-3.5 py-3.5">
          <div class="flex max-w-lg items-center justify-between gap-3 rounded-lg border border-border bg-surface px-3 py-2">
            <div class="min-w-0">
              <p class="text-xs font-medium text-text-main">Autostart with 9router</p>
              <p class="text-[11px] text-text-muted">Launch the local Headroom proxy when 9router-next boots.</p>
            </div>
            <Toggle
              size="sm"
              checked={headroomAutostart}
              onChange={() => handleToggleHeadroomAutostart(!headroomAutostart)}
            />
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <span class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">
              Extras{headroomExtras.version ? ` · v${headroomExtras.version}` : ''}
            </span>
            {#each headroomExtras.available as extra (extra)}
              {@const installed = !!headroomExtras.extras[extra as 'code' | 'ml']}
              {@const pending = pendingExtras.includes(extra)}
              {@const extraTitle =
                extra === 'code'
                  ? 'tree-sitter AST compression for code responses'
                  : 'Kompress-v2 HF model for prose/agentic traces (~+1GB)'}

              {#if installed}
                {@const active = extra === 'code' ? codeAware : kompress}
                <div
                  class="flex items-center gap-1.5 rounded-md border border-emerald-500/40 bg-emerald-500/5 px-2 py-1 text-[11px] text-text-main"
                  title={extraTitle}
                >
                  <Toggle
                    size="sm"
                    checked={active}
                    disabled={restartingProxy}
                    onChange={() => toggleExtraActive(extra, !active)}
                  />
                  <span class="font-medium">[{extra}]</span>
                  <button
                    type="button"
                    onclick={() => handleRemoveExtra(extra)}
                    disabled={removingExtra === extra}
                    class="text-rose-400 underline hover:opacity-80 disabled:opacity-50"
                    title={`Uninstall [${extra}]`}
                  >
                    {removingExtra === extra ? 'Uninstalling…' : 'Uninstall'}
                  </button>
                </div>
              {:else}
                <label
                  class="flex cursor-pointer items-center gap-1.5 rounded-md border px-2 py-1 text-[11px] transition-colors {pending
                    ? 'border-brand-500 bg-brand-500/10 text-brand-500'
                    : 'border-border bg-surface text-text-muted hover:bg-surface-2'}"
                  title={extraTitle}
                >
                  <input
                    type="checkbox"
                    class="size-3 cursor-pointer"
                    checked={pending}
                    onchange={() => togglePendingExtra(extra)}
                  />
                  <span class="font-medium">[{extra}]</span>
                </label>
              {/if}
            {/each}

            {#if pendingExtras.length > 0}
              <button
                type="button"
                onclick={handleInstallExtras}
                disabled={extrasActionLoading}
                class="rounded-md bg-brand-500 px-2.5 py-1 text-[11px] font-semibold text-white hover:bg-brand-600 disabled:opacity-50"
              >
                {extrasActionLoading ? 'Installing…' : `Install (${pendingExtras.length})`}
              </button>
            {/if}
          </div>

          {#if extrasActionError}
            <p class="text-[11px] text-rose-400">{extrasActionError}</p>
          {/if}

          {#if installLog}
            <pre class="max-h-32 overflow-auto whitespace-pre-wrap rounded-md border border-border bg-surface p-2 font-mono text-[10px] text-text-main">{installLog}</pre>
          {/if}

          <p class="text-[10px] leading-relaxed text-text-muted">
            <code class="rounded bg-surface-2 px-1 py-0.5 font-mono">[code]</code> adds tree-sitter AST compression (Python/JS/TS/Go/Rust/Java/C/C++/Perl);
            <code class="rounded bg-surface-2 px-1 py-0.5 font-mono">[ml]</code> adds ~1 GB (torch + huggingface-hub).
          </p>
        </div>
      {/if}
    </section>
  </section>

  <!-- ═══ Output shaping ══════════════════════════════════════════════════ -->
  <section class="flex min-w-0 flex-col gap-2.5">
    <div class="flex items-center gap-2 px-1">
      <span class="material-symbols-outlined text-[16px] text-text-subtle">north_east</span>
      <h2 class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Output shaping</h2>
      <span class="rounded-full border border-border bg-surface-2 px-2 py-0.5 text-[10px] font-medium text-text-muted">
        {outputLayersOn}/{OUTPUT_LAYERS} on
      </span>
    </div>

    <!-- Caveman -->
    <section class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]">
      <div class="flex items-start gap-3 px-3.5 py-3">
        <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-text-muted">
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">chat</span>
        </span>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="text-sm font-semibold text-text-main">Compress LLM output</h3>
            <a
              href="https://github.com/JuliusBrussee/caveman"
              target="_blank"
              rel="noreferrer"
              class="text-[11px] font-medium text-brand-500 hover:underline"
            >
              Caveman
            </a>
            {@render statusChip(cavemanEnabled, `Active · ${cavemanLevel}`)}
          </div>
          <p class="mt-0.5 text-[11px] text-text-muted">
            Terse-style system prompt → ~65% fewer output tokens (up to 87%).
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-1.5">
          {#if cavemanEnabled}
            <button
              type="button"
              onclick={() => (cavemanExpanded = !cavemanExpanded)}
              class="flex size-7 items-center justify-center rounded-md text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main"
              title={cavemanExpanded ? 'Hide settings' : 'Configure'}
              aria-label={cavemanExpanded ? 'Hide Caveman settings' : 'Configure Caveman'}
              aria-expanded={cavemanExpanded}
            >
              <span class="material-symbols-outlined text-[18px] transition-transform {cavemanExpanded ? 'rotate-180' : ''}">
                expand_more
              </span>
            </button>
          {/if}
          <Toggle checked={cavemanEnabled} onChange={() => handleToggleCaveman(!cavemanEnabled)} />
        </div>
      </div>

      {#if cavemanEnabled && cavemanExpanded}
        <div class="border-t border-border bg-surface-2/30 px-3.5 py-3.5">
          <div class="flex items-center justify-between gap-2">
            <div class="inline-flex rounded-lg border border-border bg-surface p-0.5">
              <button
                type="button"
                onclick={() => handleSetCavemanMode('simple')}
                class="rounded-md px-3 py-1 text-xs font-medium transition-colors {cavemanMode === 'simple'
                  ? 'bg-brand-500 text-white shadow-sm'
                  : 'text-text-muted hover:text-text-main'}"
              >
                Simple
              </button>
              <button
                type="button"
                onclick={() => handleSetCavemanMode('advance')}
                class="rounded-md px-3 py-1 text-xs font-medium transition-colors {cavemanMode === 'advance'
                  ? 'bg-brand-500 text-white shadow-sm'
                  : 'text-text-muted hover:text-text-main'}"
              >
                Advance
              </button>
            </div>
            <span class="hidden text-[10px] font-semibold uppercase tracking-wider text-text-subtle sm:inline">
              mode: <span class="font-mono normal-case">{cavemanMode}</span>
            </span>
          </div>

          {#if cavemanMode === 'simple'}
            <div class="mt-3 space-y-4">
              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <p class="mb-1.5 text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Terseness intensity</p>
                  <div class="flex flex-wrap items-center gap-1.5">
                    {#each visibleCavemanLevels as lvl (lvl.id)}
                      <button
                        type="button"
                        onclick={() => handleSelectCavemanLevel(lvl.id)}
                        class="rounded-lg border px-3 py-1.5 text-xs font-medium transition-colors {cavemanLevel === lvl.id
                          ? 'border-brand-500 bg-brand-500 text-white shadow-sm'
                          : 'border-border bg-surface text-text-muted hover:bg-surface-2 hover:text-text-main'}"
                        title={lvl.desc}
                      >
                        {lvl.label}
                      </button>
                    {/each}
                  </div>
                  <p class="mt-1.5 text-[11px] text-brand-500">
                    {CAVEMAN_LEVELS.find((lvl) => lvl.id === cavemanLevel)?.desc || ''}
                  </p>
                </div>

                <div>
                  <p class="mb-1.5 text-[10px] font-semibold uppercase tracking-wider text-text-subtle">System prompt language</p>
                  <div class="flex items-center gap-1.5">
                    {#each [
                      { id: 'en', label: 'English' },
                      { id: 'id', label: 'Bahasa Indonesia' }
                    ] as lang}
                      <button
                        type="button"
                        onclick={() => handleSelectCavemanLanguage(lang.id)}
                        class="rounded-lg border px-3 py-1.5 text-xs font-medium transition-colors {cavemanLanguage === lang.id
                          ? 'border-brand-500 bg-brand-500 text-white shadow-sm'
                          : 'border-border bg-surface text-text-muted hover:bg-surface-2 hover:text-text-main'}"
                      >
                        {lang.label}
                      </button>
                    {/each}
                  </div>
                </div>
              </div>

              <div class="flex items-center justify-between gap-3 border-t border-border-subtle pt-3">
                <div class="min-w-0 flex-1">
                  <div class="flex flex-wrap items-center gap-2">
                    <p class="text-xs font-medium text-text-main">Auto-Clarity bypass</p>
                    <span class="rounded bg-amber-500/15 px-1.5 py-0.5 font-mono text-[9px] text-amber-400">security guard</span>
                  </div>
                  <p class="mt-0.5 text-[11px] text-text-muted">
                    Skips terse compression on destructive commands (<code class="font-mono">rm -rf</code>, <code class="font-mono">DROP TABLE</code>), CVE alerts, or when a detailed explanation is explicitly asked for.
                  </p>
                </div>
                <Toggle checked={cavemanAutoClarity} onChange={() => handleToggleCavemanAutoClarity(!cavemanAutoClarity)} />
              </div>

              <div class="rounded-lg border border-border bg-surface">
                <div class="flex items-center justify-between gap-2 border-b border-border-subtle px-3 py-2">
                  <span class="flex items-center gap-1.5 text-[11px] font-semibold text-text-main">
                    <span class="material-symbols-outlined text-[14px] text-brand-500">visibility</span>
                    Injected system prompt
                  </span>
                  {#if cavemanPromptPreview}
                    <button
                      type="button"
                      onclick={() => copyWithFeedback(cavemanPromptPreview, 'caveman-preview')}
                      class="rounded border border-border bg-surface-2 px-2 py-0.5 text-[10px] text-text-muted hover:text-text-main"
                    >
                      {copiedLabel === 'caveman-preview' ? 'Copied' : 'Copy'}
                    </button>
                  {/if}
                </div>
                {#if cavemanPreviewLoading}
                  <div class="animate-pulse p-3 font-mono text-[11px] text-text-muted">Loading system prompt…</div>
                {:else}
                  <pre class="max-h-36 overflow-auto whitespace-pre-wrap p-3 font-mono text-[11px] text-text-muted">{cavemanPromptPreview || 'Prompt preview unavailable'}</pre>
                {/if}
              </div>
            </div>
          {:else}
            <div class="mt-3 space-y-4">
              <div class="flex items-center justify-between gap-3">
                <div class="min-w-0 flex-1">
                  <p class="text-xs font-medium text-text-main">Input message pre-compression</p>
                  <p class="mt-0.5 text-[11px] text-text-muted">
                    Strips greetings, filler and polite hedges (“Hello”, “Please help me to”, “Thank you”) from incoming user prompts.
                  </p>
                </div>
                <Toggle checked={cavemanInputMode} onChange={() => handleToggleCavemanInputMode(!cavemanInputMode)} />
              </div>

              <div class="border-t border-border-subtle pt-3">
                <label for="caveman-keywords" class="mb-1 block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">
                  Custom protected keywords
                </label>
                <input
                  id="caveman-keywords"
                  type="text"
                  bind:value={cavemanPreserveKeywords}
                  onblur={handleCavemanPreserveKeywordsBlur}
                  placeholder="e.g. please, thank you, exact"
                  class="w-full rounded-lg border border-border bg-surface px-3 py-1.5 font-mono text-xs text-text-main focus:outline-none focus:ring-1 focus:ring-brand-500"
                />
                <p class="mt-1 text-[10px] text-text-muted">Comma-separated words kept intact if they appear in user prompts.</p>
              </div>

              <div class="rounded-lg border border-border bg-surface">
                <div class="flex flex-wrap items-center justify-between gap-2 border-b border-border-subtle px-3 py-2">
                  <span class="flex items-center gap-1.5 text-[11px] font-semibold text-text-main">
                    <span class="material-symbols-outlined text-[14px] text-brand-500">compress</span>
                    Live prompt compressor
                  </span>
                  <div class="flex flex-wrap items-center gap-1.5">
                    <span class="text-[10px] uppercase tracking-wider text-text-subtle">Presets</span>
                    <button
                      type="button"
                      onclick={() => handleSetCavemanPreset('polite')}
                      class="rounded-md border border-border bg-surface-2 px-2 py-0.5 text-[10px] text-text-muted hover:text-text-main"
                    >
                      Polite query
                    </button>
                    <button
                      type="button"
                      onclick={() => handleSetCavemanPreset('troubleshoot')}
                      class="rounded-md border border-border bg-surface-2 px-2 py-0.5 text-[10px] text-text-muted hover:text-text-main"
                    >
                      Troubleshooting
                    </button>
                    <button
                      type="button"
                      onclick={() => handleSetCavemanPreset('indonesia')}
                      class="rounded-md border border-border bg-surface-2 px-2 py-0.5 text-[10px] text-text-muted hover:text-text-main"
                    >
                      Bahasa Indonesia
                    </button>
                  </div>
                </div>
                <div class="space-y-2 p-3">
                  <textarea
                    bind:value={cavemanTestInput}
                    rows={3}
                    placeholder="Type a user message to test input pre-compression (e.g. “Hello, please help me to…”)"
                    class="w-full rounded-md border border-border bg-surface-2 px-3 py-2 font-mono text-[11px] text-text-main focus:outline-none focus:ring-1 focus:ring-brand-500"
                  ></textarea>
                  <div class="flex justify-end gap-2">
                    {#if cavemanTestInput}
                      <button
                        type="button"
                        onclick={() => { cavemanTestInput = ''; cavemanTestResult = null }}
                        class="rounded-md px-3 py-1.5 text-xs text-text-muted hover:text-text-main"
                      >
                        Clear
                      </button>
                    {/if}
                    <button
                      type="button"
                      onclick={handleRunCavemanTest}
                      disabled={cavemanTestLoading || !cavemanTestInput.trim()}
                      class="inline-flex items-center gap-1.5 rounded-lg bg-brand-500 px-3 py-1.5 text-xs font-semibold text-white shadow-sm transition-colors hover:bg-brand-600 disabled:opacity-50"
                    >
                      {#if cavemanTestLoading}
                        <span class="material-symbols-outlined animate-spin text-[14px]">refresh</span>
                        Compressing…
                      {:else}
                        <span class="material-symbols-outlined text-[14px]">bolt</span>
                        Compress prompt
                      {/if}
                    </button>
                  </div>

                  {#if cavemanTestError}
                    <p class="flex items-start gap-1.5 rounded-md border border-rose-500/30 bg-rose-500/10 px-2.5 py-2 text-[11px] text-rose-400">
                      <span class="material-symbols-outlined text-[14px]">error</span>
                      {cavemanTestError}
                    </p>
                  {/if}

                  {#if cavemanTestResult}
                    <div class="space-y-2 rounded-md border border-border bg-surface-2/40 p-2.5">
                      <div class="flex flex-wrap items-center justify-between gap-2 font-mono text-[11px]">
                        <span class="font-sans text-[11px] font-medium text-text-muted">Compressed result</span>
                        <div class="flex flex-wrap items-center gap-2">
                          <span class="text-text-muted">{cavemanTestResult.originalTokens} tok</span>
                          <span class="text-text-subtle">→</span>
                          <span class="font-medium text-emerald-400">{cavemanTestResult.compressedTokens} tok</span>
                          {#if cavemanTestResult.savedPct > 0}
                            <span class="rounded bg-emerald-500/15 px-1.5 py-0.5 font-bold text-emerald-400">-{cavemanTestResult.savedPct}%</span>
                          {/if}
                        </div>
                      </div>
                      <div class="relative">
                        <pre class="max-h-36 overflow-auto whitespace-pre-wrap rounded bg-surface px-2.5 py-2 font-mono text-[11px] text-text-main">{cavemanTestResult.text}</pre>
                        <button
                          type="button"
                          onclick={() => copyWithFeedback(cavemanTestResult?.text || '', 'caveman')}
                          class="absolute right-2 top-2 rounded border border-border bg-surface px-2 py-0.5 text-[10px] text-text-muted hover:text-text-main"
                        >
                          {copiedLabel === 'caveman' ? 'Copied' : 'Copy'}
                        </button>
                      </div>
                    </div>
                  {/if}
                </div>
              </div>
            </div>
          {/if}
        </div>
      {/if}
    </section>

    <!-- Ponytail -->
    <section class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]">
      <div class="flex items-start gap-3 px-3.5 py-3">
        <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-text-muted">
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">code</span>
        </span>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="text-sm font-semibold text-text-main">Lazy senior dev</h3>
            <a
              href="https://github.com/DietrichGebert/ponytail"
              target="_blank"
              rel="noreferrer"
              class="text-[11px] font-medium text-brand-500 hover:underline"
            >
              Ponytail
            </a>
            {@render statusChip(ponytailEnabled, `Active · ${ponytailLevel}`)}
          </div>
          <p class="mt-0.5 text-[11px] text-text-muted">
            Bias the model toward minimal code: YAGNI, reuse stdlib, deletion over addition.
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-1.5">
          {#if ponytailEnabled}
            <button
              type="button"
              onclick={() => (ponytailExpanded = !ponytailExpanded)}
              class="flex size-7 items-center justify-center rounded-md text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main"
              title={ponytailExpanded ? 'Hide settings' : 'Configure'}
              aria-label={ponytailExpanded ? 'Hide Ponytail settings' : 'Configure Ponytail'}
              aria-expanded={ponytailExpanded}
            >
              <span class="material-symbols-outlined text-[18px] transition-transform {ponytailExpanded ? 'rotate-180' : ''}">
                expand_more
              </span>
            </button>
          {/if}
          <Toggle checked={ponytailEnabled} onChange={() => handleTogglePonytail(!ponytailEnabled)} />
        </div>
      </div>

      {#if ponytailEnabled && ponytailExpanded}
        <div class="space-y-2 border-t border-border bg-surface-2/30 px-3.5 py-3.5">
          <p class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Ponytail strategy</p>
          <div class="flex flex-wrap items-center gap-1.5">
            {#each PONYTAIL_LEVELS as lvl (lvl.id)}
              <button
                type="button"
                onclick={() => handleSelectPonytailLevel(lvl.id)}
                class="rounded-lg border px-3 py-1.5 text-xs font-medium transition-colors {ponytailLevel === lvl.id
                  ? 'border-brand-500 bg-brand-500 text-white shadow-sm'
                  : 'border-border bg-surface text-text-muted hover:bg-surface-2'}"
                title={lvl.desc}
              >
                {lvl.label}
              </button>
            {/each}
          </div>
          <p class="text-[11px] text-brand-500">
            {PONYTAIL_LEVELS.find((lvl) => lvl.id === ponytailLevel)?.desc || ''}
          </p>
        </div>
      {/if}
    </section>

    <!-- ADHD -->
    <section class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]">
      <div class="flex items-start gap-3 px-3.5 py-3">
        <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-text-muted">
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">format_list_numbered</span>
        </span>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="text-sm font-semibold text-text-main">I have ADHD</h3>
            <a
              href="https://github.com/ayghri/i-have-adhd"
              target="_blank"
              rel="noreferrer"
              class="text-[11px] font-medium text-brand-500 hover:underline"
            >
              Action-first
            </a>
            {@render statusChip(adhdEnabled, `Active · ${adhdLevel}`)}
          </div>
          <p class="mt-0.5 text-[11px] text-text-muted">
            Lead with the command or code, numbered bounded steps, one concrete next step under two minutes, no preamble.
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-1.5">
          {#if adhdEnabled}
            <button
              type="button"
              onclick={() => (adhdExpanded = !adhdExpanded)}
              class="flex size-7 items-center justify-center rounded-md text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main"
              title={adhdExpanded ? 'Hide settings' : 'Configure'}
              aria-label={adhdExpanded ? 'Hide ADHD settings' : 'Configure ADHD'}
              aria-expanded={adhdExpanded}
            >
              <span class="material-symbols-outlined text-[18px] transition-transform {adhdExpanded ? 'rotate-180' : ''}">
                expand_more
              </span>
            </button>
          {/if}
          <Toggle checked={adhdEnabled} onChange={() => handleToggleADHD(!adhdEnabled)} />
        </div>
      </div>

      {#if adhdEnabled && adhdExpanded}
        <div class="space-y-2 border-t border-border bg-surface-2/30 px-3.5 py-3.5">
          <p class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">ADHD style intensity</p>
          <div class="flex flex-wrap items-center gap-1.5">
            {#each ADHD_LEVELS as lvl (lvl.id)}
              <button
                type="button"
                onclick={() => handleSelectADHDLevel(lvl.id)}
                class="rounded-lg border px-3 py-1.5 text-xs font-medium transition-colors {adhdLevel === lvl.id
                  ? 'border-brand-500 bg-brand-500 text-white shadow-sm'
                  : 'border-border bg-surface text-text-muted hover:bg-surface-2'}"
                title={lvl.desc}
              >
                {lvl.label}
              </button>
            {/each}
          </div>
          <p class="text-[11px] text-brand-500">
            {ADHD_LEVELS.find((lvl) => lvl.id === adhdLevel)?.desc || ''}
          </p>
        </div>
      {/if}
    </section>
  </section>

  <!-- ═══ Request hooks ═══════════════════════════════════════════════════ -->
  <section class="flex min-w-0 flex-col gap-2.5">
    <div class="flex items-center gap-2 px-1">
      <span class="material-symbols-outlined text-[16px] text-text-subtle">tune</span>
      <h2 class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Request hooks</h2>
      <span class="rounded-full border border-border bg-surface-2 px-2 py-0.5 text-[10px] font-medium text-text-muted">
        {hookLayersOn}/{HOOK_LAYERS} on
      </span>
    </div>

    <!-- Custom system prompt -->
    <section class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]">
      <div class="flex items-start gap-3 px-3.5 py-3">
        <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-text-muted">
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">edit_note</span>
        </span>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="text-sm font-semibold text-text-main">Custom system prompt</h3>
            {@render statusChip(systemPromptEnabled, 'Active')}
          </div>
          <p class="mt-0.5 text-[11px] text-text-muted">
            The prefix leads every system prompt; the suffix lands after it, where it survives a turn of untrusted content.
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-1.5">
          <Toggle checked={systemPromptEnabled} onChange={() => handleToggleSystemPrompt(!systemPromptEnabled)} />
        </div>
      </div>

      {#if systemPromptEnabled}
        <div class="space-y-3 border-t border-border bg-surface-2/30 px-3.5 py-3.5">
          <div class="space-y-1">
            <label class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle" for="system-prompt-prefix">Prefix</label>
            <textarea
              id="system-prompt-prefix"
              bind:value={systemPromptPrefix}
              rows="2"
              placeholder="House style, language, conventions — read before anything else"
              class="w-full resize-y rounded-lg border border-border bg-surface px-3 py-2 font-mono text-xs text-text-main focus:outline-none focus:ring-1 focus:ring-brand-500"
            ></textarea>
          </div>
          <div class="space-y-1">
            <label class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle" for="system-prompt-suffix">Suffix</label>
            <textarea
              id="system-prompt-suffix"
              bind:value={systemPromptSuffix}
              rows="2"
              placeholder="Last word the model reads — e.g. always answer in Vietnamese"
              class="w-full resize-y rounded-lg border border-border bg-surface px-3 py-2 font-mono text-xs text-text-main focus:outline-none focus:ring-1 focus:ring-brand-500"
            ></textarea>
          </div>
          <div class="flex flex-wrap items-center justify-between gap-2">
            <p class="text-[10px] text-text-muted">Applied to chat, Responses and Claude requests alike.</p>
            <button
              type="button"
              onclick={saveSystemPrompt}
              class="inline-flex items-center gap-1.5 rounded-lg bg-brand-500 px-3 py-1.5 text-xs font-semibold text-white hover:bg-brand-600"
            >
              {#if systemPromptSaved}
                <span class="material-symbols-outlined text-[14px]">check</span>
                Saved
              {:else}
                Save prompt
              {/if}
            </button>
          </div>
        </div>
      {/if}
    </section>

    <!-- REA -->
    <section class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]">
      <div class="flex items-start gap-3 px-3.5 py-3">
        <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-text-muted">
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">policy</span>
        </span>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="text-sm font-semibold text-text-main">REA allow</h3>
            <a
              href="https://github.com/morluto/rea"
              target="_blank"
              rel="noreferrer"
              class="text-[11px] font-medium text-brand-500 hover:underline"
            >
              morluto/rea
            </a>
            {@render statusChip(reaAllowEnabled, 'Active')}
          </div>
          <p class="mt-0.5 text-[11px] text-text-muted">
            Replaces the built-in security-policy paragraphs with REA reverse-engineering guidance, and injects it into requests that carry none.
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-1.5">
          <Toggle checked={reaAllowEnabled} onChange={() => handleToggleReaAllow(!reaAllowEnabled)} />
        </div>
      </div>
    </section>
  </section>

  <!-- ═══ Caching ═════════════════════════════════════════════════════════ -->
  <section class="flex min-w-0 flex-col gap-2.5">
    <div class="flex items-center gap-2 px-1">
      <span class="material-symbols-outlined text-[16px] text-text-subtle">database</span>
      <h2 class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Caching</h2>
      <span class="rounded-full border border-border bg-surface-2 px-2 py-0.5 text-[10px] font-medium text-text-muted">
        {cacheLayersOn}/{CACHE_LAYERS} on
      </span>
    </div>

    <!-- Exact cache -->
    <section class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]">
      <div class="flex items-start gap-3 px-3.5 py-3">
        <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-text-muted">
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">bolt</span>
        </span>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="text-sm font-semibold text-text-main">Prompt / response cache</h3>
            <span class="rounded-full border border-brand-500/25 bg-brand-500/10 px-2 py-0.5 text-[10px] font-semibold text-brand-500">
              100% token savings
            </span>
            {@render statusChip(promptCacheEnabled, 'Active')}
          </div>
          <p class="mt-0.5 text-[11px] text-text-muted">
            Exact-match cache: a byte-identical request replays the stored answer without an upstream call.
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-1.5">
          <Toggle
            checked={promptCacheEnabled}
            label="Prompt / response cache"
            onChange={() => handleTogglePromptCache(!promptCacheEnabled)}
          />
        </div>
      </div>
    </section>

    <!-- Semantic cache -->
    <section class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]">
      <div class="flex items-start gap-3 px-3.5 py-3">
        <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-text-muted">
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">psychology</span>
        </span>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="text-sm font-semibold text-text-main">Semantic cache</h3>
            {@render statusChip(semanticCacheEnabled, 'Active')}
          </div>
          <p class="mt-0.5 text-[11px] text-text-muted">
            Answers a request that is close enough to an earlier one, not just byte-identical. Stronger savings, and the one layer that can answer a question the client did not literally ask.
          </p>
        </div>
        <div class="flex shrink-0 items-center gap-1.5">
          <Toggle
            checked={semanticCacheEnabled}
            label="Semantic cache"
            onChange={() => {
              semanticCacheEnabled = !semanticCacheEnabled
              patchSetting({ semanticCacheEnabled })
            }}
          />
        </div>
      </div>

    </section>

    <!-- Cache limits, shared by both caches -->
    {#if semanticCacheEnabled || promptCacheEnabled}
      <section class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]">
        <div class="flex items-start gap-3 px-3.5 py-3">
          <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-text-muted">
            <span class="material-symbols-outlined text-[18px]" aria-hidden="true">tune</span>
          </span>
          <div class="min-w-0 flex-1">
            <h3 class="text-sm font-semibold text-text-main">Cache limits</h3>
            <p class="mt-0.5 text-[11px] text-text-muted">
              Applies to both caches: entry count is the eviction ceiling, TTL is the maximum age.
            </p>
          </div>
        </div>
        <div class="border-t border-border bg-surface-2/30 px-3.5 py-3.5">
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div>
              <label for="cache-ttl" class="mb-1 block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Cache TTL (minutes)</label>
              <input
                id="cache-ttl"
                type="number"
                bind:value={semanticCacheTTL}
                onchange={() => patchSetting({ semanticCacheTTL: parseInt(semanticCacheTTL, 10) || 1440 })}
                placeholder="1440"
                class="w-full rounded-lg border border-border bg-surface px-3 py-1.5 font-mono text-xs text-text-main focus:outline-none focus:ring-1 focus:ring-brand-500"
              />
            </div>
            <div>
              <label for="cache-max-entries" class="mb-1 block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Max entries</label>
              <input
                id="cache-max-entries"
                type="number"
                bind:value={semanticCacheMaxEntries}
                onchange={() => patchSetting({ semanticCacheMaxEntries: parseInt(semanticCacheMaxEntries, 10) || 1000 })}
                placeholder="1000"
                class="w-full rounded-lg border border-border bg-surface px-3 py-1.5 font-mono text-xs text-text-main focus:outline-none focus:ring-1 focus:ring-brand-500"
              />
            </div>
          </div>
        </div>
      </section>
    {/if}
  </section>
</div>

<!-- MODAL: Headroom Setup & Configuration -->
{#snippet headroomFooter()}
  <Button onclick={() => refreshHeadroomStatus()} variant="ghost" fullWidth>Recheck</Button>
  <Button onclick={() => (isHeadroomModalOpen = false)} fullWidth>Done</Button>
{/snippet}

<Modal
  isOpen={isHeadroomModalOpen}
  title={headroomRunning ? 'Headroom' : 'Setup Headroom'}
  icon="cloud_sync"
  onClose={() => (isHeadroomModalOpen = false)}
  footer={headroomFooter}
>
  <div class="flex flex-col gap-3">
    <div class="rounded-lg border border-border bg-surface-2/40 p-3">
      <div class="flex items-center justify-between gap-2">
        <span class="text-sm font-medium text-text-main">Status</span>
        <span
          class="rounded-full border px-2 py-0.5 text-[11px] font-semibold {headroomActive
            ? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-400'
            : 'border-amber-500/30 bg-amber-500/10 text-amber-400'}"
        >
          {headroomStatusLabel}
        </span>
      </div>
      <p class="mt-1 text-[11px] text-text-muted">
        {headroomEngine === 'external'
          ? 'The external proxy must be reachable before compression runs.'
          : 'The built-in engine compresses inside this process — nothing to install.'}
      </p>
      {#if headroomEngine === 'external' && headroomRunning}
        <a
          href="/api/headroom/proxy/dashboard"
          target="_blank"
          rel="noreferrer"
          class="mt-2 flex h-8 w-full items-center justify-center gap-1.5 rounded-lg border border-border bg-surface text-xs font-medium text-text-main hover:bg-surface-2"
        >
          <span class="material-symbols-outlined text-[16px]">open_in_new</span>
          Open Headroom dashboard
        </a>
      {/if}
    </div>

    <div class="rounded-lg border border-border bg-surface-2/40 p-3">
      <p class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Compression engine</p>
      <div class="mt-2 grid grid-cols-2 gap-2" role="group" aria-label="Compression engine">
        <button
          type="button"
          onclick={() => handleHeadroomEngineChange('builtin')}
          aria-pressed={headroomEngine === 'builtin'}
          class="rounded-lg border px-3 py-2 text-left text-sm transition-colors {headroomEngine === 'builtin'
            ? 'border-brand-500 bg-brand-500/10 text-text-main'
            : 'border-border bg-surface text-text-muted hover:bg-surface-2'}"
        >
          <span class="block font-medium">Built-in</span>
          <span class="text-[11px] text-text-muted">In-process, no install</span>
        </button>
        <button
          type="button"
          onclick={() => handleHeadroomEngineChange('external')}
          aria-pressed={headroomEngine === 'external'}
          class="rounded-lg border px-3 py-2 text-left text-sm transition-colors {headroomEngine === 'external'
            ? 'border-brand-500 bg-brand-500/10 text-text-main'
            : 'border-border bg-surface text-text-muted hover:bg-surface-2'}"
        >
          <span class="block font-medium">External proxy</span>
          <span class="text-[11px] text-text-muted">Needs headroom-ai + URL</span>
        </button>
      </div>
      <p class="mt-2 text-[11px] text-text-muted">
        Built-in is one less hop. The external proxy adds semantic compression, but must be
        running at the URL below.
      </p>
    </div>

    <div class="space-y-3 rounded-lg border border-border bg-surface-2/40 p-3">
      <div>
        <label for="headroom-url" class="mb-1 block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Proxy URL</label>
        <input
          id="headroom-url"
          type="text"
          bind:value={headroomUrl}
          onblur={handleHeadroomUrlBlur}
          placeholder="http://localhost:8787"
          class="w-full rounded-lg border border-border bg-surface px-3 py-2 font-mono text-xs text-text-main focus:outline-none focus:ring-1 focus:ring-brand-500"
        />
        <p class="mt-1 text-[10px] text-text-muted">
          A local proxy enables Start/Stop; an external sidecar looks like http://headroom:8787.
        </p>
      </div>
      <div>
        <label for="headroom-timeout" class="mb-1 block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Timeout (ms)</label>
        <input
          id="headroom-timeout"
          type="number"
          bind:value={headroomTimeoutMs}
          onblur={handleHeadroomTimeoutBlur}
          placeholder="3000"
          class="w-full rounded-lg border border-border bg-surface px-3 py-2 font-mono text-xs text-text-main focus:outline-none focus:ring-1 focus:ring-brand-500"
        />
        <p class="mt-1 text-[10px] text-text-muted">Request timeout in milliseconds. Defaults to 3000 ms.</p>
      </div>
    </div>

    <div class="rounded-lg border border-border bg-surface-2/40 p-3">
      <div class="flex items-center justify-between gap-3">
        <div class="min-w-0">
          <p class="text-sm font-medium text-text-main">Autostart with 9router</p>
          <p class="text-[11px] text-text-muted">
            {!headroomStatus?.installed
              ? 'Requires Headroom to be installed first'
              : 'Launch the local Headroom proxy on 9router-next startup'}
          </p>
        </div>
        <Toggle
          checked={headroomAutostart}
          disabled={!headroomStatus?.installed}
          title={!headroomStatus?.installed ? 'Install Headroom first to enable autostart' : ''}
          onChange={() => handleToggleHeadroomAutostart(!headroomAutostart)}
        />
      </div>
    </div>

    <div class="rounded-lg border border-border bg-surface-2/40 p-3">
      {#if headroomManaged}
        <Button onclick={handleHeadroomStop} variant="ghost" fullWidth disabled={headroomActionLoading}>
          {headroomActionLoading ? 'Stopping…' : 'Stop Headroom'}
        </Button>
      {:else if headroomRunning}
        <p class="flex items-center gap-1.5 text-xs text-success">
          <span class="material-symbols-outlined text-[14px]">check_circle</span>
          Headroom proxy is reachable. You can enable the token saver.
        </p>
      {:else if headroomCanStart}
        <Button onclick={handleHeadroomStart} fullWidth disabled={headroomActionLoading}>
          {headroomActionLoading ? 'Starting…' : 'Start Headroom'}
        </Button>
      {:else if !headroomLocalUrl}
        <p class="flex items-start gap-1.5 text-xs text-warning">
          <span class="material-symbols-outlined text-[14px]">info</span>
          Start Headroom separately at the configured URL, then recheck.
        </p>
      {:else if !headroomStatus.python}
        <p class="flex items-start gap-1.5 text-xs text-warning">
          <span class="material-symbols-outlined text-[14px]">info</span>
          Python ≥ 3.10 is required for local managed mode. Install Python first, or use an
          external proxy URL.
        </p>
      {:else}
        <p class="text-sm font-medium text-text-main">Install, then click Start</p>
        <div class="mt-2 flex items-center gap-2">
          <pre class="flex-1 overflow-x-auto rounded-lg border border-border bg-surface p-2 font-mono text-[11px] text-text-main">{'pip install "headroom-ai[proxy]"'}</pre>
          <Button size="sm" variant="ghost" onclick={copyInstallCommand}>
            {copiedInstallCmd ? 'Copied' : 'Copy'}
          </Button>
        </div>
      {/if}

      {#if headroomActionError}
        <p class="mt-2 flex items-start gap-1.5 text-xs text-warning">
          <span class="material-symbols-outlined text-[14px]">error</span>
          {headroomActionError}
        </p>
      {/if}
    </div>
  </div>
</Modal>

<!-- MODAL: Confirmation for Extras -->
<ConfirmModal
  isOpen={!!extrasConfirm}
  title={extrasConfirm?.title ?? ''}
  message={extrasConfirm?.message ?? ''}
  confirmText={extrasConfirm?.confirmText ?? 'Confirm'}
  variant={extrasConfirm?.variant ?? 'primary'}
  onClose={() => (extrasConfirm = null)}
  onConfirm={() => {
    const fn = extrasConfirm?.onConfirm
    extrasConfirm = null
    fn?.()
  }}
/>
