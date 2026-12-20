/** One model row as /v1/models publishes it. */
export interface OfferedModel {
  id: string
  owned_by: string
}

/** One line of the visibility page. */
export interface VisibilityRow {
  provider: string
  modelId: string
  /** The id as /v1/models publishes it (absent for a hidden-only row). */
  publishedId: string | null
  hidden: boolean
  offered: boolean
}

/**
 * The bare model id behind a published id: `ds/deepseek-chat` →
 * `deepseek-chat`, `inferway/qwen/qwen4-35b` → `qwen/qwen4-35b`. Only the
 * provider prefix is stripped; a model's own vendor namespace stays.
 */
export function bareModelId(publishedId: string): string {
  const slash = publishedId.indexOf('/')
  return slash === -1 ? publishedId : publishedId.slice(slash + 1)
}

/**
 * Rows for the page: what /v1/models offers now, plus anything hidden that is
 * no longer offered (so it can be un-hidden again). Combo entries are skipped:
 * the visibility scope is per provider model, and a combo is not one.
 */
export function buildVisibilityRows(
  offered: OfferedModel[],
  hidden: Record<string, string[]>,
): VisibilityRow[] {
  const rows: VisibilityRow[] = []
  const seen = new Set<string>()
  for (const model of offered) {
    if (!model.owned_by) continue
    const modelId = bareModelId(model.id)
    const dedupe = `${model.owned_by}|${modelId}`
    if (seen.has(dedupe)) continue
    seen.add(dedupe)
    rows.push({
      provider: model.owned_by,
      modelId,
      publishedId: model.id,
      hidden: (hidden[model.owned_by] ?? []).includes(modelId),
      offered: true,
    })
  }
  for (const [provider, ids] of Object.entries(hidden)) {
    for (const modelId of ids) {
      const dedupe = `${provider}|${modelId}`
      if (seen.has(dedupe)) continue
      seen.add(dedupe)
      rows.push({ provider, modelId, publishedId: null, hidden: true, offered: false })
    }
  }
  return rows
}
