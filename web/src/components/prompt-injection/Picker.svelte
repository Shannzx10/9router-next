<script lang="ts">
  // A searchable combobox over a fixed option list. Free text stays allowed:
  // the gateway resolves names at request time, so an option the list does
  // not know yet is still a legitimate value to save. The list is driven by
  // the keyboard too — arrows move, Enter picks, Escape closes without taking
  // the surrounding modal with it.
  let {
    value = $bindable(''),
    options = [],
    placeholder = '',
    label = '',
    error = '',
  }: {
    value?: string
    options?: string[]
    placeholder?: string
    label?: string
    error?: string
  } = $props()

  let open = $state(false)
  let active = $state(-1)
  let listEl = $state<HTMLUListElement | null>(null)

  let filtered = $derived(
    [...new Set(options)]
      .filter((o) => !value || o.toLowerCase().includes(value.toLowerCase()))
      .slice(0, 60)
  )

  // Keep the highlighted option inside the list as the filter narrows.
  $effect(() => {
    if (active >= filtered.length) active = filtered.length - 1
  })

  // Arrow keys can walk past the visible window; keep the live option in view.
  $effect(() => {
    if (!open || active < 0) return
    listEl?.querySelector<HTMLElement>(`[data-idx="${active}"]`)?.scrollIntoView({ block: 'nearest' })
  })

  function show() {
    open = true
    if (active < 0 && filtered.length > 0) active = 0
  }

  function pick(option: string) {
    value = option
    open = false
    active = -1
  }

  function onkeydown(event: KeyboardEvent) {
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault()
      if (!open) show()
      if (!filtered.length) return
      const step = event.key === 'ArrowDown' ? 1 : -1
      active = (active + step + filtered.length) % filtered.length
      return
    }
    if (event.key === 'Enter') {
      if (open && active >= 0 && filtered[active]) {
        event.preventDefault()
        pick(filtered[active])
      }
      return
    }
    if (event.key === 'Escape') {
      if (!open) return
      event.preventDefault()
      event.stopPropagation()
      open = false
      active = -1
      return
    }
    if (event.key === 'Tab') {
      open = false
      active = -1
    }
  }
</script>

<div class="relative">
  {#if label}
    <span class="mb-1 block text-[10px] font-semibold uppercase tracking-wider text-text-subtle">{label}</span>
  {/if}
  <input
    type="text"
    bind:value
    {placeholder}
    autocomplete="off"
    spellcheck="false"
    role="combobox"
    aria-autocomplete="list"
    aria-expanded={open && filtered.length > 0}
    onfocus={show}
    oninput={() => {
      open = true
      active = 0
    }}
    onblur={() => {
      open = false
      active = -1
    }}
    onkeydown={onkeydown}
    class="h-9 w-full rounded-lg border bg-surface-2 px-2.5 font-mono text-[11px] text-text-main placeholder:text-text-subtle focus:outline-none focus:ring-1 {error
      ? 'border-error focus:border-error focus:ring-error'
      : 'border-border focus:border-brand-500 focus:ring-brand-500'}"
  />
  {#if error}
    <p class="mt-1 text-[10px] text-error">{error}</p>
  {/if}
  {#if open && filtered.length > 0}
    <ul
      bind:this={listEl}
      role="listbox"
      class="absolute inset-x-0 top-full z-20 mt-1 max-h-56 overflow-auto rounded-lg border border-border bg-surface py-1 shadow-[var(--shadow-elev)]"
    >
      {#each filtered as option, i (option)}
        <li role="option" aria-selected={active === i} data-idx={i}>
          <button
            type="button"
            tabindex="-1"
            onmousedown={(e) => {
              e.preventDefault()
              pick(option)
            }}
            class="block w-full truncate px-2.5 py-1.5 text-left font-mono text-[11px] transition-colors {active === i
              ? 'bg-surface-2 text-brand-500'
              : 'text-text-main hover:bg-surface-2'}"
          >
            {option}
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</div>
