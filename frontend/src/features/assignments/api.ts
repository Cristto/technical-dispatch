import { useQuery } from '@tanstack/react-query';
import { get } from '../../shared/api';
import { assignments as demo } from '../../shared/demo';
import type { Assignment } from './types';

export function useAssignments() {
  return useQuery({
    queryKey: ['assignments'],
    queryFn: async () =>
      import.meta.env.VITE_DEMO !== 'false'
        ? demo
        : (await get<{ assignments: Assignment[] }>('/assignments')).assignments,
    refetchInterval: 3000,
  });
}
