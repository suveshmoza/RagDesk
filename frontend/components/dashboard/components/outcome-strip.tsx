'use client';

import { useState } from 'react';

import { formatCount, share } from '@/components/dashboard/utils/format';
import { Card } from '@/components/ui/card';
import type { DashboardSummary } from '@/lib/api';
import { cn } from '@/lib/utils';

import { CardHead, Swatch } from './parts';

/** Above this many queries each bar stands for a group, so the strip still fits on a phone. */
const MAX_BARS = 60;

type Outcome = 'Answered' | 'Abstained' | 'Failed' | 'Cancelled' | 'Streaming';

export function OutcomeStrip({
  volume,
  className,
}: {
  volume: DashboardSummary['query_volume'];
  className?: string;
}) {
  const [highlight, setHighlight] = useState<Outcome | null>(null);
  const outcomes: { label: Outcome; value: number; fill: string }[] = [
    { label: 'Answered', value: volume.answered, fill: 'bg-pri' },
    { label: 'Abstained', value: volume.abstained, fill: 'bg-warn' },
    { label: 'Failed', value: volume.failed, fill: 'bg-bad' },
    { label: 'Cancelled', value: volume.cancelled, fill: 'bg-idle' },
    { label: 'Streaming', value: volume.streaming, fill: 'bg-pri2' },
  ];
  const total = volume.total;
  const perBar = Math.max(1, Math.ceil(total / MAX_BARS));
  const bars = outcomes.flatMap((o) =>
    Array.from({ length: o.value > 0 ? Math.max(1, Math.round(o.value / perBar)) : 0 }, () => o),
  );
  const toggle = (label: Outcome) => setHighlight((h) => (h === label ? null : label));

  return (
    <Card
      variant='panel'
      role='region'
      aria-labelledby='dash-outcomes'
      className={className}
    >
      <CardHead
        id='dash-outcomes'
        title='Every query, by outcome'
        description={
          perBar === 1
            ? 'One bar per live query in the range.'
            : `Each bar is about ${perBar} live queries in the range.`
        }
      />
      <div
        role='img'
        aria-label={`Query outcomes: ${outcomes.map((o) => `${o.value} ${o.label.toLowerCase()}`).join(', ')}`}
        className={cn(
          'mt-1.5 mb-3.5 flex h-21 items-stretch',
          bars.length > 40 ? 'gap-0.5' : 'gap-1',
        )}
      >
        {bars.length === 0 ? (
          <span className='flex flex-1 items-center justify-center rounded-full bg-hatch text-meta text-mute opacity-70'>
            No queries in this range
          </span>
        ) : (
          bars.map((o, index) => (
            <i
              key={index}
              className={cn(
                'min-w-0.5 flex-1 rounded-full transition-opacity duration-200',
                o.fill,
                highlight && highlight !== o.label && 'opacity-16',
              )}
            />
          ))
        )}
      </div>
      <div className='mb-3.5 flex flex-wrap gap-1 text-meta'>
        {outcomes.map((o) => (
          <button
            key={o.label}
            type='button'
            aria-pressed={highlight === o.label}
            onClick={() => toggle(o.label)}
            className='inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 font-medium text-mute outline-none hover:bg-hover hover:text-ink focus-visible:outline-2 focus-visible:outline-pri focus-visible:outline-solid aria-pressed:bg-pri-soft aria-pressed:text-pri'
          >
            <Swatch className={cn('rounded-full', o.fill)} />
            {o.label}
          </button>
        ))}
      </div>
      <div className='grid grid-cols-[repeat(auto-fit,minmax(130px,1fr))] border-t border-line'>
        {outcomes.map((o) => (
          <button
            key={o.label}
            type='button'
            aria-pressed={highlight === o.label}
            onClick={() => toggle(o.label)}
            className='mt-1.5 mr-1.5 -ml-3 block rounded-xl px-3 py-3.5 text-left outline-none hover:bg-hover focus-visible:outline-2 focus-visible:outline-pri focus-visible:outline-solid aria-pressed:bg-hover'
          >
            <b className='block font-heading text-[26px]/[1.1] font-bold'>{formatCount(o.value)}</b>
            <span className='text-meta text-mute'>{o.label}</span>{' '}
            <em className='text-xs text-mute not-italic'>{share(o.value, total)}</em>
          </button>
        ))}
      </div>
    </Card>
  );
}
