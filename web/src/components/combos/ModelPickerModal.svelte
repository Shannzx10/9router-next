<script module lang="ts">
  import type { ResolvedPickerExtras } from './pickerExtras'
  let cachedPickerExtras: ResolvedPickerExtras | null = null
</script>

<script lang="ts">
  import { Search, X } from 'lucide-svelte'
  import { api, type Combo, type ProviderConnection, type ProviderNode } from '../../api/client'
  import Modal from '../../lib/ui/Modal.svelte'
  import Button from '../../lib/ui/Button.svelte'
  import ModelPill from './ModelPill.svelte'
  import ProviderArtwork from '../providers/ProviderArtwork.svelte'
  import {
    LIVE_CATALOG_PROVIDERS,
    fetchLiveProviderModels,
    resolveFilteredCombos,
    resolveFilteredGroups,
    resolveModelPickerGroups,
  } from './pickerData'
  import { EMPTY_PICKER_EXTRAS, loadPickerExtras } from './pickerExtras'
  import { emailPrivacy, formatEmailLabel } from '../../lib/privacy'
  import { parseSearchQuery } from '../../lib/modelSearchFilter'

  interface Props {
    isOpen: boolean
    target: 'combo' | 'vision' | 'audio' | 'judge' | 'router' | 'key' | 'playground' | 'injection'
    connections?: ProviderConnection[]
    combos?: Combo[]
    providerNodes?: ProviderNode[]
    modelAliases?: Record<string, string>
    customModels?: Array<{ providerAlias?: string; id: string; name?: string; type?: string }>
    disabledModels?: Record<string, string[]>
    /** Overrides the batched fetch; the provider page passes its own cache. */
    deprecations?: Record<string, unknown>
    currentComboName?: string
    addedModelValues?: string[]
    onSelect: (modelValue: string) => void
    onDeselect?: (modelValue: string) => void
    onClose: () => void
  }

  let {
    isOpen,
    target,
    connections = [],
    combos = [],
    providerNodes = [],
    modelAliases,
    customModels,
    disabledModels,
    deprecations,
    currentComboName,
    addedModelValues = [],
    onSelect,
    onDeselect,
    onClose,
  }: Props = $props()

  /**
   * Live catalogues for the CLI-tool providers, keyed by provider id. These
   * change upstream faster than the static bundle, so the picker reads them
   * from the gateway (which resolves the capability block server-side).
   */
  let liveModels = $state<Record<string, unknown[]>>({})

  // One request per active connection of each live-catalog provider, in one
  // batch, flattened and deduped by model id (upstream useLiveProviderModels).
  // A failed fetch leaves that provider on the static bundle instead of
  // emptying it.
  $effect(() => {
    if (!isOpen) return
    void fetchLiveProviderModels(connections, LIVE_CATALOG_PROVIDERS, (id) =>
      api.getConnectionModels(id)
    ).then((next) => {
      liveModels = next
    })
  })
  let searchQuery = $state('')
  let parsedQuery = $derived(parseSearchQuery(searchQuery))
  let fetchedExtras = $state<ResolvedPickerExtras>(cachedPickerExtras ?? EMPTY_PICKER_EXTRAS)

  $effect(() => {
    if (isOpen) {
      searchQuery = ''
      // Upstream parity (ComboFormModal fetchModalData): aliases drive
      // passthrough + custom-node rows; customs/disabled complete the merge.
      // One batch, one write: three chained fetches each published their own
      // $state and rebuilt the whole pill list on every settle (#61).
      void loadPickerExtras(api).then((extras) => {
        cachedPickerExtras = extras
        fetchedExtras = extras
      })
    }
  })

  let groups = $derived(
    resolveModelPickerGroups(
      connections,
      providerNodes,
      {
        modelAliases: modelAliases ?? fetchedExtras.modelAliases,
        customModels: customModels ?? fetchedExtras.customModels,
        disabledModels: disabledModels ?? fetchedExtras.disabledModels,
        deprecations: deprecations ?? fetchedExtras.deprecations,
        enabledNoAuthProviders: fetchedExtras.enabledNoAuthProviders,
        variants: fetchedExtras.variants,
        liveModels,
      },
      {
        // Variants are callable models everywhere except the injection
        // editor, where offering one as a backing would nest variants.
        includeVariants: target !== 'injection',
        comboNames: combos.map((c) => c.name),
      }
    )
  )
  let filteredCombos = $derived(
    resolveFilteredCombos(combos, currentComboName, searchQuery, target)
  )
  let filteredGroups = $derived(resolveFilteredGroups(groups, searchQuery, target))

  function handleToggle(val: string) {
    if (addedModelValues.includes(val)) {
      if (onDeselect) {
        onDeselect(val)
      } else {
        onSelect(val)
      }
    } else {
      onSelect(val)
    }
  }

  function clearSearch() {
    searchQuery = ''
  }
</script>

