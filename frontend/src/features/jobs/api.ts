import { useQuery } from '@tanstack/react-query';
import { get } from '../../shared/api';
import { jobs as demo } from '../../shared/demo';
import type { Job } from './types';

export function useJobs() {
  return useQuery({
    queryKey: ['jobs'],
    queryFn: async () =>
      import.meta.env.VITE_DEMO !== 'false' ? demo : (await get<{ jobs: Job[] }>('/jobs')).jobs,
    refetchInterval: 3000,
  });
}
