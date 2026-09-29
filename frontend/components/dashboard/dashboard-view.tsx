'use client';

import { CalendarRangeIcon, CircleAlertIcon, GlobeIcon, RotateCw } from 'lucide-react';
import { useMemo, useState } from 'react';

import { FeedbackSeries } from '@/components/dashboard/components/feedback-series';
import { KnowledgeGaps } from '@/components/dashboard/components/knowledge-gaps';
import { OpsLinks } from '@/components/dashboard/components/ops-links';
import { OverviewMetrics } from '@/components/dashboard/components/overview-metrics';
import { errorMessage, formatWhen, freshnessLabel } from '@/components/dashboard/utils/format';
import {
  browserTimeZone,
  buildRangeFilters,
  type RangePreset,
} from '@/components/dashboard/utils/range';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';
import { useAuth } from '@/lib/auth-context';
import {
  useDashboardFeedbackSeries,
  useDashboardKnowledgeGaps,
  useDashboardSummary,
} from '@/lib/query/dashboard';

const GAP_PAGE_SIZE = 20;

export function DashboardView() {
  const { user } = useAuth();
  const isAdmin = user?.role === 'admin';
  const tz = useMemo(() => browserTimeZone(), []);
  const [preset, setPreset] = useState<RangePreset>('7d');
  const [gapOffset, setGapOffset] = useState(0);

  const filters = useMemo(() => buildRangeFilters(preset, tz), [preset, tz]);
  const gapFilters = useMemo(
    () => ({ ...filters, limit: GAP_PAGE_SIZE, offset: gapOffset }),
    [filters, gapOffset],
  );

  const summary = useDashboardSummary(filters);
  const series = useDashboardFeedbackSeries(filters);
  const gaps = useDashboardKnowledgeGaps(gapFilters);

  const loading = summary.isPending || series.isPending || gaps.isPending;
  const fetching = summary.isFetching || series.isFetching || gaps.isFetching;
  const err = summary.error ?? series.error ?? gaps.error;

  function onPresetChange(value: string | null) {
    if (value === '7d' || value === '30d' || value === '90d') {
      setPreset(value);
      setGapOffset(0);
    }
  }

  async function refresh() {
    await Promise.all([summary.refetch(), series.refetch(), gaps.refetch()]);
  }

  return (
    <section className='@container min-w-0 space-y-6'>
      <div className='flex min-w-0 flex-col gap-1.5'>
        <div className='flex min-w-0 flex-wrap items-center justify-between gap-3'>
          <p className='inline-flex items-center gap-1.5 text-sm text-muted-foreground'>
            <GlobeIcon
              aria-hidden
              className='size-3.5 shrink-0'
            />
            {tz}
          </p>
          <div className='flex items-center gap-1'>
            <Select
              value={preset}
              onValueChange={onPresetChange}
            >
              <SelectTrigger
                aria-label='Time range'
                className='w-35'
              >
                <CalendarRangeIcon
                  aria-hidden
                  className='size-4 text-muted-foreground'
                />
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value='7d'>Last 7 days</SelectItem>
                <SelectItem value='30d'>Last 30 days</SelectItem>
                <SelectItem value='90d'>Last 90 days</SelectItem>
              </SelectContent>
            </Select>
            <Button
              type='button'
              variant='ghost'
              size='icon'
              aria-label='Refresh'
              onClick={() => void refresh()}
              disabled={loading}
            >
              <RotateCw className={fetching ? 'animate-spin' : undefined} />
            </Button>
          </div>
        </div>
        <p className='text-xs text-muted-foreground'>
          {formatWhen(filters.from, tz)} – {formatWhen(filters.to, tz)}
          {summary.data ? (
            <span aria-live='polite'>{` · ${freshnessLabel(summary.data.generated_at)}`}</span>
          ) : null}
          {` · Live queries only · rates need ≥${summary.data?.min_sample ?? 10} ratings`}
        </p>
      </div>

      {err ? (
        <Alert variant='destructive'>
          <CircleAlertIcon />
          <AlertTitle>Could not load dashboard</AlertTitle>
          <AlertDescription>{errorMessage(err)}</AlertDescription>
        </Alert>
      ) : null}

      {loading && !summary.data ? (
        <div className='min-w-0 overflow-hidden rounded-xl bg-foreground/10 ring-1 ring-foreground/10'>
          <div className='grid grid-cols-1 gap-px bg-foreground/10 @md:grid-cols-2 @4xl:grid-cols-4'>
            {Array.from({ length: 4 }, (_, i) => (
              <div
                key={i}
                className='space-y-3 bg-background p-5'
              >
                <Skeleton className='h-3 w-24' />
                <Skeleton className='h-8 w-16' />
                <Skeleton className='h-3 w-32' />
              </div>
            ))}
          </div>
        </div>
      ) : summary.data ? (
        <div aria-busy={summary.isPlaceholderData}>
          <OverviewMetrics data={summary.data} />
        </div>
      ) : null}

      <FeedbackSeries
        series={series.data}
        tz={tz}
        isPending={series.isPending}
        isPlaceholderData={series.isPlaceholderData}
      />

      <KnowledgeGaps
        data={gaps.data}
        isPending={gaps.isPending}
        isPlaceholderData={gaps.isPlaceholderData}
        isFetching={gaps.isFetching}
        isAdmin={isAdmin}
        tz={tz}
        offset={gapOffset}
        pageSize={GAP_PAGE_SIZE}
        onOffsetChange={setGapOffset}
      />

      <OpsLinks isAdmin={isAdmin} />
    </section>
  );
}