{#snippet footer()}
  <span class="mr-auto text-[11px] text-text-muted">
    {#if target === 'playground' || target === 'judge' || target === 'router' || target === 'injection'}
      {addedModelValues.length > 0 ? '1 model selected' : 'No model selected'}
    {:else}
      {addedModelValues.length} model{addedModelValues.length === 1 ? '' : 's'} selected
    {/if}
  </span>
  <Button variant="primary" size="sm" onclick={onClose}>Done</Button>
{/snippet}

<Modal
  {isOpen}
  onClose={onClose}
  title={target === 'vision'
    ? 'Add Vision Model'
    : target === 'audio'
      ? 'Add Audio Model'
      : target === 'judge'
        ? 'Select Judge Model'
        : target === 'router'
          ? 'Select System One Router'
          : target === 'key'
            ? 'Models this key may call'
            : target === 'playground' || target === 'injection'
              ? 'Select Model'
              : 'Add Model to Combo'}
  icon={target === 'vision'
    ? 'visibility'
    : target === 'audio'
      ? 'hearing'
      : target === 'judge'
        ? 'gavel'
        : target === 'router'
          ? 'psychology'
          : target === 'key'
            ? 'key'
            : target === 'playground' || target === 'injection'
              ? 'smart_toy'
              : 'add_circle'}
  size="lg"
  {footer}
>
  <div class="flex flex-col gap-3">
    <!-- Behaviour hint -->
    <div class="flex items-start gap-2 rounded-lg border border-border bg-surface-2/40 px-3 py-2 text-[11px] leading-relaxed text-text-muted">
      <span class="material-symbols-outlined shrink-0 text-[14px] text-brand-500">info</span>
      <span>
        {target === 'key'
          ? 'Click to add or remove a model. The change is applied when the policy is saved.'
          : target === 'playground'
            ? 'Click a model to use it for this Playground session.'
            : target === 'injection'
              ? 'Click a model or combo to use it for this injection.'
              : 'Click to add, click again to remove. Changes are saved automatically.'}
      </span>
    </div>

    <!-- Search -->
    <div class="relative">
      <Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-text-muted" />
      <input
        type="text"
        placeholder="Search models (e.g. claude -haiku, !embed, /regex/)..."
        aria-label="Search models"
        bind:value={searchQuery}
        class="h-9 w-full rounded-lg border border-border bg-bg pl-9 pr-24 text-xs text-text-main placeholder-text-muted/70 focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-500/30"
      />
      <div class="absolute right-2 top-1/2 flex -translate-y-1/2 items-center gap-1">
        {#if parsedQuery.isRegex}
          <span class="rounded border border-brand-500/30 bg-brand-500/10 px-1 py-0.5 font-mono text-[10px] font-medium text-brand-500">regex</span>
        {:else if parsedQuery.negativeTerms.length > 0}
          <span class="rounded border border-amber-500/30 bg-amber-500/10 px-1 py-0.5 font-mono text-[10px] font-medium text-amber-500">!exclude</span>
        {/if}
        {#if searchQuery}
          <button
            type="button"
            onclick={clearSearch}
            aria-label="Clear search"
            class="rounded p-1 text-text-muted transition-colors hover:bg-surface-2 hover:text-text-main cursor-pointer"
          >
            <X class="h-3.5 w-3.5" />
          </button>
        {/if}
      </div>
    </div>

    <!-- Combos + provider groups -->
    <div class="flex max-h-[48vh] min-h-[120px] flex-col gap-3 overflow-y-auto pr-1 custom-scrollbar">
      {#if filteredCombos.length > 0}
        <section>
          <header class="sticky top-0 z-10 flex items-center gap-2 bg-surface py-1">
            <span class="material-symbols-outlined text-[14px] text-brand-500">layers</span>
            <span class="text-[11px] font-semibold uppercase tracking-wide text-text-subtle">Combos</span>
            <span class="rounded-full border border-border bg-surface-2 px-1.5 text-[10px] font-medium text-text-muted">
              {filteredCombos.length}
            </span>
          </header>
          <div class="mt-1 flex flex-wrap gap-1.5">
            {#each filteredCombos as combo (combo.id)}
              <ModelPill
                label={combo.name}
                value={combo.name}
                isAdded={addedModelValues.includes(combo.name)}
                onToggle={handleToggle}
              />
            {/each}
          </div>
        </section>
      {/if}

      {#each filteredGroups as group (group.id)}
        <section>
          <header class="sticky top-0 z-10 flex min-w-0 items-center gap-2 bg-surface py-1">
            {#if group.icon}
              <span class="material-symbols-outlined shrink-0 text-[14px] text-brand-500">{group.icon}</span>
            {:else}
              <ProviderArtwork
                id={group.id}
                alt={group.name}
                class="h-4 w-4 shrink-0 rounded object-contain text-[9px] font-semibold leading-none"
              />
            {/if}
            <span class="min-w-0 truncate text-[11px] font-semibold text-text-main">
              {formatEmailLabel(group.name, $emailPrivacy)}
            </span>
            <span class="shrink-0 rounded-full border border-border bg-surface-2 px-1.5 text-[10px] font-medium text-text-muted">
              {group.models.length}
            </span>
          </header>
          <div class="mt-1 flex flex-wrap gap-1.5">
            {#each group.models as model (model.value)}
              <ModelPill
                label={model.name}
                value={model.value}
                isAdded={addedModelValues.includes(model.value)}
                vision={model.caps.vision}
                reasoning={model.caps.reasoning}
                deprecated={model.deprecated}
                onToggle={handleToggle}
              />
            {/each}
          </div>
        </section>
      {/each}

      {#if filteredCombos.length === 0 && filteredGroups.length === 0}
        <div class="flex flex-col items-center gap-1 rounded-lg border border-dashed border-border bg-bg px-4 py-8 text-center">
          <span class="material-symbols-outlined text-[24px] text-text-muted/40">search_off</span>
          <p class="text-xs text-text-muted">No models match this search</p>
        </div>
      {/if}
    </div>
  </div>
</Modal>
