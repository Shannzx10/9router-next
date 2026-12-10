import type { ProviderConnection } from '../../api/client'
import { getModelsByProviderId } from '../../lib/models'
import type { ProviderCatalogItem } from '../../lib/providers'
import { getMediaProviderStats } from './mediaTypes'

/**
 * Status buckets offered above a media provider grid.
 *
 * The ids are the states `getMediaProviderStats` reports, plus `setup` (a
 * provider with no connection and no built-in no-auth route — the one an
 * operator still has to configure).
 */
export type MediaStatusFilter = 'all' | 'connected' | 'error' | 'disabled' | 'ready' | 'setup'

export const MEDIA_STATUS_FILTERS: ReadonlyArray<{ id: MediaStatusFilter; label: string }> = [
  { id: 'all', label: 'All' },
  { id: 'connected', label: 'Connected' },
  { id: 'error', label: 'Error' },
  { id: 'disabled', label: 'Disabled' },
  { id: 'ready', label: 'Ready' },
  { id: 'setup', label: 'Setup' },
]

/**
 * Model ids are part of what an operator searches for: the placeholder says
 * "Search providers…" but the reason someone types into it is usually a model
 * they remember the name of. Built once per provider per session — the catalog
 * and the built-in model table are static for the life of the page.
 */
const modelHaystack = new Map<string, string>()

function modelsFor(providerId: string): string {
  const cached = modelHaystack.get(providerId)
  if (cached !== undefined) return cached
  // Bounded by the catalog (~165 providers), and only filled for providers the
  // operator actually searched past, so this cannot grow without limit.
  const text = getModelsByProviderId(providerId)
    .map((m) => `${m.id} ${m.name ?? ''}`)
    .join(' ')
    .toLowerCase()
  modelHaystack.set(providerId, text)
  return text
}

/** True when the provider matches a free-text query. Empty query matches all. */
export function matchesMediaQuery(
  provider: ProviderCatalogItem,
  needle: string,
  includeModels = true
): boolean {
  if (!needle) return true
  const base = [provider.name, provider.id, provider.alias ?? '', ...(provider.serviceKinds ?? [])]
    .join(' ')
    .toLowerCase()
  if (base.includes(needle)) return true
  return includeModels ? modelsFor(provider.id).includes(needle) : false
}

/** True when the provider's connection state falls in the selected bucket.
 *
 * `kind` scopes the answer to the service the page is showing, so a provider
 * switched off for Text-to-Image does not appear under Connected there while it
 * still serves TTS.
 */
export function matchesMediaStatus(
  provider: ProviderCatalogItem,
  connections: ProviderConnection[],
  filter: MediaStatusFilter,
  kind?: string
): boolean {
  if (filter === 'all') return true
  const stats = getMediaProviderStats(connections, provider.id, !!provider.noAuth, kind)
  if (filter === 'connected') return stats.status === 'connected'
  if (filter === 'error') return stats.status === 'error'
  if (filter === 'disabled') return stats.status === 'disabled'
  if (filter === 'ready') return stats.status === 'ready'
  return stats.status === 'none'
}
