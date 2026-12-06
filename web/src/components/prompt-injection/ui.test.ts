import { describe, expect, test } from 'bun:test'

import { updatedLabel } from './ui'

// Row meta line. The "edited" prefix is the part that matters: without it the
// bare duration read as uptime or a count, not a write time.
describe('updatedLabel', () => {
  const now = Date.now()
  const ago = (seconds: number) => new Date(now - seconds * 1000).toISOString()

  test('blank and unparseable stamps render nothing', () => {
    expect(updatedLabel(null)).toBe('')
    expect(updatedLabel(undefined)).toBe('')
    expect(updatedLabel('')).toBe('')
    expect(updatedLabel('not-a-date')).toBe('')
  })

  test('recent writes collapse to just now', () => {
    expect(updatedLabel(ago(5))).toBe('edited just now')
  })

  test('older writes coarsen to minutes, hours, then days', () => {
    expect(updatedLabel(ago(5 * 60))).toBe('edited 5m ago')
    expect(updatedLabel(ago(3 * 3600))).toBe('edited 3h ago')
    expect(updatedLabel(ago(2 * 86400))).toBe('edited 2d ago')
  })

  test('a clock skew in the future never renders a negative age', () => {
    expect(updatedLabel(ago(-30))).toBe('edited just now')
  })
})
