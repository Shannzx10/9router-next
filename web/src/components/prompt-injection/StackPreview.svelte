<script lang="ts">
  import type {
    PromptInjectionDoc,
    PromptInjectionEntry,
    ProviderConnection,
    ProviderNode,
  } from '../../api/types'
  import Button from '../../lib/ui/Button.svelte'
  import Modal from '../../lib/ui/Modal.svelte'
  import { resolveModelPickerGroups } from '../combos/pickerData'
  import { entryPreview } from './draft'
  import Picker from './Picker.svelte'

  // Answers "what would this request actually carry?" without sending it.
  // The stack mirrors internal/handlers/chat/prompt_injection.go: global →
  // key → variant → model → key + model, an enabled variant pick suppresses
  // the model scopes, and single/chat entries are grouped exactly the way
  // applyInjectStackToBody joins them (prepend texts, append texts, turns).
  let {
    isOpen,
    onClose,
    doc,
    connections = [],
    providerNodes = [],
  }: {
    isOpen: boolean
    onClose: () => void
    doc: PromptInjectionDoc | null
    connections?: ProviderConnection[]
    providerNodes?: ProviderNode[]
  } = $props()

  let model = $state('')
  let keyId = $state('')

  // Variant names stay first-class options (a request may name one), so
  // this stays a combobox rather than the modal picker; the model values
  // are the union of the document catalogue and the shared picker's
  // groups, because doc.models (backend static catalog) has no per-key
  // provider models such as Hoonify's.
  let modelOptions = $derived(
    doc
      ? [
          ...new Set([
            ...Object.keys(doc.variants),
            ...Object.keys(doc.prompts),
            ...doc.models,
            ...doc.combos,
            ...resolveModelPickerGroups(connections, providerNodes).flatMap((group) =>
              group.models.map((m) => m.value)
            ),
          ]),
        ].sort((a, b) => a.localeCompare(b))
      : []
  )

  let keyOptions = $derived.by(() => {
    if (!doc) return []
    const seen = new Map<string, string>()
    for (const key of doc.keys) seen.set(key.id, key.name || key.id)
    for (const id of [...Object.keys(doc.byKey), ...Object.keys(doc.byKeyModel)]) {
      if (!seen.has(id)) seen.set(id, id)
    }
    return [...seen].map(([id, name]) => ({ id, name })).sort((a, b) => a.name.localeCompare(b.name))
  })

  let pick = $derived(doc && model ? doc.variants[model] : undefined)
  let variantHit = $derived(!!pick && pick.enabled)
  let pausedVariant = $derived(!!pick && !pick.enabled)
  let resolved = $derived(pick ? pick.model : model)
  let isCombo = $derived(
    !!doc && !!resolved && doc.combos.includes(resolved) && !doc.models.includes(resolved)
  )

  type StackRow = { target: string; label: string; entry: PromptInjectionEntry }

  let rows = $derived.by(() => {
    const out: StackRow[] = []
    if (!doc) return out
    if (doc.global?.enabled) {
      out.push({ target: 'Global', label: doc.global.name || 'Global injection', entry: doc.global })
    }
    if (keyId) {
      const keyEntry = doc.byKey[keyId]
      if (keyEntry?.enabled) out.push({ target: 'API key', label: 'All models', entry: keyEntry })
    }
    if (variantHit && pick) {
      out.push({ target: 'Variant', label: model, entry: pick })
      return out
    }
    if (!resolved) return out
    const modelEntry = doc.prompts[resolved]
    if (modelEntry?.enabled) out.push({ target: 'Model', label: resolved, entry: modelEntry })
    if (keyId) {
      const scoped = doc.byKeyModel[keyId]?.[resolved]
      if (scoped?.enabled) out.push({ target: 'Key + model', label: resolved, entry: scoped })
    }
    return out
  })

  let prepends = $derived(
    rows
      .filter(
        (row) =>
          row.entry.mode === 'single' &&
          row.entry.position === 'prepend' &&
          row.entry.content.trim() !== ''
      )
      .map((row) => row.entry.content)
  )
  let appends = $derived(
    rows
      .filter(
        (row) =>
          row.entry.mode === 'single' &&
          row.entry.position === 'append' &&
          row.entry.content.trim() !== ''
      )
      .map((row) => row.entry.content)
  )
  let turns = $derived(
    rows.filter((row) => row.entry.mode === 'chat').flatMap((row) => row.entry.turns ?? [])
  )

  const blockLabel = 'text-[10px] font-semibold uppercase tracking-wider text-text-subtle'
  const block = 'rounded-lg border border-border bg-surface-2 px-2.5 py-2 font-mono text-[11px] leading-relaxed text-text-main whitespace-pre-wrap break-words max-h-48 overflow-auto custom-scrollbar'
