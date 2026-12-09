import { useQuery } from '@tanstack/react-query';
import { get } from '../../shared/api';
import { technicians as demo } from '../../shared/demo';
import type { Technician } from './types';

export function useTechnicians() {
  return useQuery({
    queryKey: ['technicians'],
    queryFn: async () =>
      import.meta.env.VITE_DEMO !== 'false'
        ? demo
        : (await get<{ technicians: Technician[] }>('/technicians')).technicians,
    refetchInterval: 3000,
  });
}

/*
// Alternative implementation without explicitly passing the generic type.
// TypeScript infers the generic type from the response variable.

interface TechniciansResponse {
  technicians: Technician[];
}

export function useTechnicians() {
  return useQuery({
    queryKey: ['technicians'],

    queryFn: async () => {
      if (import.meta.env.VITE_DEMO !== 'false') {
        return demo;
      }

      const response: TechniciansResponse = await get('/technicians');

      return response.technicians;
    },

    refetchInterval: 3000,
  });
}
*/