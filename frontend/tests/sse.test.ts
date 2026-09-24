import { describe, expect, it } from 'vitest';

import { parseSSEEvent } from '@/lib/api/sse';

describe('parseSSEEvent', () => {
  it('validates meta payloads', () => {
    const ev = parseSSEEvent(
      'meta',
      JSON.stringify({
        seq: 1,
        query_id: 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11',
        prompt_version: 'grounded-v1',
        abstained: false,
      }),
    );
    expect(ev?.event).toBe('meta');
    if (ev?.event === 'meta') {
      expect(ev.data.query_id).toBe('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11');
    }
  });

  it('rejects invalid citation payload', () => {
    expect(() => parseSSEEvent('citation', JSON.stringify({ seq: 1, chunk_id: 'nope' }))).toThrow();
  });
});
