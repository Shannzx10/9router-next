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
  import Badge from '../lib/ui/Badge.svelte'
  import Button from '../lib/ui/Button.svelte'
  import Card from '../lib/ui/Card.svelte'
  import ConfirmModal from '../lib/ui/ConfirmModal.svelte'
  import LoadingBlock from '../lib/ui/LoadingBlock.svelte'
  import Modal from '../lib/ui/Modal.svelte'
  import Toggle from '../lib/ui/Toggle.svelte'
  import EntryFields from './prompt-injection/EntryFields.svelte'
  import Picker from './prompt-injection/Picker.svelte'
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

  const inputCls =
    'w-full rounded-[10px] border border-border bg-surface-2 px-3 py-2 text-sm text-text-main placeholder:text-text-subtle focus:border-brand-500/60 focus:outline-none'
  const labelCls = 'mb-1.5 block text-xs font-medium text-text-muted'
</script>

<div class="space-y-4">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <p class="max-w-2xl text-sm text-text-muted">
      Prompts attached to requests by target. A request stacks its matches in order:
      <span class="text-text-main">global → key → variant → model → key + model</span>.
      Changes take effect within a few seconds — no restart needed.
    </p>
    <Button variant="secondary" size="sm" icon="refresh" onclick={load} loading={loading}>Refresh</Button>
  </div>

  {#if loading && !doc}
    <LoadingBlock label="Loading prompt injections…" />
  {:else if loadError && !doc}
    <Card>
      <div class="flex flex-col items-center gap-3 py-6 text-center">
        <p class="text-sm text-text-muted">Failed to load: {loadError}</p>
        <Button variant="secondary" size="sm" onclick={load}>Try again</Button>
      </div>
    </Card>
  {:else if doc}
    <!-- Variants -->
    <Card title="Variants" subtitle="Custom-named models: picking the variant serves its backing model with this prompt; the raw model stays untouched.">
      {#snippet action()}
        <Button size="sm" icon="add" onclick={() => openEditor('variant')}>New variant</Button>
      {/snippet}
      {#if variantRows.length === 0}
        <p class="py-2 text-sm text-text-muted">No variants yet.</p>
      {:else}
        <div class="divide-y divide-border-subtle">
          {#each variantRows as [name, variant] (name)}
            <div class="flex flex-wrap items-center gap-3 py-3">
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="font-medium text-text-main">{variant.name || name}</span>
                  {#if variant.name && variant.name !== name}
                    <span class="text-xs text-text-subtle">as {name}</span>
                  {/if}
                  <Badge tone="primary" size="sm">{variant.mode}</Badge>
                  <Badge tone="neutral" size="sm">{variant.position}</Badge>
                  {#if variant.sampling}<Badge tone="info" size="sm">sampling locked</Badge>{/if}
                  {#if !variant.enabled}<Badge tone="warning" size="sm">disabled</Badge>{/if}
                </div>
                <p class="mt-0.5 truncate text-xs text-text-muted">
                  → {variant.model} · {entryPreview(variant)}
                </p>
              </div>
              <Toggle
                checked={variant.enabled}
                label="Enabled"
                size="sm"
                disabled={toggling !== null}
                onChange={(v) =>
                  flipEnabled(name, () =>
                    api.savePromptInjectionVariant(
                      name,
                      variant.model,
                      { ...entryToInput(variant), enabled: v },
                      variant.sampling
                    )
                  )}
              />
              <Button variant="ghost" size="sm" onclick={() => openEditVariant(name, variant)}>Edit</Button>
              <Button
                variant="ghost"
                size="sm"
                onclick={() =>
                  askDelete(`Delete variant "${name}"? Requests for it will stop being served.`, () =>
                    api.deletePromptInjectionVariant(name).then(() => undefined)
                  )}
              >
                Delete
              </Button>
            </div>
          {/each}
        </div>
      {/if}
    </Card>

    <!-- Global -->
    <Card title="Global" subtitle="One injection applied to every request, before any narrower target.">
      {#snippet action()}
        {#if doc?.global}
          <Button size="sm" variant="secondary" onclick={openEditGlobal}>Edit</Button>
        {:else}
          <Button size="sm" icon="add" onclick={() => openEditor('global')}>Add global</Button>
        {/if}
      {/snippet}
      {#if doc.global}
        <div class="flex flex-wrap items-center gap-3">
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              {#if doc.global.name}<span class="font-medium text-text-main">{doc.global.name}</span>{/if}
              <Badge tone="primary" size="sm">{doc.global.mode}</Badge>
              <Badge tone="neutral" size="sm">{doc.global.position}</Badge>
              {#if !doc.global.enabled}<Badge tone="warning" size="sm">disabled</Badge>{/if}
            </div>
            <p class="mt-0.5 truncate text-xs text-text-muted">{entryPreview(doc.global)}</p>
          </div>
          <Toggle
            checked={doc.global.enabled}
            label="Enabled"
            size="sm"
            disabled={toggling !== null}
            onChange={(v) =>
              flipEnabled('global', () =>
                api.savePromptInjectionGlobal({ ...entryToInput(doc!.global!), enabled: v })
              )}
          />
          <Button
            variant="ghost"
            size="sm"
            onclick={() =>
              askDelete('Remove the global injection?', () =>
                api.deletePromptInjectionGlobal().then(() => undefined)
              )}
          >
            Delete
          </Button>
        </div>
      {:else}
        <p class="py-2 text-sm text-text-muted">No global injection.</p>
      {/if}
    </Card>

    <!-- Per model -->
    <Card title="Per model" subtitle="One injection for every request served by a model, whoever asks.">
      {#snippet action()}
        <Button size="sm" icon="add" onclick={() => openEditor('model')}>Add</Button>
      {/snippet}
      {#if promptRows.length === 0}
        <p class="py-2 text-sm text-text-muted">No per-model injections.</p>
      {:else}
        <div class="divide-y divide-border-subtle">
          {#each promptRows as [model, entry] (model)}
            <div class="flex flex-wrap items-center gap-3 py-3">
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="font-medium text-text-main">{entry.name || model}</span>
                  <Badge tone="primary" size="sm">{entry.mode}</Badge>
                  {#if !entry.enabled}<Badge tone="warning" size="sm">disabled</Badge>{/if}
                </div>
                <p class="mt-0.5 truncate text-xs text-text-muted">{model} · {entryPreview(entry)}</p>
              </div>
              <Toggle
                checked={entry.enabled}
                label="Enabled"
                size="sm"
                disabled={toggling !== null}
                onChange={(v) =>
                  flipEnabled(model, () =>
                    api.savePromptInjectionModel(model, { ...entryToInput(entry), enabled: v })
                  )}
              />
              <Button variant="ghost" size="sm" onclick={() => openEditModel(model, entry)}>Edit</Button>
              <Button
                variant="ghost"
                size="sm"
                onclick={() =>
                  askDelete(`Remove the injection for model "${model}"?`, () =>
                    api.deletePromptInjectionModel(model).then(() => undefined)
                  )}
              >
                Delete
              </Button>
            </div>
          {/each}
        </div>
      {/if}
    </Card>

    <!-- Per key -->
    <Card title="Per API key" subtitle="Injections that only fire for one client key — plain, or narrowed to one model.">
      {#snippet action()}
        <div class="flex gap-2">
          <Button size="sm" variant="secondary" onclick={() => openEditor('keymodel')}>Key + model</Button>
          <Button size="sm" icon="add" onclick={() => openEditor('key')}>Add</Button>
        </div>
      {/snippet}
      {#if byKeyRows.length === 0 && keyModelRows.length === 0}
        <p class="py-2 text-sm text-text-muted">No per-key injections.</p>
      {:else}
        <div class="divide-y divide-border-subtle">
          {#each byKeyRows as [keyId, entry] (keyId)}
            <div class="flex flex-wrap items-center gap-3 py-3">
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="font-medium text-text-main">{keyLabel(keyId)}</span>
                  <Badge tone="neutral" size="sm">all models</Badge>
                  <Badge tone="primary" size="sm">{entry.mode}</Badge>
                  {#if !entry.enabled}<Badge tone="warning" size="sm">disabled</Badge>{/if}
                </div>
                <p class="mt-0.5 truncate text-xs text-text-muted">{entryPreview(entry)}</p>
              </div>
              <Toggle
                checked={entry.enabled}
                label="Enabled"
                size="sm"
                disabled={toggling !== null}
                onChange={(v) =>
                  flipEnabled(keyId, () =>
                    api.savePromptInjectionKey(keyId, { ...entryToInput(entry), enabled: v })
                  )}
              />
              <Button variant="ghost" size="sm" onclick={() => openEditKey(keyId, entry)}>Edit</Button>
              <Button
                variant="ghost"
                size="sm"
                onclick={() =>
                  askDelete(`Remove the injection for key "${keyLabel(keyId)}"?`, () =>
                    api.deletePromptInjectionKey(keyId).then(() => undefined)
                  )}
              >
                Delete
              </Button>
            </div>
          {/each}
          {#each keyModelRows as row (row.keyId + '|' + row.model)}
            <div class="flex flex-wrap items-center gap-3 py-3">
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="font-medium text-text-main">{keyLabel(row.keyId)}</span>
                  <Badge tone="neutral" size="sm">{row.model}</Badge>
                  <Badge tone="primary" size="sm">{row.entry.mode}</Badge>
                  {#if !row.entry.enabled}<Badge tone="warning" size="sm">disabled</Badge>{/if}
                </div>
                <p class="mt-0.5 truncate text-xs text-text-muted">{entryPreview(row.entry)}</p>
              </div>
              <Toggle
                checked={row.entry.enabled}
                label="Enabled"
                size="sm"
                disabled={toggling !== null}
                onChange={(v) =>
                  flipEnabled(row.keyId + '|' + row.model, () =>
                    api.savePromptInjectionKeyModel(row.keyId, row.model, {
                      ...entryToInput(row.entry),
                      enabled: v,
                    })
                  )}
              />
              <Button variant="ghost" size="sm" onclick={() => openEditKeyModel(row.keyId, row.model, row.entry)}>
                Edit
              </Button>
              <Button
                variant="ghost"
                size="sm"
                onclick={() =>
                  askDelete(`Remove the injection for key "${keyLabel(row.keyId)}" on model "${row.model}"?`, () =>
                    api.deletePromptInjectionKey(row.keyId, row.model).then(() => undefined)
                  )}
              >
                Delete
              </Button>
            </div>
          {/each}
        </div>
      {/if}
    </Card>

    <!-- Templates -->
    <Card title="Templates" subtitle="A reusable prompt library. Applying a template copies it into an injection — templates never fire on their own.">
      {#snippet action()}
        <Button size="sm" icon="add" onclick={() => openEditor('template')}>New template</Button>
      {/snippet}
      {#if doc.templates.length === 0}
        <p class="py-2 text-sm text-text-muted">No templates yet.</p>
      {:else}
        <div class="divide-y divide-border-subtle">
          {#each doc.templates as template (template.id)}
            <div class="flex flex-wrap items-center gap-3 py-3">
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="font-medium text-text-main">{template.name}</span>
                  <Badge tone="primary" size="sm">{template.mode}</Badge>
                  <Badge tone="neutral" size="sm">{template.position}</Badge>
                </div>
                <p class="mt-0.5 truncate text-xs text-text-muted">{entryPreview(template)}</p>
              </div>
              <Button variant="secondary" size="sm" onclick={() => applyTemplateToVariant(template)}>
                Use as variant
              </Button>
              <Button variant="ghost" size="sm" onclick={() => openEditTemplate(template)}>Edit</Button>
              <Button
                variant="ghost"
                size="sm"
                onclick={() =>
                  askDelete(`Delete template "${template.name}"? Injections copied from it are not affected.`, () =>
                    api.deletePromptInjectionTemplate(template.id).then(() => undefined)
                  )}
              >
                Delete
              </Button>
            </div>
          {/each}
        </div>
      {/if}
    </Card>
  {/if}
</div>

<!-- Editor -->
<Modal isOpen={editorOpen} onClose={() => (editorOpen = false)} title={editorTitle} size="lg">
  <div class="space-y-4">
    {#if editorKind === 'variant'}
      <div>
        <span class={labelCls}>Variant name</span>
        <input type="text" bind:value={fName} maxlength="80" placeholder="e.g. deepseek-uncensored" class={inputCls} />
        <p class="mt-1 text-xs text-text-subtle">No “/” — clients request this exact name as the model.</p>
      </div>
      <Picker
        label="Backing — a provider/model or a combo name"
        bind:value={fModel}
        options={[...(doc?.combos ?? []), ...(doc?.models ?? [])]}
        placeholder="provider/model or combo"
      />
      <div>
        <span class={labelCls}>Locked sampling (optional — overrides the client)</span>
        <div class="grid grid-cols-3 gap-2">
          <input type="text" inputmode="decimal" bind:value={fSampling.temperature} placeholder="temperature 0–2" class={inputCls} />
          <input type="text" inputmode="decimal" bind:value={fSampling.topP} placeholder="top_p 0–1" class={inputCls} />
          <input type="text" inputmode="numeric" bind:value={fSampling.maxTokens} placeholder="max_tokens" class={inputCls} />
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
            <input type="text" bind:value={fKeyId} placeholder="API key id" class={inputCls} />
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
          <input type="text" bind:value={fKeyId} placeholder="API key id" class={inputCls} />
        {/if}
      </div>
    {:else if editorKind === 'template'}
      <div>
        <span class={labelCls}>Template name</span>
        <input type="text" bind:value={fName} maxlength="80" placeholder="e.g. Terse answers" class={inputCls} />
      </div>
    {/if}

    <EntryFields bind:draft templates={doc?.templates ?? []} showName={editorKind !== 'template'} />

    {#if editorKind !== 'template'}
      <div class="border-t border-border-subtle pt-3">
        <span class={labelCls}>Save this prompt as a template</span>
        <div class="flex gap-2">
          <input type="text" bind:value={tplName} maxlength="80" placeholder="Template name" class={inputCls} />
          <Button variant="secondary" onclick={saveAsTemplate} loading={savingTpl}>Save</Button>
        </div>
      </div>
    {/if}
  </div>
  {#snippet footer()}
    <Button variant="ghost" onclick={() => (editorOpen = false)} disabled={saving}>Cancel</Button>
    <Button onclick={saveEditor} loading={saving}>Save</Button>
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
