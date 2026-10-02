'use client';

import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef } from 'react';

import { toast } from '@/components/ui/toast';
import type { Document } from '@/lib/api';
import { queryKeys } from '@/lib/query/keys';

import { isIndexingStatus } from './format';

/**
 * Announces documents that finish indexing and refreshes the filtered lists,
 * which don't poll on their own.
 */
export function useIndexNotices(docs: readonly Document[] | undefined) {
  const queryClient = useQueryClient();
  const previous = useRef<Map<string, string> | null>(null);

  useEffect(() => {
    if (!docs) return;
    const before = previous.current;
    previous.current = new Map(docs.map((doc) => [doc.id, doc.status]));
    if (!before) return;

    let settled = false;
    for (const doc of docs) {
      const was = before.get(doc.id);
      if (!was || !isIndexingStatus(was) || isIndexingStatus(doc.status)) continue;
      settled = true;
      if (doc.status === 'ready') toast.add({ title: `“${doc.title}” is ready` });
      if (doc.status === 'failed') {
        toast.add({ title: `“${doc.title}” couldn’t be indexed`, type: 'error' });
      }
    }
    if (settled) void queryClient.invalidateQueries({ queryKey: queryKeys.documents.lists() });
  }, [docs, queryClient]);
}
