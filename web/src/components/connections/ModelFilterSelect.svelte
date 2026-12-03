<script lang="ts">
  import type { ModelListFilter, SortMode } from './modelListFilter'

  interface Props {
    filter: ModelListFilter
    onChange: (next: ModelListFilter) => void
    /**
     * Capabilities at least one visible row actually has. A cap whose
     * capability no row carries is hidden: on a compatible node whose
     * imported models declare no flags, "Vision" would filter everything
     * out and read as a bug rather than as "none of these have it".
     * Undefined means "not computed yet" — show everything until the
     * caller knows.
     */
    availableCaps?: { thinking: boolean; vision: boolean; search: boolean; free: boolean; jailbreak: boolean }
  }

  let { filter, onChange, availableCaps }: Props = $props()

  // Every order is offered. The earlier build hid the latency orders until
  // something had been probed, which meant the control changed shape between
  // visits — an operator who had not tested yet could not discover the option
  // existed. The register-date orders are always meaningful on a compatible
  // node (every row there was added by someone) and harmless elsewhere.
  const SORT_LABELS: Record<SortMode, string> = {
    registry: 'Registry order',
    'added-desc': 'Register date — newest',
    'added-asc': 'Register date — oldest',
    az: 'A–Z',
    za: 'Z–A',
    'latency-asc': 'Latency — fastest',
    'latency-desc': 'Latency — slowest',
  }

  const CAP_DEFS = [
    { key: 'thinking', label: 'Thinking', title: 'Models that accept a reasoning level' },
    { key: 'vision', label: 'Vision', title: 'Models that accept image input' },
    { key: 'search', label: 'Web search', title: 'Models with live web search' },
    { key: 'free', label: 'Free tier', title: 'Models on the provider free tier' },
    { key: 'jailbreak', label: 'Jailbreak', title: 'Uncensored / unrestricted models' },
  ] as const

  type CapKey = (typeof CAP_DEFS)[number]['key']

  let capOptions = $derived(
    CAP_DEFS.filter((cap) => !availableCaps || availableCaps[cap.key]).map((cap) => ({
      ...cap,
      on: filter.caps[cap.key],
    })),
  )

  function handleSelect(event: Event) {
    const select = event.target as HTMLSelectElement
    const value = select.value
    if (value.startsWith('cap:')) {
      const key = value.slice(4) as CapKey
      onChange({ ...filter, caps: { ...filter.caps, [key]: !filter.caps[key] } })
      // A cap pick is a toggle, not a new face value: the select's face
      // always shows the current sort order, so put it back.
      select.value = filter.sort
      return
    }
    onChange({ ...filter, sort: value as SortMode })
  }
</script>

<!--
  One dropdown for the whole model filter: the sort orders on top, the
  capability toggles below in their own group. This used to be two chip
  rows (Caps and Status) plus a separate sort select scattered under the
  search field; the operator asked for the status filters gone entirely
  and the caps folded into this dropdown, which now sits at the right of
  the Filters header. A cap that is on carries a check in its label;
  picking it again switches it off.
-->
<select
  aria-label="Sort and filter models"
  value={filter.sort}
  onchange={handleSelect}
  class="cursor-pointer rounded-md border border-border bg-background px-1.5 py-0.5 text-[11px] text-text-main focus:border-primary focus:outline-none"
>
  <optgroup label="Sort">
    {#each Object.entries(SORT_LABELS) as [mode, label] (mode)}
      <option value={mode}>{label}</option>
    {/each}
  </optgroup>
  {#if capOptions.length > 0}
    <optgroup label="Caps">
      {#each capOptions as cap (cap.key)}
        <option value={`cap:${cap.key}`} title={cap.title}>{cap.on ? '✓ ' : ''}{cap.label}</option>
      {/each}
    </optgroup>
  {/if}
</select>
