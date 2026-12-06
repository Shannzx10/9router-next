<script lang="ts">
  import type { PromptInjectionVariant } from '../../api/types'
  import { entryPreview } from './draft'
  import InjectionRow from './InjectionRow.svelte'
  import ListEmpty from './ListEmpty.svelte'
  import SectionPanel from './SectionPanel.svelte'
  import { actionBtn, tag } from './ui'

  // Custom-named models: the variant name is the model id a client requests,
  // the backing is what actually serves it, and the prompt rides along.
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
    rows: Array<[string, PromptInjectionVariant]>
    searching: boolean
    busy: boolean
    onAdd: () => void
    onToggle: (name: string, variant: PromptInjectionVariant, enabled: boolean) => void
    onEdit: (name: string, variant: PromptInjectionVariant) => void
    onDelete: (name: string) => void
    bulkBusy: boolean
    onEnableAll: () => void
    onDisableAll: () => void
    onDeleteAll: () => void
  } = $props()
</script>

<SectionPanel
  icon="alt_route"
  title="Variants"
  count={rows.length}
  subtitle="Custom-named models: picking the variant serves its backing model with this prompt; the raw model stays untouched."
  bulk={{
    noun: 'variants',
    busy: bulkBusy,
    allEnabled: rows.length > 0 && rows.every(([, v]) => v.enabled),
    anyEnabled: rows.some(([, v]) => v.enabled),
    onEnableAll,
    onDisableAll,
    onDeleteAll,
  }}
>
  {#snippet actions()}
    <button type="button" class={actionBtn} onclick={onAdd}>
      <span class="material-symbols-outlined text-[14px]" aria-hidden="true">add</span>
      New
    </button>
  {/snippet}
  {#if rows.length === 0}
    <ListEmpty
      icon="alt_route"
      title={searching ? 'No variant matches the filter' : 'No variants yet'}
      hint={searching
        ? 'Try another name, backing model or prompt text.'
        : 'A variant is a custom model name that serves a real model with this prompt attached.'}
    />
  {:else}
    {#each rows as [name, variant] (name)}
      <InjectionRow
        title={variant.name || name}
        subtitle={`→ ${variant.model} · ${entryPreview(variant)}`}
        tags={[
          ...(variant.name && variant.name !== name ? [tag(`as ${name}`, 'neutral')] : []),
          tag(variant.mode, 'brand'),
          tag(variant.position, 'neutral'),
          ...(variant.templateName ? [tag(`from ${variant.templateName}`, 'info')] : []),
          ...(variant.sampling ? [tag('sampling locked', 'info')] : []),
        ]}
        enabled={variant.enabled}
        updatedAt={variant.updatedAt}
        {busy}
        onToggle={(v) => onToggle(name, variant, v)}
        onEdit={() => onEdit(name, variant)}
        onDelete={() => onDelete(name)}
      />
    {/each}
  {/if}
</SectionPanel>
