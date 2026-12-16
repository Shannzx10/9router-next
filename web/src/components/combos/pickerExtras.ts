import { parseCustomModelsResponse, parseDisabledModelsMap, type CustomModelEntry } from '../../lib/customModels'
import type { PickerVariant } from './pickerData'

export interface PickerExtrasSource {
  getModelAliases: () => Promise<{ aliases?: Record<string, string> } | null>
  getCustomModels: () => Promise<unknown>
  getDisabledModels: () => Promise<unknown>
  getModelDeprecations: () => Promise<{ deprecations?: Record<string, unknown> } | null>
  getSettings: () => Promise<{ enabledNoAuthProviders?: string[] } | null>
  getPromptInjection: () => Promise<{
    variants?: Record<string, { model?: string; enabled?: boolean }>
  } | null>
}

export interface ResolvedPickerExtras {
  modelAliases: Record<string, string>
  customModels: CustomModelEntry[]
  disabledModels: Record<string, string[]>
  /** Models the gateway saw refuse with a 410, keyed "<provider>/<model>". */
  deprecations: Record<string, unknown>
  /** Operator opt-in for no-auth providers (off by default). */
  enabledNoAuthProviders: string[]
  /** Prompt-injection variants; enabled ones are routable picker models. */
  variants: PickerVariant[]
}

export const EMPTY_PICKER_EXTRAS: ResolvedPickerExtras = {
  modelAliases: {},
  customModels: [],
  disabledModels: {},
  deprecations: {},
  enabledNoAuthProviders: [],
  variants: [],
}

/**
 * Fetch the model-metadata endpoints in one batch and hand back one
 * object, so the picker can publish it in a single state write.
 *
 * The modal used to chain independent `.then()` callbacks, each writing
 * its own `$state`. Every settle re-ran `resolveModelPickerGroups` and
 * re-rendered the whole pill list — three full passes per open even when the
 * payload had not changed, which is most of the cost behind issue #61.
 *
 * Each endpoint catches on its own: one failing request must not discard the
 * ones that succeeded.
 */
export async function loadPickerExtras(source: PickerExtrasSource): Promise<ResolvedPickerExtras> {
  const [aliasRes, customRes, disabledRes, deprecationRes, settingsRes, injectionRes] =
    await Promise.all([
      source.getModelAliases().catch(() => null),
      source.getCustomModels().catch(() => null),
      source.getDisabledModels().catch(() => null),
      source.getModelDeprecations().catch(() => null),
      source.getSettings().catch(() => null),
      source.getPromptInjection().catch(() => null),
    ])

  return {
    modelAliases: aliasRes?.aliases || {},
    customModels: parseCustomModelsResponse(customRes),
    disabledModels: parseDisabledModelsMap(disabledRes),
    deprecations: deprecationRes?.deprecations || {},
    enabledNoAuthProviders: settingsRes?.enabledNoAuthProviders ?? [],
    variants: Object.entries(injectionRes?.variants ?? {}).map(([name, variant]) => ({
      name,
      model: variant?.model ?? '',
      enabled: variant?.enabled === true,
    })),
  }
}
