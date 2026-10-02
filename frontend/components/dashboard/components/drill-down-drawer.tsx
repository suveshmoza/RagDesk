'use client';

import type { ReactNode } from 'react';

import { formatCount, formatMs, formatUsd, pct } from '@/components/dashboard/utils/format';
import { Button } from '@/components/ui/button';
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet';
import type { DashboardSummary } from '@/lib/api';

import type { DrillTopic } from './kpi-cards';
import { Track } from './parts';

type Detail = {
  title: string;
  big: ReactNode;
  sub: string;
  rows: { label: string; value: ReactNode; share?: number }[];
  note: string;
  action?: string;
};

const ratio = (part: number, whole: number) => (whole > 0 ? part / whole : 0);

function detailFor(topic: DrillTopic, s: DashboardSummary): Detail {
  const q = s.query_volume;
  switch (topic) {
    case 'queries':
      return {
        title: 'Live queries',
        big: formatCount(q.total),
        sub: `${formatCount(q.completed)} completed, ${formatCount(q.failed)} failed`,
        rows: [
          { label: 'Answered', value: q.answered, share: ratio(q.answered, q.total) },
          { label: 'Abstained', value: q.abstained, share: ratio(q.abstained, q.total) },
          { label: 'Failed', value: q.failed, share: ratio(q.failed, q.total) },
          { label: 'Cancelled', value: q.cancelled, share: ratio(q.cancelled, q.total) },
          { label: 'Streaming', value: q.streaming, share: ratio(q.streaming, q.total) },
        ],
        note: 'Live queries only. Eval queries are excluded.',
      };
    case 'feedback': {
      const f = s.feedback;
      const rate = f.sufficient_sample ? f.thumbs_up_rate : null;
      return {
        title: 'Thumbs-up rate',
        big: rate == null ? 'Not yet' : pct(rate),
        sub:
          rate == null
            ? `${Math.max(0, s.min_sample - f.rated_count)} more ratings needed`
            : 'Share of rated answers that got a thumbs-up',
        rows: [
          { label: 'Rated', value: f.rated_count, share: ratio(f.rated_count, s.min_sample) },
          { label: 'Thumbs-up', value: f.thumbs_up, share: ratio(f.thumbs_up, f.rated_count) },
          {
            label: 'Thumbs-down',
            value: f.thumbs_down,
            share: ratio(f.thumbs_down, f.rated_count),
          },
        ],
        note: `The rate stays hidden below ${s.min_sample} ratings so small samples don’t look conclusive.`,
      };
    }
    case 'abstention': {
      const a = s.abstention;
      const rate = a.sufficient_sample ? a.abstention_rate : null;
      const answered = a.completed_count - a.abstained_count;
      return {
        title: 'Abstention rate',
        big: rate == null ? 'Not yet' : pct(rate),
        sub: 'Completed queries where RagDesk declined to answer',
        rows: [
          { label: 'Completed', value: a.completed_count, share: a.completed_count > 0 ? 1 : 0 },
          { label: 'Answered', value: answered, share: ratio(answered, a.completed_count) },
          {
            label: 'Abstained',
            value: a.abstained_count,
            share: ratio(a.abstained_count, a.completed_count),
          },
        ],
        note: 'High abstention usually means the knowledge base is missing content.',
        action: 'Jump to knowledge gaps',
      };
    }
    case 'latency': {
      const l = s.latency;
      const c = s.cost_estimate;
      return {
        title: 'Latency',
        big: formatMs(l.p95_ms),
        sub: '95th percentile, the slowest 5% of answers',
        rows: [
          { label: 'Median (p50)', value: formatMs(l.p50_ms) },
          { label: 'p95', value: formatMs(l.p95_ms) },
          { label: 'Average', value: formatMs(l.avg_ms) },
          { label: 'Samples', value: formatCount(l.sample_count) },
          { label: 'Prompt tokens', value: formatCount(c.prompt_tokens) },
          { label: 'Completion tokens', value: formatCount(c.completion_tokens) },
          { label: 'Estimated cost', value: formatUsd(c.estimated_usd) },
        ],
        note: 'Cost uses the configured per-1M token rates and is often $0 for a local model.',
      };
    }
  }
}

export function DrillDownDrawer({
  open,
  topic,
  summary,
  onClose,
  onAction,
}: {
  open: boolean;
  /** Kept after closing so the content stays put during the exit transition. */
  topic: DrillTopic | null;
  summary: DashboardSummary | undefined;
  onClose: () => void;
  onAction: () => void;
}) {
  const detail = topic && summary ? detailFor(topic, summary) : null;

  return (
    <Sheet
      open={open && detail !== null}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
    >
      <SheetContent
        side='right'
        className='gap-0 overflow-y-auto bg-surf p-6 pt-[calc(--spacing(6)+env(safe-area-inset-top))] pb-8 shadow-drawer data-[side=right]:w-full data-[side=right]:sm:max-w-110'
      >
        {detail ? (
          <>
            <SheetHeader className='mb-5 gap-0 p-0 pr-12'>
              <SheetTitle className='font-heading text-card-title font-semibold'>
                {detail.title}
              </SheetTitle>
            </SheetHeader>
            <div className='font-heading text-[56px]/none font-bold tracking-tight'>
              {detail.big}
            </div>
            <SheetDescription className='mt-1 mb-5 text-mute'>{detail.sub}</SheetDescription>
            <ul>
              {detail.rows.map((r) => (
                <li
                  key={r.label}
                  className='border-t border-line py-3.5'
                >
                  <div className='flex justify-between gap-3'>
                    <span>{r.label}</span>
                    <b className='font-semibold tabular-nums'>{r.value}</b>
                  </div>
                  {r.share != null ? (
                    <Track
                      value={r.share}
                      className='mt-2 w-full'
                    />
                  ) : null}
                </li>
              ))}
            </ul>
            <p className='my-4.5 rounded-xl bg-shell px-3.5 py-3 text-meta text-mute'>
              {detail.note}
            </p>
            {detail.action ? (
              <Button
                size='cta'
                className='self-start'
                onClick={onAction}
              >
                {detail.action}
              </Button>
            ) : null}
          </>
        ) : null}
      </SheetContent>
    </Sheet>
  );
}
