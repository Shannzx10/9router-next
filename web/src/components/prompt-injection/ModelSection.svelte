<script lang="ts">
  import type { PromptInjectionEntry } from '../../api/types'
  import { entryPreview } from './draft'
  import InjectionRow from './InjectionRow.svelte'
  import ListEmpty from './ListEmpty.svelte'
  import SectionPanel from './SectionPanel.svelte'
  import { actionBtn, tag } from './ui'

  // One injection for every request served by a model, whoever asks.
  let {
    rows,
    searching,
    busy,
    onAdd,
    onToggle,
    onEdit,
    onDelete,
    bulkBusy,
    onEnableAll,
    onDisableAll,
    onDeleteAll,
  }: {
    rows: Array<[string, PromptInjectionEntry]>
    searching: boolean
    busy: boolean
    onAdd: () => void
    onToggle: (model: string, entry: PromptInjectionEntry, enabled: boolean) => void
    onEdit: (model: string, entry: PromptInjectionEntry) => void
    onDelete: (model: string) => void
    bulkBusy: boolean
    onEnableAll: () => void
    onDisableAll: () => void
    onDeleteAll: () => void
  } = $props()
</script>

<SectionPanel
  icon="deployed_code"
  title="Per model"
  count={rows.length}
  subtitle="One injection for every request served by a model, whoever asks."
  bulk={{
    noun: 'model injections',
    busy: bulkBusy,
    allEnabled: rows.length > 0 && rows.every(([, entry]) => entry.enabled),
    anyEnabled: rows.some(([, entry]) => entry.enabled),
    onEnableAll,
    onDisableAll,
    onDeleteAll,
  }}
>
  {#snippet actions()}
    <button type="button" class={actionBtn} onclick={onAdd}>
      <span class="material-symbols-outlined text-[14px]" aria-hidden="true">add</span>
      Add
    </button>
  {/snippet}
  {#if rows.length === 0}
    <ListEmpty
      icon="deployed_code"
      title={searching ? 'No model injection matches' : 'No per-model injections'}
      hint={searching
        ? 'Try another model id or prompt text.'
        : 'Attach a prompt to one model id and every caller of that model gets it.'}
    />
  {:else}
    {#each rows as [model, entry] (model)}
      <InjectionRow
        title={entry.name || model}
        subtitle={`${entry.name ? `${model} · ` : ''}${entryPreview(entry)}`}
        tags={[
          tag(entry.mode, 'brand'),
          tag(entry.position, 'neutral'),
          ...(entry.templateName ? [tag(`from ${entry.templateName}`, 'info')] : []),
        ]}
        enabled={entry.enabled}
        updatedAt={entry.updatedAt}
        {busy}
        onToggle={(v) => onToggle(model, entry, v)}
        onEdit={() => onEdit(model, entry)}
        onDelete={() => onDelete(model)}
      />
    {/each}
  {/if}
</SectionPanel>
