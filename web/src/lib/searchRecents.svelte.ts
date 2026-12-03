// Recent pages for the search palette's home view (9router-next).
//
// Every navigation moves the page to the front of this list, so opening
// search with an empty query answers "where was I" before the operator
// types anything. Capped at five — the home view shows at most five, and a
// longer memory would only push the bookmarks down. Stored in localStorage;
// ids are nav entry ids, validated against the known list on the way in and
// on load.

export const MAX_RECENT_PAGES = 5

let recents = $state<string[]>([])

const RECENTS_KEY = '9router-search-recents'

function persist(): void {
  if (typeof localStorage === 'undefined') return
  try {
    localStorage.setItem(RECENTS_KEY, JSON.stringify(recents))
  } catch {
    // Session-only recents still work; they just do not survive a reload.
  }
}

/** Reads the stored list once, at boot, against this build's ids. */
export function loadSearchRecents(known: readonly string[]): void {
  if (typeof localStorage === 'undefined') return
  try {
    const raw = JSON.parse(localStorage.getItem(RECENTS_KEY) ?? '[]')
    if (Array.isArray(raw)) {
      recents = raw
        .filter((id): id is string => typeof id === 'string' && known.includes(id))
        .slice(0, MAX_RECENT_PAGES)
    }
  } catch {
    recents = []
  }
}

/** Moves a page to the front of the recent list. Non-nav routes are ignored. */
export function recordRecentPage(id: string, known: readonly string[]): void {
  if (!known.includes(id)) return
  if (recents[0] === id) return
  recents = [id, ...recents.filter((r) => r !== id)].slice(0, MAX_RECENT_PAGES)
  persist()
}

/** The recent page ids, most recent first. */
export function recentPageIds(): string[] {
  return recents
}
