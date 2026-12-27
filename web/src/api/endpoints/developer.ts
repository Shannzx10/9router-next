import type { DeveloperScope, DeveloperToken, DeveloperTokenCreated } from '../types'
import { request } from '../runtime'

const developerEndpoints = {
  /** Canonical Developer API scope catalog (labels + descriptions). */
  getDeveloperScopes: () => request<DeveloperScope[]>('/api/developer/scopes'),
  /** Developer tokens with metadata only — never the secret or its hash. */
  getDeveloperTokens: () => request<DeveloperToken[]>('/api/developer/tokens'),
  /** Mints a `9rd_…` token. The response carries the plaintext once. */
  createDeveloperToken: (payload: { name: string; scopes: string[]; expiresAt?: string }) =>
    request<DeveloperTokenCreated>('/api/developer/tokens', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  /** Revokes a token; requests using it fail with 401 immediately. */
  deleteDeveloperToken: (id: string) =>
    request<{ status: string; id: string }>(`/api/developer/tokens/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    }),
}

export default developerEndpoints
