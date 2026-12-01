'use client';

import { RotateCwIcon } from 'lucide-react';
import Link from 'next/link';
import { useRef, useState } from 'react';

import { DocumentSheet } from '@/components/documents/document-sheet';
import { DocumentsTable } from '@/components/documents/documents-table';
import { DocumentsToolbar, type DocumentFilter } from '@/components/documents/documents-toolbar';
import { errorText, isWorkingStatus } from '@/components/documents/format';
import { UploadCard } from '@/components/documents/upload-card';
import { useIndexNotices } from '@/components/documents/use-index-notices';
import { useUndoableDelete } from '@/components/documents/use-undoable-delete';
import { PageHeader } from '@/components/page-header';
import { RequireAdmin } from '@/components/RequireAuth';
import { TopBarActions } from '@/components/top-bar';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { toast } from '@/components/ui/toast';
import type { Document } from '@/lib/api';
import { useDocumentList, useRetryDocument } from '@/lib/query/documents';
import { cn } from '@/lib/utils';

const FRESH_ROW_MS = 2_000;

function DocumentsWorkspace() {
  const [filter, setFilter] = useState<DocumentFilter>('all');
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [freshId, setFreshId] = useState<string | null>(null);
  const [refreshing, setRefreshing] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const rowRefs = useRef(new Map<string, HTMLTableRowElement>());

  const shelf = useDocumentList({ limit: 50 });
  const readyList = useDocumentList({ limit: 50, status: 'ready' });
  const failedList = useDocumentList({ limit: 50, status: 'failed' });
  const retry = useRetryDocument();
  const { hidden, requestDelete } = useUndoableDelete();
  useIndexNotices(shelf.data?.documents);

  const visible = (list: readonly Document[] | undefined) =>
    (list ?? []).filter((doc) => !hidden.has(doc.id));
  const all = visible(shelf.data?.documents);
  const byFilter: Record<DocumentFilter, Document[]> = {
    all,
    ready: visible(readyList.data?.documents),
    working: all.filter((doc) => isWorkingStatus(doc.status)),
    failed: visible(failedList.data?.documents),
  };
  const counts: Record<DocumentFilter, number | null> = {
    all: shelf.data ? byFilter.all.length : null,
    ready: readyList.data ? byFilter.ready.length : null,
    working: shelf.data ? byFilter.working.length : null,
    failed: failedList.data ? byFilter.failed.length : null,
  };

  const active = filter === 'ready' ? readyList : filter === 'failed' ? failedList : shelf;
  const docs = byFilter[filter];
  const loadError = shelf.error ?? readyList.error ?? failedList.error;

  async function refresh() {
    setRefreshing(true);
    try {
      await Promise.all([shelf.refetch(), readyList.refetch(), failedList.refetch()]);
    } finally {
      setRefreshing(false);
    }
  }

  function closeDetail() {
    const id = selectedId;
    setSelectedId(null);
    if (id) queueMicrotask(() => rowRefs.current.get(id)?.focus());
  }

  function onUploaded(id: string) {
    setFilter('all');
    setFreshId(id);
    setTimeout(() => setFreshId((current) => (current === id ? null : current)), FRESH_ROW_MS);
  }

  function onDelete(doc: Document) {
    const index = docs.findIndex((d) => d.id === doc.id);
    const neighbour = docs[index + 1] ?? docs[index - 1];
    if (selectedId === doc.id) setSelectedId(null);
    requestDelete(doc.id, doc.title);
    requestAnimationFrame(() => {
      if (neighbour) rowRefs.current.get(neighbour.id)?.focus();
    });
  }

  function onRetry(doc: Document) {
    retry.mutate(doc.id, {
      onError: (err) => {
        toast.add({
          title: `Couldn’t retry “${doc.title}”`,
          description: errorText(err, 'Try again.'),
          type: 'error',
        });
      },
    });
  }

  return (
    <>
      <TopBarActions>
        <Button
          type='button'
          variant='surface'
          size='round'
          aria-label='Refresh documents'
          disabled={refreshing}
          onClick={() => void refresh()}
        >
          <RotateCwIcon
            aria-hidden
            className={cn(refreshing && 'animate-spin')}
          />
        </Button>
      </TopBarActions>
      <PageHeader
        title='Documents'
        description='The files RagDesk answers from. Upload Markdown or text and it’s indexed automatically.'
      />
      <UploadCard
        inputRef={fileInputRef}
        onUploaded={onUploaded}
      />
      <Card
        variant='panel'
        className='mt-3 p-0'
      >
        <DocumentsToolbar
          filter={filter}
          onFilterChange={setFilter}
          counts={counts}
        />
        {loadError ? (
          <p
            role='alert'
            className='mx-5 mb-4 rounded-input bg-bad-bg px-3.5 py-3 text-bad'
          >
            <b className='font-semibold'>Couldn’t load documents.</b>{' '}
            {errorText(loadError, 'Check your connection and try refresh.')}
          </p>
        ) : null}
        <div aria-live='polite'>
          <DocumentsTable
            docs={docs}
            loading={active.isPending}
            empty={shelf.isSuccess && all.length === 0}
            freshId={freshId}
            selectedId={selectedId}
            retrying={retry.isPending}
            rowRef={(id, node) => {
              if (node) rowRefs.current.set(id, node);
              else rowRefs.current.delete(id);
            }}
            onOpen={(doc) => setSelectedId(doc.id)}
            onRetry={onRetry}
            onDelete={onDelete}
            onBrowse={() => fileInputRef.current?.click()}
          />
        </div>
        {filter === 'failed' && docs.length > 0 ? (
          <p className='border-t border-line px-5 py-3 text-sm text-mute'>
            Failed rows usually need a retry after the embedding/LLM provider recovers. Open a row
            to inspect stored text, or check{' '}
            <Link
              href='/dashboard'
              className='font-semibold text-pri underline-offset-2 hover:underline'
            >
              Dashboard
            </Link>{' '}
            for query-side gaps.
          </p>
        ) : null}
      </Card>
      <DocumentSheet
        id={selectedId}
        onClose={closeDetail}
      />
    </>
  );
}

export default function DocumentsPage() {
  return (
    <RequireAdmin>
      <DocumentsWorkspace />
    </RequireAdmin>
  );
}
