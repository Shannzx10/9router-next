import type {
  APIKey,
  ApiKeyBudget,
  ApiKeyQuotaReset,
  GuardrailLog,
  GuardrailPolicy,
  VaultStatus,
} from '../types'
import { request } from '../runtime'

const keysEndpoints = {
  // API Keys. A key carries no limits of its own: it is minted under exactly
  // one policy (policyId is required) and governed by that policy until it is
  // reassigned.
  getApiKeys: () => request<APIKey[]>('/api/keys'),
  createApiKey: (payload: {
    name: string
    /** The policy governing the new key. Required — there is no policy-less key. */
    policyId: string
    /** RFC3339 UTC. Omitted means the policy's expiryDays (or never) applies. */
    expiresAt?: string
  }) =>
    request<{ success: boolean; id: string; key: string }>('/api/keys', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  deleteApiKey: (id: string) =>
    request<{ success: boolean }>(`/api/keys/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    }),
  toggleApiKey: (id: string) =>
    request<{ success: boolean; isActive: boolean }>(`/api/keys/${encodeURIComponent(id)}/toggle`, {
      method: 'PUT',
    }),

  /** Mints a replacement secret, keeping the row's id, policy and history. */
  rotateApiKey: (id: string) =>
    request<{ status: string; id: string; key: string }>(`/api/keys/${encodeURIComponent(id)}/rotate`, {
      method: 'POST',
    }),
  setApiKeyActive: (id: string, isActive: boolean) =>
    request<{ status: string; id: string; isActive: boolean }>(
      `/api/keys/${encodeURIComponent(id)}/toggle`,
      { method: 'PUT', body: JSON.stringify({ isActive }) },
    ),

  /** Reassigns the key to another policy; its limits change with the policy. */
  setApiKeyPolicy: (id: string, policyId: string) =>
    request<{ status: string; id: string; policyId: string; policyName: string }>(
      `/api/keys/${encodeURIComponent(id)}/policy`,
      { method: 'PUT', body: JSON.stringify({ policyId }) },
    ),

  /**
   * Partial update of the fields that belong to the key itself: rename,
   * expiry, metadata, and/or policy reassignment, in one call. An omitted
   * field keeps its stored value; `name: ''` clears the name.
   */
  updateApiKey: (
    id: string,
    payload: { name?: string; expiresAt?: string; metadata?: string; policyId?: string },
  ) =>
    request<{ status: string; id: string; policyId: string; policyName: string }>(
      `/api/keys/${encodeURIComponent(id)}`,
      { method: 'PUT', body: JSON.stringify(payload) },
    ),

  /** Spent vs ceiling for the key's policy budget in the current window. */
  getApiKeyBudget: (id: string) =>
    request<ApiKeyBudget>(`/api/keys/${encodeURIComponent(id)}/budget`),

  /**
   * Restamps the lifetime token-quota baseline, so the key counts from zero
   * again without deleting usage history. It does not clear the per-period
   * budget spend — that rolls on its own window.
   */
  resetApiKeyQuota: (id: string) =>
    request<ApiKeyQuotaReset>(`/api/keys/${encodeURIComponent(id)}/reset-quota`, {
      method: 'POST',
    }),

  // F-5 credential vault
  getVaultStatus: () => request<VaultStatus>('/api/vault/status'),
  rotateVault: (masterKey: string) =>
    request<{ status: string; rewrapped: number; failures: string[] }>('/api/vault/rotate', {
      method: 'POST',
      body: JSON.stringify({ masterKey }),
    }),

  // F-4 guardrails
  // No scopeId lists the whole scope (including subject-scoped policies); an
  // explicit value — even an empty one — resolves one exact scope tuple.
  getGuardrailPolicies: (scope: string, scopeId?: string) =>
    request<GuardrailPolicy[]>(
      `/api/guardrails/policies?scope=${encodeURIComponent(scope)}` +
        (scopeId === undefined ? '' : `&scopeId=${encodeURIComponent(scopeId)}`)
    ),
  createGuardrailPolicy: (payload: {
    name: string
    scope: string
    scopeId?: string
    enabled?: boolean
    config: string
  }) =>
    request<GuardrailPolicy>('/api/guardrails/policies', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  updateGuardrailPolicy: (
    id: string,
    payload: {
      name: string
      scope: string
      scopeId?: string
      enabled?: boolean
      config: string
    }
  ) =>
    request<GuardrailPolicy>(`/api/guardrails/policies/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),
  deleteGuardrailPolicy: (id: string) =>
    request<{ status: string; id: string }>(
      `/api/guardrails/policies/${encodeURIComponent(id)}`,
      { method: 'DELETE' }
    ),
  getGuardrailLogs: (limit = 100) =>
    request<GuardrailLog[]>(`/api/guardrails/logs?limit=${encodeURIComponent(String(limit))}`),
  getMetrics: () => request<string>('/api/metrics'),
}

export default keysEndpoints
