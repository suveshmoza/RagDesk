'use client';

import { keepPreviousData, useQuery } from '@tanstack/react-query';

import {
  getDashboardFeedbackSeries,
  getDashboardKnowledgeGaps,
  getDashboardSummary,
} from '@/lib/api';

import { queryKeys, type DashboardRangeFilters } from './keys';

export type { DashboardRangeFilters };

export function useDashboardSummary(filters: DashboardRangeFilters, enabled = true) {
  return useQuery({
    queryKey: queryKeys.dashboard.summary(filters),
    queryFn: () => getDashboardSummary(filters),
    placeholderData: keepPreviousData,
    enabled,
  });
}

export function useDashboardFeedbackSeries(filters: DashboardRangeFilters, enabled = true) {
  return useQuery({
    queryKey: queryKeys.dashboard.feedbackSeries(filters),
    queryFn: () => getDashboardFeedbackSeries(filters),
    placeholderData: keepPreviousData,
    enabled,
  });
}

export function useDashboardKnowledgeGaps(
  filters: DashboardRangeFilters & { limit: number; offset: number },
  enabled = true,
) {
  return useQuery({
    queryKey: queryKeys.dashboard.knowledgeGaps(filters),
    queryFn: () =>
      getDashboardKnowledgeGaps({
        from: filters.from,
        to: filters.to,
        tz: filters.tz,
        limit: filters.limit,
        offset: filters.offset,
      }),
    placeholderData: keepPreviousData,
    enabled,
  });
}
