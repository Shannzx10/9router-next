<script lang="ts">
  import { onMount } from 'svelte'
  import {
    api,
    type Combo,
    type PromptInjectionDoc,
    type PromptInjectionEntry,
    type PromptInjectionVariant,
    type PromptTemplate,
    type ProviderConnection,
    type ProviderNode,
  } from '../api/client'
  import ModelPickerModal from './combos/ModelPickerModal.svelte'
  import { notifications } from '../lib/notifications'
  import Button from '../lib/ui/Button.svelte'
  import ConfirmModal from '../lib/ui/ConfirmModal.svelte'
  import LoadingBlock from '../lib/ui/LoadingBlock.svelte'
  import Modal from '../lib/ui/Modal.svelte'
  import EntryFields from './prompt-injection/EntryFields.svelte'
  import GlobalSection from './prompt-injection/GlobalSection.svelte'
  import KeySection from './prompt-injection/KeySection.svelte'
  import ListEmpty from './prompt-injection/ListEmpty.svelte'
  import ModelSection from './prompt-injection/ModelSection.svelte'
  import PageHeader from './prompt-injection/PageHeader.svelte'
  import StackPreview from './prompt-injection/StackPreview.svelte'
  import SummaryTiles from './prompt-injection/SummaryTiles.svelte'
  import TemplatesSection from './prompt-injection/TemplatesSection.svelte'
  import { type KindFilter } from './prompt-injection/ui'
  import VariantsSection from './prompt-injection/VariantsSection.svelte'
  import {
    draftFromEntry,
    draftFromTemplate,
    draftToInput,
    emptyDraft,
    entryPreview,
    entryToInput,
    type EntryDraft,
  } from './prompt-injection/draft'

  // Prompt Injection (9Router Pro port): prompts attached to requests by
  // target coordinate — global, per API key, per model, per key+model — and
  // variants: custom-named models backed by one provider/model or combo,
  // served WITH their prompt while the raw backing stays undisturbed.
  // A request stacks its matches: global → key → variant → model → key+model.
  // Data lives in the `promptInjections` kv scope; templates in
  // `promptPresets` are a library only and never fire on their own.
  //
  // Model choices come from the shared ModelPickerModal (the Playground /
  // Combos picker), fed by the same connections/combos/providerNodes props.
  // The document's own `models` list is the backend static catalog, which
  // has no entry for per-key providers like Hoonify — their models only
  // exist in the frontend catalog the picker resolves — so a picker built
  // on doc.models silently hid every Hoonify model.
  interface Props {
    connections?: ProviderConnection[]
    combos?: Combo[]
    providerNodes?: ProviderNode[]
  }

  let { connections = [], combos = [], providerNodes = [] }: Props = $props()

  let doc = $state<PromptInjectionDoc | null>(null)
  let loading = $state(true)
  let loadError = $state('')

  async function load() {
    loading = true
    loadError = ''
    try {
      doc = await api.getPromptInjection()
    } catch (e) {
      loadError = e instanceof Error ? e.message : String(e)
      doc = null
    } finally {
      loading = false
    }
  }

  onMount(load)

  let variantRows = $derived(
    doc ? Object.entries(doc.variants).sort(([a], [b]) => a.localeCompare(b)) : []
  )
  let promptRows = $derived(
    doc ? Object.entries(doc.prompts).sort(([a], [b]) => a.localeCompare(b)) : []
  )
  let byKeyRows = $derived(
    doc ? Object.entries(doc.byKey).sort(([a], [b]) => a.localeCompare(b)) : []
  )
  let keyModelRows = $derived(
    doc
      ? Object.entries(doc.byKeyModel).flatMap(([keyId, models]) =>
          Object.entries(models).map(([model, entry]) => ({ keyId, model, entry }))
        )
      : []
  )

  // --- filtering ------------------------------------------------------------
  let kindFilter = $state<KindFilter>('all')
  let query = $state('')
  let needle = $derived(query.trim().toLowerCase())
  const matches = (haystack: string) => !needle || haystack.toLowerCase().includes(needle)

  let visibleVariants = $derived(
    variantRows.filter(([name, variant]) =>
      matches([name, variant.name ?? '', variant.model, variant.mode, variant.position, entryPreview(variant)].join(' '))
    )
  )
  let visiblePrompts = $derived(
    promptRows.filter(([model, entry]) =>
      matches([model, entry.name ?? '', entry.mode, entryPreview(entry)].join(' '))
    )
  )
  let visibleByKey = $derived(
    byKeyRows.filter(([keyId, entry]) => matches([keyId, keyLabel(keyId), entry.mode, entryPreview(entry)].join(' ')))
  )
  let visibleKeyModels = $derived(
    keyModelRows.filter((row) =>
      matches([row.keyId, keyLabel(row.keyId), row.model, row.entry.mode, entryPreview(row.entry)].join(' '))
    )
  )
  let visibleTemplates = $derived(
    doc
      ? doc.templates.filter((template) =>
          matches([template.name, template.mode, template.position, entryPreview(template)].join(' '))
        )
      : []
  )
  let globalMatches = $derived(
    !doc?.global
      ? false
      : matches(
          [doc.global.name ?? '', 'global', doc.global.mode, entryPreview(doc.global)].join(' ')
        )
  )

  // Totals drive the header chip and the tab counts; `shownCount` is what the
  // current filter actually renders, so the chip can say "3 of 9".
  let allEntries = $derived(
    doc
      ? [
          ...(doc.global ? [doc.global] : []),
          ...variantRows.map(([, variant]) => variant),
          ...promptRows.map(([, entry]) => entry),
          ...byKeyRows.map(([, entry]) => entry),
          ...keyModelRows.map((row) => row.entry),
        ]
      : []
  )
  let totalTargets = $derived(allEntries.length)
  let enabledCount = $derived(allEntries.filter((entry) => entry.enabled).length)

  let kindTabs = $derived<Array<{ id: KindFilter; label: string; count: number }>>([
    { id: 'all', label: 'All targets', count: totalTargets },
    { id: 'variant', label: 'Variants', count: variantRows.length },
    { id: 'global', label: 'Global', count: doc?.global ? 1 : 0 },
    { id: 'model', label: 'Per model', count: promptRows.length },
    { id: 'key', label: 'Per key', count: byKeyRows.length + keyModelRows.length },
    { id: 'template', label: 'Templates', count: doc?.templates.length ?? 0 },
  ])

  // Targets plus templates is what the "All" view renders; a search that
  // matches only a template must not report "0 of 6" next to a visible row.
  let totalRows = $derived(totalTargets + (doc?.templates.length ?? 0))
  let shownCount = $derived(
    (kindFilter === 'all' || kindFilter === 'variant' ? visibleVariants.length : 0) +
      (kindFilter === 'all' || kindFilter === 'global' ? (globalMatches ? 1 : 0) : 0) +
      (kindFilter === 'all' || kindFilter === 'model' ? visiblePrompts.length : 0) +
      (kindFilter === 'all' || kindFilter === 'key' ? visibleByKey.length + visibleKeyModels.length : 0) +
      (kindFilter === 'all' || kindFilter === 'template' ? visibleTemplates.length : 0)
  )
  let filtered = $derived(kindFilter !== 'all' || needle.length > 0)
  let headerCount = $derived(
    kindFilter === 'template'
      ? `${visibleTemplates.length} template${visibleTemplates.length === 1 ? '' : 's'}`
      : filtered
        ? `${shownCount} of ${kindFilter === 'all' ? totalRows : totalTargets}`
        : `${totalTargets} injection${totalTargets === 1 ? '' : 's'}`
  )
  let showVariants = $derived(
    (kindFilter === 'all' || kindFilter === 'variant') && (!needle || visibleVariants.length > 0)
  )
  let showGlobal = $derived(
    (kindFilter === 'all' || kindFilter === 'global') && (!needle || globalMatches)
  )
  let showPrompts = $derived(
    (kindFilter === 'all' || kindFilter === 'model') && (!needle || visiblePrompts.length > 0)
  )
  let showKeys = $derived(
    (kindFilter === 'all' || kindFilter === 'key') &&
      (!needle || visibleByKey.length + visibleKeyModels.length > 0)
  )
  let showTemplates = $derived(
    (kindFilter === 'all' || kindFilter === 'template') && (!needle || visibleTemplates.length > 0)
  )
  let anySectionShown = $derived(showVariants || showGlobal || showPrompts || showKeys || showTemplates)

  function keyLabel(keyId: string): string {
    const found = doc?.keys.find((k) => k.id === keyId)
    if (found && found.name) return found.name
    return keyId.length > 14 ? `${keyId.slice(0, 14)}…` : keyId
  }

  // --- enable/disable straight from a list row -----------------------------
  let toggling = $state<string | null>(null)

  async function flipEnabled(tag: string, save: () => Promise<unknown>) {
    if (toggling) return
    toggling = tag
    try {
      await save()
      await load()
    } catch (e) {
      notifications.error(e instanceof Error ? e.message : String(e))
    } finally {
      toggling = null
    }
  }

  // --- confirmations (delete, bulk delete, import) ---------------------------
  let confirmOpen = $state(false)
  let confirmMessage = $state('')
  let confirmAction = $state<(() => Promise<void>) | null>(null)
  let confirmTitle = $state('Delete')
  let confirmText = $state('Delete')
  let confirmDone = $state('Deleted')
  let confirmVariant = $state<'danger' | 'primary'>('danger')
  let deleting = $state(false)

  function askConfirm(
    message: string,
    action: () => Promise<void>,
    title = 'Delete',
    text = 'Delete',
    done = 'Deleted',
    variant: 'danger' | 'primary' = 'danger'
  ) {
    confirmMessage = message
    confirmAction = action
    confirmTitle = title
    confirmText = text
    confirmDone = done
    confirmVariant = variant
    confirmOpen = true
  }

  const askDelete = (message: string, action: () => Promise<void>) => askConfirm(message, action)

  async function runConfirmedAction() {
    if (!confirmAction) return
    deleting = true
    try {
      await confirmAction()
      notifications.success(confirmDone)
      confirmOpen = false
    } catch (e) {
      notifications.error(e instanceof Error ? e.message : String(e))
    } finally {
      // Reload even on failure: a bulk action may have half-completed.
      deleting = false
      await load()
    }
  }

  // --- editor ----------------------------------------------------------------
  type EditorKind = 'variant' | 'global' | 'model' | 'key' | 'keymodel' | 'template'

  let editorOpen = $state(false)
  let editorKind = $state<EditorKind>('variant')
  let editorIsNew = $state(true)
  let saving = $state(false)
  let attemptedSave = $state(false)
  let fName = $state('')
  let fOriginalName = $state('')
  let fTemplateId = $state('')
  let fModel = $state('')
  let fKeyId = $state('')
  let fSampling = $state({ temperature: '', topP: '', maxTokens: '' })
  let draft = $state<EntryDraft>(emptyDraft())
  let tplName = $state('')
  let savingTpl = $state(false)
  // Shared model picker (Playground/Combos). A variant backing may be a
  // combo name; a per-model coordinate may not, so combos are offered only
  // in the variant editor.
  let modelPickerOpen = $state(false)
  let modelPickerCombos = $derived(editorKind === 'variant' ? combos : [])

  const editorTitles: Record<EditorKind, string> = {
    variant: 'Variant',
    global: 'Global injection',
    model: 'Per-model injection',
    key: 'Per-key injection',
    keymodel: 'Per-key + model injection',
    template: 'Template',
  }
  let editorTitle = $derived(
    `${editorIsNew ? 'New' : 'Edit'} ${editorTitles[editorKind].toLowerCase()}`
  )

  // --- inline validation (the same rules the Go handlers enforce) ------------
  // Errors surface once the first save is attempted; before that a pristine
  // form would shout at the user for not having typed yet.
  let nameProblem = $derived.by(() => {
    if (editorKind === 'variant') {
      const name = fName.trim()
      if (!name) return 'Give the variant a name.'
      if (name.includes('/')) return 'The variant name cannot contain “/”.'
      return ''
    }
    if (editorKind === 'template') return fName.trim() ? '' : 'Give the template a name.'
    return ''
  })
  let modelProblem = $derived(
    editorKind === 'variant' || editorKind === 'model' || editorKind === 'keymodel'
      ? fModel.trim()
        ? ''
        : editorKind === 'variant'
          ? 'Choose a backing model or combo.'
          : 'Choose a model.'
      : ''
  )
  let keyProblem = $derived(
    editorKind === 'key' || editorKind === 'keymodel'
      ? fKeyId.trim()
        ? ''
        : 'Choose an API key.'
      : ''
  )
  let entryProblem = $derived.by(() => {
    if (draft.mode === 'chat') {
      return draft.turns.some((t) => t.content.trim())
        ? ''
        : 'Scripted chat needs at least one non-empty turn.'
    }
    return draft.content.trim() ? '' : 'Write the prompt this injection attaches.'
  })
  let editorProblem = $derived(nameProblem || modelProblem || keyProblem || entryProblem)

  const fieldError = (problem: string) => (attemptedSave ? problem : '')

  function openEditor(kind: EditorKind) {
    editorKind = kind
    editorIsNew = true
    fName = ''
    fOriginalName = ''
    fTemplateId = ''
    fModel = ''
    fKeyId = doc?.keys[0]?.id ?? ''
    fSampling = { temperature: '', topP: '', maxTokens: '' }
    draft = emptyDraft()
    tplName = ''
    attemptedSave = false
    editorOpen = true
  }

  function openEditVariant(name: string, variant: PromptInjectionVariant) {
    openEditor('variant')
    editorIsNew = false
    fName = name
    fOriginalName = name
    fModel = variant.model
    fSampling = {
      temperature: variant.sampling?.temperature?.toString() ?? '',
      topP: variant.sampling?.top_p?.toString() ?? '',
      maxTokens: variant.sampling?.max_tokens?.toString() ?? '',
    }
    draft = draftFromEntry(variant)
  }

  function openEditGlobal() {
    if (!doc?.global) return
    openEditor('global')
    editorIsNew = false
    draft = draftFromEntry(doc.global)
  }

  function openEditModel(model: string, entry: PromptInjectionEntry) {
    openEditor('model')
    editorIsNew = false
    fModel = model
    draft = draftFromEntry(entry)
  }

  function openEditKey(keyId: string, entry: PromptInjectionEntry) {
    openEditor('key')
    editorIsNew = false
    fKeyId = keyId
    draft = draftFromEntry(entry)
  }

  function openEditKeyModel(keyId: string, model: string, entry: PromptInjectionEntry) {
    openEditor('keymodel')
    editorIsNew = false
    fKeyId = keyId
    fModel = model
    draft = draftFromEntry(entry)
  }

  function openEditTemplate(template: PromptTemplate) {
    openEditor('template')
    editorIsNew = false
    fTemplateId = template.id
    fName = template.name
    draft = draftFromEntry(template)
  }

  function applyTemplateToVariant(template: PromptTemplate) {
    openEditor('variant')
    draft = draftFromTemplate(template)
    tplName = ''
  }

  function parseSampling() {
    const temperature = parseFloat(fSampling.temperature)
    const topP = parseFloat(fSampling.topP)
    const maxTokens = parseInt(fSampling.maxTokens, 10)
    const sampling = {
      ...(Number.isFinite(temperature) ? { temperature } : {}),
      ...(Number.isFinite(topP) ? { top_p: topP } : {}),
      ...(Number.isFinite(maxTokens) ? { max_tokens: maxTokens } : {}),
    }
    return Object.keys(sampling).length ? sampling : undefined
  }

  async function saveEditor() {
    if (!doc) return
    attemptedSave = true
    // The inline errors above the fields are the message; no toast echo.
    if (editorProblem) return
    saving = true
    try {
      if (editorKind === 'variant') {
        const name = fName.trim()
        await api.savePromptInjectionVariant(name, fModel.trim(), draftToInput(draft), parseSampling())
        // A rename is save-new + delete-old; the new row is already live,
        // so a failed cleanup only leaves a stale duplicate behind.
        if (!editorIsNew && fOriginalName && fOriginalName !== name) {
          try {
            await api.deletePromptInjectionVariant(fOriginalName)
          } catch {
            notifications.warning(`Saved as "${name}", but the old name "${fOriginalName}" could not be removed`)
          }
        }
      } else if (editorKind === 'global') {
        await api.savePromptInjectionGlobal(draftToInput(draft))
      } else if (editorKind === 'model') {
        await api.savePromptInjectionModel(fModel.trim(), draftToInput(draft))
      } else if (editorKind === 'key') {
        await api.savePromptInjectionKey(fKeyId.trim(), draftToInput(draft))
      } else if (editorKind === 'keymodel') {
        await api.savePromptInjectionKeyModel(fKeyId.trim(), fModel.trim(), draftToInput(draft))
      } else if (editorKind === 'template') {
        await api.savePromptInjectionTemplate({
          ...(fTemplateId ? { id: fTemplateId } : {}),
          ...draftToInput(draft, false),
          name: fName.trim(),
        })
      }
      notifications.success('Saved')
      editorOpen = false
      await load()
    } catch (e) {
      notifications.error(e instanceof Error ? e.message : String(e))
    } finally {
      saving = false
    }
  }

  async function saveAsTemplate() {
    const name = tplName.trim()
    if (!name) {
      notifications.error('Give the template a name first')
      return
    }
    savingTpl = true
    try {
      await api.savePromptInjectionTemplate({ ...draftToInput(draft, false), name })
      notifications.success(`Template "${name}" saved`)
      tplName = ''
      await load()
    } catch (e) {
      notifications.error(e instanceof Error ? e.message : String(e))
    } finally {
      savingTpl = false
    }
  }

  // --- list row actions (each section passes its own coordinate) ------------
  function toggleVariant(name: string, variant: PromptInjectionVariant, enabled: boolean) {
    void flipEnabled(`v:${name}`, () =>
      api.savePromptInjectionVariant(
        name,
        variant.model,
        { ...entryToInput(variant), enabled },
        variant.sampling
      )
    )
  }

  function toggleGlobal(enabled: boolean) {
    const entry = doc?.global
    if (!entry) return
    void flipEnabled('global', () =>
      api.savePromptInjectionGlobal({ ...entryToInput(entry), enabled })
    )
  }

  function toggleModel(model: string, entry: PromptInjectionEntry, enabled: boolean) {
    void flipEnabled(`m:${model}`, () =>
      api.savePromptInjectionModel(model, { ...entryToInput(entry), enabled })
    )
  }

  function toggleKey(keyId: string, entry: PromptInjectionEntry, enabled: boolean) {
    void flipEnabled(`k:${keyId}`, () =>
      api.savePromptInjectionKey(keyId, { ...entryToInput(entry), enabled })
    )
  }

  function toggleKeyModel(
    keyId: string,
    model: string,
    entry: PromptInjectionEntry,
    enabled: boolean
  ) {
    void flipEnabled(`km:${keyId}|${model}`, () =>
      api.savePromptInjectionKeyModel(keyId, model, { ...entryToInput(entry), enabled })
    )
  }

  // --- bulk actions over the rows a section currently lists ------------------
  // Each job is one existing save/delete endpoint, so the server-side
  // validation of the single-coordinate path applies to every bulk write too.
  // Failures are collected, not aborted — a blocked row must not stop the rest.
  let bulkBusy = $state(false)

  async function runBatch(work: Array<() => Promise<unknown>>) {
    const failures: string[] = []
    for (const job of work) {
      try {
        await job()
      } catch (e) {
        failures.push(e instanceof Error ? e.message : String(e))
      }
    }
    return { done: work.length - failures.length, failures }
  }

  async function runBulk(
    jobs: Array<() => Promise<unknown>>,
    done: string,
    failure: string
  ): Promise<void> {
    if (bulkBusy || jobs.length === 0) return
    bulkBusy = true
    try {
      const result = await runBatch(jobs)
      if (result.failures.length) {
        throw new Error(`${failure}: ${result.failures.length} of ${jobs.length} failed — ${result.failures[0]}`)
      }
      notifications.success(done)
    } finally {
      bulkBusy = false
      await load()
    }
  }

  const plural = (n: number, noun: string) => `${n} ${noun}${n === 1 ? '' : 's'}`

  function bulkEnableVariants(enabled: boolean) {
    const jobs = visibleVariants
      .filter(([, v]) => v.enabled !== enabled)
      .map(([name, v]) => () =>
        api.savePromptInjectionVariant(name, v.model, { ...entryToInput(v), enabled }, v.sampling)
      )
    void runBulk(jobs, `${enabled ? 'Enabled' : 'Disabled'} ${plural(jobs.length, 'variant')}`, 'Bulk update')
  }

  function bulkDeleteVariants() {
    const rows = [...visibleVariants]
    askDelete(
      `Delete ${plural(rows.length, 'listed variant')}? Requests for these names will stop being served.`,
      () =>
        runBatch(rows.map(([name]) => () => api.deletePromptInjectionVariant(name))).then(
          (r) => {
            if (r.failures.length) throw new Error(`${r.failures.length} of ${rows.length} could not be deleted — ${r.failures[0]}`)
          }
        )
    )
  }

  function bulkEnableModels(enabled: boolean) {
    const jobs = visiblePrompts
      .filter(([, entry]) => entry.enabled !== enabled)
      .map(([model, entry]) => () =>
        api.savePromptInjectionModel(model, { ...entryToInput(entry), enabled })
      )
    void runBulk(jobs, `${enabled ? 'Enabled' : 'Disabled'} ${plural(jobs.length, 'model injection')}`, 'Bulk update')
  }

  function bulkDeleteModels() {
    const rows = [...visiblePrompts]
    askDelete(
      `Remove ${plural(rows.length, 'listed per-model injection')}? Every caller of these models loses the prompt.`,
      () =>
        runBatch(rows.map(([model]) => () => api.deletePromptInjectionModel(model))).then((r) => {
          if (r.failures.length) throw new Error(`${r.failures.length} of ${rows.length} could not be deleted — ${r.failures[0]}`)
        })
    )
  }

  function bulkEnableKeys(enabled: boolean) {
    const keyJobs = visibleByKey
      .filter(([, entry]) => entry.enabled !== enabled)
      .map(([keyId, entry]) => () =>
        api.savePromptInjectionKey(keyId, { ...entryToInput(entry), enabled })
      )
    const keyModelJobs = visibleKeyModels
      .filter((row) => row.entry.enabled !== enabled)
      .map((row) => () =>
        api.savePromptInjectionKeyModel(row.keyId, row.model, { ...entryToInput(row.entry), enabled })
      )
    const jobs = [...keyJobs, ...keyModelJobs]
    void runBulk(jobs, `${enabled ? 'Enabled' : 'Disabled'} ${plural(jobs.length, 'key injection')}`, 'Bulk update')
  }

  function bulkDeleteKeys() {
    const keyRows = [...visibleByKey]
    const keyModelRows = [...visibleKeyModels]
    const total = keyRows.length + keyModelRows.length
    askDelete(
      `Remove ${plural(total, 'listed key injection')}? Those requests lose the prompt.`,
      () =>
        runBatch([
          ...keyRows.map(([keyId]) => () => api.deletePromptInjectionKey(keyId)),
          ...keyModelRows.map((row) => () => api.deletePromptInjectionKey(row.keyId, row.model)),
        ]).then((r) => {
          if (r.failures.length) throw new Error(`${r.failures.length} of ${total} could not be deleted — ${r.failures[0]}`)
        })
    )
  }

  function bulkDeleteTemplates() {
    const rows = [...visibleTemplates]
    askDelete(
      `Delete ${plural(rows.length, 'listed template')}? Injections already copied from them are not affected.`,
      () =>
        runBatch(rows.map((t) => () => api.deletePromptInjectionTemplate(t.id))).then((r) => {
          if (r.failures.length) throw new Error(`${r.failures.length} of ${rows.length} could not be deleted — ${r.failures[0]}`)
        })
    )
  }

  // --- export / import ---------------------------------------------------------
  // The file is the GET document's writable half in the same shape the save
  // endpoints accept, so an import is a sequence of ordinary coordinate saves.
  type ImportBundle = {
    kind?: string
    version?: number
    global?: PromptInjectionEntry | null
    models?: Record<string, PromptInjectionEntry>
    byKey?: Record<string, PromptInjectionEntry>
    byKeyModel?: Record<string, Record<string, PromptInjectionEntry>>
    variants?: Record<string, PromptInjectionVariant>
    templates?: PromptTemplate[]
  }

  function exportData() {
    if (!doc) return
    const bundle: ImportBundle & { kind: string; version: number; exportedAt: string } = {
      kind: '9router-next.prompt-injection',
      version: 1,
      exportedAt: new Date().toISOString(),
      global: doc.global,
      models: doc.prompts,
      byKey: doc.byKey,
      byKeyModel: doc.byKeyModel,
      variants: doc.variants,
      templates: doc.templates,
    }
    const blob = new Blob([JSON.stringify(bundle, null, 2)], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const anchor = document.createElement('a')
    anchor.href = url
    anchor.download = `prompt-injection-${new Date().toISOString().slice(0, 10)}.json`
    anchor.click()
    URL.revokeObjectURL(url)
  }

  let importFileEl = $state<HTMLInputElement | null>(null)

  function pickImportFile() {
    importFileEl?.click()
  }

  async function onImportFile(event: Event) {
    const input = event.currentTarget as HTMLInputElement
    const file = input.files?.[0]
    input.value = ''
    if (!file) return
    let bundle: ImportBundle
    try {
      bundle = JSON.parse(await file.text()) as ImportBundle
    } catch {
      notifications.error('That file is not valid JSON')
      return
    }
    if (!bundle || typeof bundle !== 'object' || bundle.kind !== '9router-next.prompt-injection') {
      notifications.error('That file is not a prompt-injection export')
      return
    }
    const globalEntry = bundle.global
    const models = Object.entries(bundle.models && typeof bundle.models === 'object' ? bundle.models : {})
    const byKey = Object.entries(bundle.byKey && typeof bundle.byKey === 'object' ? bundle.byKey : {})
    const byKeyModel = Object.entries(
      bundle.byKeyModel && typeof bundle.byKeyModel === 'object' ? bundle.byKeyModel : {}
    ).flatMap(([keyId, scoped]) =>
      Object.entries(scoped ?? {}).map(([model, entry]) => ({ keyId, model, entry: entry as PromptInjectionEntry }))
    )
    const variants = Object.entries(
      bundle.variants && typeof bundle.variants === 'object' ? bundle.variants : {}
    )
    const templates = (Array.isArray(bundle.templates) ? bundle.templates : []).filter(
      (t) => t && t.name?.trim()
    )
    const total =
      (globalEntry ? 1 : 0) + models.length + byKey.length + byKeyModel.length + variants.length + templates.length
    if (total === 0) {
      notifications.error('That export carries no injections or templates')
      return
    }
    const parts = [
      globalEntry ? '1 global' : '',
      variants.length ? `${plural(variants.length, 'variant')}` : '',
      models.length ? `${plural(models.length, 'model injection')}` : '',
      byKey.length + byKeyModel.length ? `${plural(byKey.length + byKeyModel.length, 'key injection')}` : '',
      templates.length ? `${plural(templates.length, 'template')}` : '',
    ].filter(Boolean)
    askConfirm(
      `Import ${parts.join(', ')}? Matching targets on this gateway are overwritten.`,
      async () => {
        if (bulkBusy) return
        bulkBusy = true
        try {
          const jobs: Array<() => Promise<unknown>> = []
          if (globalEntry) {
            jobs.push(() => api.savePromptInjectionGlobal(entryToInput(globalEntry)))
          }
          for (const [name, v] of variants) {
            jobs.push(() =>
              api.savePromptInjectionVariant(
                name,
                v.model,
                { ...entryToInput(v), name: v.name ?? null },
                v.sampling
              )
            )
          }
          for (const [model, entry] of models) {
            jobs.push(() => api.savePromptInjectionModel(model, entryToInput(entry)))
          }
          for (const [keyId, entry] of byKey) {
            jobs.push(() => api.savePromptInjectionKey(keyId, entryToInput(entry)))
          }
          for (const row of byKeyModel) {
            jobs.push(() => api.savePromptInjectionKeyModel(row.keyId, row.model, entryToInput(row.entry)))
          }
          for (const template of templates) {
            jobs.push(() =>
              api.savePromptInjectionTemplate({
                ...(template.id ? { id: template.id } : {}),
                ...draftToInput(draftFromEntry(template), false),
                name: template.name,
              })
            )
          }
          const result = await runBatch(jobs)
          if (result.failures.length) {
            throw new Error(
              `${result.failures.length} of ${jobs.length} could not be imported — ${result.failures[0]}`
            )
          }
        } finally {
          bulkBusy = false
        }
      },
      'Import',
      'Import',
      'Imported',
      'primary'
    )
  }

  // --- request stack preview ---------------------------------------------------
  let previewOpen = $state(false)

  const inputCls =
    'h-9 w-full rounded-lg border border-border bg-surface-2 px-2.5 text-xs text-text-main placeholder:text-text-subtle focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500'
  const labelCls = 'mb-1 block text-[10px] font-semibold uppercase tracking-wider text-text-subtle'
</script>

<div class="flex min-w-0 flex-col gap-4">

  {#if loadError && doc}
    <div class="flex items-start gap-2 rounded-[10px] border border-error/40 bg-error/10 px-3.5 py-2.5 text-[11px] text-error" role="alert">
      <span class="material-symbols-outlined text-[15px] leading-none" aria-hidden="true">error</span>
      <span class="min-w-0 break-words">Refresh failed: {loadError}</span>
    </div>
  {/if}

  <PageHeader
    {headerCount}
    {totalTargets}
    {enabledCount}
    tabs={kindTabs}
    active={kindFilter}
    {query}
    {loading}
    onFilter={(id) => (kindFilter = id)}
    onQuery={(value) => (query = value)}
    onRefresh={load}
    onNewVariant={() => openEditor('variant')}
    onPreview={() => (previewOpen = true)}
    onExport={exportData}
    onImport={pickImportFile}
  />

  <SummaryTiles
    total={totalTargets}
    enabled={enabledCount}
    variants={variantRows.length}
    globalEntry={doc?.global ?? null}
    templates={doc?.templates.length ?? 0}
  />

  {#if loading && !doc}
    <section class="overflow-hidden rounded-[14px] border border-border bg-surface shadow-[var(--shadow-soft)]">
      <LoadingBlock label="Loading prompt injections…" />
    </section>
  {:else if loadError && !doc}
    <div class="rounded-[14px] border border-error/30 bg-error/5 px-4 py-8 text-center">
      <span class="material-symbols-outlined text-[28px] text-error" aria-hidden="true">cloud_off</span>
      <p class="mt-1 text-xs font-medium text-text-main">Prompt injections could not be read</p>
      <p class="mt-1 break-words text-[11px] text-text-muted">{loadError}</p>
      <div class="mt-3 flex justify-center">
        <Button variant="secondary" size="sm" onclick={load} loading={loading}>Try again</Button>
      </div>
    </div>
  {:else if doc}
    {#if !anySectionShown}
      <section class="overflow-hidden rounded-[14px] border border-border bg-surface shadow-[var(--shadow-soft)]">
        <ListEmpty
          icon="search_off"
          title="No injection matches the filter"
          hint="Try another name, target coordinate or prompt text."
        >
          {#snippet action()}
            <button
              type="button"
              onclick={() => {
                query = ''
                kindFilter = 'all'
              }}
              class="mt-1 inline-flex h-7 items-center gap-1 rounded-md border border-border bg-surface px-2.5 text-[11px] font-medium text-text-main transition-colors hover:border-brand-500/30 hover:text-brand-500"
            >
              <span class="material-symbols-outlined text-[14px]" aria-hidden="true">filter_alt_off</span>
              Clear filters
            </button>
          {/snippet}
        </ListEmpty>
      </section>
    {/if}

    {#if showVariants}
      <VariantsSection
        rows={visibleVariants}
        searching={needle.length > 0}
        busy={toggling !== null}
        onAdd={() => openEditor('variant')}
        onToggle={toggleVariant}
        onEdit={openEditVariant}
        bulkBusy={bulkBusy}
        onEnableAll={() => bulkEnableVariants(true)}
        onDisableAll={() => bulkEnableVariants(false)}
        onDeleteAll={bulkDeleteVariants}
        onDelete={(name) =>
          askDelete(`Delete variant "${name}"? Requests for it will stop being served.`, () =>
            api.deletePromptInjectionVariant(name).then(() => undefined)
          )}
      />
    {/if}

    {#if showGlobal}
      <GlobalSection
        entry={doc.global ?? null}
        busy={toggling !== null}
        onAdd={() => openEditor('global')}
        onToggle={toggleGlobal}
        onEdit={openEditGlobal}
        onDelete={() =>
          askDelete('Remove the global injection?', () =>
            api.deletePromptInjectionGlobal().then(() => undefined)
          )}
      />
    {/if}

    <div class="grid min-w-0 grid-cols-1 gap-3 lg:grid-cols-2">
      {#if showPrompts}
        <ModelSection
          rows={visiblePrompts}
          searching={needle.length > 0}
          busy={toggling !== null}
          onAdd={() => openEditor('model')}
          onToggle={toggleModel}
          onEdit={openEditModel}
          bulkBusy={bulkBusy}
          onEnableAll={() => bulkEnableModels(true)}
          onDisableAll={() => bulkEnableModels(false)}
          onDeleteAll={bulkDeleteModels}
          onDelete={(model) =>
            askDelete(`Remove the injection for model "${model}"?`, () =>
              api.deletePromptInjectionModel(model).then(() => undefined)
            )}
        />
      {/if}

      {#if showKeys}
        <KeySection
          byKey={visibleByKey}
          byKeyModel={visibleKeyModels}
          labelFor={keyLabel}
          searching={needle.length > 0}
          busy={toggling !== null}
          onAddKey={() => openEditor('key')}
          onAddKeyModel={() => openEditor('keymodel')}
          onToggleKey={toggleKey}
          onToggleKeyModel={toggleKeyModel}
          onEditKey={openEditKey}
          onEditKeyModel={openEditKeyModel}
          bulkBusy={bulkBusy}
          onEnableAll={() => bulkEnableKeys(true)}
          onDisableAll={() => bulkEnableKeys(false)}
          onDeleteAll={bulkDeleteKeys}
          onDeleteKey={(keyId) =>
            askDelete(`Remove the injection for key "${keyLabel(keyId)}"?`, () =>
              api.deletePromptInjectionKey(keyId).then(() => undefined)
            )}
          onDeleteKeyModel={(keyId, model) =>
            askDelete(
              `Remove the injection for key "${keyLabel(keyId)}" on model "${model}"?`,
              () => api.deletePromptInjectionKey(keyId, model).then(() => undefined)
            )}
        />
      {/if}
    </div>

    {#if showTemplates}
      <TemplatesSection
        templates={visibleTemplates}
        searching={needle.length > 0}
        onAdd={() => openEditor('template')}
        onUse={applyTemplateToVariant}
        onEdit={openEditTemplate}
        bulkBusy={bulkBusy}
        onDeleteAll={bulkDeleteTemplates}
        onDelete={(template) =>
          askDelete(
            `Delete template "${template.name}"? Injections copied from it are not affected.`,
            () => api.deletePromptInjectionTemplate(template.id).then(() => undefined)
          )}
      />
    {/if}
  {/if}
</div>

{#snippet modelField(label: string, placeholder: string)}
  <div>
    <span class={labelCls}>{label}</span>
    <button
      type="button"
      onclick={() => (modelPickerOpen = true)}
      aria-label={label}
      class="flex h-11 w-full cursor-pointer items-center gap-2 rounded-lg border bg-surface-2 px-3 text-left transition-colors hover:border-brand-500/50 focus:border-brand-500 focus:outline-none {attemptedSave &&
      modelProblem
        ? 'border-error'
        : 'border-border'}"
    >
      <span
        class="min-w-0 flex-1 truncate font-mono text-sm {fModel
          ? 'text-text-main'
          : 'text-text-subtle'}"
      >
        {fModel || placeholder}
      </span>
      <span class="material-symbols-outlined shrink-0 text-[19px] text-text-muted" aria-hidden="true">
        expand_more
      </span>
    </button>
    {#if attemptedSave && modelProblem}
      <p class="mt-1 text-[10px] text-error">{modelProblem}</p>
    {/if}
  </div>
{/snippet}

<Modal
  isOpen={editorOpen}
  onClose={() => (editorOpen = false)}
  title={editorTitle}
  icon="text_snippet"
  size="lg"
>
  <div class="space-y-3.5">
    {#if editorKind === 'variant'}
      <div>
        <label for="pi-variant-name" class={labelCls}>Variant name</label>
        <input
          id="pi-variant-name"
          type="text"
          bind:value={fName}
          maxlength="80"
          placeholder="e.g. deepseek-uncensored"
          aria-invalid={attemptedSave && !!nameProblem}
          class="{inputCls} font-mono {attemptedSave && nameProblem ? 'border-error focus:border-error focus:ring-error' : ''}"
        />
        {#if attemptedSave && nameProblem}
          <p class="mt-1 text-[10px] text-error">{nameProblem}</p>
        {:else}
          <p class="mt-1 text-[10px] text-text-subtle">No “/” — clients request this exact name as the model.</p>
        {/if}
      </div>
      {@render modelField('Backing — a provider/model or a combo name', 'Select a model or combo…')}
      <div>
        <span class={labelCls}>Locked sampling <span class="normal-case tracking-normal text-text-subtle">(optional — overrides the client)</span></span>
        <div class="grid grid-cols-1 gap-2 sm:grid-cols-3">
          <input type="text" inputmode="decimal" bind:value={fSampling.temperature} placeholder="temperature 0–2" class="{inputCls} font-mono" />
          <input type="text" inputmode="decimal" bind:value={fSampling.topP} placeholder="top_p 0–1" class="{inputCls} font-mono" />
          <input type="text" inputmode="numeric" bind:value={fSampling.maxTokens} placeholder="max_tokens" class="{inputCls} font-mono" />
        </div>
      </div>
    {:else if editorKind === 'model' || editorKind === 'keymodel'}
      {#if editorKind === 'keymodel'}
        <div>
          <span class={labelCls}>API key</span>
          {#if (doc?.keys.length ?? 0) > 0}
            <select bind:value={fKeyId} class="{inputCls} {attemptedSave && keyProblem ? 'border-error' : ''}">
              {#each doc?.keys ?? [] as key (key.id)}
                <option value={key.id}>{key.name || key.id}</option>
              {/each}
            </select>
          {:else}
            <input type="text" bind:value={fKeyId} placeholder="API key id" class="{inputCls} font-mono {attemptedSave && keyProblem ? 'border-error' : ''}" />
          {/if}
          {#if attemptedSave && keyProblem}
            <p class="mt-1 text-[10px] text-error">{keyProblem}</p>
          {/if}
        </div>
      {/if}
      {@render modelField('Model', 'Select a model…')}
    {:else if editorKind === 'key'}
      <div>
        <span class={labelCls}>API key</span>
        {#if (doc?.keys.length ?? 0) > 0}
          <select bind:value={fKeyId} class="{inputCls} {attemptedSave && keyProblem ? 'border-error' : ''}">
            {#each doc?.keys ?? [] as key (key.id)}
              <option value={key.id}>{key.name || key.id}</option>
            {/each}
          </select>
        {:else}
          <input type="text" bind:value={fKeyId} placeholder="API key id" class="{inputCls} font-mono {attemptedSave && keyProblem ? 'border-error' : ''}" />
        {/if}
        {#if attemptedSave && keyProblem}
          <p class="mt-1 text-[10px] text-error">{keyProblem}</p>
        {/if}
      </div>
    {:else if editorKind === 'template'}
      <div>
        <label for="pi-template-name" class={labelCls}>Template name</label>
        <input
          id="pi-template-name"
          type="text"
          bind:value={fName}
          maxlength="80"
          placeholder="e.g. Terse answers"
          class="{inputCls} {attemptedSave && nameProblem ? 'border-error' : ''}"
        />
        {#if attemptedSave && nameProblem}
          <p class="mt-1 text-[10px] text-error">{nameProblem}</p>
        {/if}
      </div>
    {/if}

    <EntryFields
      bind:draft
      templates={doc?.templates ?? []}
      showName={editorKind !== 'template'}
      error={fieldError(entryProblem)}
    />

    {#if editorKind !== 'template'}
      <div class="rounded-lg border border-border-subtle bg-surface-2/40 p-2.5">
        <label for="pi-template-save" class={labelCls}>Save this prompt as a template</label>
        <div class="flex gap-2">
          <input
            id="pi-template-save"
            type="text"
            bind:value={tplName}
            maxlength="80"
            placeholder="Template name"
            class={inputCls}
          />
          <Button variant="secondary" size="sm" onclick={saveAsTemplate} loading={savingTpl}>Save</Button>
        </div>
      </div>
    {/if}
  </div>
  {#snippet footer()}
    <Button variant="ghost" onclick={() => (editorOpen = false)} disabled={saving}>Cancel</Button>
    <Button onclick={saveEditor} loading={saving}>{editorIsNew ? 'Create' : 'Save changes'}</Button>
  {/snippet}
</Modal>

<ModelPickerModal
  isOpen={modelPickerOpen}
  target="injection"
  {connections}
  combos={modelPickerCombos}
  {providerNodes}
  addedModelValues={fModel ? [fModel] : []}
  onSelect={(val) => {
    fModel = val
    modelPickerOpen = false
  }}
  onDeselect={() => {
    fModel = ''
    modelPickerOpen = false
  }}
  onClose={() => (modelPickerOpen = false)}
/>

<StackPreview
  isOpen={previewOpen}
  onClose={() => (previewOpen = false)}
  {doc}
  {connections}
  {providerNodes}
/>

<input
  bind:this={importFileEl}
  type="file"
  accept="application/json,.json"
  class="hidden"
  aria-hidden="true"
  tabindex="-1"
  onchange={onImportFile}
/>

<ConfirmModal
  isOpen={confirmOpen}
  onClose={() => (confirmOpen = false)}
  onConfirm={runConfirmedAction}
  title={confirmTitle}
  message={confirmMessage}
  confirmText={confirmText}
  variant={confirmVariant}
  loading={deleting}
/>
