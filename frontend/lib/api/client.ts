import { getPublicEnv } from '@/lib/env';

import { ApiError } from './errors';

const CSRF_COOKIE = 'ragdesk_csrf';
const DEFAULT_TIMEOUT_MS = 30_000;

export function apiUrl(path: string): string {
  const base = getPublicEnv().apiBaseUrl;
  const p = path.startsWith('/') ? path : `/${path}`;
  return `${base}${p}`;
}

export function readCsrfToken(): string | undefined {
  if (typeof document === 'undefined') {
    return undefined;
  }
  const match = document.cookie.match(new RegExp(`(?:^|; )${CSRF_COOKIE}=([^;]*)`));
  return match ? decodeURIComponent(match[1]) : undefined;
}

export function newRequestId(): string {
  if (typeof crypto !== 'undefined' && 'randomUUID' in crypto) {
    return crypto.randomUUID();
  }
  return `req-${Date.now()}-${Math.random().toString(16).slice(2)}`;
}

export type RequestOptions = {
  method?: string;
  body?: BodyInit | null;
  headers?: Record<string, string>;
  timeoutMs?: number;
  signal?: AbortSignal;
  /** When true, skip CSRF header (safe GETs). */
  skipCsrf?: boolean;
  /** Parse JSON body; default true for non-204. */
  json?: boolean;
};

async function parseError(res: Response, requestId: string): Promise<ApiError> {
  let code = res.statusText || 'error';
  try {
    const data = (await res.json()) as { error?: string };
    if (data.error) {
      code = data.error;
    }
  } catch {
    // ignore
  }
  return new ApiError(
    res.status,
    code,
    code,
    requestId || res.headers.get('X-Request-ID') || undefined,
  );
}

export async function apiFetch<T = unknown>(path: string, opts: RequestOptions = {}): Promise<T> {
  const method = (opts.method || 'GET').toUpperCase();
  const requestId = newRequestId();
  const headers: Record<string, string> = {
    Accept: 'application/json',
    'X-Request-ID': requestId,
    ...opts.headers,
  };

  const mutating = method !== 'GET' && method !== 'HEAD' && method !== 'OPTIONS';
  if (mutating && !opts.skipCsrf) {
    const csrf = readCsrfToken();
    if (csrf) {
      headers['X-CSRF-Token'] = csrf;
    }
  }

  if (opts.body && !(opts.body instanceof FormData) && !headers['Content-Type']) {
    headers['Content-Type'] = 'application/json';
  }

  const timeoutMs = opts.timeoutMs ?? DEFAULT_TIMEOUT_MS;
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  const onAbort = () => controller.abort();
  if (opts.signal) {
    if (opts.signal.aborted) {
      controller.abort();
    } else {
      opts.signal.addEventListener('abort', onAbort, { once: true });
    }
  }

  try {
    const res = await fetch(apiUrl(path), {
      method,
      headers,
      body: opts.body,
      credentials: 'include',
      signal: controller.signal,
    });

    if (!res.ok) {
      throw await parseError(res, requestId);
    }

    if (res.status === 204 || opts.json === false) {
      return undefined as T;
    }
    const ct = res.headers.get('Content-Type') || '';
    if (!ct.includes('application/json')) {
      return undefined as T;
    }
    return (await res.json()) as T;
  } catch (err) {
    if (err instanceof ApiError) {
      throw err;
    }
    if (err instanceof DOMException && err.name === 'AbortError') {
      throw new ApiError(0, 'aborted', 'request aborted', requestId);
    }
    throw new ApiError(
      0,
      'network_error',
      err instanceof Error ? err.message : 'network error',
      requestId,
    );
  } finally {
    clearTimeout(timer);
    opts.signal?.removeEventListener('abort', onAbort);
  }
}
