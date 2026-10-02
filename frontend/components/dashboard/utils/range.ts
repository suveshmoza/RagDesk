import type { DashboardRangeFilters } from '@/lib/query/dashboard';

export type RangePreset = '24h' | '7d' | '30d';

const DAY_MS = 24 * 60 * 60 * 1000;

export const RANGE_PRESETS: Record<RangePreset, { label: string; days: number; slots: number }> = {
  '24h': { label: 'Last 24 hours', days: 1, slots: 2 },
  '7d': { label: 'Last 7 days', days: 7, slots: 7 },
  '30d': { label: 'Last 30 days', days: 30, slots: 30 },
};

export function isRangePreset(value: unknown): value is RangePreset {
  return typeof value === 'string' && value in RANGE_PRESETS;
}

export function browserTimeZone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
  } catch {
    return 'UTC';
  }
}

export function buildRangeFilters(
  preset: RangePreset,
  tz: string,
  now = new Date(),
): DashboardRangeFilters {
  const from = new Date(now.getTime() - RANGE_PRESETS[preset].days * DAY_MS);
  return {
    from: from.toISOString(),
    to: now.toISOString(),
    tz,
  };
}

/** Calendar day (YYYY-MM-DD) of an instant in the given time zone. */
export function dayKey(iso: string | Date, tz: string): string {
  return new Intl.DateTimeFormat('en-CA', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    timeZone: tz,
  }).format(new Date(iso));
}

/** The calendar days a range covers, oldest first, ending on the day of `to`. */
export function rangeDays(preset: RangePreset, to: string): Date[] {
  const end = new Date(to).getTime();
  const { slots } = RANGE_PRESETS[preset];
  return Array.from({ length: slots }, (_, i) => new Date(end - (slots - 1 - i) * DAY_MS));
}
