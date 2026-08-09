import { describe, expect, it } from 'vitest';

import { getPublicEnv } from '@/lib/env';

describe('getPublicEnv', () => {
  it('defaults API base URL', () => {
    const env = getPublicEnv();
    expect(env.apiBaseUrl).toBe('http://localhost:8080');
  });
});
