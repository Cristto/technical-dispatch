export type Job = {
  id: string;
  latitude: number;
  longitude: number;
  required_technicians: number;
  status: 'PENDING' | 'ASSIGNED' | 'IN_PROGRESS' | 'COMPLETED' | 'CANCELLED';
  created_at: string;
};
