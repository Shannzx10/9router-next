<script lang="ts">
  import type { PromptTemplate } from '../../api/types'
  import Toggle from '../../lib/ui/Toggle.svelte'
  import { draftFromTemplate, type EntryDraft } from './draft'

  // The shared editor for one injection entry: mode, prompt (single) or
  // scripted turns (chat), position, enabled, and an optional display name.
  // Target fields (variant name/backing, model, key) live in the parent.
  let {
    draft = $bindable(),
    templates = [],
    showName = true,
    error = '',
  }: {
    draft: EntryDraft
    templates?: PromptTemplate[]
    showName?: boolean
    error?: string
  } = $props()

  let selectedTemplate = $state('')

  function applyTemplate() {
    const template = templates.find((t) => t.id === selectedTemplate)
    if (!template) return
    draft = draftFromTemplate(template)
    selectedTemplate = ''
  }

  function addTurn() {
    const last = draft.turns[draft.turns.length - 1]
    draft.turns = [
      ...draft.turns,
      { role: last && last.role === 'user' ? 'assistant' : 'user', content: '' },
    ]
  }

  function removeTurn(index: number) {
    draft.turns = draft.turns.filter((_, i) => i !== index)
  }

  const labelCls = 'mb-1 block text-[10px] font-semibold uppercase tracking-wider text-text-subtle'
  const fieldCls =
    'w-full rounded-lg border border-border bg-surface-2 px-2.5 text-xs text-text-main placeholder:text-text-subtle focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500'
  const segmentBtn = (active: boolean) =>
    `h-7 flex-1 cursor-pointer rounded-md px-2 text-[11px] font-medium transition-colors ${
      active ? 'bg-brand-500 text-white' : 'text-text-muted hover:text-text-main'
    }`
</script>

<div class="space-y-3.5">
  {#if templates.length > 0}
    <div class="flex items-end gap-2">
      <div class="min-w-0 flex-1">
        <span class={labelCls}>Start from a template</span>
        <select bind:value={selectedTemplate} class="{fieldCls} h-9 cursor-pointer">
          <option value="">Choose a template…</option>
          {#each templates as template (template.id)}
            <option value={template.id}>{template.name}</option>
          {/each}
        </select>
      </div>
      <button
        type="button"
        onclick={applyTemplate}
        disabled={!selectedTemplate}
        class="h-9 shrink-0 cursor-pointer rounded-lg border border-border px-2.5 text-[11px] font-medium text-text-main transition-colors hover:bg-surface-2 disabled:opacity-50"
      >
        Apply
      </button>
    </div>
  {/if}

  <div>
    <span class={labelCls}>Mode</span>
    <div class="flex gap-0.5 rounded-lg border border-border bg-surface-2 p-0.5">
      <button type="button" class={segmentBtn(draft.mode === 'single')} onclick={() => (draft.mode = 'single')}>
        Single prompt
      </button>
      <button type="button" class={segmentBtn(draft.mode === 'chat')} onclick={() => (draft.mode = 'chat')}>
        Scripted chat
      </button>
    </div>
  </div>

  {#if draft.mode === 'single'}
    <div>
      <span class={labelCls}>System prompt</span>
      <textarea
        bind:value={draft.content}
        rows="9"
        spellcheck="false"
        placeholder="The prompt to attach to matching requests…"
        class="{fieldCls} py-2 font-mono text-[12px] leading-relaxed"
      ></textarea>
    </div>
  {:else}
    <div>
      <span class={labelCls}>
        Scripted turns <span class="normal-case tracking-normal text-text-subtle">— inserted as conversation history after the system message</span>
      </span>
      <div class="space-y-2">
        {#each draft.turns as turn, i (i)}
          <div class="flex items-start gap-2">
            <select bind:value={turn.role} class="{fieldCls} h-9 w-24 shrink-0 cursor-pointer py-0 text-[11px]">
              <option value="user">User</option>
              <option value="assistant">Assistant</option>
            </select>
            <textarea
              bind:value={turn.content}
              rows="2"
              spellcheck="false"
              class="{fieldCls} min-w-0 flex-1 py-2 text-[12px] leading-relaxed"
              placeholder="Turn content…"
            ></textarea>
            <button
              type="button"
              onclick={() => removeTurn(i)}
              disabled={draft.turns.length <= 1}
              class="flex size-9 shrink-0 cursor-pointer items-center justify-center rounded-lg border border-border text-text-muted transition-colors hover:bg-error/10 hover:text-error disabled:opacity-40"
              aria-label="Remove turn"
            >
              <span class="material-symbols-outlined text-[16px] leading-none">delete</span>
            </button>
          </div>
        {/each}
      </div>
      <button
        type="button"
        onclick={addTurn}
        class="mt-2 inline-flex h-7 cursor-pointer items-center gap-1 rounded-md border border-dashed border-border px-2 text-[11px] font-medium text-text-muted transition-colors hover:border-brand-500/30 hover:text-brand-500"
      >
        <span class="material-symbols-outlined text-[14px] leading-none">add</span>
        Add turn
      </button>
    </div>
  {/if}

  {#if error}
    <p class="text-[11px] text-error">{error}</p>
  {/if}

  <div class="flex flex-wrap items-end gap-4">
    <div class="min-w-44 flex-1">
      <span class={labelCls}>Position in the system prompt</span>
      <div class="flex gap-0.5 rounded-lg border border-border bg-surface-2 p-0.5">
        <button
          type="button"
          class={segmentBtn(draft.position === 'prepend')}
          onclick={() => (draft.position = 'prepend')}
        >
          Prepend
        </button>
        <button
          type="button"
          class={segmentBtn(draft.position === 'append')}
          onclick={() => (draft.position = 'append')}
        >
          Append
        </button>
      </div>
    </div>
    <label class="flex items-center gap-2 pb-1.5">
      <Toggle checked={draft.enabled} label="Enabled" size="sm" onChange={(v) => (draft.enabled = v)} />
      <span class="text-[11px] text-text-main">Enabled</span>
    </label>
  </div>

  {#if showName}
    <div>
      <span class={labelCls}>Display name <span class="normal-case tracking-normal text-text-subtle">(optional)</span></span>
      <input
        type="text"
        bind:value={draft.name}
        maxlength="80"
        placeholder="Label shown in lists — never used for matching"
        class="{fieldCls} h-9"
      />
    </div>
  {/if}

  {#if draft.templateName}
    <p class="text-[10px] leading-snug text-text-muted">
      Copied from template <span class="font-medium text-text-main">{draft.templateName}</span> — editing here does not
      change the template.
    </p>
  {/if}
</div>
