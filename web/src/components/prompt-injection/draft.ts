import type {
  PromptInjectionEntry,
  PromptInjectionEntryInput,
  PromptInjectionTurn,
  PromptTemplate,
} from '../../api/types'

/**
 * The editable form state for one injection entry. Mirrors
 * PromptInjectionEntry, except the display name is a plain string (empty =
 * unset) so inputs can bind to it directly.
 */
export interface EntryDraft {
  mode: 'single' | 'chat'
  content: string
  turns: PromptInjectionTurn[]
  position: 'prepend' | 'append'
  enabled: boolean
  name: string
  templateName: string | null
}

export function emptyDraft(): EntryDraft {
  return {
    mode: 'single',
    content: '',
    turns: [{ role: 'user', content: '' }],
    position: 'append',
    enabled: true,
    name: '',
    templateName: null,
  }
}

export function draftFromEntry(entry: PromptInjectionEntry): EntryDraft {
  return {
    mode: entry.mode,
    content: entry.content ?? '',
    turns:
      entry.turns && entry.turns.length
        ? entry.turns.map((t) => ({ role: t.role, content: t.content }))
        : [{ role: 'user', content: '' }],
    position: entry.position ?? 'append',
    enabled: entry.enabled !== false,
    name: entry.name ?? '',
    templateName: entry.templateName ?? null,
  }
}

export function draftFromTemplate(template: PromptTemplate): EntryDraft {
  const draft = draftFromEntry(template)
  // Applying a template copies its content (snapshot semantics) and stamps
  // the copy with the template's name as provenance.
  draft.templateName = template.name
  draft.name = ''
  return draft
}

/** Convert a draft to the save payload. Templates carry their name outside
 * the entry fields, so callers saving a template pass includeName: false. */
export function draftToInput(draft: EntryDraft, includeName = true): PromptInjectionEntryInput {
  const base: PromptInjectionEntryInput = {
    mode: draft.mode,
    position: draft.position,
    enabled: draft.enabled,
    templateName: draft.templateName,
  }
  if (includeName) base.name = draft.name.trim() ? draft.name.trim() : null
  if (draft.mode === 'chat') {
    base.turns = draft.turns
      .filter((t) => t.content.trim())
      .map((t) => ({ role: t.role, content: t.content }))
  } else {
    base.content = draft.content
  }
  return base
}

/** Convert a stored entry back to a save payload (used by the list-row
 * enable/disable toggle, which re-saves the entry with one field flipped). */
export function entryToInput(entry: PromptInjectionEntry): PromptInjectionEntryInput {
  return draftToInput(draftFromEntry(entry))
}

/** One-line summary of an entry for list rows. */
export function entryPreview(entry: PromptInjectionEntry): string {
  if (entry.mode === 'chat') {
    const n = entry.turns?.length ?? 0
    return `${n} scripted turn${n === 1 ? '' : 's'}`
  }
  const text = (entry.content ?? '').replace(/\s+/g, ' ').trim()
  return text.length > 110 ? `${text.slice(0, 110)}…` : text
}
