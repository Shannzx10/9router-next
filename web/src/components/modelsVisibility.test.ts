import { describe, expect, test } from 'bun:test'

import { bareModelId, buildVisibilityRows } from './modelsVisibility'

describe('model visibility rows', () => {
  test('only the provider prefix is stripped', () => {
    expect(bareModelId('ds/deepseek-chat')).toBe('deepseek-chat')
    expect(bareModelId('inferway/qwen/qwen4-35b-a3b-uncensored')).toBe(
      'qwen/qwen4-35b-a3b-uncensored',
    )
    expect(bareModelId('no-slash')).toBe('no-slash')
  })

  test('offered rows carry their hidden state, combo and variant lanes included', () => {
    const rows = buildVisibilityRows(
      [
        { id: 'ds/deepseek-chat', owned_by: 'deepseek' },
        { id: 'ds/deepseek-reasoner', owned_by: 'deepseek' },
        { id: 'my-combo', owned_by: 'combo' },
        { id: 'my-variant', owned_by: 'variant' },
      ],
      { deepseek: ['deepseek-chat'] },
    )
    // Everything /v1/models lists is manageable, lanes included.
    expect(rows).toHaveLength(4)
    expect(rows.find((r) => r.modelId === 'deepseek-chat')?.hidden).toBe(true)
    expect(rows.find((r) => r.modelId === 'deepseek-reasoner')?.hidden).toBe(false)
    expect(rows.find((r) => r.provider === 'combo')?.offered).toBe(true)
    expect(rows.find((r) => r.provider === 'variant')?.offered).toBe(true)
  })

  test('a hidden entry no longer offered stays listed so it can be un-hidden', () => {
    const rows = buildVisibilityRows([{ id: 'ds/deepseek-chat', owned_by: 'deepseek' }], {
      deepseek: ['deepseek-chat', 'retired-model'],
    })
    expect(rows).toHaveLength(2)
    const retired = rows.find((r) => r.modelId === 'retired-model')
    expect(retired?.offered).toBe(false)
    expect(retired?.publishedId).toBeNull()
    expect(retired?.hidden).toBe(true)
  })
})
