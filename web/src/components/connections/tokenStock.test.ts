import { describe, expect, test } from 'bun:test'
import {
  aggregateModelTokenStock,
  defaultTokenStockForModel,
  formatTokenAmount,
  parseTokenAmount,
  stockLevel,
  stockPercent,
} from './tokenStock'

describe('parseTokenAmount', () => {
  test('accepts the shorthand operators type', () => {
    expect(parseTokenAmount('15M')).toBe(15_000_000)
    expect(parseTokenAmount('15.5M')).toBe(15_500_000)
    expect(parseTokenAmount('500k')).toBe(500_000)
    expect(parseTokenAmount('1.5B')).toBe(1_500_000_000)
    expect(parseTokenAmount('2M')).toBe(2_000_000)
    expect(parseTokenAmount('1k')).toBe(1_000)
  })

  test('accepts plain and grouped numbers', () => {
    expect(parseTokenAmount('15000000')).toBe(15_000_000)
    expect(parseTokenAmount('15,000,000')).toBe(15_000_000)
    expect(parseTokenAmount('999')).toBe(999)
    expect(parseTokenAmount('0')).toBe(0)
  })

  test('is case-insensitive and trims space', () => {
    expect(parseTokenAmount(' 15m ')).toBe(15_000_000)
    expect(parseTokenAmount('500K')).toBe(500_000)
    expect(parseTokenAmount('1.5b')).toBe(1_500_000_000)
    expect(parseTokenAmount('15 M')).toBe(15_000_000)
  })

  test('rejects anything that is not a whole token count', () => {
    for (const bad of [
      '',
      '   ',
      'M',
      'abc',
      '15X',
      '-5M',
      '+5M',
      '1.5',
      '1.2345k',
      '15,00',
      '1,2,3',
      '15.5.5M',
      '1e6',
      '15MM',
    ]) {
      expect(parseTokenAmount(bad)).toBeNull()
    }
  })
})

describe('formatTokenAmount', () => {
  test('prints the compact form', () => {
    expect(formatTokenAmount(0)).toBe('0')
    expect(formatTokenAmount(999)).toBe('999')
    expect(formatTokenAmount(500_000)).toBe('500k')
    expect(formatTokenAmount(1_500)).toBe('1.5k')
    expect(formatTokenAmount(1_500_000)).toBe('1.5M')
    expect(formatTokenAmount(15_000_000)).toBe('15M')
    expect(formatTokenAmount(15_500_000)).toBe('15.5M')
    expect(formatTokenAmount(1_500_000_000)).toBe('1.5B')
  })

  test('rounds for display and promotes instead of printing 1000k', () => {
    expect(formatTokenAmount(1_234_567)).toBe('1.23M')
    expect(formatTokenAmount(12_345)).toBe('12.3k')
    expect(formatTokenAmount(999_999)).toBe('1M')
    expect(formatTokenAmount(999_499)).toBe('999.5k')
  })

  test('round-trips the amounts operators record', () => {
    for (const n of [999, 500_000, 1_500_000, 2_000_000, 15_000_000, 1_500_000_000]) {
      expect(parseTokenAmount(formatTokenAmount(n))).toBe(n)
    }
  })
})

describe('stockPercent', () => {
  test('is the remaining share, clamped to 0-100', () => {
    expect(stockPercent(15_000_000, 15_000_000)).toBe(100)
    expect(stockPercent(7_500_000, 15_000_000)).toBe(50)
    expect(stockPercent(0, 15_000_000)).toBe(0)
    expect(stockPercent(-5, 100)).toBe(0)
    expect(stockPercent(150, 100)).toBe(100)
  })

  test('a bucket with no stock reads 0, not NaN', () => {
    expect(stockPercent(0, 0)).toBe(0)
    expect(stockPercent(10, 0)).toBe(0)
  })
})

describe('stockLevel', () => {
  test('thresholds: under 20% low, under 5% critical', () => {
    expect(stockLevel(100, 100)).toBe('ok')
    expect(stockLevel(20, 100)).toBe('ok')
    expect(stockLevel(19, 100)).toBe('low')
    expect(stockLevel(5, 100)).toBe('low')
    expect(stockLevel(4, 100)).toBe('critical')
    expect(stockLevel(1, 1_000_000)).toBe('critical')
  })

  test('nothing left or nothing recorded is empty', () => {
    expect(stockLevel(0, 100)).toBe('empty')
    expect(stockLevel(-10, 100)).toBe('empty')
    expect(stockLevel(0, 0)).toBe('empty')
  })
})

