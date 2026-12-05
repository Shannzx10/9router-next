<script lang="ts">
  import { onMount } from 'svelte'
  import {
    api,
    type PromptInjectionDoc,
    type PromptInjectionEntry,
    type PromptInjectionVariant,
    type PromptTemplate,
  } from '../api/client'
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
  import Picker from './prompt-injection/Picker.svelte'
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

  // --- delete confirmation ---------------------------------------------------
  let confirmOpen = $state(false)
  let confirmMessage = $state('')
  let confirmAction = $state<(() => Promise<void>) | null>(null)
  let deleting = $state(false)

  function askDelete(message: string, action: () => Promise<void>) {
    confirmMessage = message
    confirmAction = action
    confirmOpen = true
  }

  async function runConfirmedDelete() {
    if (!confirmAction) return
    deleting = true
    try {
      await confirmAction()
      notifications.success('Deleted')
      confirmOpen = false
      await load()
    } catch (e) {
      notifications.error(e instanceof Error ? e.message : String(e))
    } finally {
      deleting = false
    }
  }

  // --- editor ----------------------------------------------------------------
  type EditorKind = 'variant' | 'global' | 'model' | 'key' | 'keymodel' | 'template'

  let editorOpen = $state(false)
  let editorKind = $state<EditorKind>('variant')
  let editorIsNew = $state(true)
  let saving = $state(false)
  let fName = $state('')
  let fOriginalName = $state('')
  let fTemplateId = $state('')
  let fModel = $state('')
  let fKeyId = $state('')
  let fSampling = $state({ temperature: '', topP: '', maxTokens: '' })
  let draft = $state<EntryDraft>(emptyDraft())
  let tplName = $state('')
  let savingTpl = $state(false)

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
        onDelete={(template) =>
          askDelete(
            `Delete template "${template.name}"? Injections copied from it are not affected.`,
            () => api.deletePromptInjectionTemplate(template.id).then(() => undefined)
          )}
      />
    {/if}
  {/if}
</div>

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
          class="{inputCls} font-mono"
        />
        <p class="mt-1 text-[10px] text-text-subtle">No “/” — clients request this exact name as the model.</p>
      </div>
      <Picker
        label="Backing — a provider/model or a combo name"
        bind:value={fModel}
        options={[...(doc?.combos ?? []), ...(doc?.models ?? [])]}
        placeholder="provider/model or combo"
      />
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
            <select bind:value={fKeyId} class={inputCls}>
              {#each doc?.keys ?? [] as key (key.id)}
                <option value={key.id}>{key.name || key.id}</option>
              {/each}
            </select>
          {:else}
            <input type="text" bind:value={fKeyId} placeholder="API key id" class="{inputCls} font-mono" />
          {/if}
        </div>
      {/if}
      <Picker label="Model" bind:value={fModel} options={doc?.models ?? []} placeholder="provider/model" />
    {:else if editorKind === 'key'}
      <div>
        <span class={labelCls}>API key</span>
        {#if (doc?.keys.length ?? 0) > 0}
          <select bind:value={fKeyId} class={inputCls}>
            {#each doc?.keys ?? [] as key (key.id)}
              <option value={key.id}>{key.name || key.id}</option>
            {/each}
          </select>
        {:else}
          <input type="text" bind:value={fKeyId} placeholder="API key id" class="{inputCls} font-mono" />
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
          class={inputCls}
        />
      </div>
    {/if}

    <EntryFields bind:draft templates={doc?.templates ?? []} showName={editorKind !== 'template'} />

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

<ConfirmModal
  isOpen={confirmOpen}
  onClose={() => (confirmOpen = false)}
  onConfirm={runConfirmedDelete}
  title="Delete"
  message={confirmMessage}
  confirmText="Delete"
  loading={deleting}
/>
