import { ChevronLeftIcon, ChevronRightIcon, CircleHelpIcon } from 'lucide-react';

import { formatWhen } from '@/components/dashboard/utils/format';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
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
import type { DashboardKnowledgeGaps } from '@/lib/api';

export function KnowledgeGaps({
  data,
  isPending,
  isPlaceholderData,
  isFetching,
  isAdmin,
  tz,
  offset,
  pageSize,
  onOffsetChange,
}: {
  data: DashboardKnowledgeGaps | undefined;
  isPending: boolean;
  isPlaceholderData: boolean;
  isFetching: boolean;
  isAdmin: boolean;
  tz: string;
  offset: number;
  pageSize: number;
  onOffsetChange: (offset: number) => void;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle className='flex items-center gap-2'>
          <CircleHelpIcon
            aria-hidden
            className='size-4 shrink-0 text-muted-foreground'
          />
          Knowledge gaps
        </CardTitle>
        <CardDescription>
          Low-answerability or abstained live queries with thumbs-down feedback, grouped by
          fingerprint.
          {isAdmin
            ? ' Example questions are visible because you are an admin.'
            : ' Example questions are hidden for members.'}
        </CardDescription>
      </CardHeader>
      <CardContent
        aria-busy={isPlaceholderData}
        className='space-y-4'
      >
        {isPending && !data ? (
          <Skeleton className='h-40 w-full' />
        ) : data && data.items.length === 0 ? (
          <Empty className='border'>
            <EmptyHeader>
              <EmptyMedia variant='icon'>
                <CircleHelpIcon />
              </EmptyMedia>
              <EmptyTitle>No gaps flagged</EmptyTitle>
              <EmptyDescription>
                Gaps appear when live answers abstain or score low and receive a thumbs-down.
              </EmptyDescription>
            </EmptyHeader>
          </Empty>
        ) : data ? (
          <>
            <Table>
              <TableCaption>
                Knowledge-gap clusters. Fingerprints are privacy-conscious hashes of normalized
                questions.
              </TableCaption>
              <TableHeader>
                <TableRow>
                  {isAdmin ? <TableHead scope='col'>Example question</TableHead> : null}
                  <TableHead scope='col'>Fingerprint</TableHead>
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
                    Queries
                  </TableHead>
                  <TableHead
                    scope='col'
                    className='text-right'
                  >
                    Abstained
                  </TableHead>
                  <TableHead
                    scope='col'
                    className='text-right'
                  >
                    Avg answerability
                  </TableHead>
                  <TableHead scope='col'>Last seen</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {data.items.map((item) => (
                  <TableRow key={item.fingerprint}>
                    {isAdmin ? (
                      <TableCell className='max-w-[18rem] truncate'>
                        {item.example_question ?? '—'}
                      </TableCell>
                    ) : null}
                    <TableCell className='font-mono text-xs'>
                      {item.fingerprint.slice(0, 12)}…
                    </TableCell>
                    <TableCell className='text-right tabular-nums'>{item.thumbs_down}</TableCell>
                    <TableCell className='text-right tabular-nums'>{item.query_count}</TableCell>
                    <TableCell className='text-right tabular-nums'>
                      {item.abstained_count}
                    </TableCell>
                    <TableCell className='text-right tabular-nums'>
                      {item.avg_answerability.toFixed(2)}
                    </TableCell>
                    <TableCell className='whitespace-nowrap text-muted-foreground'>
                      {formatWhen(item.last_seen_at, tz)}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
            <div className='flex flex-wrap items-center justify-between gap-2'>
              <Button
                type='button'
                variant='outline'
                size='sm'
                disabled={offset === 0 || isFetching}
                onClick={() => onOffsetChange(Math.max(0, offset - pageSize))}
              >
                <ChevronLeftIcon />
                Previous
              </Button>
              <span className='text-xs text-muted-foreground'>Offset {offset}</span>
              <Button
                type='button'
                variant='outline'
                size='sm'
                disabled={data.next_offset == null || isFetching}
                onClick={() => {
                  if (typeof data.next_offset === 'number') onOffsetChange(data.next_offset);
                }}
              >
                Next
                <ChevronRightIcon />
              </Button>
            </div>
          </>
        ) : null}
      </CardContent>
    </Card>
  );
}
