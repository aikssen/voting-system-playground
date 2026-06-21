import { useMutation, useQueryClient } from '@tanstack/react-query';
import { ApiError, request } from '../../lib/api';
import { useAuth } from '../../lib/authContext';
import { useAnnouncer } from '../../lib/announcer';
import { useToast } from '../../lib/toast';
import type { FeatureItem, FeaturePage, VoteResponse } from '../../lib/types';

export function useVote() {
  const { token } = useAuth();
  const qc = useQueryClient();
  const { announce } = useAnnouncer();
  const { push } = useToast();

  return useMutation({
    mutationFn: async (featureId: string) => {
      if (!token) throw new Error('Not authenticated');
      return request<VoteResponse>(`/features/${featureId}/vote`, { method: 'POST', token });
    },
    onMutate: async (featureId) => {
      await qc.cancelQueries({ queryKey: ['features'] });
      const snapshots = qc.getQueriesData<FeaturePage>({ queryKey: ['features'] });
      qc.setQueriesData<FeaturePage>({ queryKey: ['features'] }, (old) => {
        if (!old) return old;
        return {
          ...old,
          items: old.items.map((it: FeatureItem) =>
            it.id === featureId
              ? { ...it, vote_count: it.vote_count + 1, has_voted: true }
              : it,
          ),
        };
      });
      return { snapshots };
    },
    onError: (err, _featureId, ctx) => {
      ctx?.snapshots.forEach(([key, data]) => qc.setQueryData(key, data));
      if (err instanceof ApiError && err.status === 403) {
        push("You can't vote on your own request.", 'error');
      } else if (err instanceof ApiError && err.status === 409) {
        push('You already voted on this one.', 'error');
      } else if (err instanceof ApiError && err.status === 401) {
        push('Your session expired. Please log in again.', 'error');
      } else {
        push("Couldn't record your vote. Try again.", 'error');
      }
    },
    onSuccess: (res) => {
      announce(`Vote recorded. This request now has ${res.vote_count} vote${res.vote_count === 1 ? '' : 's'}.`);
      qc.invalidateQueries({ queryKey: ['features'] });
    },
  });
}
