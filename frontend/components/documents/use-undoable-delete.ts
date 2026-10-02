'use client';

import { useCallback, useEffect, useRef, useState } from 'react';

import { toast } from '@/components/ui/toast';
import { useDeleteDocument } from '@/lib/query/documents';

import { errorText } from './format';

const UNDO_WINDOW_MS = 5_000;

/**
 * Hides a document immediately and only sends the DELETE once the undo toast
 * closes. The API has no restore, so undo is only possible before the request.
 */
export function useUndoableDelete() {
  const { mutate } = useDeleteDocument();

  const [hidden, setHidden] = useState<ReadonlySet<string>>(() => new Set());
  const pending = useRef(new Map<string, string>());

  const unhide = useCallback((id: string) => {
    setHidden((current) => {
      const next = new Set(current);
      next.delete(id);
      return next;
    });
  }, []);

  const commit = useCallback(
    (id: string, title: string) => {
      if (!pending.current.delete(id)) return;
      mutate(id, {
        onSettled: () => unhide(id),
        onError: (err) => {
          toast.add({
            title: `Couldn’t delete “${title}”`,
            description: errorText(err, 'Try again.'),
            type: 'error',
          });
        },
      });
    },
    [mutate, unhide],
  );

  const requestDelete = useCallback(
    (id: string, title: string) => {
      if (pending.current.has(id)) return;
      setHidden((current) => new Set(current).add(id));
      const toastId = toast.add({
        title: `Deleted “${title}”`,
        timeout: UNDO_WINDOW_MS,
        onClose: () => commit(id, title),
        actionProps: {
          children: 'Undo',
          onClick: () => {
            const pendingToast = pending.current.get(id);
            pending.current.delete(id);
            unhide(id);
            if (pendingToast) toast.close(pendingToast);
          },
        },
      });
      pending.current.set(id, toastId);
    },
    [commit, unhide],
  );

  useEffect(() => {
    const queued = pending.current;
    return () => {
      for (const toastId of [...queued.values()]) toast.close(toastId);
    };
  }, []);

  return { hidden, requestDelete };
}
