import type {
  PromptInjectionDoc,
  PromptInjectionEntry,
  PromptInjectionEntryInput,
  PromptInjectionSampling,
  PromptInjectionVariant,
  PromptTemplate,
} from '../types'
import { request } from '../runtime'

// Prompt Injection (9Router Pro port): management surface for the kv data
// the chat engine's injection stack consumes. One endpoint family, one
// coordinate per save — see internal/handlers/dashboard/prompt_injection.go.
const promptInjectionEndpoints = {
  getPromptInjection: () => request<PromptInjectionDoc>('/api/prompt-injection'),

  savePromptInjectionGlobal: (entry: PromptInjectionEntryInput) =>
    request<{ global: PromptInjectionEntry }>('/api/prompt-injection/global', {
      method: 'PUT',
      body: JSON.stringify(entry),
    }),
  deletePromptInjectionGlobal: () =>
    request<{ deleted: boolean }>('/api/prompt-injection/global', { method: 'DELETE' }),

  savePromptInjectionVariant: (
    name: string,
    model: string,
    entry: PromptInjectionEntryInput,
    sampling?: PromptInjectionSampling
  ) => {
    // `name` at the top level is the variant's identity (the model id a
    // client asks for); the optional display label must travel as `label` or
    // it would overwrite that identity. The handler reads `label` back into
    // entry.name.
    const { name: label, ...fields } = entry
    return request<{ variant: PromptInjectionVariant }>('/api/prompt-injection/variants', {
      method: 'PUT',
      body: JSON.stringify({
        name,
        model,
        ...fields,
        ...(label ? { label } : {}),
        ...(sampling ? { sampling } : {}),
      }),
    })
  },
  deletePromptInjectionVariant: (name: string) =>
    request<{ deleted: boolean }>(`/api/prompt-injection/variants?name=${encodeURIComponent(name)}`, {
      method: 'DELETE',
    }),

  savePromptInjectionModel: (model: string, entry: PromptInjectionEntryInput) =>
    request<{ model: string; entry: PromptInjectionEntry }>('/api/prompt-injection/models', {
      method: 'PUT',
      body: JSON.stringify({ model, ...entry }),
    }),
  deletePromptInjectionModel: (model: string) =>
    request<{ deleted: boolean }>(`/api/prompt-injection/models?model=${encodeURIComponent(model)}`, {
      method: 'DELETE',
    }),

  savePromptInjectionKey: (keyId: string, entry: PromptInjectionEntryInput) =>
    request<{ keyId: string; entry: PromptInjectionEntry }>('/api/prompt-injection/keys', {
      method: 'PUT',
      body: JSON.stringify({ keyId, ...entry }),
    }),
  savePromptInjectionKeyModel: (keyId: string, model: string, entry: PromptInjectionEntryInput) =>
    request<{ keyId: string; model: string; entry: PromptInjectionEntry }>('/api/prompt-injection/keys/model', {
      method: 'PUT',
      body: JSON.stringify({ keyId, model, ...entry }),
    }),
  deletePromptInjectionKey: (keyId: string, model?: string) =>
    request<{ deleted: boolean }>(
      `/api/prompt-injection/keys?keyId=${encodeURIComponent(keyId)}${model ? `&model=${encodeURIComponent(model)}` : ''}`,
      { method: 'DELETE' }
    ),

  savePromptInjectionTemplate: (template: { id?: string; name: string } & PromptInjectionEntryInput) =>
    request<{ template: PromptTemplate }>('/api/prompt-injection/templates', {
      method: 'PUT',
      body: JSON.stringify(template),
    }),
  deletePromptInjectionTemplate: (id: string) =>
    request<{ deleted: boolean }>(`/api/prompt-injection/templates?id=${encodeURIComponent(id)}`, {
      method: 'DELETE',
    }),
}

export default promptInjectionEndpoints
