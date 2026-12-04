<script lang="ts">
  import { ArrowDown, ArrowUp, Brain, Eye, X } from 'lucide-svelte'
  import Button from '../../lib/ui/Button.svelte'
  import Toggle from '../../lib/ui/Toggle.svelte'
  import type { CapacityAdapterState } from './types'
  import { getModelCaps } from '../../lib/models'

  interface Props {
    capacityAdapter: CapacityAdapterState
    onSaveAdapter: (next: CapacityAdapterState) => void
    onOpenModelPicker: (target: 'vision' | 'audio') => void
  }

  let {
    capacityAdapter,
    onSaveAdapter,
    onOpenModelPicker,
  }: Props = $props()

  function toggleAdapter(type: 'vision' | 'audioInput', enabled: boolean) {
    onSaveAdapter({
      ...capacityAdapter,
      [type]: { ...capacityAdapter[type], enabled },
    })
  }

  function toggleAdapterRoundRobin(type: 'vision' | 'audioInput', roundRobin: boolean) {
    onSaveAdapter({
      ...capacityAdapter,
      [type]: { ...capacityAdapter[type], roundRobin },
    })
  }

  function moveAdapterModel(type: 'vision' | 'audioInput', index: number, delta: number) {
    const arr = [...capacityAdapter[type].models]
    const target = index + delta
    if (target < 0 || target >= arr.length) return
    const temp = arr[index]
    arr[index] = arr[target]
    arr[target] = temp
    onSaveAdapter({
      ...capacityAdapter,
      [type]: { ...capacityAdapter[type], models: arr },
    })
  }

  function removeAdapterModel(type: 'vision' | 'audioInput', index: number) {
    const arr = capacityAdapter[type].models.filter((_, i) => i !== index)
    onSaveAdapter({
      ...capacityAdapter,
      [type]: { ...capacityAdapter[type], models: arr },
    })
  }
</script>

{#snippet adapter(
  type: 'vision' | 'audioInput',
  target: 'vision' | 'audio',
  title: string,
  subtitle: string,
  icon: string,
  enabled: boolean,
  roundRobin: boolean,
  models: string[]
)}
  <div class="flex flex-col gap-3 {enabled ? '' : 'opacity-60'}">
    <div class="flex items-start justify-between gap-3">
      <div class="flex min-w-0 items-start gap-3">
        <div class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500">
          <span class="material-symbols-outlined text-[18px]">{icon}</span>
        </div>
        <div class="min-w-0">
          <div class="flex flex-wrap items-baseline gap-x-1.5">
            <h3 class="text-sm font-medium text-text-main">{title}</h3>
            <span class="text-[11px] text-text-muted">{subtitle}</span>
          </div>
          <p class="mt-0.5 text-[11px] text-text-subtle">
            {models.length === 0 ? 'No models in this pool yet.' : `${models.length} model${models.length === 1 ? '' : 's'} in the pool`}
          </p>
        </div>
      </div>
      <Toggle checked={enabled} onChange={(v) => toggleAdapter(type, v)} />
    </div>

    <div class="rounded-lg border border-border bg-bg p-3">
      <div class="flex flex-wrap items-center gap-2">
        {#each models as model, idx (model + '-' + idx)}
          <div class="group/chip inline-flex min-w-0 max-w-full items-center gap-1 rounded-md border border-border bg-surface-2 px-2 py-1 font-mono text-[11px] text-text-main">
            <span class="max-w-[14rem] truncate">{model}</span>
            {#if type === 'vision'}
              {@const caps = getModelCaps(model)}
              {#if caps.vision}
                <span class="inline-flex shrink-0" title="Vision — supports image input">
                  <Eye class="h-3 w-3 text-blue-500" />
                </span>
              {/if}
              {#if caps.reasoning}
                <span class="inline-flex shrink-0" title="Reasoning — supports reasoning / thinking">
                  <Brain class="h-3 w-3 text-amber-500" />
                </span>
              {/if}
            {/if}
            <span class="flex shrink-0 items-center gap-0.5 sm:opacity-0 sm:group-hover/chip:opacity-100">
              <button
                type="button"
                onclick={() => moveAdapterModel(type, idx, -1)}
                disabled={idx === 0}
                class="rounded p-0.5 {idx === 0 ? 'cursor-not-allowed text-text-muted/20' : 'cursor-pointer text-text-muted hover:text-brand-500'}"
                title="Move up"
              >
                <ArrowUp class="h-3 w-3" />
              </button>
              <button
                type="button"
                onclick={() => moveAdapterModel(type, idx, 1)}
                disabled={idx === models.length - 1}
                class="rounded p-0.5 {idx === models.length - 1 ? 'cursor-not-allowed text-text-muted/20' : 'cursor-pointer text-text-muted hover:text-brand-500'}"
                title="Move down"
              >
                <ArrowDown class="h-3 w-3" />
              </button>
              <button
                type="button"
                onclick={() => removeAdapterModel(type, idx)}
                class="cursor-pointer rounded p-0.5 text-text-muted hover:text-red-400"
                title="Remove model"
              >
                <X class="h-3 w-3" />
              </button>
            </span>
          </div>
        {/each}

        <Button
          icon="add"
          variant="outline"
          size="sm"
          onclick={() => onOpenModelPicker(target)}
          disabled={!enabled}
          title={`Add ${title} model`}
        >
          Add model
        </Button>
      </div>

      <div class="mt-3 flex flex-wrap items-center justify-between gap-2 border-t border-border pt-2">
        <label class="flex cursor-pointer select-none items-center gap-1.5 text-xs text-text-muted">
          <Toggle
            checked={roundRobin}
            disabled={!enabled}
            onChange={(v) => toggleAdapterRoundRobin(type, v)}
          />
          <span>Round robin</span>
        </label>
        <span class="text-[11px] text-text-subtle">{models.length === 0 ? 'Empty pool' : 'Used when the model cannot read the input'}</span>
      </div>
    </div>
  </div>
{/snippet}

<section class="rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]">
  <div class="p-4 sm:p-5">
    <h2 class="text-sm font-semibold text-text-main">Vision Adapter</h2>
    <p class="mt-1 max-w-2xl text-xs leading-relaxed text-text-muted">
      If the selected model cannot read image or audio input, the gateway switches
      to a model in the matching pool.
    </p>
  </div>
  <div class="border-t border-border p-4 sm:p-5">
    {@render adapter(
      'vision',
      'vision',
      'Vision',
      'images (png, jpg, webp, …)',
      'visibility',
      capacityAdapter.vision.enabled,
      capacityAdapter.vision.roundRobin,
      capacityAdapter.vision.models
    )}
  </div>
  <div class="border-t border-border p-4 sm:p-5">
    {@render adapter(
      'audioInput',
      'audio',
      'Audio',
      'audio input',
      'graphic_eq',
      capacityAdapter.audioInput.enabled,
      capacityAdapter.audioInput.roundRobin,
      capacityAdapter.audioInput.models
    )}
  </div>
</section>
