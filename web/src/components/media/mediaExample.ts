import type { ProviderCatalogItem } from '../../lib/providers'
import type { MediaKind } from './mediaTypes'

/** Kinds the shared example runner serves. TTS/STT keep their own cards. */
export type ExampleKind = Exclude<MediaKind, 'tts' | 'stt'>

/**
 * The gateway-qualified id for a model: `alias/model`, unless the id is already
 * qualified. Copying a bare model id hands the operator an id the gateway cannot
 * resolve, so every copy path and every example body goes through this.
 */
export function resolveQualifiedModel(
  provider: Pick<ProviderCatalogItem, 'id' | 'alias'>,
  rawModelId: string
): string {
  const prefix = provider.alias || provider.id
  if (!rawModelId) return prefix
  if (rawModelId.startsWith(`${provider.id}/`)) return rawModelId
  if (provider.alias && rawModelId.startsWith(`${provider.alias}/`)) return rawModelId
  return `${prefix}/${rawModelId}`
}

const ENDPOINT_PATHS: Record<ExampleKind, string> = {
  video: '/v1/videos/generations',
  image: '/v1/images/generations',
  embedding: '/v1/embeddings',
  systemone: '/v1/systemone',
  webSearch: '/v1/search',
  webFetch: '/v1/web/fetch',
}

export function exampleEndpoint(kind: ExampleKind, origin: string): string {
  return `${origin}${ENDPOINT_PATHS[kind]}`
}

export interface ExampleParams {
  kind: ExampleKind
  provider: Pick<ProviderCatalogItem, 'id' | 'alias'>
  /** Already qualified with the provider prefix. */
  qualifiedModel: string
  origin: string
  apiKey: string
  input: string
  question?: string
  searchType?: string
  maxResults?: number
  country?: string
  language?: string
  fetchFormat?: string
  fetchMaxChars?: number
  /** System One models that take `fields` rather than `questions`. */
  fieldShape?: boolean
}

/** The request body the Run button sends and the cURL snippet shows. */
export function exampleRequestBody(p: ExampleParams): Record<string, unknown> {
  if (p.kind === 'video') {
    return { model: p.qualifiedModel, prompt: p.input || 'A serene lake at sunset' }
  }
  if (p.kind === 'image') {
    return {
      model: p.qualifiedModel,
      prompt: p.input || 'A cute cat wearing a hat',
      n: 1,
      size: 'auto',
      quality: 'auto',
      background: 'auto',
      image_detail: 'high',
      output_format: 'png',
    }
  }
  if (p.kind === 'embedding') {
    return {
      model: p.qualifiedModel,
      input: p.input || 'The quick brown fox jumps over the lazy dog',
    }
  }
  if (p.kind === 'systemone') {
    const instructions = p.question || 'Does this request require urgent attention?'
    if (p.fieldShape) {
      return {
        model: p.qualifiedModel,
        state: p.input,
        fields: { probe: { type: 'text', instructions } },
      }
    }
    return {
      model: p.qualifiedModel,
      state: p.input,
      questions: { is_urgent: { type: 'noul', instructions } },
    }
  }
  if (p.kind === 'webSearch') {
    const body: Record<string, unknown> = {
      model: p.provider.alias || p.provider.id,
      query: p.input,
      search_type: p.searchType || 'web',
      max_results: p.maxResults ?? 5,
    }
    if (p.country?.trim()) body.country = p.country.trim()
    if (p.language?.trim()) body.language = p.language.trim()
    return body
  }
  const body: Record<string, unknown> = {
    model: p.provider.alias || p.provider.id,
    url: p.input,
    format: p.fetchFormat || 'markdown',
  }
  if ((p.fetchMaxChars ?? 0) > 0) body.max_characters = p.fetchMaxChars
  return body
}

export function buildExampleCurl(p: ExampleParams): string {
  const key = p.apiKey || 'YOUR_KEY'
  const body = JSON.stringify(exampleRequestBody(p))
  return `curl -X POST ${exampleEndpoint(p.kind, p.origin)} \\\n  -H "Content-Type: application/json" \\\n  -H "Authorization: Bearer ${key}" \\\n  -d '${body}'`
}

/** Placeholder response shown before the operator runs anything. */
export function defaultResponseFor(kind: ExampleKind, selectedModelId: string): string {
  if (kind === 'video') return `{\n  "data": [\n    { "url": "https://..." }\n  ]\n}`
  if (kind === 'image') {
    return `{\n  "data": [\n    { "url": "https://...", "b64_json": "..." }\n  ]\n}`
  }
  if (kind === 'embedding') {
    return `{\n  "object": "list",\n  "data": [{\n    "object": "embedding",\n    "index": 0,\n    "embedding": [0.002301, -0.019212, 0.004815, ...]\n  }],\n  "model": "${selectedModelId || 'default'}",\n  "usage": { "prompt_tokens": 9, "total_tokens": 9 }\n}`
  }
  if (kind === 'systemone') {
    return `{\n  "model": "${selectedModelId || 'jev-1.13'}",\n  "answers": {\n    "is_urgent": { "type": "noul", "noul": 0.99 }\n  },\n  "usage": { "input_tokens": 312, "output_tokens": 48 }\n}`
  }
  if (kind === 'webSearch') {
    return `{\n  "results": [\n    { "title": "Example Domain", "url": "https://example.com", "snippet": "Hello world..." }\n  ]\n}`
  }
  return `{\n  "title": "Example Domain",\n  "text": "Hello world..."\n}`
}
