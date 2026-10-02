'use client';

import { ChevronRightIcon, CopyIcon } from 'lucide-react';
import { Fragment, useState } from 'react';

import { DASHBOARD_THRESHOLDS } from '@/components/dashboard/config';
import { formatWhen } from '@/components/dashboard/utils/format';
import { Badge } from '@/components/ui/badge';
import { Card } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { toast } from '@/components/ui/toast';
import type { DashboardKnowledgeGaps } from '@/lib/api';
import { cn } from '@/lib/utils';

import { CardHead, Track } from './parts';

export const GAPS_HEADING_ID = 'dash-gaps';

type Gap = DashboardKnowledgeGaps['items'][number];
type SortKey =
  | 'example_question'
  | 'thumbs_down'
  | 'query_count'
  | 'abstained_count'
  | 'avg_answerability'
  | 'last_seen_at';
type Sort = { key: SortKey; dir: 1 | -1 };

const COLUMNS: { key: SortKey; label: string; numeric?: boolean }[] = [
  { key: 'example_question', label: 'Question' },
  { key: 'thumbs_down', label: 'Thumbs-down', numeric: true },
  { key: 'query_count', label: 'Queries', numeric: true },
  { key: 'abstained_count', label: 'Abstained', numeric: true },
  { key: 'avg_answerability', label: 'Answerability' },
  { key: 'last_seen_at', label: 'Last seen' },
];

function compare(a: Gap, b: Gap, { key, dir }: Sort): number {
  const x = a[key] ?? '';
  const y = b[key] ?? '';
  const order =
    typeof x === 'number' && typeof y === 'number' ? x - y : String(x).localeCompare(String(y));
  return order * dir;
}

async function copyFingerprint(fingerprint: string) {
  try {
    await navigator.clipboard.writeText(fingerprint);
    toast.add({ title: 'Fingerprint copied' });
  } catch {
    toast.add({ title: 'Couldn’t copy to the clipboard', type: 'error' });
  }
}

export function KnowledgeGaps({
  data,
  isPending,
  isFetching,
  isAdmin,
  tz,
  offset,
  pageSize,
  onOffsetChange,
}: {
  data: DashboardKnowledgeGaps | undefined;
  isPending: boolean;
  isFetching: boolean;
  isAdmin: boolean;
  tz: string;
  offset: number;
  pageSize: number;
  onOffsetChange: (offset: number) => void;
}) {
  const [sort, setSort] = useState<Sort>({ key: 'last_seen_at', dir: -1 });
  const [expanded, setExpanded] = useState<string | null>(null);

  const rows = (data?.items ?? []).toSorted((a, b) => compare(a, b, sort));

  const sortBy = (key: SortKey) =>
    setSort((s) =>
      s.key === key
        ? { key, dir: s.dir === 1 ? -1 : 1 }
        : { key, dir: key === 'example_question' ? 1 : -1 },
    );
  const toggle = (fingerprint: string) =>
    setExpanded((e) => (e === fingerprint ? null : fingerprint));

  return (
    <Card
      variant='panel'
      role='region'
      aria-labelledby={GAPS_HEADING_ID}
      tabIndex={-1}
      className='col-span-12 outline-none'
    >
      <CardHead
        id={GAPS_HEADING_ID}
        title='Knowledge gaps'
        description={`Abstained or low-answerability queries with a thumbs-down, grouped by similar question. Question text is visible to admins only.`}
      />
      <div
        aria-busy={isFetching}
        className='-mx-5 overflow-x-auto'
      >
        <Table className='min-w-185'>
          <TableHeader>
            <TableRow>
              {COLUMNS.map((c) => {
                const active = sort.key === c.key;
                return (
                  <TableHead
                    key={c.key}
                    scope='col'
                    aria-sort={active ? (sort.dir === 1 ? 'ascending' : 'descending') : 'none'}
                    className={cn(c.numeric && 'text-right')}
                  >
                    <button
                      type='button'
                      onClick={() => sortBy(c.key)}
                      className='relative rounded-sm outline-none after:absolute after:-inset-x-1.5 after:-inset-y-2 after:content-[""] hover:text-ink focus-visible:outline-2 focus-visible:outline-pri focus-visible:outline-solid'
                    >
                      {c.label}
                      {active ? (
                        <span
                          aria-hidden
                          className='text-pri'
                        >
                          {sort.dir === 1 ? ' ↑' : ' ↓'}
                        </span>
                      ) : null}
                    </button>
                  </TableHead>
                );
              })}
            </TableRow>
          </TableHeader>
          <TableBody>
            {isPending && !data ? (
              Array.from({ length: 3 }, (_, i) => (
                <TableRow key={i}>
                  <TableCell colSpan={COLUMNS.length}>
                    <Skeleton className='h-9 w-full' />
                  </TableCell>
                </TableRow>
              ))
            ) : rows.length === 0 ? (
              <TableRow>
                <TableCell
                  colSpan={COLUMNS.length}
                  className='py-7 text-center whitespace-normal text-mute'
                >
                  No knowledge gaps in this range. Gaps appear when answers abstain or score low and
                  get a thumbs-down.
                </TableCell>
              </TableRow>
            ) : (
              rows.map((g) => (
                <GapRow
                  key={g.fingerprint}
                  gap={g}
                  isAdmin={isAdmin}
                  tz={tz}
                  open={expanded === g.fingerprint}
                  onToggle={() => toggle(g.fingerprint)}
                />
              ))
            )}
          </TableBody>
        </Table>
      </div>
      <div className='flex items-center justify-between gap-3 pt-3.5 text-meta text-mute'>
        <PagerButton
          disabled={offset === 0 || isFetching}
          onClick={() => onOffsetChange(Math.max(0, offset - pageSize))}
        >
          Previous
        </PagerButton>
        <span aria-live='polite'>
          {rows.length > 0 ? `Showing ${offset + 1}–${offset + rows.length}` : null}
        </span>
        <PagerButton
          disabled={data?.next_offset == null || isFetching}
          onClick={() => {
            if (typeof data?.next_offset === 'number') onOffsetChange(data.next_offset);
          }}
        >
          Next
        </PagerButton>
      </div>
    </Card>
  );
}

