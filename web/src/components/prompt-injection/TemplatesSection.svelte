<script lang="ts">
  import type { PromptTemplate } from '../../api/types'
  import { entryPreview } from './draft'
  import InjectionRow from './InjectionRow.svelte'
  import ListEmpty from './ListEmpty.svelte'
  import SectionPanel from './SectionPanel.svelte'
  import { actionBtn, tag } from './ui'

  // A reusable prompt library. Applying a template copies it into an
  // injection; templates never fire on their own.
  let {
    templates,
    searching,
    onAdd,
    onUse,
    onEdit,
    onDelete,
    bulkBusy,
    onDeleteAll,
  }: {
    templates: PromptTemplate[]
    searching: boolean
    onAdd: () => void
    onUse: (template: PromptTemplate) => void
    onEdit: (template: PromptTemplate) => void
    onDelete: (template: PromptTemplate) => void
    bulkBusy: boolean
    onDeleteAll: () => void
  } = $props()
</script>

<SectionPanel
  icon="bookmark"
  title="Templates"
  count={templates.length}
  subtitle="A reusable prompt library. Applying a template copies it into an injection — templates never fire on their own."
  bulk={{ noun: 'templates', busy: bulkBusy, onDeleteAll }}
>
  {#snippet actions()}
    <button type="button" class={actionBtn} onclick={onAdd}>
      <span class="material-symbols-outlined text-[14px]" aria-hidden="true">add</span>
      New
    </button>
  {/snippet}
  {#if templates.length === 0}
    <ListEmpty
      icon="bookmark"
      title={searching ? 'No template matches the filter' : 'No templates yet'}
      hint={searching
        ? 'Try another template name or prompt text.'
        : 'Save a prompt here to reuse it later; templates never fire on their own.'}
    />
  {:else}
    {#each templates as template (template.id)}
      <InjectionRow
        title={template.name}
        subtitle={entryPreview(template)}
        tags={[tag(template.mode, 'brand'), tag(template.position, 'neutral')]}
        updatedAt={template.updatedAt}
        onUse={() => onUse(template)}
        onEdit={() => onEdit(template)}
        onDelete={() => onDelete(template)}
      />
    {/each}
  {/if}
</SectionPanel>
