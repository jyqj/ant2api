/**
 * OAuth API
 */

import { apiClient } from './client';

export type OAuthProvider = 'antigravity' | 'gemini-cli';

export interface OAuthStartResponse {
  url: string;
  state?: string;
}

export interface OAuthCallbackResponse {
  status: 'ok';
}

export interface OAuthStartOptions {
  prefix?: string;
  proxy_url?: string;
}

export const oauthApi = {
  startAuth: (provider: OAuthProvider, options?: OAuthStartOptions) => {
    const params: Record<string, string | boolean> = { is_webui: true };
    if (options?.prefix) params.prefix = options.prefix;
    if (options?.proxy_url) params.proxy_url = options.proxy_url;
    return apiClient.get<OAuthStartResponse>(`/${provider}-auth-url`, {
      params
    });
  },

  getAuthStatus: (state: string) =>
    apiClient.get<{ status: 'ok' | 'wait' | 'error'; error?: string }>(`/get-auth-status`, {
      params: { state }
    }),

  submitCallback: (provider: OAuthProvider, redirectUrl: string) =>
    apiClient.post<OAuthCallbackResponse>('/oauth-callback', {
      provider,
      redirect_url: redirectUrl
    }),
};
