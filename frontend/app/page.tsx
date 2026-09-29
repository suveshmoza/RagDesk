'use client';

import { ArrowUpIcon, FileTextIcon, ThumbsDownIcon, ThumbsUpIcon } from 'lucide-react';
import { FormEvent, useCallback, useEffect, useRef, useState } from 'react';

import { RequireAuth } from '@/components/RequireAuth';
import { SafeMarkdown } from '@/components/SafeMarkdown';
import { Alert, AlertDescription } from '@/components/ui/alert';
import {
  Attachment,
  AttachmentContent,
  AttachmentDescription,
  AttachmentGroup,
  AttachmentMedia,
  AttachmentTitle,
} from '@/components/ui/attachment';
import { Bubble, BubbleContent } from '@/components/ui/bubble';
import { Button } from '@/components/ui/button';
import { ButtonGroup } from '@/components/ui/button-group';
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';
import { FieldLabel } from '@/components/ui/field';
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupTextarea,
} from '@/components/ui/input-group';
import { Marker, MarkerContent } from '@/components/ui/marker';
import { Message, MessageContent, MessageFooter } from '@/components/ui/message';
import {
  MessageScroller,
  MessageScrollerButton,
  MessageScrollerContent,
  MessageScrollerItem,
  MessageScrollerProvider,
  MessageScrollerViewport,
} from '@/components/ui/message-scroller';
import { ApiError, streamQuery, type QuerySSECitation, type QuerySSEDone } from '@/lib/api';
import { useFeedback, useSubmitFeedback } from '@/lib/query/feedback';

type ChatStatus =
  | 'empty'
  | 'connecting'
  | 'streaming'
  | 'completed'
  | 'abstained'
  | 'cancelled'
  | 'failed';

type Citation = QuerySSECitation;

function turnMarker(status: ChatStatus): string | null {
  switch (status) {
    case 'abstained':
      return 'Abstained';
    case 'cancelled':
      return 'Cancelled';
    case 'failed':
      return 'Failed';
    default:
      return null;
  }
}

function citationDetail(citation: Citation): string {
  if (citation.heading_path) return `${citation.heading_path} ${citation.snippet}`;
  return citation.snippet;
}

