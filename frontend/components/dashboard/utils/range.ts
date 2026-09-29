import type { DashboardRangeFilters } from '@/lib/query/dashboard';

export type RangePreset = '7d' | '30d' | '90d';

const PRESET_DAYS: Record<RangePreset, number> = {
  '7d': 7,
  '30d': 30,
  '90d': 90,
};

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
  const days = PRESET_DAYS[preset];
  const to = now;
  const from = new Date(to.getTime() - days * 24 * 60 * 60 * 1000);
  return {
    from: from.toISOString(),
    to: to.toISOString(),
    tz,
  };
}
