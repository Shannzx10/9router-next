# Search palette: bookmarks and recents instead of sidebar pins

The star on a page result in the search palette no longer pins the page into
the sidebar. It bookmarks the page inside the palette itself
(`lib/searchBookmarks.svelte.ts`, localStorage `9router-search-bookmarks`),
and pins saved by the old feature are adopted as bookmarks on first load so
nobody's stars are lost.

With no query run, the palette opens on a home view: **Recent** — the last
five pages visited, fed from the app's active tab
(`lib/searchRecents.svelte.ts`) — and **Bookmarks**, up to five, each row
rendered exactly like its search result and removable via its star.

The sidebar's Pinned section, its Settings toggle, the favorites half of
`sidebarPrefs`, and `lib/navFavorites*` are removed: the sidebar draws only
its arranged groups again.
