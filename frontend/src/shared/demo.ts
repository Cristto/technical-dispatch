import type { Technician } from '../features/technicians/types';
import type { Job } from '../features/jobs/types';
import type { Assignment } from '../features/assignments/types';

const time = '2026-11-25T18:25:00Z';
const coords = (i: number) => ({
  latitude: 40.4168 + Math.sin(i * 2.4) * 0.037,
  longitude: -3.7038 + Math.cos(i * 2.4) * 0.048,
});

export const technicians: Technician[] = Array.from({ length: 16 }, (_, i) => ({
  id: `T${String(i + 1).padStart(2, '0')}`,
  name: `Technician ${String(i + 1).padStart(2, '0')}`,
  ...coords(i),
  status: i === 2 ? 'UNAVAILABLE' : [11, 12, 14].includes(i) ? 'AVAILABLE' : 'BUSY',
  accepting_jobs: i !== 2,
}));

export const jobs: Job[] = Array.from({ length: 11 }, (_, i) => ({
  id: `J${String(i + 1).padStart(3, '0')}`,
  ...coords(i + 0.7),
  required_technicians: i < 2 ? 3 : 2,
  status: i < 5 ? 'ASSIGNED' : i < 10 ? 'COMPLETED' : 'CANCELLED',
  created_at: time,
}));

export const assignments: Assignment[] = [
  ...technicians
    .filter((t) => t.status === 'BUSY')
    .map((t, i) => ({
      id: `A${i + 1}`,
      job_id: jobs[i < 3 ? 0 : i < 6 ? 1 : i < 8 ? 2 : i < 10 ? 3 : 4].id,
      technician_id: t.id,
      assigned_at: time,
      released_at: null,
      release_reason: null,
    })),
  ...Array.from({ length: 10 }, (_, i) => ({
    id: `H${i}`,
    job_id: jobs[5 + Math.floor(i / 2)].id,
    technician_id: technicians[i].id,
    assigned_at: time,
    released_at: '2026-11-25T18:28:00Z',
    release_reason: 'COMPLETED',
  })),
  {
    id: 'H10',
    job_id: 'J001',
    technician_id: 'T03',
    assigned_at: time,
    released_at: '2026-11-25T18:26:00Z',
    release_reason: 'INTERRUPTED',
  },
];
