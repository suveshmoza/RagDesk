import { MessageSquareIcon, MessageSquareOffIcon, ThumbsUpIcon, TimerIcon } from 'lucide-react';

import type { DashboardIcon } from '@/components/dashboard/section-title';
import { formatMs, formatPercent, formatUsd } from '@/components/dashboard/utils/format';
import type { DashboardSummary } from '@/lib/api';

function MetricStat({
  title,
  value,
  subtitle,
  icon: Icon,
}: {
  title: string;
  value: string;
  subtitle: string;
  icon: DashboardIcon;
}) {
  return (
    <div className='flex flex-col gap-3 p-5'>
      <div className='flex items-start justify-between gap-3'>
        <p className='font-mono text-[11px] leading-none font-medium tracking-wide text-muted-foreground uppercase'>
          {title}
        </p>
        <Icon
          aria-hidden
          className='size-4 shrink-0 text-muted-foreground'
        />
      </div>
      <p className='font-heading text-lg leading-none font-semibold tracking-tight text-foreground tabular-nums md:text-xl lg:text-2xl'>
        {value}
      </p>
      <p className='font-mono text-[11px] leading-snug text-muted-foreground'>{subtitle}</p>
    </div>
  );
}

export function OverviewMetrics({ data }: { data: DashboardSummary }) {
  const {
    feedback,
    abstention,
    latency,
    cost_estimate: cost,
    query_volume: volume,
    min_sample,
  } = data;

  const latencySubtitle =
    latency.sample_count === 0
      ? 'No latency samples in range'
      : `p50 ${formatMs(latency.p50_ms)} · est. ${formatUsd(cost.estimated_usd)}`;

  return (
    <div className='overflow-hidden rounded-xl ring-1 ring-foreground/10'>
      <div className='grid grid-cols-1 divide-y divide-foreground/10 md:grid-cols-4 md:divide-x md:divide-y-0'>
        <MetricStat
          icon={MessageSquareIcon}
          title='Live queries'
          value={String(volume.total)}
          subtitle={`${volume.completed} completed · ${volume.failed} failed`}
        />
        <MetricStat
          icon={ThumbsUpIcon}
          title='Thumbs-up rate'
          value={formatPercent(feedback.thumbs_up_rate, feedback.sufficient_sample, min_sample)}
          subtitle={
            feedback.sufficient_sample
              ? `${feedback.thumbs_up} up / ${feedback.rated_count} rated`
              : `Need ${min_sample} ratings for a rate`
          }
        />
        <MetricStat
          icon={MessageSquareOffIcon}
          title='Abstention rate'
          value={formatPercent(
            abstention.abstention_rate,
            abstention.sufficient_sample,
            min_sample,
          )}
          subtitle={`${abstention.abstained_count} abstained / ${abstention.completed_count} completed`}
        />
        <MetricStat
          icon={TimerIcon}
          title='Latency p95'
          value={formatMs(latency.p95_ms)}
          subtitle={latencySubtitle}
        />
      </div>
    </div>
  );
}
