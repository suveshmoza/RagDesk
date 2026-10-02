'use client';

import { FileIcon, RotateCwIcon, Trash2Icon } from 'lucide-react';

import { Orb } from '@/components/orb';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import type { Document } from '@/lib/api';
import { cn } from '@/lib/utils';

import { FileTile, StatusPill, TypeBadge } from './document-badges';
import { formatDate, relativeTime } from './format';

const ROW_ACTION = 'size-8.5 rounded-[10px] text-mute hover:bg-hover hover:text-ink';

export function DocumentsTable({
  docs,
  loading,
  empty,
  freshId,
  selectedId,
  retrying,
  rowRef,
  onOpen,
  onRetry,
  onDelete,
  onBrowse,
}: {
  docs: readonly Document[];
  loading: boolean;
  /** No documents at all, as opposed to none matching the filter. */
  empty: boolean;
  freshId: string | null;
  selectedId: string | null;
  retrying: boolean;
  rowRef: (id: string, node: HTMLTableRowElement | null) => void;
  onOpen: (doc: Document) => void;
  onRetry: (doc: Document) => void;
  onDelete: (doc: Document) => void;
  onBrowse: () => void;
}) {
  if (!loading && docs.length === 0) {
    return empty ? (
      <div className='px-5 py-14 text-center text-mute'>
        <Orb
          icon={FileIcon}
          size='md'
          className='mx-auto mb-4.5'
        />
        <p className='mb-1.5 font-heading text-lg font-semibold text-ink'>No documents yet</p>
        <p>Upload a Markdown or text file to start indexing.</p>
        <Button
          type='button'
          variant='brand'
          size='cta'
          className='mt-4.5'
          onClick={onBrowse}
        >
          Browse files
        </Button>
      </div>
    ) : (
      <div className='px-5 py-14 text-center text-mute'>
        <p className='mb-1.5 font-heading text-lg font-semibold text-ink'>No matching documents</p>
        <p>Try a different filter.</p>
      </div>
    );
  }

  return (
    <Table className='min-w-180'>
      <TableHeader>
        <TableRow>
          <TableHead scope='col'>Document</TableHead>
          <TableHead scope='col'>Type</TableHead>
          <TableHead scope='col'>Status</TableHead>
          <TableHead
            scope='col'
            className='text-right'
          >
            Version
          </TableHead>
          <TableHead scope='col'>Updated</TableHead>
          <TableHead
            scope='col'
            className='text-right'
          >
            Actions
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {loading
          ? Array.from({ length: 3 }, (_, i) => (
              <TableRow key={i}>
                <TableCell>
                  <div className='flex items-center gap-3'>
                    <Skeleton className='size-9.5 rounded-xl' />
                    <Skeleton className='h-4 w-48' />
                  </div>
                </TableCell>
                <TableCell>
                  <Skeleton className='h-5 w-14 rounded-full' />
                </TableCell>
                <TableCell>
                  <Skeleton className='h-5 w-16 rounded-full' />
                </TableCell>
                <TableCell>
                  <Skeleton className='ml-auto h-4 w-6' />
                </TableCell>
                <TableCell>
                  <Skeleton className='h-4 w-16' />
                </TableCell>
                <TableCell />
              </TableRow>
            ))
          : docs.map((doc) => (
              <TableRow
                key={doc.id}
                ref={(node) => rowRef(doc.id, node)}
                tabIndex={0}
                aria-label={`Open ${doc.title}`}
                data-state={selectedId === doc.id ? 'selected' : undefined}
                className={cn('cursor-pointer', freshId === doc.id && 'row-flash')}
                onClick={() => onOpen(doc)}
                onKeyDown={(event) => {
                  if (event.target !== event.currentTarget) return;
                  if (event.key !== 'Enter' && event.key !== ' ') return;
                  event.preventDefault();
                  onOpen(doc);
                }}
              >
                <TableCell className='max-w-md whitespace-normal'>
                  <div className='flex items-center gap-3'>
                    <FileTile />
                    <div className='min-w-0'>
                      <b className='block font-semibold'>{doc.title}</b>
                      <small className='text-xs text-mute'>
                        Added {formatDate(doc.created_at)}
                      </small>
                    </div>
                  </div>
                </TableCell>
                <TableCell>
                  <TypeBadge sourceType={doc.source_type} />
                </TableCell>
                <TableCell>
                  <StatusPill status={doc.status} />
                </TableCell>
                <TableCell className='text-right'>{doc.version}</TableCell>
                <TableCell>{relativeTime(doc.updated_at)}</TableCell>
                <TableCell className='text-right'>
                  <span className='inline-flex gap-0.5'>
                    {doc.status === 'failed' ? (
                      <Button
                        type='button'
                        variant='ghost'
                        size='icon'
                        title='Retry'
                        aria-label={`Retry ${doc.title}`}
                        disabled={retrying}
                        className={ROW_ACTION}
                        onClick={(event) => {
                          event.stopPropagation();
                          onRetry(doc);
                        }}
                      >
                        <RotateCwIcon strokeWidth={1.7} />
                      </Button>
                    ) : null}
                    <Button
                      type='button'
                      variant='ghost'
                      size='icon'
                      title='Delete'
                      aria-label={`Delete ${doc.title}`}
                      disabled={doc.status === 'deleting'}
                      className={cn(ROW_ACTION, 'hover:bg-bad-bg hover:text-bad')}
                      onClick={(event) => {
                        event.stopPropagation();
                        onDelete(doc);
                      }}
                    >
                      <Trash2Icon strokeWidth={1.7} />
                    </Button>
                  </span>
                </TableCell>
              </TableRow>
            ))}
      </TableBody>
    </Table>
  );
}
