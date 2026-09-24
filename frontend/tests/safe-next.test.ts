import { describe, expect, it } from 'vitest';

import { safeNextPath } from '@/lib/safe-next';

describe('safeNextPath', () => {
  it('allows relative paths', () => {
    expect(safeNextPath('/admin/ingest')).toBe('/admin/ingest');
  });
  it('rejects open redirects', () => {
    expect(safeNextPath('https://evil.test')).toBe('/');
    expect(safeNextPath('//evil.test')).toBe('/');
    expect(safeNextPath(null)).toBe('/');
  });
});
