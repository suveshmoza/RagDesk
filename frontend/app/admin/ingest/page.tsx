'use client';

import { FileTextIcon, RefreshCcwIcon, RotateCcwIcon, XIcon } from 'lucide-react';
import { FormEvent, useRef, useState } from 'react';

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
import {
  Attachment,
  AttachmentAction,
  AttachmentActions,
  AttachmentContent,
  AttachmentDescription,
  AttachmentMedia,
  AttachmentTitle,
  AttachmentTrigger,
} from '@/components/ui/attachment';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { ScrollArea } from '@/components/ui/scroll-area';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';
import { ApiError, type Document } from '@/lib/api';
import {
  useDeleteDocument,
  useDocument,
  useDocumentList,
  useRetryDocument,
  useUploadDocument,
} from '@/lib/query/documents';

const STATUSES = ['pending', 'indexing', 'ready', 'failed', 'deleting'] as const;
type DocStatus = (typeof STATUSES)[number];
type StatusFilter = 'all' | DocStatus;

function isDocStatus(value: string): value is DocStatus {
  return (STATUSES as readonly string[]).includes(value);
}

type AttachmentState = 'idle' | 'uploading' | 'processing' | 'error' | 'done';

function attachmentState(status: string): AttachmentState {
  switch (status) {
    case 'pending':
      return 'uploading';
    case 'indexing':
    case 'deleting':
      return 'processing';
    case 'failed':
      return 'error';
    case 'ready':
      return 'done';
    default:
      return 'idle';
  }
}

function sourceLabel(sourceType: string): string {
  switch (sourceType) {
    case 'markdown':
    case 'md':
      return 'Markdown';
    case 'text':
    case 'txt':
    case 'plain':
      return 'Text';
    case 'upload':
      return 'File';
    default:
      return sourceType;
  }
}

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  const kb = bytes / 1024;
  if (kb < 1024) return `${kb.toFixed(1)} KB`;
  return `${(kb / 1024).toFixed(1)} MB`;
}

function statusHint(status: string): string {
  switch (status) {
    case 'pending':
      return 'Queued for indexing.';
    case 'indexing':
      return 'Indexing in progress.';
    case 'ready':
      return 'Ready for retrieval.';
    case 'failed':
      return 'Indexing failed — you can retry.';
    case 'deleting':
      return 'Deletion in progress.';
    default:
      return status;
  }
}

function errorText(err: unknown, fallback: string): string {
  return err instanceof ApiError ? err.message : fallback;
}

function DocumentAttachment({
  doc,
  selected,
  retryPending,
  onOpen,
  onRetry,
  onDelete,
}: {
  doc: Document;
  selected: boolean;
  retryPending: boolean;
  onOpen: () => void;
  onRetry: () => void;
  onDelete: () => void;
}) {
  return (
    <Attachment
      state={attachmentState(doc.status)}
      className={selected ? 'w-full ring-1 ring-ring' : 'w-full'}
    >
      <AttachmentMedia>
        <FileTextIcon />
      </AttachmentMedia>
      <AttachmentContent>
        <AttachmentTitle>{doc.title}</AttachmentTitle>
        <AttachmentDescription>
          {sourceLabel(doc.source_type)} · {statusHint(doc.status)}
        </AttachmentDescription>
      </AttachmentContent>
      <AttachmentActions>
        {doc.status === 'failed' ? (
          <AttachmentAction
            aria-label={`Retry ${doc.title}`}
            disabled={retryPending}
            onClick={onRetry}
          >
            <RotateCcwIcon />
          </AttachmentAction>
        ) : null}
        <AttachmentAction
          aria-label={`Delete ${doc.title}`}
          disabled={doc.status === 'deleting'}
          onClick={onDelete}
        >
          <XIcon />
        </AttachmentAction>
      </AttachmentActions>
      <AttachmentTrigger
        aria-label={`Open ${doc.title}`}
        onClick={onOpen}
      />
    </Attachment>
  );
}

