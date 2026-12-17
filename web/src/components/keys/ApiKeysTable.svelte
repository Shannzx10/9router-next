<!--
  ApiKeysTable — the gateway's client tokens.

  Two changes in issue #224 reshaped this table. The seven per-row controls
  (policy, rotate, reveal, copy, pause/resume, delete) collapsed into one "Menu"
  per row, and a selection checkbox per row added a batch bar, so an operator
  can pause, resume or delete many keys at once.

  Reveal and copy stay as inline controls next to the secret, because those are
  the verbs used constantly and hiding them behind a menu made the common path
  slower. The menu holds the verbs that are occasional or destructive.

  A key carries no limits of its own — its policy does — so the row names the
  policy, the expanded detail reads the limits off that policy, and editing a
  key is reassigning it to another policy.
-->
<script lang="ts">
  import { onDestroy } from 'svelte'
  import { Activity, Check, ChevronDown, CircleCheck, Copy, Eye, EyeOff, Gauge, Key, Layers, Pause, Plus, RotateCcw, Search, Shield, Trash2, X } from 'lucide-svelte'
  import { api, type APIKey, type ApiKeyBudget, type Policy } from '../../api/client'
  import { notifications } from '../../lib/notifications'
  import { copyToClipboard } from '../../lib/clipboard'
  import Card from '../../lib/ui/Card.svelte'
  import Menu from '../../lib/ui/Menu.svelte'
  import MenuItem from '../../lib/ui/MenuItem.svelte'
  import ApiKeyEditModal from './ApiKeyEditModal.svelte'
  import ConfirmModal from '../../lib/ui/ConfirmModal.svelte'
  import PolicyChips from '../policies/PolicyChips.svelte'
  import { budgetRows, hasPeriodBudget, hasQuotaOrBudget } from './keyBudget'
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
    /** Opens the Policies page (from the edit dialog's guidance). */
    onOpenPolicies?: () => void
  }

  let { apiKeys = [], onRefresh, onCreate, onOpenPolicies }: Props = $props()

  let shownKeyIds = $state<Set<string>>(new Set())
  // Which cards are open. Empty by default: a list of keys is read as names and
  // status, and the secret, policy and usage are detail for the key being
  // worked on. An operator opening one key does not open the other eleven.
  let expandedIds = $state<Set<string>>(new Set())
  let copiedId = $state<string | null>(null)
  let editKey = $state<APIKey | null>(null)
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
        const haystack = `${k.name || ''} ${k.keyDisplay || ''} ${k.policyName || ''}`.toLowerCase()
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
  // The policies behind the keys, fetched once the first card expands: the
  // list payload names each key's policy, and the expanded detail reads the
  // limits off the policy itself rather than mirroring them per key.
  let policiesCache = $state<Policy[] | null>(null)
  let policiesLoading = $state(false)

  async function loadPolicies(): Promise<void> {
    if (policiesCache !== null || policiesLoading) return
    policiesLoading = true
    try {
      const res = await api.getPolicies().catch(() => null)
      policiesCache = Array.isArray(res) ? res : []
    } finally {
      policiesLoading = false
    }
  }

  function policyFor(k: APIKey): Policy | null {
    return policiesCache?.find((pol) => pol.id === k.policyId) ?? null
  }

  // Period-budget spend per key, fetched when its card expands — and only
  // when its policy actually carries a period ceiling, so expanding an
  // unrestricted key costs no request. A refetch keeps the previous read on
  // screen until the new one lands; a failure is kept beside the card so it
  // can say so instead of rendering a confident zero.
  let budgetById = $state<Record<string, ApiKeyBudget>>({})
  let budgetErrorById = $state<Record<string, string>>({})

  async function loadBudget(id: string): Promise<void> {
    try {
      const budget = await api.getApiKeyBudget(id)
      budgetById = { ...budgetById, [id]: budget }
      if (budgetErrorById[id]) {
        const next = { ...budgetErrorById }
        delete next[id]
        budgetErrorById = next
      }
    } catch (err) {
      budgetErrorById = {
        ...budgetErrorById,
        [id]: err instanceof Error ? err.message : String(err),
      }
    }
  }

  // Expanding loads the policies first (the ceilings live there), then the
  // spend read for keys whose policy has a period budget to spend against.
  async function onExpand(k: APIKey): Promise<void> {
    await loadPolicies()
    if (hasPeriodBudget(policyFor(k))) void loadBudget(k.id)
  }

  function toggleExpanded(id: string) {
    const next = new Set(expandedIds)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    expandedIds = next
  }

  // One toggle shared by the name area and the chevron. The set is read
  // BEFORE toggling: `expanded` compiles to a lazily-evaluated derived, so a
  // read after the mutation returns the post-toggle value and the detail
  // load never fires on expand (found by e2e apiKeyBudgetRename).
  function toggleKeyDetail(k: APIKey) {
    const willExpand = !expandedIds.has(k.id)
    toggleExpanded(k.id)
    if (willExpand) void onExpand(k)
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

  // The expanded detail's spec rows: what the key's policy allows, read off
  // the policy so the card can never disagree with the Policies page.
  function policyRows(k: APIKey): { caption: string; value: string; tone: 'info' | 'danger' }[] {
    const rows: { caption: string; value: string; tone: 'info' | 'danger' }[] = []
    const policy = policyFor(k)
    rows.push({ caption: 'Policy', value: k.policyName || policy?.name || '—', tone: 'info' })
    if (!policy) {
      rows.push({
        caption: 'Limits',
        value: policiesLoading || policiesCache === null ? 'Loading…' : 'Policy not found',
        tone: 'info',
      })
    } else {
      const rate: string[] = []
      if (policy.rateLimitRpm > 0) rate.push(`${policy.rateLimitRpm}/min`)
      if (policy.rateLimitRph > 0) rate.push(`${policy.rateLimitRph.toLocaleString()}/hour`)
      if (policy.rateLimitRpd > 0) rate.push(`${policy.rateLimitRpd.toLocaleString()}/day`)
      if (policy.rateLimitTpm > 0) rate.push(`${compactTokens(policy.rateLimitTpm)} tok/min`)
      if (policy.rateLimitConcurrency > 0) rate.push(`${policy.rateLimitConcurrency} conc`)
      rows.push({ caption: 'Rate limit', value: rate.length > 0 ? rate.join(' · ') : 'Unlimited', tone: 'info' })
      if (policy.limitMicros > 0 || policy.limitTokens > 0) {
        const budget: string[] = []
        if (policy.limitMicros > 0) budget.push(`$${(policy.limitMicros / 1_000_000).toLocaleString()}`)
        if (policy.limitTokens > 0) budget.push(`${compactTokens(policy.limitTokens)} tok`)
        rows.push({
          caption: `Budget (${policy.budgetPeriod})`,
          value: budget.join(' · ') + (policy.hardCutoff ? ' · hard cutoff' : ''),
          tone: 'info',
        })
      }
      if (policy.contextLimit > 0) {
        rows.push({ caption: 'Context limit', value: `${compactTokens(policy.contextLimit)} ctx`, tone: 'info' })
      }
      const patterns = policy.modelAccess ?? []
      rows.push({
        caption: 'Model access',
        value: patterns.length === 0 ? 'All models' : `${patterns.length} pattern${patterns.length === 1 ? '' : 's'}`,
        tone: 'info',
      })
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

  // In-app confirm, the same one the rest of the dashboard uses: a native
  // window.confirm blocks the page and cannot be styled. One promise at a
  // time, settled by the modal's buttons; an overlapping ask settles the
  // previous one as cancelled.
  let pendingConfirm = $state<{
    title: string
    message: string
    confirmText: string
    resolve: (ok: boolean) => void
  } | null>(null)

  function askConfirm(message: string, opts: { title: string; confirmText: string }): Promise<boolean> {
    pendingConfirm?.resolve(false)
    return new Promise((resolve) => {
      pendingConfirm = { ...opts, message, resolve }
    })
  }

  function settleConfirm(ok: boolean) {
    const pending = pendingConfirm
    pendingConfirm = null
    pending?.resolve(ok)
  }

  async function handleRotate(k: APIKey) {
    // Rotating invalidates the current secret immediately, so it is confirmed
    // rather than fired from a menu click.
    if (
      !(await askConfirm(
        `Replace the secret for "${keyLabel(k)}"? The current key stops working immediately.`,
        { title: 'Regenerate secret', confirmText: 'Regenerate' },
      ))
    )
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
    if (
      !(await askConfirm(`Permanently delete "${keyLabel(k)}"? This cannot be undone.`, {
        title: 'Delete key',
        confirmText: 'Delete',
      }))
    )
      return
    await runExclusive(k.id, async () => {
      await api.deleteApiKey(k.id)
      onRefresh?.()
    })
  }

  // Reset restamps the lifetime-quota baseline: the key counts from zero
  // against its policy's tokenQuota again, usage history untouched. It does
  // not clear period-budget spend — that rolls on its own window — and the
  // confirm says so, because "reset quota" next to a budget bar otherwise
  // promises both.
  async function handleResetQuota(k: APIKey) {
    if (
      !(await askConfirm(
        `Reset the lifetime quota for "${keyLabel(k)}"? Its token usage counts from zero again. ` +
          'Usage history is kept, and any per-period budget spend is unchanged.',
        { title: 'Reset quota', confirmText: 'Reset' },
      ))
    )
      return
    return runExclusive(k.id, async () => {
      await api.resetApiKeyQuota(k.id)
      notifications.success(`Quota reset for "${keyLabel(k)}" — lifetime usage counts from zero again.`)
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

  async function batchDelete() {
    const names = selectedIds
      .map((id) => apiKeys.find((k) => k.id === id))
      .filter((k): k is APIKey => Boolean(k))
      .map(keyLabel)
    if (
      !(await askConfirm(`Delete ${names.length} key(s)? ${names.join(', ')}. This cannot be undone.`, {
        title: 'Delete keys',
        confirmText: 'Delete',
      }))
    )
      return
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
        <span class="relative inline-flex items-center">
          <select
            value={sortKey}
            onchange={(e) => (sortKey = e.currentTarget.value as 'newest' | 'name' | 'requests')}
            aria-label="Sort keys"
            class="appearance-none bg-transparent border-0 p-0 pr-5 text-xs font-medium text-text-main focus:outline-none cursor-pointer"
          >
            <option value="newest">Newest</option>
            <option value="name">Name</option>
            <option value="requests">Requests</option>
          </select>
          <span class="material-symbols-outlined pointer-events-none absolute right-0 text-[14px] text-text-muted">expand_more</span>
        </span>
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
        <MenuItem label="Edit key" icon="edit" onSelect={() => (editKey = k)} />
        <MenuItem
          label="Regenerate secret"
          icon="autorenew"
          disabled={busyId !== null}
          onSelect={() => handleRotate(k)}
        />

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
         multi-line cell. KeiRouter keeps policy/access as a single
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
      {@const rows = policyRows(k)}
      <!-- Policy as a spec table, not a cluster of pills: one ruled row per
           fact, caption column then left-aligned value, defaults spelled out
           so the panel is the key's complete info at a glance. -->
      <div>
        {#each rows as row (row.caption)}
          <div
            class="grid grid-cols-[6rem_minmax(0,1fr)] items-baseline gap-2 border-b border-border-subtle px-0.5 py-1 text-[11px] last:border-b-0 lg:grid-cols-[9rem_minmax(0,1fr)]"
          >
            <span class="text-text-subtle">{row.caption}</span>
            <span
              class="break-words text-left font-mono font-medium {row.tone === 'danger'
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
      <!-- A table row, not a sheet line: caption column then value, both
           left-aligned, with a rule under each row. The value used to hug the
           right edge, which put a long date and a short 'All models' at the
           same ragged column. -->
      <div
        class="grid grid-cols-[6rem_minmax(0,1fr)] items-baseline gap-2 border-b border-border-subtle px-0.5 py-1 text-[11px] last:border-b-0 lg:grid-cols-[9rem_minmax(0,1fr)]"
      >
        <span class="text-text-subtle">{caption}</span>
        <span class="break-words text-left font-mono font-medium {danger ? 'text-danger' : 'text-text-main'}">
          {value}
        </span>
      </div>
    {/snippet}
    {#snippet accessCell(k: APIKey)}
      {@const policy = policyFor(k)}
      {@const patterns = policy?.modelAccess ?? []}
      <div class="space-y-1.5">
        {#if !policy}
          <span class="text-text-subtle text-[11px]">{policiesLoading ? 'Loading…' : '—'}</span>
        {:else if patterns.length === 0}
          {@render specRow('Access', 'All models')}
        {:else}
          <div class="flex flex-wrap gap-1 pt-0.5">
            {#each patterns.slice(0, 12) as m (m)}
              <span class="rounded-md border border-border bg-bg px-1.5 py-0.5 font-mono text-[10px] {m.startsWith('!') ? 'text-rose-500' : 'text-text-muted'}">{m}</span>
            {/each}
            {#if patterns.length > 12}
              <span class="px-1 py-0.5 text-[10px] text-text-subtle">+{patterns.length - 12} more</span>
            {/if}
          </div>
        {/if}
      </div>
    {/snippet}
    {#snippet activityCell(k: APIKey)}
      <div>
        {@render specRow('Requests', (k.usedCount ?? 0).toLocaleString())}
        {@render specRow('Lifetime tokens', compactTokens(k.usedTokens ?? 0))}
        {@render specRow('Last used', k.lastUsedAt ? new Date(k.lastUsedAt).toLocaleString() : 'Never')}
        {@render specRow('Created', k.createdAt ? new Date(k.createdAt).toLocaleDateString() : '—')}
        {#if k.machineId}
          {@render specRow('Machine ID', k.machineId)}
        {/if}
      </div>
    {/snippet}
    {#snippet statusCell(k: APIKey)}
      {@const active = isActive(k)}
      <!-- The same chip metrics as the policy badge beside it (border,
           px-2 py-0.5, 11px text) plus a 13px glyph the size of the policy
           icon, so the two badges read as one family. -->
      <span class="inline-flex items-center gap-1 text-[11px] font-medium {active ? 'text-success' : 'text-text-muted'}">
        <span class="material-symbols-outlined text-[13px]" aria-hidden="true">{active ? 'check_circle' : 'pause_circle'}</span>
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
    <!-- Key detail shared by the inline panel (desktop/tablet) and the
         mobile bottom sheet, so the two can never drift. -->
    {#snippet keyDetail(k: APIKey)}
        <!-- The key's full info: its policy's limits, model access and
             activity, each its own labelled section. The limits are the
             policy's, read live, so this panel and the Policies page
             always agree. -->
        <div
          class="grid grid-cols-1 gap-5 rounded-lg border border-border-subtle bg-surface-2/50 p-4 min-[420px]:grid-cols-2"
        >
          <div class="min-w-0">
            <p
              class="mb-2 flex items-center gap-1.5 text-[10px] font-semibold uppercase tracking-wider text-text-subtle"
            >
              <Shield class="h-3.5 w-3.5" />
              Policy limits
            </p>
            {@render policyCell(k)}
            {#if policyFor(k)}
              <div class="mt-2.5">
                <PolicyChips policy={policyFor(k)!} />
              </div>
            {/if}
          </div>
          <div class="min-w-0">
            <p
              class="mb-2 flex items-center gap-1.5 text-[10px] font-semibold uppercase tracking-wider text-text-subtle"
            >
              <Layers class="h-3.5 w-3.5" />
              Model access
            </p>
            {@render accessCell(k)}
            <p
              class="mb-2 mt-5 flex items-center gap-1.5 text-[10px] font-semibold uppercase tracking-wider text-text-subtle"
            >
              <Activity class="h-3.5 w-3.5" />
              Activity
            </p>
            {@render activityCell(k)}
          </div>
        </div>
        {#if hasQuotaOrBudget(policyFor(k))}
          {@const policy = policyFor(k)!}
          {@const budget = budgetById[k.id] ?? null}
          {@const rows = budgetRows(policy, budget, k.usedTokens ?? 0)}
          <!-- Spent against ceiling, for the ceilings this key's policy
               actually sets. Period rows come from the budget read;
               the lifetime row from the list's usedTokens. Reset lives
               here, beside the lifetime bar it restamps, and only when
               there is a lifetime quota to reset. -->
          <div class="space-y-3 rounded-[10px] border border-border-subtle bg-surface-2/50 p-4">
            <div class="flex items-center justify-between gap-2">
              <p
                class="flex items-center gap-1.5 text-[10px] font-semibold uppercase tracking-wider text-text-subtle"
              >
                <Gauge class="h-3.5 w-3.5" />
                Quota &amp; budget
              </p>
              <!-- Beside the heading, not under the last bar: on a phone the
                   block's tail sat below the sheet's fold, so the verb looked
                   absent until the operator scrolled. -->
              {#if policy.tokenQuota > 0}
                <button
                  type="button"
                  disabled={busyId !== null}
                  onclick={() => handleResetQuota(k)}
                  aria-label={`Reset quota for ${keyLabel(k)}`}
                  class="flex min-h-7 items-center gap-1.5 rounded-[10px] border border-border bg-surface px-2.5 py-1 text-[11px] font-semibold text-text-main transition-colors hover:bg-surface-3 disabled:opacity-50 cursor-pointer"
                >
                  <RotateCcw class="w-3.5 h-3.5" />
                  Reset quota
                </button>
              {/if}
            </div>
            {#each rows as row (row.id)}
              <div class="space-y-1">
                <div class="flex items-baseline justify-between gap-3 text-[11px]">
                  <span class="shrink-0 text-text-subtle">{row.label}</span>
                  <span
                    class="text-right font-mono font-medium {row.tone === 'danger'
                      ? 'text-danger'
                      : row.tone === 'warn'
                        ? 'text-warning'
                        : 'text-text-main'}"
                  >
                    {row.value}
                  </span>
                </div>
                <div
                  class="h-1.5 overflow-hidden rounded-[10px] bg-surface-3"
                  role="progressbar"
                  aria-label={`${row.label}: ${row.value}`}
                  aria-valuenow={Math.round(row.pct)}
                  aria-valuemin={0}
                  aria-valuemax={100}
                >
                  <div
                    class="h-full rounded-[10px] {row.tone === 'danger'
                      ? 'bg-danger'
                      : row.tone === 'warn'
                        ? 'bg-warning'
                        : 'bg-brand-500'}"
                    style={`width: ${row.pct}%`}
                  ></div>
                </div>
              </div>
            {/each}
            {#if hasPeriodBudget(policy) && !budget && !budgetErrorById[k.id]}
              <p class="text-[11px] text-text-subtle">Loading budget…</p>
            {/if}
            {#if budgetErrorById[k.id]}
              <p class="flex flex-wrap items-center gap-2 text-[11px] text-rose-600 dark:text-rose-400" role="alert">
                <span>Budget could not be loaded: {budgetErrorById[k.id]}</span>
                <button
                  type="button"
                  onclick={() => loadBudget(k.id)}
                  class="rounded-[10px] border border-border bg-surface px-2.5 py-1 font-semibold text-text-main transition-colors hover:bg-surface-3 cursor-pointer"
                >
                  Retry
                </button>
              </p>
            {/if}
            {#if budget?.note}
              <p class="text-[11px] leading-relaxed text-text-subtle">{budget.note}</p>
            {:else if budget?.status === 'exhausted'}
              <p class="text-[11px] leading-relaxed text-danger">
                {budget.hardCutoff
                  ? 'Period budget exhausted — requests are refused until it resets.'
                  : 'Period budget exhausted — warning only, requests still run.'}
              </p>
            {/if}
            {#if budget && budget.period !== 'total' && budget.resetAt && !budget.resetAt.startsWith('0001-')}
              <p class="text-[11px] text-text-subtle">
                Period resets {new Date(budget.resetAt).toLocaleString()}.
              </p>
            {/if}
          </div>
        {/if}
    {/snippet}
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
              onclick={() => toggleKeyDetail(k)}
              aria-expanded={expanded}
              class="flex min-w-0 flex-1 items-center gap-2 text-left cursor-pointer"
            >
              <span class="min-w-0 flex-1 truncate text-sm font-semibold text-text-main">
                {k.name || 'Client Token'}
              </span>
              {#if k.policyName}
                <span
                  class="hidden min-[420px]:inline-flex max-w-[40%] shrink-0 items-center gap-1 truncate rounded-md border border-border bg-surface-2 px-2 py-0.5 text-[11px] font-medium text-text-muted"
                  title={`Policy: ${k.policyName}`}
                >
                  <span class="material-symbols-outlined text-[13px]" aria-hidden="true">policy</span>
                  <span class="truncate">{k.policyName}</span>
                </span>
              {/if}
              <span
                class="inline-flex shrink-0 items-center rounded-md border px-2 py-0.5 {active
                  ? 'border-success/25 bg-success/10'
                  : 'border-danger/25 bg-danger/10'}"
              >
                {@render statusCell(k)}
              </span>
            </button>
            <!-- The agreed order is policy badge, status badge, menu, chevron.
                 A menu trigger cannot nest inside the expander button, so the
                 row is siblings sharing one toggle; on a phone the chevron is
                 gone (the detail opens as a sheet) and the menu is the only
                 header verb. -->
            <span class="shrink-0">
              {@render keyActions(k)}
            </span>
            <button
              type="button"
              onclick={() => toggleKeyDetail(k)}
              aria-expanded={expanded}
              aria-label={expanded ? 'Collapse key details' : 'Expand key details'}
              class="inline-flex shrink-0 items-center justify-center rounded-xl border border-border bg-surface p-2 text-text-muted shadow-sm transition-colors hover:bg-surface-2 hover:text-text-main cursor-pointer"
            >
              <ChevronDown class="w-4 h-4 transition-transform {expanded ? 'rotate-180' : ''}" />
            </button>
          </div>

          {@render secretCell(k)}

          {#if k.policyName}
            <p class="flex items-center gap-1.5 text-[11px] text-text-muted min-[420px]:hidden">
              <span class="material-symbols-outlined text-[14px]" aria-hidden="true">policy</span>
              <span class="truncate">{k.policyName}</span>
            </p>
          {/if}

          {#if expanded}
            <!-- Desktop and tablet keep the inline panel; on a phone the
                 same detail opens as a bottom sheet instead, because the
                 card has no width to lay its two-column panel out in and it
                 only grew taller. -->
            <div class="hidden flex-col gap-3 md:flex">
              {@render keyDetail(k)}
            </div>
            <div
              class="fixed inset-0 z-[90] flex items-end justify-center bg-black/75 backdrop-blur-sm md:hidden"
              role="presentation"
              onclick={(e) => {
                if (e.target === e.currentTarget) toggleExpanded(k.id)
              }}
            >
              <div
                class="flex max-h-[92dvh] w-full flex-col rounded-t-2xl border border-border bg-surface shadow-2xl"
                role="dialog"
                aria-label={`Details for ${keyLabel(k)}`}
              >
                <div class="flex items-center justify-between gap-3 border-b border-border px-4 py-3">
                  <div class="min-w-0">
                    <p class="truncate text-sm font-bold text-text-main">{keyLabel(k)}</p>
                    <p class="text-[11px] text-text-subtle">Key details</p>
                  </div>
                  <button
                    type="button"
                    onclick={() => toggleExpanded(k.id)}
                    class="shrink-0 rounded-lg p-2 text-text-muted transition hover:bg-surface-2 hover:text-text-main cursor-pointer"
                    aria-label="Close key details"
                  >
                    <X class="w-4 h-4" />
                  </button>
                </div>
                <div class="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto p-4">
                  {@render keyDetail(k)}
                </div>
              </div>
            </div>
          {/if}
        </li>
      {/each}
    </ul>
    {/if}
  {/if}
</Card>

<ConfirmModal
  isOpen={!!pendingConfirm}
  onClose={() => settleConfirm(false)}
  onConfirm={() => settleConfirm(true)}
  title={pendingConfirm?.title ?? 'Confirm'}
  message={pendingConfirm?.message ?? ''}
  confirmText={pendingConfirm?.confirmText ?? 'Confirm'}
/>
{#if editKey}
  <ApiKeyEditModal
    apiKey={editKey}
    onClose={() => (editKey = null)}
    {onOpenPolicies}
    onSaved={() => {
      editKey = null
      onRefresh?.()
    }}
  />
{/if}
