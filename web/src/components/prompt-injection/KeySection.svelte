<script lang="ts">
  import type { PromptInjectionEntry } from '../../api/types'
  import { entryPreview } from './draft'
  import InjectionRow from './InjectionRow.svelte'
  import ListEmpty from './ListEmpty.svelte'
  import SectionPanel from './SectionPanel.svelte'
  import { actionBtn, tag } from './ui'

  // Injections that only fire for one client key — plain, or narrowed to one
  // model on that key. Both live in one panel because they answer one question.
  let {
    byKey,
    byKeyModel,
    labelFor,
    searching,
    busy,
    onAddKey,
    onAddKeyModel,
    onToggleKey,
    onToggleKeyModel,
    onEditKey,
    onEditKeyModel,
    onDeleteKey,
    onDeleteKeyModel,
    bulkBusy,
    onEnableAll,
    onDisableAll,
    onDeleteAll,
  }: {
    byKey: Array<[string, PromptInjectionEntry]>
    byKeyModel: Array<{ keyId: string; model: string; entry: PromptInjectionEntry }>
    labelFor: (keyId: string) => string
    searching: boolean
    busy: boolean
    onAddKey: () => void
    onAddKeyModel: () => void
    onToggleKey: (keyId: string, entry: PromptInjectionEntry, enabled: boolean) => void
    onToggleKeyModel: (keyId: string, model: string, entry: PromptInjectionEntry, enabled: boolean) => void
    onEditKey: (keyId: string, entry: PromptInjectionEntry) => void
    onEditKeyModel: (keyId: string, model: string, entry: PromptInjectionEntry) => void
    onDeleteKey: (keyId: string) => void
    onDeleteKeyModel: (keyId: string, model: string) => void
    bulkBusy: boolean
    onEnableAll: () => void
    onDisableAll: () => void
    onDeleteAll: () => void
  } = $props()
</script>

<SectionPanel
  icon="key"
  title="Per API key"
  count={byKey.length + byKeyModel.length}
  subtitle="Injections that only fire for one client key — plain, or narrowed to one model."
  bulk={{
    noun: 'key injections',
    busy: bulkBusy,
    allEnabled:
      byKey.length + byKeyModel.length > 0 &&
      byKey.every(([, entry]) => entry.enabled) &&
      byKeyModel.every((row) => row.entry.enabled),
    anyEnabled:
      byKey.some(([, entry]) => entry.enabled) || byKeyModel.some((row) => row.entry.enabled),
    onEnableAll,
    onDisableAll,
    onDeleteAll,
  }}
>
  {#snippet actions()}
    <button type="button" class={actionBtn} onclick={onAddKeyModel}>
      <span class="material-symbols-outlined text-[14px]" aria-hidden="true">key</span>
      Key + model
    </button>
    <button type="button" class={actionBtn} onclick={onAddKey}>
      <span class="material-symbols-outlined text-[14px]" aria-hidden="true">add</span>
      Add
    </button>
  {/snippet}
  {#if byKey.length + byKeyModel.length === 0}
    <ListEmpty
      icon="key"
      title={searching ? 'No key injection matches' : 'No per-key injections'}
      hint={searching
        ? 'Try another key name, model id or prompt text.'
        : 'Narrow a prompt to one client key — plain, or to one model on that key.'}
    />
  {:else}
    {#each byKey as [keyId, entry] (keyId)}
      <InjectionRow
        title={labelFor(keyId)}
        subtitle={entryPreview(entry)}
        tags={[
          tag('all models', 'neutral'),
          tag(entry.mode, 'brand'),
          tag(entry.position, 'neutral'),
          ...(entry.templateName ? [tag(`from ${entry.templateName}`, 'info')] : []),
        ]}
        enabled={entry.enabled}
        updatedAt={entry.updatedAt}
        {busy}
        onToggle={(v) => onToggleKey(keyId, entry, v)}
        onEdit={() => onEditKey(keyId, entry)}
        onDelete={() => onDeleteKey(keyId)}
      />
    {/each}
    {#each byKeyModel as row (row.keyId + '|' + row.model)}
      <InjectionRow
        title={labelFor(row.keyId)}
        subtitle={entryPreview(row.entry)}
        tags={[
          tag(row.model, 'neutral'),
          tag(row.entry.mode, 'brand'),
          tag(row.entry.position, 'neutral'),
          ...(row.entry.templateName ? [tag(`from ${row.entry.templateName}`, 'info')] : []),
        ]}
        enabled={row.entry.enabled}
        updatedAt={row.entry.updatedAt}
        {busy}
        onToggle={(v) => onToggleKeyModel(row.keyId, row.model, row.entry, v)}
        onEdit={() => onEditKeyModel(row.keyId, row.model, row.entry)}
        onDelete={() => onDeleteKeyModel(row.keyId, row.model)}
      />
    {/each}
  {/if}
</SectionPanel>
