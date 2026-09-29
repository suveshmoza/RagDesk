'use client';

import {
  CircleAlert,
  CircleCheck,
  CircleHelp,
  CircleMinus,
  Clock,
  CloudUpload,
  File as FileIcon,
  FileQuestion,
  FileText,
  Loader,
  RotateCw,
  Type,
  XIcon,
} from 'lucide-react';
import type { LucideIcon } from 'lucide-react';
import { FormEvent, useMemo, useRef, useState } from 'react';

import { RequireAdmin } from '@/components/RequireAuth';
import { Alert, AlertDescription } from '@/components/ui/alert';
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';
import { Input } from '@/components/ui/input';
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet';
import { Skeleton } from '@/components/ui/skeleton';
import { Spinner } from '@/components/ui/spinner';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { ApiError } from '@/lib/api';
import {
  useDeleteDocument,
  useDocument,
  useDocumentList,
  useRetryDocument,
  useUploadDocument,
} from '@/lib/query/documents';
import { cn } from '@/lib/utils';

const CATALOG_FILTERS = ['all', 'ready', 'working', 'failed'] as const;
type CatalogFilter = (typeof CATALOG_FILTERS)[number];

const FILTER_LABEL: Record<CatalogFilter, string> = {
  all: 'All',
  ready: 'Ready',
  working: 'Working',
  failed: 'Failed',
};

function isCatalogFilter(value: string): value is CatalogFilter {
  return (CATALOG_FILTERS as readonly string[]).includes(value);
}

function isWorkingStatus(status: string): boolean {
  return status === 'pending' || status === 'indexing' || status === 'deleting';
}

function statusLabel(status: string): string {
  switch (status) {
    case 'pending':
      return 'Queued';
    case 'indexing':
      return 'Indexing';
    case 'ready':
      return 'Ready';
    case 'failed':
      return 'Failed';
    case 'deleting':
      return 'Removing';
    default:
      return status;
  }
}

function sourceBadge(sourceType: string): {
  icon: LucideIcon;
  label: string;
  className: string;
} {
  switch (sourceType) {
    case 'markdown':
    case 'md':
      return {
        icon: FileText,
        label: 'Markdown',
        className: 'bg-primary/15! text-primary!',
      };
    case 'text':
    case 'txt':
    case 'plain':
      return {
        icon: Type,
        label: 'Text',
        className: 'bg-teal-100! text-teal-800! dark:bg-teal-400/15! dark:text-teal-200!',
      };
    case 'upload':
      return {
        icon: FileIcon,
        label: 'File',
        className: 'bg-amber-100! text-amber-900! dark:bg-amber-400/15! dark:text-amber-200!',
      };
    default:
      return {
        icon: FileQuestion,
        label: sourceType,
        className: 'bg-muted! text-foreground!',
      };
  }
}

function statusBadge(status: string): {
  icon: LucideIcon;
  label: string;
  className: string;
} {
  const label = statusLabel(status);
  switch (status) {
    case 'pending':
      return {
        icon: Clock,
        label,
        className: 'bg-violet-100! text-violet-800! dark:bg-violet-400/15! dark:text-violet-200!',
      };
    case 'indexing':
      return {
        icon: Loader,
        label,
        className: 'bg-indigo-100! text-indigo-800! dark:bg-indigo-400/15! dark:text-indigo-200!',
      };
    case 'ready':
      return {
        icon: CircleCheck,
        label,
        className:
          'bg-emerald-100! text-emerald-800! dark:bg-emerald-400/15! dark:text-emerald-200!',
      };
    case 'failed':
      return {
        icon: CircleAlert,
        label,
        className: 'bg-rose-100! text-rose-800! dark:bg-rose-400/15! dark:text-rose-200!',
      };
    case 'deleting':
      return {
        icon: CircleMinus,
        label,
        className: 'bg-stone-200! text-stone-700! dark:bg-stone-400/15! dark:text-stone-200!',
      };
    default:
      return {
        icon: CircleHelp,
        label,
        className: 'bg-zinc-100! text-zinc-700! dark:bg-zinc-400/15! dark:text-zinc-200!',
      };
  }
}

