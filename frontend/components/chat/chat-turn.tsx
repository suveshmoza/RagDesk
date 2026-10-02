'use client';

import { CircleAlertIcon, FileIcon, SparkleIcon, TriangleAlertIcon } from 'lucide-react';

import { SafeMarkdown } from '@/components/SafeMarkdown';
import type { QuerySSECitation } from '@/lib/api';
import { cn } from '@/lib/utils';

import { AnswerActions } from './answer-actions';
import { linkCitations, plainCitations, sourceAnchor } from './citations';
import type { Turn } from './use-chat-thread';

const ABSTAIN_FALLBACK =
  'I couldn’t find enough to answer this reliably, so I’d rather not guess. Try rephrasing, or add a document that covers it.';

export function ChatTurn({ turn }: { turn: Turn }) {
  return (
    <div className='flex flex-col gap-5.5'>
      <div className='flex justify-end'>
        <p className='max-w-[82%] rounded-[20px_20px_6px_20px] bg-grad-brand px-4 py-2.75 text-on-grad shadow-bubble wrap-anywhere whitespace-pre-wrap'>
          {turn.question}
        </p>
      </div>
      <div className='flex gap-3'>
        <span
          aria-hidden
          className='grid size-8.5 shrink-0 place-items-center rounded-xl bg-grad-assistant text-on-grad'
        >
          <SparkleIcon
            strokeWidth={1.7}
            className='size-4'
          />
        </span>
        <div
          className='min-w-0 flex-1 pt-1'
          aria-busy={turn.status === 'pending'}
        >
          <AssistantBody turn={turn} />
        </div>
      </div>
    </div>
  );
}

function AssistantBody({ turn }: { turn: Turn }) {
  if (turn.status === 'failed') {
    return (
      <div className='rounded-2xl bg-bad-bg px-4 py-3.5'>
        <b className='flex items-center gap-2 font-semibold text-bad'>
          <CircleAlertIcon
            aria-hidden
            className='size-4'
          />
          Couldn’t get an answer
        </b>
        <p className='mt-1.5 text-ink/85'>{turn.error}</p>
      </div>
    );
  }

  if (turn.status === 'pending' && !turn.answer) return <Thinking />;

  if (turn.abstained) {
    const explanation = turn.answer.trim() || ABSTAIN_FALLBACK;
    return (
      <>
        <div className='rounded-2xl bg-warn-bg px-4 py-3.5'>
          <b className='flex items-center gap-2 font-semibold text-warn'>
            <TriangleAlertIcon
              aria-hidden
              className='size-4'
            />
            No answer found in your documents
          </b>
          <p className='mt-1.5 text-ink/85'>{explanation}</p>
        </div>
        {turn.status === 'completed' ? (
          <AnswerActions
            queryId={turn.queryId}
            copyText={explanation}
          />
        ) : null}
      </>
    );
  }

  if (turn.status === 'cancelled' && !turn.answer) {
    return <p className='text-chat text-mute'>Stopped.</p>;
  }

  if (!turn.answer.trim()) {
    return (
      <>
        <p className='text-chat text-mute'>No answer came back. Try asking again.</p>
        <AnswerActions
          queryId={turn.queryId}
          copyText=''
        />
      </>
    );
  }

  return (
    <>
      <div className='text-chat wrap-anywhere'>
        <SafeMarkdown content={linkCitations(turn.answer, turn.citations, turn.id)} />
      </div>
      {turn.status === 'cancelled' ? <p className='mt-2 text-meta text-mute'>Stopped.</p> : null}
      {turn.status === 'completed' && turn.citations.length > 0 ? (
        <Sources
          turnId={turn.id}
          citations={turn.citations}
        />
      ) : null}
      {turn.status !== 'pending' ? (
        <AnswerActions
          queryId={turn.status === 'completed' ? turn.queryId : null}
          copyText={plainCitations(turn.answer, turn.citations)}
        />
      ) : null}
    </>
  );
}

function ThinkDot({ delayClass, className }: { delayClass?: string; className?: string }) {
  return (
    <span className={cn('motion-safe:animate-think-hop', delayClass, className)}>
      <span className={cn('block size-1.5 animate-think-dot rounded-full bg-pri', delayClass)} />
    </span>
  );
}

function Thinking() {
  return (
    <p className='flex items-center gap-1.25 text-mute'>
      <ThinkDot />
      <ThinkDot delayClass='[animation-delay:150ms]' />
      <ThinkDot
        delayClass='[animation-delay:300ms]'
        className='mr-1.5'
      />
      Searching your documents…
    </p>
  );
}

function Sources({
  turnId,
  citations,
}: {
  turnId: string;
  citations: readonly QuerySSECitation[];
}) {
  return (
    <div className='mt-3.5 flex flex-wrap items-center gap-2'>
      <span className='text-xs font-semibold text-mute'>Sources</span>
      <ol className='contents'>
        {citations.map((citation, i) => (
          <li
            key={citation.chunk_id}
            id={sourceAnchor(turnId, i + 1)}
            title={citation.snippet}
            className='inline-flex min-w-0 items-center gap-2 rounded-xl bg-surf px-2.75 py-1.5 text-xs ring-1 ring-line ring-inset'
          >
            <span className='rounded-md bg-pri-soft px-1.5 text-[11px] font-bold text-pri'>
              {i + 1}
            </span>
            <FileIcon
              aria-hidden
              strokeWidth={1.7}
              className='size-3.5 shrink-0'
            />
            <span className='truncate'>{citation.title}</span>
            {citation.heading_path ? (
              <span className='truncate text-mute'>{citation.heading_path}</span>
            ) : null}
          </li>
        ))}
      </ol>
    </div>
  );
}
