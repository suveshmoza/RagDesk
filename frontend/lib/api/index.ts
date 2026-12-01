import { apiFetch, apiUrl, newRequestId, readCsrfToken } from './client';
import { ApiError } from './errors';
import type { components } from './schema';
import { parseSSEEvent, type SSEEvent } from './sse';

export type { SSEEvent } from './sse';
export type {
  QuerySSECitation,
  QuerySSEDone,
  QuerySSEError,
  QuerySSEMeta,
  QuerySSEToken,
} from './sse';
export { ApiError, isUnauthorized, isForbidden } from './errors';
export { apiFetch, apiUrl, readCsrfToken } from './client';

export type LoginRequest = components['schemas']['LoginRequest'];
export type LoginResponse = components['schemas']['LoginResponse'];
export type MeResponse = components['schemas']['MeResponse'];
export type User = components['schemas']['User'];
export type CreateQueryRequest = components['schemas']['CreateQueryRequest'];
export type FeedbackRequest = components['schemas']['FeedbackRequest'];
export type FeedbackResponse = components['schemas']['FeedbackResponse'];
export type Document = components['schemas']['Document'];
export type DocumentList = components['schemas']['DocumentList'];
export type DocumentAccepted = components['schemas']['DocumentAccepted'];
export type DashboardSummary = components['schemas']['DashboardSummary'];
export type DashboardFeedbackSeries = components['schemas']['DashboardFeedbackSeries'];
export type DashboardKnowledgeGaps = components['schemas']['DashboardKnowledgeGaps'];
export type DashboardRange = components['schemas']['DashboardRange'];

export type DashboardQueryParams = {
  from: string;
  to: string;
  tz: string;
};

function dashboardQueryString(params: DashboardQueryParams): string {
  const q = new URLSearchParams();
  q.set('from', params.from);
  q.set('to', params.to);
  q.set('tz', params.tz);
  return q.toString();
}

export async function getDashboardSummary(params: DashboardQueryParams): Promise<DashboardSummary> {
  const qs = dashboardQueryString(params);
  return apiFetch<DashboardSummary>(`/api/v1/dashboard/summary?${qs}`);
}

export async function getDashboardFeedbackSeries(
  params: DashboardQueryParams,
): Promise<DashboardFeedbackSeries> {
  const qs = dashboardQueryString(params);
  return apiFetch<DashboardFeedbackSeries>(`/api/v1/dashboard/feedback-series?${qs}`);
}

export async function getDashboardKnowledgeGaps(
  params: DashboardQueryParams & { limit?: number; offset?: number },
): Promise<DashboardKnowledgeGaps> {
  const q = new URLSearchParams();
  q.set('from', params.from);
  q.set('to', params.to);
  q.set('tz', params.tz);
  if (params.limit !== undefined) q.set('limit', String(params.limit));
  if (params.offset !== undefined) q.set('offset', String(params.offset));
  return apiFetch<DashboardKnowledgeGaps>(`/api/v1/dashboard/knowledge-gaps?${q.toString()}`);
}

export async function login(body: LoginRequest): Promise<LoginResponse> {
  return apiFetch<LoginResponse>('/api/v1/auth/login', {
    method: 'POST',
    body: JSON.stringify(body),
    skipCsrf: true,
  });
}

export async function me(): Promise<MeResponse> {
  return apiFetch<MeResponse>('/api/v1/auth/me');
}

export async function logout(): Promise<void> {
  await apiFetch<void>('/api/v1/auth/logout', { method: 'POST', json: false });
}

export async function putFeedback(
  queryId: string,
  body: FeedbackRequest,
): Promise<FeedbackResponse> {
  return apiFetch<FeedbackResponse>(`/api/v1/queries/${queryId}/feedback`, {
    method: 'PUT',
    body: JSON.stringify(body),
  });
}

export async function listDocuments(params?: {
  status?: string;
  limit?: number;
  cursor?: string;
}): Promise<DocumentList> {
  const q = new URLSearchParams();
  if (params?.status) q.set('status', params.status);
  if (params?.limit) q.set('limit', String(params.limit));
  if (params?.cursor) q.set('cursor', params.cursor);
  const qs = q.toString();
  return apiFetch<DocumentList>(`/api/v1/admin/documents${qs ? `?${qs}` : ''}`);
}

export async function getDocument(id: string, includeContent = false): Promise<Document> {
  const q = includeContent ? '?include_content=1' : '';
  return apiFetch<Document>(`/api/v1/documents/${id}${q}`);
}

export async function uploadDocument(file: File, title?: string): Promise<DocumentAccepted> {
  const form = new FormData();
  form.append('file', file);
  if (title) form.append('title', title);
  return apiFetch<DocumentAccepted>('/api/v1/admin/documents', {
    method: 'POST',
    body: form,
    timeoutMs: 120_000,
  });
}

