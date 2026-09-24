'use client';

import { useLoginMutation, useLogoutMutation, useSessionQuery } from '@/lib/query/auth';

export function useAuth() {
  const session = useSessionQuery();
  const loginMutation = useLoginMutation();
  const logoutMutation = useLogoutMutation();

  return {
    user: session.data?.user ?? null,
    org: session.data?.org ?? null,
    loading: session.isPending,
    isFetching: session.isFetching,
    isStale: session.isStale,
    error: session.error,
    refresh: () => session.refetch(),
    login: (orgSlug: string, email: string, password: string) =>
      loginMutation.mutateAsync({ orgSlug, email, password }),
    logout: () => logoutMutation.mutateAsync(),
  };
}
