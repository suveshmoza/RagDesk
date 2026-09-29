'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { putFeedback, type FeedbackResponse } from '@/lib/api';

import { queryKeys } from './keys';

export function useFeedback(queryId: string | null) {
  return useQuery({
    queryKey: queryKeys.feedback.byQuery(queryId ?? ''),
    queryFn: () => Promise.resolve(null as FeedbackResponse | null),
    enabled: false,
  });
}

export function useSubmitFeedback() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: { queryId: string; rating: 1 | -1 }) =>
      putFeedback(input.queryId, { rating: input.rating }),
    onMutate: async (input) => {
      const key = queryKeys.feedback.byQuery(input.queryId);
      await queryClient.cancelQueries({ queryKey: key });
      const previous = queryClient.getQueryData<FeedbackResponse | null>(key);
      const optimistic: FeedbackResponse = {
        query_id: input.queryId,
        rating: input.rating,
      };
      queryClient.setQueryData(key, optimistic);
      return { previous, key };
    },
    onError: (_err, _input, context) => {
      if (!context) return;
      queryClient.setQueryData(context.key, context.previous);
    },
    onSuccess: (data, input) => {
      queryClient.setQueryData(queryKeys.feedback.byQuery(input.queryId), data);
      void queryClient.invalidateQueries({ queryKey: queryKeys.dashboard.all });
    },
  });
}