describe('defaultTokenStockForModel', () => {
  test('the $10 subscription formula per Hoonify model', () => {
    expect(defaultTokenStockForModel('zai-org/GLM-5.3')).toEqual({
      input: 2_000_000,
      output: 1_000_000,
      cache: 15_000_000,
    })
    expect(defaultTokenStockForModel('Qwen/Qwen3.6-27B')).toEqual({
      input: 4_000_000,
      output: 2_000_000,
      cache: 15_000_000,
    })
    expect(defaultTokenStockForModel('google/gemma-4-31B-it')).toEqual({
      input: 15_000_000,
      output: 5_000_000,
      cache: 70_000_000,
    })
    expect(defaultTokenStockForModel('thinkingmachines/Inkling-Small')).toEqual({
      input: 7_000_000,
      output: 3_000_000,
      cache: 29_000_000,
    })
  })

  test('unknown models get no prefill', () => {
    expect(defaultTokenStockForModel('some/other-model')).toBeNull()
    expect(defaultTokenStockForModel('')).toBeNull()
  })
})

describe('aggregateModelTokenStock', () => {
  const GLM = { id: 'zai-org/GLM-5.3', name: 'GLM-5.3' }
  const QWEN = { id: 'Qwen/Qwen3.6-27B', name: 'Qwen3.6-27B' }
  const GEMMA = { id: 'google/gemma-4-31B-it', name: 'Gemma 4 31B' }

  test('sums remaining and stock separately across a model\'s keys', () => {
    const [glm] = aggregateModelTokenStock(
      [{ tab: GLM, connections: [{ id: 'a' }, { id: 'b' }] }],
      {
        a: {
          stock: { input: 2_000_000, output: 1_000_000, cache: 15_000_000 },
          remaining: { input: 1_000_000, output: 900_000, cache: 3_000_000 },
        },
        b: {
          stock: { input: 2_000_000, output: 1_000_000, cache: 15_000_000 },
          remaining: { input: 2_000_000, output: 100_000, cache: 12_000_000 },
        },
      },
    )
    expect(glm.modelId).toBe(GLM.id)
    expect(glm.keyCount).toBe(2)
    expect(glm.configuredCount).toBe(2)
    // Percent is the summed share (3M of 4M), not the average of 50/100.
    expect(glm.input).toEqual({
      total: 4_000_000,
      remaining: 3_000_000,
      used: 1_000_000,
      percent: 75,
      level: 'ok',
    })
    expect(glm.output.percent).toBe(50)
    expect(glm.cache.remaining).toBe(15_000_000)
    expect(glm.cache.used).toBe(15_000_000)
  })

  test('levels follow the same thresholds as the per-key bars', () => {
    const [glm] = aggregateModelTokenStock(
      [{ tab: GLM, connections: [{ id: 'a' }] }],
      {
        a: {
          stock: { input: 100, output: 100, cache: 100 },
          remaining: { input: 19, output: 4, cache: 0 },
        },
      },
    )
    expect(glm.input.level).toBe('low')
    expect(glm.output.level).toBe('critical')
    expect(glm.cache.level).toBe('empty')
  })

  test('a model with no keys reads as an empty total, not broken bars', () => {
    const [gemma] = aggregateModelTokenStock([{ tab: GEMMA, connections: [] }], {})
    expect(gemma.keyCount).toBe(0)
    expect(gemma.configuredCount).toBe(0)
    expect(gemma.input).toEqual({ total: 0, remaining: 0, used: 0, percent: 0, level: 'empty' })
  })

  test('keys without stock count as keys but not in the sums', () => {
    const [qwen] = aggregateModelTokenStock(
      [{ tab: QWEN, connections: [{ id: 'a' }, { id: 'untracked' }] }],
      {
        a: {
          stock: { input: 4_000_000, output: 2_000_000, cache: 15_000_000 },
          remaining: { input: 4_000_000, output: 2_000_000, cache: 15_000_000 },
        },
      },
    )
    expect(qwen.keyCount).toBe(2)
    expect(qwen.configuredCount).toBe(1)
    expect(qwen.input.total).toBe(4_000_000)
    expect(qwen.input.percent).toBe(100)
  })

  test('no stock configured anywhere still returns every model in order', () => {
    const totals = aggregateModelTokenStock(
      [
        { tab: GLM, connections: [{ id: 'a' }] },
        { tab: QWEN, connections: [] },
        { tab: GEMMA, connections: [{ id: 'b' }, { id: 'c' }] },
      ],
      {},
    )
    expect(totals.map((t) => t.modelName)).toEqual(['GLM-5.3', 'Qwen3.6-27B', 'Gemma 4 31B'])
    expect(totals.map((t) => t.configuredCount)).toEqual([0, 0, 0])
    expect(totals.map((t) => t.keyCount)).toEqual([1, 0, 2])
  })

  test('overspend clamps used at zero and percent at 100', () => {
    const [glm] = aggregateModelTokenStock(
      [{ tab: GLM, connections: [{ id: 'a' }] }],
      {
        a: {
          stock: { input: 100, output: 100, cache: 100 },
          remaining: { input: 150, output: 0, cache: 100 },
        },
      },
    )
    expect(glm.input.used).toBe(0)
    expect(glm.input.percent).toBe(100)
    expect(glm.output.used).toBe(100)
  })
})
