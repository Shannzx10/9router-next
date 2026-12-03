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
  }: {
    draft: EntryDraft
    templates?: PromptTemplate[]
    showName?: boolean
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

  const segmentBtn = (active: boolean) =>
    `flex-1 rounded-[8px] px-3 py-1.5 text-sm transition-colors cursor-pointer ${
      active ? 'bg-brand-500 text-white' : 'text-text-muted hover:text-text-main'
    }`
</script>

<div class="space-y-4">
  {#if templates.length > 0}
    <div class="flex items-end gap-2">
      <div class="flex-1">
        <span class="mb-1.5 block text-xs font-medium text-text-muted">Start from a template</span>
        <select
          bind:value={selectedTemplate}
          class="w-full rounded-[10px] border border-border bg-surface-2 px-3 py-2 text-sm text-text-main focus:border-brand-500/60 focus:outline-none"
        >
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
        class="rounded-[10px] border border-border px-3 py-2 text-sm text-text-main hover:bg-surface-2 disabled:opacity-50 cursor-pointer"
      >
        Apply
      </button>
    </div>
  {/if}

  <div>
    <span class="mb-1.5 block text-xs font-medium text-text-muted">Mode</span>
    <div class="flex gap-1 rounded-[10px] border border-border bg-surface-2 p-1">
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
      <span class="mb-1.5 block text-xs font-medium text-text-muted">System prompt</span>
      <textarea
        bind:value={draft.content}
        rows="9"
        spellcheck="false"
        placeholder="The prompt to attach to matching requests…"
        class="w-full rounded-[10px] border border-border bg-surface-2 px-3 py-2 font-mono text-[13px] leading-relaxed text-text-main placeholder:text-text-subtle focus:border-brand-500/60 focus:outline-none"
      ></textarea>
    </div>
  {:else}
    <div>
      <span class="mb-1.5 block text-xs font-medium text-text-muted">
        Scripted turns — inserted as conversation history after the system message
      </span>
      <div class="space-y-2">
        {#each draft.turns as turn, i (i)}
          <div class="flex items-start gap-2">
            <select
              bind:value={turn.role}
              class="w-28 shrink-0 rounded-[10px] border border-border bg-surface-2 px-2 py-2 text-sm text-text-main focus:border-brand-500/60 focus:outline-none"
            >
              <option value="user">User</option>
              <option value="assistant">Assistant</option>
            </select>
            <textarea
              bind:value={turn.content}
              rows="2"
              spellcheck="false"
              class="flex-1 rounded-[10px] border border-border bg-surface-2 px-3 py-2 text-sm text-text-main placeholder:text-text-subtle focus:border-brand-500/60 focus:outline-none"
              placeholder="Turn content…"
            ></textarea>
            <button
              type="button"
              onclick={() => removeTurn(i)}
              disabled={draft.turns.length <= 1}
              class="shrink-0 rounded-[10px] border border-border px-2 py-2 text-text-muted hover:text-text-main disabled:opacity-40 cursor-pointer"
              aria-label="Remove turn"
            >
              <span class="material-symbols-outlined text-[18px] leading-none">delete</span>
            </button>
          </div>
        {/each}
      </div>
      <button
        type="button"
        onclick={addTurn}
        class="mt-2 rounded-[10px] border border-border px-3 py-1.5 text-sm text-text-main hover:bg-surface-2 cursor-pointer"
      >
        Add turn
      </button>
    </div>
  {/if}

  <div class="flex flex-wrap items-end gap-4">
    <div class="min-w-44 flex-1">
      <span class="mb-1.5 block text-xs font-medium text-text-muted">Position in the system prompt</span>
      <div class="flex gap-1 rounded-[10px] border border-border bg-surface-2 p-1">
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
    <label class="flex items-center gap-2 pb-1">
      <Toggle checked={draft.enabled} label="Enabled" onChange={(v) => (draft.enabled = v)} />
      <span class="text-sm text-text-main">Enabled</span>
    </label>
  </div>

  {#if showName}
    <div>
      <span class="mb-1.5 block text-xs font-medium text-text-muted">Display name (optional)</span>
      <input
        type="text"
        bind:value={draft.name}
        maxlength="80"
        placeholder="Label shown in lists — never used for matching"
        class="w-full rounded-[10px] border border-border bg-surface-2 px-3 py-2 text-sm text-text-main placeholder:text-text-subtle focus:border-brand-500/60 focus:outline-none"
      />
    </div>
  {/if}

  {#if draft.templateName}
    <p class="text-xs text-text-muted">
      Copied from template <span class="font-medium text-text-main">{draft.templateName}</span> — editing here does not
      change the template.
    </p>
  {/if}
</div>
