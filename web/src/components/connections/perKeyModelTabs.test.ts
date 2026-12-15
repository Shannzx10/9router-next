import { describe, expect, test } from 'bun:test'
import {
  connectionModelId,
  groupConnectionsByModel,
  OTHER_MODEL_TAB,
} from './perKeyModelTabs'

const MODELS = [
  { id: 'zai-org/GLM-5.3', name: 'GLM-5.3' },
  { id: 'Qwen/Qwen3.6-27B', name: 'Qwen3.6-27B' },
  { id: 'google/gemma-4-31b-it', name: 'Gemma 4 31B' },
  { id: 'thinkingmachines/inkling-small', name: 'Inkling Small' },
]

describe('connectionModelId', () => {
  test('enabledModels pin wins over name', () => {
    const conn = {
      name: 'GLM-5.3',
      providerSpecificData: { enabledModels: ['Qwen/Qwen3.6-27B'] },
    }
    expect(connectionModelId(conn, MODELS)).toBe('Qwen/Qwen3.6-27B')
  })

  test('assignedModel resolves case-insensitively', () => {
    expect(connectionModelId({ assignedModel: 'qwen/qwen3.6-27b' }, MODELS)).toBe(
      'Qwen/Qwen3.6-27B',
    )
  })

  test('legacy name match', () => {
    expect(connectionModelId({ name: 'GLM-5.3' }, MODELS)).toBe('zai-org/GLM-5.3')
    expect(connectionModelId({ name: 'Gemma 4 31B key 2' }, MODELS)).toBe(
      'google/gemma-4-31b-it',
    )
  })

  test('unknown resolves to null', () => {
    expect(connectionModelId({ name: 'mystery key' }, MODELS)).toBeNull()
    expect(connectionModelId({}, MODELS)).toBeNull()
  })
})

describe('groupConnectionsByModel', () => {
  test('every catalog model gets a tab; Other only when non-empty', () => {
    const groups = groupConnectionsByModel(
      [{ name: 'GLM-5.3' }, { name: 'Qwen3.6-27B' }],
      MODELS,
    )
    expect(groups.map((g) => g.tab.name)).toEqual([
      'GLM-5.3',
      'Qwen3.6-27B',
      'Gemma 4 31B',
      'Inkling Small',
    ])
    expect(groups.map((g) => g.connections.length)).toEqual([1, 1, 0, 0])
  })

  test('unmatched connections land in Other, none disappear', () => {
    const conns = [{ name: 'GLM-5.3' }, { name: '???' }, {}]
    const groups = groupConnectionsByModel(conns, MODELS)
    const other = groups.find((g) => g.tab.id === OTHER_MODEL_TAB)
    expect(other?.connections.length).toBe(2)
    expect(groups.reduce((n, g) => n + g.connections.length, 0)).toBe(conns.length)
  })
})