</script>

<Modal {isOpen} {onClose} title="Stack preview" icon="stacks" size="xl">
  <div class="space-y-4">
    <p class="text-[11px] leading-relaxed text-text-muted">
      What a request carries before it leaves the gateway. The stack mirrors the engine:
      <span class="text-text-main">global → key → variant → model → key + model</span>, and an
      enabled variant pick skips the raw model scopes.
    </p>

    <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
      <Picker
        label="Requested model"
        bind:value={model}
        options={modelOptions}
        placeholder="variant name or provider/model"
      />
      <div>
        <span class="mb-1 block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">API key</span>
        <select
          bind:value={keyId}
          class="h-9 w-full cursor-pointer rounded-lg border border-border bg-surface-2 px-2.5 text-xs text-text-main focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
        >
          <option value="">No API key</option>
          {#each keyOptions as key (key.id)}
            <option value={key.id}>{key.name}</option>
          {/each}
        </select>
      </div>
    </div>

    {#if isCombo}
      <p class="rounded-lg border border-sky-500/30 bg-sky-500/10 px-2.5 py-2 text-[11px] leading-relaxed text-sky-400">
        This is a combo name. Each member resolves its own provider/model at request time, so the
        model and key + model scopes are decided per attempt; the global and key scopes below always
        apply.
      </p>
    {/if}
    {#if pausedVariant}
      <p class="rounded-lg border border-amber-500/30 bg-amber-500/10 px-2.5 py-2 text-[11px] leading-relaxed text-amber-400">
        This variant is paused. Its request serves the backing model without the variant prompt, and
        the backing model's own scopes apply.
      </p>
    {/if}

    <div>
      <div class="mb-1.5 flex items-center gap-2">
        <span class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Matched injections</span>
        <span class="rounded-full border border-border bg-surface-2 px-1.5 py-0.5 text-[10px] font-semibold tabular-nums text-text-muted">
          {rows.length}
        </span>
      </div>
      {#if rows.length === 0}
        <div class="flex flex-col items-center justify-center gap-1.5 rounded-lg border border-dashed border-border px-4 py-8 text-center">
          <span class="material-symbols-outlined text-[24px] text-text-subtle" aria-hidden="true">stacks</span>
          <p class="text-xs font-medium text-text-main">No injection fires for this request</p>
          <p class="text-[11px] text-text-muted">Choose a model or key to include its scopes.</p>
        </div>
      {:else}
        <div class="divide-y divide-border-subtle/60 overflow-hidden rounded-lg border border-border">
          {#each rows as row, i (row.target + '|' + row.label)}
            <div class="flex items-start gap-2 px-2.5 py-2">
              <span class="mt-0.5 flex size-5 shrink-0 items-center justify-center rounded border border-border bg-surface-2 text-[10px] font-semibold tabular-nums text-text-muted">
                {i + 1}
              </span>
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-1.5">
                  <span class="rounded border border-brand-500/25 bg-brand-500/10 px-1.5 py-0.5 text-[10px] text-brand-500">{row.target}</span>
                  <span class="truncate text-[12px] font-medium text-text-main">{row.label}</span>
                  <span class="rounded border border-border bg-surface-2 px-1.5 py-0.5 text-[10px] text-text-muted">{row.entry.mode}</span>
                  <span class="rounded border border-border bg-surface-2 px-1.5 py-0.5 text-[10px] text-text-muted">{row.entry.position}</span>
                </div>
                <p class="mt-0.5 truncate text-[11px] text-text-muted">{entryPreview(row.entry)}</p>
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </div>

    {#if prepends.length > 0}
      <div>
        <span class={blockLabel}>Prepended to the system prompt</span>
        <pre class="{block} mt-1">{prepends.join('\n\n')}</pre>
      </div>
    {/if}
    {#if appends.length > 0}
      <div>
        <span class={blockLabel}>Appended to the system prompt</span>
        <pre class="{block} mt-1">{appends.join('\n\n')}</pre>
      </div>
    {/if}
    {#if turns.length > 0}
      <div>
        <span class={blockLabel}>Inserted as conversation history</span>
        <div class="mt-1 space-y-1.5">
          {#each turns as turn, i (i)}
            <div class="rounded-lg border border-border bg-surface-2 px-2.5 py-2">
              <span class="text-[10px] font-semibold uppercase tracking-wider text-text-subtle">{turn.role}</span>
              <p class="mt-0.5 whitespace-pre-wrap break-words text-[11px] leading-relaxed text-text-main">{turn.content}</p>
            </div>
          {/each}
        </div>
      </div>
    {/if}
  </div>
  {#snippet footer()}
    <Button variant="secondary" onclick={onClose}>Close</Button>
  {/snippet}
</Modal>