function DocumentsWorkspace() {
  const [statusFilter, setStatusFilter] = useState<StatusFilter>('all');
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [confirmDeleteId, setConfirmDeleteId] = useState<string | null>(null);
  const [pickedFile, setPickedFile] = useState<File | null>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const filters = {
    limit: 50,
    ...(statusFilter === 'all' ? {} : { status: statusFilter }),
  };
  const list = useDocumentList(filters);
  const detail = useDocument(selectedId);
  const upload = useUploadDocument();
  const retry = useRetryDocument();
  const remove = useDeleteDocument();
  const docs = list.data?.documents ?? [];
  const writeError = upload.error ?? retry.error ?? remove.error;

  async function onUpload(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    const data = new FormData(form);
    const file = data.get('file');
    const title = data.get('title');
    if (!(file instanceof File) || file.size === 0) return;
    const titleText = typeof title === 'string' ? title.trim() : '';
    try {
      await upload.mutateAsync(titleText ? { file, title: titleText } : { file });
      form.reset();
      setPickedFile(null);
    } catch {
      // mutation.error renders the alert
    }
  }

  const pendingDelete = docs.find((doc) => doc.id === confirmDeleteId);

  return (
    <section className='space-y-6'>
      <div className='space-y-1'>
        <h1 className='font-heading text-2xl font-semibold tracking-tight'>Documents</h1>
        <p className='max-w-2xl text-sm text-muted-foreground'>
          Upload Markdown or plain text. Status updates automatically while indexing.
        </p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Upload</CardTitle>
          <CardDescription>Markdown and plain text only.</CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={onUpload}>
            <FieldGroup>
              <Field>
                <FieldLabel htmlFor='title'>Title (optional)</FieldLabel>
                <Input
                  id='title'
                  name='title'
                />
              </Field>
              <Field>
                <FieldLabel htmlFor='file'>File (.md or .txt)</FieldLabel>
                <Input
                  ref={fileInputRef}
                  id='file'
                  name='file'
                  type='file'
                  accept='.md,.txt,text/markdown,text/plain'
                  required
                  onChange={(event) => {
                    const file = event.currentTarget.files?.[0];
                    setPickedFile(file instanceof File && file.size > 0 ? file : null);
                  }}
                />
                {pickedFile ? (
                  <Attachment
                    state={upload.isPending ? 'uploading' : 'idle'}
                    className='mt-2 w-full max-w-md'
                  >
                    <AttachmentMedia>
                      <FileTextIcon />
                    </AttachmentMedia>
                    <AttachmentContent>
                      <AttachmentTitle>{pickedFile.name}</AttachmentTitle>
                      <AttachmentDescription>
                        {upload.isPending ? 'Uploading…' : `Text · ${formatBytes(pickedFile.size)}`}
                      </AttachmentDescription>
                    </AttachmentContent>
                    <AttachmentActions>
                      <AttachmentAction
                        type='button'
                        aria-label={`Remove ${pickedFile.name}`}
                        disabled={upload.isPending}
                        onClick={() => {
                          setPickedFile(null);
                          if (fileInputRef.current) fileInputRef.current.value = '';
                        }}
                      >
                        <XIcon />
                      </AttachmentAction>
                    </AttachmentActions>
                  </Attachment>
                ) : null}
              </Field>
              <Field>
                <Button
                  type='submit'
                  disabled={upload.isPending}
                >
                  {upload.isPending ? 'Uploading…' : 'Upload'}
                </Button>
              </Field>
            </FieldGroup>
          </form>
        </CardContent>
      </Card>

      <div className='flex flex-wrap items-center gap-3'>
        <FieldLabel htmlFor='status'>Status filter</FieldLabel>
        <Select
          value={statusFilter}
          onValueChange={(value) => {
            if (value === 'all' || (typeof value === 'string' && isDocStatus(value))) {
              setStatusFilter(value);
            }
          }}
        >
          <SelectTrigger
            id='status'
            aria-label='Status filter'
          >
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value='all'>All</SelectItem>
            {STATUSES.map((status) => (
              <SelectItem
                key={status}
                value={status}
              >
                {status}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Button
          type='button'
          variant='outline'
          size='icon'
          onClick={() => {
            void list.refetch();
          }}
          className={`${list.isFetching && !list.isPending ? 'animate-spin' : ''}`}
        >
          <RefreshCcwIcon
            className={`${list.isFetching && !list.isPending ? 'animate-spin' : ''}`}
          />
        </Button>
      </div>

      {list.isError ? (
        <Alert variant='destructive'>
          <AlertDescription>{errorText(list.error, 'Failed to load documents')}</AlertDescription>
        </Alert>
      ) : null}
      {writeError ? (
        <Alert variant='destructive'>
          <AlertDescription>
            {errorText(writeError, 'The document change could not be saved.')}
          </AlertDescription>
        </Alert>
      ) : null}

      {list.isPending ? (
        <div className='space-y-2'>
          <Skeleton className='h-10 w-full' />
          <Skeleton className='h-10 w-full' />
          <Skeleton className='h-10 w-full' />
        </div>
      ) : docs.length === 0 ? (
        <Empty className='border'>
          <EmptyHeader>
            <EmptyTitle>No documents yet</EmptyTitle>
            <EmptyDescription>Upload a Markdown or text file to start indexing.</EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
        <div className='flex flex-col gap-2'>
          {docs.map((doc) => (
            <DocumentAttachment
              key={doc.id}
              doc={doc}
              selected={selectedId === doc.id}
              retryPending={retry.isPending}
              onOpen={() => setSelectedId(doc.id)}
              onRetry={() => {
                retry.mutate(doc.id);
              }}
              onDelete={() => setConfirmDeleteId(doc.id)}
            />
          ))}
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

      {selectedId && detail.isPending ? (
        <div className='space-y-2'>
          <Skeleton className='h-8 w-48' />
          <Skeleton className='h-40 w-full' />
        </div>
      ) : null}
      {selectedId && detail.isError ? (
        <Alert variant='destructive'>
          <AlertDescription>{errorText(detail.error, 'Failed to load document')}</AlertDescription>
        </Alert>
      ) : null}
      {detail.data ? (
        <Card>
          <CardHeader>
            <CardTitle>{detail.data.title}</CardTitle>
            <CardDescription>
              Status {detail.data.status} · version {detail.data.version}
              {detail.isFetching && !detail.isPending ? ' · refreshing' : ''}
              {detail.isStale && !detail.isFetching ? ' · saved copy' : ''}
            </CardDescription>
          </CardHeader>
          <CardContent className='space-y-3'>
            {detail.data.raw_content ? (
              <ScrollArea className='h-64 rounded-md border'>
                <pre className='p-3 text-sm whitespace-pre-wrap'>{detail.data.raw_content}</pre>
              </ScrollArea>
            ) : detail.isSuccess ? (
              <Empty className='border'>
                <EmptyHeader>
                  <EmptyTitle>No stored text</EmptyTitle>
                  <EmptyDescription>This document has no readable content yet.</EmptyDescription>
                </EmptyHeader>
              </Empty>
            ) : null}
            <Button
              type='button'
              variant='ghost'
              size='sm'
              onClick={() => setSelectedId(null)}
            >
              Close
            </Button>
          </CardContent>
        </Card>
      ) : null}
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
