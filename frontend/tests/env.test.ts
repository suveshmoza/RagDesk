import { afterEach, describe, expect, it, vi } from 'vitest';

import { getPublicEnv } from '@/lib/env';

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
