<script lang="ts">
  import { onMount } from 'svelte'
  import { api } from '../../api/client'
  import { notifications } from '../../lib/notifications'

  interface Props {
    providerId: string
  }

  let { providerId }: Props = $props()

  const NONE_PROXY_POOL_VALUE = '__none__'
  const STRATEGIES = [
    { value: 'none', label: 'None (single pool)' },
    { value: 'round-robin', label: 'Round-robin' },
    { value: 'random', label: 'Random' },
  ]

  let proxyPools = $state<Array<{ id: string; name: string }>>([])
  let proxyPoolId = $state(NONE_PROXY_POOL_VALUE)
  let rotateStrategy = $state('none')
  let saving = $state(false)
  let savedFlash = $state(false)

  onMount(() => {
    let cancelled = false
    Promise.all([api.getProxyPools(), api.getSettings()])
      .then(([pools, settingsData]) => {
        if (cancelled) return
        proxyPools = pools || []
        const override = (settingsData?.providerStrategies || {})[providerId] || {}
        proxyPoolId = override.proxyPoolId || NONE_PROXY_POOL_VALUE
        rotateStrategy = override.rotateStrategy || 'none'
      })
      .catch((err) => {
        if (cancelled) return
        notifications.error(
          `Failed to load proxy settings: ${err instanceof Error ? err.message : String(err)}`
        )
      })

    return () => {
      cancelled = true
    }
  })

  async function save(poolId: string, strategy: string) {
    saving = true
    try {
      // Read-modify-write against the same endpoint every other settings writer
      // uses; the select is disabled while the request is in flight, so two
      // saves cannot interleave.
      const current = ((await api.getSettings())?.providerStrategies || {}) as Record<
        string,
        Record<string, unknown>
      >
      const override = { ...(current[providerId] || {}) }
      if (poolId === NONE_PROXY_POOL_VALUE) delete override.proxyPoolId
      else override.proxyPoolId = poolId
      if (strategy === 'none') delete override.rotateStrategy
      else override.rotateStrategy = strategy
      const updated = { ...current }
      if (Object.keys(override).length === 0) delete updated[providerId]
      else updated[providerId] = override
      await api.updateSettings({ providerStrategies: updated })
      savedFlash = true
      setTimeout(() => {
        savedFlash = false
      }, 1500)
    } catch (err) {
      notifications.error(
        `Failed to save proxy settings: ${err instanceof Error ? err.message : String(err)}`
      )
    } finally {
      saving = false
    }
  }

  function handlePoolChange(newPoolId: string) {
    proxyPoolId = newPoolId
    save(newPoolId, rotateStrategy)
  }

  function handleStrategyChange(newStrategy: string) {
    rotateStrategy = newStrategy
    save(proxyPoolId, newStrategy)
  }

  let canRotate = $derived(proxyPools.length >= 2)
  let isRotation = $derived(rotateStrategy !== 'none')
</script>

<section class="overflow-hidden rounded-[10px] border border-border bg-surface shadow-[var(--shadow-soft)]">
  <div class="flex items-start gap-3 border-b border-border-subtle px-4 py-3.5 sm:px-5">
    <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-emerald-500/10 text-emerald-500">
      <span class="material-symbols-outlined text-[18px]" aria-hidden="true">lock_open</span>
    </span>
    <div class="min-w-0 flex-1">
      <div class="flex flex-wrap items-center gap-1.5">
        <h2 class="text-sm font-semibold text-text-main">No authentication required</h2>
        {#if savedFlash}
          <span class="rounded-full border border-emerald-500/30 bg-emerald-500/10 px-1.5 py-0.5 text-[10px] font-semibold text-emerald-500">Saved</span>
        {/if}
      </div>
      <p class="mt-0.5 text-[11px] leading-snug text-text-muted">
        This provider is ready to use. Optionally route requests through a proxy pool to bypass IP-based limits.
      </p>
    </div>
  </div>

  <div class="grid grid-cols-1 gap-4 px-4 py-3.5 sm:grid-cols-2 sm:px-5">
    <div class="min-w-0">
      <label for="noauth-proxy-pool" class="mb-1 block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Proxy Pool</label>
      <select
        id="noauth-proxy-pool"
        value={proxyPoolId}
        onchange={(e) => handlePoolChange(e.currentTarget.value)}
        disabled={saving || isRotation}
        class="h-8 w-full rounded-lg border border-border bg-surface-2 px-2.5 text-xs text-text-main transition-colors focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500 disabled:opacity-50"
      >
        <option value={NONE_PROXY_POOL_VALUE}>None (direct)</option>
        {#each proxyPools as pool (pool.id)}
          <option value={pool.id}>{pool.name}</option>
        {/each}
      </select>
      {#if isRotation}
        <p class="mt-1 text-[10px] text-text-muted">Ignored while rotation is active — all active pools are used.</p>
      {/if}
    </div>

    <div class="min-w-0">
      <label for="noauth-rotation-strategy" class="mb-1 block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">Rotation Strategy</label>
      <select
        id="noauth-rotation-strategy"
        value={rotateStrategy}
        onchange={(e) => handleStrategyChange(e.currentTarget.value)}
        disabled={saving}
        class="h-8 w-full rounded-lg border border-border bg-surface-2 px-2.5 text-xs text-text-main transition-colors focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500 disabled:opacity-50"
      >
        {#each STRATEGIES as s (s.value)}
          <option value={s.value} disabled={s.value !== 'none' && !canRotate}>
            {s.label}
          </option>
        {/each}
      </select>
      <p class="mt-1 text-[10px] leading-relaxed text-text-muted">
        {#if !canRotate}
          Need at least 2 active proxy pools for rotation.
        {:else if isRotation}
          {#if rotateStrategy === 'round-robin'}
            Rotating through all {proxyPools.length} active pools in order. State is in-memory (resets on restart).
          {:else}
            Picking a random pool from {proxyPools.length} active pools each request.
          {/if}
        {:else}
          Uses the selected pool. Set Round-robin or Random to rotate across all active pools.
        {/if}
      </p>
    </div>
  </div>
</section>
