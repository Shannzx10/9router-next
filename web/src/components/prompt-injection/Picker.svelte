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
    options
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
    <span class="mb-1.5 block text-xs font-medium text-text-muted">{label}</span>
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
    class="w-full rounded-[10px] border border-border bg-surface-2 px-3 py-2 text-sm text-text-main placeholder:text-text-subtle focus:border-brand-500/60 focus:outline-none"
  />
  {#if open && filtered.length > 0}
    <ul
      class="absolute inset-x-0 top-full z-20 mt-1 max-h-56 overflow-auto rounded-[10px] border border-border bg-surface shadow-[var(--shadow-elev)] py-1"
    >
      {#each filtered as option (option)}
        <li>
          <button
            type="button"
            onmousedown={(e) => {
              e.preventDefault()
              pick(option)
            }}
            class="block w-full truncate px-3 py-1.5 text-left text-sm text-text-main hover:bg-surface-2"
          >
            {option}
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</div>
