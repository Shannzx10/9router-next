import type { Policy, PolicyInput } from '../types'
import { request } from '../runtime'

const policiesEndpoints = {
  // Key policies: the one bundle of limits every API key is governed by.
  // Templates (isTemplate) are seeded defaults — assignable and duplicable,
  // but the server refuses edits (409) and deletes (409) on them.
  getPolicies: () => request<Policy[]>('/api/policies'),
  createPolicy: (policy: PolicyInput) =>
    request<Policy>('/api/policies', { method: 'POST', body: JSON.stringify(policy) }),
  updatePolicy: (id: string, policy: PolicyInput) =>
    request<Policy>(`/api/policies/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify(policy),
    }),
  /** Refused with 409 { error, keyCount } while keys are still assigned. */
  deletePolicy: (id: string) =>
    request<{ success: boolean }>(`/api/policies/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    }),
  /** Copies a policy (template or not) into a new editable one. */
  duplicatePolicy: (id: string, name?: string) =>
    request<Policy>(`/api/policies/${encodeURIComponent(id)}/duplicate`, {
      method: 'POST',
      body: JSON.stringify(name ? { name } : {}),
    }),
}

export default policiesEndpoints
