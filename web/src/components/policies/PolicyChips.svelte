<script lang="ts">
  import type { Policy } from '../../api/client'
  import { policySummaryChips } from './policyForm'

  interface Props {
    policy: Policy
  }

  let { policy }: Props = $props()

  const chips = $derived(policySummaryChips(policy))
</script>

<!-- The policy's active limits, one chip each. The same row renders on the
     policy card and under every policy picker, so a policy describes itself
     identically wherever an operator meets it. -->
<div class="flex flex-wrap gap-1.5">
  {#each chips as chip (chip.label)}
    <span
      class="inline-flex items-center rounded-md border px-2 py-0.5 text-[11px] font-medium {chip.tone ===
      'warn'
        ? 'border-amber-500/30 bg-amber-500/10 text-amber-600 dark:text-amber-400'
        : 'border-border bg-surface-2 text-text-muted'}"
    >
      {chip.label}
    </span>
  {/each}
</div>