export async function deleteDocument(
  id: string,
): Promise<{ document_id: string; job_id?: string }> {
  return apiFetch(`/api/v1/admin/documents/${id}`, { method: 'DELETE' });
}

export async function retryDocument(id: string): Promise<DocumentAccepted> {
  return apiFetch<DocumentAccepted>(`/api/v1/admin/documents/${id}/retry`, { method: 'POST' });
}

export type StreamQueryHandlers = {
  onEvent: (ev: SSEEvent) => void;
  signal?: AbortSignal;
};

async function consumeQuerySSE(res: Response, requestId: string, handlers: StreamQueryHandlers) {
  if (!res.ok) {
    let code = res.statusText;
    try {
      const data: unknown = await res.json();
      if (
        data &&
        typeof data === 'object' &&
        'error' in data &&
        typeof (data as { error: unknown }).error === 'string'
      ) {
        code = (data as { error: string }).error;
      }
    } catch {
      // ignore
    }
    throw new ApiError(res.status, code, code, requestId);
  }
  if (!res.body) {
    throw new ApiError(res.status, 'empty_stream', 'empty response body', requestId);
  }

  const decoder = new TextDecoder();
  let buffer = '';
  let eventName = '';
  let dataLines: string[] = [];

  const flush = () => {
    if (!eventName && dataLines.length === 0) return;
    const raw = dataLines.join('\n');
    try {
      const parsed = parseSSEEvent(eventName, raw);
      if (parsed) handlers.onEvent(parsed);
    } catch {
      // Invalid payload: skip rather than crashing the stream UI.
    }
    eventName = '';
    dataLines = [];
  };

  for await (const value of res.body) {
    buffer += decoder.decode(value, { stream: true });
    const parts = buffer.split('\n');
    buffer = parts.pop() ?? '';
    for (const line of parts) {
      if (line === '') {
        flush();
        continue;
      }
      if (line.startsWith('event:')) {
        eventName = line.slice(6).trim();
        continue;
      }
      if (line.startsWith('data:')) {
        dataLines.push(line.slice(5).trimStart());
      }
    }
  }
  flush();
}

/** POST /queries and parse typed SSE until done/error or abort. */
export async function streamQuery(question: string, handlers: StreamQueryHandlers): Promise<void> {
  const requestId = newRequestId();
  const headers: Record<string, string> = {
    Accept: 'text/event-stream',
    'Content-Type': 'application/json',
    'X-Request-ID': requestId,
  };
  const csrf = readCsrfToken();
  if (csrf) headers['X-CSRF-Token'] = csrf;

  const res = await fetch(apiUrl('/api/v1/queries'), {
    method: 'POST',
    headers,
    credentials: 'include',
    body: JSON.stringify({ question } satisfies CreateQueryRequest),
    signal: handlers.signal,
  });

  await consumeQuerySSE(res, requestId, handlers);
}

/** POST /public/queries with embed Bearer token + parent origin. */
export async function streamPublicQuery(
  question: string,
  opts: { token: string; parentOrigin: string },
  handlers: StreamQueryHandlers,
): Promise<void> {
  const requestId = newRequestId();
  const res = await fetch(apiUrl('/api/v1/public/queries'), {
    method: 'POST',
    headers: {
      Accept: 'text/event-stream',
      'Content-Type': 'application/json',
      'X-Request-ID': requestId,
      Authorization: `Bearer ${opts.token}`,
      'X-Embed-Parent-Origin': opts.parentOrigin,
    },
    body: JSON.stringify({ question } satisfies CreateQueryRequest),
    signal: handlers.signal,
  });
  await consumeQuerySSE(res, requestId, handlers);
}

export type EmbedToken = components['schemas']['EmbedToken'];
export type EmbedTokenList = components['schemas']['EmbedTokenList'];
export type CreateEmbedTokenRequest = components['schemas']['CreateEmbedTokenRequest'];

export async function listEmbedTokens(): Promise<EmbedTokenList> {
  return apiFetch<EmbedTokenList>('/api/v1/admin/embed-tokens');
}

export async function createEmbedToken(body: CreateEmbedTokenRequest): Promise<EmbedToken> {
  return apiFetch<EmbedToken>('/api/v1/admin/embed-tokens', {
    method: 'POST',
    body: JSON.stringify(body),
  });
}

export async function revokeEmbedToken(id: string): Promise<EmbedToken> {
  return apiFetch<EmbedToken>(`/api/v1/admin/embed-tokens/${id}`, { method: 'DELETE' });
}
