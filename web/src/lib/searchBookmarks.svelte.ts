// Search bookmarks (9router-next).
//
// The star in the search palette used to pin a page into the sidebar. It now
// bookmarks the page inside the palette itself: starred pages live on the
// palette's home view (next to Recent) and nowhere else, so the sidebar
// stays exactly as arranged and the star means one thing in one place.
//
// A per-operator preference, so it lives in localStorage like the other
// palette state. Ids are nav entry ids (NAV_ORDER members); unknown ids are
// dropped on load so a removed page never renders as a dead row. Newest
// bookmark first. Pins saved by the old sidebar feature are adopted once, so
// an operator's stars survive the move.

let bookmarks = $state<string[]>([])

const BOOKMARKS_KEY = '9router-search-bookmarks'
const LEGACY_PINNED_KEY = '9router-nav-pinned'

function readStored(key: string): unknown {
  if (typeof localStorage === 'undefined') return undefined
  try {
    const raw = localStorage.getItem(key)
    return raw === null ? undefined : JSON.parse(raw)
  } catch {
    return undefined
  }
}

function normalize(value: unknown, known: readonly string[]): string[] {
  if (!Array.isArray(value)) return []
  const seen = new Set<string>()
  const out: string[] = []
  for (const item of value) {
    if (typeof item !== 'string' || !known.includes(item) || seen.has(item)) continue
    seen.add(item)
    out.push(item)
  }
  return out
}

function write(ids: string[]): void {
  bookmarks = ids
  if (typeof localStorage === 'undefined') return
  try {
    localStorage.setItem(BOOKMARKS_KEY, JSON.stringify(ids))
  } catch {
    // A private-mode browser that refuses the write still gets the bookmark
    // for this session; it just does not survive the reload.
  }
}

/** Reads the stored list once, at boot, against this build's ids. */
export function loadSearchBookmarks(known: readonly string[]): void {
  const stored = readStored(BOOKMARKS_KEY)
  if (stored !== undefined) {
    write(normalize(stored, known))
    return
  }
  // One-time adoption of the old sidebar pins: the operator starred those
  // pages already, and losing them in the move would read as data loss.
  write(normalize(readStored(LEGACY_PINNED_KEY), known))
}

export function isBookmarked(id: string): boolean {
  return bookmarks.includes(id)
}

/** The bookmarked ids, most recently starred first. */
export function bookmarkedIds(): string[] {
  return bookmarks
}

/** Adds or removes one bookmark; returns whether it is bookmarked afterwards. */
export function toggleBookmark(id: string, known: readonly string[]): boolean {
  if (!known.includes(id)) return false
  if (bookmarks.includes(id)) {
    write(bookmarks.filter((b) => b !== id))
    return false
  }
  write([id, ...bookmarks])
  return true
}
