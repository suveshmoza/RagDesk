import { DASHBOARD_THRESHOLDS } from '@/components/dashboard/config';
import { formatCount, pct } from '@/components/dashboard/utils/format';
import { Badge } from '@/components/ui/badge';
import { Card } from '@/components/ui/card';
import type { DashboardSummary } from '@/lib/api';
import { cn } from '@/lib/utils';

export function RecommendationCard({
  volume,
  onBreakdown,
  onReviewGaps,
  className,
}: {
  volume: DashboardSummary['query_volume'];
  onBreakdown: (opener: HTMLElement) => void;
  onReviewGaps?: (opener: HTMLElement) => void;
  className?: string;
}) {
  const { total, failed } = volume;
  const limit = DASHBOARD_THRESHOLDS.failureAttentionRate;
  const attention = total > 0 && failed / total > limit;

  const copy =
    total === 0
      ? {
          pill: 'No data yet',
          title: 'Nothing to review yet',
          body: 'Ask a few questions in Chat and this card will point out what to fix first.',
          action: null as null | 'breakdown' | 'gaps',
        }
      : attention
        ? {
            pill: 'Needs attention',
            title: 'Fix failed queries first',
            body: `${formatCount(failed)} of ${formatCount(total)} live queries never finished, the biggest drop-off before an answer is generated. Check the model and retrieval logs.`,
            action: 'breakdown' as const,
          }
        : {
            pill: 'All clear',
            title: 'Queries are finishing',
            body: `Failures are below ${pct(limit)}. Keep an eye on knowledge gaps.`,
            action: onReviewGaps ? ('gaps' as const) : null,
          };

  return (
    <Card
      variant='panel'
      role='region'
      aria-label='Recommendation'
      className={cn('flex flex-col bg-grad-insight text-on-grad', className)}
    >
      <Badge
        variant='hero'
        className='self-start'
      >
        {copy.pill}
      </Badge>
      <h2 className='mt-2.5 mb-2 font-heading text-xl font-semibold'>{copy.title}</h2>
      <p className='text-on-insight-mute'>{copy.body}</p>
      {copy.action === 'breakdown' ? (
        <button
          type='button'
          onClick={(e) => onBreakdown(e.currentTarget)}
          className='mt-4.5 self-start rounded-full bg-on-grad px-4.5 py-2.5 font-semibold text-deep outline-none hover:brightness-95 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-on-grad focus-visible:outline-solid'
        >
          See the breakdown
        </button>
      ) : null}
      {copy.action === 'gaps' && onReviewGaps ? (
        <button
          type='button'
          onClick={(e) => onReviewGaps(e.currentTarget)}
          className='mt-4.5 self-start rounded-full bg-on-grad px-4.5 py-2.5 font-semibold text-deep outline-none hover:brightness-95 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-on-grad focus-visible:outline-solid'
        >
          Review knowledge gaps
        </button>
      ) : null}
    </Card>
  );
}
