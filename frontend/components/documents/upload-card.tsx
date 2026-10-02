'use client';

import { CloudUploadIcon } from 'lucide-react';
import { useRef, useState } from 'react';

import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Spinner } from '@/components/ui/spinner';
import { toast } from '@/components/ui/toast';
import { useUploadDocument } from '@/lib/query/documents';

import { FileTile } from './document-badges';
import { fileProblem, formatBytes, uploadErrorText } from './format';

export function UploadCard({
  inputRef,
  onUploaded,
}: {
  inputRef: React.RefObject<HTMLInputElement | null>;
  onUploaded: (documentId: string) => void;
}) {
  const upload = useUploadDocument();
  const [file, setFile] = useState<File | null>(null);
  const [title, setTitle] = useState('');
  const [error, setError] = useState('');
  const [dragging, setDragging] = useState(false);
  const dropzoneRef = useRef<HTMLButtonElement>(null);
  const titleRef = useRef<HTMLInputElement>(null);

  function choose(next: File | undefined) {
    setError('');
    if (!next) return;
    const problem = fileProblem(next);
    if (problem) {
      setError(problem);
      return;
    }
    setFile(next);
    setTitle('');
    requestAnimationFrame(() => titleRef.current?.focus());
  }

  function clear() {
    setFile(null);
    setTitle('');
    setError('');
    requestAnimationFrame(() => dropzoneRef.current?.focus());
  }

  function submit() {
    if (!file || upload.isPending) return;
    const trimmed = title.trim();
    upload.mutate(trimmed ? { file, title: trimmed } : { file }, {
      onSuccess: (accepted) => {
        clear();
        toast.add({ title: 'Uploaded. Indexing started' });
        onUploaded(accepted.document_id);
      },
      onError: (err) => setError(uploadErrorText(err)),
    });
  }

  return (
    <Card variant='panel'>
      <input
        ref={inputRef}
        type='file'
        accept='.md,.txt,text/markdown,text/plain'
        hidden
        onChange={(event) => {
          choose(event.currentTarget.files?.[0]);
          event.currentTarget.value = '';
        }}
      />
      {file ? (
        <div className='flex flex-wrap items-center gap-2.5'>
          <div className='flex min-w-0 flex-[1_1_240px] items-center gap-3 rounded-input bg-shell px-3.5 py-2'>
            <FileTile />
            <div className='min-w-0'>
              <b className='block truncate font-semibold'>{file.name}</b>
              <small className='text-mute'>{formatBytes(file.size)}</small>
            </div>
          </div>
          <input
            ref={titleRef}
            value={title}
            onChange={(event) => setTitle(event.currentTarget.value)}
            onKeyDown={(event) => {
              if (event.key !== 'Enter' || event.nativeEvent.isComposing) return;
              event.preventDefault();
              submit();
            }}
            placeholder='Title (optional)'
            aria-label='Title (optional)'
            className='min-w-0 flex-[1_1_200px] rounded-input bg-shell px-3.5 py-3.25 text-ink outline-none placeholder:text-mute focus:outline-2 focus:outline-offset-0 focus:outline-ring focus:outline-solid'
          />
          <Button
            type='button'
            variant='shell'
            size='cta'
            disabled={upload.isPending}
            onClick={clear}
          >
            Clear
          </Button>
          <Button
            type='button'
            variant='brand'
            size='cta'
            disabled={upload.isPending}
            onClick={submit}
          >
            {upload.isPending ? <Spinner /> : <CloudUploadIcon aria-hidden />}
            {upload.isPending ? 'Uploading…' : 'Upload'}
          </Button>
        </div>
      ) : (
        <button
          ref={dropzoneRef}
          type='button'
          data-dragging={dragging || undefined}
          onClick={() => inputRef.current?.click()}
          onDragEnter={(event) => {
            event.preventDefault();
            setDragging(true);
          }}
          onDragOver={(event) => {
            event.preventDefault();
            event.dataTransfer.dropEffect = 'copy';
          }}
          onDragLeave={(event) => {
            const to = event.relatedTarget;
            if (to instanceof Node && event.currentTarget.contains(to)) return;
            setDragging(false);
          }}
          onDrop={(event) => {
            event.preventDefault();
            setDragging(false);
            choose(event.dataTransfer.files[0]);
          }}
          className='group flex w-full flex-col items-center gap-1.5 rounded-2xl border-[1.5px] border-dashed border-idle bg-shell px-5 py-7.5 text-center transition-[border-color,background-color] duration-200 hover:border-pri hover:bg-pri-soft focus-visible:border-pri focus-visible:bg-pri-soft data-dragging:border-pri data-dragging:bg-pri-soft'
        >
          <span
            aria-hidden
            className='mb-1.5 grid size-12.5 place-items-center rounded-2xl bg-surf text-pri shadow-raised transition-[translate] duration-150 ease-[cubic-bezier(0.23,1,0.32,1)] group-data-dragging:-translate-y-1'
          >
            <CloudUploadIcon
              strokeWidth={1.7}
              className='size-5.5'
            />
          </span>
          <b className='font-semibold'>Drop a .md or .txt file here</b>
          <span className='text-meta text-mute'>
            or <span className='font-semibold text-pri'>browse your files</span>
          </span>
        </button>
      )}
      <p
        role='alert'
        className='mt-2.5 text-meta text-bad empty:hidden'
      >
        {error}
      </p>
    </Card>
  );
}
