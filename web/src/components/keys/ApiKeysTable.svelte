<!--
  ApiKeysTable — the gateway's client tokens.

  Two changes in issue #224 reshaped this table. The seven per-row controls
  (policy, rotate, reveal, copy, pause/resume, delete) collapsed into one "Menu"
  per row, and a selection checkbox per row added a batch bar, so an operator
  can pause, resume or delete many keys at once.

  Reveal and copy stay as inline controls next to the secret, because those are
  the verbs used constantly and hiding them behind a menu made the common path
  slower. The menu holds the verbs that are occasional or destructive.

  A key's policy modal now also renames the key, so editing a key is one dialog
  rather than a rename field in the table plus a separate policy dialog.
-->
<script lang="ts">
  import { onDestroy } from 'svelte'
  import { Activity, Check, ChevronDown, CircleCheck, Copy, Eye, EyeOff, Key, Layers, Pause, Plus, RotateCcw, RotateCw, Search, Shield, Trash2, Wallet } from 'lucide-svelte'
  import { api, type APIKey, type ApiKeyBudget, type Plan } from '../../api/client'
  import { notifications } from '../../lib/notifications'
  import { copyToClipboard } from '../../lib/clipboard'
  import Card from '../../lib/ui/Card.svelte'
  import Menu from '../../lib/ui/Menu.svelte'
  import MenuItem from '../../lib/ui/MenuItem.svelte'
  import ApiKeyPolicyModal from './ApiKeyPolicyModal.svelte'
  import {
    batchSummary,
    isBatchBusy,
    runBatch,
    toggleOne,
  } from './tableActions'

  interface Props {
    apiKeys?: APIKey[]
    onRefresh?: () => void
    onCreate?: () => void
  }

  let { apiKeys = [], onRefresh, onCreate }: Props = $props()

  let shownKeyIds = $state<Set<string>>(new Set())
  // Which cards are open. Empty by default: a list of keys is read as names and
  // status, and the secret, policy and usage are detail for the key being
  // worked on. An operator opening one key does not open the other eleven.
  let expandedIds = $state<Set<string>>(new Set())
  let copiedId = $state<string | null>(null)
  let policyKey = $state<APIKey | null>(null)
  let busyId = $state<string | null>(null)
  let selectedIds = $state<string[]>([])
  let batchBusy = $state(false)
  // Search, filter and sort. All three are client-side over the list this
  // component was already handed: a key list is small (tens, not thousands), so
  // a round trip per keystroke would cost more than the filtering does. The
  // derived list below is what both layouts render, so the table and the cards
  // can never disagree about which keys are showing.
  let searchTerm = $state('')
  // Each pill cycles three phases, which is what makes a single tap target
  // enough for both directions of a comparison:
  //
  //   off      — no filter, the list is everything
  //   forward  — the natural reading order (most requests first, active before
  //              paused, limited before unrestricted)
  //   reverse  — the same set, the other way round
  //
  // The third phase matters because "show me the busiest" and "show me the
  // idle ones" are the same question asked twice, and a two-state toggle would
  // need a second control to ask it.
  type PillPhase = 'off' | 'forward' | 'reverse'
  let activePill = $state<PillPhase>('off')
  let requestsPill = $state<PillPhase>('off')
  let pausedPill = $state<PillPhase>('off')
  let unusedPill = $state<PillPhase>('off')
  // Sort direction is derived from the pill rather than held separately, so the
  // two can never disagree: pressing Requests twice must reverse the list, and
  // there is no state in which the pill says "reverse" while the list is
  // forward.
  let sortKey = $state<'newest' | 'name' | 'requests'>('newest')
  const sortDesc = $derived(requestsPill === 'reverse' ? false : true)
  // off -> forward -> reverse -> off. A single helper so all four pills advance
  // identically; a pill that skipped a phase would be a bug nobody could see
  // from the UI.
  function cycle(current: PillPhase): PillPhase {
    if (current === 'off') return 'forward'
    if (current === 'forward') return 'reverse'
    return 'off'
  }
  // The list after search, filter and sort. `apiKeys` stays untouched so the
  // metrics ribbon and the select-all control still describe every key the
  // operator has, not just the ones currently visible — otherwise filtering to
  // "paused" would make the ribbon claim there are no active keys.
  const visibleKeys = $derived.by(() => {
    const term = searchTerm.trim().toLowerCase()
    let list = apiKeys.filter((k) => {
      if (term) {
        const haystack = `${k.name || ''} ${k.keyDisplay || ''}`.toLowerCase()
        if (!haystack.includes(term)) return false
      }
      // Active: forward shows live keys, reverse shows paused ones. Both phases
      // narrow, because "which of my keys is dead" is as real a question as
      // "which are serving".
      if (activePill === 'forward' && !isActive(k)) return false
      if (activePill === 'reverse' && isActive(k)) return false
      // Paused: forward shows paused keys only, reverse shows live ones —
      // the same narrowing shape as Active and Unused, so every status pill
      // reads identically. (This pill replaced Tokens by request: the spend
      // total mattered less here than how many keys are switched off.)
      if (pausedPill === 'forward' && isActive(k)) return false
      if (pausedPill === 'reverse' && !isActive(k)) return false
      if (unusedPill === 'forward' && (k.usedCount ?? 0) > 0) return false
      if (unusedPill === 'reverse' && (k.usedCount ?? 0) === 0) return false
      return true
    })
    list = [...list]
    // The Requests pill owns the ordering while it is engaged; the select takes
    // over the moment the pill is off. That way pressing Requests is a sort, not
    // just a filter, and releasing it hands the list back to whatever the select
    // was already set to.
    // Requests is the only pill that orders; releasing it hands ordering
    // back to the select, so it never becomes a sort the operator cannot
    // get out of.
    if (requestsPill !== 'off') {
      const dir = sortDesc ? -1 : 1
      list.sort((a, b) => ((a.usedCount ?? 0) - (b.usedCount ?? 0)) * dir)
    } else {
      switch (sortKey) {
        case 'name':
          list.sort((a, b) => keyLabel(a).localeCompare(keyLabel(b)))
          break
        case 'requests':
          list.sort((a, b) => (b.usedCount ?? 0) - (a.usedCount ?? 0))
          break
        default:
          // Newest first. A missing or unparseable date sorts last rather than
          // first: an unknown age is not "most recent".
          list.sort((a, b) => dateValue(b) - dateValue(a))
      }
    }
    return list
  })
  // Whether any control is narrowing or reordering the list, so the empty state
  // can say "no match" instead of "you have no keys" — the two need different
  // actions.
  const isFiltered = $derived(
    searchTerm.trim() !== '' ||
      activePill !== 'off' ||
      requestsPill !== 'off' ||
      pausedPill !== 'off' ||
      unusedPill !== 'off',
  )


  // The full secret, when the server had one to give. Empty for a caller
  // authenticated with an engine client key, and for rows minted before #199
  // whose plaintext was hashed away — both fall back to keyDisplay, and the
  // reveal button is hidden rather than shown disabled, because there is
  // nothing behind it.
  function secretOf(k: APIKey): string {
    return k.key || ''
  }

  function isRevealable(k: APIKey): boolean {
    return secretOf(k) !== ''
  }

  // What the cell renders. Revealed, it is the plaintext; hidden, it is the
  // row's own mask, so a hidden cell never renders a usable credential.
  function renderedKey(k: APIKey): string {
    if (shownKeyIds.has(k.id)) return secretOf(k) || k.keyDisplay || ''
    return k.keyDisplay || secretOf(k)
  }

  // Issue #310: Copy used to take `renderedKey`, which resolves to the masked
  // `keyDisplay` for every row that was not already revealed — so copying a key
  // straight off a freshly loaded dashboard put `sk-c07…c93e` on the clipboard
  // and the pasted credential 401'd. Copying a secret must not depend on whether
  // it happened to be on screen, so it reads the plaintext and ignores the
  // reveal state.
  //
  // A row with no plaintext (an engine-key caller, or a pre-#199 row whose
  // secret was hashed away) has nothing to copy. Falling back to the mask would
  // put an unusable string on the clipboard silently, so it is reported instead.
  async function handleCopy(k: APIKey) {
    const secret = secretOf(k)
    if (!secret) {
      notifications.error(
        'The full key for this entry is not stored, so it cannot be copied. Regenerate it to get a usable secret.',
      )
      return
    }
    await copy(secret, k.id)
  }

  // The mask keeps the secret's exact length.
  //
  // It used to collapse everything between the first six and last four
  // characters into a fixed run of six bullets, which told the reader two
  // things it had no business knowing: that the secret was longer than ten
  // characters, and roughly how much longer. A mask whose length tracks the
  // thing it hides is not a mask — it is a length oracle.
  //
  // Keeping the count also keeps the row from reflowing: a revealed secret and
  // its mask occupy the same width, so the chip neither grows nor shrinks and
  // the buttons beside it stay put.
  //
  // The first and last few characters stay visible because that is how an
  // operator tells one key from another in a list without revealing anything —
  // `sk-4ff…` against `sk-fa5…` is enough to recognise the row they want.
  function maskSecret(value: string): string {
    if (!value) return ''
    if (value.length <= 10) return value
    const head = value.slice(0, 6)
    const tail = value.slice(-4)
    const middle = value.length - head.length - tail.length
    return head + '•'.repeat(middle) + tail
  }

  function keyLabel(k: APIKey): string {
    return k.name || k.keyDisplay || k.id
  }

  // Revealing a secret is temporary. An operator reveals a key to read it or
  // paste it, then walks away from the screen — and a plaintext left on a
  // dashboard is the failure mode this whole mask exists to prevent. So the
  // reveal closes itself after REVEAL_MS unless the operator hides it sooner.
  //
  // The timer is per key and replaced on each reveal, so revealing the same key
  // twice does not leave a stale timer that hides it mid-read.
  const REVEAL_MS = 5000
  let revealTimers = new Map<string, ReturnType<typeof setTimeout>>()
  function toggleShow(id: string) {
    const next = new Set(shownKeyIds)
    if (next.has(id)) {
      next.delete(id)
      clearRevealTimer(id)
    } else {
      next.add(id)
      clearRevealTimer(id)
      revealTimers.set(
        id,
        setTimeout(() => {
          const after = new Set(shownKeyIds)
          after.delete(id)
          shownKeyIds = after
          revealTimers.delete(id)
        }, REVEAL_MS),
      )
    }
    shownKeyIds = next
  }
  function clearRevealTimer(id: string) {
    const existing = revealTimers.get(id)
    if (existing !== undefined) {
      clearTimeout(existing)
      revealTimers.delete(id)
    }
  }
  // A reveal timer must not outlive the component: navigating away with a key
  // revealed would otherwise fire into an unmounted tree.
  onDestroy(() => {
    for (const timer of revealTimers.values()) clearTimeout(timer)
    revealTimers.clear()
  })
  // Full key info, fetched lazily the first time a card expands: the model
  // allowlist and the live period budget are per-key reads the list payload
  // does not carry, and a dozen keys should not mean a dozen extra requests
  // for a panel nobody opened. Plans resolve once and cache.
  let keyModels = $state(new Map<string, string[]>())
  let keyBudgets = $state(new Map<string, ApiKeyBudget | null>())
  let detailLoading = $state(new Set<string>())
  let plansCache = $state<Plan[] | null>(null)

  async function loadKeyDetail(k: APIKey): Promise<void> {
    if (keyModels.has(k.id) || detailLoading.has(k.id)) return
    detailLoading = new Set(detailLoading).add(k.id)
    try {
      const [modelsRes, budgetRes] = await Promise.all([
        api.getApiKeyModels(k.id).catch(() => null),
        api.getKeyBudget(k.id).catch(() => null),
      ])
      if (modelsRes) keyModels = new Map(keyModels).set(k.id, modelsRes.models ?? [])
      keyBudgets = new Map(keyBudgets).set(k.id, budgetRes)
      if (k.planId && plansCache === null) {
        const res = await api.getPlans().catch(() => null)
        plansCache = res?.plans ?? []
      }
    } finally {
      const next = new Set(detailLoading)
      next.delete(k.id)
      detailLoading = next
    }
  }

  function planName(planId?: string): string {
    if (!planId) return 'No plan'
    return plansCache?.find((pl) => pl.id === planId)?.name ?? 'Plan'
  }

  // Micros to dollars, two decimals, the same shape the policy dialog uses.
  function fmtMicros(micros: number): string {
    return `$${(micros / 1_000_000).toFixed(2)}`
  }

  function toggleExpanded(id: string) {
    const next = new Set(expandedIds)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    expandedIds = next
  }

  async function copy(text: string, id: string) {
    const ok = await copyToClipboard(text)
    if (!ok) {
      notifications.error('Clipboard access was blocked by the browser.')
      return
    }
    copiedId = id
    setTimeout(() => {
      if (copiedId === id) copiedId = null
    }, 2000)
  }

  // A sortable age for a key. An unparseable or missing date becomes 0 so it
  // sorts to the bottom of "newest first" instead of the top — an unknown age
  // is not the most recent thing.
  function dateValue(k: APIKey): number {
    if (!k.createdAt) return 0
    const t = new Date(k.createdAt).getTime()
    return Number.isNaN(t) ? 0 : t
  }
  function isActive(k: APIKey): boolean {
    return k.isActive === 1
  }

  function isExpired(k: APIKey): boolean {
    if (!k.expiresAt) return false
    const parsed = new Date(k.expiresAt)
    return !Number.isNaN(parsed.getTime()) && parsed.getTime() < Date.now()
  }

  // Tokens are shown compactly: a budget is read as a scale ("12.3k of 250k"),
  // not as a seven-digit number the eye has to parse.
  //
  // The billions tier exists because a budget may be written in billions
  // ("1.5B"), and reading that back as "1500.0M" would not match the number the
  // operator typed.
  function compactTokens(n: number): string {
    if (n >= 1_000_000_000) return `${(n / 1_000_000_000).toFixed(1)}B`
    if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`
    if (n >= 1_000) return `${(n / 1_000).toFixed(1)}k`
    return String(n)
  }

  // Status, policy and creation date share one multi-line cell rather than
  // three columns: an operator reads them as facts about the same key, and the
  // separate columns made the table wider than the row content justified.
  function policyBadges(k: APIKey): { caption: string; value: string; tone: 'info' | 'danger' }[] {
    const rows: { caption: string; value: string; tone: 'info' | 'danger' }[] = []
    // Rate ceilings group into one row: as separate pills ("60/min",
    // "1,000/hour", "5 conc") they clumped into an unreadable cluster, and
    // they are one fact — how fast this key may call — told in several units.
    const rate: string[] = []
    if ((k.rateLimitRpm ?? 0) > 0) rate.push(`${k.rateLimitRpm}/min`)
    if ((k.rateLimitRph ?? 0) > 0) rate.push(`${(k.rateLimitRph ?? 0).toLocaleString()}/hour`)
    if ((k.rateLimitRpd ?? 0) > 0) rate.push(`${(k.rateLimitRpd ?? 0).toLocaleString()}/day`)
    if ((k.rateLimitTpm ?? 0) > 0) rate.push(`${(k.rateLimitTpm ?? 0).toLocaleString()} tok/min`)
    if ((k.rateLimitConcurrency ?? 0) > 0) rate.push(`${(k.rateLimitConcurrency ?? 0).toLocaleString()} conc`)
    rows.push({ caption: 'Rate limit', value: rate.length > 0 ? rate.join(' · ') : 'Unlimited', tone: 'info' })
    rows.push({
      caption: 'Queue timeout',
      value: (k.queueTimeoutMs ?? 0) > 0 ? `${(k.queueTimeoutMs ?? 0).toLocaleString()} ms` : 'Server default',
      tone: 'info',
    })
    rows.push({
      caption: 'Context limit',
      value: (k.contextLimit ?? 0) > 0 ? `${compactTokens(k.contextLimit ?? 0)} ctx` : 'Model default',
      tone: 'info',
    })
    // Lifetime token quota (the period budget is its own section below). The
    // spent side travels with the ceiling (#365): a figure naming only the
    // limit leaves an operator unable to tell a key at 2% of its budget from
    // one already refusing traffic, and exhausted reads as danger.
    if ((k.tokenQuota ?? 0) > 0) {
      const quota = k.tokenQuota ?? 0
      const used = k.usedTokens ?? 0
      rows.push({
        caption: 'Lifetime quota',
        value: `${compactTokens(used)} / ${compactTokens(quota)} tok`,
        tone: used >= quota ? 'danger' : 'info',
      })
    } else {
      rows.push({ caption: 'Lifetime quota', value: 'Unlimited', tone: 'info' })
    }
    if ((k.expiresAt ?? '') !== '') {
      const expired = isExpired(k)
      rows.push({
        caption: 'Expiry',
        value: expired
          ? `Expired ${new Date(k.expiresAt ?? '').toLocaleDateString()}`
          : new Date(k.expiresAt ?? '').toLocaleDateString(),
        tone: expired ? 'danger' : 'info',
      })
    } else {
      rows.push({ caption: 'Expiry', value: 'Never', tone: 'info' })
    }
    return rows
  }

  // Clearing a spent budget is the recoverable direction — the usage history
  // stays, the key just stops being charged for it — so it runs without a
  // confirmation, unlike a rotate or a delete.
  function handleResetQuota(k: APIKey) {
    return runExclusive(k.id, async () => {
      const res = await api.resetApiKeyQuota(k.id)
      notifications.success(
        `Token budget reset for "${keyLabel(k)}": ${compactTokens(res.usedTokens)} of ${compactTokens(res.tokenQuota)} spent.`,
      )
      onRefresh?.()
    })
  }

  async function runExclusive(id: string, work: () => Promise<void>) {
    if (busyId !== null) return
    busyId = id
    try {
      await work()
    } catch (err) {
      notifications.error(err instanceof Error ? err.message : String(err))
    } finally {
      busyId = null
    }
  }

  function handleToggle(k: APIKey) {
    return runExclusive(k.id, async () => {
      await api.setApiKeyActive(k.id, !isActive(k))
      onRefresh?.()
    })
  }

  function handleRotate(k: APIKey) {
    // Rotating invalidates the current secret immediately, so it is confirmed
    // rather than fired from a menu click.
    if (!confirm(`Replace the secret for "${keyLabel(k)}"? The current key stops working immediately.`))
      return
    return runExclusive(k.id, async () => {
      await api.rotateApiKey(k.id)
      // The row's displayed secret is stale the moment it is replaced; drop the
      // reveal so the old value cannot linger on screen.
      if (shownKeyIds.has(k.id)) toggleShow(k.id)
      onRefresh?.()
    })
  }

  async function handleDelete(k: APIKey) {
    if (!confirm(`Permanently delete "${keyLabel(k)}"? This cannot be undone.`)) return
    await runExclusive(k.id, async () => {
      await api.deleteApiKey(k.id)
      onRefresh?.()
    })
  }


  // Batch runs issue one request per key: there is no bulk endpoint, and a
  // single rejected key must not roll back the keys that already succeeded.
  async function runBatchAction(verb: string, action: (id: string) => Promise<unknown>) {
    if (batchBusy) return
    batchBusy = true
    try {
      // runBatch works in ids, so the failure list is re-read as labels here
      // rather than handing the table's id-keyed helper a mismatched signature.
      const outcome = await runBatch(selectedIds, action, (id) => {
        const row = apiKeys.find((k) => k.id === id)
        return row ? keyLabel(row) : id
      })
      selectedIds = outcome.failed > 0 ? outcome.failedIds : []
      const summary = batchSummary(verb, outcome)
      if (outcome.failed > 0) notifications.error(summary)
      else notifications.success(summary)
      onRefresh?.()
    } finally {
      batchBusy = false
    }
  }

  function batchDelete() {
    const names = selectedIds
      .map((id) => apiKeys.find((k) => k.id === id))
      .filter((k): k is APIKey => Boolean(k))
      .map(keyLabel)
    if (!confirm(`Delete ${names.length} key(s)? ${names.join(', ')}. This cannot be undone.`)) return
    return runBatchAction('deleted', (id) => api.deleteApiKey(id))
  }

 </script>

<Card padding="md" radius="10px" class="space-y-4">
  <!-- The section sits in a Card again (operator preference), but everything
       inside keeps the 9router-next arrangement: M3 header, separate stat
       boxes, pill toolbar, and the card-grid key list. -->
  <div class="flex items-center gap-3 px-1">
    <div class="p-3 rounded-lg bg-brand-500/10 text-brand-500">
      <Key class="w-6 h-6" />
    </div>
    <div class="min-w-0 flex-1">
      <h2 class="text-xl sm:text-2xl font-bold text-text-main">API Keys</h2>
      <p class="text-[11px] text-text-subtle">Manage Bearer tokens for clients connecting to this endpoint</p>
    </div>
  </div>

  {#if apiKeys.length === 0}
    <div class="text-center py-12 space-y-3">
      <div class="inline-flex items-center justify-center w-14 h-14 rounded-[10px] bg-brand-500/10 text-brand-500">
        <Key class="w-7 h-7" />
      </div>
      <div class="space-y-1">
        <p class="text-text-main font-medium text-sm">No API keys yet</p>
        <p class="text-xs text-text-muted">Create your first API key to get started</p>
      </div>
      <!-- The action the empty state invites. It used to live only in the
           populated branch, so an operator with no keys read "create your
           first API key" with no button to do it from — the ribbon, the search
           row and Create Key are all inside the {:else} below. -->
      <button
        type="button"
        onclick={() => onCreate?.()}
        aria-label="Create Key"
        class="inline-flex items-center gap-1.5 px-4 py-2 rounded-lg bg-brand-500 hover:bg-brand-600 text-white text-xs font-semibold transition cursor-pointer"
      >
        <Plus class="w-3.5 h-3.5" />
        <span>Create Key</span>
      </button>
    </div>
  {:else}

    <!-- Metrics ribbon, and on a phone it doubles as the filter control.

         Each pill is a count an operator would otherwise get by reading the
         table and adding up rows. The four questions they answer are the ones
         that actually come up on a personal deployment: is it live, is it busy,
         how many are switched off, and is anything sitting idle. Paused and
         Unused replaced Expiring and Expired, and all four replaced Limited
         and Unrestricted — which always read 0 and 4 here, because a pill
         that never changes tells you nothing.
         Every pill cycles three phases: off, then the natural order, then the
         reverse. That makes one tap target enough for both directions of a
         comparison — "busiest" and "idlest" are the same question asked twice.

         Two lines per pill: label above, value below. Side by side they were
         two short strings fighting for a 216px-wide phone card; stacked, the
         value gets the emphasis it deserves.
         Every count is a total over the whole list, never over the filtered
         view: the ribbon is the operator's fixed frame of reference while they
         narrow the table, so filtering to "paused" must not make Active
         read 0. -->
    {@const activeCount = apiKeys.filter((k) => isActive(k)).length}
    {@const totalReqs = apiKeys.reduce((sum, k) => sum + (k.usedCount ?? 0), 0)}
    {@const pausedCount = apiKeys.filter((k) => !isActive(k)).length}
    {@const unusedCount = apiKeys.filter((k) => (k.usedCount ?? 0) === 0).length}
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
      <!-- Active: filters to live keys on a phone. -->
      <button
        type="button"
        onclick={() => (activePill = cycle(activePill))}
        aria-pressed={activePill !== 'off'}
        class="rounded-[10px] border px-3 py-2.5 text-left transition-colors cursor-pointer shadow-[var(--shadow-soft)] {activePill !== 'off'
          ? 'border-brand-500/50 bg-brand-500/10'
          : 'border-border bg-surface hover:bg-surface-2'}"
      >
        <span class="block text-[11px] text-text-muted">Active</span>
        <span class="mt-0.5 block text-sm font-semibold font-mono text-text-main">{activeCount}</span>
      </button>
      <!-- Requests: a count that is also the sort control. Pressing it orders by
           traffic — most first, then least, then hands ordering back to the
           select. The number stays visible in every phase because it is a total
           for the whole list, not for the current filter. -->
      <button
        type="button"
        onclick={() => (requestsPill = cycle(requestsPill))}
        aria-pressed={requestsPill !== 'off'}
        class="rounded-[10px] border px-3 py-2.5 text-left transition-colors cursor-pointer shadow-[var(--shadow-soft)] {requestsPill !== 'off'
          ? 'border-brand-500/50 bg-brand-500/10'
          : 'border-border bg-surface hover:bg-surface-2'}"
      >
        <span class="block text-[11px] text-text-muted">Requests</span>
        <span class="mt-0.5 flex items-center gap-1">
          <span class="text-sm font-semibold font-mono text-text-main">{totalReqs.toLocaleString()}</span>
          {#if requestsPill === 'forward'}
            <span class="material-symbols-outlined text-[12px] text-brand-500" aria-hidden="true">arrow_downward</span>
          {:else if requestsPill === 'reverse'}
            <span class="material-symbols-outlined text-[12px] text-brand-500" aria-hidden="true">arrow_upward</span>
          {/if}
        </span>
      </button>
      <!-- Paused: how many keys are switched off. A status count like
           Active and Unused, so it filters rather than sorts: forward shows
           paused keys only, reverse shows live ones. -->
      <button
        type="button"
        onclick={() => (pausedPill = cycle(pausedPill))}
        aria-pressed={pausedPill !== 'off'}
        class="rounded-[10px] border px-3 py-2.5 text-left transition-colors cursor-pointer shadow-[var(--shadow-soft)] {pausedPill !== 'off'
          ? 'border-brand-500/50 bg-brand-500/10'
          : 'border-border bg-surface hover:bg-surface-2'}"
      >
        <span class="block text-[11px] text-text-muted">Paused</span>
        <span class="mt-0.5 block text-sm font-semibold font-mono text-text-main">{pausedCount}</span>
      </button>
      <!-- Unused: never spent. Half of a personal deployment can be keys that
           were minted for a tool that never got configured, and each one is a
           credential that grants access to nothing while still being something
           to leak. This pill is the cleanup list. -->
      <button
        type="button"
        onclick={() => (unusedPill = cycle(unusedPill))}
        aria-pressed={unusedPill !== 'off'}
        class="rounded-[10px] border px-3 py-2.5 text-left transition-colors cursor-pointer shadow-[var(--shadow-soft)] {unusedPill !== 'off'
          ? 'border-brand-500/50 bg-brand-500/10'
          : 'border-border bg-surface hover:bg-surface-2'}"
      >
        <span class="block text-[11px] text-text-muted">Unused</span>
        <span class="mt-0.5 block text-sm font-semibold font-mono {unusedCount > 0 ? 'text-warning' : 'text-text-subtle'}">
          {unusedCount}
        </span>
      </button>
    </div>
    <!-- Search and sort, plus the create action.

         Status and Scope used to be selects here. On a phone they had no room
         beside a search field, and reaching them meant two taps into a menu to
         arrive at a state the pills above already express — so those pills are
         the filter now, and this bar keeps only what a pill cannot do: match on
         text, order the result, and start a new key.

         Create Key sits at the right end of the search row rather than in the
         card header. It is the one action an operator takes after reading the
         list, so it belongs where the reading ends rather than where it begins,
         and on a phone the header is the first thing to scroll away. -->
    <div class="flex flex-wrap items-center gap-2 rounded-[10px] border border-transparent bg-surface-2/50 p-2.5">
      <div class="relative flex-1 min-w-0 basis-full sm:basis-auto">
        <span class="absolute left-3 top-1/2 -translate-y-1/2 text-text-subtle pointer-events-none" aria-hidden="true">
          <Search class="w-4 h-4" />
        </span>
        <input
          type="text"
          value={searchTerm}
          oninput={(e) => (searchTerm = e.currentTarget.value)}
          placeholder="Search keys or tokens..."
          aria-label="Search keys"
          class="w-full pl-10 pr-4 py-2 rounded-lg bg-bg border border-transparent font-mono text-xs text-text-main placeholder:text-text-subtle focus:outline-none focus:border-brand-500/50 transition-colors"
        />
      </div>
      <label class="flex items-center gap-1.5 rounded-lg border border-transparent bg-bg px-3 py-2 text-xs shrink-0">
        <span class="text-text-subtle">Sort</span>
        <select
          value={sortKey}
          onchange={(e) => (sortKey = e.currentTarget.value as 'newest' | 'name' | 'requests')}
          aria-label="Sort keys"
          class="bg-transparent border-0 p-0 text-xs font-medium text-text-main focus:outline-none cursor-pointer"
        >
          <option value="newest">Newest</option>
          <option value="name">Name</option>
          <option value="requests">Requests</option>
        </select>
      </label>
      {#if isFiltered}
        <button
          type="button"
          onclick={() => {
            searchTerm = ''
            activePill = 'off'
            requestsPill = 'off'
            pausedPill = 'off'
            unusedPill = 'off'
          }}
          class="shrink-0 rounded-lg px-3 py-2 text-xs text-text-muted hover:text-text-main hover:bg-surface-2 transition-colors cursor-pointer"
        >
          Clear
        </button>
      {/if}
      <button
        type="button"
        onclick={() => onCreate?.()}
        aria-label="Create Key"
        class="shrink-0 inline-flex items-center gap-1.5 px-4 py-2 rounded-lg bg-brand-500 hover:bg-brand-600 text-white text-xs font-semibold transition cursor-pointer"
      >
        <Plus class="w-3.5 h-3.5" />
        <!-- One label, not a responsive pair. "Create Key" on desktop and
             "New" on a phone gave the same control two accessible names, so
             getByRole('button', {name: 'Create Key'}) — what the e2e suite and
             any screen-reader user addresses it by — matched nothing below sm.
             aria-label pins one name at every width; the visible text is
             shortened with CSS, which changes what is read off the screen
             without changing what the control is called. -->
        <span class="hidden sm:inline">Create Key</span>
        <span class="sm:hidden" aria-hidden="true">New</span>
      </button>
    </div>

    <!-- Batch bar. It sits directly under the search row, above the list it
         acts on: selecting rows is the last thing an operator does before
         reaching for Enable, Pause or Delete, so the actions belong within a
         thumb of the selection rather than a screen away above the filters. -->
    {#if selectedIds.length > 0}
      <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border bg-surface-2 px-3 py-2">
        <span class="text-xs text-text-main">{selectedIds.length} selected</span>
        <div class="flex flex-wrap items-center gap-1.5">
          <button
            type="button"
            disabled={isBatchBusy(batchBusy, selectedIds)}
            onclick={() => runBatchAction('enabled', (id) => api.setApiKeyActive(id, true))}
            class="flex h-8 items-center gap-1.5 rounded-lg border border-emerald-500/30 px-2.5 text-[11px] font-medium text-emerald-600 transition-colors hover:bg-emerald-500/10 disabled:opacity-50 dark:text-emerald-400"
          >
            <CircleCheck class="w-3.5 h-3.5" />
            Enable
          </button>
          <button
            type="button"
            disabled={isBatchBusy(batchBusy, selectedIds)}
            onclick={() => runBatchAction('paused', (id) => api.setApiKeyActive(id, false))}
            class="flex h-8 items-center gap-1.5 rounded-lg border border-amber-500/30 px-2.5 text-[11px] font-medium text-amber-600 transition-colors hover:bg-amber-500/10 disabled:opacity-50 dark:text-amber-400"
          >
            <Pause class="w-3.5 h-3.5" />
            Pause
          </button>
          <button
            type="button"
            disabled={isBatchBusy(batchBusy, selectedIds)}
            onclick={batchDelete}
            class="flex h-8 items-center gap-1.5 rounded-lg border border-red-500/30 px-2.5 text-[11px] font-medium text-red-500 transition-colors hover:bg-red-500/10 disabled:opacity-50"
          >
            <Trash2 class="w-3.5 h-3.5" />
            Delete
          </button>
          <button
            type="button"
            onclick={() => (selectedIds = [])}
            class="flex h-8 items-center rounded-lg border border-transparent px-2.5 text-[11px] font-medium text-text-muted transition-colors hover:bg-surface-3 hover:text-text-main"
          >
            Clear
          </button>
        </div>
      </div>
    {/if}
    {#snippet keyActions(k: APIKey, fullWidth = false)}
      {@const active = isActive(k)}
      <Menu
        label={`Actions for ${keyLabel(k)}`}
        triggerIcon="more_horiz"
        hideLabel={!fullWidth}
        {fullWidth}
        minWidth="13rem"
      >
        <MenuItem label="Edit key &amp; policy" icon="tune" onSelect={() => (policyKey = k)} />
        <MenuItem
          label="Regenerate secret"
          icon="autorenew"
          disabled={busyId !== null}
          onSelect={() => handleRotate(k)}
        />

        {#if (k.tokenQuota ?? 0) > 0}
          <!-- Metered keys get a reset (#365), and it is offered whether or not
               the budget is spent: an operator raising a ceiling for next month
               wants the same control as one clearing an exhausted key. The note
               says what will be cleared. -->
          <MenuItem
            label="Reset token quota"
            icon="restart_alt"
            note={compactTokens(k.usedTokens ?? 0)}
            disabled={busyId !== null}
            onSelect={() => handleResetQuota(k)}
          />
        {/if}

        <div class="my-1 border-t border-border-subtle" role="separator"></div>

        <MenuItem
          label={active ? 'Pause key' : 'Resume key'}
          icon={active ? 'pause' : 'play_arrow'}
          disabled={busyId !== null}
          onSelect={() => handleToggle(k)}
        />

        <div class="my-1 border-t border-border-subtle" role="separator"></div>

        <MenuItem
          label="Delete key"
          icon="delete"
          danger
          disabled={busyId !== null}
          onSelect={() => handleDelete(k)}
        />
      </Menu>
    {/snippet}

    <!-- Issue #199 collapses status, policy and created date into one
         multi-line cell. KeiRouter keeps plan/access as a single
         middot-separated line (Keys.tsx:206-212); the stacked layout here is
         the requested divergence, with the same rhythm: content line first,
         muted `Created …` beneath. -->

    <!--
      Keys render as a grid of collapsible cards, not a table.

      The table was five columns wide by construction, so at a phone width the
      scroll box held 500px of content with the policy and actions columns
      outside the viewport, and the secret cell broke one character per line.
      The card grid carries the same facts in the width a phone actually has,
      and it scales to desktop without a second layout to keep in sync.

      Each card collapses. An operator with a dozen keys reads the list as names
      and status; the secret, the policy badges and the usage meter are detail
      that only matters for the key being worked on. Collapsing keeps the list
      scannable without hiding anything behind a navigation step — the header
      is the toggle, so expanding is one click on the row already being read.

      The card uses this repo's own tokens throughout. The design it is ported
      from used an emerald accent and a purple secondary; both are dropped here
      because the dashboard has one accent (terracotta, --color-brand-500) and a
      second hue on one card type reads as a different kind of thing rather than
      a different environment.
    -->
    <!-- Cells shared by the desktop table and the mobile card. Both layouts
         show the same facts, so they render the same snippets — a card cannot
         drift from its table row. -->
    {#snippet secretCell(k: APIKey, chipWidth?: string)}
      {@const shown = shownKeyIds.has(k.id)}
      <!-- One chip holding the secret and its two verbs. The token, the reveal
           toggle and copy were three separate elements before, which read as
           three controls and cost the token most of the column width on a
           narrow table. Inside one bordered chip they are one thing: the value
           with the two actions that apply to it.

           The two buttons sit at the right edge and never move: `ml-auto` on the
           first of them pushes the pair to the end regardless of how much room
           the token takes, so the eye and copy stay where an operator expects
           them on every row instead of drifting with the length of each secret.
           The token gets whatever is left and truncates.

           Reveal and copy stay inline rather than in the overflow menu because
           they are the verbs used constantly — hiding them behind a menu made
           the common path slower. -->
      <div
        class="flex items-center gap-1.5 min-w-0 bg-bg border border-border rounded-lg pl-3.5 pr-1 py-1 {chipWidth ? '' : 'w-full'}" style={chipWidth ? `width:${chipWidth}` : ''}
      >
        <code class="font-mono text-[11px] text-text-main break-all sm:truncate select-all min-w-0 flex-1">
          {shown ? renderedKey(k) : maskSecret(renderedKey(k))}
        </code>
        {#if isRevealable(k)}
          <button
            type="button"
            onclick={() => toggleShow(k.id)}
            class="shrink-0 ml-auto p-2.5 sm:p-1 rounded-md text-text-muted hover:text-text-main hover:bg-surface-2 transition-colors cursor-pointer"
            aria-label={shown ? `Hide key ${keyLabel(k)}` : `Show key ${keyLabel(k)}`}
            title={shown ? 'Hide key' : 'Show key'}
          >
            {#if shown}
              <EyeOff class="w-3.5 h-3.5" />
            {:else}
              <Eye class="w-3.5 h-3.5" />
            {/if}
          </button>
        {/if}
        <button
          type="button"
          onclick={() => handleCopy(k)}
          class="shrink-0 p-2.5 sm:p-1 rounded-md text-text-muted hover:text-brand-500 hover:bg-surface-2 transition-colors cursor-pointer"
          aria-label={`Copy key ${keyLabel(k)}`}
          title="Copy key"
        >
          {#if copiedId === k.id}
            <Check class="w-3.5 h-3.5 text-success" />
          {:else}
            <Copy class="w-3.5 h-3.5" />
          {/if}
        </button>
      </div>
    {/snippet}
    {#snippet policyCell(k: APIKey)}
      {@const rows = policyBadges(k)}
      <!-- Policy as a spec sheet, not a cluster of pills: one row per fact,
           caption on the left, value on the right, defaults spelled out so
           the panel is the key's complete info at a glance. -->
      <div class="space-y-1.5">
        {#each rows as row (row.caption)}
          <div class="flex items-baseline justify-between gap-3 text-[11px]">
            <span class="shrink-0 text-text-subtle">{row.caption}</span>
            <span
              class="text-right font-mono font-medium {row.tone === 'danger'
                ? 'text-danger'
                : 'text-text-main'}"
            >
              {row.value}
            </span>
          </div>
        {/each}
      </div>
    {/snippet}
    {#snippet specRow(caption: string, value: string, danger = false)}
      <div class="flex items-baseline justify-between gap-3 text-[11px]">
        <span class="shrink-0 text-text-subtle">{caption}</span>
        <span class="text-right font-mono font-medium {danger ? 'text-danger' : 'text-text-main'}">
          {value}
        </span>
      </div>
    {/snippet}
    {#snippet budgetCell(k: APIKey)}
      {@const budget = keyBudgets.get(k.id)}
      {@const armed = (k.limitMicros ?? 0) > 0 || (k.limitTokens ?? 0) > 0 || !!budget?.armed}
      {@const period = budget?.period || k.budgetPeriod || 'monthly'}
      <div class="space-y-1.5">
        {@render specRow('Plan', planName(k.planId))}
        {#if armed}
          {#if (budget?.limitMicros ?? k.limitMicros ?? 0) > 0}
            {@render specRow(
              'Cost budget',
              budget
                ? `${fmtMicros(budget.spentMicros)} / ${fmtMicros(budget.limitMicros)}`
                : `Up to ${fmtMicros(k.limitMicros ?? 0)}`,
              budget?.status === 'exhausted',
            )}
          {/if}
          {#if (budget?.limitTokens ?? k.limitTokens ?? 0) > 0}
            {@render specRow(
              'Token budget',
              budget
                ? `${compactTokens(budget.spentTokens)} / ${compactTokens(budget.limitTokens)} tok`
                : `Up to ${compactTokens(k.limitTokens ?? 0)} tok`,
              budget?.status === 'exhausted',
            )}
          {/if}
          {@render specRow('Period', period.charAt(0).toUpperCase() + period.slice(1))}
          {@render specRow(
            'Alert at',
            (budget?.alertPct ?? k.alertPct ?? 0) > 0 ? `${budget?.alertPct ?? k.alertPct}%` : 'Off',
          )}
          {@render specRow(
            'On exhaust',
            (budget?.hardCutoff ?? k.hardCutoff) ? 'Refuses requests (402)' : 'Warning only',
          )}
          {#if budget}
            {@render specRow('Status', budget.status === 'ok' ? 'OK' : budget.status === 'approaching' ? 'Approaching' : 'Exhausted', budget.status === 'exhausted')}
            {@render specRow('Resets', budget.resetAt ? new Date(budget.resetAt).toLocaleDateString() : 'Never')}
          {/if}
        {:else}
          {@render specRow('Period budget', 'None')}
        {/if}
      </div>
    {/snippet}
    {#snippet accessCell(k: APIKey)}
      {@const models = keyModels.get(k.id)}
      <div class="space-y-1.5">
        {#if models === undefined}
          <span class="text-text-subtle text-[11px]">{detailLoading.has(k.id) ? 'Loading…' : '—'}</span>
        {:else if models.length === 0}
          {@render specRow('Access', 'All models')}
        {:else}
          {@render specRow('Restricted to', `${models.length} pattern${models.length === 1 ? '' : 's'}`)}
          <div class="flex flex-wrap gap-1 pt-0.5">
            {#each models.slice(0, 12) as m (m)}
              <span class="rounded-md border border-border bg-bg px-1.5 py-0.5 font-mono text-[10px] text-text-muted">{m}</span>
            {/each}
            {#if models.length > 12}
              <span class="px-1 py-0.5 text-[10px] text-text-subtle">+{models.length - 12} more</span>
            {/if}
          </div>
        {/if}
      </div>
    {/snippet}
    {#snippet activityCell(k: APIKey)}
      <div class="space-y-1.5">
        {@render specRow('Requests', (k.usedCount ?? 0).toLocaleString())}
        {@render specRow('Lifetime tokens', compactTokens(k.usedTokens ?? 0))}
        {@render specRow('Last used', k.lastUsedAt ? new Date(k.lastUsedAt).toLocaleString() : 'Never')}
        {@render specRow('Created', k.createdAt ? new Date(k.createdAt).toLocaleDateString() : '—')}
        {#if k.machineId}
          {@render specRow('Machine ID', k.machineId)}
        {/if}
      </div>
      {#if (k.tokenQuota ?? 0) > 0}
        <div class="mt-2.5">
          {@render usageCell(k)}
        </div>
      {/if}
    {/snippet}
    {#snippet usageCell(k: APIKey)}
      {@const quota = k.tokenQuota ?? 0}
      {@const used = k.usedTokens ?? 0}
      {#if quota > 0}
        <div class="space-y-1 min-w-[110px]">
          <div class="flex justify-between items-center text-[11px]">
            <span class="text-text-muted">Budget</span>
            <span class="text-text-main font-medium font-mono">
              {compactTokens(used)}
              <span class="text-text-subtle">/ {compactTokens(quota)}</span>
            </span>
          </div>
          <div class="w-full bg-surface-2 rounded-full h-1.5 overflow-hidden border border-border/50">
            <div
              class="h-1.5 rounded-full transition-all {used >= quota ? 'bg-danger' : 'bg-brand-500'}"
              style="width: {Math.min(100, Math.round((used / quota) * 100))}%"
            ></div>
          </div>
        </div>
      {:else}
        <span class="text-text-subtle text-[11px]">unmetered</span>
      {/if}
    {/snippet}
    {#snippet statusCell(k: APIKey)}
      {@const active = isActive(k)}
      <span
        class="inline-flex items-center gap-1.5 text-[11px] font-medium {active
          ? 'text-success'
          : 'text-text-muted'}"
      >
        <span class="w-1.5 h-1.5 rounded-full {active ? 'bg-success' : 'bg-danger opacity-60'}"></span>
        {active ? 'Active' : 'Paused'}
      </span>
    {/snippet}
    {#if visibleKeys.length === 0}
      <!-- No match. This is a different situation from having no keys at all,
           and the two need different actions: the first is "widen the search",
           the second is "create a key". Saying "no API keys yet" to someone who
           has twelve and typed the wrong name sends them to the wrong button. -->
      <div class="text-center py-10 space-y-3">
        <div class="inline-flex items-center justify-center w-12 h-12 rounded-[10px] bg-surface-2 text-text-muted">
          <Search class="w-6 h-6" />
        </div>
        <div class="space-y-1">
          <p class="text-text-main font-medium text-sm">No keys match</p>
          <p class="text-xs text-text-muted">Nothing matches the current search and filters.</p>
        </div>
        <button
          type="button"
          onclick={() => {
            searchTerm = ''
            activePill = 'off'
            requestsPill = 'off'
            pausedPill = 'off'
            unusedPill = 'off'
          }}
          class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-border bg-surface-2 hover:bg-surface-3 text-xs font-semibold text-text-main transition cursor-pointer"
        >
          <RotateCcw class="w-3.5 h-3.5" />
          Clear filters
        </button>
      </div>
    {:else}
    <!-- 9router-next layout: one card grid at every width. Upstream split
         this into a phone card list and a desktop table; here every key is a
         Material 3 card in a responsive grid (two across on wide screens),
         rendering the same shared cell snippets, so there is one list to
         read and one layout to maintain. The header row toggles the detail
         area, as the phone card did. -->
    <div class="flex items-center gap-2 px-1">
      <input
        type="checkbox"
        checked={selectedIds.length > 0 && selectedIds.length === visibleKeys.length}
        aria-label="Select all keys"
        onchange={() => {
          selectedIds =
            selectedIds.length === visibleKeys.length ? [] : visibleKeys.map((k) => k.id)
        }}
        class="size-4 rounded border-border/60 accent-[var(--primary)] cursor-pointer"
      />
      <span class="text-xs text-text-muted">
        {selectedIds.length > 0 ? `${selectedIds.length} selected` : 'Select all'}
        · {visibleKeys.length} {visibleKeys.length === 1 ? 'key' : 'keys'}
      </span>
    </div>
    <ul class="grid grid-cols-1 gap-3 2xl:grid-cols-2">
      {#each visibleKeys as k (k.id)}
        {@const active = isActive(k)}
        {@const expanded = expandedIds.has(k.id)}
        <li
          class="flex flex-col gap-3 rounded-[10px] border bg-surface p-4 shadow-[var(--shadow-soft)] {active
            ? 'border-brand-500/25'
            : 'border-border opacity-80'}"
        >
          <div class="flex items-center gap-2.5">
            <input
              type="checkbox"
              checked={selectedIds.includes(k.id)}
              aria-label={`Select ${keyLabel(k)}`}
              onchange={() => (selectedIds = toggleOne(selectedIds, k.id))}
              class="size-4 shrink-0 rounded border-border/60 accent-[var(--primary)] cursor-pointer"
            />
            <button
              type="button"
              onclick={() => {
                toggleExpanded(k.id)
                if (!expanded) void loadKeyDetail(k)
              }}
              aria-expanded={expanded}
              class="flex min-w-0 flex-1 items-center gap-2 text-left cursor-pointer"
            >
              <span class="min-w-0 flex-1 truncate text-sm font-semibold text-text-main">
                {k.name || 'Client Token'}
              </span>
              <span
                class="inline-flex shrink-0 items-center rounded-md px-2 py-0.5 {active
                  ? 'bg-success/10'
                  : 'bg-danger/10'}"
              >
                {@render statusCell(k)}
              </span>
              <span
                class="shrink-0 text-text-muted transition-transform {expanded ? 'rotate-180' : ''}"
                aria-hidden="true"
              >
                <ChevronDown class="w-4 h-4" />
              </span>
            </button>
          </div>

          {@render secretCell(k)}

          {#if expanded}
            <!-- The key's full info: limits, period budget, model access and
                 activity, each its own labelled section. Everything the
                 policy dialog can set is readable here without opening it. -->
            <div
              class="grid grid-cols-1 gap-5 rounded-lg border border-border-subtle bg-surface-2/50 p-4 min-[420px]:grid-cols-2"
            >
              <div class="min-w-0">
                <p
                  class="mb-2 flex items-center gap-1.5 text-[10px] font-semibold uppercase tracking-wider text-text-subtle"
                >
                  <Shield class="h-3.5 w-3.5" />
                  Limits
                </p>
                {@render policyCell(k)}
              </div>
              <div class="min-w-0">
                <p
                  class="mb-2 flex items-center gap-1.5 text-[10px] font-semibold uppercase tracking-wider text-text-subtle"
                >
                  <Wallet class="h-3.5 w-3.5" />
                  Budget
                </p>
                {@render budgetCell(k)}
              </div>
              <div class="min-w-0">
                <p
                  class="mb-2 flex items-center gap-1.5 text-[10px] font-semibold uppercase tracking-wider text-text-subtle"
                >
                  <Layers class="h-3.5 w-3.5" />
                  Model access
                </p>
                {@render accessCell(k)}
              </div>
              <div class="min-w-0">
                <p
                  class="mb-2 flex items-center gap-1.5 text-[10px] font-semibold uppercase tracking-wider text-text-subtle"
                >
                  <Activity class="h-3.5 w-3.5" />
                  Activity
                </p>
                {@render activityCell(k)}
              </div>
            </div>
            <div class="flex items-center justify-between gap-2 border-t border-border-subtle pt-3">
              <button
                type="button"
                onclick={() => handleRotate(k)}
                class="flex h-8 items-center gap-1.5 rounded-lg border border-border bg-surface-2 px-3 text-[11px] font-medium text-text-muted transition-colors hover:bg-surface-3 hover:text-text-main cursor-pointer"
              >
                <RotateCw class="w-3.5 h-3.5" />
                Regenerate
              </button>
              {@render keyActions(k)}
            </div>
          {/if}
        </li>
      {/each}
    </ul>
    {/if}
  {/if}
</Card>

{#if policyKey}
  <ApiKeyPolicyModal
    apiKey={policyKey}
    onClose={() => (policyKey = null)}
    onSaved={() => {
      /* The rename lives in the same dialog, so the list is stale until the
         parent re-reads it. */
      policyKey = null
      onRefresh?.()
    }}
  />
{/if}
