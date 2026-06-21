import { useQuery } from '@tanstack/react-query';
import { useAuth } from '../../lib/authContext';
import { request } from '../../lib/api';
import type { FeaturePage, SortMode } from '../../lib/types';

type Vars = { q: string; sort: SortMode; page: number };

export function useFeatureList(vars: Vars) {
  const { token } = useAuth();
  return useQuery({
    queryKey: ['features', vars.q, vars.sort, vars.page, Boolean(token)],
    queryFn: ({ signal }) => {
      const params = new URLSearchParams();
      if (vars.q) params.set('q', vars.q);
      if (vars.sort) params.set('sort', vars.sort);
      params.set('page', String(vars.page));
      params.set('limit', '20');
      return request<FeaturePage>(`/features?${params.toString()}`, { token, signal });
    },
    placeholderData: (prev) => prev,
  });
}