function StatusBadge({ status }: { status: string }) {
  const { icon: Icon, label, className } = statusBadge(status);
  return (
    <Badge
      variant='default'
      className={className}
    >
      <Icon aria-hidden />
      {label}
    </Badge>
  );
}

function SourceBadge({ sourceType }: { sourceType: string }) {
  const { icon: Icon, label, className } = sourceBadge(sourceType);
  return (
    <Badge
      variant='default'
      className={className}
    >
      <Icon aria-hidden />
      {label}
    </Badge>
  );
}

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  const kb = bytes / 1024;
  if (kb < 1024) return `${kb.toFixed(1)} KB`;
  return `${(kb / 1024).toFixed(1)} MB`;
}

function errorText(err: unknown, fallback: string): string {
  return err instanceof ApiError ? err.message : fallback;
}

function isTextFile(file: File): boolean {
  const name = file.name.toLowerCase();
  return (
    name.endsWith('.md') ||
    name.endsWith('.txt') ||
    file.type === 'text/markdown' ||
    file.type === 'text/plain'
  );
}

function DocumentsWorkspace() {
  const [filter, setFilter] = useState<CatalogFilter>('all');
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [confirmDeleteId, setConfirmDeleteId] = useState<string | null>(null);
  const [pickedFile, setPickedFile] = useState<File | null>(null);
  const [fileError, setFileError] = useState<string | null>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const rowRefs = useRef(new Map<string, HTMLTableRowElement>());

  const shelf = useDocumentList({ limit: 50 });
  const readyList = useDocumentList({ limit: 50, status: 'ready' });
  const failedList = useDocumentList({ limit: 50, status: 'failed' });
  const detail = useDocument(selectedId);
  const upload = useUploadDocument();
  const retry = useRetryDocument();
  const remove = useDeleteDocument();

  const shelfDocuments = shelf.data?.documents;
  const shelfDocs = shelfDocuments ?? [];
  const workingDocs = useMemo(
    () => (shelfDocuments ?? []).filter((doc) => isWorkingStatus(doc.status)),
    [shelfDocuments],
  );

  const active = filter === 'ready' ? readyList : filter === 'failed' ? failedList : shelf;
  const docs =
    filter === 'ready'
      ? (readyList.data?.documents ?? [])
      : filter === 'failed'
        ? (failedList.data?.documents ?? [])
        : filter === 'working'
          ? workingDocs
          : shelfDocs;

  const counts: Record<CatalogFilter, number | null> = {
    all: shelf.data ? shelfDocs.length : null,
    ready: readyList.data ? readyList.data.documents.length : null,
    working: shelf.data ? workingDocs.length : null,
    failed: failedList.data ? failedList.data.documents.length : null,
  };

  const writeError = upload.error ?? retry.error ?? remove.error;
  const pendingDelete =
    shelfDocs.find((doc) => doc.id === confirmDeleteId) ??
    docs.find((doc) => doc.id === confirmDeleteId);
  const refreshing = active.isFetching && !active.isPending;

  function closeDetail() {
    const id = selectedId;
    setSelectedId(null);
    if (!id) return;
    queueMicrotask(() => {
      rowRefs.current.get(id)?.focus();
    });
  }

  function assignFile(file: File | null) {
    if (!file || file.size === 0) {
      setPickedFile(null);
      return;
    }
    if (!isTextFile(file)) {
      setPickedFile(null);
      setFileError('Upload a Markdown or plain text file.');
      if (fileInputRef.current) fileInputRef.current.value = '';
      return;
    }
    setFileError(null);
    setPickedFile(file);
  }

  async function onUpload(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    const data = new FormData(form);
    const file = data.get('file');
    const title = data.get('title');
    if (!(file instanceof File) || file.size === 0) return;
    if (!isTextFile(file)) {
      setFileError('Upload a Markdown or plain text file.');
      return;
    }
    const titleText = typeof title === 'string' ? title.trim() : '';
    try {
      await upload.mutateAsync(titleText ? { file, title: titleText } : { file });
      form.reset();
      setPickedFile(null);
      setFileError(null);
    } catch {
      // mutation.error renders the alert
    }
  }

  function onFilterKeyDown(event: React.KeyboardEvent<HTMLDivElement>) {
    if (event.key !== 'ArrowRight' && event.key !== 'ArrowLeft') return;
    event.preventDefault();
    const index = CATALOG_FILTERS.indexOf(filter);
    const delta = event.key === 'ArrowRight' ? 1 : -1;
    const next = CATALOG_FILTERS[(index + delta + CATALOG_FILTERS.length) % CATALOG_FILTERS.length];
    if (!next || !isCatalogFilter(next)) return;
    setFilter(next);
    requestAnimationFrame(() => {
      document.getElementById(`catalog-filter-${next}`)?.focus();
    });
  }

  async function refresh() {
    await Promise.all([shelf.refetch(), readyList.refetch(), failedList.refetch()]);
  }

  return (
    <section className='space-y-6'>
      <form onSubmit={onUpload}>
        <div
          className='flex flex-wrap items-center gap-2'
          onDragOver={(event) => {
            event.preventDefault();
          }}
          onDrop={(event) => {
            event.preventDefault();
            const file = event.dataTransfer.files[0];
            if (!(file instanceof File)) return;
            const input = fileInputRef.current;
            if (input && isTextFile(file)) {
              const transfer = new DataTransfer();
              transfer.items.add(file);
              input.files = transfer.files;
            }
            assignFile(file);
          }}
        >
          {pickedFile ? (
            <Input
              id='title'
              name='title'
              aria-label='Title (optional)'
              placeholder='Title (optional)'
              className='w-full opacity-100 transition-[opacity,transform] duration-160 ease-[cubic-bezier(0.23,1,0.32,1)] sm:w-56 motion-safe:starting:translate-y-1 motion-reduce:starting:translate-y-0 starting:opacity-0'
            />
          ) : null}
          <Input
            ref={fileInputRef}
            id='file'
            name='file'
            type='file'
            aria-label='File (.md or .txt)'
            accept='.md,.txt,text/markdown,text/plain'
            required
            className='min-w-0 flex-1'
            onChange={(event) => {
              const file = event.currentTarget.files?.[0];
              assignFile(file instanceof File ? file : null);
            }}
          />
          {pickedFile ? (
            <Button
              type='button'
              variant='ghost'
              size='icon'
              aria-label={`Remove ${pickedFile.name}`}
              disabled={upload.isPending}
              onClick={() => {
                setPickedFile(null);
                setFileError(null);
                if (fileInputRef.current) fileInputRef.current.value = '';
              }}
            >
              <XIcon />
            </Button>
          ) : null}
          <Button
            type='submit'
            disabled={upload.isPending || !pickedFile}
          >
            {upload.isPending ? <Spinner /> : <CloudUpload />}
          </Button>
        </div>
        <p className='mt-2 text-xs text-muted-foreground'>
          {pickedFile
            ? `${pickedFile.name} · ${formatBytes(pickedFile.size)}`
            : 'Drop a .md or .txt file, or browse.'}
        </p>
      </form>

      <div className='flex items-center gap-2'>
        <div
          role='radiogroup'
          aria-label='Status'
          className='flex min-w-0 flex-1 flex-wrap items-center gap-1'
          onKeyDown={onFilterKeyDown}
        >
          {CATALOG_FILTERS.map((id) => {
            const selected = filter === id;
            const count = counts[id];
            return (
              <button
                key={id}
                id={`catalog-filter-${id}`}
                type='button'
                role='radio'
                aria-checked={selected}
                tabIndex={selected ? 0 : -1}
                onClick={() => setFilter(id)}
                className={cn(
                  'inline-flex h-8 items-center gap-1.5 rounded-lg px-2.5 text-sm transition-colors duration-150 ease-[cubic-bezier(0.23,1,0.32,1)]',
                  selected
                    ? 'bg-secondary text-secondary-foreground'
                    : 'text-muted-foreground hover:bg-muted hover:text-foreground',
                )}
              >
                {FILTER_LABEL[id]}
                {count === null ? null : (
                  <span
                    className={cn(
                      'tabular-nums',
                      selected ? 'text-secondary-foreground/70' : 'text-muted-foreground',
                    )}
                  >
                    {count}
                  </span>
                )}
              </button>
            );
          })}
        </div>
        <Button
          type='button'
          variant='ghost'
          size='icon'
          aria-label='Refresh'
          disabled={active.isPending}
          onClick={() => {
            void refresh();
          }}
        >
          <RotateCw className={refreshing ? 'animate-spin' : undefined} />
        </Button>
      </div>

      {shelf.isError || readyList.isError || failedList.isError ? (
        <Alert variant='destructive'>
          <AlertDescription>
            {errorText(active.error ?? shelf.error, 'Failed to load documents')}
          </AlertDescription>
        </Alert>
      ) : null}
      {fileError ? (
        <Alert variant='destructive'>
          <AlertDescription>{fileError}</AlertDescription>
        </Alert>
      ) : null}
      {writeError ? (
        <Alert variant='destructive'>
          <AlertDescription>
            {errorText(writeError, 'The document change could not be saved.')}
          </AlertDescription>
        </Alert>
      ) : null}

      {docs.length === 0 && !(active.isPending && !active.data) ? (
        <Empty className='border'>
          <EmptyHeader>
            <EmptyTitle>
              {filter === 'all'
                ? 'No documents yet'
                : `No ${FILTER_LABEL[filter].toLowerCase()} documents`}
            </EmptyTitle>
            <EmptyDescription>
              {filter === 'all'
                ? 'Upload a Markdown or text file to start indexing.'
                : 'Try another status, or upload a file.'}
            </EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
        <div className='overflow-hidden rounded-lg border'>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead scope='col'>Document</TableHead>
                <TableHead scope='col'>Type</TableHead>
                <TableHead scope='col'>Status</TableHead>
                <TableHead
                  scope='col'
                  className='text-center'
                >
                  Version
                </TableHead>
                <TableHead scope='col'>Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {active.isPending && !active.data
                ? Array.from({ length: 3 }, (_, i) => (
                    <TableRow key={i}>
                      <TableCell>
                        <Skeleton className='h-4 w-48' />
                      </TableCell>
                      <TableCell>
                        <Skeleton className='h-4 w-16' />
                      </TableCell>
                      <TableCell>
                        <Skeleton className='h-4 w-16' />
                      </TableCell>
                      <TableCell>
                        <Skeleton className='ml-auto h-4 w-8' />
                      </TableCell>
                      <TableCell />
                    </TableRow>
                  ))
                : docs.map((doc) => (
                    <TableRow
                      key={doc.id}
                      ref={(node) => {
                        if (node) rowRefs.current.set(doc.id, node);
                        else rowRefs.current.delete(doc.id);
                      }}
                      tabIndex={0}
                      aria-label={`Open ${doc.title}`}
                      data-state={selectedId === doc.id ? 'selected' : undefined}
                      className={cn(
                        'cursor-pointer',
                        doc.status === 'failed' && 'shadow-[inset_2px_0_0_var(--destructive)]',
                      )}
                      onClick={() => setSelectedId(doc.id)}
                      onKeyDown={(event) => {
                        if (event.target !== event.currentTarget) return;
                        if (event.key !== 'Enter' && event.key !== ' ') return;
                        event.preventDefault();
                        setSelectedId(doc.id);
                      }}
                    >
                      <TableCell className='max-w-md whitespace-normal'>{doc.title}</TableCell>
                      <TableCell>
                        <SourceBadge sourceType={doc.source_type} />
                      </TableCell>
                      <TableCell>
                        <StatusBadge status={doc.status} />
                      </TableCell>
                      <TableCell className='tabular-nums text-muted-foreground text-center'>
                        {doc.version}
                      </TableCell>
                      <TableCell>
                        <div className='flex items-center justify-end gap-1'>
                          {doc.status === 'failed' ? (
                            <Button
                              title='Retry'
                              type='button'
                              variant='outline'
                              size='sm'
                              aria-label={`Retry ${doc.title}`}
                              disabled={retry.isPending}
                              onClick={(event) => {
                                event.stopPropagation();
                                retry.mutate(doc.id);
                              }}
                            >
                              Retry
                            </Button>
                          ) : null}
                          <Button
                            title='Delete'
                            type='button'
                            variant='ghost'
                            size='icon'
                            aria-label={`Delete ${doc.title}`}
                            disabled={doc.status === 'deleting'}
                            onClick={(event) => {
                              event.stopPropagation();
                              setConfirmDeleteId(doc.id);
                            }}
                          >
                            <XIcon />
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  ))}
            </TableBody>
          </Table>
        </div>
      )}

      <AlertDialog
        open={confirmDeleteId !== null}
        onOpenChange={(open) => {
          if (!open) setConfirmDeleteId(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete document?</AlertDialogTitle>
            <AlertDialogDescription>
              {pendingDelete
                ? `“${pendingDelete.title}” will be removed from retrieval.`
                : 'This document will be removed from retrieval.'}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              variant='destructive'
              onClick={() => {
                if (!confirmDeleteId) return;
                const id = confirmDeleteId;
                setConfirmDeleteId(null);
                if (selectedId === id) setSelectedId(null);
                remove.mutate(id);
              }}
            >
              Delete
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <Sheet
        open={selectedId !== null}
        onOpenChange={(open) => {
          if (!open) closeDetail();
        }}
      >
        <SheetContent
          side='right'
          className='w-full sm:max-w-xl'
        >
          <SheetHeader>
            <SheetTitle>{detail.data?.title ?? 'Document'}</SheetTitle>
            <SheetDescription>
              {detail.data
                ? `${statusLabel(detail.data.status)} · version ${detail.data.version}${
                    detail.isFetching && !detail.isPending ? ' · refreshing' : ''
                  }${detail.isStale && !detail.isFetching ? ' · saved copy' : ''}`
                : 'Stored text for this document.'}
            </SheetDescription>
          </SheetHeader>
          <div className='min-h-0 flex-1 overflow-y-auto px-4 pb-4'>
            {selectedId && detail.isPending ? (
              <div className='space-y-2'>
                <Skeleton className='h-4 w-full' />
                <Skeleton className='h-4 w-5/6' />
                <Skeleton className='h-4 w-2/3' />
              </div>
            ) : null}
            {selectedId && detail.isError ? (
              <Alert variant='destructive'>
                <AlertDescription>
                  {errorText(detail.error, 'Failed to load document')}
                </AlertDescription>
              </Alert>
            ) : null}
            {detail.data?.raw_content ? (
              <pre className='text-sm whitespace-pre-wrap'>{detail.data.raw_content}</pre>
            ) : detail.isSuccess ? (
              <Empty className='border'>
                <EmptyHeader>
                  <EmptyTitle>No stored text</EmptyTitle>
                  <EmptyDescription>This document has no readable content yet.</EmptyDescription>
                </EmptyHeader>
              </Empty>
            ) : null}
          </div>
        </SheetContent>
      </Sheet>
    </section>
  );
}

export default function DocumentsPage() {
  return (
    <RequireAdmin>
      <DocumentsWorkspace />
    </RequireAdmin>
  );
}
