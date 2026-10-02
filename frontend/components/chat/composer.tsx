'use client';

import { ArrowUpIcon, SquareIcon } from 'lucide-react';
import { useLayoutEffect, useState } from 'react';

import { Kbd } from '@/components/ui/kbd';

const MAX_HEIGHT_PX = 160;
const KEY = 'mx-0.5 h-auto rounded-md bg-hover px-1.75 py-0.5 text-[11px] font-semibold';

export function Composer({
  textareaRef,
  busy,
  onSend,
  onStop,
}: {
  textareaRef: React.RefObject<HTMLTextAreaElement | null>;
  busy: boolean;
  onSend: (question: string) => void;
  onStop: () => void;
}) {
  const [value, setValue] = useState('');
  const empty = value.trim() === '';

  useLayoutEffect(() => {
    const el = textareaRef.current;
    if (!el) return;
    el.style.height = 'auto';
    el.style.height = `${Math.min(el.scrollHeight, MAX_HEIGHT_PX)}px`;
  }, [value, textareaRef]);

  function send() {
    const question = value.trim();
    if (!question || busy) return;
    onSend(question);
    setValue('');
  }

  return (
    <div className='mx-auto w-full max-w-190 shrink-0 rounded-3xl bg-surf pt-3 pr-3 pb-2.5 pl-4.5 shadow-composer focus-within:shadow-composer-focus'>
      <textarea
        ref={textareaRef}
        rows={1}
        maxLength={4000}
        value={value}
        onChange={(event) => setValue(event.currentTarget.value)}
        onKeyDown={(event) => {
          if (event.key !== 'Enter' || event.shiftKey || event.nativeEvent.isComposing) return;
          event.preventDefault();
          send();
        }}
        placeholder='Ask a question about your documents…'
        aria-label='Your question'
        className='block max-h-40 min-h-6.5 w-full resize-none bg-transparent py-1.5 text-chat text-ink outline-none placeholder:text-mute'
      />
      <div className='mt-1 flex items-center justify-between gap-3'>
        <small className='text-xs text-mute pointer-coarse:invisible'>
          <Kbd className={KEY}>Enter</Kbd> to send · <Kbd className={KEY}>Shift</Kbd> +{' '}
          <Kbd className={KEY}>Enter</Kbd> for a new line
        </small>
        {busy ? (
          <button
            type='button'
            aria-label='Stop'
            title='Stop'
            onClick={onStop}
            className='grid size-9.5 shrink-0 place-items-center rounded-full bg-grad-brand text-on-grad'
          >
            <SquareIcon
              aria-hidden
              className='size-4 fill-current stroke-none'
            />
          </button>
        ) : (
          <button
            type='button'
            aria-label='Send'
            title='Send'
            disabled={empty}
            onClick={send}
            className='grid size-9.5 shrink-0 place-items-center rounded-full bg-grad-brand text-on-grad transition-opacity duration-150 disabled:opacity-35'
          >
            <ArrowUpIcon
              aria-hidden
              className='size-4.5'
            />
          </button>
        )}
      </div>
    </div>
  );
}
