'use client';

import { useCallback, useEffect, useReducer, useRef } from 'react';

import {
  ApiError,
  streamQuery,
  type QuerySSECitation,
  type StreamQueryHandlers,
} from '@/lib/api';

export type StreamAsk = (question: string, handlers: StreamQueryHandlers) => Promise<void>;

export type TurnStatus = 'pending' | 'completed' | 'cancelled' | 'failed';

export type Turn = {
  id: string;
  question: string;
  status: TurnStatus;
  /** Streamed text. For abstained turns this is the server's explanation. */
  answer: string;
  abstained: boolean;
  citations: QuerySSECitation[];
  queryId: string | null;
  error: string | null;
};

type Action =
  | { type: 'start'; id: string; question: string }
  | { type: 'meta'; id: string; queryId: string; abstained: boolean }
  | { type: 'token'; id: string; text: string }
  | { type: 'citation'; id: string; citation: QuerySSECitation }
  | { type: 'settle'; id: string; status: Exclude<TurnStatus, 'pending'>; abstained?: boolean }
  | { type: 'fail'; id: string; error: string }
  | { type: 'reset' };

function update(turns: Turn[], id: string, next: (turn: Turn) => Turn): Turn[] {
  return turns.map((turn) => (turn.id === id ? next(turn) : turn));
}

function reducer(turns: Turn[], action: Action): Turn[] {
  switch (action.type) {
    case 'start':
      return [
        ...turns,
        {
          id: action.id,
          question: action.question,
          status: 'pending',
          answer: '',
          abstained: false,
          citations: [],
          queryId: null,
          error: null,
        },
      ];
    case 'meta':
      return update(turns, action.id, (t) => ({
        ...t,
        queryId: action.queryId,
        abstained: action.abstained,
      }));
    case 'token':
      return update(turns, action.id, (t) => ({ ...t, answer: t.answer + action.text }));
    case 'citation':
      return update(turns, action.id, (t) =>
        t.citations.some((c) => c.chunk_id === action.citation.chunk_id)
          ? t
          : { ...t, citations: [...t.citations, action.citation] },
      );
    case 'settle':
      return update(turns, action.id, (t) =>
        t.status === 'pending'
          ? { ...t, status: action.status, abstained: action.abstained ?? t.abstained }
          : t,
      );
    case 'fail':
      return update(turns, action.id, (t) => ({ ...t, status: 'failed', error: action.error }));
    case 'reset':
      return [];
  }
}

function failureText(err: unknown): string {
  if (!(err instanceof ApiError)) return 'Something went wrong. Try again.';
  if (err.status === 429) return 'Too many questions at once. Wait a moment and try again.';
  return err.message || 'Something went wrong. Try again.';
}

function isAbort(err: unknown): boolean {
  return (
    (err instanceof ApiError && err.code === 'aborted') ||
    (err instanceof DOMException && err.name === 'AbortError')
  );
}

/** A client-side thread of independent questions, each streamed from an ask endpoint. */
export function useChatThread(stream: StreamAsk = streamQuery) {
  const [turns, dispatch] = useReducer(reducer, []);
  const inFlight = useRef<AbortController | null>(null);
  const streamRef = useRef(stream);
  streamRef.current = stream;

  const send = useCallback(async (question: string) => {
    if (inFlight.current) return;
    const id = crypto.randomUUID();
    const controller = new AbortController();
    inFlight.current = controller;
    dispatch({ type: 'start', id, question });

    try {
      await streamRef.current(question, {
        signal: controller.signal,
        onEvent: (ev) => {
          switch (ev.event) {
            case 'meta':
              dispatch({
                type: 'meta',
                id,
                queryId: ev.data.query_id,
                abstained: ev.data.abstained,
              });
              break;
            case 'token':
              dispatch({ type: 'token', id, text: ev.data.text });
              break;
            case 'citation':
              dispatch({ type: 'citation', id, citation: ev.data });
              break;
            case 'done':
              if (ev.data.status === 'failed') {
                dispatch({ type: 'fail', id, error: 'The answer could not be completed.' });
              } else {
                dispatch({
                  type: 'settle',
                  id,
                  status: ev.data.status,
                  abstained: ev.data.abstained,
                });
              }
              break;
            case 'error':
              dispatch({ type: 'fail', id, error: ev.data.message || ev.data.code });
              break;
          }
        },
      });
      dispatch({ type: 'settle', id, status: 'completed' });
    } catch (err) {
      if (isAbort(err)) dispatch({ type: 'settle', id, status: 'cancelled' });
      else dispatch({ type: 'fail', id, error: failureText(err) });
    } finally {
      if (inFlight.current === controller) inFlight.current = null;
    }
  }, []);

  const stop = useCallback(() => inFlight.current?.abort(), []);

  const reset = useCallback(() => {
    inFlight.current?.abort();
    inFlight.current = null;
    dispatch({ type: 'reset' });
  }, []);

  useEffect(() => () => inFlight.current?.abort(), []);

  const busy = turns.at(-1)?.status === 'pending';
  return { turns, busy, send, stop, reset };
}
