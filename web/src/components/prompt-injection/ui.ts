/** The target kinds the page header can filter to. */
export type KindFilter = 'all' | 'variant' | 'global' | 'model' | 'key' | 'template'

/** A compact pill on an injection row. */
export type Tag = { label: string; tone: 'brand' | 'neutral' | 'info' }

export const tag = (label: string, tone: Tag['tone']): Tag => ({ label, tone })

/** The compact header action shared by every section panel. */
export const actionBtn =
  'inline-flex h-7 shrink-0 items-center gap-1 rounded-md border border-border bg-surface-2 px-2 text-[11px] font-medium text-text-main transition-colors hover:border-brand-500/30 hover:text-brand-500'

/** How long ago an entry was last written, for the row's compact meta line. */
export function updatedLabel(iso: string | null | undefined): string {
  if (!iso) return ''
  const at = Date.parse(iso)
  if (Number.isNaN(at)) return ''
  const diff = Math.max(0, Math.floor((Date.now() - at) / 1000))
  if (diff < 60) return 'edited just now'
  if (diff < 3600) return `edited ${Math.floor(diff / 60)}m ago`
  if (diff < 86400) return `edited ${Math.floor(diff / 3600)}h ago`
  return `edited ${Math.floor(diff / 86400)}d ago`
}
