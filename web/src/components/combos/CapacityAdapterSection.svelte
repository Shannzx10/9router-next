<script lang="ts">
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
    <div class="flex flex-wrap items-center gap-3">
      <div class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-brand-500 text-white shadow-sm">
        <span class="material-symbols-outlined text-[20px]" style="font-size: 20px;">{icon}</span>
      </div>
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-center gap-2">
          <h3 class="text-sm font-semibold text-text-main">{title}</h3>
          <span class="rounded-full border border-border bg-surface-2 px-2 py-0.5 text-[10px] font-semibold text-text-muted">
            {models.length}
          </span>
        </div>
        <p class="text-[11px] text-text-subtle">{subtitle}</p>
      </div>
      <Toggle checked={enabled} onChange={(v) => toggleAdapter(type, v)} />
    </div>

    <div class="flex flex-wrap gap-3">
      {#each models as model, idx (model + '-' + idx)}
        {@const caps = type === 'vision' ? getModelCaps(model) : null}
        <div
          class="group w-full min-w-0 rounded-lg border border-border px-3 py-2 transition-colors hover:bg-sidebar/50 sm:w-[calc(50%-0.375rem)] xl:w-[calc(33.333%-0.5rem)]"
        >
          <div class="flex min-w-0 items-start gap-2 sm:items-center">
            <span class="material-symbols-outlined shrink-0 text-base text-text-muted">smart_toy</span>
            <div class="flex min-w-0 flex-1 flex-col gap-1">
              <code class="block max-w-full truncate rounded bg-sidebar px-1.5 py-0.5 font-mono text-xs text-text-muted">
                {model}
              </code>
              <span class="flex min-w-0 items-center gap-1 pl-1">
                <span class="inline-flex items-center gap-0.5">
                  {#if caps?.vision}
                    <div class="relative inline-flex group/tt">
                      <span class="material-symbols-outlined leading-none cursor-help text-text-muted/70" style="font-size: 12px;">visibility</span>
                      <div class="pointer-events-none absolute bottom-full left-1/2 -translate-x-1/2 mb-1.5 z-50 w-max max-w-56 rounded px-2 py-1 text-[11px] leading-snug bg-gray-900 text-white opacity-0 group-hover/tt:opacity-100 transition-opacity duration-150 whitespace-normal shadow-lg">
                        Vision — Supports image input
                      </div>
                    </div>
                  {/if}
                  {#if caps?.reasoning}
                    <div class="relative inline-flex group/tt">
                      <span class="material-symbols-outlined leading-none cursor-help text-text-muted/70" style="font-size: 12px;">neurology</span>
                      <div class="pointer-events-none absolute bottom-full left-1/2 -translate-x-1/2 mb-1.5 z-50 w-max max-w-56 rounded px-2 py-1 text-[11px] leading-snug bg-gray-900 text-white opacity-0 group-hover/tt:opacity-100 transition-opacity duration-150 whitespace-normal shadow-lg">
                        Reasoning — Supports reasoning / thinking
                      </div>
                    </div>
                  {/if}
                </span>
              </span>
            </div>
            <div class="flex shrink-0 items-center gap-0.5 opacity-100 transition-opacity sm:opacity-0 sm:group-hover:opacity-100">
              <button
                type="button"
                onclick={() => moveAdapterModel(type, idx, -1)}
                disabled={idx === 0}
                class="rounded p-0.5 {idx === 0 ? 'cursor-not-allowed text-text-muted/20' : 'cursor-pointer text-text-muted hover:bg-sidebar hover:text-brand-500'}"
                title="Move up"
              >
                <span class="material-symbols-outlined text-sm">arrow_upward</span>
              </button>
              <button
                type="button"
                onclick={() => moveAdapterModel(type, idx, 1)}
                disabled={idx === models.length - 1}
                class="rounded p-0.5 {idx === models.length - 1 ? 'cursor-not-allowed text-text-muted/20' : 'cursor-pointer text-text-muted hover:bg-sidebar hover:text-brand-500'}"
                title="Move down"
              >
                <span class="material-symbols-outlined text-sm">arrow_downward</span>
              </button>
              <button
                type="button"
                onclick={() => removeAdapterModel(type, idx)}
                class="cursor-pointer rounded p-0.5 text-text-muted hover:bg-red-500/10 hover:text-red-400"
                title="Remove model"
              >
                <span class="material-symbols-outlined text-sm">close</span>
              </button>
            </div>
          </div>
        </div>
      {/each}

      <button
        type="button"
        onclick={() => onOpenModelPicker(target)}
        disabled={!enabled}
        class="flex w-full cursor-pointer items-center justify-center gap-1.5 rounded-lg border border-dashed border-primary/40 px-3 py-2 text-xs text-primary transition-colors hover:border-primary hover:bg-primary/5 disabled:cursor-not-allowed disabled:opacity-50 sm:w-[calc(50%-0.375rem)] xl:w-[calc(33.333%-0.5rem)]"
      >
        <span class="material-symbols-outlined text-sm">add</span>
        Add Model
      </button>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-2 border-t border-border pt-2">
      <label class="flex cursor-pointer select-none items-center gap-1.5 text-xs text-text-muted">
        <Toggle
          checked={roundRobin}
          disabled={!enabled}
          onChange={(v) => toggleAdapterRoundRobin(type, v)}
        />
        <span>Round robin</span>
      </label>
      <span class="text-[11px] text-text-subtle">
        Used when the model cannot read the input
      </span>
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
      'Images (png, jpg, webp, …)',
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
      'Audio input',
      'graphic_eq',
      capacityAdapter.audioInput.enabled,
      capacityAdapter.audioInput.roundRobin,
      capacityAdapter.audioInput.models
    )}
  </div>
</section>
