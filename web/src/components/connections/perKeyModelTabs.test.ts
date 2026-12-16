import { describe, expect, test } from 'bun:test'
import {
  connectionModelId,
  connectionModelResolution,
  groupConnectionsByModel,
  needsModelAssignment,
} from './perKeyModelTabs'

const MODELS = [
  { id: 'zai-org/GLM-5.3', name: 'GLM-5.3' },
  { id: 'Qwen/Qwen3.6-27B', name: 'Qwen3.6-27B' },
  { id: 'google/gemma-4-31B-it', name: 'Gemma 4 31B' },
  { id: 'thinkingmachines/Inkling-Small', name: 'Inkling Small' },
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
      'google/gemma-4-31B-it',
    )
  })

  test('unknown resolves to null', () => {
    expect(connectionModelId({ name: 'mystery key' }, MODELS)).toBeNull()
    expect(connectionModelId({}, MODELS)).toBeNull()
  })

  test('renamed key with a pin stays in its model tab', () => {
    // Regression: a legacy GLM key renamed "HG 1" vanished from the GLM
    // tab because its assignment came from the name alone. With the pin
    // persisted, the name is free text.
    const conn = {
      name: 'HG 1',
      providerSpecificData: { enabledModels: ['zai-org/GLM-5.3'] },
    }
    expect(connectionModelId(conn, MODELS)).toBe('zai-org/GLM-5.3')
    const groups = groupConnectionsByModel([conn], MODELS)
    expect(groups).toHaveLength(4)
    expect(groups[0].connections.length).toBe(1)
  })

  test('resolution reports its source', () => {
    expect(
      connectionModelResolution(
        { name: 'x', providerSpecificData: { enabledModels: ['zai-org/GLM-5.3'] } },
        MODELS,
      ),
    ).toEqual({ modelId: 'zai-org/GLM-5.3', source: 'pin' })
    expect(connectionModelResolution({ assignedModel: 'Qwen/Qwen3.6-27B' }, MODELS)).toEqual({
      modelId: 'Qwen/Qwen3.6-27B',
      source: 'assigned',
    })
    expect(connectionModelResolution({ name: 'GLM-5.3' }, MODELS)).toEqual({
      modelId: 'zai-org/GLM-5.3',
      source: 'name',
    })
    expect(connectionModelResolution({ name: 'HG 1' }, MODELS)).toEqual({
      modelId: null,
      source: null,
    })
  })
})

describe('needsModelAssignment', () => {
  test('only pinned connections are durable', () => {
    expect(
      needsModelAssignment(
        { name: 'HG 1', providerSpecificData: { enabledModels: ['zai-org/GLM-5.3'] } },
        MODELS,
      ),
    ).toBe(false)
    expect(needsModelAssignment({ name: 'GLM-5.3' }, MODELS)).toBe(true)
    expect(needsModelAssignment({ assignedModel: 'Qwen/Qwen3.6-27B' }, MODELS)).toBe(true)
    expect(needsModelAssignment({ name: 'HG 1' }, MODELS)).toBe(true)
  })
})

describe('groupConnectionsByModel', () => {
  test('exactly the catalog tabs, even with zero keys', () => {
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

  test('unresolved connections stay visible in the first tab, no Other tab', () => {
    const conns = [{ name: 'Qwen3.6-27B' }, { name: 'HG 1' }, {}]
    const groups = groupConnectionsByModel(conns, MODELS)
    expect(groups.map((g) => g.tab.name)).toEqual([
      'GLM-5.3',
      'Qwen3.6-27B',
      'Gemma 4 31B',
      'Inkling Small',
    ])
    // The two unresolved keys sit in the first tab pending assignment;
    // none disappear.
    expect(groups[0].connections.length).toBe(2)
    expect(groups[1].connections.length).toBe(1)
    expect(groups.reduce((n, g) => n + g.connections.length, 0)).toBe(conns.length)
  })
})
