import type { ProviderConnection } from '../../api/client'

export type MediaKind = 'embedding' | 'image' | 'tts' | 'stt' | 'video' | 'systemone' | 'webSearch' | 'webFetch'

export interface MediaKindInfo {
  kind: MediaKind
  title: string
  singular: string
  description: string
  emptyMessage: string
  /** Material Symbols glyph for the page head. */
  icon: string
}

export const MEDIA_KIND_INFO: Record<MediaKind, MediaKindInfo> = {
  embedding: {
    kind: 'embedding',
    title: 'Embedding Models & Providers',
    singular: 'Embedding',
    description: 'High-dimensional vector embedding models for semantic search and retrieval.',
    emptyMessage: 'No embedding providers found.',
    icon: 'data_array',
  },
  image: {
    kind: 'image',
    title: 'Text to Image Models & Providers',
    singular: 'Text to Image',
    description: 'Diffusion and generative image creation models and image generation endpoints.',
    emptyMessage: 'No text-to-image providers found.',
    icon: 'brush',
  },
  tts: {
    kind: 'tts',
    title: 'Text To Speech Models & Providers',
    singular: 'Text To Speech',
    description: 'Neural voice synthesis, audio generation, and speech rendering endpoints.',
    emptyMessage: 'No text-to-speech providers found.',
    icon: 'record_voice_over',
  },
  stt: {
    kind: 'stt',
    title: 'Speech To Text Models & Providers',
    singular: 'Speech To Text',
    description: 'Speech recognition, audio transcription, and multilingual captioning endpoints.',
    emptyMessage: 'No speech-to-text providers found.',
    icon: 'mic',
  },
  video: {
    kind: 'video',
    title: 'Video Generation Models & Providers',
    singular: 'Video',
    description: 'Text-to-video generation, video extension, and motion synthesis models.',
    emptyMessage: 'No video generation providers found.',
    icon: 'movie',
  },
  systemone: {
    kind: 'systemone',
    title: 'System One Models & Providers',
    singular: 'System One',
    description: 'Structured state evaluation models with yes/no question answering.',
    emptyMessage: 'No System One providers found.',
    icon: 'psychology',
  },
  webSearch: {
    kind: 'webSearch',
    title: 'Web Search Providers',
    singular: 'Web Search',
    description: 'Web search APIs and live search endpoints.',
    emptyMessage: 'No web search providers found.',
    icon: 'travel_explore',
  },
  webFetch: {
    kind: 'webFetch',
    title: 'Web Fetch Providers',
    singular: 'Web Fetch',
    description: 'URL content extraction, scraper, and web reader endpoints.',
    emptyMessage: 'No web fetch providers found.',
    icon: 'public',
  },
}

export interface MediaProviderStats {
  total: number
  active: number
  errorCount: number
  status: 'connected' | 'ready' | 'error' | 'none' | 'disabled'
  connections: ProviderConnection[]
}

/**
 * Kinds a connection has been switched off for.
 *
 * The detail panel writes `providerSpecificData.disabledKinds`, with the legacy
 * top-level `disabledKinds` kept as a fallback for rows written before it moved.
 * `'media'` is the whole-media kill switch.
 */
export function disabledKindsOf(conn: ProviderConnection): string[] {
  const psd = (conn.providerSpecificData || {}) as Record<string, any>
  const raw = Array.isArray(psd.disabledKinds)
    ? psd.disabledKinds
    : Array.isArray(conn.disabledKinds)
      ? conn.disabledKinds
      : []
  return raw.filter((k): k is string => typeof k === 'string')
}

/**
 * True when a connection may serve `kind`: globally active and not switched off
 * for this kind (or for media as a whole).
 *
 * Both the index card switch and the detail panel switch answer this, so the two
 * surfaces cannot disagree about what "on" means — the earlier provider-wide
 * switch on the card also silenced chat for the same account.
 */
export function isConnectionKindEnabled(conn: ProviderConnection, kind: string): boolean {
  if (conn.isActive !== 1) return false
  if (conn.mediaEnabled === false || conn.isMediaActive === false) return false
  const psd = (conn.providerSpecificData || {}) as Record<string, any>
  if (psd.mediaEnabled === false || psd.isMediaActive === false) return false
  const disabled = disabledKindsOf(conn)
  return !disabled.includes(kind) && !disabled.includes('media')
}

/**
 * Stats for one provider, optionally scoped to one kind.
 *
 * With `kind`, a connection that is switched off for that kind is not counted
 * as active, so the card's badge, the status filter and the switch all describe
 * the same thing the operator is looking at. Without it, only the global
 * `isActive` flag is considered.
 */
export function getMediaProviderStats(
  connections: ProviderConnection[],
  providerId: string,
  noAuth?: boolean,
  kind?: string
): MediaProviderStats {
  const list = connections.filter((c) => c.provider === providerId)
  const enabled = (c: ProviderConnection) => (kind ? isConnectionKindEnabled(c, kind) : c.isActive === 1)
  const activeList = list.filter(enabled)
  const errorList = list.filter((c) => c.testStatus === 'error' || (c.testStatus !== 'active' && c.testStatus !== 'passed' && Boolean(c.lastError)))
  const allDisabled = list.length > 0 && activeList.length === 0

  let status: 'connected' | 'ready' | 'error' | 'none' | 'disabled' = 'none'
  if (errorList.length > 0) {
    status = 'error'
  } else if (allDisabled) {
    status = 'disabled'
  } else if (activeList.length > 0) {
    status = 'connected'
  } else if (noAuth) {
    status = 'ready'
  } else {
    status = 'none'
  }

  return {
    total: list.length,
    active: activeList.length,
    errorCount: errorList.length,
    status,
    connections: list,
  }
}

/**
 * Next `disabledKinds` value for switching one kind on or off, leaving every
 * other kind (including the whole-media flag) untouched. Returns the array to
 * persist on `providerSpecificData.disabledKinds`.
 */
export function toggleKindDisabled(
  conn: ProviderConnection,
  kind: string,
  enable: boolean
): string[] {
  const current = disabledKindsOf(conn)
  if (enable) return current.filter((k) => k !== kind)
  return Array.from(new Set([...current, kind]))
}
