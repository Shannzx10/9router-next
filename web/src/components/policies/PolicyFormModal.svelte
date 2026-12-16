<script lang="ts">
  import { untrack } from 'svelte'
  import { Loader2, X } from 'lucide-svelte'
  import { api, type Policy } from '../../api/client'
  import Toggle from '../../lib/ui/Toggle.svelte'
  import {
    BUDGET_PERIODS,
    draftFromPolicy,
    emptyPolicyDraft,
    isBudgetPeriod,
    policyInputFromDraft,
    type PolicyDraft,
  } from './policyForm'

  interface Props {
    /** The policy being edited, or null to create a new one. Templates never reach here. */
    policy?: Policy | null
    onClose: () => void
    onSaved: (policy: Policy) => void
  }

  let { policy = null, onClose, onSaved }: Props = $props()

  // Seeded once from the policy being edited; the modal is mounted per open,
  // so the draft never has to chase a changing prop.
  let draft = $state<PolicyDraft>(untrack(() => (policy ? draftFromPolicy(policy) : emptyPolicyDraft())))
  let error = $state('')
  let saving = $state(false)

  const inputClass =
    'w-full px-3 py-2 rounded-[10px] bg-bg border border-border text-sm text-text-main placeholder:text-text-subtle focus:outline-none focus:border-brand-500'
  const labelClass = 'block text-xs font-semibold text-text-muted'
  const hintClass = 'text-[10px] leading-relaxed text-text-subtle'
  const sectionClass =
    'border-t border-border-subtle pt-3 text-[11px] font-bold uppercase tracking-wider text-text-subtle'

  async function save(e: SubmitEvent) {
    e.preventDefault()
    const result = policyInputFromDraft(draft)
    if (!result.ok) {
      error = result.error
      return
    }
    error = ''
    saving = true
    try {
      const saved = policy
        ? await api.updatePolicy(policy.id, result.input)
        : await api.createPolicy(result.input)
      onSaved(saved)
    } catch (err) {
      error = err instanceof Error ? err.message : String(err)
    } finally {
      saving = false
    }
  }
</script>

<div
  class="fixed inset-0 z-[100] flex items-end justify-center bg-black/75 backdrop-blur-sm p-0 sm:items-center sm:p-4"
  onclick={(e) => {
    if (e.target === e.currentTarget) onClose()
  }}
  role="presentation"
