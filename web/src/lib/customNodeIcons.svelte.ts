import type { ProviderNode } from '../api/types'

/**
 * Operator-chosen logos for custom provider nodes, keyed by node id and by
 * the node's model prefix (model lists address a node by its prefix, cards
 * by its id).
 *
 * ProviderArtwork is the one place every surface draws a provider mark, and
 * most call sites only hold an id — threading the icon through each of them
 * would touch every list in the dashboard. Instead the node endpoints feed
 * this registry whenever nodes are fetched or saved, and ProviderArtwork
 * consults it before the shipped artwork. The state is reactive ($state),
 * so an icon saved in the edit dialog reaches cards already on screen.
 */
let icons = $state<Record<string, string>>({})

/** Replace the registry from a full node list (GET /api/provider-nodes). */
export function registerCustomNodeIcons(nodes: ProviderNode[]): void {
  const next: Record<string, string> = {}
  for (const node of nodes) {
    if (!node.icon) continue
    next[node.id] = node.icon
    if (node.prefix) next[node.prefix] = node.icon
  }
  icons = next
}

/** Record one node's icon after a create/update answers. */
export function registerCustomNodeIcon(node: ProviderNode): void {
  const next = { ...icons }
  if (node.icon) {
    next[node.id] = node.icon
    if (node.prefix) next[node.prefix] = node.icon
  } else {
    delete next[node.id]
    if (node.prefix) delete next[node.prefix]
  }
  icons = next
}

/** The custom icon for a provider id/prefix, or undefined when unset. */
export function customNodeIcon(id?: string | null): string | undefined {
  if (!id) return undefined
  return icons[id.trim()]
}
