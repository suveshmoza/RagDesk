'use client';

import { ChartColumnIcon, ThumbsUpIcon } from 'lucide-react';
import { useMemo } from 'react';
import { Bar, BarChart, CartesianGrid, XAxis, YAxis } from 'recharts';

import { formatDay, formatPercent } from '@/components/dashboard/utils/format';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import {
  ChartContainer,
  ChartLegend,
  ChartLegendContent,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from '@/components/ui/chart';
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCaption,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import type { DashboardFeedbackSeries } from '@/lib/api';

const feedbackChartConfig = {
  thumbs_up: { label: 'Thumbs up', color: 'var(--chart-2)' },
  thumbs_down: { label: 'Thumbs down', color: 'var(--chart-5)' },
} satisfies ChartConfig;

export function FeedbackSeries({
  series,
  tz,
  isPending,
  isPlaceholderData,
}: {
  series: DashboardFeedbackSeries | undefined;
  tz: string;
  isPending: boolean;
  isPlaceholderData: boolean;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle className='flex items-center gap-2'>
          <ChartColumnIcon
            aria-hidden
            className='size-4 shrink-0 text-muted-foreground'
          />
          Feedback over time
        </CardTitle>
        <CardDescription>
          Daily thumbs counts for live queries. Chart uses counts only; rates appear in the table
          when sample size is sufficient.
        </CardDescription>
      </CardHeader>
      <CardContent aria-busy={isPlaceholderData}>
        {isPending && !series ? (
          <Skeleton className='h-64 w-full' />
        ) : series ? (
          <FeedbackSeriesBody
            series={series}
            tz={tz}
            minSample={series.min_sample}
          />
        ) : null}
      </CardContent>
    </Card>
  );
}

function FeedbackSeriesBody({
  series,
  tz,
  minSample,
}: {
  series: DashboardFeedbackSeries;
  tz: string;
  minSample: number;
}) {
  const chartData = useMemo(
    () =>
      series.points.map((p) => ({
        day: formatDay(p.bucket_start, tz),
        thumbs_up: p.thumbs_up,
        thumbs_down: p.thumbs_down,
        rated_count: p.rated_count,
        sufficient: p.sufficient_sample,
      })),
    [series.points, tz],
  );

  if (series.points.length === 0) {
    return (
      <Empty className='border'>
        <EmptyHeader>
          <EmptyMedia variant='icon'>
            <ThumbsUpIcon />
          </EmptyMedia>
          <EmptyTitle>No feedback in this range</EmptyTitle>
          <EmptyDescription>
            Ask a seeded question in Chat and leave a thumbs rating to populate this series.
          </EmptyDescription>
        </EmptyHeader>
      </Empty>
    );
  }

  return (
    <div className='space-y-4'>
      <p className='text-xs text-muted-foreground'>
        Bars show daily thumbs counts. Rates are not plotted so small samples cannot imply
        certainty. A day needs at least {minSample} ratings before its table rate is shown.
      </p>
      <ChartContainer
        config={feedbackChartConfig}
        className='aspect-2/1 w-full max-w-full min-w-0 max-h-72 overflow-hidden'
        initialDimension={{ width: 640, height: 280 }}
      >
        <BarChart
          accessibilityLayer
          data={chartData}
          margin={{ left: 8, right: 8, top: 8 }}
        >
          <CartesianGrid vertical={false} />
          <XAxis
            dataKey='day'
            tickLine={false}
            axisLine={false}
            tickMargin={8}
          />
          <YAxis
            allowDecimals={false}
            tickLine={false}
            axisLine={false}
            width={32}
          />
          <ChartTooltip content={<ChartTooltipContent />} />
          <ChartLegend content={<ChartLegendContent />} />
          <Bar
            dataKey='thumbs_up'
            stackId='fb'
            fill='var(--color-thumbs_up)'
            radius={[0, 0, 0, 0]}
          />
          <Bar
            dataKey='thumbs_down'
            stackId='fb'
            fill='var(--color-thumbs_down)'
            radius={[4, 4, 0, 0]}
          />
        </BarChart>
      </ChartContainer>

      <Table>
        <TableCaption>Accessible daily feedback counts for the selected range ({tz}).</TableCaption>
        <TableHeader>
          <TableRow>
            <TableHead scope='col'>Day</TableHead>
            <TableHead
              scope='col'
              className='text-right'
            >
              Up
            </TableHead>
            <TableHead
              scope='col'
              className='text-right'
            >
              Down
            </TableHead>
            <TableHead
              scope='col'
              className='text-right'
            >
              Rated
            </TableHead>
            <TableHead
              scope='col'
              className='text-right'
            >
              Up rate
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {series.points.map((p) => (
            <TableRow key={p.bucket_start}>
              <TableCell>{formatDay(p.bucket_start, tz)}</TableCell>
              <TableCell className='text-right tabular-nums'>{p.thumbs_up}</TableCell>
              <TableCell className='text-right tabular-nums'>{p.thumbs_down}</TableCell>
              <TableCell className='text-right tabular-nums'>{p.rated_count}</TableCell>
              <TableCell className='text-right tabular-nums'>
                {formatPercent(p.thumbs_up_rate, p.sufficient_sample, minSample)}
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  );
}
