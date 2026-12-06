<script lang="ts">
  import type { PromptInjectionEntry } from '../../api/types'
  import { entryPreview } from './draft'
  import InjectionRow from './InjectionRow.svelte'
  import ListEmpty from './ListEmpty.svelte'
  import SectionPanel from './SectionPanel.svelte'
  import { actionBtn, tag } from './ui'

  // One injection applied to every request, before any narrower target.
  let {
    entry,
    busy,
    onAdd,
    onToggle,
    onEdit,
    onDelete,
  }: {
    entry: PromptInjectionEntry | null
    busy: boolean
    onAdd: () => void
    onToggle: (enabled: boolean) => void
    onEdit: () => void
    onDelete: () => void
  } = $props()
</script>

<SectionPanel
  icon="public"
  title="Global"
  count={entry ? 1 : 0}
  subtitle="One injection applied to every request, before any narrower target."
>
  {#snippet actions()}
    {#if !entry}
      <button type="button" class={actionBtn} onclick={onAdd}>
        <span class="material-symbols-outlined text-[14px]" aria-hidden="true">add</span>
        Add
      </button>
    {/if}
  {/snippet}
  {#if !entry}
    <ListEmpty
      icon="public"
      title="No global injection"
      hint="Every request passes through without a global prompt."
    />
  {:else}
    <InjectionRow
      title={entry.name || 'Global injection'}
      subtitle={entryPreview(entry)}
      tags={[
        tag(entry.mode, 'brand'),
        tag(entry.position, 'neutral'),
        ...(entry.templateName ? [tag(`from ${entry.templateName}`, 'info')] : []),
      ]}
      enabled={entry.enabled}
      updatedAt={entry.updatedAt}
      {busy}
      onToggle={onToggle}
      onEdit={onEdit}
      onDelete={onDelete}
    />
  {/if}
</SectionPanel>
