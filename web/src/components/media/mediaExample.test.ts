import { describe, expect, test } from 'bun:test'

import type { ProviderCatalogItem } from '../../lib/providers'
import {
  buildExampleCurl,
  defaultResponseFor,
  exampleEndpoint,
  exampleRequestBody,
  resolveQualifiedModel,
  type ExampleKind,
} from './mediaExample'

const provider = {
  id: 'stability-ai',
  name: 'Stability AI',
  category: 'apikey',
  alias: 'stability',
} as ProviderCatalogItem

const base = {
  provider,
  origin: 'http://127.0.0.1:3000',
  apiKey: 'sk-test',
  input: '',
} as const

describe('resolveQualifiedModel', () => {
  const tests = [
    { name: 'bare id gets the provider alias', input: 'sd3', expected: 'stability/sd3' },
    {
      name: 'an id already under the alias is unchanged',
      input: 'stability/sd3',
      expected: 'stability/sd3',
    },
    {
      name: 'an id already under the provider id is unchanged',
      input: 'stability-ai/sd3',
      expected: 'stability-ai/sd3',
    },
    { name: 'an empty id falls back to the prefix', input: '', expected: 'stability' },
  ]

  for (const tt of tests) {
    test(tt.name, () => {
      expect(resolveQualifiedModel(provider, tt.input)).toBe(tt.expected)
    })
  }
})

describe('exampleEndpoint', () => {
  const tests: Array<{ kind: ExampleKind; expected: string }> = [
    { kind: 'image', expected: 'http://127.0.0.1:3000/v1/images/generations' },
    { kind: 'video', expected: 'http://127.0.0.1:3000/v1/videos/generations' },
    { kind: 'embedding', expected: 'http://127.0.0.1:3000/v1/embeddings' },
    { kind: 'systemone', expected: 'http://127.0.0.1:3000/v1/systemone' },
    { kind: 'webSearch', expected: 'http://127.0.0.1:3000/v1/search' },
    { kind: 'webFetch', expected: 'http://127.0.0.1:3000/v1/web/fetch' },
  ]

  for (const tt of tests) {
    test(`${tt.kind} posts to its own route`, () => {
      expect(exampleEndpoint(tt.kind, base.origin)).toBe(tt.expected)
    })
  }
})

describe('exampleRequestBody', () => {
  // The Run button and the copied cURL both read this one builder, so a wrong
  // body here is a wrong request in both places.
  test('image sends the qualified model and the documented defaults', () => {
    expect(
      exampleRequestBody({
        ...base,
        kind: 'image',
        qualifiedModel: 'stability/sd3',
        input: 'a cat',
      })
    ).toEqual({
      model: 'stability/sd3',
      prompt: 'a cat',
      n: 1,
      size: 'auto',
      quality: 'auto',
      background: 'auto',
      image_detail: 'high',
      output_format: 'png',
    })
  })

  test('embedding sends the text as input', () => {
    expect(
      exampleRequestBody({
        ...base,
        kind: 'embedding',
        qualifiedModel: 'openai/text-embedding-3-small',
        input: 'hello',
      })
    ).toEqual({ model: 'openai/text-embedding-3-small', input: 'hello' })
  })

  test('web search omits blank optional fields and keeps the provider model', () => {
    expect(
      exampleRequestBody({
        ...base,
        kind: 'webSearch',
        qualifiedModel: '',
        input: 'golang',
        searchType: 'news',
        maxResults: 3,
      })
    ).toEqual({ model: 'stability', query: 'golang', search_type: 'news', max_results: 3 })
  })

  test('system one switches to the fields shape when the model declares it', () => {
    const body = exampleRequestBody({
      ...base,
      kind: 'systemone',
      qualifiedModel: 'jev/jev-1.13',
      input: 'state',
      question: 'urgent?',
      fieldShape: true,
    })
    expect(body).toEqual({
      model: 'jev/jev-1.13',
      state: 'state',
      fields: { probe: { type: 'text', instructions: 'urgent?' } },
    })
  })
})

describe('buildExampleCurl', () => {
  test('carries the same body the Run button sends', () => {
    const params = {
      ...base,
      kind: 'image',
      qualifiedModel: 'stability/sd3',
      input: 'a cat',
    } as const
    const curl = buildExampleCurl(params)
    expect(curl).toContain('http://127.0.0.1:3000/v1/images/generations')
    expect(curl).toContain('Authorization: Bearer sk-test')
    expect(curl).toContain(JSON.stringify(exampleRequestBody(params)))
  })

  test('a missing key is shown as a placeholder, not an empty bearer', () => {
    const curl = buildExampleCurl({
      ...base,
      apiKey: '',
      kind: 'embedding',
      qualifiedModel: 'p/m',
    } as const)
    expect(curl).toContain('Authorization: Bearer YOUR_KEY')
  })
})

describe('defaultResponseFor', () => {
  test('names the selected model in the embedding preview', () => {
    expect(defaultResponseFor('embedding', 'p/m')).toContain('"model": "p/m"')
  })
})
