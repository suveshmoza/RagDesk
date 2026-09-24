'use client';

import { FormEvent, useCallback, useRef, useState } from 'react';

import { RequireAuth } from '@/components/RequireAuth';
import { SafeMarkdown } from '@/components/SafeMarkdown';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { ButtonGroup } from '@/components/ui/button-group';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';
import { Field, FieldLabel } from '@/components/ui/field';
import { Textarea } from '@/components/ui/textarea';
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

function ChatWorkspace() {
  const [question, setQuestion] = useState('');
  const [status, setStatus] = useState<ChatStatus>('empty');
  const [answer, setAnswer] = useState('');
  const [citations, setCitations] = useState<Citation[]>([]);
  const [queryId, setQueryId] = useState<string | null>(null);
  const [doneMeta, setDoneMeta] = useState<QuerySSEDone | null>(null);
  const [error, setError] = useState<string | null>(null);
  const abortRef = useRef<AbortController | null>(null);
  const feedback = useFeedback(queryId);
  const submitFeedback = useSubmitFeedback();

  const busy = status === 'connecting' || status === 'streaming';

  const cancel = useCallback(() => {
    abortRef.current?.abort();
  }, []);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const q = question.trim();
    if (!q || busy) return;

    abortRef.current?.abort();
    const ac = new AbortController();
    abortRef.current = ac;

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
    <section className='space-y-6'>
      <div className='space-y-1'>
        <h1 className='font-heading text-2xl font-semibold tracking-tight'>
          Ask with grounded citations
        </h1>
        <p className='max-w-2xl text-sm text-muted-foreground'>
          Answers stream from your organization knowledge base. Sources are validated against
          retrieved context.
        </p>
      </div>

      <Card>
        <CardContent>
          <form onSubmit={onSubmit}>
            <Field>
              <FieldLabel
                htmlFor='question'
                className='sr-only'
              >
                Question
              </FieldLabel>
              <Textarea
                id='question'
                name='question'
                rows={3}
                maxLength={4000}
                value={question}
                onChange={(e) => setQuestion(e.target.value)}
                placeholder='Ask a question about your documents…'
                disabled={busy}
              />
              <div className='flex flex-wrap items-center gap-2'>
                <ButtonGroup>
                  <Button
                    type='submit'
                    disabled={busy || !question.trim()}
                  >
                    {busy ? 'Asking…' : 'Ask'}
                  </Button>
                  {busy ? (
                    <Button
                      type='button'
                      variant='outline'
                      onClick={cancel}
                    >
                      Cancel
                    </Button>
                  ) : null}
                </ButtonGroup>
                <Badge
                  variant='outline'
                  aria-live='polite'
                >
                  Status: {status}
                </Badge>
              </div>
            </Field>
          </form>
        </CardContent>
      </Card>

      {error ? (
        <Alert variant='destructive'>
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      ) : null}

      {status === 'empty' && !answer ? (
        <Empty className='border'>
          <EmptyHeader>
            <EmptyTitle>No conversation yet</EmptyTitle>
            <EmptyDescription>Submit a question to begin.</EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : null}

      {answer || status === 'connecting' ? (
        <Card aria-live='polite'>
          <CardHeader>
            <CardTitle>Answer</CardTitle>
            {doneMeta?.latency_ms != null ? (
              <CardDescription>Latency {doneMeta.latency_ms} ms</CardDescription>
            ) : null}
          </CardHeader>
          <CardContent>
            {answer ? (
              <SafeMarkdown content={answer} />
            ) : (
              <p className='text-sm text-muted-foreground'>Connecting…</p>
            )}
          </CardContent>
        </Card>
      ) : null}

      {citations.length > 0 ? (
        <section
          aria-label='Sources'
          className='space-y-3'
        >
          <h2 className='font-heading text-lg font-medium'>Sources</h2>
          <ul className='space-y-3'>
            {citations.map((c) => (
              <li key={c.chunk_id}>
                <Card size='sm'>
                  <CardHeader>
                    <CardTitle>{c.title}</CardTitle>
                    {c.heading_path ? <CardDescription>{c.heading_path}</CardDescription> : null}
                  </CardHeader>
                  <CardContent>
                    <p>{c.snippet}</p>
                  </CardContent>
                </Card>
              </li>
            ))}
          </ul>
        </section>
      ) : null}

      {(status === 'completed' || status === 'abstained') && queryId ? (
        <div className='flex flex-wrap items-center gap-2'>
          <span className='text-sm text-muted-foreground'>Was this helpful?</span>
          <ButtonGroup>
            <Button
              type='button'
              variant='outline'
              size='sm'
              disabled={submitFeedback.isPending}
              onClick={() => submitFeedback.mutate({ queryId, rating: 1 })}
            >
              Thumbs up
            </Button>
            <Button
              type='button'
              variant='outline'
              size='sm'
              disabled={submitFeedback.isPending}
              onClick={() => submitFeedback.mutate({ queryId, rating: -1 })}
            >
              Thumbs down
            </Button>
          </ButtonGroup>
          {feedback.data ? (
            <span className='text-sm text-muted-foreground'>
              {feedback.data.rating === 1
                ? 'Thanks for the positive feedback.'
                : 'Thanks — we noted that.'}
            </span>
          ) : null}
          {submitFeedback.isError ? (
            <span className='text-sm text-destructive'>
              {submitFeedback.error instanceof ApiError
                ? submitFeedback.error.message
                : 'Feedback failed'}
            </span>
          ) : null}
        </div>
      ) : null}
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