>
  <div
    class="w-full max-w-lg max-h-[92dvh] overflow-y-auto rounded-t-[14px] sm:rounded-[14px] bg-surface border border-border shadow-2xl"
    role="dialog"
    aria-modal="true"
    aria-label={policy ? `Edit policy ${policy.name}` : 'Create policy'}
  >
    <div class="sticky top-0 z-10 flex items-center justify-between gap-3 border-b border-border bg-surface px-4 py-3.5 sm:px-6">
      <div class="min-w-0">
        <h3 class="truncate text-base font-bold text-text-main">
          {policy ? 'Edit Policy' : 'Create Policy'}
        </h3>
        <p class="text-[11px] text-text-subtle">
          {policy
            ? `Changes apply to all ${policy.keyCount} key${policy.keyCount === 1 ? '' : 's'} on this policy.`
            : 'One bundle of limits, assigned to API keys.'}
        </p>
      </div>
      <button
        type="button"
        onclick={onClose}
        class="shrink-0 rounded-lg p-2 text-text-muted transition hover:bg-surface-2 hover:text-text-main cursor-pointer"
        aria-label="Close"
      >
        <X class="w-4 h-4" />
      </button>
    </div>

    <form onsubmit={save} class="space-y-4 px-4 py-4 sm:px-6 sm:py-5">
      <div class="space-y-1">
        <label for="policy-name" class={labelClass}>Name</label>
        <input id="policy-name" type="text" bind:value={draft.name} placeholder="Buyer — $10/month" class={inputClass} />
      </div>
      <div class="space-y-1">
        <label for="policy-description" class={labelClass}>Description</label>
        <input
          id="policy-description"
          type="text"
          bind:value={draft.description}
          placeholder="What this policy is for"
          class={inputClass}
        />
      </div>

      <p class={sectionClass}>Rate limits</p>
      <p class={hintClass}>Blank means unlimited on that axis.</p>
      <div class="grid grid-cols-2 gap-3">
        <div class="space-y-1">
          <label for="policy-rpm" class={labelClass}>Requests / minute</label>
          <input id="policy-rpm" type="text" inputmode="numeric" bind:value={draft.rateLimitRpm} placeholder="Unlimited" class={inputClass} />
        </div>
        <div class="space-y-1">
          <label for="policy-tpm" class={labelClass}>Tokens / minute</label>
          <input id="policy-tpm" type="text" bind:value={draft.rateLimitTpm} placeholder="500K" class={inputClass} />
        </div>
        <div class="space-y-1">
          <label for="policy-rph" class={labelClass}>Requests / hour</label>
          <input id="policy-rph" type="text" inputmode="numeric" bind:value={draft.rateLimitRph} placeholder="Unlimited" class={inputClass} />
        </div>
        <div class="space-y-1">
          <label for="policy-rpd" class={labelClass}>Requests / day</label>
          <input id="policy-rpd" type="text" inputmode="numeric" bind:value={draft.rateLimitRpd} placeholder="Unlimited" class={inputClass} />
        </div>
        <div class="space-y-1">
          <label for="policy-concurrency" class={labelClass}>Concurrency</label>
          <input id="policy-concurrency" type="text" inputmode="numeric" bind:value={draft.rateLimitConcurrency} placeholder="Unlimited" class={inputClass} />
        </div>
        <div class="space-y-1">
          <label for="policy-queue" class={labelClass}>Queue timeout (ms)</label>
          <input id="policy-queue" type="text" inputmode="numeric" bind:value={draft.queueTimeoutMs} placeholder="Server default" class={inputClass} />
        </div>
      </div>

      <p class={sectionClass}>Budgets</p>
      <div class="grid grid-cols-2 gap-3">
        <div class="space-y-1">
          <label for="policy-budget-usd" class={labelClass}>Budget per period (USD)</label>
          <input id="policy-budget-usd" type="text" inputmode="decimal" bind:value={draft.budgetUsd} placeholder="No limit" class={inputClass} />
        </div>
        <div class="space-y-1">
          <label for="policy-budget-tokens" class={labelClass}>Budget tokens / period</label>
          <input id="policy-budget-tokens" type="text" bind:value={draft.limitTokens} placeholder="2M" class={inputClass} />
        </div>
        <div class="space-y-1">
          <label for="policy-budget-period" class={labelClass}>Budget period</label>
          <select
            id="policy-budget-period"
            value={draft.budgetPeriod}
            onchange={(e) => {
              const v = e.currentTarget.value
              if (isBudgetPeriod(v)) draft.budgetPeriod = v
            }}
            class="{inputClass} cursor-pointer"
          >
            {#each BUDGET_PERIODS as period (period.value)}
              <option value={period.value}>{period.label}</option>
            {/each}
          </select>
        </div>
        <div class="space-y-1">
          <label for="policy-alert" class={labelClass}>Alert at (% of budget)</label>
          <input id="policy-alert" type="text" inputmode="numeric" bind:value={draft.alertPct} placeholder="Off" class={inputClass} />
        </div>
      </div>
      <div class="flex items-center justify-between gap-3">
        <div class="min-w-0">
          <p class="text-xs font-semibold text-text-muted">Hard cutoff</p>
          <p class={hintClass}>Refuse requests when the period budget is spent, instead of only warning.</p>
        </div>
        <Toggle checked={draft.hardCutoff} size="sm" label="Hard cutoff" onChange={(v: boolean) => (draft.hardCutoff = v)} />
      </div>
      <div class="space-y-1">
        <label for="policy-quota" class={labelClass}>Lifetime token quota</label>
        <input id="policy-quota" type="text" bind:value={draft.tokenQuota} placeholder="10M — blank means unlimited" class={inputClass} />
        <p class={hintClass}>Total tokens a key on this policy may spend, ever. Token amounts accept K / M / B scales.</p>
      </div>

      <p class={sectionClass}>Context</p>
      <div class="space-y-1">
        <label for="policy-context" class={labelClass}>Context limit</label>
        <input id="policy-context" type="text" bind:value={draft.contextLimit} placeholder="200K — blank means the model's own window" class={inputClass} />
        <p class={hintClass}>Context window one request may use. A longer conversation is trimmed instead of refused.</p>
      </div>

      <p class={sectionClass}>Model access</p>
      <div class="space-y-1">
        <label for="policy-models" class={labelClass}>Patterns</label>
        <textarea
          id="policy-models"
          bind:value={draft.modelAccess}
          rows={4}
          placeholder={'One pattern per line — blank means all models\nopenai/*\n!openai/gpt-5*'}
          class="{inputClass} font-mono text-xs resize-y"
        ></textarea>
        <p class={hintClass}>
          A pattern allows matching models (<span class="font-mono">provider/*</span> for a whole provider).
          Prefix with <span class="font-mono">!</span> to deny — deny wins over allow.
        </p>
      </div>

      <p class={sectionClass}>Expiry</p>
      <div class="space-y-1">
        <label for="policy-expiry-days" class={labelClass}>Key expiry (days)</label>
        <input id="policy-expiry-days" type="text" inputmode="numeric" bind:value={draft.expiryDays} placeholder="Never" class={inputClass} />
        <p class={hintClass}>Keys minted under this policy expire this many days after creation. Blank means they never expire.</p>
      </div>

      {#if error}
        <p class="rounded-[10px] border border-rose-500/30 bg-rose-500/10 px-3 py-2.5 text-xs leading-relaxed text-rose-600 dark:text-rose-400" role="alert">
          {error}
        </p>
      {/if}

      <div class="flex gap-2 pt-1">
        <button
          type="submit"
          disabled={!draft.name.trim() || saving}
          class="flex-1 py-2.5 px-4 rounded-[10px] bg-brand-500 hover:bg-brand-600 disabled:opacity-50 text-white font-semibold text-xs transition cursor-pointer flex items-center justify-center gap-1.5"
        >
          {#if saving}
            <Loader2 class="w-3.5 h-3.5 animate-spin" />
            <span>Saving…</span>
          {:else}
            <span>{policy ? 'Save Policy' : 'Create Policy'}</span>
          {/if}
        </button>
        <button
          type="button"
          onclick={onClose}
          class="flex-1 py-2.5 px-4 rounded-[10px] bg-surface-2 hover:bg-surface-3 text-text-main font-semibold text-xs transition cursor-pointer border border-border"
        >
          Cancel
        </button>
      </div>
    </form>
  </div>
</div>