function GapRow({
  gap,
  isAdmin,
  tz,
  open,
  onToggle,
}: {
  gap: Gap;
  isAdmin: boolean;
  tz: string;
  open: boolean;
  onToggle: () => void;
}) {
  const low = gap.avg_answerability < DASHBOARD_THRESHOLDS.lowAnswerability;
  const detailId = `gap-${gap.fingerprint}`;
  const question = isAdmin ? gap.example_question : null;

  return (
    <Fragment>
      <TableRow
        onClick={onToggle}
        className='cursor-pointer'
      >
        <TableCell className='whitespace-normal'>
          <button
            type='button'
            aria-expanded={open}
            aria-controls={open ? detailId : undefined}
            onClick={(e) => {
              e.stopPropagation();
              onToggle();
            }}
            className='inline-flex min-h-6 items-center gap-1.5 rounded-sm text-left outline-none focus-visible:outline-2 focus-visible:outline-pri focus-visible:outline-solid'
          >
            <ChevronRightIcon
              aria-hidden
              className={cn(
                'size-3.5 shrink-0 text-mute transition-[rotate] duration-200 ease-[cubic-bezier(0.23,1,0.32,1)]',
                open && 'rotate-90',
              )}
            />
            <span className={cn('font-semibold', !question && 'text-mute')}>
              {question || (isAdmin ? 'No example question stored' : 'Hidden (admins only)')}
            </span>
          </button>
          <br />
          <button
            type='button'
            title='Copy fingerprint'
            aria-label={`Copy fingerprint ${gap.fingerprint}`}
            onClick={(e) => {
              e.stopPropagation();
              void copyFingerprint(gap.fingerprint);
            }}
            className='mt-1 inline-flex items-center gap-1.5 rounded-lg bg-shell px-2 py-1 font-mono text-xs text-mute outline-none hover:text-ink focus-visible:outline-2 focus-visible:outline-pri focus-visible:outline-solid'
          >
            {gap.fingerprint.slice(0, 12)}…
            <CopyIcon
              aria-hidden
              className='size-3'
            />
          </button>
        </TableCell>
        <TableCell className='text-right tabular-nums'>{gap.thumbs_down}</TableCell>
        <TableCell className='text-right tabular-nums'>{gap.query_count}</TableCell>
        <TableCell className='text-right tabular-nums'>{gap.abstained_count}</TableCell>
        <TableCell>
          <Badge variant={low ? 'bad' : 'warn'}>{low ? 'Low' : 'Medium'}</Badge>{' '}
          <span className='text-mute tabular-nums'>{gap.avg_answerability.toFixed(2)}</span>
        </TableCell>
        <TableCell>{formatWhen(gap.last_seen_at, tz)}</TableCell>
      </TableRow>
      {open ? (
        <TableRow
          id={detailId}
          className='bg-shell [tbody>&]:hover:bg-shell'
        >
          <TableCell
            colSpan={COLUMNS.length}
            className='px-5 py-4 whitespace-normal'
          >
            <div className='grid grid-cols-[1fr_1fr_2fr] gap-5 text-meta max-chat:grid-cols-1'>
              <div>
                <span className='text-mute'>Answerability</span>
                <Track
                  value={gap.avg_answerability}
                  fill={low ? 'bg-bad' : 'bg-warn'}
                  className='mt-2'
                />
              </div>
              <div>
                <span className='text-mute'>Abstained</span>
                <b className='mt-1.5 block font-semibold'>
                  {gap.abstained_count} of {gap.query_count} queries
                </b>
              </div>
              <div>
                <span className='text-mute'>Suggested next step</span>
                <b className='mt-1.5 block font-semibold'>
                  Add or update a document that covers this topic, then ask it again.
                </b>
              </div>
            </div>
          </TableCell>
        </TableRow>
      ) : null}
    </Fragment>
  );
}

function PagerButton({
  disabled,
  onClick,
  children,
}: {
  disabled: boolean;
  onClick: () => void;
  children: string;
}) {
  return (
    <button
      type='button'
      disabled={disabled}
      onClick={onClick}
      className='rounded-full border border-line px-3.5 py-1.5 font-medium text-ink outline-none hover:bg-hover focus-visible:outline-2 focus-visible:outline-pri focus-visible:outline-solid disabled:cursor-default disabled:opacity-40 disabled:hover:bg-transparent'
    >
      {children}
    </button>
  );
}
