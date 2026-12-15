// Parent model tabs for per-key providers (ProviderMeta.PerKeyModels, e.g.
// Hoonify): each API key unlocks one model, so the Connections box groups
// keys under one tab per catalog model, with the Active/Error/Banned
// sub-tabs inside each. This module is the pure grouping logic; the view
// owns rendering and status partitioning.
//
// A connection's model is resolved from, in order:
//   1. providerSpecificData.enabledModels — the operator pin written when
//      the key was added from inside a model tab (also the routing filter,
//      so the tab and the router can never disagree);
//   2. assignedModel (connection or providerSpecificData);
//   3. the connection name matching a catalog model name/id — keys added
//      before model tabs existed were named after their model.
// Anything unresolved lands in the "other" group so no key disappears.

export interface PerKeyModelTab {
  /** Catalog model id, or OTHER_MODEL_TAB for the catch-all. */
  id: string
  name: string
}

export const OTHER_MODEL_TAB = '__other__'

export interface PerKeyConnectionLike {
  name?: string | null
  assignedModel?: string | null
  providerSpecificData?: {
    assignedModel?: string | null
    enabledModels?: unknown
    [key: string]: unknown
  } | null
}

function norm(s: string): string {
  return s.trim().toLowerCase()
}

/** The catalog model a connection belongs to, or null when unknown. */
export function connectionModelId(
  conn: PerKeyConnectionLike,
  models: PerKeyModelTab[],
): string | null {
  const byId = new Map(models.map((m) => [norm(m.id), m.id]))
  const pinned = conn.providerSpecificData?.enabledModels
  if (Array.isArray(pinned)) {
    for (const entry of pinned) {
      if (typeof entry === 'string' && byId.has(norm(entry))) return byId.get(norm(entry))!
    }
  }
  const assigned = conn.assignedModel || conn.providerSpecificData?.assignedModel
  if (assigned && byId.has(norm(assigned))) return byId.get(norm(assigned))!
  const name = norm(conn.name ?? '')
  if (name) {
    for (const m of models) {
      if (name === norm(m.name) || name === norm(m.id) || name.startsWith(norm(m.name) + ' ')) {
        return m.id
      }
    }
  }
  return null
}

export interface PerKeyModelGroup<T> {
  tab: PerKeyModelTab
  connections: T[]
}

/**
 * Groups connections under their model tab, in catalog order. Every catalog
 * model gets a tab even with zero keys (the operator adds keys from inside
 * the tab); the Other tab is appended only when it holds a connection.
 */
export function groupConnectionsByModel<T extends PerKeyConnectionLike>(
  connections: T[],
  models: PerKeyModelTab[],
): PerKeyModelGroup<T>[] {
  const groups = models.map((tab) => ({ tab, connections: [] as T[] }))
  const byId = new Map(groups.map((g) => [g.tab.id, g]))
  const other: PerKeyModelGroup<T> = {
    tab: { id: OTHER_MODEL_TAB, name: 'Other' },
    connections: [],
  }
  for (const conn of connections) {
    const id = connectionModelId(conn, models)
    ;(id ? byId.get(id)! : other).connections.push(conn)
  }
  if (other.connections.length > 0) groups.push(other)
  return groups
}
