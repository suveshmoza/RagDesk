/**
 * Environment access for the Next.js app.
 * Browser-safe values must be prefixed with NEXT_PUBLIC_.
 * Server-only secrets must never be imported into client components.
 */

function required(name: string, value: string | undefined): string {
  if (!value || value.trim() === '') {
    throw new Error(`Missing required environment variable: ${name}`);
  }
  return value;
}

/**
 * Values safe to expose to the browser.
 * Empty `apiBaseUrl` means same-origin (Next.js rewrites `/api` → Go API).
 */
export function getPublicEnv() {
  const raw = process.env.NEXT_PUBLIC_API_BASE_URL;
  if (raw === undefined || raw.trim() === '') {
    return { apiBaseUrl: '' };
  }
  return { apiBaseUrl: raw.replace(/\/$/, '') };
}

/** Local observe UIs. Override with NEXT_PUBLIC_OPS_* when ports differ. */
export function getOpsLinks() {
  return {
    grafana: (process.env.NEXT_PUBLIC_OPS_GRAFANA_URL || 'http://127.0.0.1:3001').replace(
      /\/$/,
      '',
    ),
    jaeger: (process.env.NEXT_PUBLIC_OPS_JAEGER_URL || 'http://127.0.0.1:16686').replace(/\/$/, ''),
    prometheus: (process.env.NEXT_PUBLIC_OPS_PROMETHEUS_URL || 'http://127.0.0.1:9090').replace(
      /\/$/,
      '',
    ),
  };
}

/**
 * Server-only configuration. Import only from Server Components, route handlers,
 * or other server modules — never from `"use client"` files.
 */
export function getServerEnv() {
  return {
    ...getPublicEnv(),
    apiProxyTarget: (process.env.API_PROXY_TARGET || 'http://localhost:8080').replace(/\/$/, ''),
    sessionSecret: process.env.SESSION_SECRET,
  };
}

/** Strict server env used when secrets become mandatory. */
export function requireServerSecrets() {
  return {
    sessionSecret: required('SESSION_SECRET', process.env.SESSION_SECRET),
  };
}