function ChatWorkspace() {
  const [question, setQuestion] = useState('');
  const [asked, setAsked] = useState<string | null>(null);
  const [status, setStatus] = useState<ChatStatus>('empty');
  const [answer, setAnswer] = useState('');
  const [citations, setCitations] = useState<Citation[]>([]);
  const [queryId, setQueryId] = useState<string | null>(null);
  const [doneMeta, setDoneMeta] = useState<QuerySSEDone | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [showThanks, setShowThanks] = useState(false);
  const pickedAtRef = useRef<number | null>(null);
  const abortRef = useRef<AbortController | null>(null);
  const feedback = useFeedback(queryId);
  const submitFeedback = useSubmitFeedback();

  const busy = status === 'connecting' || status === 'streaming';
  const waitingForTokens = !answer && (status === 'connecting' || status === 'streaming');
  const marker = turnMarker(status);
  const rateQueryId =
    (status === 'completed' || status === 'abstained') && queryId !== null ? queryId : null;
  const pickedRating =
    !showThanks && (submitFeedback.isPending || submitFeedback.isSuccess)
      ? submitFeedback.variables?.rating
      : undefined;

  const cancel = useCallback(() => {
    abortRef.current?.abort();
  }, []);

  useEffect(() => {
    if (!submitFeedback.isSuccess) return;
    const pickedAt = pickedAtRef.current ?? Date.now();
    const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    const wait = reduceMotion ? 0 : Math.max(0, 400 - (Date.now() - pickedAt));
    const id = window.setTimeout(() => setShowThanks(true), wait);
    return () => window.clearTimeout(id);
  }, [submitFeedback.isSuccess, submitFeedback.submittedAt]);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const q = question.trim();
    if (!q || busy) return;

    abortRef.current?.abort();
    const ac = new AbortController();
    abortRef.current = ac;

    setAsked(q);
    setShowThanks(false);
    pickedAtRef.current = null;
    setStatus('connecting');
    setAnswer('');
    setCitations([]);
    setQueryId(null);
    setDoneMeta(null);
    setError(null);
    submitFeedback.reset();

    try {
      await streamQuery(q, {
        signal: ac.signal,
        onEvent: (ev) => {
          switch (ev.event) {
            case 'meta':
              setQueryId(ev.data.query_id);
              setStatus('streaming');
              if (ev.data.abstained) {
                // tokens will follow with abstention copy
              }
              break;
            case 'token':
              setStatus('streaming');
              setAnswer((prev) => prev + ev.data.text);
              break;
            case 'citation':
              setCitations((prev) => {
                if (prev.some((c) => c.chunk_id === ev.data.chunk_id)) return prev;
                return [...prev, ev.data];
              });
              break;
            case 'done':
              setDoneMeta(ev.data);
              if (ev.data.abstained) setStatus('abstained');
              else if (ev.data.status === 'cancelled') setStatus('cancelled');
              else setStatus('completed');
              break;
            case 'error':
              setError(ev.data.message || ev.data.code);
              setStatus('failed');
              break;
          }
        },
      });
      setStatus((s) => (s === 'connecting' || s === 'streaming' ? 'completed' : s));
    } catch (err) {
      if (err instanceof ApiError && err.code === 'aborted') {
        setStatus('cancelled');
        return;
      }
      if (err instanceof DOMException && err.name === 'AbortError') {
        setStatus('cancelled');
        return;
      }
      setError(err instanceof ApiError ? err.message : 'Query failed');
      setStatus('failed');
    }
  }

  return (
    <section className='flex h-full min-h-0 flex-1 flex-col gap-4'>
      <MessageScrollerProvider
        autoScroll
        defaultScrollPosition='end'
      >
        <MessageScroller className='min-h-0 flex-1'>
          <MessageScrollerViewport aria-label='Conversation'>
            <MessageScrollerContent>
              {status === 'empty' && !answer && asked === null ? (
                <MessageScrollerItem>
                  <Empty className='border'>
                    <EmptyHeader>
                      <EmptyTitle>No conversation yet</EmptyTitle>
                      <EmptyDescription>Submit a question to begin.</EmptyDescription>
                    </EmptyHeader>
                  </Empty>
                </MessageScrollerItem>
              ) : null}

              {asked ? (
                <MessageScrollerItem>
                  <Message align='end'>
                    <MessageContent>
                      <Bubble align='end'>
                        <BubbleContent className='whitespace-pre-wrap'>{asked}</BubbleContent>
                      </Bubble>
                    </MessageContent>
                  </Message>
                </MessageScrollerItem>
              ) : null}

              {waitingForTokens ? (
                <MessageScrollerItem scrollAnchor>
                  <Marker>
                    <MarkerContent className='shimmer'>Connecting…</MarkerContent>
                  </Marker>
                </MessageScrollerItem>
              ) : null}

              {answer ? (
                <MessageScrollerItem scrollAnchor={busy}>
                  <Message
                    align='start'
                    aria-live='polite'
                  >
                    <MessageContent>
                      <Bubble variant='muted'>
                        <BubbleContent>
                          <SafeMarkdown content={answer} />
                        </BubbleContent>
                      </Bubble>
                      {citations.length > 0 ? (
                        <AttachmentGroup aria-label='Sources'>
                          {citations.map((citation) => (
                            <Attachment
                              key={citation.chunk_id}
                              state='done'
                            >
                              <AttachmentMedia>
                                <FileTextIcon />
                              </AttachmentMedia>
                              <AttachmentContent>
                                <AttachmentTitle>{citation.title}</AttachmentTitle>
                                <AttachmentDescription className='line-clamp-3 whitespace-normal'>
                                  {citationDetail(citation)}
                                </AttachmentDescription>
                              </AttachmentContent>
                            </Attachment>
                          ))}
                        </AttachmentGroup>
                      ) : null}
                      {doneMeta?.latency_ms != null || rateQueryId ? (
                        <MessageFooter className='flex-wrap gap-2 px-0'>
                          {doneMeta?.latency_ms != null ? (
                            <span>Latency {doneMeta.latency_ms} ms</span>
                          ) : null}
                          {rateQueryId && showThanks && feedback.data ? (
                            <span className='inline-flex h-7 items-center whitespace-nowrap'>
                              {feedback.data.rating === 1
                                ? 'Thanks for the positive feedback.'
                                : 'Thanks - we noted that.'}
                            </span>
                          ) : rateQueryId ? (
                            <span className='inline-flex h-7 items-center gap-2'>
                              <span>Was this helpful?</span>
                              <ButtonGroup>
                                <Button
                                  type='button'
                                  variant={pickedRating === 1 ? 'default' : 'outline'}
                                  size='icon-sm'
                                  aria-label='Thumbs up'
                                  aria-pressed={pickedRating === 1}
                                  disabled={submitFeedback.isPending}
                                  onClick={() => {
                                    pickedAtRef.current = Date.now();
                                    submitFeedback.mutate({ queryId: rateQueryId, rating: 1 });
                                  }}
                                >
                                  <ThumbsUpIcon />
                                </Button>
                                <Button
                                  type='button'
                                  variant={pickedRating === -1 ? 'default' : 'outline'}
                                  size='icon-sm'
                                  aria-label='Thumbs down'
                                  aria-pressed={pickedRating === -1}
                                  disabled={submitFeedback.isPending}
                                  onClick={() => {
                                    pickedAtRef.current = Date.now();
                                    submitFeedback.mutate({ queryId: rateQueryId, rating: -1 });
                                  }}
                                >
                                  <ThumbsDownIcon />
                                </Button>
                              </ButtonGroup>
                              {submitFeedback.isError ? (
                                <span className='text-destructive'>
                                  {submitFeedback.error instanceof ApiError
                                    ? submitFeedback.error.message
                                    : 'Feedback failed'}
                                </span>
                              ) : null}
                            </span>
                          ) : null}
                        </MessageFooter>
                      ) : null}
                    </MessageContent>
                  </Message>
                </MessageScrollerItem>
              ) : null}

              {marker ? (
                <MessageScrollerItem>
                  <Marker variant='separator'>
                    <MarkerContent>{marker}</MarkerContent>
                  </Marker>
                </MessageScrollerItem>
              ) : null}
            </MessageScrollerContent>
          </MessageScrollerViewport>
          <MessageScrollerButton />
        </MessageScroller>
      </MessageScrollerProvider>

      {error ? (
        <Alert variant='destructive'>
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      ) : null}

      <form
        onSubmit={onSubmit}
        className='shrink-0'
      >
        <FieldLabel
          htmlFor='question'
          className='sr-only'
        >
          Question
        </FieldLabel>
        <InputGroup>
          <InputGroupTextarea
            id='question'
            name='question'
            rows={2}
            maxLength={4000}
            value={question}
            onChange={(e) => setQuestion(e.target.value)}
            placeholder='Ask a question about your documents…'
            disabled={busy}
            className='min-h-14 px-3 py-2.5'
          />
          <InputGroupAddon
            align='block-end'
            className='pt-1'
          >
            {busy ? (
              <InputGroupButton
                type='button'
                variant='outline'
                size='sm'
                onClick={cancel}
              >
                Cancel
              </InputGroupButton>
            ) : null}
            <InputGroupButton
              type='submit'
              variant='default'
              size='icon-sm'
              disabled={busy || !question.trim()}
              className='ml-auto'
            >
              <ArrowUpIcon />
              <span className='sr-only'>Ask</span>
            </InputGroupButton>
          </InputGroupAddon>
        </InputGroup>
      </form>
    </section>
  );
}

export default function ChatPage() {
  return (
    <RequireAuth>
      <ChatWorkspace />
    </RequireAuth>
  );
}
