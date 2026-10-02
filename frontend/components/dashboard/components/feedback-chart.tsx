'use client';

import {
  Bar,
  BarChart,
  type BarShapeProps,
  CartesianGrid,
  Rectangle,
  XAxis,
  YAxis,
} from 'recharts';

import { pct } from '@/components/dashboard/utils/format';
import { dayKey, rangeDays, type RangePreset } from '@/components/dashboard/utils/range';
import { Card } from '@/components/ui/card';
import {
  type ChartConfig,
  ChartContainer,
  ChartLegend,
  ChartLegendContent,
  ChartTooltip,
} from '@/components/ui/chart';
import { useMediaQuery } from '@/hooks/use-media-query';
import type { DashboardFeedbackSeries } from '@/lib/api';

import { CardHead } from './parts';

/** The y-axis never scales below this many ratings, so one rating doesn't fill the chart. */
const MIN_SCALE = 4;

const chartConfig = {
  up: { label: 'Thumbs-up', color: 'var(--pri)' },
  down: { label: 'Thumbs-down', color: 'var(--pri2)' },
} satisfies ChartConfig;

type Day = {
  key: string;
  day: string;
  tick: string;
  up: number;
  down: number;
  rated: number;
  rate: number | null;
};

export function FeedbackChart({
  series,
  preset,
  to,
  tz,
  className,
}: {
  series: DashboardFeedbackSeries;
  preset: RangePreset;
  to: string;
  tz: string;
  className?: string;
}) {
  const reducedMotion = useMediaQuery('(prefers-reduced-motion: reduce)');
  const minSample = series.min_sample;
  const dayFormat = new Intl.DateTimeFormat(undefined, {
    day: 'numeric',
    month: 'short',
    timeZone: tz,
  });
  const tickFormat =
    preset === '7d'
      ? new Intl.DateTimeFormat(undefined, { weekday: 'short', timeZone: tz })
      : preset === '30d'
        ? new Intl.DateTimeFormat(undefined, { day: 'numeric', timeZone: tz })
        : dayFormat;

  const byDay = new Map(series.points.map((p) => [dayKey(p.bucket_start, tz), p]));
  const days: Day[] = rangeDays(preset, to).map((date) => {
    const key = dayKey(date, tz);
    const p = byDay.get(key);
    return {
      key,
      day: dayFormat.format(date),
      tick: tickFormat.format(date),
      up: p?.thumbs_up ?? 0,
      down: p?.thumbs_down ?? 0,
      rated: p?.rated_count ?? 0,
      rate: p?.sufficient_sample ? (p.thumbs_up_rate ?? null) : null,
    };
  });
  const rateText = (d: Day) => (d.rate == null ? `hidden until ${minSample} ratings` : pct(d.rate));

  return (
    <Card
      variant='panel'
      role='region'
      aria-labelledby='dash-feedback'
      className={className}
    >
      <CardHead
        id='dash-feedback'
        title='Feedback over time'
        description={`Thumbs per day. Rates show once a day has ${minSample} ratings.`}
      />
      <ChartContainer
        config={chartConfig}
        className='aspect-auto h-64 w-full text-xs [&_.recharts-cartesian-axis-tick_text]:fill-mute [&_.recharts-rectangle.recharts-tooltip-cursor]:fill-hover'
      >
        <BarChart
          data={days}
          accessibilityLayer
          margin={{ top: 4, right: 0, bottom: 0, left: 0 }}
          barCategoryGap={days.length > 7 ? '18%' : '28%'}
        >
          <CartesianGrid
            vertical={false}
            stroke='var(--line)'
          />
          <XAxis
            dataKey='tick'
            tickLine={false}
            axisLine={false}
            tickMargin={8}
            minTickGap={8}
            interval='preserveStartEnd'
          />
          <YAxis
            allowDecimals={false}
            tickLine={false}
            axisLine={false}
            width={28}
            tickCount={5}
            domain={[0, (max: number) => Math.max(MIN_SCALE, Math.ceil(max / 4) * 4)]}
          />
          <ChartTooltip
            cursor={{ fill: 'var(--hover)' }}
            content={({ active, payload }) => {
              const d = payload?.[0]?.payload as Day | undefined;
              if (!active || !d) return null;
              return (
                <div className='grid min-w-36 gap-1 rounded-[10px] bg-ink px-3 py-2 text-xs text-surf shadow-pop'>
                  <b className='font-semibold'>{d.day}</b>
                  <span>
                    {d.up} up · {d.down} down
                  </span>
                  <span className='opacity-75'>Up rate {rateText(d)}</span>
                </div>
              );
            }}
          />
          <ChartLegend
            itemSorter={null}
            content={<ChartLegendContent className='justify-start pt-3 text-meta text-mute' />}
          />
          <Bar
            dataKey='up'
            stackId='feedback'
            fill='var(--color-up)'
            isAnimationActive={!reducedMotion}
            shape={(props: BarShapeProps) => (
              <Rectangle
                {...props}
                radius={(props.payload as Day).down > 0 ? 0 : [4, 4, 0, 0]}
              />
            )}
          />
          <Bar
            dataKey='down'
            stackId='feedback'
            fill='var(--color-down)'
            radius={[4, 4, 0, 0]}
            isAnimationActive={!reducedMotion}
          />
        </BarChart>
      </ChartContainer>
      <div className='sr-only'>
        <table>
          <caption>Ratings per day</caption>
          <thead>
            <tr>
              <th scope='col'>Day</th>
              <th scope='col'>Up</th>
              <th scope='col'>Down</th>
              <th scope='col'>Up rate</th>
            </tr>
          </thead>
          <tbody>
            {days.map((d) => (
              <tr key={d.key}>
                <th scope='row'>{d.day}</th>
                <td>{d.up}</td>
                <td>{d.down}</td>
                <td>{rateText(d)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </Card>
  );
}
