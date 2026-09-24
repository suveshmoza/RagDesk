export type DocumentListFilters = {
  status?: string;
  limit: number;
};

export const queryKeys = {
  auth: {
    all: ['auth'] as const,
    me: () => [...queryKeys.auth.all, 'me'] as const,
  },
  documents: {
    all: ['documents'] as const,
    lists: () => [...queryKeys.documents.all, 'list'] as const,
    list: (filters: DocumentListFilters) => [...queryKeys.documents.lists(), filters] as const,
    details: () => [...queryKeys.documents.all, 'detail'] as const,
    detail: (id: string) => [...queryKeys.documents.details(), id] as const,
  },
  feedback: {
    all: ['feedback'] as const,
    byQuery: (queryId: string) => [...queryKeys.feedback.all, queryId] as const,
  },
};
