'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { isUnauthorized, login, logout, me, type MeResponse } from '@/lib/api';

import { queryKeys } from './keys';

export function sessionQueryOptions() {
  return {
    queryKey: queryKeys.auth.me(),
    queryFn: fetchSession,
  };
}

async function fetchSession(): Promise<MeResponse | null> {
  try {
    return await me();
  } catch (err) {
    if (isUnauthorized(err)) return null;
    throw err;
  }
}

export function useSessionQuery() {
  return useQuery(sessionQueryOptions());
}

export function useLoginMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: { orgSlug: string; email: string; password: string }) =>
      login({ org_slug: input.orgSlug, email: input.email, password: input.password }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.auth.me() });
    },
  });
}

export function useLogoutMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: logout,
    onSettled: async () => {
      queryClient.setQueryData(queryKeys.auth.me(), null);
      await queryClient.invalidateQueries({ queryKey: queryKeys.documents.all });
      await queryClient.invalidateQueries({ queryKey: queryKeys.feedback.all });
      await queryClient.invalidateQueries({ queryKey: queryKeys.dashboard.all });
    },
  });
}
