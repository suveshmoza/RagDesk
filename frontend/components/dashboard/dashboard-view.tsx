'use client';

import { RotateCwIcon } from 'lucide-react';
import { useMemo, useRef, useState } from 'react';

import { CompletionGauge } from '@/components/dashboard/components/completion-gauge';
import { DrillDownDrawer } from '@/components/dashboard/components/drill-down-drawer';
import { EvalPlaceholder } from '@/components/dashboard/components/eval-placeholder';
import { FeedbackChart } from '@/components/dashboard/components/feedback-chart';
import { GAPS_HEADING_ID, KnowledgeGaps } from '@/components/dashboard/components/knowledge-gaps';
import { type DrillTopic, KpiCards } from '@/components/dashboard/components/kpi-cards';
import { OpsLinks } from '@/components/dashboard/components/ops-links';
import { OutcomeStrip } from '@/components/dashboard/components/outcome-strip';
import { RangeMenu } from '@/components/dashboard/components/range-menu';
import { RecommendationCard } from '@/components/dashboard/components/recommendation-card';
import { errorMessage, formatRange, formatTime } from '@/components/dashboard/utils/format';
import {
  browserTimeZone,
  buildRangeFilters,
  type RangePreset,
} from '@/components/dashboard/utils/range';
import { PageHeader } from '@/components/page-header';
import { TopBarActions } from '@/components/top-bar';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { useAuth } from '@/lib/auth-context';
import {
  useDashboardFeedbackSeries,
  useDashboardKnowledgeGaps,
  useDashboardSummary,
} from '@/lib/query/dashboard';
import { cn } from '@/lib/utils';

const GAP_PAGE_SIZE = 20;

export function DashboardView() {
  const { user } = useAuth();
  const isAdmin = user?.role === 'admin';
  const tz = useMemo(() => browserTimeZone(), []);
  const [preset, setPreset] = useState<RangePreset>('7d');
  const [now, setNow] = useState(() => new Date());
  const [gapOffset, setGapOffset] = useState(0);
  const [drill, setDrill] = useState<{ topic: DrillTopic | null; open: boolean }>({
    topic: null,
    open: false,
  });
  const openerRef = useRef<HTMLElement | null>(null);

  const filters = useMemo(() => buildRangeFilters(preset, tz, now), [preset, tz, now]);
  const gapFilters = useMemo(
    () => ({ ...filters, limit: GAP_PAGE_SIZE, offset: gapOffset }),
    [filters, gapOffset],
  );

  const summary = useDashboardSummary(filters);
  const series = useDashboardFeedbackSeries(filters);
  const gaps = useDashboardKnowledgeGaps(gapFilters);

  const fetching = summary.isFetching || series.isFetching || gaps.isFetching;
  const stale = summary.isPlaceholderData || series.isPlaceholderData;
  const err = summary.error ?? series.error ?? gaps.error;

  function changePreset(next: RangePreset) {
    setPreset(next);
    setGapOffset(0);
    setNow(new Date());
  }

  function openDrill(topic: DrillTopic, opener: HTMLElement) {
    openerRef.current = opener;
    setDrill({ topic, open: true });
  }

  function closeDrill() {
    setDrill((d) => ({ ...d, open: false }));
    const opener = openerRef.current;
    requestAnimationFrame(() => opener?.focus());
  }

  function jumpToGaps() {
    setDrill((d) => ({ ...d, open: false }));
    const section = document.getElementById(GAPS_HEADING_ID)?.closest<HTMLElement>('[role=region]');
    const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    requestAnimationFrame(() => {
      section?.scrollIntoView({ behavior: reduced ? 'auto' : 'smooth', block: 'start' });
      section?.focus({ preventScroll: true });
    });
  }

  return (
    <>
      <TopBarActions>
        <RangeMenu
          value={preset}
          onChange={changePreset}
        />
        <Button
          type='button'
          variant='surface'
          size='round'
          aria-label='Refresh data'
          disabled={fetching}
          onClick={() => setNow(new Date())}
        >
          <RotateCwIcon
            aria-hidden
            className={cn(fetching && 'animate-spin')}
          />
        </Button>
      </TopBarActions>

      <PageHeader
        title='Dashboard'
        description='How well RagDesk is answering questions from your knowledge base.'
        meta={
          <>
            <div>{formatRange(filters.from, filters.to, tz)}</div>
            <div>
              {tz}
              {summary.data ? ` · Updated ${formatTime(summary.data.generated_at, tz)}` : null}
            </div>
          </>
        }
      />

      {err ? (
        <p
          role='alert'
          className='mb-3 rounded-card bg-bad-bg px-5 py-4 text-bad'
        >
          <b className='font-semibold'>Couldn’t load the dashboard.</b> {errorMessage(err)}
        </p>
      ) : null}

      {summary.data ? (
        <div
          aria-busy={stale}
          className={cn(
            'grid grid-cols-12 gap-3 transition-opacity duration-150',
            stale && 'pointer-events-none opacity-50',
          )}
        >
          <KpiCards
            data={summary.data}
            onOpen={openDrill}
          />
          {series.data ? (
            <FeedbackChart
              series={series.data}
              preset={preset}
              to={filters.to}
              tz={tz}
              className='col-span-7 max-wide:col-span-12'
            />
          ) : (
            <Skeleton className='col-span-7 h-90 rounded-card max-wide:col-span-12' />
          )}
          <CompletionGauge
            volume={summary.data.query_volume}
            className='col-span-5 max-wide:col-span-12'
          />
          <OutcomeStrip
            volume={summary.data.query_volume}
            className='col-span-8 max-wide:col-span-12'
          />
          <RecommendationCard
            volume={summary.data.query_volume}
            onBreakdown={(el) => openDrill('queries', el)}
            onReviewGaps={() => jumpToGaps()}
            className='col-span-4 max-wide:col-span-12'
          />
          <KnowledgeGaps
            data={gaps.data}
            isPending={gaps.isPending}
            isFetching={gaps.isFetching}
            isAdmin={isAdmin}
            tz={tz}
            offset={gapOffset}
            pageSize={GAP_PAGE_SIZE}
            onOffsetChange={setGapOffset}
          />
          {isAdmin ? (
            <>
              <OpsLinks className='col-span-5 max-wide:col-span-12' />
              <EvalPlaceholder className='col-span-7 max-wide:col-span-12' />
            </>
          ) : null}
        </div>
      ) : summary.isPending ? (
        <div
          aria-busy
          className='grid grid-cols-12 gap-3'
        >
          {Array.from({ length: 4 }, (_, i) => (
            <Skeleton
              key={i}
              className='col-span-3 h-44 rounded-card max-wide:col-span-6 max-narrow:col-span-12'
            />
          ))}
          <Skeleton className='col-span-7 h-90 rounded-card max-wide:col-span-12' />
          <Skeleton className='col-span-5 h-90 rounded-card max-wide:col-span-12' />
        </div>
      ) : null}

      <DrillDownDrawer
        open={drill.open}
        topic={drill.topic}
        summary={summary.data}
        onClose={closeDrill}
        onAction={jumpToGaps}
      />
    </>
  );
}
