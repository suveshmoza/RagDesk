export type DocumentListFilters = {
  status?: string;
  limit: number;
};

export type DashboardRangeFilters = {
  from: string;
  to: string;
  tz: string;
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
  dashboard: {
    all: ['dashboard'] as const,
    summary: (filters: DashboardRangeFilters) =>
      [...queryKeys.dashboard.all, 'summary', filters] as const,
    feedbackSeries: (filters: DashboardRangeFilters) =>
      [...queryKeys.dashboard.all, 'feedback-series', filters] as const,
    knowledgeGaps: (filters: DashboardRangeFilters & { limit: number; offset: number }) =>
      [...queryKeys.dashboard.all, 'knowledge-gaps', filters] as const,
  },
  embedTokens: {
    all: ['embed-tokens'] as const,
  },
};
