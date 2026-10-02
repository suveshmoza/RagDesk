'use client';

import { ArrowUpRightIcon } from 'lucide-react';
import type { ReactNode } from 'react';

import { DASHBOARD_THRESHOLDS } from '@/components/dashboard/config';
import { formatCount, formatMs } from '@/components/dashboard/utils/format';
import { Badge } from '@/components/ui/badge';
import type { DashboardSummary } from '@/lib/api';
import { cn } from '@/lib/utils';

import { Track } from './parts';

export type DrillTopic = 'queries' | 'feedback' | 'abstention' | 'latency';

export function KpiCards({
  data,
  onOpen,
}: {
  data: DashboardSummary;
  onOpen: (topic: DrillTopic, opener: HTMLElement) => void;
}) {
  const { query_volume: volume, feedback, abstention, latency, min_sample: minSample } = data;
  const upRate = feedback.sufficient_sample ? feedback.thumbs_up_rate : null;
  const abstainRate = abstention.sufficient_sample ? abstention.abstention_rate : null;
  const p95 = latency.p95_ms ?? null;
  const seconds = p95 != null && p95 >= 1000;

  return (
    <>
      <KpiCard
        hero
        label='Live queries'
        onOpen={(el) => onOpen('queries', el)}
        value={<CountUp value={volume.total} />}
        footer={
          <>
            <Badge variant='hero'>{formatCount(volume.completed)} completed</Badge>
            <Badge variant='hero'>{formatCount(volume.failed)} failed</Badge>
          </>
        }
      />
      <KpiCard
        label='Thumbs-up rate'
        onOpen={(el) => onOpen('feedback', el)}
        value={
          upRate == null ? (
            '—'
          ) : (
            <CountUp
              value={upRate * 100}
              suffix='%'
            />
          )
        }
        footer={
          feedback.sufficient_sample ? (
            <>
              <Badge variant='ok'>Enough data</Badge>
              {formatCount(feedback.rated_count)} ratings
            </>
          ) : (
            <NotEnough
              have={feedback.rated_count}
              need={minSample}
            />
          )
        }
      />
      <KpiCard
        label='Abstention rate'
        onOpen={(el) => onOpen('abstention', el)}
        value={
          abstainRate == null ? (
            '—'
          ) : (
            <CountUp
              value={abstainRate * 100}
              suffix='%'
            />
          )
        }
        footer={
          abstainRate == null ? (
            <NotEnough
              have={abstention.completed_count}
              need={minSample}
            />
          ) : (
            <>
              {abstainRate > DASHBOARD_THRESHOLDS.abstentionHighRate ? (
                <Badge variant='warn'>High</Badge>
              ) : (
                <Badge variant='ok'>Healthy</Badge>
              )}
              {formatCount(abstention.abstained_count)} of {formatCount(abstention.completed_count)}{' '}
              completed
            </>
          )
        }
      />
      <KpiCard
        label='Latency p95'
        onOpen={(el) => onOpen('latency', el)}
        value={
          p95 == null ? (
            '—'
          ) : (
            <CountUp
              value={seconds ? p95 / 1000 : p95}
              decimals={seconds ? 1 : 0}
            />
          )
        }
        unit={p95 == null ? undefined : seconds ? 's' : 'ms'}
        footer={
          p95 == null ? (
            'No completed queries yet'
          ) : (
            <>
              {p95 > DASHBOARD_THRESHOLDS.latencySlowMs ? (
                <Badge variant='bad'>Slow</Badge>
              ) : (
                <Badge variant='ok'>Fast</Badge>
              )}
              median {formatMs(latency.p50_ms)}
            </>
          )
        }
      />
    </>
  );
}

function CountUp({
  value,
  decimals = 0,
  suffix = '',
}: {
  value: number;
  decimals?: number;
  suffix?: string;
}) {
  return (
    <>
      {value.toLocaleString(undefined, {
        minimumFractionDigits: decimals,
        maximumFractionDigits: decimals,
      })}
      {suffix}
    </>
  );
}

function NotEnough({ have, need }: { have: number; need: number }) {
  return (
    <>
      <Badge variant='idle'>Not enough data</Badge>
      <Track value={need > 0 ? have / need : 0} />
      <span>
        {Math.min(have, need)}/{need}
      </span>
    </>
  );
}

function KpiCard({
  label,
  value,
  unit,
  footer,
  hero = false,
  onOpen,
}: {
  label: string;
  value: ReactNode;
  unit?: string;
  footer: ReactNode;
  hero?: boolean;
  onOpen: (opener: HTMLElement) => void;
}) {
  return (
    <button
      type='button'
      onClick={(e) => onOpen(e.currentTarget)}
      className={cn(
        'group relative col-span-3 flex flex-col overflow-hidden rounded-card p-5 text-left shadow-card transition-[translate,scale] duration-150 ease-[cubic-bezier(0.23,1,0.32,1)] outline-none active:scale-[0.97] active:duration-100 fine-hover:hover:-translate-y-0.75 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-pri focus-visible:outline-solid max-wide:col-span-6 max-narrow:col-span-12',
        hero
          ? 'bg-grad-hero text-on-grad after:pointer-events-none after:absolute after:inset-0 after:bg-hero-grid *:relative *:z-1'
          : 'bg-surf text-ink',
      )}
    >
      <span className='mb-3.5 flex items-center justify-between font-semibold'>
        {label}
        <span
          aria-hidden
          className={cn(
            'grid size-8.5 place-items-center rounded-full',
            hero
              ? 'bg-on-grad text-deep'
              : 'border border-line text-ink transition-[background-color,border-color,color] duration-150 ease-[cubic-bezier(0.23,1,0.32,1)] fine-hover:group-hover:border-transparent fine-hover:group-hover:bg-pri fine-hover:group-hover:text-on-grad',
          )}
        >
          <ArrowUpRightIcon className='size-4' />
        </span>
      </span>
      <span className='font-heading text-kpi font-bold tracking-tight tabular-nums'>
        {value}
        {unit ? (
          <small
            className={cn(
              'ml-1 font-sans text-[15px] font-medium tracking-normal',
              hero ? 'text-on-hero-mute' : 'text-mute',
            )}
          >
            {unit}
          </small>
        ) : null}
      </span>
      <span
        className={cn(
          'mt-auto flex flex-wrap items-center gap-2 pt-4 text-meta',
          hero ? 'text-on-hero-mute' : 'text-mute',
        )}
      >
        {footer}
      </span>
      <span className='sr-only'>Open details</span>
    </button>
  );
}
