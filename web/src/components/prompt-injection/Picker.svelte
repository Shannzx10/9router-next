<script lang="ts">
  // A searchable combobox over a fixed option list. Free text stays allowed:
  // the gateway resolves names at request time, so an option the list does
  // not know yet is still a legitimate value to save.
  let {
    value = $bindable(''),
    options = [],
    placeholder = '',
    label = '',
  }: {
    value?: string
    options?: string[]
    placeholder?: string
    label?: string
  } = $props()

  let open = $state(false)
  let filtered = $derived(
    [...new Set(options)]
      .filter((o) => !value || o.toLowerCase().includes(value.toLowerCase()))
      .slice(0, 60)
  )

  function pick(option: string) {
    value = option
    open = false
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
    onfocus={() => (open = true)}
    oninput={() => (open = true)}
    onblur={() => (open = false)}
    class="h-9 w-full rounded-lg border border-border bg-surface-2 px-2.5 font-mono text-[11px] text-text-main placeholder:text-text-subtle focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
  />
  {#if open && filtered.length > 0}
    <ul
      class="absolute inset-x-0 top-full z-20 mt-1 max-h-56 overflow-auto rounded-lg border border-border bg-surface py-1 shadow-[var(--shadow-elev)]"
    >
      {#each filtered as option (option)}
        <li>
          <button
            type="button"
            onmousedown={(e) => {
              e.preventDefault()
              pick(option)
            }}
            class="block w-full truncate px-2.5 py-1.5 text-left font-mono text-[11px] text-text-main transition-colors hover:bg-surface-2"
          >
            {option}
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</div>
