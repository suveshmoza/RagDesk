import { ApiError } from '@/lib/api';

export function pct(rate: number): string {
  return `${Math.round(rate * 100)}%`;
}

/** Share of `part` in `total` as a whole percentage, or "0%" when there is nothing yet. */
export function share(part: number, total: number): string {
  return total > 0 ? pct(part / total) : '0%';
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

export function formatCount(value: number): string {
  return value.toLocaleString();
}

export function formatWhen(iso: string, tz: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return new Intl.DateTimeFormat(undefined, {
    day: 'numeric',
    month: 'short',
    hour: 'numeric',
    minute: '2-digit',
    timeZone: tz,
  }).format(d);
}

export function formatDay(iso: string | Date, tz: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return String(iso);
  return new Intl.DateTimeFormat(undefined, {
    day: 'numeric',
    month: 'short',
    timeZone: tz,
  }).format(d);
}

export function formatRange(from: string, to: string, tz: string): string {
  const year = new Intl.DateTimeFormat(undefined, { year: 'numeric', timeZone: tz }).format(
    new Date(to),
  );
  return `${formatDay(from, tz)} – ${formatDay(to, tz)} ${year}`;
}

export function formatTime(iso: string, tz: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return new Intl.DateTimeFormat(undefined, {
    hour: 'numeric',
    minute: '2-digit',
    timeZone: tz,
  }).format(d);
}

export function errorMessage(err: unknown): string {
  if (err instanceof ApiError) return err.message || err.code;
  if (err instanceof Error) return err.message;
  return 'Failed to load dashboard';
}
