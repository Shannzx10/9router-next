<script lang="ts">
  import type { Policy } from '../../api/client'
  import PolicyChips from './PolicyChips.svelte'
  import { groupPolicies } from './policyForm'

  interface Props {
    policies: Policy[]
    /** The chosen policy id; '' means none chosen yet. */
    value?: string
    id?: string
    label?: string
    disabled?: boolean
    /** Fired when the operator follows the "no policies" guidance to the Policies page. */
    onOpenPolicies?: () => void
  }

  let {
    policies,
    value = $bindable(''),
    id = 'policy-select',
    label = 'Policy',
    disabled = false,
    onOpenPolicies,
  }: Props = $props()

  const groups = $derived(groupPolicies(policies))
  const selected = $derived(policies.find((p) => p.id === value) ?? null)
</script>

<!-- The one policy picker: templates and the operator's own policies in two
     groups, with the chosen policy's limits spelled out underneath — picking
     a policy is picking the key's whole limit set, so the summary is part of
     the control, not a tooltip. -->
<div class="space-y-1.5">
  <label for={id} class="block text-xs font-semibold text-text-muted">
    {label} <span class="text-brand-500" aria-hidden="true">*</span>
  </label>
  {#if policies.length === 0}
    <div class="rounded-[10px] border border-amber-500/30 bg-amber-500/10 px-3 py-2.5 text-xs leading-relaxed text-amber-700 dark:text-amber-300">
      <p class="font-semibold">No policies yet.</p>
      <p>Every API key needs a policy. Create one first, then come back to mint the key.</p>
      {#if onOpenPolicies}
        <button
          type="button"
          onclick={() => onOpenPolicies?.()}
          class="mt-1.5 inline-flex items-center gap-1 rounded-lg bg-brand-500 px-3 py-1.5 text-[11px] font-semibold text-white transition hover:bg-brand-600 cursor-pointer"
        >
          <span class="material-symbols-outlined text-[14px]" aria-hidden="true">policy</span>
          Open Policies
        </button>
      {/if}
    </div>
  {:else}
    <div class="relative">
      <select
        {id}
        bind:value
        {disabled}
        required
        class="w-full appearance-none pl-3 pr-9 py-2.5 rounded-[10px] bg-bg border border-border text-sm text-text-main focus:outline-none focus:border-brand-500 disabled:opacity-50 cursor-pointer"
      >
        <option value="" disabled>Choose a policy…</option>
        {#if groups.templates.length > 0}
          <optgroup label="Templates">
            {#each groups.templates as policy (policy.id)}
              <option value={policy.id}>{policy.name}</option>
            {/each}
          </optgroup>
        {/if}
        {#if groups.mine.length > 0}
          <optgroup label="My policies">
            {#each groups.mine as policy (policy.id)}
              <option value={policy.id}>{policy.name}</option>
            {/each}
          </optgroup>
        {/if}
      </select>
      <span class="material-symbols-outlined pointer-events-none absolute right-2.5 top-1/2 -translate-y-1/2 text-[18px] text-text-muted">expand_more</span>
    </div>
    {#if selected}
      {#if selected.description}
        <p class="text-[11px] leading-relaxed text-text-subtle">{selected.description}</p>
      {/if}
      <PolicyChips policy={selected} />
    {:else}
      <p class="text-[11px] text-text-subtle">The policy sets this key's rate limits, budgets and model access.</p>
    {/if}
  {/if}
</div>
