import { ApiError } from '@/lib/api';

export function formatPercent(
  rate: number | null | undefined,
  sufficient: boolean,
  minSample: number,
): string {
  if (!sufficient || rate == null) {
    return `n/a (< ${minSample} samples)`;
  }
  return `${(rate * 100).toFixed(0)}%`;
}

export function formatMs(value: number | null | undefined): string {
  if (value == null) return '—';
  if (value >= 1000) return `${(value / 1000).toFixed(1)} s`;
  return `${Math.round(value)} ms`;
}

export function formatUsd(value: number): string {
  if (value === 0) return '$0';
  if (value < 0.01) return `$${value.toFixed(4)}`;
  return `$${value.toFixed(2)}`;
}

export function formatWhen(iso: string, tz: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
    timeZone: tz,
  }).format(d);
}

export function formatDay(iso: string, tz: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return new Intl.DateTimeFormat(undefined, {
    month: 'short',
    day: 'numeric',
    timeZone: tz,
  }).format(d);
}

export function freshnessLabel(generatedAt: string): string {
  const t = new Date(generatedAt).getTime();
  if (Number.isNaN(t)) return 'Freshness unknown';
  const sec = Math.max(0, Math.round((Date.now() - t) / 1000));
  if (sec < 5) return 'Just updated';
  if (sec < 60) return `Updated ${sec}s ago`;
  const min = Math.round(sec / 60);
  return `Updated ${min}m ago`;
}

export function errorMessage(err: unknown): string {
  if (err instanceof ApiError) return err.message || err.code;
  if (err instanceof Error) return err.message;
  return 'Failed to load dashboard';
}
