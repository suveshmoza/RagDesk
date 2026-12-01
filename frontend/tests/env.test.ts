import { afterEach, describe, expect, it, vi } from 'vitest';

import { getOpsLinks, getPublicEnv } from '@/lib/env';

afterEach(() => {
  vi.unstubAllEnvs();
});

describe('getPublicEnv', () => {
  it('defaults to same-origin empty base URL when unset', () => {
    vi.stubEnv('NEXT_PUBLIC_API_BASE_URL', '');
    expect(getPublicEnv().apiBaseUrl).toBe('');
  });

  it('strips trailing slash when set', () => {
    vi.stubEnv('NEXT_PUBLIC_API_BASE_URL', 'http://localhost:8080/');
    expect(getPublicEnv().apiBaseUrl).toBe('http://localhost:8080');
  });
});

describe('getOpsLinks', () => {
  it('defaults to local observe ports', () => {
    vi.stubEnv('NEXT_PUBLIC_OPS_GRAFANA_URL', '');
    vi.stubEnv('NEXT_PUBLIC_OPS_JAEGER_URL', '');
    vi.stubEnv('NEXT_PUBLIC_OPS_PROMETHEUS_URL', '');
    expect(getOpsLinks()).toEqual({
      grafana: 'http://127.0.0.1:3001',
      jaeger: 'http://127.0.0.1:16686',
      prometheus: 'http://127.0.0.1:9090',
    });
  });
});
