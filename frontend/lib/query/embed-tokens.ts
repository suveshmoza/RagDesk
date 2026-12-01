'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import {
  createEmbedToken,
  listEmbedTokens,
  revokeEmbedToken,
  type CreateEmbedTokenRequest,
} from '@/lib/api';

import { queryKeys } from './keys';

export function useEmbedTokenList() {
  return useQuery({
    queryKey: queryKeys.embedTokens.all,
    queryFn: listEmbedTokens,
  });
}

export function useCreateEmbedToken() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateEmbedTokenRequest) => createEmbedToken(body),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: queryKeys.embedTokens.all });
    },
  });
}

export function useRevokeEmbedToken() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => revokeEmbedToken(id),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: queryKeys.embedTokens.all });
    },
  });
}
