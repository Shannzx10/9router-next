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
//
// There is deliberately no "Other" tab: the tabs are exactly the
// provider's catalog models. That only works if every key carries a
// durable assignment, so a connection without a pin is healed server-side
// (POST /api/connections/model-assignment proves the model from the key's
// own /models answer, falling back to the name match, and persists the
// pin) and every edit through the edit dialog writes the pin too. Name
// matching alone breaks on rename — a GLM key renamed "HG 1" vanished
// from its tab that way — so it is only a bridge until the pin lands.
// A connection still unresolved while assignment runs (or after it
// failed) is shown in the first tab rather than hidden: never invisible,
// and the edit dialog's model dropdown is the manual assignment path.

export interface PerKeyModelTab {
  /** Catalog model id. */
  id: string
  name: string
}

export interface PerKeyConnectionLike {
  id?: string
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

/** How a connection's model was resolved; 'name' is the fragile legacy path. */
export type ConnectionModelSource = 'pin' | 'assigned' | 'name'

export interface ConnectionModelResolution {
  modelId: string | null
  source: ConnectionModelSource | null
}

/** The catalog model a connection belongs to, and what proved it. */
export function connectionModelResolution(
  conn: PerKeyConnectionLike,
  models: PerKeyModelTab[],
): ConnectionModelResolution {
  const byId = new Map(models.map((m) => [norm(m.id), m.id]))
  const pinned = conn.providerSpecificData?.enabledModels
  if (Array.isArray(pinned)) {
    for (const entry of pinned) {
      if (typeof entry === 'string' && byId.has(norm(entry))) {
        return { modelId: byId.get(norm(entry))!, source: 'pin' }
      }
    }
  }
  const assigned = conn.assignedModel || conn.providerSpecificData?.assignedModel
  if (assigned && byId.has(norm(assigned))) {
    return { modelId: byId.get(norm(assigned))!, source: 'assigned' }
  }
  const name = norm(conn.name ?? '')
  if (name) {
    for (const m of models) {
      if (name === norm(m.name) || name === norm(m.id) || name.startsWith(norm(m.name) + ' ')) {
        return { modelId: m.id, source: 'name' }
      }
    }
  }
  return { modelId: null, source: null }
}

/** The catalog model a connection belongs to, or null when unknown. */
export function connectionModelId(
  conn: PerKeyConnectionLike,
  models: PerKeyModelTab[],
): string | null {
  return connectionModelResolution(conn, models).modelId
}

/**
 * True when the connection has no durable pin yet — its tab comes from
 * assignedModel, the legacy name match, or nothing — so the provider
 * page should ask the server to prove and persist its model. A pinned
 * connection never needs assignment again, whatever it is renamed to.
 */
export function needsModelAssignment(
  conn: PerKeyConnectionLike,
  models: PerKeyModelTab[],
): boolean {
  return connectionModelResolution(conn, models).source !== 'pin'
}

export interface PerKeyModelGroup<T> {
  tab: PerKeyModelTab
  connections: T[]
}

/**
 * Groups connections under their model tab, in catalog order — exactly
 * one tab per catalog model, even with zero keys (the operator adds keys
 * from inside the tab), and never an extra catch-all. A connection whose
 * model is still unresolved lands in the first tab: visible and
 * reassignable through the edit dialog while server-side assignment
 * proves its real model, instead of disappearing into an Other tab.
 */
export function groupConnectionsByModel<T extends PerKeyConnectionLike>(
  connections: T[],
  models: PerKeyModelTab[],
): PerKeyModelGroup<T>[] {
  const groups = models.map((tab) => ({ tab, connections: [] as T[] }))
  if (groups.length === 0) return groups
  const byId = new Map(groups.map((g) => [g.tab.id, g]))
  for (const conn of connections) {
    const id = connectionModelId(conn, models)
    ;(id ? byId.get(id)! : groups[0]).connections.push(conn)
  }
  return groups
}
