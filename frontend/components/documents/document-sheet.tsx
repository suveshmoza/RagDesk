'use client';

import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet';
import { Skeleton } from '@/components/ui/skeleton';
import { useDocument } from '@/lib/query/documents';

import { StatusPill } from './document-badges';
import { errorText, formatDate } from './format';

export function DocumentSheet({ id, onClose }: { id: string | null; onClose: () => void }) {
  const detail = useDocument(id);
  const doc = detail.data;

  return (
    <Sheet
      open={id !== null}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
    >
      <SheetContent
        side='right'
        className='gap-0 bg-surf shadow-drawer data-[side=right]:w-full data-[side=right]:sm:max-w-xl'
      >
        <SheetHeader className='gap-2 border-b border-line p-5 pr-12'>
          <SheetTitle className='font-heading text-xl font-bold'>
            {doc?.title ?? 'Document'}
          </SheetTitle>
          <SheetDescription className='flex flex-wrap items-center gap-2 text-meta text-mute'>
            {doc ? (
              <>
                <StatusPill status={doc.status} />
                <span>
                  Version {doc.version} · Updated {formatDate(doc.updated_at)}
                </span>
              </>
            ) : (
              'Stored text for this document.'
            )}
          </SheetDescription>
        </SheetHeader>
        <div className='min-h-0 flex-1 overflow-y-auto p-5'>
          {id && detail.isPending ? (
            <div className='space-y-2'>
              <Skeleton className='h-4 w-full' />
              <Skeleton className='h-4 w-5/6' />
              <Skeleton className='h-4 w-2/3' />
            </div>
          ) : null}
          {id && detail.isError ? (
            <p
              role='alert'
              className='rounded-input bg-bad-bg px-3.5 py-3 text-bad'
            >
              {errorText(detail.error, 'Failed to load document')}
            </p>
          ) : null}
          {doc?.raw_content ? (
            <pre className='rounded-input bg-shell p-4 font-sans text-sm leading-relaxed whitespace-pre-wrap'>
              {doc.raw_content}
            </pre>
          ) : detail.isSuccess ? (
            <div className='py-10 text-center text-mute'>
              <p className='mb-1 font-heading text-lg font-semibold text-ink'>No stored text</p>
              <p>This document has no readable content yet.</p>
            </div>
          ) : null}
        </div>
      </SheetContent>
    </Sheet>
  );
}
