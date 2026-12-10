import { describe, expect, test } from 'bun:test'

import type { ProviderConnection } from '../../api/client'
import {
  disabledKindsOf,
  getMediaProviderStats,
  isConnectionKindEnabled,
  toggleKindDisabled,
} from './mediaTypes'

const conn = (overrides: Partial<ProviderConnection> = {}): ProviderConnection =>
  ({
    id: 'c1',
    provider: 'stability-ai',
    authType: 'apikey',
    name: 'Primary',
    isActive: 1,
    data: '{}',
    createdAt: '',
    updatedAt: '',
    ...overrides,
  }) as ProviderConnection

describe('isConnectionKindEnabled', () => {
  test('a plain active connection serves every kind', () => {
    expect(isConnectionKindEnabled(conn(), 'image')).toBe(true)
    expect(isConnectionKindEnabled(conn(), 'tts')).toBe(true)
  })

  test('a globally disabled connection serves nothing', () => {
    expect(isConnectionKindEnabled(conn({ isActive: 0 }), 'image')).toBe(false)
  })

  test('switching one kind off leaves the others alone', () => {
    const c = conn({ providerSpecificData: { disabledKinds: ['image'] } })
    expect(isConnectionKindEnabled(c, 'image')).toBe(false)
    expect(isConnectionKindEnabled(c, 'tts')).toBe(true)
  })

  test('the whole-media flag switches every media kind off', () => {
    const c = conn({ providerSpecificData: { disabledKinds: ['media'] } })
    expect(isConnectionKindEnabled(c, 'image')).toBe(false)
    expect(isConnectionKindEnabled(c, 'webSearch')).toBe(false)
  })

  test('the legacy top-level disabledKinds is still read', () => {
    expect(isConnectionKindEnabled(conn({ disabledKinds: ['stt'] }), 'stt')).toBe(false)
  })

  test('providerSpecificData.mediaEnabled=false wins over an active row', () => {
    expect(
      isConnectionKindEnabled(conn({ providerSpecificData: { mediaEnabled: false } }), 'image')
    ).toBe(false)
  })
})

describe('toggleKindDisabled', () => {
  test('turning a kind off appends it without touching the others', () => {
    const c = conn({ providerSpecificData: { disabledKinds: ['tts'] } })
    expect(toggleKindDisabled(c, 'image', false)).toEqual(['tts', 'image'])
  })

  test('turning a kind on removes only that kind', () => {
    const c = conn({ providerSpecificData: { disabledKinds: ['tts', 'image'] } })
    expect(toggleKindDisabled(c, 'image', true)).toEqual(['tts'])
  })

  test('it is idempotent', () => {
    const c = conn({ providerSpecificData: { disabledKinds: ['image'] } })
    expect(toggleKindDisabled(c, 'image', false)).toEqual(['image'])
    expect(toggleKindDisabled(c, 'image', true)).toEqual([])
  })

  test('the whole-media flag survives a per-kind toggle', () => {
    const c = conn({ providerSpecificData: { disabledKinds: ['media'] } })
    expect(toggleKindDisabled(c, 'image', false)).toEqual(['media', 'image'])
    expect(toggleKindDisabled(c, 'image', true)).toEqual(['media'])
  })

  test('a row with no disabledKinds at all starts empty', () => {
    expect(disabledKindsOf(conn())).toEqual([])
    expect(toggleKindDisabled(conn(), 'image', false)).toEqual(['image'])
  })
})

describe('getMediaProviderStats kind scoping', () => {
  test('without a kind, only isActive decides', () => {
    const c = conn({ providerSpecificData: { disabledKinds: ['image'] } })
    expect(getMediaProviderStats([c], 'stability-ai').status).toBe('connected')
  })

  test('with a kind, a connection off for that kind is not active', () => {
    const c = conn({ providerSpecificData: { disabledKinds: ['image'] } })
    const stats = getMediaProviderStats([c], 'stability-ai', false, 'image')
    expect(stats.active).toBe(0)
    expect(stats.status).toBe('disabled')
  })

  test('the same row still counts as connected for another kind', () => {
    const c = conn({ providerSpecificData: { disabledKinds: ['image'] } })
    expect(getMediaProviderStats([c], 'stability-ai', false, 'tts').status).toBe('connected')
  })

  test('a keyed provider with no connection is none', () => {
    expect(getMediaProviderStats([], 'stability-ai', false, 'image').status).toBe('none')
  })

  test('a no-auth provider with no connection is ready', () => {
    expect(getMediaProviderStats([], 'searxng', true, 'webSearch').status).toBe('ready')
  })
})
