import { apiClient } from './client';

export interface ProxyTestResult {
    ok: boolean;
    ip?: string;
    latency_ms?: number;
    error?: string;
}

export const proxyTestApi = {
    test: (proxyUrl: string) =>
        apiClient.post<ProxyTestResult>('/proxy-test', { proxy_url: proxyUrl }),
};
