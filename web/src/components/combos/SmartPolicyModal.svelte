<script lang="ts">
  import Modal from '../../lib/ui/Modal.svelte'
  import Button from '../../lib/ui/Button.svelte'

  interface Props {
    isOpen: boolean
    onClose: () => void
    comboName: string
    currentPolicy?: string
    currentThreshold?: number
    onSave: (cfg: { smartPolicy: string; sessionSticky: boolean; confidenceThreshold: number }) => void
  }

  let { isOpen, onClose, comboName, currentPolicy = 'smart', currentThreshold = 0.8, onSave }: Props = $props()

  const QUICK_THRESHOLDS = [60, 70, 75, 80, 85, 90]

  let selectedPolicy = $state('smart')
  let threshold = $state(80)

  $effect(() => {
    if (isOpen) {
      let initial = currentPolicy || 'smart'
      if (initial.startsWith('smart-switch')) initial = 'smart'
      selectedPolicy = initial
      const pct = Math.round((currentThreshold || 0.8) * (currentThreshold <= 1 ? 100 : 1))
      threshold = pct || 80
    }
  })

  function handleSave() {
    const finalThreshold =
      selectedPolicy === 'custom' ? threshold / 100 : selectedPolicy === 'smart' ? 0.8 : 0
    onSave({
      smartPolicy: selectedPolicy,
      sessionSticky: selectedPolicy !== 'per-turn',
      confidenceThreshold: finalThreshold,
    })
    onClose()
  }

  const policies = $derived([
    {
      id: 'smart',
      title: 'Smart Switch',
      badge: 'Adaptive ≥80%',
      badgeVariant: 'success',
      icon: 'auto_mode',
      recommended: true,
      desc: 'Preserves warm prompt cache across turns. Seamlessly switches models if the conversation topic shifts with high confidence (≥80%).',
    },
    {
      id: 'strict',
      title: 'Strict Lock',
      badge: '1 Task = 1 Session',
      badgeVariant: 'default',
      icon: 'lock',
      desc: 'Evaluates System One on turn 1, then locks that model for the entire session. Adds +0ms latency and zero extra router calls (100% prompt cache reuse).',
    },
    {
      id: 'per-turn',
      title: 'Per-Turn',
      badge: 'Dynamic',
      badgeVariant: 'default',
      icon: 'refresh',
      desc: 'Evaluates System One independently on every prompt without session stickiness.',
    },
    {
      id: 'custom',
      title: 'Custom Threshold',
      badge: `Adaptive ≥${threshold}%`,
      badgeVariant: 'default',
      icon: 'tune',
      desc: 'Configure your own confidence threshold required to trigger a model switch.',
    },
  ])
</script>

{#snippet footer()}
  <Button variant="ghost" size="sm" onclick={onClose}>Cancel</Button>
  <Button variant="primary" size="sm" onclick={handleSave}>Save policy</Button>
{/snippet}

<Modal {isOpen} {onClose} title="Router policy" icon="tune" size="lg" {footer}>
  <div class="flex flex-col gap-3">
    <p class="text-[11px] leading-relaxed text-text-muted">
      Choose how the System One router manages model selection across conversation
      turns for <span class="font-mono font-medium text-text-main">{comboName || 'this combo'}</span>.
    </p>

    <div class="overflow-hidden rounded-lg border border-border bg-surface-2/40">
      <div class="divide-y divide-border">
        {#each policies as p (p.id)}
          {@const isSelected = selectedPolicy === p.id}
          <div
            role="radio"
            aria-checked={isSelected}
            tabindex="0"
            onclick={() => (selectedPolicy = p.id)}
            onkeydown={(e) => {
              if (e.key === 'Enter' || e.key === ' ') {
                e.preventDefault()
                selectedPolicy = p.id
              }
            }}
            class={`flex cursor-pointer items-start gap-3 px-3 py-3 transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-brand-500/40 ${
              isSelected ? 'bg-brand-500/[0.06]' : 'hover:bg-surface-2'
            }`}
          >
            <span
              class={`mt-0.5 flex size-4 shrink-0 items-center justify-center rounded-full border transition-colors ${
                isSelected ? 'border-brand-500 bg-brand-500' : 'border-border bg-bg'
              }`}
            >
              {#if isSelected}<span class="size-1.5 rounded-full bg-white"></span>{/if}
            </span>

            <div class="min-w-0 flex-1">
              <div class="flex min-w-0 flex-wrap items-center gap-1.5">
                <span class="material-symbols-outlined text-[15px] text-text-muted">{p.icon}</span>
                <span class="text-xs font-medium text-text-main">{p.title}</span>
                {#if p.recommended}
                  <span class="rounded border border-brand-500/30 bg-brand-500/10 px-1.5 py-0.5 text-[9px] font-semibold uppercase tracking-wide text-brand-500">
                    Recommended
                  </span>
                {/if}
                <span class="ml-auto shrink-0 rounded-full border border-border bg-surface-2 px-2 py-0.5 text-[10px] font-medium text-text-muted">
                  {p.badge}
                </span>
              </div>

              <p class="mt-1 text-[11px] leading-relaxed text-text-muted">{p.desc}</p>

              {#if p.id === 'custom' && isSelected}
                <div
                  class="mt-2.5 rounded-lg border border-border bg-bg p-2.5"
                  onclick={(e) => e.stopPropagation()}
                  onkeydown={(e) => e.stopPropagation()}
                  role="presentation"
                >
                  <div class="flex items-center justify-between text-[11px]">
                    <span class="text-text-muted">Switch confidence threshold</span>
                    <span class="font-mono font-semibold text-brand-500">{threshold}%</span>
                  </div>

                  <input
                    type="range"
                    min="50"
                    max="95"
                    step="1"
                    bind:value={threshold}
                    class="mt-2 h-1.5 w-full cursor-pointer appearance-none rounded-lg bg-surface-3 accent-brand-500"
                    aria-label="Switch confidence threshold percent"
                  />

                  <div class="mt-2 flex flex-wrap items-center gap-1.5">
                    <span class="text-[10px] text-text-muted">Presets</span>
                    {#each QUICK_THRESHOLDS as pct (pct)}
                      <button
                        type="button"
                        onclick={() => (threshold = pct)}
                        class={`rounded border px-2 py-0.5 font-mono text-[10px] transition-colors cursor-pointer ${
                          threshold === pct
                            ? 'border-brand-500/50 bg-brand-500/10 font-semibold text-brand-500'
                            : 'border-border bg-surface-2 text-text-muted hover:text-text-main'
                        }`}
                      >
                        {pct}%
                      </button>
                    {/each}
                  </div>
                </div>
              {/if}
            </div>
          </div>
        {/each}
      </div>
    </div>

    <div class="flex items-start gap-2 rounded-lg border border-border bg-bg px-3 py-2 text-[11px] leading-relaxed text-text-muted">
      <span class="material-symbols-outlined shrink-0 text-[14px] text-brand-500">bolt</span>
      <span>
        <span class="font-medium text-text-main">Prompt cache: </span>
        keeping one model across turns keeps upstream caches warm, cutting input
        token cost by up to 90% and halving latency.
      </span>
    </div>
  </div>
</Modal>
