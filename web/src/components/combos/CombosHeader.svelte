<script lang="ts">
  import Button from '../../lib/ui/Button.svelte'

  interface Props {
    onCreateClick: () => void
  }

  let { onCreateClick }: Props = $props()
</script>

<div class="rounded-[10px] border border-border bg-surface p-4 shadow-[var(--shadow-soft)] sm:p-5">
  <div class="flex flex-wrap items-start justify-between gap-3">
    <div class="min-w-0">
      <h2 class="text-sm font-semibold text-text-main">Combo strategies</h2>
      <p class="mt-1 max-w-xl text-xs leading-relaxed text-text-muted">
        Group models under one name. The strategy decides which member answers.
      </p>
    </div>
    <Button icon="add" size="sm" onclick={onCreateClick} class="whitespace-nowrap">
      Create Combo
    </Button>
  </div>

  <dl class="mt-4 flex flex-wrap gap-x-6 gap-y-2 border-t border-border pt-3">
    <div class="flex items-baseline gap-1.5">
      <dt class="text-xs font-semibold text-text-main">Fallback</dt>
      <dd class="text-xs text-text-muted">next on failure</dd>
    </div>
    <div class="flex items-baseline gap-1.5">
      <dt class="text-xs font-semibold text-text-main">Round Robin</dt>
      <dd class="text-xs text-text-muted">spread load across members</dd>
    </div>
    <div class="flex items-baseline gap-1.5">
      <dt class="text-xs font-semibold text-text-main">Fusion</dt>
      <dd class="text-xs text-text-muted">all members answer, one judge synthesizes</dd>
    </div>
  </dl>
</div>
