<script lang="ts">
  import { copyToClipboard } from '../../lib/clipboard'
  import { api } from '../../api/client'
  import type { ProviderCatalogItem } from '../../lib/providers'
  import { type MediaKind } from './mediaTypes'
  import { resolveQualifiedModel } from './mediaExample'

  interface Props {
    provider: ProviderCatalogItem
    kind: MediaKind
    models: Array<{ id: string; name?: string }>
  }

  let { provider, kind, models }: Props = $props()

  let copiedModelId = $state<string | null>(null)
  let testingModelId = $state<string | null>(null)
  let modelTestResults = $state<
    Record<string, { ok: boolean; error?: string; note?: string; latency?: number }>
  >({})

  function handleCopyModel(id: string) {
    copyToClipboard(resolveQualifiedModel(provider, id))
    copiedModelId = id
    setTimeout(() => {
      copiedModelId = null
    }, 2000)
  }

  async function handleTestModel(modelId: string) {
    const full = resolveQualifiedModel(provider, modelId)
    testingModelId = modelId
    const start = performance.now()
    try {
      // The kind picks the endpoint the probe travels on, exactly like the
      // Example runner — probing a System One model through chat completions is
      // what made this button fail while the button beside it worked.
      const res = await api.testModel(full, kind)
      modelTestResults[modelId] = {
        ok: res.ok,
        error: res.error,
        note: res.note,
        latency: res.latencyMs ?? Math.round(performance.now() - start),
      }
    } catch (err) {
      modelTestResults[modelId] = {
        ok: false,
        error: err instanceof Error ? err.message : 'Error',
        latency: Math.round(performance.now() - start),
      }
    } finally {
      testingModelId = null
    }
  }
</script>

<section
  class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]"
>
  <div class="flex items-start gap-3 border-b border-border-subtle px-4 py-3.5 sm:px-5">
    <span
      class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-500/10 text-brand-500"
    >
      <span class="material-symbols-outlined text-[18px]" aria-hidden="true">smart_toy</span>
    </span>
    <div class="min-w-0 flex-1">
      <div class="flex flex-wrap items-center gap-1.5">
        <h2 class="text-sm font-semibold text-text-main">Models</h2>
        <span
          class="rounded-full border border-border bg-surface-2 px-1.5 py-0.5 text-[10px] font-semibold tabular-nums text-text-muted"
        >
          {models.length}
        </span>
        <span
          class="rounded-full border border-border bg-surface-2 px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider text-text-muted"
        >
          {kind}
        </span>
      </div>
      <p class="mt-0.5 text-[11px] leading-snug text-text-muted">
        Reach each model as <code class="font-mono">{provider.alias || provider.id}/&lt;model&gt;</code>.
        Test a model or copy its gateway id.
      </p>
    </div>
  </div>

  {#if models.length === 0}
    <div class="flex flex-col items-center justify-center gap-1.5 px-4 py-10 text-center">
      <span class="material-symbols-outlined text-[28px] text-text-subtle" aria-hidden="true"
        >smart_toy</span
      >
      <p class="text-xs font-medium text-text-main">No models registered for this kind.</p>
      <p class="text-[11px] text-text-muted">
        Custom models added on the Providers page appear here too.
      </p>
    </div>
  {:else}
    <ul class="divide-y divide-border-subtle/60">
      {#each models as m (m.id)}
        {@const verdict = modelTestResults[m.id]}
        <li class="flex min-w-0 items-center gap-3 px-4 py-2.5 sm:px-5">
          <span
            class="flex size-7 shrink-0 items-center justify-center rounded-lg {verdict
              ? (verdict.ok
                ? 'bg-emerald-500/10 text-emerald-500'
                : 'bg-rose-500/10 text-rose-500')
              : 'bg-surface-2 text-text-muted'}"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true"
              >{verdict?.ok ? 'check' : verdict ? 'close' : 'smart_toy'}</span
            >
          </span>
          <div class="min-w-0 flex-1">
            <p class="truncate font-mono text-xs font-medium text-text-main">{m.id}</p>
            {#if verdict && !verdict.ok && verdict.error}
              <p class="truncate text-[10px] text-rose-500" title={verdict.error}>{verdict.error}</p>
            {:else if verdict?.ok}
              <p class="text-[10px] text-emerald-500">
                {verdict.latency ?? 0} ms{verdict.note ? ` · ${verdict.note}` : ''}
              </p>
            {:else}
              <p class="truncate text-[10px] text-text-muted">{m.name || m.id}</p>
            {/if}
          </div>
          <button
            type="button"
            onclick={() => handleTestModel(m.id)}
            disabled={testingModelId === m.id}
            class="inline-flex h-7 items-center gap-1 rounded-md border border-border bg-surface px-2 text-[11px] font-medium text-text-main transition-colors hover:border-brand-500/40 hover:text-brand-500 disabled:cursor-not-allowed disabled:opacity-50"
            title={verdict?.error || (verdict?.ok ? `Test passed in ${verdict.latency ?? 0} ms` : 'Test Model')}
          >
            <span class="material-symbols-outlined text-[14px]" aria-hidden="true"
              >{testingModelId === m.id ? 'hourglass_top' : 'science'}</span
            >
            {testingModelId === m.id ? 'Testing…' : 'Test'}
          </button>
          <button
            type="button"
            onclick={() => handleCopyModel(m.id)}
            class="inline-flex h-7 items-center gap-1 rounded-md border border-border bg-surface px-2 text-[11px] font-medium text-text-main transition-colors hover:border-brand-500/40 hover:text-brand-500"
            title="Copy Model ID"
          >
            <span class="material-symbols-outlined text-[14px]" aria-hidden="true"
              >{copiedModelId === m.id ? 'check' : 'content_copy'}</span
            >
            {copiedModelId === m.id ? 'Copied' : 'Copy'}
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</section>
