'use client';

import { useSearchParams } from 'next/navigation';
import { Suspense, useCallback, useEffect, useMemo, useRef, useState } from 'react';

import { BrandLogo } from '@/components/brand-logo';
import { ChatEmpty } from '@/components/chat/chat-empty';
import { ChatTurn } from '@/components/chat/chat-turn';
import { Composer } from '@/components/chat/composer';
import { useChatThread } from '@/components/chat/use-chat-thread';
import {
  MessageScroller,
  MessageScrollerButton,
  MessageScrollerContent,
  MessageScrollerItem,
  MessageScrollerProvider,
  MessageScrollerViewport,
} from '@/components/ui/message-scroller';
import { streamPublicQuery, type StreamQueryHandlers } from '@/lib/api';
import { cn } from '@/lib/utils';

type EmbedInit = {
  token: string;
  parentOrigin: string;
};

function normalizeOrigin(raw: string | null | undefined): string | null {
  if (!raw) return null;
  try {
    const u = new URL(raw);
    if (u.protocol !== 'http:' && u.protocol !== 'https:') return null;
    return u.origin;
  } catch {
    return null;
  }
}

function EmbedEmpty({ compact, onAsk }: { compact: boolean; onAsk: (question: string) => void }) {
  if (!compact) {
    return (
      <div className='min-h-0 flex-1 overflow-y-auto rounded-3xl bg-surf'>
        <ChatEmpty onAsk={onAsk} />
      </div>
    );
  }

  const starters = [
    { label: 'Overview', question: 'Summarize all the documents.' },
    { label: 'Policies', question: 'What is the refund policy?' },
  ] as const;

  return (
    <div className='flex min-h-0 flex-1 flex-col justify-center gap-4 overflow-y-auto rounded-[18px] bg-surf px-4 py-5'>
      <div>
        <h1 className='font-heading text-xl font-bold tracking-tight'>Ask your documents</h1>
        <p className='mt-1.5 text-sm text-mute'>
          Grounded answers with sources. If it isn’t in the docs, we’ll say so.
        </p>
      </div>
      <div className='grid gap-2'>
        {starters.map((starter) => (
          <button
            key={starter.question}
            type='button'
            onClick={() => onAsk(starter.question)}
            className='rounded-[14px] bg-shell px-3.5 py-3 text-left outline-none transition-[translate] duration-150 ease-[cubic-bezier(0.23,1,0.32,1)] hover:bg-hover focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-pri fine-hover:hover:-translate-y-0.5'
          >
            <small className='text-[11px] font-semibold tracking-wide text-pri uppercase'>
              {starter.label}
            </small>
            <span className='mt-0.5 block text-sm font-medium'>{starter.question}</span>
          </button>
        ))}
      </div>
    </div>
  );
}

function EmbedChat() {
  const search = useSearchParams();
  const queryParent = normalizeOrigin(search.get('parent'));
  const compact = search.get('layout') === 'bubble';
  const [init, setInit] = useState<EmbedInit | null>(null);
  const [bootError, setBootError] = useState<string | null>(null);
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  useEffect(() => {
    function onMessage(ev: MessageEvent) {
      const data = ev.data as { type?: string; token?: string; parentOrigin?: string } | null;
      if (!data || data.type !== 'ragdesk-embed-init') return;
      const parentOrigin = normalizeOrigin(data.parentOrigin) || queryParent;
      const token = typeof data.token === 'string' ? data.token.trim() : '';
      if (!token || !parentOrigin) {
        setBootError('Missing embed token or parent origin.');
        return;
      }
      if (queryParent && parentOrigin !== queryParent) {
        setBootError('Parent origin mismatch.');
        return;
      }
      setInit({ token, parentOrigin });
      setBootError(null);
    }
    window.addEventListener('message', onMessage);
    window.parent.postMessage({ type: 'ragdesk-embed-ready' }, '*');
    return () => window.removeEventListener('message', onMessage);
  }, [queryParent]);

  useEffect(() => {
    if (init) return;
    const token = search.get('token')?.trim();
    if (!token || !queryParent) return;
    setInit({ token, parentOrigin: queryParent });
  }, [init, queryParent, search]);

  const stream = useCallback(
    (question: string, handlers: StreamQueryHandlers) => {
      if (!init) return Promise.reject(new Error('embed not ready'));
      return streamPublicQuery(
        question,
        { token: init.token, parentOrigin: init.parentOrigin },
        handlers,
      );
    },
    [init],
  );

  const { turns, busy, send, stop } = useChatThread(stream);

  const status = useMemo(() => {
    if (bootError) return bootError;
    if (!init) return 'Waiting for host page…';
    return null;
  }, [bootError, init]);

  return (
    <div className={cn('flex h-dvh flex-col bg-shell', compact ? 'p-2.5' : 'p-3')}>
      <header className={cn('flex items-center gap-2', compact ? 'mb-2 px-1.5' : 'mb-3 px-1')}>
        <BrandLogo
          size='sm'
          withWordmark
        />
        <span className='truncate text-xs text-mute'>Ask about our docs</span>
      </header>

      {status ? (
        <div className='flex flex-1 items-center justify-center rounded-[18px] bg-surf px-6 text-center text-sm text-mute'>
          {status}
        </div>
      ) : (
        <div
          data-layout='fill'
          className='flex min-h-0 flex-1 flex-col gap-2.5'
        >
          {turns.length === 0 ? (
            <EmbedEmpty
              compact={compact}
              onAsk={(question) => void send(question)}
            />
          ) : (
            <MessageScrollerProvider autoScroll>
              <h1 className='sr-only'>Embedded chat</h1>
              <MessageScroller className='min-h-0 flex-1 rounded-[18px] bg-surf'>
                <MessageScrollerViewport
                  aria-label='Conversation'
                  className={cn(compact ? 'px-2.5 pt-2.5 pb-3' : 'px-3 pt-3 pb-4')}
                >
                  <MessageScrollerContent className='mx-auto w-full max-w-190 gap-4'>
                    {turns.map((turn) => (
                      <MessageScrollerItem
                        key={turn.id}
                        messageId={turn.id}
                      >
                        <ChatTurn
                          turn={turn}
                          allowFeedback={false}
                        />
                      </MessageScrollerItem>
                    ))}
                  </MessageScrollerContent>
                </MessageScrollerViewport>
                <MessageScrollerButton
                  variant='surface'
                  size='round'
                  className='shadow-pop'
                />
              </MessageScroller>
            </MessageScrollerProvider>
          )}

          <Composer
            textareaRef={textareaRef}
            busy={busy}
            onSend={(question) => void send(question)}
            onStop={stop}
          />
        </div>
      )}
    </div>
  );
}

export default function EmbedPage() {
  return (
    <Suspense
      fallback={
        <div className='flex h-dvh items-center justify-center bg-shell text-sm text-mute'>
          Loading…
        </div>
      }
    >
      <EmbedChat />
    </Suspense>
  );
}
