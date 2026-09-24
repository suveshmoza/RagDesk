'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import {
  deleteDocument,
  getDocument,
  listDocuments,
  retryDocument,
  uploadDocument,
  type Document,
  type DocumentList,
} from '@/lib/api';

import { queryKeys, type DocumentListFilters } from './keys';

const ACTIVE_STATUSES = new Set(['pending', 'indexing']);

export type { DocumentListFilters };

function listFilters(filters: DocumentListFilters) {
  return {
    status: filters.status,
    limit: filters.limit,
  };
}

export function documentListQueryOptions(filters: DocumentListFilters) {
  return {
    queryKey: queryKeys.documents.list(filters),
    queryFn: () => listDocuments(listFilters(filters)),
    refetchInterval: (query: { state: { data?: DocumentList } }) => {
      const docs = query.state.data?.documents ?? [];
      return docs.some((doc) => ACTIVE_STATUSES.has(doc.status)) ? 2_000 : false;
    },
  };
}

export function useDocumentList(filters: DocumentListFilters) {
  return useQuery(documentListQueryOptions(filters));
}

export function documentQueryOptions(id: string) {
  return {
    queryKey: queryKeys.documents.detail(id),
    queryFn: () => getDocument(id, true),
  };
}

export function useDocument(id: string | null) {
  return useQuery({
    ...documentQueryOptions(id ?? ''),
    enabled: id !== null,
  });
}

function replaceDocument(
  list: DocumentList | undefined,
  id: string,
  next: (doc: Document) => Document,
) {
  if (!list) return list;
  return {
    ...list,
    documents: list.documents.map((doc) => (doc.id === id ? next(doc) : doc)),
  };
}

export function useUploadDocument() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: { file: File; title?: string }) => uploadDocument(input.file, input.title),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.documents.lists() });
    },
  });
}

export function useRetryDocument() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: retryDocument,
    onMutate: async (id) => {
      await queryClient.cancelQueries({ queryKey: queryKeys.documents.lists() });
      const previous = queryClient.getQueriesData<DocumentList>({
        queryKey: queryKeys.documents.lists(),
      });
      queryClient.setQueriesData<DocumentList>(
        { queryKey: queryKeys.documents.lists() },
        (current) => replaceDocument(current, id, (doc) => ({ ...doc, status: 'pending' })),
      );
      return { previous };
    },
    onError: (_err, _id, context) => {
      for (const [key, data] of context?.previous ?? []) {
        queryClient.setQueryData(key, data);
      }
    },
    onSettled: async (_data, _err, id) => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.documents.lists() });
      await queryClient.invalidateQueries({ queryKey: queryKeys.documents.detail(id) });
    },
  });
}

export function useDeleteDocument() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: deleteDocument,
    onMutate: async (id) => {
      await queryClient.cancelQueries({ queryKey: queryKeys.documents.lists() });
      const previous = queryClient.getQueriesData<DocumentList>({
        queryKey: queryKeys.documents.lists(),
      });
      queryClient.setQueriesData<DocumentList>(
        { queryKey: queryKeys.documents.lists() },
        (current) => {
          if (!current) return current;
          return {
            ...current,
            documents: current.documents.filter((doc) => doc.id !== id),
          };
        },
      );
      return { previous };
    },
    onError: (_err, _id, context) => {
      for (const [key, data] of context?.previous ?? []) {
        queryClient.setQueryData(key, data);
      }
    },
    onSettled: async (_data, _err, id) => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.documents.lists() });
      await queryClient.invalidateQueries({ queryKey: queryKeys.documents.detail(id) });
    },
  });
}
