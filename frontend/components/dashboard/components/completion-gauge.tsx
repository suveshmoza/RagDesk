import { pct } from '@/components/dashboard/utils/format';
import { Card } from '@/components/ui/card';
import type { DashboardSummary } from '@/lib/api';

import { CardHead, Swatch } from './parts';

const ARC = 'M15 100A85 85 0 0 1 185 100';
const GAP = 1.2;

export function CompletionGauge({
  volume,
  className,
}: {
  volume: DashboardSummary['query_volume'];
  className?: string;
}) {
  const total = volume.total;
  const segments = [
    { label: 'Completed', value: volume.completed, stroke: 'stroke-pri', fill: 'bg-pri' },
    { label: 'Failed', value: volume.failed, stroke: 'stroke-bad', fill: 'bg-bad' },
    {
      label: 'Cancelled or streaming',
      value: volume.cancelled + volume.streaming,
      stroke: 'stroke-idle',
      fill: 'bg-idle',
    },
  ];
  const visible = segments.filter((s) => s.value > 0);
  const gap = visible.length > 1 ? GAP : 0;
  let offset = 0;
  const arcs = visible.map((s) => {
    const length = (s.value / total) * 100;
    const arc = { ...s, dash: Math.max(0, length - gap), offset };
    offset += length;
    return arc;
  });
  const completed = total > 0 ? pct(volume.completed / total) : '—';

  return (
    <Card
      variant='panel'
      role='region'
      aria-labelledby='dash-completion'
      className={className}
    >
      <CardHead
        id='dash-completion'
        title='Completion'
        description='Share of live queries that finished.'
      />
      <div className='relative mx-auto mt-1 w-full max-w-75'>
        <svg
          viewBox='0 0 200 110'
          role='img'
          aria-label={total > 0 ? `${completed} of queries completed` : 'No queries yet'}
          className='block h-auto w-full fill-none stroke-22'
        >
          <path
            d={ARC}
            pathLength={100}
            className='stroke-line'
          />
          {arcs.map((a) => (
            <path
              key={a.label}
              d={ARC}
              pathLength={100}
              strokeDasharray={`${a.dash} 100`}
              strokeDashoffset={-a.offset}
              className={a.stroke}
            />
          ))}
        </svg>
        <div className='absolute inset-x-0 bottom-0.5 text-center'>
          <b className='block font-heading text-[44px]/none font-bold tracking-tight'>
            {completed}
          </b>
          <span className='text-meta text-mute'>completed</span>
        </div>
      </div>
      <div className='mt-4 flex flex-wrap justify-center gap-4 text-meta text-mute'>
        {segments.map((s) => (
          <span
            key={s.label}
            className='inline-flex items-center gap-1.5'
          >
            <Swatch className={`rounded-full ${s.fill}`} />
            {s.label} {s.value}
          </span>
        ))}
      </div>
    </Card>
  );
}
