import { describe, expect, test } from 'bun:test'

import type { ProviderConnection } from '../../api/client'
import type { ProviderCatalogItem } from '../../lib/providers'
import {
  MEDIA_STATUS_FILTERS,
  matchesMediaQuery,
  matchesMediaStatus,
} from './mediaFilters'

const provider = {
  id: 'stability-ai',
  name: 'Stability AI',
  category: 'apikey',
  alias: 'stability',
  serviceKinds: ['image'],
} as ProviderCatalogItem

describe('matchesMediaQuery', () => {
  const tests = [
    { name: 'matches the display name', needle: 'stability', expected: true },
    { name: 'matches the id', needle: 'stability-ai', expected: true },
    { name: 'matches the alias', needle: 'stability', expected: true },
    { name: 'matches a service kind', needle: 'image', expected: true },
    { name: 'a blank needle matches everything', needle: '', expected: true },
    { name: 'an unrelated needle does not', needle: 'openai', expected: false },
  ]
  for (const tt of tests) {
    test(tt.name, () => {
      expect(matchesMediaQuery(provider, tt.needle)).toBe(tt.expected)
    })
  }

  test('a model id of the provider matches, and a foreign model id does not', () => {
    // Stability ships sd3 in the built-in model table; the operator who typed
    // it is looking for this provider. A model owned by another provider must
    // not drag that provider in.
    expect(matchesMediaQuery(provider, 'sd3')).toBe(true)
    expect(matchesMediaQuery(provider, 'gpt-5')).toBe(false)
  })

  test('matching can be restricted away from models', () => {
    expect(matchesMediaQuery(provider, 'sd3', false)).toBe(false)
  })
})

describe('matchesMediaStatus', () => {
  const conns = (overrides: Partial<ProviderConnection>): ProviderConnection[] =>
    [{ id: 'c1', provider: 'stability-ai', isActive: 1, ...overrides }] as ProviderConnection[]

  test('every filter id has a label and is understood', () => {
    // A filter id without a pill renders a control nobody can see; the shared
    // constant is the single list both kind pages and the web page render.
    expect(MEDIA_STATUS_FILTERS.map((f) => f.id)).toEqual([
      'all',
      'connected',
      'error',
      'disabled',
      'ready',
      'setup',
    ])
  })

  test('an active connection is connected, not setup', () => {
    expect(matchesMediaStatus(provider, conns({ testStatus: 'active' }), 'connected')).toBe(true)
    expect(matchesMediaStatus(provider, conns({ testStatus: 'active' }), 'setup')).toBe(false)
  })

  test('a failing connection lands in error', () => {
    expect(
      matchesMediaStatus(provider, conns({ testStatus: 'error', lastError: 'boom' }), 'error')
    ).toBe(true)
  })

  test('a disabled connection lands in disabled', () => {
    expect(matchesMediaStatus(provider, conns({ isActive: 0 }), 'disabled')).toBe(true)
  })

  test('a no-auth provider with no connection is ready', () => {
    const noAuth = { ...provider, noAuth: true } as ProviderCatalogItem
    expect(matchesMediaStatus(noAuth, [], 'ready')).toBe(true)
  })

  test('a keyed provider with no connection is setup', () => {
    expect(matchesMediaStatus(provider, [], 'setup')).toBe(true)
  })
})
