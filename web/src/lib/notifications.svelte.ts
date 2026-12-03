/**
 * Header notifications (9router-next).
 *
 * Warnings used to render as banners inside the page that raised them — the
 * endpoint page carried three amber strips above its content. They now live
 * here instead: any view can publish notifications under its own owner key,
 * and the TopBar bell shows them with a count badge and a dropdown panel.
 * Publishing is reactive (an $effect in the owning view re-syncs whenever the
 * underlying condition changes) and the owner clears its slice on unmount,
 * so a notification exists exactly while its condition does.
 */

export interface AppNotification {
  id: string
  severity: 'warning' | 'danger' | 'info'
  title: string
  message: string
  actionLabel?: string
  onAction?: () => void
  /** Dismiss hides the item until it is published again under a new id. */
  dismissible?: boolean
}

// SvelteMap/SvelteSet, not plain Map/Set inside $state: the $state proxy
// cannot intercept Map.set/delete, so mutations never notified subscribers
// and the bell's $derived stayed at its first (empty) value forever — the
// store filled up while the badge read 0. The reactivity-aware collections
// track iteration and membership, which is exactly what
// visibleNotifications() reads.
import { SvelteMap, SvelteSet } from 'svelte/reactivity'

const byOwner = new SvelteMap<string, AppNotification[]>()
const dismissed = new SvelteSet<string>()

export function syncNotifications(owner: string, items: AppNotification[]): void {
  if (items.length === 0) byOwner.delete(owner)
  else byOwner.set(owner, items)
}

export function clearNotifications(owner: string): void {
  byOwner.delete(owner)
}

export function dismissNotification(id: string): void {
  dismissed.add(id)
}

/** Every published notification the operator has not dismissed. */
export function visibleNotifications(): AppNotification[] {
  return [...byOwner.values()].flat().filter((n) => !dismissed.has(n.id))
}
