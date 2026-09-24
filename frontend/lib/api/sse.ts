import { z } from 'zod';

import type { components } from './schema';

export type QuerySSEMeta = components['schemas']['QuerySSEMeta'];
export type QuerySSEToken = components['schemas']['QuerySSEToken'];
export type QuerySSECitation = components['schemas']['QuerySSECitation'];
export type QuerySSEDone = components['schemas']['QuerySSEDone'];
export type QuerySSEError = components['schemas']['QuerySSEError'];

export const querySSEMetaSchema = z.object({
  seq: z.number(),
  query_id: z.string().uuid(),
  prompt_version: z.string(),
  abstained: z.boolean(),
  answerability_score: z.number().optional(),
  context_coverage: z.number().optional(),
  selected_count: z.number().optional(),
  abstain_reason: z.enum(['no_context', 'low_coverage', 'low_score']).optional(),
});

export const querySSETokenSchema = z.object({
  seq: z.number(),
  text: z.string(),
});

export const querySSECitationSchema = z.object({
  seq: z.number(),
  chunk_id: z.string().uuid(),
  document_id: z.string().uuid(),
  title: z.string(),
  heading_path: z.string(),
  snippet: z.string(),
});

export const querySSEDoneSchema = z.object({
  seq: z.number(),
  status: z.enum(['completed', 'failed', 'cancelled']),
  prompt_tokens: z.number(),
  completion_tokens: z.number(),
  latency_ms: z.number(),
  answerability_score: z.number().optional(),
  abstained: z.boolean().optional(),
  citation_correctness: z.number().optional(),
  citations_emitted: z.number().optional(),
  citations_discarded: z.number().optional(),
});

export const querySSEErrorSchema = z.object({
  seq: z.number(),
  code: z.string(),
  message: z.string(),
});

export type SSEEvent =
  | { event: 'meta'; data: QuerySSEMeta }
  | { event: 'token'; data: QuerySSEToken }
  | { event: 'citation'; data: QuerySSECitation }
  | { event: 'done'; data: QuerySSEDone }
  | { event: 'error'; data: QuerySSEError };

export function parseSSEEvent(event: string, rawData: string): SSEEvent | null {
  let json: unknown;
  try {
    json = JSON.parse(rawData);
  } catch {
    return null;
  }
  switch (event) {
    case 'meta': {
      const data = querySSEMetaSchema.parse(json);
      return { event, data };
    }
    case 'token': {
      const data = querySSETokenSchema.parse(json);
      return { event, data };
    }
    case 'citation': {
      const data = querySSECitationSchema.parse(json);
      return { event, data };
    }
    case 'done': {
      const data = querySSEDoneSchema.parse(json);
      return { event, data };
    }
    case 'error': {
      const data = querySSEErrorSchema.parse(json);
      return { event, data };
    }
    default:
      return null;
  }
}
